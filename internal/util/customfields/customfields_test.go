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

package customfields

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Cray-HPE/cani/internal/cli"
	"github.com/Cray-HPE/cani/pkg/devicetypes"
)

// definedInventory returns an inventory that defines, for devices, a text, an
// integer, a multi-select, a JSON and a required date field, and one text
// field for racks only.
func definedInventory(t *testing.T) *devicetypes.Inventory {
	t.Helper()
	inv := devicetypes.NewInventory()
	defs := []devicetypes.CustomFieldDefinition{
		{Key: "site_code", Type: "text"},
		{Key: "spare_slots", Type: "integer"},
		{Key: "fabrics", Type: "multi-select", Choices: []string{"hsn", "mgmt", "storage"}},
		{Key: "bios", Type: "json"},
		{Key: "install_date", Type: "date", Required: true},
		{Key: "row", Type: "text", ContentTypes: []string{devicetypes.ContentTypeRack}},
	}
	for _, def := range defs {
		def.Label = def.Key
		if def.ContentTypes == nil {
			def.ContentTypes = []string{devicetypes.ContentTypeDevice}
		}
		if err := inv.AddCustomField(def); err != nil {
			t.Fatalf("AddCustomField(%s): %v", def.Key, err)
		}
	}
	return inv
}

// commandWith returns a command that has both flags, set as a command line
// would set them.
func commandWith(t *testing.T, set []string, cleared []string) *cli.Command {
	t.Helper()
	cmd := &cli.Command{Use: "device"}
	RegisterSet(cmd.Flags())
	RegisterClear(cmd.Flags())
	for flag, values := range map[string][]string{FlagSet: set, FlagClear: cleared} {
		for _, value := range values {
			if err := cmd.Flags().Set(flag, value); err != nil {
				t.Fatalf("set --%s %s: %v", flag, value, err)
			}
		}
	}
	return cmd
}

func TestFromFlags_StampsValuesInTheTypeTheDefinitionDeclares(t *testing.T) {
	// Arrange.
	inv := definedInventory(t)
	cmd := commandWith(t, []string{"site_code=dc1", "spare_slots=4", "fabrics=hsn,mgmt"}, nil)
	var meta devicetypes.ObjectMeta

	// Act.
	edit, err := FromFlags(cmd, inv, devicetypes.ContentTypeDevice)
	edit.Stamp(&meta)

	// Assert.
	if err != nil {
		t.Fatalf("FromFlags: %v", err)
	}
	want := map[string]any{"site_code": "dc1", "spare_slots": 4, "fabrics": []string{"hsn", "mgmt"}}
	if !reflect.DeepEqual(meta.CustomFields, want) {
		t.Errorf("custom fields = %#v\nwant %#v", meta.CustomFields, want)
	}
}

func TestFromFlags_RefusalsNameTheFlag(t *testing.T) {
	const hint = "add metadata custom-field"
	tests := []struct {
		name    string
		set     []string
		clear   []string
		want    []string
		wantNot string
	}{
		{"key with no definition", []string{"site_cod=dc1"}, nil, []string{"--custom-field", `"site_cod"`, hint}, ""},
		{"key defined for another kind", []string{"row=A"}, nil, []string{"--custom-field", `"row"`, devicetypes.ContentTypeRack}, hint},
		{"value of the wrong type", []string{"spare_slots=4U"}, nil, []string{"--custom-field", `"spare_slots"`, "not an integer"}, hint},
		{"key set and cleared", []string{"site_code=dc1"}, []string{"site_code"}, []string{"--custom-field", "--clear-custom-field", `"site_code"`}, hint},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange.
			cmd := commandWith(t, tc.set, tc.clear)

			// Act.
			_, err := FromFlags(cmd, definedInventory(t), devicetypes.ContentTypeDevice)

			// Assert.
			if err == nil {
				t.Fatal("FromFlags succeeded, want a refusal")
			}
			for _, want := range tc.want {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error = %q, want it to contain %q", err, want)
				}
			}
			if tc.wantNot != "" && strings.Contains(err.Error(), tc.wantNot) {
				t.Errorf("error = %q, want it not to contain %q", err, tc.wantNot)
			}
		})
	}
}

func TestEditStamp_GivesEachObjectItsOwnCopy(t *testing.T) {
	// Arrange.
	cmd := commandWith(t, []string{"fabrics=hsn,mgmt", `bios={"boot":["pxe","disk"]}`}, nil)
	edit, err := FromFlags(cmd, definedInventory(t), devicetypes.ContentTypeDevice)
	if err != nil {
		t.Fatalf("FromFlags: %v", err)
	}
	template := devicetypes.ObjectMeta{CustomFields: map[string]any{"site_code": "dc1"}}
	first, second := template, template

	// Act.
	edit.Stamp(&first)
	edit.Stamp(&second)
	first.CustomFields["fabrics"].([]string)[0] = "storage"
	first.CustomFields["bios"].(map[string]any)["boot"].([]any)[0] = "usb"

	// Assert.
	want := map[string]any{
		"site_code": "dc1", "fabrics": []string{"hsn", "mgmt"}, "bios": map[string]any{"boot": []any{"pxe", "disk"}},
	}
	if !reflect.DeepEqual(second.CustomFields, want) {
		t.Errorf("second object's custom fields = %#v\nwant %#v", second.CustomFields, want)
	}
	if wantTemplate := map[string]any{"site_code": "dc1"}; !reflect.DeepEqual(template.CustomFields, wantTemplate) {
		t.Errorf("template's custom fields = %#v, want them untouched: %#v", template.CustomFields, wantTemplate)
	}
}

func TestEditApply_SetsThenClears(t *testing.T) {
	// Arrange.
	inv := definedInventory(t)
	cmd := commandWith(t, []string{"spare_slots=2"}, []string{"site_code", "legacy_note"})
	meta := devicetypes.ObjectMeta{CustomFields: map[string]any{
		"site_code": "dc1", "legacy_note": "from --metadata", "fabrics": []string{"hsn"},
	}}

	// Act.
	err := Apply(cmd, inv, &meta, devicetypes.ContentTypeDevice)

	// Assert.
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	want := map[string]any{"site_code": nil, "spare_slots": 2, "fabrics": []string{"hsn"}}
	if !reflect.DeepEqual(meta.CustomFields, want) {
		t.Errorf("custom fields = %#v\nwant %#v", meta.CustomFields, want)
	}
}

func TestEditApply_LeavesObjectUntouchedWhenAClearIsRefused(t *testing.T) {
	for _, refused := range []string{"install_date", "no_such_field"} {
		for name, set := range map[string][]string{"after a set": {"spare_slots=2"}, "clears only": nil} {
			t.Run(refused+" "+name, func(t *testing.T) {
				// Arrange.
				cmd := commandWith(t, set, []string{"site_code", refused})
				meta := devicetypes.ObjectMeta{CustomFields: map[string]any{"site_code": "dc1", "install_date": "2026-11-17"}}

				// Act.
				err := Apply(cmd, definedInventory(t), &meta, devicetypes.ContentTypeDevice)

				// Assert.
				if err == nil || !strings.Contains(err.Error(), "--clear-custom-field") || !strings.Contains(err.Error(), `"`+refused+`"`) {
					t.Errorf("error = %v, want one naming --clear-custom-field and %q", err, refused)
				}
				want := map[string]any{"site_code": "dc1", "install_date": "2026-11-17"}
				if !reflect.DeepEqual(meta.CustomFields, want) {
					t.Errorf("custom fields = %#v, want them untouched: %#v", meta.CustomFields, want)
				}
			})
		}
	}
}

func TestFromFlags_CommandWithoutTheFlagsChangesNothing(t *testing.T) {
	// Arrange.
	cmd := &cli.Command{Use: "location"}
	var stamped, applied devicetypes.ObjectMeta

	// Act.
	edit, err := FromFlags(cmd, definedInventory(t), devicetypes.ContentTypeLocation)
	edit.Stamp(&stamped)
	applyErr := edit.Apply(&applied)

	// Assert.
	if err != nil || applyErr != nil {
		t.Fatalf("FromFlags error = %v, Apply error = %v, want neither", err, applyErr)
	}
	if stamped.CustomFields != nil || applied.CustomFields != nil {
		t.Errorf("custom fields = %v and %v, want both nil", stamped.CustomFields, applied.CustomFields)
	}
}
