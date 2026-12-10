package devicetypes

import (
	"testing"

	"github.com/google/uuid"
)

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
