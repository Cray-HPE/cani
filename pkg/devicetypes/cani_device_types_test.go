package devicetypes

// Test coverage for CaniDeviceType methods in cani_device_types.go.
//
// | Function              | Happy-path test                          | Failure test                                |
// |-----------------------|------------------------------------------|---------------------------------------------|
// | IsCable               | TestIsCableReturnsTrueForCableType       | TestIsCableReturnsFalseForNonCable          |
// | GetVendor             | TestGetVendorReturnsVendor               | TestGetVendorReturnsEmptyForNil             |
// | GetType               | TestGetTypeReturnsExplicitType           | TestGetTypeReturnsEmptyForNil               |
// | MergeProperties       | TestMergePropertiesAppliesChanges        | TestMergePropertiesNilReceiverReturnsFalse  |
// | GetID                 | TestGetIDReturnsUUID                     | TestGetIDReturnsNilForNilReceiver           |
// | GetSlug               | TestDeviceTypeGetSlugReturnsSlug          | TestDeviceTypeGetSlugReturnsEmptyForNil     |
// | GetStatus             | TestDeviceTypeGetStatusReturnsStatus      | TestDeviceTypeGetStatusReturnsEmptyForNil   |
// | Validate              | TestValidatePassesForValidDevice         | TestValidateReturnsErrorForNil              |
// | InstantiateInterfaces | TestInstantiateInterfacesCreatesInstances | TestInstantiateInterfacesReturnsNilForNil   |
// | GetInterface          | TestGetInterfaceFindsMatch               | TestGetInterfaceReturnsNilForMissing        |
// | GetRackID             | TestGetRackIDReturnsExplicitRack         | TestGetRackIDReturnsNilForNilReceiver       |
// | GetUHeight            | TestGetUHeightReturnsSetValue            | TestGetUHeightReturnsDefaultForZero         |
// | GetIsFullDepth        | TestGetIsFullDepthReturnsTrue            | TestGetIsFullDepthReturnsFalseForNil        |

import (
	"testing"

	"github.com/google/uuid"
)

// --- IsCable ---

func TestIsCableReturnsTrueForCableType(t *testing.T) {
	d := &CaniDeviceType{Type: TypeCable}
	if !d.IsCable() {
		t.Fatal("expected IsCable to return true for TypeCable")
	}
}

func TestIsCableReturnsFalseForNonCable(t *testing.T) {
	d := &CaniDeviceType{Type: TypeNode}
	if d.IsCable() {
		t.Fatal("expected IsCable to return false for TypeNode")
	}
}

// --- GetVendor ---

func TestGetVendorReturnsVendor(t *testing.T) {
	d := &CaniDeviceType{Vendor: "Acme", Manufacturer: "FallbackCorp"}
	if got := d.GetVendor(); got != "Acme" {
		t.Fatalf("expected Acme, got %s", got)
	}
}

func TestGetVendorReturnsEmptyForNil(t *testing.T) {
	var d *CaniDeviceType
	if got := d.GetVendor(); got != "" {
		t.Fatalf("expected empty string, got %s", got)
	}
}

// --- GetType ---

func TestGetTypeReturnsExplicitType(t *testing.T) {
	d := &CaniDeviceType{Type: TypeChassis}
	if got := d.GetType(); got != TypeChassis {
		t.Fatalf("expected %s, got %s", TypeChassis, got)
	}
}

func TestGetTypeReturnsEmptyForNil(t *testing.T) {
	var d *CaniDeviceType
	if got := d.GetType(); got != "" {
		t.Fatalf("expected empty Type, got %s", got)
	}
}

// --- MergeProperties ---

func TestMergePropertiesNilReceiverReturnsFalse(t *testing.T) {
	var d *CaniDeviceType
	other := &CaniDeviceType{Name: "test"}
	if d.MergeProperties(other) {
		t.Fatal("expected MergeProperties on nil receiver to return false")
	}
}

// --- MergeProperties ---

func TestMergePropertiesAppliesChanges(t *testing.T) {
	d := &CaniDeviceType{Name: "Old"}
	other := &CaniDeviceType{Name: "New"}
	if changed := d.MergeProperties(other); !changed {
		t.Fatal("expected MergeProperties to report a change")
	}
	if d.Name != "New" {
		t.Fatalf("expected Name to be New, got %s", d.Name)
	}
}

func TestMergePropertiesReturnsFalseForNils(t *testing.T) {
	var d *CaniDeviceType
	other := &CaniDeviceType{Name: "Anything"}
	if d.MergeProperties(other) {
		t.Fatal("expected MergeProperties to return false for nil receiver")
	}
}

// --- GetID ---

func TestGetIDReturnsUUID(t *testing.T) {
	id := uuid.New()
	d := &CaniDeviceType{ID: id}
	if got := d.GetID(); got != id {
		t.Fatalf("expected %s, got %s", id, got)
	}
}

func TestGetIDReturnsNilForNilReceiver(t *testing.T) {
	var d *CaniDeviceType
	if got := d.GetID(); got != uuid.Nil {
		t.Fatalf("expected uuid.Nil, got %s", got)
	}
}

// --- GetSlug ---

func TestDeviceTypeGetSlugReturnsSlug(t *testing.T) {
	d := &CaniDeviceType{Slug: "my-device"}
	if got := d.GetSlug(); got != "my-device" {
		t.Fatalf("expected my-device, got %s", got)
	}
}

func TestDeviceTypeGetSlugReturnsEmptyForNil(t *testing.T) {
	var d *CaniDeviceType
	if got := d.GetSlug(); got != "" {
		t.Fatalf("expected empty string, got %s", got)
	}
}

// --- GetStatus ---

func TestDeviceTypeGetStatusReturnsStatus(t *testing.T) {
	d := &CaniDeviceType{ObjectMeta: ObjectMeta{Status: "Active"}}
	if got := d.GetStatus(); got != "Active" {
		t.Fatalf("expected Active, got %s", got)
	}
}

func TestDeviceTypeGetStatusReturnsEmptyForNil(t *testing.T) {
	var d *CaniDeviceType
	if got := d.GetStatus(); got != "" {
		t.Fatalf("expected empty string, got %s", got)
	}
}

// --- Validate ---

func TestValidatePassesForValidDevice(t *testing.T) {
	const slug = "test-valid-device-slug"
	RegisterDeviceType(CaniDeviceType{Slug: slug})
	t.Cleanup(func() {
		delete(allDeviceTypes, slug)
	})

	d := &CaniDeviceType{Name: "switch-1", Slug: slug}
	if err := d.Validate(); err != nil {
		t.Fatalf("unexpected validation error: %v", err)
	}
}

func TestValidateReturnsErrorForUnknownSlug(t *testing.T) {
	d := &CaniDeviceType{Name: "switch-1", Slug: "definitely-not-a-real-device-slug"}
	if err := d.Validate(); err == nil {
		t.Fatal("expected error for unknown device slug")
	}
}

func TestValidateAllowsBlankSlug(t *testing.T) {
	d := &CaniDeviceType{Name: "custom-device"}
	if err := d.Validate(); err != nil {
		t.Fatalf("unexpected validation error for blank slug: %v", err)
	}
}

func TestValidateReturnsErrorForNil(t *testing.T) {
	var d *CaniDeviceType
	if err := d.Validate(); err == nil {
		t.Fatal("expected error when validating nil CaniDeviceType")
	}
}

// --- InstantiateInterfaces ---

func TestInstantiateInterfacesCreatesInstances(t *testing.T) {
	mgmt := true
	deviceID := uuid.New()
	d := &CaniDeviceType{
		ID: deviceID,
		Interfaces: []InterfaceSpec{
			{Name: "eth0", Type: InterfacesElemTypeA1000BaseT, MgmtOnly: &mgmt},
			{Name: "eth1", Type: InterfacesElemTypeA10GbaseT},
		},
	}
	instances := d.InstantiateInterfaces()
	if len(instances) != 2 {
		t.Fatalf("expected 2 instances, got %d", len(instances))
	}
	if instances[0].Name != "eth0" {
		t.Fatalf("expected eth0, got %s", instances[0].Name)
	}
	if !instances[0].MgmtOnly {
		t.Fatal("expected MgmtOnly to be true for eth0")
	}
	if instances[0].DeviceID != deviceID {
		t.Fatal("expected DeviceID to match the parent device ID")
	}
	if instances[1].MgmtOnly {
		t.Fatal("expected MgmtOnly to default to false for eth1")
	}
}

func TestInstantiateInterfacesReturnsNilForNil(t *testing.T) {
	var d *CaniDeviceType
	if instances := d.InstantiateInterfaces(); instances != nil {
		t.Fatalf("expected nil, got %v", instances)
	}
}

// --- GetInterface ---

func TestGetInterfaceFindsMatch(t *testing.T) {
	d := &CaniDeviceType{
		Interfaces: []InterfaceSpec{
			{Name: "mgmt0", Type: InterfacesElemTypeA1000BaseT},
			{Name: "eth0", Type: InterfacesElemTypeA10GbaseT},
		},
	}
	iface := d.GetInterface("eth0")
	if iface == nil {
		t.Fatal("expected to find interface eth0")
	}
	if iface.Type != InterfacesElemTypeA10GbaseT {
		t.Fatalf("expected type %s, got %s", InterfacesElemTypeA10GbaseT, iface.Type)
	}
}

func TestGetInterfaceReturnsNilForMissing(t *testing.T) {
	d := &CaniDeviceType{
		Interfaces: []InterfaceSpec{
			{Name: "eth0"},
		},
	}
	if iface := d.GetInterface("nonexistent"); iface != nil {
		t.Fatal("expected nil for a non-existent interface name")
	}
}

// --- GetRackID ---

func TestGetRackIDReturnsExplicitRack(t *testing.T) {
	rackID := uuid.New()
	inv := NewInventory()
	d := &CaniDeviceType{Rack: rackID}
	if got := d.GetRackID(inv); got != rackID {
		t.Fatalf("expected %s, got %s", rackID, got)
	}
}

func TestGetRackIDReturnsNilForNilReceiver(t *testing.T) {
	var d *CaniDeviceType
	inv := NewInventory()
	if got := d.GetRackID(inv); got != uuid.Nil {
		t.Fatalf("expected uuid.Nil, got %s", got)
	}
}

// --- GetUHeight ---

func TestGetUHeightReturnsSetValue(t *testing.T) {
	d := &CaniDeviceType{UHeight: 4}
	if got := d.GetUHeight(); got != 4 {
		t.Fatalf("expected 4, got %d", got)
	}
}

func TestGetUHeightReturnsDefaultForZero(t *testing.T) {
	d := &CaniDeviceType{UHeight: 0}
	if got := d.GetUHeight(); got != 1 {
		t.Fatalf("expected default of 1, got %d", got)
	}
}

// --- GetIsFullDepth ---

func TestGetIsFullDepthReturnsTrue(t *testing.T) {
	d := &CaniDeviceType{IsFullDepth: true}
	if !d.GetIsFullDepth() {
		t.Fatal("expected GetIsFullDepth to return true")
	}
}

func TestGetIsFullDepthReturnsFalseForNil(t *testing.T) {
	var d *CaniDeviceType
	if d.GetIsFullDepth() {
		t.Fatal("expected GetIsFullDepth to return false for nil receiver")
	}
}

// ========== additional edge-case / branch coverage ==========

// --- IsCable (nil) ---

func TestIsCableReturnsFalseForNil(t *testing.T) {
	var d *CaniDeviceType
	if d.IsCable() {
		t.Fatal("expected IsCable to return false for nil receiver")
	}
}

// --- GetVendor (fallback) ---

func TestGetVendorFallsBackToManufacturer(t *testing.T) {
	d := &CaniDeviceType{Vendor: "", Manufacturer: "FallbackCorp"}
	if got := d.GetVendor(); got != "FallbackCorp" {
		t.Fatalf("expected fallback to Manufacturer 'FallbackCorp', got %q", got)
	}
}

// --- MergeProperties (branches) ---

func TestMergePropertiesNilOtherReturnsFalse(t *testing.T) {
	d := &CaniDeviceType{Name: "keep"}
	if d.MergeProperties(nil) {
		t.Fatal("expected MergeProperties(nil) to return false")
	}
	if d.Name != "keep" {
		t.Fatalf("expected Name to stay 'keep', got %q", d.Name)
	}
}

func TestMergePropertiesNoChangeWhenOtherEmpty(t *testing.T) {
	d := &CaniDeviceType{Name: "node", Slug: "node-slug"}
	if d.MergeProperties(&CaniDeviceType{}) {
		t.Fatal("expected no change when other is empty")
	}
	if d.Name != "node" || d.Slug != "node-slug" {
		t.Fatalf("expected receiver unchanged, got Name=%q Slug=%q", d.Name, d.Slug)
	}
}

func TestMergePropertiesMergesIndividualFields(t *testing.T) {
	parent := uuid.New()
	cases := []struct {
		name  string
		other *CaniDeviceType
		check func(*CaniDeviceType) bool
	}{
		{"slug", &CaniDeviceType{Slug: "new-slug"}, func(d *CaniDeviceType) bool { return d.Slug == "new-slug" }},
		{"manufacturer", &CaniDeviceType{Manufacturer: "HPE"}, func(d *CaniDeviceType) bool { return d.Manufacturer == "HPE" }},
		{"model", &CaniDeviceType{Model: "X1"}, func(d *CaniDeviceType) bool { return d.Model == "X1" }},
		{"status", &CaniDeviceType{ObjectMeta: ObjectMeta{Status: "Active"}}, func(d *CaniDeviceType) bool { return d.Status == "Active" }},
		{"type", &CaniDeviceType{Type: TypeChassis}, func(d *CaniDeviceType) bool { return d.Type == TypeChassis }},
		{"uheight", &CaniDeviceType{UHeight: 4}, func(d *CaniDeviceType) bool { return d.UHeight == 4 }},
		{"parent", &CaniDeviceType{Parent: parent}, func(d *CaniDeviceType) bool { return d.Parent == parent }},
		{"role", &CaniDeviceType{ObjectMeta: ObjectMeta{Role: "leaf"}}, func(d *CaniDeviceType) bool { return d.Role == "leaf" }},
		{"serial", &CaniDeviceType{Serial: "SN1"}, func(d *CaniDeviceType) bool { return d.Serial == "SN1" }},
		{"description", &CaniDeviceType{Description: "desc"}, func(d *CaniDeviceType) bool { return d.Description == "desc" }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := &CaniDeviceType{}
			if !d.MergeProperties(tc.other) {
				t.Errorf("expected a change when merging %s", tc.name)
			}
			if !tc.check(d) {
				t.Errorf("expected %s to be merged into receiver", tc.name)
			}
		})
	}
}

func TestMergePropertiesDefaultsFaceWhenRackPositionSet(t *testing.T) {
	d := &CaniDeviceType{}
	if !d.MergeProperties(&CaniDeviceType{RackPosition: 5}) {
		t.Fatal("expected a change when merging a rack position")
	}
	if d.RackPosition != 5 {
		t.Fatalf("expected RackPosition 5, got %d", d.RackPosition)
	}
	if d.Face != "front" {
		t.Fatalf("expected Face to default to 'front', got %q", d.Face)
	}
}

func TestMergePropertiesPreservesExplicitFace(t *testing.T) {
	d := &CaniDeviceType{}
	if !d.MergeProperties(&CaniDeviceType{RackPosition: 5, Face: "rear"}) {
		t.Fatal("expected a change when merging position and face")
	}
	if d.Face != "rear" {
		t.Fatalf("expected Face 'rear' to be preserved, got %q", d.Face)
	}
}

func TestMergePropertiesMergesProviderMetadataScalar(t *testing.T) {
	d := &CaniDeviceType{}
	other := &CaniDeviceType{
		ObjectMeta: ObjectMeta{ProviderMetadata: map[string]any{"xname": "x3000c0s1b0"}},
	}
	if !d.MergeProperties(other) {
		t.Fatal("expected a change when merging provider metadata")
	}
	if d.ProviderMetadata["xname"] != "x3000c0s1b0" {
		t.Fatalf("expected xname to be merged, got %v", d.ProviderMetadata["xname"])
	}
}

func TestMergePropertiesMergesProviderMetadataSubMap(t *testing.T) {
	d := &CaniDeviceType{
		ObjectMeta: ObjectMeta{ProviderMetadata: map[string]any{"nautobot": map[string]any{"a": "1"}}},
	}
	other := &CaniDeviceType{
		ObjectMeta: ObjectMeta{ProviderMetadata: map[string]any{
			"nautobot": map[string]any{"b": "2"},
			"csm":      map[string]any{"xname": "x1"},
		}},
	}
	if !d.MergeProperties(other) {
		t.Fatal("expected a change when merging a provider sub-map")
	}
	sub, ok := d.ProviderMetadata["nautobot"].(map[string]any)
	if !ok {
		t.Fatalf("expected nautobot sub-map, got %T", d.ProviderMetadata["nautobot"])
	}
	if sub["a"] != "1" || sub["b"] != "2" {
		t.Fatalf("expected sub-map to contain a=1 and b=2, got %v", sub)
	}
	csm, ok := d.ProviderMetadata["csm"].(map[string]any)
	if !ok || csm["xname"] != "x1" {
		t.Fatalf("expected newly allocated csm sub-map with xname=x1, got %v", d.ProviderMetadata["csm"])
	}
}

// --- InstantiateInterfaces (edge) ---

func TestInstantiateInterfacesEmptyReturnsNonNilEmpty(t *testing.T) {
	d := &CaniDeviceType{ID: uuid.New()}
	got := d.InstantiateInterfaces()
	if got == nil {
		t.Fatal("expected a non-nil empty slice, got nil")
	}
	if len(got) != 0 {
		t.Fatalf("expected 0 instances, got %d", len(got))
	}
}

func TestInstantiateInterfacesUsesExplicitRole(t *testing.T) {
	d := &CaniDeviceType{
		ID: uuid.New(),
		Interfaces: []InterfaceSpec{
			{Name: "eth0", Type: InterfacesElemTypeA10GbaseT, Role: "custom-role"},
		},
	}
	got := d.InstantiateInterfaces()
	if len(got) != 1 {
		t.Fatalf("expected 1 instance, got %d", len(got))
	}
	if got[0].Role != "custom-role" {
		t.Errorf("expected explicit role 'custom-role', got %q", got[0].Role)
	}
	if got[0].Status != string(StatusActive) {
		t.Errorf("expected status %q, got %q", StatusActive, got[0].Status)
	}
	if got[0].ID == uuid.Nil {
		t.Error("expected a freshly assigned interface ID, got uuid.Nil")
	}
}

// --- GetInterface (nil) ---

func TestGetInterfaceReturnsNilForNilReceiver(t *testing.T) {
	var d *CaniDeviceType
	if iface := d.GetInterface("eth0"); iface != nil {
		t.Fatalf("expected nil for nil receiver, got %v", iface)
	}
}

// --- GetRackID (branches) ---

func TestGetRackIDReturnsNilForNilInventory(t *testing.T) {
	d := &CaniDeviceType{Rack: uuid.New()}
	if got := d.GetRackID(nil); got != uuid.Nil {
		t.Fatalf("expected uuid.Nil for nil inventory, got %s", got)
	}
}

func TestGetRackIDFallsBackToParentRack(t *testing.T) {
	parent := uuid.New()
	inv := NewInventory()
	inv.Racks[parent] = &CaniRackType{}

	d := &CaniDeviceType{Parent: parent}
	if got := d.GetRackID(inv); got != parent {
		t.Fatalf("expected fallback to parent rack %s, got %s", parent, got)
	}
}

func TestGetRackIDReturnsNilWhenNotInRack(t *testing.T) {
	d := &CaniDeviceType{Parent: uuid.New()}
	inv := NewInventory()
	if got := d.GetRackID(inv); got != uuid.Nil {
		t.Fatalf("expected uuid.Nil when not in a rack, got %s", got)
	}
}

// --- GetUHeight (defaults) ---

func TestGetUHeightReturnsDefaultForNil(t *testing.T) {
	var d *CaniDeviceType
	if got := d.GetUHeight(); got != 1 {
		t.Fatalf("expected default of 1 for nil receiver, got %d", got)
	}
}

func TestGetUHeightReturnsDefaultForNegative(t *testing.T) {
	d := &CaniDeviceType{UHeight: -3}
	if got := d.GetUHeight(); got != 1 {
		t.Fatalf("expected default of 1 for negative height, got %d", got)
	}
}

// --- GetIsFullDepth (explicit false) ---

func TestGetIsFullDepthReturnsFalseWhenUnset(t *testing.T) {
	d := &CaniDeviceType{IsFullDepth: false}
	if d.GetIsFullDepth() {
		t.Fatal("expected GetIsFullDepth to return false when unset")
	}
}
