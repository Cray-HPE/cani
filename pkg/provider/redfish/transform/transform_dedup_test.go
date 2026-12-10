package transform

import (
	"testing"

	"github.com/Cray-HPE/cani/pkg/devicetypes"
	"github.com/google/uuid"
)

// inventoryWithRedfishMeta builds an inventory holding one device. When
// redfishMeta is nil the device carries a non-redfish provider sub-map so that
// GetProviderSubMap("redfish") misses; otherwise the map is nested under the
// "redfish" provider key.
func inventoryWithRedfishMeta(id uuid.UUID, redfishMeta map[string]any) *devicetypes.Inventory {
	pm := map[string]any{"csm": map[string]any{"foo": "bar"}}
	if redfishMeta != nil {
		pm = map[string]any{providerKeyRedfish: redfishMeta}
	}
	return &devicetypes.Inventory{
		Devices: map[uuid.UUID]*devicetypes.CaniDeviceType{
			id: {
				ID:         id,
				Name:       "existing",
				ObjectMeta: devicetypes.ObjectMeta{ProviderMetadata: pm},
			},
		},
	}
}

// assertMatch checks a (uuid, ok) match result against expectations. On a wanted
// match the id must equal wantID; otherwise the id must be uuid.Nil.
func assertMatch(t *testing.T, got uuid.UUID, ok bool, wantID uuid.UUID, wantOK bool) {
	t.Helper()
	if ok != wantOK {
		t.Fatalf("ok = %v, want %v", ok, wantOK)
	}
	if wantOK && got != wantID {
		t.Errorf("id = %s, want %s", got, wantID)
	}
	if !wantOK && got != uuid.Nil {
		t.Errorf("id = %s, want Nil", got)
	}
}

func TestResolveExistingID_NilInventory_NewID(t *testing.T) {
	root := testRoot()
	id1 := resolveExistingID(root, nil)
	id2 := resolveExistingID(root, nil)
	if id1 == uuid.Nil || id2 == uuid.Nil {
		t.Fatal("expected non-nil generated UUIDs")
	}
	if id1 == id2 {
		t.Errorf("expected distinct fresh UUIDs, got %s twice", id1)
	}
}

func TestResolveExistingID_BMCIdentityMatch_ReusesID(t *testing.T) {
	root := testRoot()
	id := uuid.New()
	existing := inventoryWithRedfishMeta(id, map[string]any{
		metaKeyRedfishUUID: root.UUID,
		"bmc_fqdn":         root.ManagerFQDN(),
	})
	if got := resolveExistingID(root, existing); got != id {
		t.Errorf("resolveExistingID() = %s, want existing %s", got, id)
	}
}

func TestResolveExistingID_UUIDMatchButBMCDiffers_NewID(t *testing.T) {
	root := testRoot()
	existingID := uuid.New()
	existing := inventoryWithRedfishMeta(existingID, map[string]any{
		metaKeyRedfishUUID: root.UUID,
		"bmc_fqdn":         "different-host.example.com",
		"bmc_hostname":     "different-host",
	})
	got := resolveExistingID(root, existing)
	if got == existingID {
		t.Error("must not reuse UUID of a device with a different BMC identity")
	}
	if got == uuid.Nil {
		t.Error("expected a freshly generated UUID")
	}
}

func TestResolveExistingID_FallbackUUIDMatch(t *testing.T) {
	root := testRoot()
	root.Oem.Hpe.Manager = nil
	existingID := uuid.New()
	existing := inventoryWithRedfishMeta(existingID, map[string]any{
		metaKeyRedfishUUID: root.UUID,
	})
	if got := resolveExistingID(root, existing); got != existingID {
		t.Errorf("resolveExistingID() = %s, want existing %s", got, existingID)
	}
}

func TestResolveExistingID_FallbackUUIDNoMatch_NewID(t *testing.T) {
	root := testRoot()
	root.Oem.Hpe.Manager = nil
	existingID := uuid.New()
	existing := inventoryWithRedfishMeta(existingID, map[string]any{
		metaKeyRedfishUUID: "00000000-0000-0000-0000-000000000000",
	})
	if got := resolveExistingID(root, existing); got == existingID || got == uuid.Nil {
		t.Errorf("expected a fresh UUID distinct from existing, got %s", got)
	}
}

func TestMatchByBMCIdentity(t *testing.T) {
	root := testRoot()
	fqdn := root.ManagerFQDN()
	host := root.ManagerHostName()
	cases := []struct {
		name   string
		meta   map[string]any
		wantOK bool
	}{
		{"fqdn match", map[string]any{metaKeyRedfishUUID: root.UUID, "bmc_fqdn": fqdn}, true},
		{"hostname match", map[string]any{metaKeyRedfishUUID: root.UUID, "bmc_hostname": host}, true},
		{"uuid mismatch", map[string]any{metaKeyRedfishUUID: "other", "bmc_fqdn": fqdn}, false},
		{"bmc mismatch", map[string]any{metaKeyRedfishUUID: root.UUID, "bmc_fqdn": "x", "bmc_hostname": "y"}, false},
		{"no redfish meta", nil, false},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			id := uuid.New()
			existing := inventoryWithRedfishMeta(id, tt.meta)
			got, ok := matchByBMCIdentity(root, existing, fqdn, host)
			assertMatch(t, got, ok, id, tt.wantOK)
		})
	}
}

func TestMatchByRedfishUUID(t *testing.T) {
	root := testRoot()
	t.Run("match", func(t *testing.T) {
		id := uuid.New()
		existing := inventoryWithRedfishMeta(id, map[string]any{metaKeyRedfishUUID: root.UUID})
		got, ok := matchByRedfishUUID(root, existing)
		assertMatch(t, got, ok, id, true)
	})
	t.Run("no match", func(t *testing.T) {
		existing := inventoryWithRedfishMeta(uuid.New(), map[string]any{metaKeyRedfishUUID: "different"})
		got, ok := matchByRedfishUUID(root, existing)
		assertMatch(t, got, ok, uuid.Nil, false)
	})
}

func TestProviderValueEquals(t *testing.T) {
	meta := map[string]any{"k": "v", "n": 42}
	cases := []struct {
		name, key, val string
		want           bool
	}{
		{"equal", "k", "v", true},
		{"not equal", "k", "x", false},
		{"missing key", "missing", "v", false},
		{"non-string value", "n", "42", false},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			if got := providerValueEquals(meta, tt.key, tt.val); got != tt.want {
				t.Errorf("providerValueEquals(meta, %q, %q) = %v, want %v", tt.key, tt.val, got, tt.want)
			}
		})
	}
}
