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
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// The objects of changeInventory have fixed UUIDs, so a list ordered by
// name and then by UUID reads the same on every run.
var (
	chSite    = uuid.MustParse("00000000-0000-4000-8000-000000000001")
	chRack    = uuid.MustParse("00000000-0000-4000-8000-000000000002")
	chRack2   = uuid.MustParse("00000000-0000-4000-8000-000000000003")
	chServer  = uuid.MustParse("00000000-0000-4000-8000-000000000004")
	chSwitch  = uuid.MustParse("00000000-0000-4000-8000-000000000005")
	chCard    = uuid.MustParse("00000000-0000-4000-8000-000000000006")
	chCable   = uuid.MustParse("00000000-0000-4000-8000-000000000007")
	chFru     = uuid.MustParse("00000000-0000-4000-8000-000000000008")
	chVRF     = uuid.MustParse("00000000-0000-4000-8000-000000000009")
	chVLAN    = uuid.MustParse("00000000-0000-4000-8000-00000000000a")
	chPrefix  = uuid.MustParse("00000000-0000-4000-8000-00000000000b")
	chAddress = uuid.MustParse("00000000-0000-4000-8000-00000000000c")
	chEth0    = uuid.MustParse("00000000-0000-4000-8000-000000000010")
	chEth1    = uuid.MustParse("00000000-0000-4000-8000-000000000011")
	chPort1   = uuid.MustParse("00000000-0000-4000-8000-000000000012")
	chPort2   = uuid.MustParse("00000000-0000-4000-8000-000000000013")
	chCardP1  = uuid.MustParse("00000000-0000-4000-8000-000000000014")
)

// changeInventory returns an inventory with at least one object of every
// kind a change can name. The devices and the card are of types the
// hardware library has, because the merge leaves out hardware of a type it
// does not know. It holds a site, two racks, a server with two ports and
// two bays, a switch with two ports, an unnamed card in the server's first
// bay with a port of its own, a labelled cable from the server to the
// switch, a power supply, a VRF, a VLAN, a prefix, an address on the
// server's first port, and one catalog entry of each sort.
func changeInventory(t *testing.T) *Inventory {
	t.Helper()
	inv := NewInventory()
	inv.Metadata = &InventoryMetadata{
		Roles:        []MetadataEntry{{Name: "Compute"}},
		Statuses:     []MetadataEntry{{Name: "Active"}},
		Tags:         []MetadataEntry{{Name: "prod"}},
		CustomFields: []CustomFieldDefinition{{Key: "owner", Label: "Owner", Type: "text", ContentTypes: []string{"dcim.device"}}},
	}
	inv.Locations[chSite] = &CaniLocationType{ID: chSite, Name: "DC1", LocationType: "Site"}
	inv.Racks[chRack] = &CaniRackType{ID: chRack, Name: "r1", Slug: "rack", UHeight: 42, Location: chSite}
	inv.Racks[chRack2] = &CaniRackType{ID: chRack2, Name: "r2", Slug: "rack", UHeight: 42, Location: chSite}
	server := &CaniDeviceType{
		ID: chServer, Name: "srv1", Slug: "hpe-proliant-dl380-gen11-8sff", Model: "DL380", Serial: "S-1", UHeight: 2,
		Parent: chRack, RackPosition: 10, Face: "front",
		Interfaces: []InterfaceSpec{{ID: chEth0, Name: "eth0", Type: "1000base-t"}, {ID: chEth1, Name: "eth1", Type: "1000base-t"}},
		ModuleBays: []ModuleBaySpec{{Name: "Slot 1", Position: "1"}, {Name: "Slot 2", Position: "2"}},
	}
	server.Status, server.Role, server.Tags = "Active", "Compute", []string{"prod", "gpu"}
	server.CustomFields = map[string]any{"owner": "hpc"}
	inv.Devices[chServer] = server
	inv.Devices[chSwitch] = &CaniDeviceType{
		ID: chSwitch, Name: "sw1", Slug: "hpe-aruba-2930f-48g-4sfp", Model: "8325", UHeight: 1, Parent: chRack, RackPosition: 40, Face: "front",
		Interfaces: []InterfaceSpec{{ID: chPort1, Name: "1", Type: "1000base-t"}, {ID: chPort2, Name: "2", Type: "1000base-t"}},
	}
	inv.Modules[chCard] = &CaniModuleType{
		ID: chCard, Slug: "hpe-2p-25gbe-pcie-nic", Model: "CX7", ParentDevice: chServer, ModuleBayName: "Slot 1",
		Interfaces: []InterfaceSpec{{ID: chCardP1, Name: "p1", Type: "25gbase-x-sfp28"}},
	}
	inv.Cables[chCable] = &CaniCableType{
		ID: chCable, Slug: "cat6", Label: "C-1",
		TerminationA: chEth0, TerminationADevice: chServer, TerminationAPort: "eth0",
		TerminationB: chPort1, TerminationBDevice: chSwitch, TerminationBPort: "1",
	}
	inv.Frus[chFru] = &CaniFruType{ID: chFru, Name: "psu1", Slug: "psu", Device: chServer}
	inv.VRFs[chVRF] = &CaniVRF{ID: chVRF, Name: "blue"}
	inv.VLANs[chVLAN] = &CaniVLAN{ID: chVLAN, Name: "mgmt", VID: 10}
	inv.Prefixes[chPrefix] = &CaniPrefix{ID: chPrefix, Prefix: "10.0.0.0/24", PrefixLen: 24, IPVersion: 4, VLAN: chVLAN}
	inv.IPAddresses[chAddress] = &CaniIPAddress{
		ID: chAddress, Host: "10.0.0.5", MaskLength: 24, Address: "10.0.0.5/24", IPVersion: 4,
		Parent: chPrefix, Interfaces: []uuid.UUID{chEth0},
	}
	if err := inv.RebuildDerivedState().Err(); err != nil {
		t.Fatalf("the inventory the tests start from is not valid: %v", err)
	}
	return inv
}

// changedCopy returns the inventory as the datastore would load it back,
// with one edit made to it.
func changedCopy(t *testing.T, inv *Inventory, edit func(*Inventory)) *Inventory {
	t.Helper()
	copied, err := cloneInventory(inv)
	if err != nil {
		t.Fatalf("copy the inventory: %v", err)
	}
	if err := copied.RebuildDerivedState().Err(); err != nil {
		t.Fatalf("rebuild the copy: %v", err)
	}
	if edit != nil {
		edit(copied)
	}
	return copied
}

func mustDiff(t *testing.T, before, after *Inventory) InventoryChanges {
	t.Helper()
	changes, err := DiffInventories(before, after)
	if err != nil {
		t.Fatalf("DiffInventories: %v", err)
	}
	return changes
}

// TestDiffInventories_SameStateReportsNothing verifies that an inventory
// compared with itself as the datastore loads it back, and with itself
// before its interfaces were given UUIDs, has no changes.
//
// Why it matters: an import that changes nothing must say so. A change
// reported for a value that only reads differently after a save and a
// load, or for a UUID assigned on load, would appear on every import and
// teach its reader to ignore the report.
// Inputs: an inventory with one object of every kind; its copy through the
// stored form with derived state rebuilt; and the same inventory with the
// UUIDs of its interfaces removed, compared with the copy. Outputs: no
// change in either comparison.
// Data choice: the inventory holds lists, nested values, references and an
// unnamed module, which are the values a round trip could store
// differently.
func TestDiffInventories_SameStateReportsNothing(t *testing.T) {
	inv := changeInventory(t)
	loaded := changedCopy(t, inv, nil)

	if changes := mustDiff(t, inv, loaded); !changes.Empty() {
		t.Errorf("changes between an inventory and its loaded copy = %+v, want none", changes)
	}

	unloaded := changedCopy(t, inv, func(c *Inventory) {
		for _, device := range c.Devices {
			for i := range device.Interfaces {
				device.Interfaces[i].ID = uuid.Nil
			}
		}
	})
	if changes := mustDiff(t, unloaded, loaded); !changes.Empty() {
		t.Errorf("changes when only the interface UUIDs differ = %+v, want none", changes)
	}
}

// TestDiffInventories_ReportsTheChangedValueOfEveryKind verifies that one
// value changed on an object of each kind is reported as that object, by
// the name a person knows it by, with the value before and after.
//
// Why it matters: the report is how a team sees what a sheet would do
// before it is saved. The report it replaces covered eight values of a
// device and nothing else, so a changed serial on a module, a MAC on a
// port or a VLAN ID went into the datastore unseen.
// Inputs: the inventory of every kind and, for each case, a copy with one
// edit. Outputs: exactly one changed object, with the kind, name and field
// changes of the case, and nothing added or removed.
// Data choice: one case for each of the fifteen kinds; the device case
// changes two values to show they are listed in path order, and the port
// of the unnamed card shows a module's port is named by device and bay as
// a sheet writes it.
func TestDiffInventories_ReportsTheChangedValueOfEveryKind(t *testing.T) {
	cases := []struct {
		kind   string
		edit   func(*Inventory)
		name   string
		id     uuid.UUID
		fields []FieldChange
	}{
		{KindRole, func(c *Inventory) { c.Metadata.Roles[0].Color = "ff0000" }, "Compute", uuid.Nil, []FieldChange{{"color", "", "ff0000"}}},
		{KindStatus, func(c *Inventory) { c.Metadata.Statuses[0].Description = "in service" }, "Active", uuid.Nil, []FieldChange{{"description", "", "in service"}}},
		{KindTag, func(c *Inventory) { c.Metadata.Tags[0].Color = "00ff00" }, "prod", uuid.Nil, []FieldChange{{"color", "", "00ff00"}}},
		{KindCustomField, func(c *Inventory) { c.Metadata.CustomFields[0].Label = "Team" }, "owner", uuid.Nil, []FieldChange{{"label", "Owner", "Team"}}},
		{KindLocation, func(c *Inventory) { c.Locations[chSite].Description = "north hall" }, "DC1", chSite, []FieldChange{{"description", "", "north hall"}}},
		{KindRack, func(c *Inventory) { c.Racks[chRack].UHeight = 48 }, "r1", chRack, []FieldChange{{"uHeight", "42", "48"}}},
		{KindDevice, func(c *Inventory) { c.Devices[chServer].Serial, c.Devices[chServer].RackPosition = "S-2", 12 }, "srv1", chServer,
			[]FieldChange{{"rackPosition", "10", "12"}, {"serial", "S-1", "S-2"}}},
		{KindModule, func(c *Inventory) { c.Modules[chCard].Serial = "M-1" }, "srv1/Slot 1", chCard, []FieldChange{{"serial", "", "M-1"}}},
		{KindInterface, func(c *Inventory) { c.Devices[chServer].Interfaces[1].MacAddress = "aa:bb:cc:dd:ee:01" }, "srv1:eth1", chEth1,
			[]FieldChange{{"macAddress", "", "aa:bb:cc:dd:ee:01"}}},
		{KindInterface, func(c *Inventory) { c.Modules[chCard].Interfaces[0].Description = "uplink" }, "srv1:Slot 1/p1", chCardP1,
			[]FieldChange{{"description", "", "uplink"}}},
		{KindCable, func(c *Inventory) { c.Cables[chCable].Color = "blue" }, "C-1", chCable, []FieldChange{{"color", "", "blue"}}},
		{KindFRU, func(c *Inventory) { c.Frus[chFru].Serial = "P-1" }, "psu1", chFru, []FieldChange{{"serial", "", "P-1"}}},
		{KindVRF, func(c *Inventory) { c.VRFs[chVRF].RD = "65000:1" }, "blue", chVRF, []FieldChange{{"rd", "", "65000:1"}}},
		{KindVLAN, func(c *Inventory) { c.VLANs[chVLAN].VID = 20 }, "mgmt", chVLAN, []FieldChange{{"vid", "10", "20"}}},
		{KindPrefix, func(c *Inventory) { c.Prefixes[chPrefix].Description = "management" }, "10.0.0.0/24", chPrefix, []FieldChange{{"description", "", "management"}}},
		{KindIPAddress, func(c *Inventory) { c.IPAddresses[chAddress].DNSName = "srv1.example.com" }, "10.0.0.5/24", chAddress,
			[]FieldChange{{"dnsName", "", "srv1.example.com"}}},
	}
	inv := changeInventory(t)
	for _, tc := range cases {
		t.Run(tc.kind+" "+tc.name, func(t *testing.T) {
			changes := mustDiff(t, inv, changedCopy(t, inv, tc.edit))

			want := []ObjectChange{{Kind: tc.kind, ID: tc.id, Name: tc.name, Fields: tc.fields}}
			if !reflect.DeepEqual(changes.Changed, want) {
				t.Errorf("changed = %+v, want %+v", changes.Changed, want)
			}
			if len(changes.Added)+len(changes.Removed) != 0 {
				t.Errorf("added %+v and removed %+v, want neither", changes.Added, changes.Removed)
			}
		})
	}
}

// named lists the kind and name of each change, in order.
func named(changes []ObjectChange) []string {
	out := make([]string, 0, len(changes))
	for _, change := range changes {
		out = append(out, change.Kind+" "+change.Name)
	}
	return out
}

// TestDiffInventories_ListsWhatWasAddedAndRemoved verifies that every
// object one state has and the other lacks is listed once, as added or as
// removed, ordered by kind and then by name, and that a missing inventory
// reads as an empty one.
//
// Why it matters: the first import of a site adds everything, and an
// import that declares its sheet complete removes what the sheet leaves
// out. Both lists are read by a person and compared between runs, so an
// object missing from them, or an order that differs from run to run,
// makes the report unusable as a record.
// Inputs: an empty inventory and the inventory of every kind, compared in
// both directions, then nil compared with the inventory. Outputs: the same
// twenty-one names, catalog first, then hardware from site to cable, then
// addressing, as added in one direction and removed in the other, with
// nothing changed.
// Data choice: two racks, two devices and five interfaces show the order
// within a kind, and the port of the card sorts among the server's ports
// because it is named by the server.
func TestDiffInventories_ListsWhatWasAddedAndRemoved(t *testing.T) {
	inv := changeInventory(t)
	want := []string{
		"role Compute", "status Active", "tag prod", "custom field owner",
		"location DC1", "rack r1", "rack r2", "device srv1", "device sw1", "module srv1/Slot 1",
		"interface srv1:Slot 1/p1", "interface srv1:eth0", "interface srv1:eth1", "interface sw1:1", "interface sw1:2",
		"cable C-1", "FRU psu1", "VRF blue", "VLAN mgmt", "prefix 10.0.0.0/24", "IP address 10.0.0.5/24",
	}

	added := mustDiff(t, NewInventory(), inv)
	removed := mustDiff(t, inv, NewInventory())
	fromNothing := mustDiff(t, nil, inv)

	if got := named(added.Added); !reflect.DeepEqual(got, want) {
		t.Errorf("added = %q, want %q", got, want)
	}
	if got := named(removed.Removed); !reflect.DeepEqual(got, want) {
		t.Errorf("removed = %q, want %q", got, want)
	}
	if !reflect.DeepEqual(fromNothing, added) {
		t.Errorf("changes from a nil inventory = %+v, want those from an empty one", fromNothing)
	}
	if len(added.Changed)+len(added.Removed)+len(removed.Changed)+len(removed.Added) != 0 {
		t.Errorf("added run %+v and removed run %+v list more than the one list each should", added, removed)
	}
}

// TestDiffInventories_NamesAnObjectOfAnotherNamespaceWithIt verifies that
// a VRF, a prefix and an address outside the default namespace are listed
// with their namespace in front, and that a value which refers to one
// reads the same way.
//
// Why it matters: a namespace exists so that one CIDR and one host can be
// used twice. A report that listed both as "10.0.0.0/24" would not say
// which of the two an import added or changed.
// Inputs: the inventory of every kind, which holds 10.0.0.0/24 and
// 10.0.0.5/24 in the default namespace, with a VRF, the same CIDR and the
// same host added in tenant-a and the server's primary address set to the
// new one. Outputs: the three added objects named "tenant-a/blue",
// "tenant-a/10.0.0.0/24" and "tenant-a/10.0.0.5/24", and the server's
// "primaryIpv4" reading "tenant-a/10.0.0.5/24".
// Data choice: the address records no namespace of its own and takes it
// from its prefix, which is how an address is stored once it has one.
func TestDiffInventories_NamesAnObjectOfAnotherNamespaceWithIt(t *testing.T) {
	inv := changeInventory(t)
	vrf, prefix, address := uuid.MustParse("00000000-0000-4000-8000-000000000021"), uuid.MustParse("00000000-0000-4000-8000-000000000022"), uuid.MustParse("00000000-0000-4000-8000-000000000023")

	changes := mustDiff(t, inv, changedCopy(t, inv, func(c *Inventory) {
		c.VRFs[vrf] = &CaniVRF{ID: vrf, Name: "blue", Namespace: "tenant-a"}
		c.Prefixes[prefix] = &CaniPrefix{ID: prefix, Prefix: "10.0.0.0/24", Namespace: "tenant-a", PrefixLen: 24, IPVersion: 4}
		c.IPAddresses[address] = &CaniIPAddress{ID: address, Host: "10.0.0.5", MaskLength: 24, Address: "10.0.0.5/24", IPVersion: 4, Parent: prefix}
		c.Devices[chServer].PrimaryIPv4 = address
	}))

	want := []string{"VRF tenant-a/blue", "prefix tenant-a/10.0.0.0/24", "IP address tenant-a/10.0.0.5/24"}
	if got := named(changes.Added); !reflect.DeepEqual(got, want) {
		t.Errorf("added = %q, want %q", got, want)
	}
	wantChanged := []ObjectChange{{Kind: KindDevice, ID: chServer, Name: "srv1", Fields: []FieldChange{{"primaryIpv4", "", "tenant-a/10.0.0.5/24"}}}}
	if !reflect.DeepEqual(changes.Changed, wantChanged) {
		t.Errorf("changed = %+v, want %+v", changes.Changed, wantChanged)
	}
}

// TestDiffInventories_NamesAVLANThatSharesItsNameWithItsLocation verifies
// that a VLAN is listed by its name alone while no other VLAN has it, with
// its location in front once one does, and with its ID as well once
// another VLAN has the name at that location; and that a value which
// refers to such a VLAN reads the same way.
//
// Why it matters: every site has a VLAN called mgmt. A report that listed
// each as "mgmt" would not say which site's VLAN an import changed, or
// which of the two a prefix was moved to.
// Inputs: the inventory of every kind, which holds mgmt with no location,
// with mgmt and two VLANs called spare added at the site, a VLAN called
// data added, and the prefix tied to the site's mgmt. Outputs: the added
// VLANs are named "DC1/mgmt", "DC1/spare (VID 100)", "DC1/spare (VID 101)"
// and "data", and the prefix's "vlan" reads "/mgmt" before and "DC1/mgmt"
// after.
// Data choice: the VLAN the inventory starts with has no location, and is
// named with a slash alone in front once it shares its name, which is how
// a sheet writes a reference to it. data shows a name of its own stays as
// it is.
func TestDiffInventories_NamesAVLANThatSharesItsNameWithItsLocation(t *testing.T) {
	inv := changeInventory(t)
	site, spare1, spare2, data := uuid.MustParse("00000000-0000-4000-8000-000000000031"), uuid.MustParse("00000000-0000-4000-8000-000000000032"),
		uuid.MustParse("00000000-0000-4000-8000-000000000033"), uuid.MustParse("00000000-0000-4000-8000-000000000034")

	changes := mustDiff(t, inv, changedCopy(t, inv, func(c *Inventory) {
		c.VLANs[site] = &CaniVLAN{ID: site, Name: "mgmt", VID: 10, Location: chSite}
		c.VLANs[spare1] = &CaniVLAN{ID: spare1, Name: "spare", VID: 100, Location: chSite}
		c.VLANs[spare2] = &CaniVLAN{ID: spare2, Name: "spare", VID: 101, Location: chSite}
		c.VLANs[data] = &CaniVLAN{ID: data, Name: "data", VID: 20, Location: chSite}
		c.Prefixes[chPrefix].VLAN = site
	}))

	want := []string{"VLAN DC1/mgmt", "VLAN DC1/spare (VID 100)", "VLAN DC1/spare (VID 101)", "VLAN data"}
	if got := named(changes.Added); !reflect.DeepEqual(got, want) {
		t.Errorf("added = %q, want %q", got, want)
	}
	wantChanged := []ObjectChange{{Kind: KindPrefix, ID: chPrefix, Name: "10.0.0.0/24", Fields: []FieldChange{{"vlan", "/mgmt", "DC1/mgmt"}}}}
	if !reflect.DeepEqual(changes.Changed, wantChanged) {
		t.Errorf("changed = %+v, want %+v", changes.Changed, wantChanged)
	}
}

// TestDiffInventories_ListsChangedObjectsByKindThenName verifies that the
// objects a comparison finds changed are listed by kind and then by name,
// in the same order on every run.
//
// Why it matters: the list is read top to bottom and compared between a
// dry run and the import that follows it. The objects are held in maps,
// which Go reads in a different order each time, so a list in the order
// they were found in would differ between two runs over the same sheet.
// Inputs: the inventory of every kind with a description or serial number
// changed on the site, both racks, both devices, the card, a port and the
// cable, compared mapOrderRuns times. Outputs: the eight objects in the
// order site, racks, devices, module, interface, cable, every time.
// Data choice: two racks and two devices put a second object under each of
// two kinds, so both the order of kinds and the order of names are shown.
func TestDiffInventories_ListsChangedObjectsByKindThenName(t *testing.T) {
	inv := changeInventory(t)
	edited := changedCopy(t, inv, func(c *Inventory) {
		c.Locations[chSite].Description, c.Racks[chRack].Description, c.Racks[chRack2].Description = "x", "x", "x"
		c.Devices[chServer].Serial, c.Devices[chSwitch].Serial, c.Modules[chCard].Serial = "x", "x", "x"
		c.Devices[chSwitch].Interfaces[0].Description, c.Cables[chCable].Color = "x", "x"
	})
	want := []string{"location DC1", "rack r1", "rack r2", "device srv1", "device sw1", "module srv1/Slot 1", "interface sw1:1", "cable C-1"}

	for run := 0; run < mapOrderRuns; run++ {
		if got := named(mustDiff(t, inv, edited).Changed); !reflect.DeepEqual(got, want) {
			t.Fatalf("run %d: changed = %q, want %q", run, got, want)
		}
	}
}

// TestDiffInventories_ReadsACableByWhereItRuns verifies that the two ends
// of a cable are compared as one value in a fixed order, and that a cable
// with no label is named by its ends.
//
// Why it matters: an end is stored as a port, an owner and a port name, so
// a cable moved to another device changed six stored values and would read
// as six lines, while a sheet that lists the same cable with its ends the
// other way round would read as a change when the cable has not moved.
// A cable made against a chassis and the same cable made against the card
// in it record different owners for one port, and must read the same.
// Inputs: the cable from srv1:eth0 to sw1:1 with its ends swapped; with its
// far end moved to sw1:2; run to the card's port and recorded once against
// the server and once against the card; run to a port the card does not
// have; with its label removed; and with both its label and its ends
// removed. Outputs: no change for the swap; one change of "ends" for the
// move; no change between the two owners; the name "srv1:Slot 1/p9 <->
// srv1:eth0" for the unknown port; "srv1:eth0 <-> sw1:1" for the cable
// with no label; and "(unlabelled)" for the cable with neither.
// Data choice: the move keeps one end, so the old and new values share a
// port and only the whole text tells them apart; the unknown port is on a
// card, where an end named by its owner alone would not read as a sheet
// writes it.
func TestDiffInventories_ReadsACableByWhereItRuns(t *testing.T) {
	inv := changeInventory(t)

	swapped := mustDiff(t, inv, changedCopy(t, inv, func(c *Inventory) {
		cable := c.Cables[chCable]
		cable.TerminationA, cable.TerminationB = cable.TerminationB, cable.TerminationA
		cable.TerminationADevice, cable.TerminationBDevice = cable.TerminationBDevice, cable.TerminationADevice
		cable.TerminationAPort, cable.TerminationBPort = cable.TerminationBPort, cable.TerminationAPort
	}))
	if !swapped.Empty() {
		t.Errorf("changes for a cable with its ends swapped = %+v, want none", swapped)
	}

	moved := mustDiff(t, inv, changedCopy(t, inv, func(c *Inventory) {
		c.Cables[chCable].TerminationB, c.Cables[chCable].TerminationBPort = chPort2, "2"
	}))
	want := []ObjectChange{{Kind: KindCable, ID: chCable, Name: "C-1", Fields: []FieldChange{{"ends", "srv1:eth0 <-> sw1:1", "srv1:eth0 <-> sw1:2"}}}}
	if !reflect.DeepEqual(moved.Changed, want) {
		t.Errorf("changes for a moved cable = %+v, want %+v", moved.Changed, want)
	}

	onChassis := changedCopy(t, inv, func(c *Inventory) {
		c.Cables[chCable].TerminationB, c.Cables[chCable].TerminationBDevice, c.Cables[chCable].TerminationBPort = chCardP1, chServer, "p1"
	})
	onCard := changedCopy(t, inv, func(c *Inventory) {
		c.Cables[chCable].TerminationB, c.Cables[chCable].TerminationBDevice, c.Cables[chCable].TerminationBPort = chCardP1, chCard, "p1"
	})
	if changes := mustDiff(t, onChassis, onCard); !changes.Empty() {
		t.Errorf("changes when only the owner recorded for a card's port differs = %+v, want none", changes)
	}
	unknownPort := mustDiff(t, nil, changedCopy(t, inv, func(c *Inventory) {
		c.Cables[chCable].Label, c.Cables[chCable].TerminationB, c.Cables[chCable].TerminationBDevice, c.Cables[chCable].TerminationBPort = "", uuid.Nil, chCard, "p9"
	}))
	if got := named(unknownPort.Added); !slices.Contains(got, "cable srv1:Slot 1/p9 <-> srv1:eth0") {
		t.Errorf("added = %q, want the cable to a port the card does not have named by the card's bay", got)
	}

	unlabelled := mustDiff(t, nil, changedCopy(t, inv, func(c *Inventory) { c.Cables[chCable].Label = "" }))
	spare := mustDiff(t, nil, changedCopy(t, inv, func(c *Inventory) { c.Cables[chCable] = &CaniCableType{ID: chCable, Slug: "cat6"} }))
	for wantName, changes := range map[string]InventoryChanges{"cable srv1:eth0 <-> sw1:1": unlabelled, "cable (unlabelled)": spare} {
		if got := named(changes.Added); !slices.Contains(got, wantName) {
			t.Errorf("added = %q, want it to name %q", got, wantName)
		}
	}
}

// TestDiffInventories_ReadsListsAndNestedValuesByWhatTheyHold verifies how
// values that are not one plain value are compared: a list of plain values
// as its sorted contents, a list of components by the name of each, and a
// nested value by the path of its keys.
//
// Why it matters: lists of plain values are stored in an order that means
// nothing and that one of them, the parts of a device, is rebuilt in on
// every load, so comparing them in order reports changes that are not
// there. A component added in the middle of a list compared by position
// reads as a change to every component after it.
// Inputs: the server with its tags reordered; with a tag added; with a bay
// added between its two bays; and with the owner in its custom fields
// changed. Outputs: nothing; "tags" from "gpu, prod" to "gpu, new, prod";
// the name and position of the new bay only; and "customFields.owner" from
// "hpc" to "ai".
// Data choice: the new bay goes between the two stored ones, the place
// where comparing by position would report the bay after it too.
func TestDiffInventories_ReadsListsAndNestedValuesByWhatTheyHold(t *testing.T) {
	cases := []struct {
		name string
		edit func(*CaniDeviceType)
		want []FieldChange
	}{
		{"tags reordered", func(d *CaniDeviceType) { d.Tags = []string{"gpu", "prod"} }, nil},
		{"tag added", func(d *CaniDeviceType) { d.Tags = append(d.Tags, "new") }, []FieldChange{{"tags", "gpu, prod", "gpu, new, prod"}}},
		{"bay added in the middle", func(d *CaniDeviceType) {
			d.ModuleBays = []ModuleBaySpec{d.ModuleBays[0], {Name: "Slot 1b", Position: "1b"}, d.ModuleBays[1]}
		}, []FieldChange{{"moduleBays[Slot 1b].name", "", "Slot 1b"}, {"moduleBays[Slot 1b].position", "", "1b"}}},
		{"nested value", func(d *CaniDeviceType) { d.CustomFields["owner"] = "ai" }, []FieldChange{{"customFields.owner", "hpc", "ai"}}},
	}
	inv := changeInventory(t)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			changes := mustDiff(t, inv, changedCopy(t, inv, func(c *Inventory) { tc.edit(c.Devices[chServer]) }))

			var got []FieldChange
			if len(changes.Changed) == 1 {
				got = changes.Changed[0].Fields
			}
			if !reflect.DeepEqual(got, tc.want) || len(changes.Changed) > 1 {
				t.Errorf("changed = %+v, want the server with fields %+v", changes.Changed, tc.want)
			}
		})
	}
}

// TestDiffInventories_ReadsAReferenceAsTheObjectItNames verifies that a
// stored UUID reads as the name of the object it refers to, as nothing when
// it is not set, and as the UUID when it refers to nothing the inventory
// has.
//
// Why it matters: a device moved to another rack is stored as a changed
// UUID. A report of two UUIDs cannot be checked against a sheet, which
// names the rack.
// Inputs: the server moved from r1 to r2 with the address on its port made
// its primary address; then the server given a parent that is no object of
// the inventory. Outputs: "parent" from "r1" to "r2" and "primaryIpv4" from
// nothing to "10.0.0.5/24"; then "parent" from "r1" to the UUID as text.
// Data choice: the primary address was not set before, which is the case
// where the stored form writes the all-zero UUID and it must read as
// nothing.
func TestDiffInventories_ReadsAReferenceAsTheObjectItNames(t *testing.T) {
	inv := changeInventory(t)
	stranger := uuid.MustParse("00000000-0000-4000-8000-0000000000ff")

	moved := mustDiff(t, inv, changedCopy(t, inv, func(c *Inventory) {
		c.Devices[chServer].Parent, c.Devices[chServer].PrimaryIPv4 = chRack2, chAddress
	}))
	lost := mustDiff(t, inv, changedCopy(t, inv, func(c *Inventory) { c.Devices[chServer].Parent = stranger }))

	wantMoved := []ObjectChange{{Kind: KindDevice, ID: chServer, Name: "srv1", Fields: []FieldChange{{"parent", "r1", "r2"}, {"primaryIpv4", "", "10.0.0.5/24"}}}}
	if !reflect.DeepEqual(moved.Changed, wantMoved) {
		t.Errorf("changed = %+v, want %+v", moved.Changed, wantMoved)
	}
	wantLost := []ObjectChange{{Kind: KindDevice, ID: chServer, Name: "srv1", Fields: []FieldChange{{"parent", "r1", stranger.String()}}}}
	if !reflect.DeepEqual(lost.Changed, wantLost) {
		t.Errorf("changed = %+v, want %+v", lost.Changed, wantLost)
	}
}

// TestDiffInventories_ReadsARenamedObjectByItsNewName verifies that an
// object renamed between the two states is listed under its new name, that
// what is named after it is too, and that a value which refers to it does
// not read as changed.
//
// Why it matters: a sheet that renames a device would otherwise report
// every cable and module of that device as changed, because the name they
// are read by changed, and bury the changes that were made. A change
// listed under the old name cannot be found in the sheet that made it.
// Inputs: the server renamed from srv1 to node1 and the card in its bay
// given a serial number. Outputs: two changed objects, the device "node1"
// with "name" from "srv1" to "node1" and the module "node1/Slot 1" with its
// serial; the cable on the server's port and the ports are not listed.
// Data choice: the card has no name of its own, so it is known by the
// server it is in, and the server has a cable, a part and an address on a
// port, which refer to it by UUID and read by its name.
func TestDiffInventories_ReadsARenamedObjectByItsNewName(t *testing.T) {
	inv := changeInventory(t)

	changes := mustDiff(t, inv, changedCopy(t, inv, func(c *Inventory) {
		c.Devices[chServer].Name, c.Modules[chCard].Serial = "node1", "M-1"
	}))

	want := []ObjectChange{
		{Kind: KindDevice, ID: chServer, Name: "node1", Fields: []FieldChange{{"name", "srv1", "node1"}}},
		{Kind: KindModule, ID: chCard, Name: "node1/Slot 1", Fields: []FieldChange{{"serial", "", "M-1"}}},
	}
	if !reflect.DeepEqual(changes.Changed, want) || len(changes.Added)+len(changes.Removed) != 0 {
		t.Errorf("changes = %+v, want only %+v changed", changes, want)
	}
}

// TestDiffInventories_ReadsANumberExactly verifies that two whole numbers
// too large for a floating-point value to tell apart are still reported as
// different.
//
// Why it matters: a number read into a floating-point value is rounded
// past 2^53, so two serial or asset numbers kept as numbers could differ
// in the datastore and read as the same in the report.
// Inputs: the server with 9007199254740992 in a custom field, compared
// with the server holding 9007199254740993. Outputs: one change of that
// custom field with both numbers as written.
// Data choice: 2^53 and 2^53+1 are the smallest pair of whole numbers that
// round to the same floating-point value.
func TestDiffInventories_ReadsANumberExactly(t *testing.T) {
	inv := changeInventory(t)
	before := changedCopy(t, inv, func(c *Inventory) { c.Devices[chServer].CustomFields["asset"] = int64(9007199254740992) })
	after := changedCopy(t, inv, func(c *Inventory) { c.Devices[chServer].CustomFields["asset"] = int64(9007199254740993) })

	changes := mustDiff(t, before, after)

	want := []ObjectChange{{Kind: KindDevice, ID: chServer, Name: "srv1", Fields: []FieldChange{{"customFields.asset", "9007199254740992", "9007199254740993"}}}}
	if !reflect.DeepEqual(changes.Changed, want) {
		t.Errorf("changed = %+v, want %+v", changes.Changed, want)
	}
}

// TestDiffInventories_FailsOnAValueThatCannotBeStored verifies that an
// object holding a value with no stored form fails the comparison and
// names the object.
//
// Why it matters: the comparison reads the stored form, so an object it
// cannot store cannot be compared. Leaving it out would report an import
// as changing nothing when the save that follows fails.
// Inputs: the server with an infinite number in its custom fields.
// Outputs: an error that names the device srv1 and no changes.
// Data choice: an infinite number is a value Go holds and JSON cannot
// write.
func TestDiffInventories_FailsOnAValueThatCannotBeStored(t *testing.T) {
	inv := changeInventory(t)
	broken := changedCopy(t, inv, func(c *Inventory) { c.Devices[chServer].CustomFields["owner"] = math.Inf(1) })

	changes, err := DiffInventories(inv, broken)

	if err == nil || !strings.Contains(err.Error(), `device "srv1"`) {
		t.Errorf("error = %v, want one that names the device srv1", err)
	}
	if !changes.Empty() {
		t.Errorf("changes = %+v, want none with the error", changes)
	}
}
