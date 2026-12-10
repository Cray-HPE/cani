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
