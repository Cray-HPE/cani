package devicetypes

// Test coverage for inventory_add_remove.go
//
// | Function       | Happy-path test                              | Failure test                                    |
// |----------------|----------------------------------------------|-------------------------------------------------|
// | AddLocation    | TestAddLocationValid                         | TestAddLocationNil                              |
// | AddRack        | TestAddRackValid                             | TestAddRackDuplicateUUID                        |
// | AddModule      | TestAddModuleValid                           | TestAddModuleNil                                |
// | AddCable       | TestAddCableValid                            | TestAddCableDuplicateUUID                       |
// | RemoveLocation | TestRemoveLocationEmpty                      | TestRemoveLocationHasRacks                      |
// | RemoveRack     | TestRemoveRackOrphansDevices                 | TestRemoveRackNotFound                          |
// | RemoveModule   | TestRemoveModuleValid                        | TestRemoveModuleNotFound                        |
// | RemoveCable    | TestRemoveCableValid                         | TestRemoveCableNotFound                         |

import (
	"strings"
	"testing"

	"github.com/google/uuid"
)

// ---------- AddLocation ----------

func TestAddLocationValid(t *testing.T) {
	inv := NewInventory()
	loc := &CaniLocationType{
		ID:           uuid.New(),
		Name:         "site-alpha",
		LocationType: "site",
		ObjectMeta:   ObjectMeta{Status: "Active"},
	}

	if err := inv.AddLocation(loc); err != nil {
		t.Fatalf("AddLocation() unexpected error: %v", err)
	}
	if _, ok := inv.Locations[loc.ID]; !ok {
		t.Error("expected location to be present in inventory after AddLocation")
	}
}

func TestAddLocationNil(t *testing.T) {
	inv := NewInventory()
	if err := inv.AddLocation(nil); err == nil {
		t.Error("AddLocation(nil) should return an error")
	}
}

// ---------- AddRack ----------

func TestAddRackValid(t *testing.T) {
	inv := NewInventory()
	rack := &CaniRackType{
		ID:      uuid.New(),
		Name:    "rack-01",
		UHeight: 42,
	}

	if err := inv.AddRack(rack); err != nil {
		t.Fatalf("AddRack() unexpected error: %v", err)
	}
	if _, ok := inv.Racks[rack.ID]; !ok {
		t.Error("expected rack to be present in inventory after AddRack")
	}
}

func TestAddRackDuplicateUUID(t *testing.T) {
	inv := NewInventory()
	id := uuid.New()
	inv.Racks[id] = &CaniRackType{ID: id, Name: "existing-rack"}

	dup := &CaniRackType{ID: id, Name: "duplicate-rack"}
	if err := inv.AddRack(dup); err == nil {
		t.Error("AddRack(duplicate UUID) should return an error")
	}
}

// ---------- AddModule ----------

func TestAddModuleValid(t *testing.T) {
	inv := NewInventory()
	devID := uuid.New()
	inv.Devices[devID] = &CaniDeviceType{ID: devID, Name: "parent-dev"}

	mod := &CaniModuleType{
		ID:           uuid.New(),
		Name:         "nic-0",
		ParentDevice: devID,
	}

	if err := inv.AddModule(mod); err != nil {
		t.Fatalf("AddModule() unexpected error: %v", err)
	}
	if _, ok := inv.Modules[mod.ID]; !ok {
		t.Error("expected module to be present in inventory after AddModule")
	}
}

func TestAddModuleNil(t *testing.T) {
	inv := NewInventory()
	if err := inv.AddModule(nil); err == nil {
		t.Error("AddModule(nil) should return an error")
	}
}

func TestAddModuleRejectsInvalidSlug(t *testing.T) {
	inv := NewInventory()
	devID := uuid.New()
	inv.Devices[devID] = &CaniDeviceType{ID: devID, Name: "parent-dev"}

	mod := &CaniModuleType{
		ID:           uuid.New(),
		Name:         "nic-0",
		Slug:         "not-a-real-module-slug",
		ParentDevice: devID,
	}

	if err := inv.AddModule(mod); err == nil {
		t.Error("AddModule should reject an invalid module slug")
	}
}

// ---------- AddCable ----------

func TestAddCableValid(t *testing.T) {
	inv := NewInventory()
	cable := &CaniCableType{
		ID:    uuid.New(),
		Label: "cable-01",
	}

	if err := inv.AddCable(cable); err != nil {
		t.Fatalf("AddCable() unexpected error: %v", err)
	}
	if _, ok := inv.Cables[cable.ID]; !ok {
		t.Error("expected cable to be present in inventory after AddCable")
	}
}

func TestAddCableDuplicateUUID(t *testing.T) {
	inv := NewInventory()
	id := uuid.New()
	inv.Cables[id] = &CaniCableType{ID: id, Label: "existing-cable"}

	dup := &CaniCableType{ID: id, Label: "dup-cable"}
	if err := inv.AddCable(dup); err == nil {
		t.Error("AddCable(duplicate UUID) should return an error")
	}
}

// TestAddCableResolvesValidPort verifies adding a connected cable resolves its
// endpoint interface UUID before returning success.
//
// Why it matters: callers provide stable device and port references while the
// derived interface UUID is needed for persistence and provider export.
// Inputs: switch-01 with port1 and a cable naming that device and port.
// Outputs: AddCable returns nil, stores the cable, and fills TerminationA.
// Data choice: a single populated side proves the selected absent-or-complete
// policy without requiring an unrelated second endpoint fixture.
func TestAddCableResolvesValidPort(t *testing.T) {
	deviceID := uuid.New()
	interfaceID := uuid.New()
	inv := NewInventory()
	inv.Devices[deviceID] = &CaniDeviceType{
		ID: deviceID, Name: "switch-01",
		Interfaces: []InterfaceSpec{{ID: interfaceID, Name: "port1"}},
	}
	cable := &CaniCableType{
		ID:                 uuid.New(),
		Label:              "uplink",
		TerminationADevice: deviceID,
		TerminationAPort:   "port1",
	}

	if err := inv.AddCable(cable); err != nil {
		t.Fatalf("AddCable() unexpected error: %v", err)
	}
	if cable.TerminationA != interfaceID {
		t.Errorf("TerminationA = %s, want %s", cable.TerminationA, interfaceID)
	}
	if _, exists := inv.Cables[cable.ID]; !exists {
		t.Error("expected valid cable to remain in inventory")
	}
}

// TestAddCableRejectsUnknownPortAndRollsBack verifies invalid cable insertion
// leaves the inventory unchanged.
//
// Why it matters: callers may attempt to save immediately after AddCable, so a
// rejected relationship must not survive in memory as a latent invalid object.
// Inputs: firewall-01 with port1 and a cable naming nonexistent port3.
// Outputs: AddCable returns a contextual error and removes the provisional map
// entry. Data choice: a valid device isolates rollback around port resolution.
func TestAddCableRejectsUnknownPortAndRollsBack(t *testing.T) {
	deviceID := uuid.New()
	inv := NewInventory()
	inv.Devices[deviceID] = &CaniDeviceType{
		ID: deviceID, Name: "firewall-01",
		Interfaces: []InterfaceSpec{{ID: uuid.New(), Name: "port1"}},
	}
	cable := &CaniCableType{
		ID:                 uuid.New(),
		Label:              "invalid-uplink",
		TerminationBDevice: deviceID,
		TerminationBPort:   "port3",
	}

	err := inv.AddCable(cable)

	if err == nil {
		t.Fatal("expected AddCable to reject an unknown port")
	}
	if !strings.Contains(err.Error(), `termination B port "port3" not found on device "firewall-01"`) {
		t.Errorf("AddCable() error = %q, want endpoint context", err)
	}
	if _, exists := inv.Cables[cable.ID]; exists {
		t.Error("invalid cable remained in inventory after AddCable failure")
	}
}

// ---------- RemoveLocation ----------

func TestRemoveLocationEmpty(t *testing.T) {
	inv := NewInventory()
	id := uuid.New()
	inv.Locations[id] = &CaniLocationType{
		ID:       id,
		Name:     "leaf-site",
		Children: nil,
		Racks:    nil,
	}

	if err := inv.RemoveLocation(id); err != nil {
		t.Fatalf("RemoveLocation() unexpected error: %v", err)
	}
	if _, ok := inv.Locations[id]; ok {
		t.Error("expected location to be removed from inventory")
	}
}

func TestRemoveLocationHasRacks(t *testing.T) {
	inv := NewInventory()
	locID := uuid.New()
	rackID := uuid.New()

	inv.Locations[locID] = &CaniLocationType{
		ID:    locID,
		Name:  "busy-site",
		Racks: []uuid.UUID{rackID},
	}
	inv.Racks[rackID] = &CaniRackType{ID: rackID, Name: "rack-in-site", Location: locID}

	if err := inv.RemoveLocation(locID); err == nil {
		t.Error("RemoveLocation should fail when location still has racks")
	}
}

// ---------- RemoveRack ----------

func TestRemoveRackOrphansDevices(t *testing.T) {
	inv := NewInventory()
	rackID := uuid.New()
	devID := uuid.New()

	inv.Racks[rackID] = &CaniRackType{
		ID:      rackID,
		Name:    "rack-with-devs",
		UHeight: 42,
		Devices: []uuid.UUID{devID},
	}
	inv.Devices[devID] = &CaniDeviceType{
		ID:     devID,
		Name:   "child-server",
		Parent: rackID,
	}

	if err := inv.RemoveRack(rackID); err != nil {
		t.Fatalf("RemoveRack() unexpected error: %v", err)
	}
	if _, ok := inv.Racks[rackID]; ok {
		t.Error("expected rack to be removed from inventory")
	}
	if inv.Devices[devID].Parent != uuid.Nil {
		t.Error("expected device to be orphaned (Parent = uuid.Nil) after RemoveRack")
	}
}

func TestRemoveRackNotFound(t *testing.T) {
	inv := NewInventory()
	if err := inv.RemoveRack(uuid.New()); err == nil {
		t.Error("RemoveRack(non-existent) should return an error")
	}
}

// ---------- RemoveModule ----------

func TestRemoveModuleValid(t *testing.T) {
	inv := NewInventory()
	modID := uuid.New()
	inv.Modules[modID] = &CaniModuleType{ID: modID, Name: "nic-to-remove"}

	if err := inv.RemoveModule(modID); err != nil {
		t.Fatalf("RemoveModule() unexpected error: %v", err)
	}
	if _, ok := inv.Modules[modID]; ok {
		t.Error("expected module to be removed from inventory")
	}
}

func TestRemoveModuleNotFound(t *testing.T) {
	inv := NewInventory()
	if err := inv.RemoveModule(uuid.New()); err == nil {
		t.Error("RemoveModule(non-existent) should return an error")
	}
}

// TestRemoveModuleDeletesDirectCableReferences verifies module removal cleans
// cables whose endpoint directly names that module.
//
// Why it matters: relationship rebuilding no longer silently prunes dangling
// cables, so explicit removal must preserve inventory integrity itself.
// Inputs: one module and one cable whose B endpoint references its UUID.
// Outputs: both the module and cable are absent after RemoveModule.
// Data choice: a direct module UUID exercises the reference not covered by the
// existing parent-device cable cleanup.
func TestRemoveModuleDeletesDirectCableReferences(t *testing.T) {
	inv := NewInventory()
	moduleID := uuid.New()
	cableID := uuid.New()
	inv.Modules[moduleID] = &CaniModuleType{ID: moduleID, Name: "nic-01"}
	inv.Cables[cableID] = &CaniCableType{
		ID:                 cableID,
		TerminationBDevice: moduleID,
	}

	if err := inv.RemoveModule(moduleID); err != nil {
		t.Fatalf("RemoveModule() unexpected error: %v", err)
	}
	if _, exists := inv.Cables[cableID]; exists {
		t.Error("expected cable referencing removed module to be deleted")
	}
}

// ---------- RemoveCable ----------

func TestRemoveCableValid(t *testing.T) {
	inv := NewInventory()
	cableID := uuid.New()
	inv.Cables[cableID] = &CaniCableType{ID: cableID, Label: "cable-to-remove"}

	if err := inv.RemoveCable(cableID); err != nil {
		t.Fatalf("RemoveCable() unexpected error: %v", err)
	}
	if _, ok := inv.Cables[cableID]; ok {
		t.Error("expected cable to be removed from inventory")
	}
}

func TestRemoveCableNotFound(t *testing.T) {
	inv := NewInventory()
	if err := inv.RemoveCable(uuid.New()); err == nil {
		t.Error("RemoveCable(non-existent) should return an error")
	}
}

// TestAddRackLocationContentTypeRejected verifies AddRack refuses a rack whose
// target location does not permit "rack" content.
//
// Why it matters: locations can restrict what they hold (e.g. a "floor" that
// only allows rooms); inserting a rack there would violate the inventory's
// containment rules and must fail before the rack is stored.
// Inputs: an inventory with a location whose ContentTypes excludes "rack" and a
// rack pointing at it. Outputs: a non-nil error and the rack absent from the
// map. Data choice: a ContentTypes list of just {"device"} guarantees the
// permitted-type loop falls through to the rejection branch.
func TestAddRackLocationContentTypeRejected(t *testing.T) {
	inv := NewInventory()
	locID := uuid.New()
	inv.Locations[locID] = &CaniLocationType{
		ID:           locID,
		Name:         "device-only",
		LocationType: "room",
		ContentTypes: []string{"device"},
	}

	rack := &CaniRackType{ID: uuid.New(), Name: "rack-x", Location: locID}
	if err := inv.AddRack(rack); err == nil {
		t.Error("AddRack should fail when location forbids rack content")
	}
	if _, ok := inv.Racks[rack.ID]; ok {
		t.Error("rejected rack must not be stored")
	}
}

// TestAddRackLocationContentTypeAllowed verifies AddRack accepts a rack whose
// target location explicitly permits "rack" content.
//
// Why it matters: the content-type guard must allow valid placements, not just
// reject invalid ones, so a correctly-typed location accepts the rack and wires
// up parent/child relationships.
// Inputs: an inventory with a location whose ContentTypes includes "rack" and a
// matching rack. Outputs: no error and the rack present in the map. Data choice:
// listing "rack" among the allowed types drives the success branch of the
// location's rule (CaniLocationType.Accepts) that the rejection test cannot
// reach.
func TestAddRackLocationContentTypeAllowed(t *testing.T) {
	inv := NewInventory()
	locID := uuid.New()
	inv.Locations[locID] = &CaniLocationType{
		ID:           locID,
		Name:         "rack-room",
		LocationType: "room",
		ContentTypes: []string{"rack"},
	}

	rack := &CaniRackType{ID: uuid.New(), Name: "rack-ok", Location: locID}
	if err := inv.AddRack(rack); err != nil {
		t.Fatalf("AddRack unexpected error: %v", err)
	}
	if _, ok := inv.Racks[rack.ID]; !ok {
		t.Error("permitted rack must be stored")
	}
}

// TestRemoveLocationHasChildren verifies RemoveLocation refuses to delete a
// location that still has child locations.
//
// Why it matters: deleting a parent with live children would strand the
// children's Parent pointers, so the operation must fail until the subtree is
// cleared.
// Inputs: a location whose Children slice holds one UUID. Outputs: a non-nil
// error and the location still present. Data choice: a single child UUID is the
// minimum needed to trip the len(loc.Children) > 0 guard without involving racks.
func TestRemoveLocationHasChildren(t *testing.T) {
	inv := NewInventory()
	id := uuid.New()
	inv.Locations[id] = &CaniLocationType{
		ID:       id,
		Name:     "parent-site",
		Children: []uuid.UUID{uuid.New()},
	}

	if err := inv.RemoveLocation(id); err == nil {
		t.Error("RemoveLocation should fail when location has child locations")
	}
	if _, ok := inv.Locations[id]; !ok {
		t.Error("location with children must not be removed")
	}
}

// TestRemoveLocationUnlinksFromParent verifies RemoveLocation detaches a leaf
// location from its parent's Children list before deleting it.
//
// Why it matters: a removed child must not linger in its parent's Children
// slice, or later traversals would dereference a non-existent location.
// Inputs: a parent location listing one child plus that empty child location.
// Outputs: the child removed from the inventory and absent from the parent's
// Children. Data choice: giving the child a valid Parent pointer exercises the
// parent-unlink branch that a parentless removal would skip.
func TestRemoveLocationUnlinksFromParent(t *testing.T) {
	inv := NewInventory()
	parentID := uuid.New()
	childID := uuid.New()
	inv.Locations[parentID] = &CaniLocationType{
		ID:       parentID,
		Name:     "parent",
		Children: []uuid.UUID{childID},
	}
	inv.Locations[childID] = &CaniLocationType{ID: childID, Name: "child", Parent: parentID}

	if err := inv.RemoveLocation(childID); err != nil {
		t.Fatalf("RemoveLocation unexpected error: %v", err)
	}
	if _, ok := inv.Locations[childID]; ok {
		t.Error("child location should be removed")
	}
	for _, id := range inv.Locations[parentID].Children {
		if id == childID {
			t.Error("child UUID must be unlinked from parent's Children")
		}
	}
}

// TestAddInterfaceAppendsToDeviceSpec verifies that AddInterface persists the
// interface in the device's InterfaceSpec slice so it survives RebuildDerivedState.
func TestAddInterfaceAppendsToDeviceSpec(t *testing.T) {
	deviceID := uuid.New()
	inv := NewInventory()
	inv.Devices[deviceID] = &CaniDeviceType{
		ID:   deviceID,
		Name: "sw-leaf-01",
		Interfaces: []InterfaceSpec{
			{ID: uuid.New(), Name: "1/1/1", Type: "100gbase-x-qsfp28"},
		},
	}
	inv.RebuildDerivedState()

	iface := &CaniInterface{
		ID:            uuid.New(),
		Name:          "lag26",
		InterfaceType: "lag",
		DeviceID:      deviceID,
	}

	if err := inv.AddInterface(iface); err != nil {
		t.Fatalf("AddInterface() unexpected error: %v", err)
	}

	// Verify it's in the flat map
	if _, ok := inv.Interfaces[iface.ID]; !ok {
		t.Error("expected interface in Interfaces map")
	}

	// Verify it's in the device's spec slice
	dev := inv.Devices[deviceID]
	found := false
	for _, spec := range dev.Interfaces {
		if spec.ID == iface.ID {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected interface appended to device.Interfaces spec slice")
	}

	// Verify it survives RebuildDerivedState
	inv.RebuildDerivedState()
	if _, ok := inv.Interfaces[iface.ID]; !ok {
		t.Error("interface lost after RebuildDerivedState")
	}
}

// TestAddInterfaceAppendsToModuleSpec verifies module-owned interfaces.
func TestAddInterfaceAppendsToModuleSpec(t *testing.T) {
	deviceID := uuid.New()
	modID := uuid.New()
	inv := NewInventory()
	inv.Devices[deviceID] = &CaniDeviceType{ID: deviceID, Name: "server-01"}
	inv.Modules[modID] = &CaniModuleType{
		ID:           modID,
		Name:         "nic-01",
		ParentDevice: deviceID,
		Interfaces:   []InterfaceSpec{},
	}
	inv.RebuildDerivedState()

	iface := &CaniInterface{
		ID:            uuid.New(),
		Name:          "eth0",
		InterfaceType: "1000base-t",
		DeviceID:      modID,
	}

	if err := inv.AddInterface(iface); err != nil {
		t.Fatalf("AddInterface() unexpected error: %v", err)
	}

	mod := inv.Modules[modID]
	found := false
	for _, spec := range mod.Interfaces {
		if spec.ID == iface.ID {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected interface appended to module.Interfaces spec slice")
	}

	inv.RebuildDerivedState()
	if _, ok := inv.Interfaces[iface.ID]; !ok {
		t.Error("module interface lost after RebuildDerivedState")
	}
}

// TestAddInterfacePreservesDescription verifies that AddInterface copies the
// Description field to the device's InterfaceSpec and that it survives
// RebuildDerivedState (which rebuilds inv.Interfaces from specs).
func TestAddInterfacePreservesDescription(t *testing.T) {
	deviceID := uuid.New()
	inv := NewInventory()
	inv.Devices[deviceID] = &CaniDeviceType{ID: deviceID, Name: "sw-leaf-01"}
	inv.RebuildDerivedState()

	iface := &CaniInterface{
		ID:            uuid.New(),
		Name:          "lag256",
		InterfaceType: "lag",
		DeviceID:      deviceID,
		Description:   "ISL link",
	}

	if err := inv.AddInterface(iface); err != nil {
		t.Fatalf("AddInterface() unexpected error: %v", err)
	}

	// Verify description is on the device's InterfaceSpec
	dev := inv.Devices[deviceID]
	var specDesc string
	for _, spec := range dev.Interfaces {
		if spec.ID == iface.ID {
			specDesc = spec.Description
			break
		}
	}
	if specDesc != "ISL link" {
		t.Errorf("InterfaceSpec.Description = %q, want %q", specDesc, "ISL link")
	}

	// Verify description survives rebuild
	inv.RebuildDerivedState()
	rebuilt := inv.Interfaces[iface.ID]
	if rebuilt == nil {
		t.Fatal("interface lost after RebuildDerivedState")
	}
	if rebuilt.Description != "ISL link" {
		t.Errorf("after rebuild, Description = %q, want %q", rebuilt.Description, "ISL link")
	}
}
