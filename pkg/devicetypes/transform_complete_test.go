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

// TestMergeTransformResult_CompleteResultReplacesWhatItRestates verifies
// that a result marked Complete replaces a stored device, rack, location
// and module it restates under their UUIDs, so that a value it leaves blank
// is cleared, and that the same result without the mark clears nothing.
//
// Why it matters: a sheet imported as the whole inventory must be able to
// clear a serial number or an asset tag by leaving the cell blank. The
// merge takes a blank as "not stated" for every provider, which is right
// for an overlay and wrong for a statement of the whole.
// Inputs: the inventory of every kind, with a description on its site and
// an asset tag on its rack; a result that restates the site, the rack r1,
// the server and the card, each a copy of the stored object with one value
// blanked. It is merged without the mark, then with it. Outputs: without
// the mark nothing changes; with it the four values are cleared, and
// nothing else is changed, added or removed.
// Data choice: one object of each kind the merge otherwise merges field by
// field. The server's ports and its part are not in the result, and must
// still be there after it is replaced.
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

// TestMergeTransformResult_CompleteResultRemovesWhatItLists verifies that
// a complete result removes the stored objects it lists, with what cannot
// be without them, that a result without the mark removes nothing, and that
// what the result does not list stays.
//
// Why it matters: an import that takes its sheet as the whole inventory
// removes what the sheet does not list. The removal has to be part of the
// one all-or-nothing merge, so that it is in the report of what the import
// did and is undone with the rest when the merge is refused.
// Inputs: the inventory of every kind; a result that lists for removal the
// switch, the address, the prefix, the VLAN and the VRF. It is merged
// without the mark, then with it. Outputs: without the mark nothing
// changes; with it the switch is removed with its two ports and the cable
// on one of them, and the address, prefix, VLAN and VRF are removed. The
// server, its ports, its card and its part are as they were.
// Data choice: the switch has a cable to the server, which cannot stay on
// a port that is gone, and the server keeps a part, a kind no result
// lists.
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

// TestMergeTransformResult_CompleteResultRemovesWhatNothingIsAttachedTo
// verifies that a complete result removes a cable and a location it lists,
// which go with nothing else, and leaves what they were attached to.
//
// Why it matters: a cable the sheet left out is removed while both its
// devices stay, and a location nothing is in is removed on its own. Neither
// is reached by removing something else.
// Inputs: the inventory of every kind with a second site that holds
// nothing; a complete result that lists the cable and that site. Outputs:
// the site and the cable are removed, and nothing else is removed, changed
// or added.
// Data choice: the cable's two devices are not in the result, so only the
// cable's own removal can take it.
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

// TestMergeTransformResult_CompleteResultIsNotMatchedToWhatItRemoves
// verifies that an object a complete result brings is added, and is not
// merged onto a stored object the same result removes.
//
// Why it matters: the merge finds the stored module an incoming one is by
// its bay. A card the sheet replaces with another in the same bay would be
// merged onto the old card, and then removed with it, so the import would
// end with the bay empty and say it had added a card.
// Inputs: the inventory of every kind; a complete result that removes the
// card in the server's first bay and brings a new card for that bay under
// a UUID of its own. Outputs: the bay holds the new card and the old one
// is gone.
// Data choice: the new card differs from the old in nothing the merge
// matches on but its UUID.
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

// TestMergeTransformResult_CompleteResultThatLeavesADanglingReferenceIsRefused
// verifies that a complete result which removes an object something still
// refers to is refused, and that the inventory is then as it was.
//
// Why it matters: the provider says what to remove, and a mistake in that
// list must not leave a device in a rack that is gone. The merge is one
// step, so the removals it has already made are undone with the rest.
// Inputs: the inventory of every kind; a complete result that removes the
// rack r1 and says nothing of the server and the switch in it. Outputs: an
// error that names the rack's UUID as a parent that does not exist; the
// inventory serializes as it did before.
// Data choice: the rack holds both devices, so both are left dangling.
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

// TestMergeTransformResult_CompleteResultTheMergePassesOverIsRefused
// verifies that a complete result is refused when it brings a device or a
// module of a type the hardware library does not have, and that the
// inventory is then as it was.
//
// Why it matters: the merge passes over hardware of an unknown type with a
// line in the log. For an overlay that costs nothing, because the stored
// device stays. A complete result has the stored device taken out first to
// make room, so passing over its replacement would delete the device.
// Inputs: the inventory of every kind; a result that restates the server,
// then one that restates the card, each under a type the library does not
// have. Each is merged as an overlay and as complete. Outputs: the overlay
// is accepted and changes nothing; the complete result is refused with an
// error that names the hardware and its type, and the inventory serializes
// as it did before.
// Data choice: the server has ports, a card, a part, a cable and an
// address, so its loss would show in every kind.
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
