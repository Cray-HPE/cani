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
	"strings"
	"testing"

	"github.com/Cray-HPE/cani/pkg/devicetypes"
	nautobotapi "github.com/Cray-HPE/cani/pkg/nautobot"
	"github.com/Cray-HPE/cani/pkg/provider/nautobot/transform"
	"github.com/google/uuid"
)

// customFieldDevice is a mappable device with one custom field of each falsy
// kind and a CSM bucket that holds an xname.
func customFieldDevice(name string) *devicetypes.CaniDeviceType {
	dev := newMappableDevice(name)
	dev.CustomFields = map[string]any{"decommissioned": false, "spare_slots": 0, "tier": "gold"}
	dev.ProviderMetadata = map[string]any{"csm": map[string]any{"xname": "x3000c0s1b0"}}
	return dev
}

// deviceRequests names the three device mappers; each returns the
// custom_fields of the request it builds.
var deviceRequests = map[string]func(*DeviceMapper, *devicetypes.CaniDeviceType) (*map[string]*interface{}, error){
	"single create": func(m *DeviceMapper, dev *devicetypes.CaniDeviceType) (*map[string]*interface{}, error) {
		req, err := m.MapToWritableDeviceRequest(dev)
		if err != nil {
			return nil, err
		}
		return req.CustomFields, nil
	},
	"bulk create": func(m *DeviceMapper, dev *devicetypes.CaniDeviceType) (*map[string]*interface{}, error) {
		req, err := m.MapToNautobotDevice(dev)
		if err != nil {
			return nil, err
		}
		return req.CustomFields, nil
	},
	"merge patch": func(m *DeviceMapper, dev *devicetypes.CaniDeviceType) (*map[string]*interface{}, error) {
		req, err := m.MapToPatchRequest(dev, uuid.New())
		if err != nil {
			return nil, err
		}
		return req.CustomFields, nil
	},
}

// assertCustomFields fails unless got carries exactly the want keys with the
// want values.
func assertCustomFields(t *testing.T, got *map[string]*interface{}, want map[string]any) {
	t.Helper()
	if got == nil {
		t.Fatalf("CustomFields = nil, want %v", want)
	}
	if len(*got) != len(want) {
		t.Errorf("CustomFields has %d key(s), want %d: %v", len(*got), len(want), derefCustomFields(got))
	}
	for key, value := range want {
		p, ok := (*got)[key]
		if !ok || p == nil || *p != value {
			t.Errorf("CustomFields[%q] = %v, want %v", key, p, value)
		}
	}
}

func TestDeviceMappers_SendCustomFieldsAndNoProviderMetadata(t *testing.T) {
	want := map[string]any{"decommissioned": false, "spare_slots": 0, "tier": "gold"}
	for name, request := range deviceRequests {
		t.Run(name, func(t *testing.T) {
			// Arrange.
			e, cleanup := newExporterWithServer(t, jsonHandler(new(int), 200, `{}`))
			defer cleanup()
			seedDeviceRefs(t, e)

			// Act.
			fields, err := request(newCrudMapper(e), customFieldDevice("compute-001"))

			// Assert.
			if err != nil {
				t.Fatalf("mapper error = %v", err)
			}
			assertCustomFields(t, fields, want)
		})
	}
}

func TestDeviceMappers_SendAListedProviderKey(t *testing.T) {
	want := map[string]any{"decommissioned": false, "spare_slots": 0, "tier": "gold", "xname": "x3000c0s1b0"}
	for name, request := range deviceRequests {
		t.Run(name, func(t *testing.T) {
			// Arrange.
			e, cleanup := newExporterWithServer(t, jsonHandler(new(int), 200, `{}`))
			defer cleanup()
			seedDeviceRefs(t, e)
			mapper := NewDeviceMapper(e.Cache, &MapperOpts{
				DefaultLocation: "DC1", DefaultStatus: "Active", DefaultRole: "Compute",
				ProviderMetadataFields: []ProviderMetadataField{{Provider: "csm", Key: "xname", CustomField: "xname"}},
			})

			// Act.
			fields, err := request(mapper, customFieldDevice("compute-002"))

			// Assert.
			if err != nil {
				t.Fatalf("mapper error = %v", err)
			}
			assertCustomFields(t, fields, want)
		})
	}
}

func TestMapToWritableRackRequest_SendsCustomFieldsAndTheDevicesHeight(t *testing.T) {
	// Arrange.
	e, cleanup := newExporterWithServer(t, jsonHandler(new(int), 200, `{}`))
	defer cleanup()
	seedDeviceRefs(t, e)
	rack := &devicetypes.CaniDeviceType{
		Name:    "x3000",
		Type:    devicetypes.Rack,
		UHeight: 42,
		ObjectMeta: devicetypes.ObjectMeta{
			Status:       "Active",
			CustomFields: map[string]any{"owner": "ops"},
			ProviderMetadata: map[string]any{
				"u_height": 47, "rack_position": 1, "csm": map[string]any{"xname": "x3000"},
			},
		},
	}

	// Act.
	req, err := newCrudMapper(e).MapToWritableRackRequest(rack)

	// Assert.
	if err != nil {
		t.Fatalf("MapToWritableRackRequest() error = %v", err)
	}
	assertCustomFields(t, req.CustomFields, map[string]any{"owner": "ops"})
	if req.UHeight == nil {
		t.Fatal("UHeight is unset, want 42")
	}
	if *req.UHeight != 42 {
		t.Errorf("UHeight = %d, want 42", *req.UHeight)
	}
}

func TestCompareDeviceFields_ReportsCustomFieldDrift(t *testing.T) {
	// Arrange.
	e, cleanup := newExporterWithServer(t, jsonHandler(new(int), 200, `{}`))
	defer cleanup()
	seedDeviceRefs(t, e)
	mapper := newCrudMapper(e)
	dev := newMappableDevice("compute-004")
	dev.CustomFields = map[string]any{"tier": "gold"}
	remote := &nautobotapi.Device{Name: &dev.Name, CustomFields: nbCF(map[string]any{"tier": "silver"})}

	// Act.
	var found *FieldDiff
	for _, d := range compareDeviceFields(dev, remote, mapper) {
		if d.Field == "custom_field:tier" {
			d := d
			found = &d
		}
	}

	// Assert.
	if found == nil {
		t.Fatal("no diff for custom_field:tier; custom fields are not compared")
	}
	if found.LocalVal != "gold" || found.RemoteVal != "silver" {
		t.Errorf("diff = %q over %q, want gold over silver", found.LocalVal, found.RemoteVal)
	}
}

// providerRoleDevice is a device with no role field whose provider metadata
// holds a role and a location in two buckets and outside any.
func providerRoleDevice(name string) *devicetypes.CaniDeviceType {
	dev := newMappableDevice(name)
	dev.Role = ""
	named := map[string]any{"role": "Storage", "location": "DC9"}
	dev.ProviderMetadata = map[string]any{"csm": named, "nautobot": named, "role": "Storage", "location": "DC9"}
	return dev
}

func TestDeviceMappers_ProviderMetadataSetsNeitherRoleNorLocation(t *testing.T) {
	// Arrange.
	e, cleanup := newExporterWithServer(t, jsonHandler(new(int), 200, `{}`))
	defer cleanup()
	seedDeviceRefs(t, e)
	mapper := newCrudMapper(e)
	wantRole, wantLocation := e.Cache.roles["Compute"].ID, e.Cache.locations["DC1"].ID

	// Act.
	single, singleErr := mapper.MapToWritableDeviceRequest(providerRoleDevice("compute-005"))
	bulk, bulkErr := mapper.MapToNautobotDevice(providerRoleDevice("compute-006"))
	patch, patchErr := mapper.MapToPatchRequest(providerRoleDevice("compute-007"), uuid.New())

	// Assert.
	if singleErr != nil || bulkErr != nil || patchErr != nil {
		t.Fatalf("mapper errors = %v, %v, %v", singleErr, bulkErr, patchErr)
	}
	if role, location := transform.RefUUID(single.Role.Id), transform.RefUUID(single.Location.Id); role != wantRole || location != wantLocation {
		t.Errorf("single create: role = %s, location = %s, want the defaults %s and %s", role, location, wantRole, wantLocation)
	}
	if role, location := transform.RefUUID(bulk.Role.Id), transform.RefUUID(bulk.Location.Id); role != wantRole || location != wantLocation {
		t.Errorf("bulk create: role = %s, location = %s, want the defaults %s and %s", role, location, wantRole, wantLocation)
	}
	if patch.Role == nil || patch.Location == nil {
		t.Fatalf("merge patch: role = %v, location = %v, want both set from the defaults", patch.Role, patch.Location)
	}
	if role, location := transform.RefUUID(patch.Role.Id), transform.RefUUID(patch.Location.Id); role != wantRole || location != wantLocation {
		t.Errorf("merge patch: role = %s, location = %s, want the defaults %s and %s", role, location, wantRole, wantLocation)
	}
	if single.CustomFields != nil || bulk.CustomFields != nil || patch.CustomFields != nil {
		t.Errorf("custom fields = %v, %v, %v, want none", single.CustomFields, bulk.CustomFields, patch.CustomFields)
	}
}

func TestCompareDeviceFields_ProviderMetadataIsNotACustomFieldDiff(t *testing.T) {
	// Arrange.
	e, cleanup := newExporterWithServer(t, jsonHandler(new(int), 200, `{}`))
	defer cleanup()
	seedDeviceRefs(t, e)
	dev := providerRoleDevice("compute-008")
	dev.ProviderMetadata["csm"] = map[string]any{"xname": "x3000c0s1b0"}
	remote := &nautobotapi.Device{Name: &dev.Name}

	// Act.
	diffs := compareDeviceFields(dev, remote, newCrudMapper(e))

	// Assert.
	for _, d := range diffs {
		if strings.HasPrefix(d.Field, "custom_field:") {
			t.Errorf("unexpected diff %s: %q over %q", d.Field, d.LocalVal, d.RemoteVal)
		}
	}
}

func TestCompareDeviceFields_ComparesListedProviderKeys(t *testing.T) {
	// Arrange.
	e, cleanup := newExporterWithServer(t, jsonHandler(new(int), 200, `{}`))
	defer cleanup()
	seedDeviceRefs(t, e)
	mapper := NewDeviceMapper(e.Cache, &MapperOpts{
		DefaultLocation: "DC1", DefaultStatus: "Active", DefaultRole: "Compute",
		ProviderMetadataFields: []ProviderMetadataField{{Provider: "csm", Key: "xname", CustomField: "xname"}},
	})
	dev := newMappableDevice("compute-009")
	dev.ProviderMetadata = map[string]any{"csm": map[string]any{"xname": "x3000c0s1b0", "nid": 1001}}
	customFieldDiffs := func(remoteXname string) []string {
		remote := &nautobotapi.Device{Name: &dev.Name, CustomFields: nbCF(map[string]any{"xname": remoteXname})}
		var fields []string
		for _, d := range compareDeviceFields(dev, remote, mapper) {
			if strings.HasPrefix(d.Field, "custom_field:") {
				fields = append(fields, d.Field)
			}
		}
		return fields
	}

	// Act.
	drifted := customFieldDiffs("x3000c0s9b0")
	settled := customFieldDiffs("x3000c0s1b0")

	// Assert.
	if len(drifted) != 1 || drifted[0] != "custom_field:xname" {
		t.Errorf("remote xname differs: custom-field diffs = %v, want custom_field:xname alone", drifted)
	}
	if len(settled) != 0 {
		t.Errorf("remote xname agrees: custom-field diffs = %v, want none", settled)
	}
}

func TestMapToWritableRackRequest_ProviderMetadataDoesNotPlaceTheRack(t *testing.T) {
	// Arrange.
	e, cleanup := newExporterWithServer(t, jsonHandler(new(int), 200, `{}`))
	defer cleanup()
	seedDeviceRefs(t, e)
	rack := func() *devicetypes.CaniDeviceType {
		return &devicetypes.CaniDeviceType{
			Name: "x3001",
			Type: devicetypes.Rack,
			ObjectMeta: devicetypes.ObjectMeta{
				Status:           "Active",
				ProviderMetadata: map[string]any{"location": "DC9", "nautobot": map[string]any{"location": "DC9"}},
			},
		}
	}

	// Act.
	placed, err := newCrudMapper(e).MapToWritableRackRequest(rack())
	_, unplacedErr := NewDeviceMapper(e.Cache, &MapperOpts{DefaultStatus: "Active"}).MapToWritableRackRequest(rack())

	// Assert.
	if err != nil {
		t.Fatalf("MapToWritableRackRequest() error = %v", err)
	}
	if got, want := transform.RefUUID(placed.Location.Id), e.Cache.locations["DC1"].ID; got != want {
		t.Errorf("location = %s, want the default %s", got, want)
	}
	if placed.CustomFields != nil {
		t.Errorf("custom fields = %v, want none", derefCustomFields(placed.CustomFields))
	}
	if unplacedErr == nil || !strings.Contains(unplacedErr.Error(), "location is required") {
		t.Errorf("no default location: error = %v, want one asking for a location", unplacedErr)
	}
}
