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
package devicetypes

import (
	"strings"
	"testing"

	"github.com/google/uuid"
)

// deviceWithCustomFields adds a device holding the given custom fields to inv
// and returns it.
func deviceWithCustomFields(inv *Inventory, name string, fields map[string]any) *CaniDeviceType {
	device := &CaniDeviceType{ID: uuid.New(), Name: name, Type: TypeNode, ObjectMeta: ObjectMeta{CustomFields: fields}}
	inv.Devices[device.ID] = device
	return device
}

// assertOneCustomFieldReport fails unless result holds exactly one unresolved
// line and it contains every fragment.
func assertOneCustomFieldReport(t *testing.T, result *RelationshipResult, fragments ...string) {
	t.Helper()
	if len(result.Unresolved) != 1 {
		t.Fatalf("Unresolved = %q, want one line", result.Unresolved)
	}
	for _, fragment := range fragments {
		if !strings.Contains(result.Unresolved[0], fragment) {
			t.Errorf("Unresolved[0] = %q, want it to contain %q", result.Unresolved[0], fragment)
		}
	}
}

func TestValidateCustomFieldsReportsAnUndefinedKeyOncePerContentType(t *testing.T) {
	// Arrange.
	inv := NewInventory()
	deviceWithCustomFields(inv, "z-node", map[string]any{"rack_pos": 3.0})
	deviceWithCustomFields(inv, "a-node", map[string]any{"rack_pos": 4.0})
	rack := &CaniRackType{ID: uuid.New(), Name: "x3000", ObjectMeta: ObjectMeta{CustomFields: map[string]any{"rack_pos": 1.0}}}
	inv.Racks[rack.ID] = rack

	// Act.
	result := inv.validateCustomFields()

	// Assert.
	if len(result.Unresolved) != 2 {
		t.Fatalf("Unresolved = %q, want two lines", result.Unresolved)
	}
	deviceLine, rackLine := result.Unresolved[0], result.Unresolved[1]
	for _, want := range []string{`custom field "rack_pos" on dcim.device has no definition`, "2 dcim.device object(s)", `e.g. device "a-node"`, "cani alpha add metadata custom-field"} {
		if !strings.Contains(deviceLine, want) {
			t.Errorf("device line = %q, want it to contain %q", deviceLine, want)
		}
	}
	if !strings.Contains(rackLine, "1 dcim.rack object(s)") {
		t.Errorf("rack line = %q, want it to count one rack", rackLine)
	}
}

func TestValidateCustomFieldsReportsAKeyDefinedForOtherContentTypes(t *testing.T) {
	// Arrange.
	inv := customFieldInventory(t)
	deviceWithCustomFields(inv, "n1", map[string]any{"row": "B"})

	// Act.
	result := inv.validateCustomFields()

	// Assert.
	assertOneCustomFieldReport(t, result, `custom field "row" on dcim.device is defined for dcim.rack only`, `device "n1"`)
}

func TestValidateCustomFieldsAcceptsWhatTheDefinitionsStore(t *testing.T) {
	// Arrange.
	inv := customFieldInventory(t)
	deviceWithCustomFields(inv, "n1", map[string]any{
		"site_code": "", "runbook": "https://wiki.example/leaf", "notes": nil,
		"spare_slots": 0.0, "decommissioned": false, "install_date": "2026-11-17",
		"bios": map[string]any{"boot": []any{"pxe"}}, "vsx_role": "primary", "fabrics": []any{"hsn", "mgmt"},
	})

	// Act.
	result := inv.validateCustomFields()

	// Assert.
	if len(result.Unresolved) != 0 {
		t.Errorf("Unresolved = %q, want none", result.Unresolved)
	}
}

func TestValidateCustomFieldsReportsValuesOfTheWrongKind(t *testing.T) {
	// Arrange.
	inv := customFieldInventory(t)
	deviceWithCustomFields(inv, "n1", map[string]any{
		"spare_slots": 1.5, "decommissioned": "yes", "install_date": "17/11/2026", "site_code": 7.0,
		"vsx_role": "tertiary", "fabrics": []any{"hsn", "wan"},
	})
	deviceWithCustomFields(inv, "n2", map[string]any{"install_date": nil})

	// Act.
	result := inv.validateCustomFields()

	// Assert.
	want := []string{
		`"decommissioned" on dcim.device holds a value that is not a boolean`,
		`"fabrics" on dcim.device holds "wan", which is not one of its choices (hsn, mgmt, storage)`,
		`"install_date" on dcim.device holds a value that is not a date (YYYY-MM-DD)`,
		`"install_date" on dcim.device is required but holds null`,
		`"site_code" on dcim.device holds a value that is not text`,
		`"spare_slots" on dcim.device holds a value that is not an integer`,
		`"vsx_role" on dcim.device holds "tertiary", which is not one of its choices (primary, secondary)`,
	}
	if len(result.Unresolved) != len(want) {
		t.Fatalf("Unresolved = %q, want %d lines", result.Unresolved, len(want))
	}
	for i, fragment := range want {
		if !strings.Contains(result.Unresolved[i], fragment) {
			t.Errorf("Unresolved[%d] = %q, want it to contain %q", i, result.Unresolved[i], fragment)
		}
	}
}

func TestValidateCustomFieldsCoversInterfaceSpecs(t *testing.T) {
	// Arrange.
	inv := NewInventory()
	device := deviceWithCustomFields(inv, "n1", nil)
	device.Interfaces = []InterfaceSpec{{Name: "mgmt0", CustomFields: map[string]any{"speed_class": "fast"}}}

	// Act.
	result := inv.validateCustomFields()

	// Assert.
	assertOneCustomFieldReport(t, result, `custom field "speed_class" on dcim.interface has no definition`, `interface "mgmt0" of device "n1"`)
}

func TestRebuildDerivedStateReportsCustomFieldProblems(t *testing.T) {
	// Arrange.
	inv := NewInventory()
	deviceWithCustomFields(inv, "n1", map[string]any{"rack_pos": 3.0})

	// Act.
	result := inv.RebuildDerivedState()

	// Assert.
	if result.HasErrors() {
		t.Fatalf("RebuildDerivedState() errors = %v, want none", result.Errors)
	}
	assertOneCustomFieldReport(t, result, `custom field "rack_pos" on dcim.device has no definition`)
}
