package devicetypes

// Test coverage for inventory.go
//
// NewInventory:
//   - TestNewInventoryReturnsInitializedMaps      (core maps non-nil)
//   - TestNewInventoryMapsAreEmpty                (maps empty + independent)
//   - TestNewInventorySchemaVersionIsCurrent      (default schema version)
//   - TestNewInventoryInitializesIPAMMaps         (IPAM maps non-nil + empty)
//   - TestNewInventoryInitializesMetadataAndIndex (metadata + pkIndex non-nil)
//
// EnsureUniqueDeviceNames:
//   - TestEnsureUniqueDeviceNamesSuffixes              (duplicates -> unique)
//   - TestEnsureUniqueDeviceNamesNoDuplicates          (unique names untouched)
//   - TestEnsureUniqueDeviceNamesEmptyAndNilMap        (early-return guard)
//   - TestEnsureUniqueDeviceNamesSuffixFormat          ("<name>-<n>" format)
//   - TestEnsureUniqueDeviceNamesSkipsNilAndEmptyNames (nil/empty skipped)
//   - TestEnsureUniqueDeviceNamesPartialDuplicates     (mixed unique + dup)

import (
	"reflect"
	"sort"
	"testing"

	"github.com/google/uuid"
)

// ---------- NewInventory ----------

func TestNewInventoryReturnsInitializedMaps(t *testing.T) {
	inv := NewInventory()
	if inv == nil {
		t.Fatal("expected non-nil inventory")
	}
	if inv.Locations == nil {
		t.Error("expected Locations map to be initialized")
	}
	if inv.Racks == nil {
		t.Error("expected Racks map to be initialized")
	}
	if inv.Devices == nil {
		t.Error("expected Devices map to be initialized")
	}
	if inv.Modules == nil {
		t.Error("expected Modules map to be initialized")
	}
	if inv.Cables == nil {
		t.Error("expected Cables map to be initialized")
	}
	if inv.Frus == nil {
		t.Error("expected Frus map to be initialized")
	}
	if inv.Interfaces == nil {
		t.Error("expected Interfaces map to be initialized")
	}
}

func TestNewInventoryMapsAreEmpty(t *testing.T) {
	inv := NewInventory()

	// A freshly created inventory must have zero entries in every map.
	// Inserting an item and then checking a *different* inventory proves
	// that inventories are independent (no shared state).
	other := NewInventory()
	other.Locations[uuid.New()] = &CaniLocationType{}

	if len(inv.Locations) != 0 {
		t.Errorf("expected 0 locations, got %d", len(inv.Locations))
	}
	if len(inv.Racks) != 0 {
		t.Errorf("expected 0 racks, got %d", len(inv.Racks))
	}
	if len(inv.Devices) != 0 {
		t.Errorf("expected 0 devices, got %d", len(inv.Devices))
	}
	if len(inv.Modules) != 0 {
		t.Errorf("expected 0 modules, got %d", len(inv.Modules))
	}
	if len(inv.Cables) != 0 {
		t.Errorf("expected 0 cables, got %d", len(inv.Cables))
	}
	if len(inv.Frus) != 0 {
		t.Errorf("expected 0 frus, got %d", len(inv.Frus))
	}
	if len(inv.Interfaces) != 0 {
		t.Errorf("expected 0 interfaces, got %d", len(inv.Interfaces))
	}
}

func TestNewInventorySchemaVersionIsCurrent(t *testing.T) {
	inv := NewInventory()
	if inv.SchemaVersion != CurrentSchemaVersion {
		t.Errorf("SchemaVersion = %q, want %q", inv.SchemaVersion, CurrentSchemaVersion)
	}
}

func TestNewInventoryInitializesIPAMMaps(t *testing.T) {
	inv := NewInventory()

	if inv.Prefixes == nil {
		t.Error("expected Prefixes map to be initialized")
	}
	if inv.IPAddresses == nil {
		t.Error("expected IPAddresses map to be initialized")
	}
	if inv.VLANs == nil {
		t.Error("expected VLANs map to be initialized")
	}
	if n := len(inv.Prefixes) + len(inv.IPAddresses) + len(inv.VLANs); n != 0 {
		t.Errorf("expected IPAM maps to be empty, got %d total entries", n)
	}
}

func TestNewInventoryInitializesMetadataAndIndex(t *testing.T) {
	inv := NewInventory()

	if inv.Metadata == nil {
		t.Error("expected Metadata to be initialized, got nil")
	}
	if inv.pkIndex == nil {
		t.Error("expected pkIndex to be initialized, got nil")
	}
}

// ---------- EnsureUniqueDeviceNames ----------

func TestEnsureUniqueDeviceNamesSuffixes(t *testing.T) {
	tr := &TransformResult{
		Devices: map[uuid.UUID]*CaniDeviceType{
			uuid.New(): {Name: "server"},
			uuid.New(): {Name: "server"},
			uuid.New(): {Name: "server"},
		},
	}

	tr.EnsureUniqueDeviceNames()

	seen := make(map[string]bool)
	for _, d := range tr.Devices {
		if seen[d.Name] {
			t.Errorf("duplicate name after EnsureUniqueDeviceNames: %q", d.Name)
		}
		seen[d.Name] = true
	}
	if len(seen) != 3 {
		t.Errorf("expected 3 unique names, got %d", len(seen))
	}
}

func TestEnsureUniqueDeviceNamesNoDuplicates(t *testing.T) {
	tr := &TransformResult{
		Devices: map[uuid.UUID]*CaniDeviceType{
			uuid.New(): {Name: "alpha"},
			uuid.New(): {Name: "bravo"},
			uuid.New(): {Name: "charlie"},
		},
	}

	tr.EnsureUniqueDeviceNames()

	// Names should be unchanged when all unique.
	names := make(map[string]bool)
	for _, d := range tr.Devices {
		names[d.Name] = true
	}
	for _, want := range []string{"alpha", "bravo", "charlie"} {
		if !names[want] {
			t.Errorf("expected name %q to remain unchanged", want)
		}
	}
}

func TestEnsureUniqueDeviceNamesEmptyAndNilMap(t *testing.T) {
	empty := &TransformResult{Devices: map[uuid.UUID]*CaniDeviceType{}}
	empty.EnsureUniqueDeviceNames()
	if len(empty.Devices) != 0 {
		t.Errorf("expected empty Devices to stay empty, got %d", len(empty.Devices))
	}

	nilMap := &TransformResult{}
	nilMap.EnsureUniqueDeviceNames()
	if nilMap.Devices != nil {
		t.Errorf("expected nil Devices to stay nil, got %v", nilMap.Devices)
	}
}

func TestEnsureUniqueDeviceNamesSuffixFormat(t *testing.T) {
	tr := &TransformResult{
		Devices: map[uuid.UUID]*CaniDeviceType{
			uuid.New(): {Name: "server"},
			uuid.New(): {Name: "server"},
		},
	}

	tr.EnsureUniqueDeviceNames()

	got := make([]string, 0, len(tr.Devices))
	for _, d := range tr.Devices {
		got = append(got, d.Name)
	}
	sort.Strings(got)

	want := []string{"server-1", "server-2"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("EnsureUniqueDeviceNames() names = %v, want %v", got, want)
	}
}

func TestEnsureUniqueDeviceNamesSkipsNilAndEmptyNames(t *testing.T) {
	nilID := uuid.New()
	emptyA := uuid.New()
	emptyB := uuid.New()
	named := uuid.New()

	tr := &TransformResult{
		Devices: map[uuid.UUID]*CaniDeviceType{
			nilID:  nil,
			emptyA: {Name: ""},
			emptyB: {Name: ""},
			named:  {Name: "server"},
		},
	}

	tr.EnsureUniqueDeviceNames()

	if tr.Devices[nilID] != nil {
		t.Errorf("expected nil device to remain nil, got %v", tr.Devices[nilID])
	}
	if tr.Devices[emptyA].Name != "" || tr.Devices[emptyB].Name != "" {
		t.Errorf("expected empty names to remain empty, got %q and %q",
			tr.Devices[emptyA].Name, tr.Devices[emptyB].Name)
	}
	if tr.Devices[named].Name != "server" {
		t.Errorf("expected unique name to remain 'server', got %q", tr.Devices[named].Name)
	}
}

func TestEnsureUniqueDeviceNamesPartialDuplicates(t *testing.T) {
	dupA := uuid.New()
	dupB := uuid.New()
	unique := uuid.New()

	tr := &TransformResult{
		Devices: map[uuid.UUID]*CaniDeviceType{
			dupA:   {Name: "node"},
			dupB:   {Name: "node"},
			unique: {Name: "head"},
		},
	}

	tr.EnsureUniqueDeviceNames()

	if tr.Devices[unique].Name != "head" {
		t.Errorf("expected unique name 'head' to be unchanged, got %q", tr.Devices[unique].Name)
	}

	got := []string{tr.Devices[dupA].Name, tr.Devices[dupB].Name}
	sort.Strings(got)
	want := []string{"node-1", "node-2"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("duplicate names = %v, want %v", got, want)
	}
}
