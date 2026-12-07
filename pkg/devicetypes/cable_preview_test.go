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
	"testing"

	"github.com/google/uuid"
)

// cableByPorts returns a cable recorded by the owner and the name of the
// port at each end, as an import hands one over before the merge has
// looked up the interfaces.
func cableByPorts(id uuid.UUID, label, status string, aOwner uuid.UUID, aPort string, bOwner uuid.UUID, bPort string) *CaniCableType {
	c := &CaniCableType{ID: id, Label: label, TerminationADevice: aOwner, TerminationAPort: aPort, TerminationBDevice: bOwner, TerminationBPort: bPort}
	c.Status = status
	return c
}

// twoDevices returns an inventory holding devices "a" and "b" and their
// UUIDs.
func twoDevices() (*Inventory, uuid.UUID, uuid.UUID) {
	inv := NewInventory()
	a, b := uuid.New(), uuid.New()
	inv.Devices[a] = &CaniDeviceType{ID: a, Name: "a"}
	inv.Devices[b] = &CaniDeviceType{ID: b, Name: "b"}
	return inv, a, b
}

// TestPreviewCables_TellsARecabledCableFromAChangedOne verifies the preview
// counts a new cable, gives each re-cabled cable with where it ran and
// where it will run and any value that changes with it, gives every other
// changed cable with its changes — status, length, colour, tags, label
// and type, and the custom fields and extra values by key — and counts
// only a truly restated cable as unchanged, in label order.
//
// Why it matters: a cabling work order is reviewed from this by the team
// that wrote it and read as a checklist by the team that executes it. An
// edit counted as "unchanged" reaches the datastore unseen.
// Inputs: an inventory with devices a and b, a card in a's bay PCIe2 owning
// interface "Port 2", and stored cables C-1 (a:iLO <-> b:iLO, Connected),
// C-2 (a:PCIe2/Port 1 <-> b:HSN 0, Planned, 3 m, owner hpc), C-3 (a:HSN 1
// <-> b:HSN 1), C-4, recorded against the chassis as a:Port 2 <-> b:HSN 1
// with both interface UUIDs, and an unlabelled, untyped cable a:Gig-E 1 <->
// b:Gig-E 1; a result that moves C-1 to b:HSN 0 as Planned under its own
// UUID, restates C-2 as Connected, 5 m long and owned by net, restates C-3
// with colour orange, tag x and an extra Finding value, restates C-4
// against the card with the same interface UUIDs, labels and types the
// unlabelled cable as C-5, and adds an unlabelled a:HSN 0 <-> b:iLO.
// Outputs: one added, one unchanged, C-1 re-cabled with its status change,
// and C-2, C-3 and C-5 changed; nothing for a result with no cables or for
// no result.
// Data choice: C-2 ends on a card's port to pin the bay-qualified name; C-3
// keeps its UUID to pin the lookup of an adopted cable; C-4 pins that the
// interface UUIDs, not the owner recorded, decide whether a cable moved.
func TestPreviewCables_TellsARecabledCableFromAChangedOne(t *testing.T) {
	inv, a, b := twoDevices()
	nic, port2, hsn1 := uuid.New(), uuid.New(), uuid.New()
	inv.Modules[nic] = &CaniModuleType{ID: nic, Name: "a-PCIe2", ParentDevice: a, ModuleBayName: "PCIe2",
		Interfaces: []InterfaceSpec{{ID: port2, Name: "Port 2"}}}
	stored := func(c *CaniCableType) *CaniCableType { inv.Cables[c.ID] = c; return c }
	c1 := stored(cableByPorts(uuid.New(), "C-1", "Connected", a, "iLO", b, "iLO"))
	c2 := stored(cableByPorts(uuid.New(), "C-2", "Planned", nic, "Port 1", b, "HSN 0"))
	c2.Length, c2.LengthUnit, c2.CustomFields = new(float64), "m", map[string]any{"owner": "hpc"}
	*c2.Length = 3
	c3 := stored(cableByPorts(uuid.New(), "C-3", "Connected", a, "HSN 1", b, "HSN 1"))
	c4 := stored(cableByPorts(uuid.New(), "C-4", "Connected", a, "Port 2", b, "HSN 1"))
	c4.TerminationA, c4.TerminationB = port2, hsn1
	c5 := stored(cableByPorts(uuid.New(), "", "Connected", a, "Gig-E 1", b, "Gig-E 1"))

	result := &TransformResult{Cables: map[uuid.UUID]*CaniCableType{}}
	incoming := func(c *CaniCableType) *CaniCableType { result.Cables[c.ID] = c; return c }
	incoming(cableByPorts(c1.ID, "C-1", "Planned", a, "iLO", b, "HSN 0"))
	longer := incoming(cableByPorts(uuid.New(), "C-2", "Connected", nic, "Port 1", b, "HSN 0"))
	longer.Length, longer.LengthUnit, longer.CustomFields = new(float64), "m", map[string]any{"owner": "net"}
	*longer.Length = 5
	restated := incoming(cableByPorts(c3.ID, "C-3", "Connected", a, "HSN 1", b, "HSN 1"))
	restated.Color, restated.Tags = "orange", []string{"x"}
	restated.SetProviderMeta("dcim", "columns", map[string]any{"Finding": "reseated"})
	incoming(cableByPorts(uuid.New(), "", "Planned", a, "HSN 0", b, "iLO"))
	onCard := incoming(cableByPorts(uuid.New(), "C-4", "Connected", nic, "Port 2", b, "HSN 1"))
	onCard.TerminationA, onCard.TerminationB = port2, hsn1
	incoming(cableByPorts(c5.ID, "C-5", "Connected", a, "Gig-E 1", b, "Gig-E 1")).Slug = "hpe-3m-cat6-stp"

	got := inv.PreviewCables(result)

	want := CablePreview{
		Added:     1,
		Unchanged: 1,
		Recabled: []CableEdit{{Name: "C-1", Was: "a:iLO <-> b:iLO", Ends: "a:iLO <-> b:HSN 0",
			Fields: []FieldChange{{Field: "status", Old: "Connected", New: "Planned"}}}},
		Changed: []CableEdit{
			{Name: "C-2", Was: "a:PCIe2/Port 1 <-> b:HSN 0", Ends: "a:PCIe2/Port 1 <-> b:HSN 0",
				Fields: []FieldChange{{Field: "status", Old: "Planned", New: "Connected"}, {Field: "length", Old: "3 m", New: "5 m"}},
				Values: []string{"owner"}},
			{Name: "C-3", Was: "a:HSN 1 <-> b:HSN 1", Ends: "a:HSN 1 <-> b:HSN 1",
				Fields: []FieldChange{{Field: "color", New: "orange"}, {Field: "tags", New: "x"}}, Values: []string{"Finding"}},
			{Name: "C-5", Was: "a:Gig-E 1 <-> b:Gig-E 1", Ends: "a:Gig-E 1 <-> b:Gig-E 1",
				Fields: []FieldChange{{Field: "label", New: "C-5"}, {Field: "type", New: "hpe-3m-cat6-stp"}}},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("PreviewCables() =\n%+v\nwant\n%+v", got, want)
	}
	if none := inv.PreviewCables(&TransformResult{}); !reflect.DeepEqual(none, CablePreview{}) {
		t.Errorf("PreviewCables(a result with no cables) = %+v, want nothing", none)
	}
	if none := inv.PreviewCables(nil); !reflect.DeepEqual(none, CablePreview{}) {
		t.Errorf("PreviewCables(no result) = %+v, want nothing", none)
	}
}

// TestPreviewCables_SpareCables verifies a cable with no ends reads as "not
// connected": a spare restated is unchanged, a spare given ends is
// re-cabled from "not connected", and a new spare is one to add.
//
// Why it matters: a bill of materials leaves spare cables, and the team
// that connects them reviews the preview before it writes. An absent end
// used to read as a zero UUID, which looks like a broken inventory.
// Inputs: stored spares S-1 and S-2 and devices a and b; a result that
// restates S-1, connects S-2 from a:iLO to b:iLO and adds a spare S-3.
// Outputs: one added, one unchanged, and S-2 re-cabled from "not
// connected" to its two ends.
// Data choice: both stored spares keep their UUIDs in the result, as an
// import that adopts them hands them over, so only their ends can differ.
func TestPreviewCables_SpareCables(t *testing.T) {
	inv, a, b := twoDevices()
	s1, s2, s3 := uuid.New(), uuid.New(), uuid.New()
	inv.Cables[s1] = &CaniCableType{ID: s1, Label: "S-1"}
	inv.Cables[s2] = &CaniCableType{ID: s2, Label: "S-2"}
	result := &TransformResult{Cables: map[uuid.UUID]*CaniCableType{
		s1: {ID: s1, Label: "S-1"},
		s2: cableByPorts(s2, "S-2", "", a, "iLO", b, "iLO"),
		s3: {ID: s3, Label: "S-3"},
	}}

	got := inv.PreviewCables(result)

	want := CablePreview{Added: 1, Unchanged: 1,
		Recabled: []CableEdit{{Name: "S-2", Was: "not connected", Ends: "a:iLO <-> b:iLO"}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("PreviewCables() =\n%+v\nwant\n%+v", got, want)
	}
}

// TestPreviewCables_ReusedPorts verifies a cable on the two ports a moved
// cable leaves is counted as one to add.
//
// Why it matters: a work order that moves a labelled cable and reuses its
// ports is reviewed from this. The new cable has the stored cable's old
// ends, so matched against the inventory as it stands it read as that cable
// losing its label, and the preview showed nothing to add.
// Inputs: a stored cable C-1 from a:iLO to b:iLO; a result that moves C-1
// to the HSN 1 ports under its UUID and has an unlabelled cable from a:iLO
// to b:iLO.
// Outputs: one added, none unchanged, and C-1 re-cabled to the HSN 1 ports.
// Data choice: the new cable is unlabelled, so its ends are the only way it
// could be taken for the stored cable.
func TestPreviewCables_ReusedPorts(t *testing.T) {
	inv, a, b := twoDevices()
	c1, added := uuid.New(), uuid.New()
	inv.Cables[c1] = cableByPorts(c1, "C-1", "", a, "iLO", b, "iLO")
	result := &TransformResult{Cables: map[uuid.UUID]*CaniCableType{
		c1:    cableByPorts(c1, "C-1", "", a, "HSN 1", b, "HSN 1"),
		added: cableByPorts(added, "", "", a, "iLO", b, "iLO"),
	}}

	got := inv.PreviewCables(result)

	want := CablePreview{Added: 1,
		Recabled: []CableEdit{{Name: "C-1", Was: "a:iLO <-> b:iLO", Ends: "a:HSN 1 <-> b:HSN 1"}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("PreviewCables() =\n%+v\nwant\n%+v", got, want)
	}
}

// TestPreviewCables_NamesAPortByItsDeviceAsTheResultLeavesIt verifies a
// cable reads by the name the result gives a device, for a port of the
// device and for a port of a stored card the result does not carry.
//
// Why it matters: the preview is read beside the sheet or the system the
// result came from, which knows the device by its new name only. A cable
// that read by the old name on one end would look like a different cable,
// and a renamed device would make every cable on it look re-cabled.
// Inputs: a stored device "a" with a card in bay PCIe2, and a stored cable
// C-1 from the card's Port 1 to b:iLO; a result that carries device "a" as
// "node-a" under its UUID, without the card, and C-1 with a new status.
// Outputs: C-1 changed, not re-cabled, running from node-a:PCIe2/Port 1.
// Data choice: the card is left out of the result, as a work order that
// touches one device leaves out what is in it.
func TestPreviewCables_NamesAPortByItsDeviceAsTheResultLeavesIt(t *testing.T) {
	inv, a, b := twoDevices()
	nic, c1 := uuid.New(), uuid.New()
	inv.Modules[nic] = &CaniModuleType{ID: nic, Name: "a-PCIe2", ParentDevice: a, ModuleBayName: "PCIe2"}
	inv.Cables[c1] = cableByPorts(c1, "C-1", "Planned", nic, "Port 1", b, "iLO")
	result := &TransformResult{
		Devices: map[uuid.UUID]*CaniDeviceType{a: {ID: a, Name: "node-a"}},
		Cables:  map[uuid.UUID]*CaniCableType{c1: cableByPorts(c1, "C-1", "Connected", nic, "Port 1", b, "iLO")},
	}

	got := inv.PreviewCables(result)

	want := CablePreview{Changed: []CableEdit{{Name: "C-1", Was: "b:iLO <-> node-a:PCIe2/Port 1", Ends: "b:iLO <-> node-a:PCIe2/Port 1",
		Fields: []FieldChange{{Field: "status", Old: "Planned", New: "Connected"}}}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("PreviewCables() =\n%+v\nwant\n%+v", got, want)
	}
}
