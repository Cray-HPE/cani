package devicetypes

import (
	"reflect"
	"testing"

	"github.com/google/uuid"
)

func TestMergeLocationsRemap(t *testing.T) {
	inv := NewInventory()

	existingID := uuid.New()
	inv.Locations[existingID] = &CaniLocationType{
		ID:   existingID,
		Name: "site-shared",
	}

	incomingID := uuid.New()
	incoming := map[uuid.UUID]*CaniLocationType{
		incomingID: {ID: incomingID, Name: "site-shared", LocationType: "building"},
	}

	remap := inv.MergeLocations(incoming)

	if remap[incomingID] != existingID {
		t.Errorf("expected remap[%s] = %s, got %s", incomingID, existingID, remap[incomingID])
	}
	if inv.Locations[existingID].LocationType != "building" {
		t.Errorf("expected LocationType merged, got %q", inv.Locations[existingID].LocationType)
	}
}

func TestMergeLocationsNewInsert(t *testing.T) {
	inv := NewInventory()

	id := uuid.New()
	incoming := map[uuid.UUID]*CaniLocationType{
		id: {ID: id, Name: "new-site", LocationType: "site"},
	}

	remap := inv.MergeLocations(incoming)

	if len(remap) != 0 {
		t.Errorf("expected empty remap for new insert, got %v", remap)
	}
	if _, ok := inv.Locations[id]; !ok {
		t.Error("expected new location in inventory after MergeLocations")
	}
}

func TestMergeLocationsKeepsSameNameDifferentSourceIDs(t *testing.T) {
	firstID, secondID := uuid.New(), uuid.New()
	firstSourceID, secondSourceID := uuid.New(), uuid.New()
	inv := NewInventory()

	inv.MergeLocations(map[uuid.UUID]*CaniLocationType{
		firstID: {
			ID: firstID, Name: "room-1", LocationType: "room",
			ObjectMeta: ObjectMeta{ExternalIDs: map[string]uuid.UUID{"nautobot": firstSourceID}},
		},
		secondID: {
			ID: secondID, Name: "room-1", LocationType: "room",
			ObjectMeta: ObjectMeta{ExternalIDs: map[string]uuid.UUID{"nautobot": secondSourceID}},
		},
	})

	if len(inv.Locations) != 2 {
		t.Fatalf("location count = %d, want 2", len(inv.Locations))
	}
}

// TestMergeLocationsSameNameDifferentParents verifies two incoming locations
// that share a name but hang under different parents are both kept, while a
// same-named location under an already-known parent still merges into it,
// whatever order the incoming map iterates in.
//
// Why it matters: Nautobot scopes location names to their parent, and a
// datacenter sheet routinely has a ROW1 on every level; name-only matching
// silently folded them into one and re-parented every rack beneath them.
// Inputs: an inventory holding DC01 > L1 > ROW1; incoming L2 (new, under
// DC01) with its own ROW1, plus a second copy of L1's ROW1 under the existing
// L1. Outputs: five locations (DC01, L1, L2 and a ROW1 on each level) and
// the L1 copy remapped to the existing ROW1.
// Data choice: L2 is new and its ROW1 a child of it, so the match must use
// the remapped parent and depends on parents being merged first.
func TestMergeLocationsSameNameDifferentParents(t *testing.T) {
	inv := NewInventory()
	dc, l1, row1 := uuid.New(), uuid.New(), uuid.New()
	inv.Locations[dc] = &CaniLocationType{ID: dc, Name: "DC01", LocationType: "dc"}
	inv.Locations[l1] = &CaniLocationType{ID: l1, Name: "L1", LocationType: "level", Parent: dc}
	inv.Locations[row1] = &CaniLocationType{ID: row1, Name: "ROW1", LocationType: "section", Parent: l1}

	l2, l2Row, l1RowAgain := uuid.New(), uuid.New(), uuid.New()
	remap := inv.MergeLocations(map[uuid.UUID]*CaniLocationType{
		l2Row:      {ID: l2Row, Name: "ROW1", LocationType: "section", Parent: l2},
		l2:         {ID: l2, Name: "L2", LocationType: "level", Parent: dc},
		l1RowAgain: {ID: l1RowAgain, Name: "ROW1", LocationType: "section", Parent: l1},
	})

	if len(inv.Locations) != 5 {
		t.Fatalf("location count = %d, want 5 (DC01, L1, L2 and a ROW1 on each level)", len(inv.Locations))
	}
	if remap[l1RowAgain] != row1 {
		t.Errorf("remap[L1 ROW1 copy] = %s, want existing %s", remap[l1RowAgain], row1)
	}
	if _, kept := inv.Locations[l2Row]; !kept || len(remap) != 1 {
		t.Errorf("L2's ROW1 kept = %v, remap = %v; want it inserted and only the L1 copy remapped", kept, remap)
	}
}

// TestMerge_AStoredRackAndLocationTakeWhatAResultStatesAboutWhereAndWhat
// verifies that a rack the inventory holds takes the facility ID a result
// gives it, that a location takes the content types, and that a result
// which gives neither leaves both as they are.
//
// Why it matters: the merge overlays a result onto a stored object one
// value at a time, and these two had no line. A sheet that gave a stored
// rack its floor-grid coordinate, or changed what a stored location may
// hold, was read and reported no change, and the value was dropped.
// Inputs: an inventory with a hall that holds racks and a rack at grid A1;
// a result that restates both under their UUIDs with grid B7 and content
// types for racks and devices; then a result that restates both and gives
// neither value. Outputs: the rack is at B7 and the hall holds racks and
// devices, after the first result and after the second.
// Data choice: the second result shows the overlay rule holds for the new
// lines too: an empty value keeps what is stored.
func TestMerge_AStoredRackAndLocationTakeWhatAResultStatesAboutWhereAndWhat(t *testing.T) {
	inv := NewInventory()
	hall, rack := uuid.New(), uuid.New()
	inv.Locations[hall] = &CaniLocationType{ID: hall, Name: "HALL", LocationType: "level", ContentTypes: []string{"dcim.rack"}}
	inv.Racks[rack] = &CaniRackType{ID: rack, Name: "x1", Location: hall, FacilityId: "A1"}
	wantTypes := []string{"dcim.device", "dcim.rack"}
	merge := func(grid string, types []string) {
		inv.MergeLocations(map[uuid.UUID]*CaniLocationType{hall: {ID: hall, Name: "HALL", ContentTypes: types}})
		inv.MergeRacks(map[uuid.UUID]*CaniRackType{rack: {ID: rack, Name: "x1", FacilityId: grid}})
	}
	check := func(when string) {
		t.Helper()
		if got := inv.Racks[rack].FacilityId; got != "B7" {
			t.Errorf("%s: facility ID = %q, want B7", when, got)
		}
		if got := inv.Locations[hall].ContentTypes; !reflect.DeepEqual(got, wantTypes) {
			t.Errorf("%s: content types = %v, want %v", when, got, wantTypes)
		}
	}

	merge("B7", wantTypes)
	check("after a result that states both")
	merge("", nil)
	check("after a result that states neither")
}
