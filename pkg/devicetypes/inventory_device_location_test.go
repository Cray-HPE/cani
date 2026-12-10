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
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestRebuildKeepsLocationOfDeviceWithoutRack(t *testing.T) {
	inv := NewInventory()
	locID, rackID, loose, racked := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	inv.Locations[locID] = &CaniLocationType{ID: locID, Name: "test-edge"}
	inv.Racks[rackID] = &CaniRackType{ID: rackID, Name: "rack-01", Location: locID}
	inv.Devices[loose] = &CaniDeviceType{ID: loose, Name: "edge-001", Location: locID}
	inv.Devices[racked] = &CaniDeviceType{ID: racked, Name: "compute-001", Parent: rackID, Location: uuid.New()}

	res := inv.rebuildDeviceRelationships()

	if res.HasErrors() || len(res.Orphans) != 0 {
		t.Fatalf("a located device must be neither an error nor an orphan: errors=%v orphans=%v", res.Errors, res.Orphans)
	}
	if inv.Devices[loose].Location != locID {
		t.Fatalf("loose device lost its location: %s", inv.Devices[loose].Location)
	}
	if inv.Devices[racked].Location != locID {
		t.Fatalf("racked device must derive its location from the rack, got %s", inv.Devices[racked].Location)
	}
	raw, err := json.Marshal(inv.Devices[loose])
	if err != nil {
		t.Fatal(err)
	}
	var persisted map[string]any
	if err := json.Unmarshal(raw, &persisted); err != nil {
		t.Fatal(err)
	}
	if persisted["location"] != locID.String() {
		t.Fatalf("location not persisted: %v", persisted["location"])
	}
}

func TestRebuildReportsDanglingDeviceLocation(t *testing.T) {
	inv := NewInventory()
	id := uuid.New()
	inv.Devices[id] = &CaniDeviceType{ID: id, Name: "edge-001", Location: uuid.New()}

	res := inv.rebuildDeviceRelationships()

	if len(res.Errors) != 1 || len(res.Orphans) != 0 {
		t.Fatalf("expected one error and no orphan, got errors=%v orphans=%v", res.Errors, res.Orphans)
	}
}

func TestMergePropertiesCarriesLocation(t *testing.T) {
	locID := uuid.New()
	existing := &CaniDeviceType{Name: "edge-001"}

	if !existing.MergeProperties(&CaniDeviceType{Name: "edge-001", Location: locID}) {
		t.Fatal("expected a change when the incoming device carries a location")
	}
	if existing.MergeProperties(&CaniDeviceType{Name: "edge-001"}) || existing.Location != locID {
		t.Fatalf("a nil incoming location must neither change nor clear: %s", existing.Location)
	}
}

func TestRemoveLocationRefusesWhileDevicesArePlacedInIt(t *testing.T) {
	inv := NewInventory()
	edge, dc, rackID, loose, racked := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	inv.Locations[edge] = &CaniLocationType{ID: edge, Name: "test-edge"}
	inv.Locations[dc] = &CaniLocationType{ID: dc, Name: "test-dc"}
	inv.Racks[rackID] = &CaniRackType{ID: rackID, Name: "rack-01", Location: dc}
	inv.Devices[loose] = &CaniDeviceType{ID: loose, Name: "edge-001", Location: edge}
	inv.Devices[racked] = &CaniDeviceType{ID: racked, Name: "compute-001", Parent: rackID}
	inv.RebuildDerivedState()

	err := inv.RemoveLocation(edge)

	if err == nil || !strings.Contains(err.Error(), "still has 1 device(s)") {
		t.Fatalf("expected the device guard, got %v", err)
	}
	if inv.countDevicesPlacedIn(dc) != 0 {
		t.Fatal("a racked device must be counted by the rack guard, not the device guard")
	}
	delete(inv.Devices, loose)
	if err := inv.RemoveLocation(edge); err != nil {
		t.Fatalf("removal must succeed once the device is gone, got %v", err)
	}
}

func TestRemoveRackLeavesDevicesInItsLocation(t *testing.T) {
	inv := NewInventory()
	locID, rackID, devID := uuid.New(), uuid.New(), uuid.New()
	inv.Locations[locID] = &CaniLocationType{ID: locID, Name: "test-dc"}
	inv.Racks[rackID] = &CaniRackType{ID: rackID, Name: "rack-01", Location: locID, Devices: []uuid.UUID{devID}}
	inv.Devices[devID] = &CaniDeviceType{ID: devID, Name: "compute-001", Parent: rackID}

	if err := inv.RemoveRack(rackID); err != nil {
		t.Fatalf("RemoveRack() error = %v", err)
	}

	dev := inv.Devices[devID]
	if dev.Parent != uuid.Nil || dev.Location != locID {
		t.Fatalf("device must stay in the rack's location without a rack: parent=%s location=%s", dev.Parent, dev.Location)
	}
	res := inv.rebuildDeviceRelationships()
	if res.HasErrors() || len(res.Orphans) != 0 {
		t.Fatalf("an unracked device in a location is not an orphan: errors=%v orphans=%v", res.Errors, res.Orphans)
	}
}

func TestClearDeviceReverseListsResetsFields(t *testing.T) {
	rackID := uuid.New()
	deviceID := uuid.New()
	childID := uuid.New()
	locID := uuid.New()
	parentDevID := uuid.New()

	inv := NewInventory()
	inv.Racks[rackID] = &CaniRackType{
		Name:    "r1",
		Devices: []uuid.UUID{deviceID},
	}
	inv.Devices[deviceID] = &CaniDeviceType{
		Name:         "d1",
		Parent:       rackID,
		Children:     []uuid.UUID{childID},
		Rack:         rackID,
		Location:     locID,
		ParentDevice: parentDevID,
	}
	inv.Devices[childID] = &CaniDeviceType{Name: "blade", Parent: deviceID, Rack: rackID, Location: locID, ParentDevice: deviceID}

	inv.clearDeviceReverseLists()

	if len(inv.Racks[rackID].Devices) != 0 {
		t.Fatal("expected rack devices to be cleared")
	}
	for _, dev := range []*CaniDeviceType{inv.Devices[deviceID], inv.Devices[childID]} {
		if len(dev.Children) != 0 || dev.Rack != uuid.Nil || dev.ParentDevice != uuid.Nil {
			t.Fatalf("expected the derived fields of %s to be cleared", dev.Name)
		}
	}
	if got := inv.Devices[deviceID].Location; got != locID {
		t.Errorf("racked device location = %s, want the recorded one kept for the rebuild to judge", got)
	}
	if got := inv.Devices[childID].Location; got != uuid.Nil {
		t.Errorf("installed device location = %s, want it cleared", got)
	}
}

func TestClearDeviceReverseListsEmptyInventory(t *testing.T) {
	inv := NewInventory()
	inv.clearDeviceReverseLists()
}

// locationTree is an inventory with a site that holds two rooms and one rack
// in the first room.
type locationTree struct {
	inv                         *Inventory
	site, room, otherRoom, rack uuid.UUID
}

func newLocationTree() locationTree {
	tree := locationTree{inv: NewInventory(), site: uuid.New(), room: uuid.New(), otherRoom: uuid.New(), rack: uuid.New()}
	tree.inv.Locations[tree.site] = &CaniLocationType{ID: tree.site, Name: "site"}
	tree.inv.Locations[tree.room] = &CaniLocationType{ID: tree.room, Name: "room-1", Parent: tree.site}
	tree.inv.Locations[tree.otherRoom] = &CaniLocationType{ID: tree.otherRoom, Name: "room-2", Parent: tree.site}
	tree.inv.Racks[tree.rack] = &CaniRackType{ID: tree.rack, Name: "rack-01", Location: tree.room}
	return tree
}

// addDevice puts a device with the given parent and recorded location into
// the tree's inventory and returns it.
func (tree locationTree) addDevice(name string, parent, location uuid.UUID) *CaniDeviceType {
	device := &CaniDeviceType{ID: uuid.New(), Name: name, Parent: parent, Location: location}
	tree.inv.Devices[device.ID] = device
	return device
}

func TestRebuildKeepsRackedDeviceLocationThatHoldsItsRack(t *testing.T) {
	// Arrange.
	tree := newLocationTree()
	atSite := tree.addDevice("at-site", tree.rack, tree.site)
	atRoom := tree.addDevice("at-room", tree.rack, tree.room)
	elsewhere := tree.addDevice("elsewhere", tree.rack, tree.otherRoom)
	unrecorded := tree.addDevice("unrecorded", tree.rack, uuid.Nil)
	blade := tree.addDevice("blade", atSite.ID, tree.otherRoom)

	// Act.
	res := tree.inv.rebuildDeviceRelationships()

	// Assert.
	if res.HasErrors() {
		t.Fatalf("rebuild errors: %v", res.Errors)
	}
	want := map[*CaniDeviceType]uuid.UUID{
		atSite: tree.site, atRoom: tree.room, elsewhere: tree.room, unrecorded: tree.room, blade: tree.site,
	}
	for device, location := range want {
		if device.Location != location {
			t.Errorf("%s location = %s, want %s (site %s, room-1 %s, room-2 %s)",
				device.Name, device.Location, location, tree.site, tree.room, tree.otherRoom)
		}
	}
}

func TestSetDeviceLocationFollowsThePlacementRules(t *testing.T) {
	// Arrange.
	tree := newLocationTree()
	loose := tree.addDevice("loose", uuid.Nil, uuid.Nil)
	racked := tree.addDevice("racked", tree.rack, uuid.Nil)
	blade := tree.addDevice("blade", racked.ID, uuid.Nil)

	// Act.
	looseErr := tree.inv.SetDeviceLocation(loose, tree.site)
	rackedErr := tree.inv.SetDeviceLocation(racked, tree.site)
	siblingErr := tree.inv.SetDeviceLocation(racked, tree.otherRoom)
	unknownErr := tree.inv.SetDeviceLocation(racked, uuid.New())
	bladeErr := tree.inv.SetDeviceLocation(blade, tree.site)

	// Assert.
	if looseErr != nil || loose.Location != tree.site {
		t.Errorf("loose device: error = %v, location = %s; want the site", looseErr, loose.Location)
	}
	if rackedErr != nil || racked.Location != tree.site {
		t.Errorf("racked device: error = %v, location = %s; want the site kept", rackedErr, racked.Location)
	}
	if siblingErr == nil || !strings.Contains(siblingErr.Error(), "room-2") {
		t.Errorf("sibling room error = %v, want a refusal naming room-2", siblingErr)
	}
	if unknownErr == nil || bladeErr == nil || blade.Location != uuid.Nil {
		t.Errorf("unknown location error = %v, blade error = %v, blade location = %s; want two refusals and no location",
			unknownErr, bladeErr, blade.Location)
	}
}

func TestMoveRackTakesItsDevicesAlong(t *testing.T) {
	// Arrange.
	tree := newLocationTree()
	atSite := tree.addDevice("at-site", tree.rack, tree.site)
	unrecorded := tree.addDevice("unrecorded", tree.rack, uuid.Nil)
	tree.inv.rebuildDeviceRelationships()

	// Act.
	moveErr := tree.inv.MoveRack(tree.rack, tree.otherRoom)
	tree.inv.rebuildDeviceRelationships()
	unknownLocationErr := tree.inv.MoveRack(tree.rack, uuid.New())
	unknownRackErr := tree.inv.MoveRack(uuid.New(), tree.room)

	// Assert.
	if moveErr != nil || atSite.Location != tree.otherRoom || unrecorded.Location != tree.otherRoom {
		t.Errorf("after the move: error = %v, locations = %s, %s; want both in room-2",
			moveErr, atSite.Location, unrecorded.Location)
	}
	if unknownLocationErr == nil || unknownRackErr == nil || tree.inv.Racks[tree.rack].Location != tree.otherRoom {
		t.Errorf("unknown location error = %v, unknown rack error = %v, rack location = %s; want two refusals and room-2",
			unknownLocationErr, unknownRackErr, tree.inv.Racks[tree.rack].Location)
	}
}

func TestMergeReleasesRecordedLocationWhenRackOrParentChanges(t *testing.T) {
	// Arrange.
	tree := newLocationTree()
	device := tree.addDevice("at-site", tree.rack, tree.site)
	rack2, rack3 := uuid.New(), uuid.New()

	// Act.
	tree.inv.MergeRacks(map[uuid.UUID]*CaniRackType{tree.rack: {ID: tree.rack, Name: "rack-01", Location: tree.otherRoom}})
	afterRackMerge := device.Location
	device.Location = tree.site
	device.MergeProperties(&CaniDeviceType{Name: "at-site", Parent: rack2})
	afterReparent := device.Location
	device.Location = tree.site
	device.MergeProperties(&CaniDeviceType{Name: "at-site", Parent: rack3, Location: tree.otherRoom})

	// Assert.
	if afterRackMerge != uuid.Nil || afterReparent != uuid.Nil {
		t.Errorf("recorded location after rack merge = %s, after re-parenting = %s; want none for both", afterRackMerge, afterReparent)
	}
	if device.Parent != rack3 || device.Location != tree.otherRoom {
		t.Errorf("device = {parent %s, location %s}, want the incoming rack and location", device.Parent, device.Location)
	}
}

func TestRemoveRackKeepsRecordedLocationThatHeldIt(t *testing.T) {
	// Arrange.
	tree := newLocationTree()
	device := tree.addDevice("at-site", tree.rack, tree.site)
	tree.inv.rebuildDeviceRelationships()

	// Act.
	err := tree.inv.RemoveRack(tree.rack)

	// Assert.
	if err != nil || device.Parent != uuid.Nil || device.Location != tree.site {
		t.Errorf("error = %v, parent = %s, location = %s; want no parent and the site", err, device.Parent, device.Location)
	}
}
