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
	"reflect"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestRegisterMetadata_GivesAStoredNameMoreContentTypes(t *testing.T) {
	cases := []struct {
		name     string
		stored   []string
		incoming []string
		outcome  MetadataOutcome
		want     []string
	}{
		{"a kind it lacks", []string{"dcim.device"}, []string{"dcim.rack"}, MetadataWidened, []string{"dcim.device", "dcim.rack"}},
		{"only the kinds it lacks", []string{"dcim.device"}, []string{"dcim.device", "", "dcim.rack"}, MetadataWidened, []string{"dcim.device", "dcim.rack"}},
		{"a kind it has, spelt short", []string{"dcim.rack"}, []string{"rack"}, MetadataUnchanged, []string{"dcim.rack"}},
		{"no kind named", []string{"dcim.device"}, nil, MetadataUnchanged, []string{"dcim.device"}},
		{"a kind, when it has every kind", nil, []string{"dcim.rack"}, MetadataUnchanged, nil},
		{"no kind named, when it has every kind", nil, nil, MetadataUnchanged, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange.
			inv := NewInventory()
			inv.Metadata = &InventoryMetadata{Roles: []MetadataEntry{{Name: "Compute", Color: "9e9e9e", ContentTypes: tc.stored}}}

			// Act.
			outcome, err := inv.RegisterMetadata("roles", MetadataEntry{Name: "Compute", Color: "ff0000", ContentTypes: tc.incoming})

			// Assert.
			if err != nil || outcome != tc.outcome {
				t.Errorf("RegisterMetadata() = %v, %v; want outcome %v", outcome, err, tc.outcome)
			}
			want := []MetadataEntry{{Name: "Compute", Color: "9e9e9e", ContentTypes: tc.want}}
			if !reflect.DeepEqual(inv.Metadata.Roles, want) {
				t.Errorf("roles = %+v, want %+v", inv.Metadata.Roles, want)
			}
		})
	}
}

func TestMergeTransformResult_RegistersAStoredRoleForAnotherKind(t *testing.T) {
	// Arrange.
	catalog := func() *Inventory {
		inv := NewInventory()
		inv.Metadata = &InventoryMetadata{Roles: []MetadataEntry{
			{Name: "Compute", ContentTypes: []string{ContentTypeDevice}},
			{Name: "Storage", ContentTypes: []string{ContentTypeRack}},
		}}
		return inv
	}
	rackOfRoleCompute := func(metadata *InventoryMetadata) *TransformResult {
		id := uuid.New()
		return &TransformResult{
			Metadata: metadata,
			Racks:    map[uuid.UUID]*CaniRackType{id: {ID: id, Name: "demo-r82", ObjectMeta: ObjectMeta{Role: "Compute"}}},
		}
	}
	registered, unregistered := catalog(), catalog()

	// Act.
	_, err := registered.MergeTransformResult(rackOfRoleCompute(
		&InventoryMetadata{Roles: []MetadataEntry{{Name: "Compute", ContentTypes: []string{ContentTypeRack}}}}))
	_, refusal := unregistered.MergeTransformResult(rackOfRoleCompute(nil))

	// Assert.
	if err != nil {
		t.Errorf("MergeTransformResult() with the role registered for racks: %v", err)
	}
	if got, want := registered.Metadata.Roles[0].ContentTypes, []string{ContentTypeDevice, ContentTypeRack}; !reflect.DeepEqual(got, want) {
		t.Errorf("Compute is registered for %v, want %v", got, want)
	}
	refusals := LabelRefusals(refusal)
	if len(refusals) != 1 || refusals[0].Label != "role" || refusals[0].Name != "Compute" || refusals[0].ContentType != ContentTypeRack {
		t.Fatalf("LabelRefusals(%v) = %+v, want one refusal of the role Compute for %s", refusal, refusals, ContentTypeRack)
	}
	if !strings.Contains(refusal.Error(), `rack "demo-r82": role "Compute" is not registered for dcim.rack`) {
		t.Errorf("refusal = %v, want it to name the rack and the role", refusal)
	}
}
