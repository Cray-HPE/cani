package devicetypes

import (
	"testing"

	"github.com/google/uuid"
)

// TestMergeDevicesCarriesInterfaceSpecs verifies merging a device onto an
// existing copy by UUID overlays the values its interface specs set, keeps
// the existing spec UUIDs, appends a LAG the existing device lacks with its
// own UUID, and carries tags, custom fields, assigned VLANs and the primary
// address.
//
// Why it matters: a re-imported sheet rebuilds a device from its hardware
// type and annotates it; before this merge step only the device's scalars
// reached the inventory, so an edited MAC was dropped and an address bound
// to a newly added LAG failed relationship validation.
// Inputs: an inventory holding a device with ports mgmt and 1/1/1; an
// incoming copy with the same UUID whose mgmt has a MAC and role, whose
// 1/1/1 names lag11, plus a new lag11 spec, tags, a custom field, two
// assigned VLANs and a primary IPv4. Outputs: three specs, mgmt keeping its
// UUID with the MAC and role, 1/1/1 in lag11, lag11 present with the
// incoming UUID, and the device-level fields set.
// Data choice: the existing specs carry UUIDs so the test can prove they
// survive, and the incoming ones carry different UUIDs so a wholesale
// replacement would be caught.
func TestMergeDevicesCarriesInterfaceSpecs(t *testing.T) {
	inv := NewInventory()
	id, mgmtID, portID, lagID, vlanA, vlanB, ipID := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	inv.Devices[id] = &CaniDeviceType{ID: id, Name: "leaf", Slug: "hpe-aruba-8325-32c", Interfaces: []InterfaceSpec{
		{ID: mgmtID, Name: "mgmt", Type: "1000base-t", Role: "management"},
		{ID: portID, Name: "1/1/1", Type: "100gbase-x-qsfp28"},
	}}

	inv.MergeDevices(map[uuid.UUID]*CaniDeviceType{id: {
		ID: id, Name: "leaf", Slug: "hpe-aruba-8325-32c",
		Interfaces: []InterfaceSpec{
			{ID: uuid.New(), Name: "mgmt", Type: "1000base-t", MacAddress: "aa:bb:cc:00:00:01", Role: "ManagementInterface"},
			{ID: uuid.New(), Name: "1/1/1", Type: "100gbase-x-qsfp28", Lag: "lag11"},
			{ID: lagID, Name: "lag11", Type: InterfacesElemTypeLag, Mode: "tagged", UntaggedVLAN: 1012},
		},
		ObjectMeta:    ObjectMeta{Tags: []string{"prod"}, CustomFields: map[string]any{"vsx_role": "primary"}},
		AssignedVLANs: []uuid.UUID{vlanA, vlanB},
		PrimaryIPv4:   ipID,
	}})

	got := inv.Devices[id]
	if len(got.Interfaces) != 3 {
		t.Fatalf("interfaces = %d, want 3", len(got.Interfaces))
	}
	mgmt, port, lag := got.Interfaces[0], got.Interfaces[1], got.Interfaces[2]
	if mgmt.ID != mgmtID || mgmt.MacAddress != "aa:bb:cc:00:00:01" || mgmt.Role != "ManagementInterface" {
		t.Errorf("mgmt = %+v, want existing UUID %s with the incoming MAC and role", mgmt, mgmtID)
	}
	if port.ID != portID || port.Lag != "lag11" {
		t.Errorf("1/1/1 = %+v, want existing UUID %s in lag11", port, portID)
	}
	if lag.ID != lagID || lag.Type != InterfacesElemTypeLag || lag.UntaggedVLAN != 1012 {
		t.Errorf("lag11 = %+v, want the incoming spec appended with UUID %s", lag, lagID)
	}
	if len(got.Tags) != 1 || got.CustomFields["vsx_role"] != "primary" || len(got.AssignedVLANs) != 2 || got.PrimaryIPv4 != ipID {
		t.Errorf("device = tags %v cf %v vlans %d primary %s, want prod/primary/2/%s", got.Tags, got.CustomFields, len(got.AssignedVLANs), got.PrimaryIPv4, ipID)
	}
}

// TestMergeDevicesKeepsUnsetInterfaceValues verifies an incoming spec that
// leaves a value empty does not erase the existing one, matching the scalar
// merge rule.
//
// Why it matters: a provider that knows a port's MAC but not its role must
// not clear the role another import recorded.
// Inputs: an existing mgmt spec with a role and a description; an incoming
// mgmt spec with only a MAC. Outputs: role and description unchanged, MAC
// set.
// Data choice: one spec with two pre-set fields isolates the rule from the
// append path.
func TestMergeDevicesKeepsUnsetInterfaceValues(t *testing.T) {
	inv := NewInventory()
	id := uuid.New()
	inv.Devices[id] = &CaniDeviceType{ID: id, Name: "leaf", Slug: "hpe-aruba-8325-32c", Interfaces: []InterfaceSpec{
		{ID: uuid.New(), Name: "mgmt", Role: "management", Description: "OOBM"},
	}}

	inv.MergeDevices(map[uuid.UUID]*CaniDeviceType{id: {ID: id, Name: "leaf", Slug: "hpe-aruba-8325-32c",
		Interfaces: []InterfaceSpec{{Name: "mgmt", MacAddress: "aa:bb:cc:00:00:01"}}}})

	mgmt := inv.Devices[id].Interfaces[0]
	if mgmt.Role != "management" || mgmt.Description != "OOBM" || mgmt.MacAddress != "aa:bb:cc:00:00:01" {
		t.Errorf("mgmt = %+v, want role and description kept and the MAC set", mgmt)
	}
}

// TestMergeDevicesAddsOnlyConfiguredInterfacesToADeviceWithPorts verifies a
// device that already has ports gains a LAG and a virtual interface from the
// incoming copy but not a hardware port it lacks.
//
// Why it matters: a LAG, an SVI or a loopback is configuration a later
// source adds to recorded hardware, while a hardware port the record lacks
// is usually the same port under the source's name; adding it would give the
// device two copies of one port, and the export would create both.
// Inputs: an existing server with eth0; an incoming copy with eth0, a
// 1000base-t port eno1, a LAG bond0 and a virtual lo0. Outputs: eth0, bond0
// and lo0 in that order, the added two under their incoming UUIDs; no eno1.
// Data choice: eno1 and eth0 are two names for one onboard port, the case
// the rule exists for, and one interface of each kind shows the rule turns
// on the type alone.
func TestMergeDevicesAddsOnlyConfiguredInterfacesToADeviceWithPorts(t *testing.T) {
	inv := NewInventory()
	id, bondID, loID := uuid.New(), uuid.New(), uuid.New()
	inv.Devices[id] = &CaniDeviceType{ID: id, Name: "n1", Interfaces: []InterfaceSpec{
		{ID: uuid.New(), Name: "eth0", Type: "1000base-t"},
	}}

	inv.MergeDevices(map[uuid.UUID]*CaniDeviceType{id: {ID: id, Name: "n1", Interfaces: []InterfaceSpec{
		{ID: uuid.New(), Name: "eth0", Type: "1000base-t"},
		{ID: uuid.New(), Name: "eno1", Type: "1000base-t"},
		{ID: bondID, Name: "bond0", Type: InterfacesElemTypeLag},
		{ID: loID, Name: "lo0", Type: InterfacesElemTypeVirtual},
	}}})

	got := inv.Devices[id].Interfaces
	if len(got) != 3 {
		t.Fatalf("interfaces = %+v, want eth0, bond0 and lo0 only", got)
	}
	if got[0].Name != "eth0" || got[1].ID != bondID || got[2].ID != loID {
		t.Errorf("interfaces = %+v, want eth0 then bond0 (%s) and lo0 (%s) under their incoming UUIDs", got, bondID, loID)
	}
}

// TestMergeDevicesFillsADeviceThatHasNoPorts verifies a device recorded
// without any ports takes every port of the incoming copy, hardware ports
// included.
//
// Why it matters: a device imported before its type was known has no ports;
// when a later import names the type, the cables and addresses that arrive
// with it refer to the type's ports, and a merge that left them out would
// refuse the import over a port the device should have.
// Inputs: an existing device with no interfaces; an incoming copy with the
// two hardware ports of its type. Outputs: both ports, under their incoming
// UUIDs.
// Data choice: no LAG or virtual interface is present, so only the
// empty-record rule can explain the ports arriving.
func TestMergeDevicesFillsADeviceThatHasNoPorts(t *testing.T) {
	inv := NewInventory()
	id, iloID, hsnID := uuid.New(), uuid.New(), uuid.New()
	inv.Devices[id] = &CaniDeviceType{ID: id, Name: "node1", Model: "a label the library did not know"}

	inv.MergeDevices(map[uuid.UUID]*CaniDeviceType{id: {ID: id, Name: "node1", Slug: "hpe-xd670", Interfaces: []InterfaceSpec{
		{ID: iloID, Name: "iLO", Type: "1000base-t"},
		{ID: hsnID, Name: "HSN 0", Type: "100gbase-x-qsfp28"},
	}}})

	got := inv.Devices[id].Interfaces
	if len(got) != 2 || got[0].ID != iloID || got[1].ID != hsnID {
		t.Errorf("interfaces = %+v, want iLO (%s) and HSN 0 (%s) from the incoming copy", got, iloID, hsnID)
	}
}

// TestMergeModulesCarriesInterfaceSpecs verifies merging a module onto an
// existing copy overlays its port annotations and keeps the existing port
// UUIDs, as the device merge does.
//
// Why it matters: a NIC's port MAC is set by an interface row against the
// module; an edited re-import must reach the existing module.
// Inputs: an existing module with Port 1; an incoming copy with the same
// UUID whose Port 1 has a MAC. Outputs: Port 1 keeps its UUID and gains the
// MAC.
// Data choice: a single port isolates the overlay from the append path
// covered by the device test.
func TestMergeModulesCarriesInterfaceSpecs(t *testing.T) {
	inv := NewInventory()
	id, portID := uuid.New(), uuid.New()
	inv.Modules[id] = &CaniModuleType{ID: id, Name: "nic", Interfaces: []InterfaceSpec{{ID: portID, Name: "Port 1"}}}

	if _, err := inv.MergeModules(map[uuid.UUID]*CaniModuleType{id: {ID: id, Name: "nic",
		Interfaces: []InterfaceSpec{{ID: uuid.New(), Name: "Port 1", MacAddress: "aa:bb:cc:00:00:11"}}}}); err != nil {
		t.Fatalf("MergeModules: %v", err)
	}

	port := inv.Modules[id].Interfaces[0]
	if port.ID != portID || port.MacAddress != "aa:bb:cc:00:00:11" {
		t.Errorf("Port 1 = %+v, want existing UUID %s with the incoming MAC", port, portID)
	}
}

// TestMergeDevicesMergesTheListsAndMapsOfASpec verifies the tagged VLANs
// and the tags of a spec are cleared by an incoming empty list and kept
// when the incoming spec states none, and that its custom fields and
// external IDs gain the incoming entries and keep their own.
//
// Why it matters: an operator who takes the last tagged VLAN off a port
// states an empty list, which must clear the stored one, while a provider
// that says nothing of VLANs must leave them. A second system that records
// its ID for a port must not drop the ID the first one recorded.
// Inputs: a stored port with two tagged VLANs, a tag, a custom field and a
// Nautobot ID, and a second port with one tagged VLAN; an incoming copy
// whose first port states an empty VLAN list, no tags, another custom
// field and another system's ID, and whose second port states nothing.
// Outputs: the first port with no tagged VLANs, its tag, both custom
// fields and both IDs; the second port with its VLAN.
// Data choice: the empty list and the list left out differ only in being
// nil, which is the distinction the merge has to keep.
func TestMergeDevicesMergesTheListsAndMapsOfASpec(t *testing.T) {
	// Arrange.
	inv := NewInventory()
	id, nautobotID, otherID := uuid.New(), uuid.New(), uuid.New()
	inv.Devices[id] = &CaniDeviceType{ID: id, Name: "leaf", Slug: "hpe-aruba-8325-32c", Interfaces: []InterfaceSpec{
		{Name: "1/1/1", TaggedVLANs: []int{10, 20}, Tags: []string{"uplink"},
			CustomFields: map[string]any{"speed": "100g"}, ExternalIDs: map[string]uuid.UUID{"nautobot": nautobotID}},
		{Name: "1/1/2", TaggedVLANs: []int{30}},
	}}

	// Act.
	inv.MergeDevices(map[uuid.UUID]*CaniDeviceType{id: {
		ID: id, Name: "leaf", Slug: "hpe-aruba-8325-32c",
		Interfaces: []InterfaceSpec{
			{Name: "1/1/1", TaggedVLANs: []int{}, CustomFields: map[string]any{"owner": "net"}, ExternalIDs: map[string]uuid.UUID{"other": otherID}},
			{Name: "1/1/2"},
		},
	}})

	// Assert.
	first, second := inv.Devices[id].Interfaces[0], inv.Devices[id].Interfaces[1]
	if len(first.TaggedVLANs) != 0 || len(first.Tags) != 1 || first.Tags[0] != "uplink" {
		t.Errorf("1/1/1 = tagged VLANs %v and tags %v, want none and [uplink]", first.TaggedVLANs, first.Tags)
	}
	if first.CustomFields["speed"] != "100g" || first.CustomFields["owner"] != "net" {
		t.Errorf("1/1/1 custom fields = %v, want speed and owner", first.CustomFields)
	}
	if first.ExternalIDs["nautobot"] != nautobotID || first.ExternalIDs["other"] != otherID {
		t.Errorf("1/1/1 external IDs = %v, want those of both systems", first.ExternalIDs)
	}
	if len(second.TaggedVLANs) != 1 || second.TaggedVLANs[0] != 30 {
		t.Errorf("1/1/2 tagged VLANs = %v, want [30]", second.TaggedVLANs)
	}
}
