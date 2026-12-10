package devicetypes

import (
	"strings"
	"testing"

	"github.com/google/uuid"
)

// mustMergeModules merges modules that a test expects the merge to take,
// and stops the test when the merge refuses them.
func mustMergeModules(t *testing.T, inv *Inventory, incoming map[uuid.UUID]*CaniModuleType) {
	t.Helper()
	if _, err := inv.MergeModules(incoming); err != nil {
		t.Fatalf("MergeModules: %v", err)
	}
}

func TestMergeModules(t *testing.T) {
	inv := NewInventory()
	devID := uuid.New()
	idA := uuid.New()
	inv.Modules[idA] = &CaniModuleType{ID: idA, Name: "nic-0", ParentDevice: devID, ObjectMeta: ObjectMeta{Status: "old"}}

	mustMergeModules(t, inv, map[uuid.UUID]*CaniModuleType{
		idA:        {ID: idA, Name: "nic-0", ObjectMeta: ObjectMeta{Status: "updated"}}, // UUID match
		uuid.New(): {Name: "nic-0", Serial: "SN-name"},                                  // name match
		uuid.New(): {Name: "nic-1"},                                                     // insert
		uuid.New(): nil,                                                                 // skipped (nil)
		uuid.New(): {Name: ""},                                                          // inserted (unnamed)
		uuid.New(): {Name: "bad", Slug: "not-in-library"},                               // skipped (invalid)
	})

	if inv.Modules[idA].Status != "updated" {
		t.Errorf("UUID-matched module Status = %q, want %q", inv.Modules[idA].Status, "updated")
	}
	if inv.Modules[idA].Serial != "SN-name" {
		t.Errorf("name-matched merge did not apply, Serial = %q, want %q", inv.Modules[idA].Serial, "SN-name")
	}
	var hasNic1 bool
	for _, m := range inv.Modules {
		if m != nil && m.Name == "nic-1" {
			hasNic1 = true
		}
	}
	if !hasNic1 {
		t.Error("expected nic-1 to be inserted")
	}
	if len(inv.Modules) != 3 {
		t.Errorf("final module count = %d, want 3 (nic-0 + nic-1 + the unnamed module)", len(inv.Modules))
	}
}

func TestMergeModulesMatchesByIdentity(t *testing.T) {
	inv := NewInventory()
	spare := uuid.New()
	inv.Modules[spare] = &CaniModuleType{ID: spare, Model: "nic", Serial: "SN-1", AssetTag: "AT-1", ObjectMeta: ObjectMeta{Status: "old"}}

	mustMergeModules(t, inv, map[uuid.UUID]*CaniModuleType{
		uuid.New(): {Model: "nic", Serial: "sn-1", ObjectMeta: ObjectMeta{Status: "by-serial"}},
	})
	if got := inv.Modules[spare].Status; got != "by-serial" || len(inv.Modules) != 1 {
		t.Errorf("same type and serial: status %q, %d module(s); want folded in", got, len(inv.Modules))
	}
	mustMergeModules(t, inv, map[uuid.UUID]*CaniModuleType{
		uuid.New(): {Model: "nic", AssetTag: "at-1", ObjectMeta: ObjectMeta{Status: "by-asset-tag"}},
	})
	if got := inv.Modules[spare].Status; got != "by-asset-tag" || len(inv.Modules) != 1 {
		t.Errorf("same asset tag: status %q, %d module(s); want folded in", got, len(inv.Modules))
	}
	mustMergeModules(t, inv, map[uuid.UUID]*CaniModuleType{
		uuid.New(): {Model: "hba", Serial: "SN-1"},
		uuid.New(): {},
	})
	if len(inv.Modules) != 3 {
		t.Errorf("serial on another type and an identity-less module: %d module(s), want 3 (both inserted)", len(inv.Modules))
	}
	mustMergeModules(t, inv, map[uuid.UUID]*CaniModuleType{uuid.New(): {}})
	if len(inv.Modules) != 4 {
		t.Errorf("second identity-less module: %d module(s), want 4; blank names must not match", len(inv.Modules))
	}
}

func TestMergeModulesMatchesSerialWhenOneTypeIsUnknown(t *testing.T) {
	inv := NewInventory()
	spare := uuid.New()
	inv.Modules[spare] = &CaniModuleType{ID: spare, Model: "nic", Serial: "SN-1", ObjectMeta: ObjectMeta{Status: "old"}}

	if _, err := inv.MergeModules(map[uuid.UUID]*CaniModuleType{
		uuid.New(): {Serial: "sn-1", ObjectMeta: ObjectMeta{Status: "imported"}},
	}); err != nil {
		t.Fatalf("typeless merge: %v", err)
	}
	if got := inv.Modules[spare].Status; got != "imported" || len(inv.Modules) != 1 {
		t.Errorf("typeless module with the serial: status %q, %d module(s); want folded in", got, len(inv.Modules))
	}
	if _, err := inv.MergeModules(map[uuid.UUID]*CaniModuleType{uuid.New(): {Model: "hba", Serial: "SN-1"}}); err != nil {
		t.Fatalf("other-type merge: %v", err)
	}
	if len(inv.Modules) != 2 {
		t.Errorf("other type with the serial: %d module(s), want 2 (inserted)", len(inv.Modules))
	}
}

func TestMergeModulesRefusesAmbiguousIdentity(t *testing.T) {
	inv := NewInventory()
	a, b := uuid.New(), uuid.New()
	inv.Modules[a] = &CaniModuleType{ID: a, Model: "nic", Serial: "SN-1"}
	inv.Modules[b] = &CaniModuleType{ID: b, Model: "nic", AssetTag: "AT-9"}
	incoming := &CaniModuleType{ID: uuid.New(), Model: "nic", Serial: "SN-1", AssetTag: "AT-9", ObjectMeta: ObjectMeta{Status: "new"}}

	_, err := inv.MergeModules(map[uuid.UUID]*CaniModuleType{incoming.ID: incoming})
	for _, want := range []string{"2 existing modules", a.String(), b.String(), incoming.Label()} {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("MergeModules error = %v, want it to name %q", err, want)
		}
	}
	if _, err := mergeModules(inv, incoming); err == nil || !strings.Contains(err.Error(), "merge modules:") {
		t.Errorf("MergeTransformResult error = %v, want the module merge refusal", err)
	}
	if len(inv.Modules) != 2 || inv.Modules[a].AssetTag != "" || inv.Modules[b].Serial != "" ||
		inv.Modules[a].Status != "" || inv.Modules[b].Status != "" {
		t.Errorf("modules after refusal = %d, A = {%q %q %q}, B = {%q %q %q}; want both untouched and nothing inserted",
			len(inv.Modules), inv.Modules[a].Serial, inv.Modules[a].AssetTag, inv.Modules[a].Status,
			inv.Modules[b].Serial, inv.Modules[b].AssetTag, inv.Modules[b].Status)
	}
}
