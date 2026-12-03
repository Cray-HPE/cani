/*
 *
 *  MIT License
 *
 *  (C) Copyright 2026 Hewlett Packard Enterprise Development LP
 *
 *  Permission is hereby granted, free of charge, to any person obtaining a
 *  copy of this software and associated documentation files (the "Software"),
 *  to deal in the Software without restriction, including without limitation
 *  the rights to use, copy, modify, merge, publish, distribute, sublicense,
 *  and/or sell copies of the Software, and to permit persons to whom the
 *  Software is furnished to do so, subject to the following conditions:
 *
 *  The above copyright notice and this permission notice shall be included
 *  in all copies or substantial portions of the Software.
 *
 *  THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
 *  IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
 *  FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL
 *  THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR
 *  OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE,
 *  ARISING FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR
 *  OTHER DEALINGS IN THE SOFTWARE.
 *
 */
package export

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/Cray-HPE/cani/pkg/devicetypes"
	nautobotapi "github.com/Cray-HPE/cani/pkg/nautobot"
	"github.com/google/uuid"
)

// platformNautobot is a fake Nautobot holding platforms by name, the
// manufacturer a platform is limited to, and the manufacturer of each device
// type. It records every platform list and read by ID, every platform it was
// asked to create and the body of every device create or PATCH.
type platformNautobot struct {
	platforms     map[string]uuid.UUID
	limits        map[string]uuid.UUID
	makers        map[uuid.UUID]uuid.UUID
	platformLists int
	platformReads int
	platformPosts []map[string]any
	deviceWrites  []map[string]any
}

func newPlatformNautobot() *platformNautobot {
	return &platformNautobot{platforms: map[string]uuid.UUID{}, limits: map[string]uuid.UUID{}, makers: map[uuid.UUID]uuid.UUID{}}
}

func (n *platformNautobot) handler(t *testing.T) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/dcim/platforms/":
			n.platformLists++
			n.writePlatforms(w, r.URL.Query().Get("name"))
		case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/dcim/platforms/"):
			n.platformReads++
			n.writePlatform(w, strings.Trim(strings.TrimPrefix(r.URL.Path, "/dcim/platforms/"), "/"))
		case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/dcim/device-types/"):
			id, _ := uuid.Parse(strings.Trim(strings.TrimPrefix(r.URL.Path, "/dcim/device-types/"), "/"))
			_ = json.NewEncoder(w).Encode(map[string]any{"id": id, "manufacturer": map[string]any{"id": n.makers[id]}})
		case r.Method == http.MethodPost && r.URL.Path == "/dcim/platforms/":
			body := decodeJSONBody(t, r)
			n.platformPosts = append(n.platformPosts, body)
			name, _ := body["name"].(string)
			n.platforms[name] = uuid.New()
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{"id": n.platforms[name], "name": name, "display": name})
		case strings.HasPrefix(r.URL.Path, "/dcim/devices/") && r.Method != http.MethodGet:
			n.deviceWrites = append(n.deviceWrites, decodeJSONBody(t, r))
			if r.Method == http.MethodPost {
				w.WriteHeader(http.StatusCreated)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"id": uuid.New(), "name": "device"})
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}
}

// writePlatforms answers a platform list filtered by exact name, naming the
// manufacturer a platform is limited to.
func (n *platformNautobot) writePlatforms(w http.ResponseWriter, name string) {
	results := []map[string]any{}
	if id, ok := n.platforms[name]; ok {
		platform := map[string]any{"id": id, "name": name, "display": name, "manufacturer": nil}
		if limit, limited := n.limits[name]; limited {
			platform["manufacturer"] = map[string]any{"id": limit}
		}
		results = append(results, platform)
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"count": len(results), "results": results})
}

// writePlatform answers a platform read by ID.
func (n *platformNautobot) writePlatform(w http.ResponseWriter, id string) {
	for name, platformID := range n.platforms {
		if platformID.String() == id {
			_ = json.NewEncoder(w).Encode(map[string]any{"id": platformID, "name": name, "display": name})
			return
		}
	}
	w.WriteHeader(http.StatusNotFound)
}

func decodeJSONBody(t *testing.T, r *http.Request) map[string]any {
	t.Helper()
	body := map[string]any{}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		t.Errorf("decode %s %s body: %v", r.Method, r.URL.Path, err)
	}
	return body
}

// sentRef returns the JSON a write sent for a reference field, "" when the
// write left the field out.
func sentRef(t *testing.T, body map[string]any, field string) string {
	t.Helper()
	value, ok := body[field]
	if !ok || value == nil {
		return ""
	}
	blob, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal %s: %v", field, err)
	}
	return string(blob)
}

// platformExporter wires an exporter whose cache resolves every device
// reference offline to the fake Nautobot.
func platformExporter(t *testing.T, n *platformNautobot) (*Exporter, func()) {
	t.Helper()
	e, cleanup := newExporterWithServer(t, n.handler(t))
	seedDeviceRefs(t, e)
	return e, cleanup
}

// nvidiaDefaults is the manufacturer map the default-platform tests use.
func nvidiaDefaults(t *testing.T) PlatformDefaults {
	t.Helper()
	defaults, err := NewPlatformDefaults(map[string]string{"NVIDIA": "Cumulus Linux"})
	if err != nil {
		t.Fatalf("NewPlatformDefaults() error = %v", err)
	}
	return defaults
}

// remoteDevice returns a Nautobot device recording the given platform, none
// for uuid.Nil.
func remoteDevice(t *testing.T, platform uuid.UUID) *nautobotapi.Device {
	t.Helper()
	raw := `{}`
	if platform != uuid.Nil {
		raw = fmt.Sprintf(`{"platform": {"id": %q}}`, platform)
	}
	var device nautobotapi.Device
	if err := json.Unmarshal([]byte(raw), &device); err != nil {
		t.Fatalf("unmarshal remote device: %v", err)
	}
	return &device
}

// heldDevice returns the device Nautobot holds for newMappableDevice, on the
// references seedDeviceRefs caches and the given platform, none for
// uuid.Nil, so a comparison finds no change but the platform.
func heldDevice(t *testing.T, e *Exporter, platform uuid.UUID) *nautobotapi.Device {
	t.Helper()
	ref := func(id uuid.UUID) map[string]any { return map[string]any{"id": id} }
	held := map[string]any{
		"device_type": ref(e.Cache.deviceTypes["hpe-dl380"].ID),
		"location":    ref(e.Cache.locations["DC1"].ID),
		"status":      ref(e.Cache.statuses["Active"].ID),
		"role":        ref(e.Cache.roles["Compute"].ID),
	}
	if platform != uuid.Nil {
		held["platform"] = ref(platform)
	}
	blob, err := json.Marshal(held)
	if err != nil {
		t.Fatalf("marshal held device: %v", err)
	}
	var device nautobotapi.Device
	if err := json.Unmarshal(blob, &device); err != nil {
		t.Fatalf("unmarshal held device: %v", err)
	}
	return &device
}

// mergeMapper is newCrudMapper with the NVIDIA default, as Load gives its
// mapper the export's defaults.
func mergeMapper(t *testing.T, e *Exporter) *DeviceMapper {
	t.Helper()
	mapper := newCrudMapper(e)
	mapper.defaults.DefaultPlatforms = nvidiaDefaults(t)
	return mapper
}

// platformRows returns the platform rows compareDeviceFields lists for a
// device merged onto the remote one.
func platformRows(device *devicetypes.CaniDeviceType, remote *nautobotapi.Device, mapper *DeviceMapper) []FieldDiff {
	return mapper.platformPlan(device, remote).diffs(remote, mapper.cache)
}

// TestCreateDevice_SendsThePlatformNautobotHoldsAndListsItOnce verifies a
// device's platform reaches the create request as the ID of the platform
// Nautobot holds by that name, and that a second device asks Nautobot nothing
// more and creates no platform.
//
// Why it matters: Fabric Lifecycle refuses a switch without a platform, and a
// re-export must not create a second platform of the same name.
// Inputs: Nautobot holding "Cumulus Linux"; two devices recording it.
// Outputs: both device creates name that platform's ID, one platform list and
// no platform create.
// Data choice: two devices make the cache hit observable as a list count.
func TestCreateDevice_SendsThePlatformNautobotHoldsAndListsItOnce(t *testing.T) {
	// Arrange.
	n := newPlatformNautobot()
	cumulus := uuid.New()
	n.platforms["Cumulus Linux"] = cumulus
	e, cleanup := platformExporter(t, n)
	defer cleanup()
	result := &LoadResult{}

	// Act.
	for _, name := range []string{"sw-leaf-001", "sw-leaf-002"} {
		device := newMappableDevice(name)
		device.Platform = "Cumulus Linux"
		if err := e.createDevice(context.Background(), device, newCrudMapper(e), result); err != nil {
			t.Fatalf("createDevice(%s) error = %v", name, err)
		}
	}

	// Assert.
	if len(n.deviceWrites) != 2 {
		t.Fatalf("device creates = %d, want 2", len(n.deviceWrites))
	}
	for i, body := range n.deviceWrites {
		if ref := sentRef(t, body, "platform"); !strings.Contains(ref, cumulus.String()) {
			t.Errorf("device create %d platform = %s, want a reference to %s", i, ref, cumulus)
		}
	}
	if n.platformLists != 1 || len(n.platformPosts) != 0 {
		t.Errorf("platform lists = %d, creates = %d; want 1 and 0", n.platformLists, len(n.platformPosts))
	}
}

// TestGetPlatform_CreatesAMissingPlatformAnyManufacturerMayUse verifies that
// with create_platforms on, a platform Nautobot lacks is created once, with
// no manufacturer, and then served from the cache.
//
// Why it matters: an empty Nautobot holds no platform at all, so the first
// export must create the one its switches need; and Nautobot reads a
// platform's manufacturer as a limit, so one tied to the first switch's
// manufacturer would make it refuse every other manufacturer's switch.
// Inputs: Nautobot holding no platform; two lookups of "Cumulus Linux".
// Outputs: one platform create carrying that name and no manufacturer, and
// the same platform ID from both lookups.
// Data choice: two lookups make the cache hit observable as a create count.
func TestGetPlatform_CreatesAMissingPlatformAnyManufacturerMayUse(t *testing.T) {
	// Arrange.
	n := newPlatformNautobot()
	e, cleanup := platformExporter(t, n)
	defer cleanup()
	e.Cache.SetCreatePlatforms(true)

	// Act.
	first, err := e.Cache.GetPlatform("Cumulus Linux")
	if err != nil {
		t.Fatalf("GetPlatform() error = %v", err)
	}
	second, err := e.Cache.GetPlatform("Cumulus Linux")
	if err != nil {
		t.Fatalf("second GetPlatform() error = %v", err)
	}

	// Assert.
	if len(n.platformPosts) != 1 {
		t.Fatalf("platform creates = %d, want 1", len(n.platformPosts))
	}
	post := n.platformPosts[0]
	if post["name"] != "Cumulus Linux" || sentRef(t, post, "manufacturer") != "" {
		t.Errorf("platform create = %v, want name Cumulus Linux and no manufacturer", post)
	}
	if first.ID != n.platforms["Cumulus Linux"] || second.ID != first.ID {
		t.Errorf("platform IDs = %s, %s; want both %s", first.ID, second.ID, n.platforms["Cumulus Linux"])
	}
}

// TestGetPlatform_DryRunPlansTheCreate verifies a dry run plans a missing
// platform instead of creating it.
//
// Why it matters: a dry run previews the platforms an export would create and
// must write nothing.
// Inputs: Nautobot holding no platform; a dry-run lookup of "Cumulus Linux"
// with create_platforms on.
// Outputs: a planned platform with no ID, and no platform create.
// Data choice: the same setup as the creating test, so the dry-run option is
// the only difference.
func TestGetPlatform_DryRunPlansTheCreate(t *testing.T) {
	// Arrange.
	n := newPlatformNautobot()
	e, cleanup := platformExporter(t, n)
	defer cleanup()
	e.Cache.SetCreatePlatforms(true)
	e.Cache.SetDryRun(true)

	// Act.
	planned, err := e.Cache.GetPlatform("Cumulus Linux")

	// Assert.
	if err != nil || !planned.Planned || planned.ID != uuid.Nil {
		t.Errorf("GetPlatform() = %+v, %v; want a planned platform with no ID", planned, err)
	}
	if len(n.platformPosts) != 0 {
		t.Errorf("platform creates = %d, want 0", len(n.platformPosts))
	}
}

// TestSetDevicePlatform_LeavesAMissingPlatformOffWhenItMayNotCreate verifies
// that with create_platforms off a missing platform is left off the request,
// warned about and counted, and the device is still written.
//
// Why it matters: a platform the export may not create must cost the device
// its platform, not the device, and the loss must show in the summary.
// Inputs: Nautobot without "Cumulus Linux", create_platforms off, and a device
// recording it.
// Outputs: a device create without a platform, no platform create,
// PlatformsSkipped == 1 and a lossy count of 1.
// Data choice: the device records its own platform, so no default applies.
func TestSetDevicePlatform_LeavesAMissingPlatformOffWhenItMayNotCreate(t *testing.T) {
	// Arrange.
	n := newPlatformNautobot()
	e, cleanup := platformExporter(t, n)
	defer cleanup()
	device := newMappableDevice("sw-leaf-001")
	device.Platform = "Cumulus Linux"
	result := &LoadResult{}

	// Act.
	err := e.createDevice(context.Background(), device, newCrudMapper(e), result)

	// Assert.
	if err != nil {
		t.Fatalf("createDevice() error = %v", err)
	}
	if len(n.deviceWrites) != 1 || sentRef(t, n.deviceWrites[0], "platform") != "" {
		t.Errorf("device creates = %v, want one without a platform", n.deviceWrites)
	}
	if len(n.platformPosts) != 0 || result.PlatformsSkipped != 1 || lossyExportCount(result) != 1 {
		t.Errorf("platform creates = %d, PlatformsSkipped = %d, lossy = %d; want 0, 1 and 1",
			len(n.platformPosts), result.PlatformsSkipped, lossyExportCount(result))
	}
}

// TestSetDevicePlatform_SendsALimitedPlatformOnlyToItsManufacturer verifies
// that a platform Nautobot limits to a manufacturer reaches the create of a
// device whose type that manufacturer makes, and is left off, warned about
// and counted for a device of another manufacturer's type.
//
// Why it matters: Nautobot refuses the whole device write when its platform
// is limited to another manufacturer, so sending it would lose the device,
// not just its platform.
// Inputs: Nautobot holding "Cumulus Linux" limited to NVIDIA; one device of
// an NVIDIA device type and one of a Mellanox device type, both recording
// that platform.
// Outputs: both devices created, the first with the platform and the second
// without; PlatformsSkipped == 1.
// Data choice: NVIDIA and Mellanox both map to Cumulus Linux by default,
// which is how one platform name meets two manufacturers.
func TestSetDevicePlatform_SendsALimitedPlatformOnlyToItsManufacturer(t *testing.T) {
	// Arrange.
	n := newPlatformNautobot()
	cumulus, nvidia, mellanox := uuid.New(), uuid.New(), uuid.New()
	n.platforms["Cumulus Linux"], n.limits["Cumulus Linux"] = cumulus, nvidia
	e, cleanup := platformExporter(t, n)
	defer cleanup()
	for slug, maker := range map[string]uuid.UUID{"nvidia-sn5600": nvidia, "mellanox-sn2100": mellanox} {
		typeID := uuid.New()
		e.Cache.deviceTypes[slug] = &CachedItem{ID: typeID, Name: slug}
		n.makers[typeID] = maker
	}
	result := &LoadResult{}

	// Act.
	for _, slug := range []string{"nvidia-sn5600", "mellanox-sn2100"} {
		device := newMappableDevice(slug)
		device.Slug, device.Platform = slug, "Cumulus Linux"
		if err := e.createDevice(context.Background(), device, newCrudMapper(e), result); err != nil {
			t.Fatalf("createDevice(%s) error = %v", slug, err)
		}
	}

	// Assert.
	if len(n.deviceWrites) != 2 {
		t.Fatalf("device creates = %d, want 2", len(n.deviceWrites))
	}
	if ref := sentRef(t, n.deviceWrites[0], "platform"); !strings.Contains(ref, cumulus.String()) {
		t.Errorf("NVIDIA device platform = %s, want a reference to %s", ref, cumulus)
	}
	if ref := sentRef(t, n.deviceWrites[1], "platform"); ref != "" || result.PlatformsSkipped != 1 {
		t.Errorf("Mellanox device platform = %s, PlatformsSkipped = %d; want none and 1", ref, result.PlatformsSkipped)
	}
}

// TestChoosePlatform_DefaultsOnlyASwitchOrUnclassifiedDevice verifies which
// devices take their manufacturer's default platform.
//
// Why it matters: the library classifies InfiniBand switches, the UFM
// appliance and chassis trays too, and none of them runs the Ethernet switch
// operating system their manufacturer's default names.
// Inputs: NVIDIA devices of each kind, an NVIDIA device with its own
// platform, an HPE server and a longer manufacturer name, against the map
// NVIDIA -> Cumulus Linux.
// Outputs: the default for the switch, the unclassified device and the
// manufacturer written in another case; the device's own platform; nothing
// for the rest.
// Data choice: one manufacturer isolates the type, bay and name rules.
func TestChoosePlatform_DefaultsOnlyASwitchOrUnclassifiedDevice(t *testing.T) {
	defaults := nvidiaDefaults(t)
	cases := []struct {
		name   string
		device devicetypes.CaniDeviceType
		want   platformChoice
	}{
		{"switch", devicetypes.CaniDeviceType{Manufacturer: "NVIDIA", Type: devicetypes.TypeSwitch}, platformChoice{"Cumulus Linux", true}},
		{"unclassified", devicetypes.CaniDeviceType{Manufacturer: "NVIDIA"}, platformChoice{"Cumulus Linux", true}},
		{"case and spaces", devicetypes.CaniDeviceType{Manufacturer: " nvidia "}, platformChoice{"Cumulus Linux", true}},
		{"own platform", devicetypes.CaniDeviceType{Manufacturer: "NVIDIA", Platform: "Cumulus Linux 5.9"}, platformChoice{"Cumulus Linux 5.9", false}},
		{"hsn switch", devicetypes.CaniDeviceType{Manufacturer: "NVIDIA", Type: devicetypes.TypeHsnSwitch}, platformChoice{}},
		{"mgmt switch", devicetypes.CaniDeviceType{Manufacturer: "NVIDIA", Type: devicetypes.TypeMgmtSwitch}, platformChoice{}},
		{"bay parent", devicetypes.CaniDeviceType{Manufacturer: "NVIDIA", SubdeviceRole: "parent"}, platformChoice{}},
		{"server", devicetypes.CaniDeviceType{Manufacturer: "HPE", Type: devicetypes.TypeNode}, platformChoice{}},
		{"longer name", devicetypes.CaniDeviceType{Manufacturer: "NVIDIA Corporation"}, platformChoice{}},
	}
	for _, tc := range cases {
		if got := choosePlatform(&tc.device, defaults); got != tc.want {
			t.Errorf("%s: choosePlatform() = %+v, want %+v", tc.name, got, tc.want)
		}
	}
}

// TestNewPlatformDefaults_RefusesManufacturersThatDifferOnlyInCase verifies
// two configured manufacturer names that match the same devices are refused.
//
// Why it matters: lookups ignore case, so which of the two platforms a device
// got would depend on map order.
// Inputs: NVIDIA -> Cumulus Linux and nvidia -> SONiC.
// Outputs: an error naming both keys.
// Data choice: two different platforms make the ambiguity real.
func TestNewPlatformDefaults_RefusesManufacturersThatDifferOnlyInCase(t *testing.T) {
	_, err := NewPlatformDefaults(map[string]string{"NVIDIA": "Cumulus Linux", "nvidia": "SONiC"})
	if err == nil || !strings.Contains(err.Error(), `"NVIDIA"`) || !strings.Contains(err.Error(), `"nvidia"`) {
		t.Errorf("NewPlatformDefaults() error = %v, want one naming both keys", err)
	}
}

// TestUpdateDevice_DefaultFillsOnlyAnEmptyPlatform verifies a --merge PATCH
// sends a manufacturer default only to a device without a platform in
// Nautobot, while a device's own platform replaces Nautobot's.
//
// Why it matters: a platform set in Nautobot by hand must survive a merge that
// only has a guess, but an operator's --platform is authoritative.
// Inputs: Nautobot holding "Cumulus Linux" and "SONiC"; an unclassified
// NVIDIA device merged onto a device on SONiC, then onto one without a
// platform; then the device with its own "Cumulus Linux" onto one on SONiC.
// Outputs: no platform in the first PATCH, Cumulus Linux in the second and
// third.
// Data choice: the same remote platform in the first and third PATCH isolates
// the device's own platform as what overrides it.
func TestUpdateDevice_DefaultFillsOnlyAnEmptyPlatform(t *testing.T) {
	// Arrange.
	n := newPlatformNautobot()
	cumulus, sonic := uuid.New(), uuid.New()
	n.platforms["Cumulus Linux"], n.platforms["SONiC"] = cumulus, sonic
	e, cleanup := platformExporter(t, n)
	defer cleanup()
	e.Options.DefaultPlatforms = nvidiaDefaults(t)
	device := newMappableDevice("sw-leaf-001")
	device.Manufacturer = "NVIDIA"
	result := &LoadResult{}

	// Act.
	for _, step := range []struct {
		own    string
		remote uuid.UUID
	}{{"", sonic}, {"", uuid.Nil}, {"Cumulus Linux", sonic}} {
		device.Platform = step.own
		if err := e.updateDevice(context.Background(), device, uuid.New(), remoteDevice(t, step.remote), newCrudMapper(e), result); err != nil {
			t.Fatalf("updateDevice(own %q) error = %v", step.own, err)
		}
	}

	// Assert.
	if len(n.deviceWrites) != 3 {
		t.Fatalf("device PATCHes = %d, want 3", len(n.deviceWrites))
	}
	if ref := sentRef(t, n.deviceWrites[0], "platform"); ref != "" {
		t.Errorf("default onto SONiC sent platform %s, want none", ref)
	}
	for i := 1; i < 3; i++ {
		if ref := sentRef(t, n.deviceWrites[i], "platform"); !strings.Contains(ref, cumulus.String()) {
			t.Errorf("PATCH %d platform = %s, want a reference to %s", i, ref, cumulus)
		}
	}
}

// TestComparePlatform_ReportsWhatAMergeWouldWrite verifies the --merge diff
// lists the platform exactly when the PATCH would send one.
//
// Why it matters: a device is only PATCHed when the diff lists a change, so a
// missing row would leave the platform unsent, and an extra one would report a
// change that never happens.
// Inputs: Nautobot holding "Cumulus Linux" and "SONiC"; an NVIDIA device with
// its own platform, with the default, and an HPE server, each against a
// remote device on SONiC, on Cumulus Linux or without a platform.
// Outputs: rows only for an own platform Nautobot does not hold and for a
// default onto a device without one.
// Data choice: cached platforms keep the comparison offline; the fake server
// fails any request.
func TestComparePlatform_ReportsWhatAMergeWouldWrite(t *testing.T) {
	// Arrange.
	n := newPlatformNautobot()
	e, cleanup := platformExporter(t, n)
	defer cleanup()
	cumulus, sonic := uuid.New(), uuid.New()
	e.Cache.platforms["Cumulus Linux"] = &CachedItem{ID: cumulus, Name: "Cumulus Linux"}
	e.Cache.platforms["SONiC"] = &CachedItem{ID: sonic, Name: "SONiC"}
	mapper := NewDeviceMapper(e.Cache, &MapperOpts{DefaultPlatforms: nvidiaDefaults(t)})
	own := &devicetypes.CaniDeviceType{Manufacturer: "NVIDIA", Platform: "Cumulus Linux"}
	defaulted := &devicetypes.CaniDeviceType{Manufacturer: "NVIDIA"}
	server := &devicetypes.CaniDeviceType{Manufacturer: "HPE", Type: devicetypes.TypeNode}
	cases := []struct {
		name   string
		device *devicetypes.CaniDeviceType
		remote uuid.UUID
		want   []FieldDiff
	}{
		{"own, held", own, cumulus, nil},
		{"own, other", own, sonic, []FieldDiff{{Field: "platform", LocalVal: "Cumulus Linux", RemoteVal: "SONiC"}}},
		{"default, other", defaulted, sonic, nil},
		{"default, none", defaulted, uuid.Nil, []FieldDiff{{Field: "platform", LocalVal: "Cumulus Linux", RemoteVal: "(none)"}}},
		{"none", server, sonic, nil},
	}

	for _, tc := range cases {
		// Act.
		got := platformRows(tc.device, remoteDevice(t, tc.remote), mapper)

		// Assert.
		if fmt.Sprint(got) != fmt.Sprint(tc.want) {
			t.Errorf("%s: platform rows = %v, want %v", tc.name, got, tc.want)
		}
	}
}

// TestComparePlatform_ListsOnlyAPlatformThePatchCanSend verifies the --merge
// diff lists a platform only when the PATCH would send it, and creates none
// to find out.
//
// Why it matters: a device is PATCHed whenever its diff lists a change, so a
// platform the PATCH must leave off would PATCH the device on every --merge
// without ever setting the platform.
// Inputs: a device without a platform in Nautobot, taking the NVIDIA default
// or recording Cumulus Linux itself; Nautobot lacking Cumulus Linux with
// create_platforms off or on, or holding it limited to a manufacturer that
// makes no device type here.
// Outputs: a row only where create_platforms may create the platform, and no
// platform created.
// Data choice: one device and one platform name leave what Nautobot holds
// and allows as the only difference between cases.
func TestComparePlatform_ListsOnlyAPlatformThePatchCanSend(t *testing.T) {
	cases := []struct {
		name    string
		own     string
		create  bool
		limited bool
		want    []FieldDiff
	}{
		{"missing, creation off", "", false, false, nil},
		{"missing, creation on", "", true, false, []FieldDiff{{Field: "platform", LocalVal: "Cumulus Linux", RemoteVal: "(none)"}}},
		{"default, limited", "", true, true, nil},
		{"own, limited", "Cumulus Linux", true, true, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange.
			n := newPlatformNautobot()
			if tc.limited {
				n.platforms["Cumulus Linux"], n.limits["Cumulus Linux"] = uuid.New(), uuid.New()
			}
			e, cleanup := platformExporter(t, n)
			defer cleanup()
			e.Cache.SetCreatePlatforms(tc.create)
			device := newMappableDevice("sw-leaf-001")
			device.Manufacturer, device.Platform = "NVIDIA", tc.own

			// Act.
			got := platformRows(device, heldDevice(t, e, uuid.Nil), mergeMapper(t, e))

			// Assert.
			if fmt.Sprint(got) != fmt.Sprint(tc.want) || len(n.platformPosts) != 0 {
				t.Errorf("platform rows = %v, creates = %d; want %v and 0", got, len(n.platformPosts), tc.want)
			}
		})
	}
}

// TestCompareForMerge_NotesAnUnsendablePlatformOnEveryRun verifies a --merge
// of a device whose platform cannot be sent, and whose other fields Nautobot
// already holds, lists no change but notes the platform on every run.
//
// Why it matters: the platform alone must not PATCH the device again on
// every run, yet every run must report that the platform did not arrive.
// Inputs: Nautobot holding the device as the inventory has it, without a
// platform, and Cumulus Linux limited to a manufacturer that makes no device
// type here; the device records Cumulus Linux; three --merge comparisons.
// Outputs: no change and PlatformsSkipped == 1 on each run.
// Data choice: a remote device matching every other field leaves the
// platform as the only possible change.
func TestCompareForMerge_NotesAnUnsendablePlatformOnEveryRun(t *testing.T) {
	// Arrange.
	n := newPlatformNautobot()
	n.platforms["Cumulus Linux"], n.limits["Cumulus Linux"] = uuid.New(), uuid.New()
	e, cleanup := platformExporter(t, n)
	defer cleanup()
	device := newMappableDevice("sw-leaf-001")
	device.Platform = "Cumulus Linux"
	remote := heldDevice(t, e, uuid.Nil)

	for run := 1; run <= 3; run++ {
		// Act.
		result := &LoadResult{}
		diffs := e.compareForMerge(device, remote, newCrudMapper(e), result)

		// Assert.
		if len(diffs) != 0 || result.PlatformsSkipped != 1 {
			t.Errorf("run %d: diffs = %v, PlatformsSkipped = %d; want none and 1", run, diffs, result.PlatformsSkipped)
		}
	}
}

// TestUpdateDevice_LeavesAnUnsendablePlatformOffAndNotesItOnce verifies a
// --merge that PATCHes a device for another field leaves off a platform it
// cannot send and counts it once.
//
// Why it matters: the comparison has already noted the platform, so the
// PATCH noting it again would count one platform twice.
// Inputs: Cumulus Linux limited as above; a device recording it, with a
// serial Nautobot does not hold; its comparison and the PATCH that follows.
// Outputs: a serial row only; one PATCH carrying the serial and no platform;
// PlatformsSkipped == 1.
// Data choice: the serial is a field the PATCH sends on its own, so the
// device is written without the platform.
func TestUpdateDevice_LeavesAnUnsendablePlatformOffAndNotesItOnce(t *testing.T) {
	// Arrange.
	n := newPlatformNautobot()
	n.platforms["Cumulus Linux"], n.limits["Cumulus Linux"] = uuid.New(), uuid.New()
	e, cleanup := platformExporter(t, n)
	defer cleanup()
	device := newMappableDevice("sw-leaf-001")
	device.Platform, device.Serial = "Cumulus Linux", "SN-001"
	remote := heldDevice(t, e, uuid.Nil)
	mapper := newCrudMapper(e)
	result := &LoadResult{}

	// Act.
	diffs := e.compareForMerge(device, remote, mapper, result)
	err := e.updateDevice(context.Background(), device, uuid.New(), remote, mapper, result)

	// Assert.
	if err != nil {
		t.Fatalf("updateDevice() error = %v", err)
	}
	if want := []FieldDiff{{Field: "serial", LocalVal: "SN-001"}}; fmt.Sprint(diffs) != fmt.Sprint(want) {
		t.Errorf("diffs = %v, want %v", diffs, want)
	}
	if len(n.deviceWrites) != 1 || n.deviceWrites[0]["serial"] != "SN-001" || sentRef(t, n.deviceWrites[0], "platform") != "" {
		t.Errorf("device PATCHes = %v, want one with the serial and no platform", n.deviceWrites)
	}
	if result.PlatformsSkipped != 1 {
		t.Errorf("PlatformsSkipped = %d, want 1", result.PlatformsSkipped)
	}
}

// TestComparePlatform_NamesAPlatformThisRunHasNotRead verifies the --merge
// diff names the platform Nautobot holds on a device even when this run has
// not looked it up, reading it once.
//
// Why it matters: a platform set on a device by hand is one no lookup of the
// run has met, and a bare UUID in the diff tells the operator nothing.
// Inputs: Nautobot holding "Cumulus Linux" and "SONiC", nothing cached; a
// device recording Cumulus Linux compared twice with one on SONiC.
// Outputs: a row naming SONiC both times, and one read of SONiC.
// Data choice: comparing twice makes the cached name observable as a read
// count.
func TestComparePlatform_NamesAPlatformThisRunHasNotRead(t *testing.T) {
	// Arrange.
	n := newPlatformNautobot()
	sonic := uuid.New()
	n.platforms["Cumulus Linux"], n.platforms["SONiC"] = uuid.New(), sonic
	e, cleanup := platformExporter(t, n)
	defer cleanup()
	device := newMappableDevice("sw-leaf-001")
	device.Platform = "Cumulus Linux"
	mapper := newCrudMapper(e)
	want := []FieldDiff{{Field: "platform", LocalVal: "Cumulus Linux", RemoteVal: "SONiC"}}

	for i := 1; i <= 2; i++ {
		// Act.
		got := platformRows(device, heldDevice(t, e, sonic), mapper)

		// Assert.
		if fmt.Sprint(got) != fmt.Sprint(want) {
			t.Errorf("comparison %d: platform rows = %v, want %v", i, got, want)
		}
	}
	if n.platformReads != 1 {
		t.Errorf("platform reads = %d, want 1", n.platformReads)
	}
}
