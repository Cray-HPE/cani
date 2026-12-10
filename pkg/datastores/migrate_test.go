package datastores

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/Cray-HPE/cani/pkg/devicetypes"
	"github.com/google/uuid"
)

// ---------- isLegacyDatastore ----------

func TestIsLegacyDatastoreV1Alpha1(t *testing.T) {
	raw, err := os.ReadFile("../../testdata/fixtures/cani/legacy/canitestdb_v1alpha1.json")
	if err != nil {
		t.Fatalf("reading fixture: %v", err)
	}
	if !isLegacyDatastore(raw) {
		t.Error("expected v1alpha1 fixture to be detected as legacy")
	}
}

func TestIsLegacyDatastoreV1Alpha2(t *testing.T) {
	inv := devicetypes.NewInventory()
	data, _ := json.Marshal(inv)
	if isLegacyDatastore(data) {
		t.Error("v1alpha2 inventory should NOT be detected as legacy")
	}
}

func TestIsLegacyDatastoreInvalidJSON(t *testing.T) {
	if isLegacyDatastore([]byte("{bad json}")) {
		t.Error("invalid JSON should not be detected as legacy")
	}
}

func TestIsLegacyDatastoreEmptyHardware(t *testing.T) {
	raw := []byte(`{"SchemaVersion":"v1alpha1"}`)
	if isLegacyDatastore(raw) {
		t.Error("v1alpha1 with no Hardware key should not be detected as legacy")
	}
}

// ---------- migrateV1Alpha1 ----------

func loadFixture(t *testing.T) []byte {
	t.Helper()
	raw, err := os.ReadFile("../../testdata/fixtures/cani/legacy/canitestdb_v1alpha1.json")
	if err != nil {
		t.Fatalf("reading fixture: %v", err)
	}
	return raw
}

func assertMetadataInt(t *testing.T, csm map[string]any, key string, want int) {
	t.Helper()

	got, ok := metadataInt(csm[key])
	if !ok {
		t.Fatalf("%s unexpected type %T", key, csm[key])
	}
	if got != want {
		t.Fatalf("%s = %d, want %d", key, got, want)
	}
}

func metadataInt(value any) (int, bool) {
	switch v := value.(type) {
	case int:
		return v, true
	case float64:
		return int(v), true
	default:
		return 0, false
	}
}

func assertMetadataStringSlice(t *testing.T, csm map[string]any, key string, want []string) {
	t.Helper()

	got, ok := csm[key].([]string)
	if !ok {
		t.Fatalf("%s unexpected type %T", key, csm[key])
	}
	if len(got) != len(want) {
		t.Fatalf("%s length = %d, want %d", key, len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("%s = %v, want %v", key, got, want)
		}
	}
}

func TestMigrateSchemaVersion(t *testing.T) {
	inv, err := migrateV1Alpha1(loadFixture(t))
	if err != nil {
		t.Fatalf("migrateV1Alpha1: %v", err)
	}
	if inv.SchemaVersion != devicetypes.SchemaVersionV1Alpha2 {
		t.Errorf("SchemaVersion = %q, want %q", inv.SchemaVersion, devicetypes.SchemaVersionV1Alpha2)
	}
}

func TestMigrateProvider(t *testing.T) {
	inv, err := migrateV1Alpha1(loadFixture(t))
	if err != nil {
		t.Fatalf("migrateV1Alpha1: %v", err)
	}
	if inv.Provider != "csm" {
		t.Errorf("Provider = %q, want %q", inv.Provider, "csm")
	}
}

func TestMigrateSystemBecomesLocation(t *testing.T) {
	inv, err := migrateV1Alpha1(loadFixture(t))
	if err != nil {
		t.Fatalf("migrateV1Alpha1: %v", err)
	}
	systemID := uuid.MustParse("00000001-0000-0000-0000-000000000001")
	loc, ok := inv.Locations[systemID]
	if !ok {
		t.Fatal("System was not migrated to a Location")
	}
	if loc.LocationType != "system" {
		t.Errorf("Location type = %q, want %q", loc.LocationType, "system")
	}
	if loc.Status != "Active" {
		t.Errorf("Location status = %q, want %q", loc.Status, "Active")
	}
}

func TestMigrateCabinetCreatesDeviceAndRack(t *testing.T) {
	inv, err := migrateV1Alpha1(loadFixture(t))
	if err != nil {
		t.Fatalf("migrateV1Alpha1: %v", err)
	}
	cabinetID := uuid.MustParse("00000001-0000-0000-0000-000000000002")
	dev, ok := inv.Devices[cabinetID]
	if !ok {
		t.Fatal("Cabinet was not migrated to a Device")
	}
	if dev.Type != devicetypes.TypeCabinet {
		t.Errorf("Device Type = %q, want %q", dev.Type, devicetypes.TypeCabinet)
	}

	// A rack must have been created for the cabinet.
	if len(inv.Racks) == 0 {
		t.Fatal("No racks created for cabinet")
	}
	// The cabinet device should point at the rack.
	rack, ok := inv.Racks[dev.Parent]
	if !ok {
		t.Errorf("Cabinet device parent %v does not exist in Racks", dev.Parent)
	}
	if rack != nil && rack.Name != dev.Name {
		t.Errorf("Rack Name = %q, want cabinet device name %q", rack.Name, dev.Name)
	}
	if rack != nil && rack.UHeight != 42 {
		t.Errorf("Rack UHeight = %d, want 42", rack.UHeight)
	}
}

func TestMigrateCabinetHMNVlan(t *testing.T) {
	inv, err := migrateV1Alpha1(loadFixture(t))
	if err != nil {
		t.Fatalf("migrateV1Alpha1: %v", err)
	}
	cabinetID := uuid.MustParse("00000001-0000-0000-0000-000000000002")
	dev := inv.Devices[cabinetID]
	csm, ok := dev.GetProviderSubMap("csm")
	if !ok {
		t.Fatal("Cabinet missing csm provider metadata")
	}
	vlan, ok := csm["hmnVlan"]
	if !ok {
		t.Fatal("Cabinet csm metadata missing hmnVlan")
	}
	assertMetadataInt(t, map[string]any{"hmnVlan": vlan}, "hmnVlan", 1513)
}

func TestMigrateNodeBladeMapped(t *testing.T) {
	inv, err := migrateV1Alpha1(loadFixture(t))
	if err != nil {
		t.Fatalf("migrateV1Alpha1: %v", err)
	}
	bladeID := uuid.MustParse("00000001-0000-0000-0000-000000000004")
	dev, ok := inv.Devices[bladeID]
	if !ok {
		t.Fatal("NodeBlade was not migrated")
	}
	if dev.Type != devicetypes.TypeBlade {
		t.Errorf("NodeBlade Type = %q, want %q", dev.Type, devicetypes.TypeBlade)
	}
}

func TestMigrateNodeMetadata(t *testing.T) {
	inv, err := migrateV1Alpha1(loadFixture(t))
	if err != nil {
		t.Fatalf("migrateV1Alpha1: %v", err)
	}
	nodeID := uuid.MustParse("00000001-0000-0000-0000-000000000005")
	dev, ok := inv.Devices[nodeID]
	if !ok {
		t.Fatal("Node was not migrated")
	}
	csm, ok := dev.GetProviderSubMap("csm")
	if !ok {
		t.Fatal("Node missing csm provider metadata")
	}
	if role, _ := csm["role"].(string); role != "Compute" {
		t.Errorf("role = %q, want %q", role, "Compute")
	}
	if subRole, _ := csm["subRole"].(string); subRole != "Worker" {
		t.Errorf("subRole = %q, want %q", subRole, "Worker")
	}
}

func TestMigrateNodeNidAndAliases(t *testing.T) {
	inv, err := migrateV1Alpha1(loadFixture(t))
	if err != nil {
		t.Fatalf("migrateV1Alpha1: %v", err)
	}
	nodeID := uuid.MustParse("00000001-0000-0000-0000-000000000005")
	csm, _ := inv.Devices[nodeID].GetProviderSubMap("csm")

	assertMetadataInt(t, csm, "nid", 1001)
	assertMetadataStringSlice(t, csm, "aliases", []string{"nid001001"})
}

func TestMigrateLocationOrdinalInMetadata(t *testing.T) {
	inv, err := migrateV1Alpha1(loadFixture(t))
	if err != nil {
		t.Fatalf("migrateV1Alpha1: %v", err)
	}
	cabinetID := uuid.MustParse("00000001-0000-0000-0000-000000000002")
	csm, _ := inv.Devices[cabinetID].GetProviderSubMap("csm")
	assertMetadataInt(t, csm, "locationOrdinal", 3000)
}

func TestMigrateDeviceCount(t *testing.T) {
	inv, err := migrateV1Alpha1(loadFixture(t))
	if err != nil {
		t.Fatalf("migrateV1Alpha1: %v", err)
	}
	// 5 legacy entries: System + Cabinet + Chassis + NodeBlade + Node.
	// System → Location (not a device). Cabinet + Chassis + NodeBlade + Node → 4 devices.
	if got := len(inv.Devices); got != 4 {
		t.Errorf("device count = %d, want 4", got)
	}
	if got := len(inv.Locations); got != 1 {
		t.Errorf("location count = %d, want 1", got)
	}
	if got := len(inv.Racks); got != 1 {
		t.Errorf("rack count = %d, want 1", got)
	}
}

// ---------- backupDatastore ----------

func TestBackupDatastore(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "canidb.json")
	content := []byte(`{"test": true}`)
	if err := os.WriteFile(path, content, 0644); err != nil {
		t.Fatalf("writing test file: %v", err)
	}

	if err := backupDatastore(path); err != nil {
		t.Fatalf("backupDatastore: %v", err)
	}

	bak, err := os.ReadFile(path + ".canisave")
	if err != nil {
		t.Fatalf("reading backup: %v", err)
	}
	if string(bak) != string(content) {
		t.Errorf("backup content mismatch: got %q, want %q", bak, content)
	}
}

// ---------- mapLegacyType ----------

func TestMapLegacyType(t *testing.T) {
	tests := []struct {
		input string
		want  devicetypes.Type
	}{
		{"Cabinet", devicetypes.TypeCabinet},
		{"Chassis", devicetypes.TypeChassis},
		{"NodeBlade", devicetypes.TypeBlade},
		{"NodeCard", devicetypes.TypeNodeCard},
		{"Node", devicetypes.TypeNode},
		{"ManagementSwitch", devicetypes.TypeMgmtSwitch},
		{"HighSpeedSwitch", devicetypes.TypeHsnSwitch},
		{"CabinetPDU", devicetypes.TypeCabinetPDU},
		{"CoolingDistributionUnit", devicetypes.TypeCDU},
		{"ChassisManagementModule", devicetypes.TypeModule},
		{"CabinetEnvironmentalController", devicetypes.TypeModule},
		{"NodeController", devicetypes.TypeModule},
	}
	for _, tc := range tests {
		got := mapLegacyType(tc.input)
		if got != tc.want {
			t.Errorf("mapLegacyType(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}

// ---------- round-trip ----------

func TestMigrateRoundTrip(t *testing.T) {
	inv, err := migrateV1Alpha1(loadFixture(t))
	if err != nil {
		t.Fatalf("migrateV1Alpha1: %v", err)
	}

	// Marshal and unmarshal to simulate save/load cycle.
	data, err := json.MarshalIndent(inv, "", "  ")
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	loaded := devicetypes.NewInventory()
	if err := json.Unmarshal(data, loaded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if loaded.SchemaVersion != devicetypes.SchemaVersionV1Alpha2 {
		t.Errorf("round-trip SchemaVersion = %q, want %q", loaded.SchemaVersion, devicetypes.SchemaVersionV1Alpha2)
	}
	if loaded.Provider != "csm" {
		t.Errorf("round-trip Provider = %q, want %q", loaded.Provider, "csm")
	}
	if len(loaded.Devices) != len(inv.Devices) {
		t.Errorf("round-trip device count = %d, want %d", len(loaded.Devices), len(inv.Devices))
	}
	if len(loaded.Racks) != len(inv.Racks) {
		t.Errorf("round-trip rack count = %d, want %d", len(loaded.Racks), len(inv.Racks))
	}
	if len(loaded.Locations) != len(inv.Locations) {
		t.Errorf("round-trip location count = %d, want %d", len(loaded.Locations), len(inv.Locations))
	}
	nodeID := uuid.MustParse("00000001-0000-0000-0000-000000000005")
	node, ok := loaded.Devices[nodeID]
	if !ok {
		t.Fatalf("round-trip node %s missing", nodeID)
	}
	wantNode := inv.Devices[nodeID]
	if node.Name != wantNode.Name || node.Type != wantNode.Type {
		t.Errorf("round-trip node = %q/%q, want %q/%q", node.Name, node.Type, wantNode.Name, wantNode.Type)
	}
	csm, ok := node.GetProviderSubMap("csm")
	if !ok {
		t.Fatal("round-trip node missing csm provider metadata")
	}
	if role, _ := csm["role"].(string); role != "Compute" {
		t.Errorf("round-trip node role = %q, want Compute", role)
	}
}

// ---------- Load integration ----------

func TestLoadMigratesLegacyDatastore(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "canidb.json")

	raw, err := os.ReadFile("../../testdata/fixtures/cani/legacy/canitestdb_v1alpha1.json")
	if err != nil {
		t.Fatalf("reading fixture: %v", err)
	}
	if err := os.WriteFile(path, raw, 0644); err != nil {
		t.Fatalf("writing test datastore: %v", err)
	}

	store := &JSONStore{Path: path}
	inv, err := store.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if inv.SchemaVersion != devicetypes.CurrentSchemaVersion {
		t.Errorf("SchemaVersion = %q, want %q", inv.SchemaVersion, devicetypes.CurrentSchemaVersion)
	}

	// Backup must exist.
	if _, err := os.Stat(path + ".canisave"); os.IsNotExist(err) {
		t.Error("expected .canisave backup file to exist")
	}

	// The on-disk file should now use the current generation.
	reread, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("re-reading migrated file: %v", err)
	}
	if isLegacyDatastore(reread) {
		t.Error("on-disk file should no longer be detected as legacy")
	}

	var saved devicetypes.Inventory
	if err := json.Unmarshal(reread, &saved); err != nil {
		t.Fatalf("unmarshaling migrated file: %v", err)
	}
	nodeID := uuid.MustParse("00000001-0000-0000-0000-000000000005")
	if saved.Devices[nodeID] == nil {
		t.Fatalf("migrated on-disk file missing node %s", nodeID)
	}
	if saved.Devices[nodeID].Name != inv.Devices[nodeID].Name {
		t.Fatalf("migrated on-disk node name = %q, want %q", saved.Devices[nodeID].Name, inv.Devices[nodeID].Name)
	}
}

func TestLoadMigratesV1Alpha3AdditionsWithoutLoss(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "inventory.json")
	raw, err := os.ReadFile("../../testdata/fixtures/cani/legacy/canitestdb_v1alpha3_v0.7.4.json")
	if err != nil {
		t.Fatalf("reading v1alpha3 fixture: %v", err)
	}
	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatalf("writing v1alpha3 inventory: %v", err)
	}

	store := &JSONStore{Path: path}
	inv, err := store.Load()
	if err != nil {
		t.Fatalf("Load() returned unexpected error: %v", err)
	}
	assertV1Alpha3AdditionsPreserved(t, inv)
	if inv.SchemaVersion != devicetypes.CurrentSchemaVersion {
		t.Errorf("SchemaVersion = %q, want %q", inv.SchemaVersion, devicetypes.CurrentSchemaVersion)
	}

	backup, err := os.ReadFile(path + ".canisave")
	if err != nil {
		t.Fatalf("reading migration backup: %v", err)
	}
	if string(backup) != string(raw) {
		t.Error("migration backup differs from the original v1alpha3 document")
	}
	savedData, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading migrated inventory: %v", err)
	}
	saved := devicetypes.NewInventory()
	if err := json.Unmarshal(savedData, saved); err != nil {
		t.Fatalf("decoding migrated inventory: %v", err)
	}
	assertV1Alpha3AdditionsPreserved(t, saved)
	if saved.SchemaVersion != devicetypes.CurrentSchemaVersion {
		t.Errorf("saved SchemaVersion = %q, want %q", saved.SchemaVersion, devicetypes.CurrentSchemaVersion)
	}
}

func assertV1Alpha3AdditionsPreserved(t *testing.T, inventory *devicetypes.Inventory) {
	t.Helper()

	deviceID := uuid.MustParse("10000000-0000-0000-0000-000000000001")
	vlanID := uuid.MustParse("20000000-0000-0000-0000-000000000001")
	parentID := uuid.MustParse("30000000-0000-0000-0000-000000000001")
	vrfID := uuid.MustParse("40000000-0000-0000-0000-000000000001")
	interfaceID := uuid.MustParse("50000000-0000-0000-0000-000000000001")

	device := inventory.Devices[deviceID]
	if device == nil {
		t.Fatalf("migrated inventory is missing device %s", deviceID)
	}
	if len(device.AssignedVLANs) != 1 || device.AssignedVLANs[0] != vlanID {
		t.Errorf("migrated device assigned VLANs = %v, want [%s]", device.AssignedVLANs, vlanID)
	}
	if device.BMCParent != parentID {
		t.Errorf("migrated device BMCParent = %s, want %s", device.BMCParent, parentID)
	}
	if len(device.Interfaces) != 1 {
		t.Fatalf("migrated device interfaces = %d, want 1", len(device.Interfaces))
	}
	assertV1Alpha3InterfaceFields(t, device.Interfaces[0].Tags, device.Interfaces[0].Lag,
		device.Interfaces[0].Mode, device.Interfaces[0].UntaggedVLAN,
		device.Interfaces[0].TaggedVLANs, device.Interfaces[0].VRF)

	iface := inventory.Interfaces[interfaceID]
	if iface == nil {
		t.Fatalf("migrated inventory is missing interface %s", interfaceID)
	}
	assertV1Alpha3InterfaceFields(t, iface.Tags, iface.Lag, iface.Mode,
		iface.UntaggedVLAN, iface.TaggedVLANs, iface.VRF)

	if vrf := inventory.VRFs[vrfID]; vrf == nil || vrf.Name != "management" || vrf.RD != "65000:1" {
		t.Errorf("migrated VRF = %+v, want management with RD 65000:1", vrf)
	}
}

func assertV1Alpha3InterfaceFields(t *testing.T, tags []string, lag, mode string,
	untaggedVLAN int, taggedVLANs []int, vrf string) {
	t.Helper()
	if len(tags) != 1 || tags[0] != "fabric" {
		t.Errorf("migrated interface tags = %v, want [fabric]", tags)
	}
	if lag != "bond0" || mode != "tagged" || untaggedVLAN != 100 || vrf != "management" {
		t.Errorf("migrated interface fields = lag %q, mode %q, untagged VLAN %d, VRF %q", lag, mode, untaggedVLAN, vrf)
	}
	if len(taggedVLANs) != 2 || taggedVLANs[0] != 200 || taggedVLANs[1] != 300 {
		t.Errorf("migrated interface tagged VLANs = %v, want [200 300]", taggedVLANs)
	}
}

func TestLoadMigratesV1Alpha2ThroughEveryGeneration(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "inventory.json")
	if err := os.WriteFile(path, []byte(`{"schemaVersion":"v1alpha2","devices":{}}`), 0600); err != nil {
		t.Fatalf("writing v1alpha2 inventory: %v", err)
	}

	store := &JSONStore{Path: path}
	inv, err := store.Load()
	if err != nil {
		t.Fatalf("Load() returned unexpected error: %v", err)
	}
	if inv.SchemaVersion != devicetypes.CurrentSchemaVersion {
		t.Errorf("SchemaVersion = %q, want %q", inv.SchemaVersion, devicetypes.CurrentSchemaVersion)
	}
	if inv.VRFs == nil {
		t.Fatal("VRFs map is nil after sequential migration")
	}

	var saved struct {
		SchemaVersion string `json:"schemaVersion"`
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading migrated inventory: %v", err)
	}
	if err := json.Unmarshal(data, &saved); err != nil {
		t.Fatalf("decoding migrated inventory: %v", err)
	}
	if saved.SchemaVersion != devicetypes.CurrentSchemaVersion {
		t.Errorf("saved SchemaVersion = %q, want %q", saved.SchemaVersion, devicetypes.CurrentSchemaVersion)
	}
}

// ---------- migrateV1Alpha2 ----------

func TestMigrateV1Alpha2BackfillsParent(t *testing.T) {
	rackID := uuid.MustParse("11111111-0000-0000-0000-000000000001")
	chassisID := uuid.MustParse("22222222-0000-0000-0000-000000000001")
	existingParent := uuid.MustParse("33333333-0000-0000-0000-000000000001")
	rackChildID := uuid.MustParse("aaaaaaaa-0000-0000-0000-000000000001")
	bladeID := uuid.MustParse("bbbbbbbb-0000-0000-0000-000000000001")
	keepID := uuid.MustParse("cccccccc-0000-0000-0000-000000000001")

	raw := []byte(`{
		"schemaVersion": "v1alpha2",
		"devices": {
			"aaaaaaaa-0000-0000-0000-000000000001": {"id": "aaaaaaaa-0000-0000-0000-000000000001", "name": "rack-child", "rack": "11111111-0000-0000-0000-000000000001"},
			"bbbbbbbb-0000-0000-0000-000000000001": {"id": "bbbbbbbb-0000-0000-0000-000000000001", "name": "blade", "rack": "11111111-0000-0000-0000-000000000001", "parentDevice": "22222222-0000-0000-0000-000000000001"},
			"cccccccc-0000-0000-0000-000000000001": {"id": "cccccccc-0000-0000-0000-000000000001", "name": "explicit", "parent": "33333333-0000-0000-0000-000000000001"}
		}
	}`)

	inv := devicetypes.NewInventory()
	if err := json.Unmarshal(raw, inv); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	migrateV1Alpha2(raw, inv)

	if got := inv.Devices[rackChildID].Parent; got != rackID {
		t.Errorf("rack-child Parent = %s, want %s (rack fallback)", got, rackID)
	}
	if got := inv.Devices[bladeID].Parent; got != chassisID {
		t.Errorf("blade Parent = %s, want %s (parentDevice precedence)", got, chassisID)
	}
	if got := inv.Devices[keepID].Parent; got != existingParent {
		t.Errorf("explicit Parent = %s, want %s (untouched)", got, existingParent)
	}
	if inv.SchemaVersion != devicetypes.SchemaVersionV1Alpha3 {
		t.Errorf("SchemaVersion = %q, want %q", inv.SchemaVersion, devicetypes.SchemaVersionV1Alpha3)
	}
}

func TestMigrateV1Alpha3InitializesVRFs(t *testing.T) {
	inv := &devicetypes.Inventory{SchemaVersion: devicetypes.SchemaVersionV1Alpha3}

	migrateV1Alpha3(inv)

	if inv.SchemaVersion != devicetypes.SchemaVersionV1Alpha4 {
		t.Errorf("SchemaVersion = %q, want %q", inv.SchemaVersion, devicetypes.SchemaVersionV1Alpha4)
	}
	if inv.VRFs == nil {
		t.Fatal("VRFs map is nil after migration")
	}
}

// ---------- migrateInventoryMetadata ----------

func TestMigrateInventoryMetadataFromOldFormat(t *testing.T) {
	raw := []byte(`{
		"schemaVersion": "v1alpha2",
		"providerMetadata": {
			"nautobot": {
				"roles": [{"name": "ComputeNode", "contentTypes": ["dcim.device"]}],
				"statuses": [{"name": "Active", "color": "green"}],
				"tags": [{"name": "gpu-node"}]
			}
		},
		"devices": {}
	}`)

	inv := devicetypes.NewInventory()
	if err := json.Unmarshal(raw, inv); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if !migrateInventoryMetadata(raw, inv) {
		t.Fatal("expected migration to occur")
	}

	if len(inv.Metadata.Roles) != 1 || inv.Metadata.Roles[0].Name != "ComputeNode" {
		t.Errorf("roles = %+v, want [ComputeNode]", inv.Metadata.Roles)
	}
	if len(inv.Metadata.Statuses) != 1 || inv.Metadata.Statuses[0].Name != "Active" {
		t.Errorf("statuses = %+v, want [Active]", inv.Metadata.Statuses)
	}
	if len(inv.Metadata.Tags) != 1 || inv.Metadata.Tags[0].Name != "gpu-node" {
		t.Errorf("tags = %+v, want [gpu-node]", inv.Metadata.Tags)
	}
}

func TestMigrateInventoryMetadataNoOp(t *testing.T) {
	raw := []byte(`{"schemaVersion": "v1alpha2", "devices": {}}`)
	inv := devicetypes.NewInventory()
	if migrateInventoryMetadata(raw, inv) {
		t.Error("expected no migration when providerMetadata is absent")
	}
}

func TestMigrateInventoryMetadataSkipsWhenTypedExists(t *testing.T) {
	raw := []byte(`{
		"schemaVersion": "v1alpha2",
		"providerMetadata": {"nautobot": {"roles": [{"name": "Old"}]}},
		"metadata": {"roles": [{"name": "Existing"}]},
		"devices": {}
	}`)

	inv := devicetypes.NewInventory()
	if err := json.Unmarshal(raw, inv); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if migrateInventoryMetadata(raw, inv) {
		t.Error("expected no migration when typed Metadata already has entries")
	}
	if inv.Metadata.Roles[0].Name != "Existing" {
		t.Errorf("existing role should be preserved, got %q", inv.Metadata.Roles[0].Name)
	}
}
