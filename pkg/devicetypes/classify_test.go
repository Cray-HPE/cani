package devicetypes

import (
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestSuggestTypesCompoundName(t *testing.T) {
	// Register a device type that should match "dl360gen11" via sub-token
	// decomposition: "dl360" matches a token in the slug.
	RegisterDeviceType(CaniDeviceType{
		Slug:         "test-dl360-gen11-8sff",
		Model:        "ProLiant DL360 Gen11 8SFF",
		Manufacturer: "HPE",
		Type:         "blade",
	})
	defer func() {
		delete(allDeviceTypes, "test-dl360-gen11-8sff")
	}()

	device := UnclassifiedDevice{
		Name:       "dl360gen11",
		DeviceType: "compute",
	}
	results := SuggestTypes(device, 8)
	if len(results) == 0 {
		t.Fatal("SuggestTypes returned 0 results for dl360gen11, want >= 1")
	}

	found := false
	for _, r := range results {
		if r.Slug == "test-dl360-gen11-8sff" {
			found = true
			if r.Score < 30 {
				t.Errorf("test-dl360-gen11-8sff score = %d, want >= 30", r.Score)
			}
			break
		}
	}
	if !found {
		t.Errorf("expected test-dl360-gen11-8sff in results, got %v", results)
	}
}

func TestSuggestTypesMgmtSwitchFallback(t *testing.T) {
	// Register a management switch device type.
	RegisterDeviceType(CaniDeviceType{
		Slug:         "test-aruba-2930f",
		Model:        "Aruba 2930F 48G 4SFP+",
		Manufacturer: "HPE",
		Type:         "mgmt-switch",
	})
	defer func() {
		delete(allDeviceTypes, "test-aruba-2930f")
	}()

	// "mgmtsw0" has no direct text match but HardwareType "mgmt_switch"
	// should trigger the hardware-type fallback.
	device := UnclassifiedDevice{
		Name:       "mgmtsw0",
		DeviceType: "mgmt_switch",
	}
	results := SuggestTypes(device, 8)
	if len(results) == 0 {
		t.Fatal("SuggestTypes returned 0 results for mgmtsw0, want >= 1")
	}

	found := false
	for _, r := range results {
		if r.Slug == "test-aruba-2930f" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("expected test-aruba-2930f in fallback results, got %v", results)
	}
}

func TestSuggestTypesFMN(t *testing.T) {
	// Register a device type with FMN in the slug and model.
	RegisterDeviceType(CaniDeviceType{
		Slug:         "test-proliant-dl325-gen11-fmn",
		Model:        "ProLiant DL325 Gen11 FMN",
		Manufacturer: "HPE",
		Type:         "blade",
	})
	defer func() {
		delete(allDeviceTypes, "test-proliant-dl325-gen11-fmn")
	}()

	device := UnclassifiedDevice{
		Name:       "fmn",
		DeviceType: "compute",
	}
	results := SuggestTypes(device, 8)

	found := false
	for _, r := range results {
		if r.Slug == "test-proliant-dl325-gen11-fmn" {
			found = true
			if r.Score < 30 {
				t.Errorf("fmn slug score = %d, want >= 30", r.Score)
			}
			break
		}
	}
	if !found {
		t.Errorf("expected test-proliant-dl325-gen11-fmn in results, got %v", results)
	}
}

func TestNormalizeHardwareType(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"mgmt_switch", "mgmt-switch"},
		{"hsn_switch", "hsn-switch"},
		{"compute", "compute"},
		{"cabinet-pdu", "cabinet-pdu"},
		{"", ""},
	}
	for _, tt := range tests {
		got := normalizeHardwareType(tt.input)
		if got != tt.want {
			t.Errorf("normalizeHardwareType(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestCollectQueriesDecomposition(t *testing.T) {
	device := UnclassifiedDevice{
		Name:       "dl360gen11",
		DeviceType: "compute",
	}
	queries := collectQueries(device)

	// Should contain the original name plus decomposed sub-tokens.
	wantPresent := map[string]bool{
		"dl360gen11": true,
		"dl360":      true,
		"gen11":      true,
		"compute":    true,
	}

	got := make(map[string]bool)
	for _, q := range queries {
		got[q] = true
	}

	for want := range wantPresent {
		if !got[want] {
			t.Errorf("collectQueries missing expected query %q, got %v", want, queries)
		}
	}
}

func TestRelatedHardwareTypes(t *testing.T) {
	tests := []struct {
		input string
		want  int // minimum number of related types
	}{
		{"compute", 2},
		{"blade", 1},
		{"node", 1},
		{"mgmt-switch", 1},
		{"switch", 1},
		{"chassis", 0},
	}
	for _, tt := range tests {
		got := relatedHardwareTypes(tt.input)
		if len(got) < tt.want {
			t.Errorf("relatedHardwareTypes(%q) returned %d types, want >= %d", tt.input, len(got), tt.want)
		}
	}
}

// ---------- hardwareTypeFallback ----------

func TestHardwareTypeFallbackReturns(t *testing.T) {
	// Register a device with matching HardwareType so the fallback has data.
	RegisterDeviceType(CaniDeviceType{
		Slug:         "test-hwfb-blade",
		Model:        "Test Blade",
		Manufacturer: "TestCo",
		Type:         TypeBlade,
	})
	defer func() {
		delete(allDeviceTypes, "test-hwfb-blade")
		delete(deviceTypesByPartNum, "")
	}()

	slugs := hardwareTypeFallback("blade", 10)
	if len(slugs) == 0 {
		t.Error("hardwareTypeFallback(\"blade\", 10) returned 0 slugs, want > 0")
	}
}

func TestHardwareTypeFallbackZeroMax(t *testing.T) {
	slugs := hardwareTypeFallback("blade", 0)
	if len(slugs) != 0 {
		t.Errorf("expected 0 slugs with max=0, got %d", len(slugs))
	}
}

// ---------- FindUnclassifiedDevices ----------

// TestFindUnclassifiedDevices verifies FindUnclassifiedDevices returns only
// devices lacking both a Slug and a Model, sorted by name, and skips nil
// entries.
//
// Why it matters: the interactive classifier operates on devices that cannot be
// matched to a CaniType, so the scan must select exactly those (no slug and no
// model) and present them deterministically.
// Inputs: an inventory with one unclassified device ("zeta"), one classified by
// slug, one classified by model, and a nil map entry. Outputs: a single summary
// for "zeta".
// Data choice: covering both classification escape hatches (slug-set and
// model-set) plus a nil entry proves each skip branch; a lone qualifying device
// keeps the expected result unambiguous.
func TestFindUnclassifiedDevices(t *testing.T) {
	inv := NewInventory()
	uID := uuid.New()
	inv.Devices[uID] = &CaniDeviceType{ID: uID, Name: "zeta"}
	inv.Devices[uuid.New()] = &CaniDeviceType{Name: "has-slug", Slug: "x"}
	inv.Devices[uuid.New()] = &CaniDeviceType{Name: "has-model", Model: "m"}
	inv.Devices[uuid.New()] = nil

	got := FindUnclassifiedDevices(inv)
	if len(got) != 1 {
		t.Fatalf("expected 1 unclassified device, got %d: %+v", len(got), got)
	}
	if got[0].Name != "zeta" || got[0].ID != uID {
		t.Errorf("unclassified device = %+v, want name zeta id %v", got[0], uID)
	}
}

// TestFindUntypedDevicesIncludesADeviceThatKeepsAModel verifies
// FindUntypedDevices returns every device with no Slug, with or without a
// Model, sorted by name, and carries the model on its summary.
//
// Why it matters: a sheet that says "XD670 8x H200 SXM" leaves a device with
// that label as its model and no type from the library, so no ports and no
// bays. The classify command is how such a device gets a type, and the model
// ranks its suggestions; a worklist of devices with no model never offered
// it.
// Inputs: an inventory with a device that has neither slug nor model, one
// that keeps a label as its model, one with a slug, and a nil map entry.
// Outputs: the two without a slug in name order, the label on its summary,
// while FindUnclassifiedDevices still returns the first alone.
// Data choice: both finders read one inventory, so the labelled device is
// all that tells them apart, and the strict-mode warning and DEV005, which
// use the narrower one, are shown to keep their meaning.
func TestFindUntypedDevicesIncludesADeviceThatKeepsAModel(t *testing.T) {
	inv := NewInventory()
	bareID, labelledID := uuid.New(), uuid.New()
	inv.Devices[bareID] = &CaniDeviceType{ID: bareID, Name: "bare"}
	inv.Devices[labelledID] = &CaniDeviceType{ID: labelledID, Name: "labelled", Model: "XD670 8x H200 SXM"}
	inv.Devices[uuid.New()] = &CaniDeviceType{Name: "typed", Slug: "hpe-xd670", Model: "XD670"}
	inv.Devices[uuid.New()] = nil

	got := FindUntypedDevices(inv)

	if len(got) != 2 || got[0].ID != bareID || got[1].ID != labelledID {
		t.Fatalf("untyped devices = %+v, want bare then labelled", got)
	}
	if got[1].Model != "XD670 8x H200 SXM" {
		t.Errorf("labelled summary model = %q, want the label, which ranks the suggestions", got[1].Model)
	}
	if unclassified := FindUnclassifiedDevices(inv); len(unclassified) != 1 || unclassified[0].ID != bareID {
		t.Errorf("unclassified devices = %+v, want bare alone", unclassified)
	}
}

// ---------- ApplyDeviceType ----------

// TestApplyDeviceTypeFillsEmptyFields verifies ApplyDeviceType copies template
// fields onto a device only where the device's fields are empty.
//
// Why it matters: classification enriches a discovered device from the library
// without clobbering data the operator already provided, so non-empty fields
// must be preserved while empty ones are filled.
// Inputs: a registered "srv-x" template (model, manufacturer, U-height 2) and a
// device with a pre-set Model "Custom". Outputs: nil error; Slug set from the
// template, Model preserved as "Custom", Manufacturer and UHeight filled.
// Data choice: pre-setting only Model isolates the "keep existing" branch while
// the untouched Manufacturer/UHeight exercise the "fill empty" branches.
func TestApplyDeviceTypeFillsEmptyFields(t *testing.T) {
	resetRegistries()
	RegisterDeviceType(CaniDeviceType{
		Slug:         "srv-x",
		Model:        "ServerX",
		Manufacturer: "Acme",
		UHeight:      2,
	})

	dev := &CaniDeviceType{Name: "node-1", Model: "Custom"}
	if err := ApplyDeviceType(dev, "srv-x"); err != nil {
		t.Fatalf("ApplyDeviceType() unexpected error: %v", err)
	}
	if dev.Slug != "srv-x" {
		t.Errorf("Slug = %q, want %q", dev.Slug, "srv-x")
	}
	if dev.Model != "Custom" {
		t.Errorf("Model = %q, want preserved %q", dev.Model, "Custom")
	}
	if dev.Manufacturer != "Acme" {
		t.Errorf("Manufacturer = %q, want filled %q", dev.Manufacturer, "Acme")
	}
	if dev.UHeight != 2 {
		t.Errorf("UHeight = %d, want filled 2", dev.UHeight)
	}
}

// TestApplyDeviceTypeFillsAnEmptyPlatformOnly verifies ApplyDeviceType copies
// the template's platform onto a device that has none and keeps one the device
// already records.
//
// Why it matters: classifying an imported switch gives it the platform its type
// declares, which the export then sends, but must not replace a platform the
// operator or the source system set.
// Inputs: a registered "sw-x" template with platform "AOS-CX"; a device with no
// platform and a device with "Custom OS". Outputs: "AOS-CX" and "Custom OS".
// Data choice: "Custom OS" is no template's platform, so keeping it proves the
// device's value won.
func TestApplyDeviceTypeFillsAnEmptyPlatformOnly(t *testing.T) {
	resetRegistries()
	RegisterDeviceType(CaniDeviceType{Slug: "sw-x", Model: "SwitchX", Platform: "AOS-CX"})

	for _, tc := range []struct{ have, want string }{{"", "AOS-CX"}, {"Custom OS", "Custom OS"}} {
		dev := &CaniDeviceType{Name: "sw-1", Platform: tc.have}
		if err := ApplyDeviceType(dev, "sw-x"); err != nil {
			t.Fatalf("ApplyDeviceType() unexpected error: %v", err)
		}
		if dev.Platform != tc.want {
			t.Errorf("Platform with %q = %q, want %q", tc.have, dev.Platform, tc.want)
		}
	}
}

// TestApplyDeviceTypeGivesEachDeviceItsOwnInterfaces verifies two devices
// given the same type keep separate interface IDs once the inventory indexes
// them, and that the library template keeps none.
//
// Why it matters: a sheet names many devices with one label, so one classify
// run gives them all the same type. While they shared the template's
// interface specs, each device in turn was re-identified in that shared
// storage and all of them were saved under the last device's IDs, so a cable
// or an address bound to one device's port could name another's.
// Inputs: a registered "srv-x" template with two interfaces and two bare
// devices classified as "srv-x". Outputs: four distinct interface IDs after
// RebuildDerivedState, none of them on the template.
// Data choice: RebuildDerivedState is what stamps the IDs when an inventory
// is saved or loaded, so the test reaches the fault the way a classify run
// does; two interfaces show the whole slice is separate, not its first entry.
func TestApplyDeviceTypeGivesEachDeviceItsOwnInterfaces(t *testing.T) {
	resetRegistries()
	RegisterDeviceType(CaniDeviceType{
		Slug:       "srv-x",
		Model:      "ServerX",
		Interfaces: []InterfaceSpec{{Name: "iLO"}, {Name: "HSN 0"}},
	})
	inv := NewInventory()
	firstID, secondID := uuid.New(), uuid.New()
	inv.Devices[firstID] = &CaniDeviceType{ID: firstID, Name: "gpu01"}
	inv.Devices[secondID] = &CaniDeviceType{ID: secondID, Name: "gpu02"}

	for _, device := range inv.Devices {
		if err := ApplyDeviceType(device, "srv-x"); err != nil {
			t.Fatalf("ApplyDeviceType(%s) unexpected error: %v", device.Name, err)
		}
	}
	inv.RebuildDerivedState()

	owners := make(map[uuid.UUID]string)
	for _, device := range inv.Devices {
		for _, spec := range device.Interfaces {
			if spec.ID == uuid.Nil {
				t.Errorf("%s %q has no ID after the rebuild", device.Name, spec.Name)
			}
			if other, shared := owners[spec.ID]; shared {
				t.Errorf("%s %q shares ID %s with %s", device.Name, spec.Name, spec.ID, other)
			}
			owners[spec.ID] = device.Name + " " + spec.Name
		}
	}
	if len(owners) != 4 {
		t.Errorf("distinct interface IDs = %d, want 4", len(owners))
	}
	tmpl, _ := GetBySlug("srv-x")
	for _, spec := range tmpl.Interfaces {
		if spec.ID != uuid.Nil {
			t.Errorf("template interface %q carries ID %s, want none", spec.Name, spec.ID)
		}
	}
}

// TestApplyDeviceTypeErrors verifies ApplyDeviceType rejects a nil device and
// an unknown slug.
//
// Why it matters: classification must fail loudly on bad inputs rather than
// silently producing a half-populated device.
// Inputs: a nil device pointer; a valid device with slug "ghost" against an
// empty registry. Outputs: ErrNilDevice for the first; a non-nil error
// mentioning the slug for the second.
// Data choice: errors.Is pins the nil case to the sentinel ErrNilDevice, and an
// empty registry guarantees the slug miss.
func TestApplyDeviceTypeErrors(t *testing.T) {
	resetRegistries()
	if err := ApplyDeviceType(nil, "any"); !errors.Is(err, ErrNilDevice) {
		t.Errorf("ApplyDeviceType(nil) error = %v, want ErrNilDevice", err)
	}
	err := ApplyDeviceType(&CaniDeviceType{Name: "d"}, "ghost")
	if err == nil {
		t.Fatal("ApplyDeviceType(unknown slug) should return an error")
	}
	if !strings.Contains(err.Error(), "ghost") {
		t.Errorf("error should mention the slug, got: %v", err)
	}
}
