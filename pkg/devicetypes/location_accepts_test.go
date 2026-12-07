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
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// TestQualifyContentTypes verifies content types are stored in one form:
// "<app>.<model>", lower-cased, with blank names dropped.
//
// Why it matters: the sheet stored "dcim.rack" and the CLI stored "rack",
// and the placement check compared them as text, so a rack was refused at a
// location that listed racks under the other spelling.
// Inputs: bare, qualified, mixed-case, padded and blank names, one of them
// an IPAM model. Outputs: each qualified, the IPAM model under ipam, the
// blank ones gone, and nil for a list that names nothing.
// Data choice: "vlan" is the bare name that must not land under dcim.
func TestQualifyContentTypes(t *testing.T) {
	// Arrange.
	given := []string{"rack", " Device ", "dcim.module", "vlan", "", "  "}
	want := []string{"dcim.rack", "dcim.device", "dcim.module", "ipam.vlan"}

	// Act.
	got := QualifyContentTypes(given)
	none := QualifyContentTypes([]string{"", " "})

	// Assert.
	if !reflect.DeepEqual(got, want) {
		t.Errorf("QualifyContentTypes(%q) = %q, want %q", given, got, want)
	}
	if none != nil {
		t.Errorf("QualifyContentTypes of blank names = %q, want nil", none)
	}
}

// TestLocationAccepts verifies the one rule for what a location holds: its
// own content types when it lists any, otherwise the definition of its
// type, otherwise anything.
//
// Why it matters: the sheet import, the CLI and the Nautobot export each
// asked a different source, so an import accepted placements the export
// then refused. Every one of them now asks this rule.
// Inputs: locations with a list of their own, in either spelling, wider and
// narrower than their type's; locations of the library's dc and section
// types with none; a type the library does not define; no location.
// Outputs: nil where the kind is held, and otherwise an error that matches
// ErrLocationRefuses and says what the location does hold.
// Data choice: the dc that lists modules and the section that lists only
// modules show the location's own list winning in both directions.
func TestLocationAccepts(t *testing.T) {
	// Arrange.
	tests := []struct {
		name     string
		location *CaniLocationType
		kind     string
		refusal  string // "" when the kind is held
	}{
		{name: "own list, qualified", location: &CaniLocationType{Name: "BAY2", LocationType: "section",
			ContentTypes: []string{"dcim.device", "dcim.module", "dcim.rack"}}, kind: HoldsRack},
		{name: "own list, bare", location: &CaniLocationType{Name: "BAY2", LocationType: "section",
			ContentTypes: []string{"rack"}}, kind: HoldsRack},
		{name: "own list widens the type", location: &CaniLocationType{Name: "DC01", LocationType: "dc",
			ContentTypes: []string{"dcim.module"}}, kind: HoldsModule},
		{name: "own list narrows the type", location: &CaniLocationType{Name: "STORE", LocationType: "section",
			ContentTypes: []string{"dcim.module"}}, kind: HoldsRack,
			refusal: `location "STORE" (section) does not hold racks: its content types allow modules only`},
		{name: "own list without hardware", location: &CaniLocationType{Name: "VLANS", LocationType: "site",
			ContentTypes: []string{"ipam.vlan"}}, kind: HoldsDevice,
			refusal: `location "VLANS" (site) does not hold devices: its content types allow no racks, devices or modules`},
		{name: "definition holds racks", location: &CaniLocationType{Name: "DC01", LocationType: "dc"}, kind: HoldsRack},
		{name: "definition holds devices", location: &CaniLocationType{Name: "L1", LocationType: "level"}, kind: HoldsDevice},
		{name: "definition holds no modules", location: &CaniLocationType{Name: "DC01", LocationType: "dc"}, kind: HoldsModule,
			refusal: `location "DC01" (dc) does not hold modules: a dc holds racks and devices`},
		{name: "definition holds modules", location: &CaniLocationType{Name: "BAY1", LocationType: "section"}, kind: HoldsModule},
		{name: "type the library does not define", location: &CaniLocationType{Name: "campus", LocationType: "building"}, kind: HoldsModule},
		{name: "no location", location: nil, kind: HoldsRack},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act.
			err := tt.location.Accepts(tt.kind)

			// Assert.
			if tt.refusal == "" {
				if err != nil {
					t.Fatalf("Accepts(%q) = %v, want nil", tt.kind, err)
				}
				return
			}
			if err == nil || !errors.Is(err, ErrLocationRefuses) || err.Error() != tt.refusal {
				t.Errorf("Accepts(%q) = %v, want an ErrLocationRefuses saying %q", tt.kind, err, tt.refusal)
			}
		})
	}
}

// placementInventory returns an inventory with a section that holds only
// modules (STORE), a section with the library's defaults (ROW1), and the IDs
// of both.
func placementInventory() (inv *Inventory, store, row uuid.UUID) {
	inv = NewInventory()
	store, row = uuid.New(), uuid.New()
	inv.Locations[store] = &CaniLocationType{ID: store, Name: "STORE", LocationType: "section", ContentTypes: []string{"dcim.module"}}
	inv.Locations[row] = &CaniLocationType{ID: row, Name: "ROW1", LocationType: "section"}
	return inv, store, row
}

// TestLocationPlacements verifies which hardware counts as held by a
// location directly, and that the list is in a fixed order.
//
// Why it matters: the merge check and the audit rule both walk this list.
// Hardware missing from it is never checked, and hardware that is held by a
// rack or a device would be refused for a location it is not placed at.
// Inputs: a rack, an unracked device and a spare module at locations; a
// device in the rack, a device in that device, a module installed in it,
// and a spare stored nowhere. Outputs: the first three only, as device,
// module, rack.
// Data choice: one of each kind that is held directly and one of each that
// is not.
func TestLocationPlacements(t *testing.T) {
	// Arrange.
	inv, store, row := placementInventory()
	rack, loose, racked, nested := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	spare, installed, nowhere := uuid.New(), uuid.New(), uuid.New()
	inv.Racks[rack] = &CaniRackType{ID: rack, Name: "r01", Location: row}
	inv.Devices[loose] = &CaniDeviceType{ID: loose, Name: "crane", Location: row}
	inv.Devices[racked] = &CaniDeviceType{ID: racked, Name: "node01", Parent: rack, Location: row}
	inv.Devices[nested] = &CaniDeviceType{ID: nested, Name: "blade01", Parent: racked, ParentDevice: racked}
	inv.Modules[spare] = &CaniModuleType{ID: spare, Name: "nic-spare", Location: store}
	inv.Modules[installed] = &CaniModuleType{ID: installed, Name: "nic-01", ParentDevice: racked, ModuleBayName: "slot1"}
	inv.Modules[nowhere] = &CaniModuleType{ID: nowhere, Name: "nic-unplaced"}
	want := []LocationPlacement{
		{Kind: HoldsDevice, ID: loose, Name: "crane", Location: row},
		{Kind: HoldsModule, ID: spare, Name: "nic-spare", Location: store},
		{Kind: HoldsRack, ID: rack, Name: "r01", Location: row},
	}

	// Act.
	got := inv.LocationPlacements()

	// Assert.
	if !reflect.DeepEqual(got, want) {
		t.Errorf("LocationPlacements() = %+v, want %+v", got, want)
	}
}

// TestMergeTransformResult_RefusesHardwareALocationDoesNotHold verifies a
// merge is refused, whole, when it puts a rack, an unracked device or a
// spare module at a location that does not hold it, whether the hardware is
// new or moved there.
//
// Why it matters: this is the one check every provider's import passes
// through. Without it an import accepted a placement that the Nautobot
// export then refused or silently moved to another location.
// Inputs: an inventory with a rack in ROW1; results that add a rack, a
// device or a spare at STORE or ROW1, or move the stored rack to STORE.
// Outputs: an error naming the hardware and the location for each bad
// placement, with the inventory as it was; nil for the placements held.
// Data choice: STORE lists modules only, so one location refuses the rack
// and the device and holds the spare.
func TestMergeTransformResult_RefusesHardwareALocationDoesNotHold(t *testing.T) {
	// Arrange.
	rackID := uuid.New()
	tests := []struct {
		name    string
		result  func(store, row uuid.UUID) *TransformResult
		refusal string
	}{
		{name: "new rack", refusal: `rack "r02": location "STORE" (section) does not hold racks`,
			result: func(store, _ uuid.UUID) *TransformResult {
				id := uuid.New()
				return &TransformResult{Racks: map[uuid.UUID]*CaniRackType{id: {ID: id, Name: "r02", Location: store}}}
			}},
		{name: "moved rack", refusal: `rack "r01": location "STORE" (section) does not hold racks`,
			result: func(store, _ uuid.UUID) *TransformResult {
				return &TransformResult{Racks: map[uuid.UUID]*CaniRackType{rackID: {ID: rackID, Name: "r01", Location: store}}}
			}},
		{name: "new unracked device", refusal: `device "crane": location "STORE" (section) does not hold devices`,
			result: func(store, _ uuid.UUID) *TransformResult {
				id := uuid.New()
				return &TransformResult{Devices: map[uuid.UUID]*CaniDeviceType{id: {ID: id, Name: "crane", Location: store}}}
			}},
		{name: "new spare where modules are held",
			result: func(store, _ uuid.UUID) *TransformResult {
				id := uuid.New()
				return &TransformResult{Modules: map[uuid.UUID]*CaniModuleType{id: {ID: id, Name: "nic-spare", Location: store}}}
			}},
		{name: "new rack where racks are held",
			result: func(_, row uuid.UUID) *TransformResult {
				id := uuid.New()
				return &TransformResult{Racks: map[uuid.UUID]*CaniRackType{id: {ID: id, Name: "r02", Location: row}}}
			}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inv, store, row := placementInventory()
			inv.Racks[rackID] = &CaniRackType{ID: rackID, Name: "r01", Location: row}
			racksBefore := len(inv.Racks)

			// Act.
			_, err := inv.MergeTransformResult(tt.result(store, row))

			// Assert.
			if tt.refusal == "" {
				if err != nil {
					t.Fatalf("MergeTransformResult() error = %v, want nil", err)
				}
				return
			}
			if err == nil || !errors.Is(err, ErrLocationRefuses) || !strings.Contains(err.Error(), tt.refusal) {
				t.Fatalf("MergeTransformResult() error = %v, want an ErrLocationRefuses containing %q", err, tt.refusal)
			}
			if len(inv.Racks) != racksBefore || inv.Racks[rackID].Location != row || len(inv.Devices) != 0 {
				t.Errorf("a refused merge changed the inventory: racks = %d, r01 at %s, devices = %d",
					len(inv.Racks), inv.Racks[rackID].Location, len(inv.Devices))
			}
		})
	}
}

// TestMergeTransformResult_KeepsHardwareAlreadyWhereItIsNotHeld verifies a
// merge that restates hardware the inventory already has at a location
// which does not hold it is not refused.
//
// Why it matters: an inventory stored before the rule existed may hold such
// placements. Refusing every later import because of them would lock the
// operator out of the import that repairs them; the audit reports them.
// Inputs: an inventory with rack r01 already at STORE, which holds modules
// only; a result that restates r01 at STORE with a new serial.
// Outputs: no error, and the serial stored.
// Data choice: the serial changes so the merge has something to apply.
func TestMergeTransformResult_KeepsHardwareAlreadyWhereItIsNotHeld(t *testing.T) {
	// Arrange.
	inv, store, _ := placementInventory()
	rackID := uuid.New()
	inv.Racks[rackID] = &CaniRackType{ID: rackID, Name: "r01", Location: store}
	result := &TransformResult{Racks: map[uuid.UUID]*CaniRackType{rackID: {ID: rackID, Name: "r01", Location: store, Serial: "SN-1"}}}

	// Act.
	_, err := inv.MergeTransformResult(result)

	// Assert.
	if err != nil {
		t.Fatalf("MergeTransformResult() error = %v, want nil", err)
	}
	if got := inv.Racks[rackID].Serial; got != "SN-1" {
		t.Errorf("rack serial = %q, want SN-1", got)
	}
}

// TestPlacingHardwareAsksTheLocation verifies each way the CLI places
// hardware at a location asks the same rule, and leaves the hardware where
// it was when the location refuses.
//
// Why it matters: adding a rack compared the two spellings of a content
// type as text and refused a rack where racks were listed, while moving a
// rack and placing a device were never checked at all.
// Inputs: STORE, which lists dcim.module only, and BAY2, which lists
// dcim.rack and dcim.device; a rack and a device placed at each by AddRack,
// MoveRack and SetDeviceLocation. Outputs: BAY2 accepts all three, STORE
// refuses all three with ErrLocationRefuses and nothing is changed.
// Data choice: BAY2's list is qualified, the spelling the sheet stores and
// the one AddRack used to refuse.
func TestPlacingHardwareAsksTheLocation(t *testing.T) {
	// Arrange.
	inv, store, _ := placementInventory()
	bay := uuid.New()
	inv.Locations[bay] = &CaniLocationType{ID: bay, Name: "BAY2", LocationType: "section", ContentTypes: []string{"dcim.rack", "dcim.device"}}
	standing := &CaniRackType{ID: uuid.New(), Name: "r01", Location: bay}
	device := &CaniDeviceType{ID: uuid.New(), Name: "crane"}

	// Act.
	added := inv.AddRack(standing)
	refusedAdd := inv.AddRack(&CaniRackType{ID: uuid.New(), Name: "r02", Location: store})
	refusedMove := inv.MoveRack(standing.ID, store)
	placed := inv.SetDeviceLocation(device, bay)
	refusedPlace := inv.SetDeviceLocation(device, store)

	// Assert.
	if added != nil || placed != nil {
		t.Fatalf("AddRack / SetDeviceLocation at BAY2 = %v / %v, want both accepted", added, placed)
	}
	for name, err := range map[string]error{"AddRack": refusedAdd, "MoveRack": refusedMove, "SetDeviceLocation": refusedPlace} {
		if !errors.Is(err, ErrLocationRefuses) {
			t.Errorf("%s at STORE = %v, want ErrLocationRefuses", name, err)
		}
	}
	if len(inv.Racks) != 1 || standing.Location != bay || device.Location != bay {
		t.Errorf("a refusal changed the inventory: racks = %d, r01 at %s, crane at %s", len(inv.Racks), standing.Location, device.Location)
	}
}
