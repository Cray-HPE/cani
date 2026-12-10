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
