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

func TestMergeTransformResult_CompleteResultReplacesWhatItRestates(t *testing.T) {
	inv := changeInventory(t)
	inv.Locations[chSite].Description, inv.Racks[chRack].AssetTag, inv.Modules[chCard].Serial = "north hall", "RA-1", "M-1"
	site, rack, server, card := Clone(inv.Locations[chSite]), Clone(inv.Racks[chRack]), Clone(inv.Devices[chServer]), Clone(inv.Modules[chCard])
	site.Description, rack.AssetTag, server.Serial, card.Serial = "", "", "", ""
	result := &TransformResult{
		Locations: map[uuid.UUID]*CaniLocationType{chSite: site},
		Racks:     map[uuid.UUID]*CaniRackType{chRack: rack},
		Devices:   map[uuid.UUID]*CaniDeviceType{chServer: server},
		Modules:   map[uuid.UUID]*CaniModuleType{chCard: card},
	}

	overlay, err := inv.MergeTransformResult(result)
	if err != nil || !overlay.Changes.Empty() {
		t.Fatalf("merged as an overlay: changes %+v, error %v; want none", overlay, err)
	}
	result.Complete = true
	complete, err := inv.MergeTransformResult(result)
	if err != nil {
		t.Fatalf("merged as complete: %v", err)
	}

	want := []ObjectChange{
		{Kind: KindLocation, ID: chSite, Name: "DC1", Fields: []FieldChange{{"description", "north hall", ""}}},
		{Kind: KindRack, ID: chRack, Name: "r1", Fields: []FieldChange{{"assetTag", "RA-1", ""}}},
		{Kind: KindDevice, ID: chServer, Name: "srv1", Fields: []FieldChange{{"serial", "S-1", ""}}},
		{Kind: KindModule, ID: chCard, Name: "srv1/Slot 1", Fields: []FieldChange{{"serial", "M-1", ""}}},
	}
	if !reflect.DeepEqual(complete.Changes.Changed, want) || len(complete.Changes.Added)+len(complete.Changes.Removed) != 0 {
		t.Errorf("changes = %+v, want only %+v changed", complete.Changes, want)
	}
}

func TestMergeTransformResult_CompleteResultRemovesWhatItLists(t *testing.T) {
	inv := changeInventory(t)
	result := &TransformResult{Remove: TransformRemovals{
		Devices: []uuid.UUID{chSwitch}, IPAddresses: []uuid.UUID{chAddress}, Prefixes: []uuid.UUID{chPrefix},
		VLANs: []uuid.UUID{chVLAN}, VRFs: []uuid.UUID{chVRF},
	}}

	overlay, err := inv.MergeTransformResult(result)
	if err != nil || !overlay.Changes.Empty() {
		t.Fatalf("merged as an overlay: changes %+v, error %v; want none", overlay, err)
	}
	result.Complete = true
	complete, err := inv.MergeTransformResult(result)
	if err != nil {
		t.Fatalf("merged as complete: %v", err)
	}

	want := []string{"device sw1", "interface sw1:1", "interface sw1:2", "cable C-1", "VRF blue", "VLAN mgmt", "prefix 10.0.0.0/24", "IP address 10.0.0.5/24"}
	if got := named(complete.Changes.Removed); !reflect.DeepEqual(got, want) {
		t.Errorf("removed = %q, want %q", got, want)
	}
	if len(complete.Changes.Added)+len(complete.Changes.Changed) != 0 {
		t.Errorf("added %+v and changed %+v, want neither", complete.Changes.Added, complete.Changes.Changed)
	}
	if inv.Devices[chServer] == nil || inv.Modules[chCard] == nil || inv.Frus[chFru] == nil || len(inv.Devices[chServer].Interfaces) != 2 {
		t.Errorf("the server, its card, its part or its ports did not stay")
	}
}

func TestMergeTransformResult_CompleteResultRemovesWhatNothingIsAttachedTo(t *testing.T) {
	inv := changeInventory(t)
	empty := uuid.MustParse("00000000-0000-4000-8000-0000000000bb")
	inv.Locations[empty] = &CaniLocationType{ID: empty, Name: "DC2", LocationType: "Site"}

	summary, err := inv.MergeTransformResult(&TransformResult{Complete: true, Remove: TransformRemovals{Cables: []uuid.UUID{chCable}, Locations: []uuid.UUID{empty}}})
	if err != nil {
		t.Fatalf("merge: %v", err)
	}

	if got, want := named(summary.Changes.Removed), []string{"location DC2", "cable C-1"}; !reflect.DeepEqual(got, want) {
		t.Errorf("removed = %q, want %q", got, want)
	}
	if len(summary.Changes.Added)+len(summary.Changes.Changed) != 0 {
		t.Errorf("added %+v and changed %+v, want neither", summary.Changes.Added, summary.Changes.Changed)
	}
}

func TestMergeTransformResult_CompleteResultIsNotMatchedToWhatItRemoves(t *testing.T) {
	inv := changeInventory(t)
	replacement := uuid.MustParse("00000000-0000-4000-8000-0000000000aa")
	result := &TransformResult{
		Complete: true,
		Remove:   TransformRemovals{Modules: []uuid.UUID{chCard}},
		Modules: map[uuid.UUID]*CaniModuleType{replacement: {
			ID: replacement, Slug: "hpe-2p-25gbe-pcie-nic", Model: "CX7", ParentDevice: chServer, ModuleBayName: "Slot 1",
			Interfaces: []InterfaceSpec{{Name: "p1", Type: "25gbase-x-sfp28"}},
		}},
	}

	if _, err := inv.MergeTransformResult(result); err != nil {
		t.Fatalf("merge: %v", err)
	}

	if inv.Modules[chCard] != nil || inv.Modules[replacement] == nil || len(inv.Modules) != 1 {
		t.Errorf("modules = %v, want only the new card %s", ids(inv.Modules), replacement)
	}
}

// ids lists the keys of an inventory map.
func ids[T any](objects map[uuid.UUID]*T) []string {
	var out []string
	for id := range objects {
		out = append(out, id.String())
	}
	return out
}

func TestMergeTransformResult_CompleteResultThatLeavesADanglingReferenceIsRefused(t *testing.T) {
	inv := changeInventory(t)
	before, err := cloneInventory(inv)
	if err != nil {
		t.Fatal(err)
	}

	_, err = inv.MergeTransformResult(&TransformResult{Complete: true, Remove: TransformRemovals{Racks: []uuid.UUID{chRack}}})

	if err == nil || !strings.Contains(err.Error(), chRack.String()) {
		t.Errorf("error = %v, want one that names the removed rack %s", err, chRack)
	}
	if changes := mustDiff(t, before, inv); !changes.Empty() || inv.Racks[chRack] == nil {
		t.Errorf("the refused merge changed the inventory: %+v", changes)
	}
}

func TestMergeTransformResult_CompleteResultTheMergePassesOverIsRefused(t *testing.T) {
	for name, build := range map[string]func(*Inventory) *TransformResult{
		`device "srv1"`: func(inv *Inventory) *TransformResult {
			server := Clone(inv.Devices[chServer])
			server.Slug = "not-in-the-library"
			return &TransformResult{Devices: map[uuid.UUID]*CaniDeviceType{chServer: server}}
		},
		`module "srv1-card"`: func(inv *Inventory) *TransformResult {
			card := Clone(inv.Modules[chCard])
			card.Name, card.Slug = "srv1-card", "not-in-the-library"
			return &TransformResult{Modules: map[uuid.UUID]*CaniModuleType{chCard: card}}
		},
	} {
		inv := changeInventory(t)
		before, err := cloneInventory(inv)
		if err != nil {
			t.Fatal(err)
		}
		result := build(inv)

		if summary, err := inv.MergeTransformResult(result); err != nil || !summary.Changes.Empty() {
			t.Errorf("%s as an overlay: changes %+v, error %v; want it passed over", name, summary, err)
		}
		result.Complete = true
		_, err = inv.MergeTransformResult(result)

		if err == nil || !strings.Contains(err.Error(), name+" was not merged") || !strings.Contains(err.Error(), "not-in-the-library") {
			t.Errorf("%s as complete: error = %v, want it refused by name and type", name, err)
		}
		if changes := mustDiff(t, before, inv); !changes.Empty() {
			t.Errorf("%s: the refused merge changed the inventory: %+v", name, changes)
		}
	}
}
