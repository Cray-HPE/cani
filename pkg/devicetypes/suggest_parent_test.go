package devicetypes

import (
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestSuggestParentsDeviceToRack(t *testing.T) {
	inv := NewInventory()

	rackID := uuid.New()
	inv.Racks[rackID] = &CaniRackType{
		ID: rackID, Name: "x3000", UHeight: 42,
	}

	orphan := OrphanItem{
		ID:   uuid.New(),
		Name: "x3000c0s1b0",
		Kind: "device",
	}

	suggestions := SuggestParents(inv, orphan, 5, nil)
	if len(suggestions) == 0 {
		t.Fatal("expected at least one suggestion")
	}
	if suggestions[0].ID != rackID {
		t.Errorf("expected rack %s as top suggestion, got %s", rackID, suggestions[0].ID)
	}
	if suggestions[0].Kind != "rack" {
		t.Errorf("expected Kind 'rack', got %q", suggestions[0].Kind)
	}
}

func TestSuggestParentsDevicesOnlySuggestRacks(t *testing.T) {
	inv := NewInventory()

	rackID := uuid.New()
	inv.Racks[rackID] = &CaniRackType{
		ID: rackID, Name: "rack1", UHeight: 42,
	}

	// Chassis device exists but must NOT appear as a suggestion.
	chassisID := uuid.New()
	inv.Devices[chassisID] = &CaniDeviceType{
		ID:     chassisID,
		Name:   "chassis1",
		Type:   "Chassis",
		Parent: rackID,
		Rack:   rackID,
	}

	orphan := OrphanItem{
		ID:         uuid.New(),
		Name:       "blade1",
		Kind:       "device",
		DeviceType: "blade",
	}

	suggestions := SuggestParents(inv, orphan, 10, nil)
	for _, s := range suggestions {
		if s.Kind == "device" {
			t.Errorf("device %q should not be suggested as parent for a device", s.Name)
		}
	}
	if len(suggestions) != 1 {
		t.Fatalf("expected 1 suggestion (the rack), got %d", len(suggestions))
	}
	if suggestions[0].ID != rackID {
		t.Errorf("expected rack %s, got %s", rackID, suggestions[0].ID)
	}
}

func TestSuggestParentsRackToLocation(t *testing.T) {
	inv := NewInventory()

	locID := uuid.New()
	inv.Locations[locID] = &CaniLocationType{
		ID: locID, Name: "datacenter1", LocationType: "site",
	}

	orphan := OrphanItem{
		ID:   uuid.New(),
		Name: "rack-orphan",
		Kind: "rack",
	}

	suggestions := SuggestParents(inv, orphan, 5, nil)
	if len(suggestions) != 1 {
		t.Fatalf("expected 1 suggestion, got %d", len(suggestions))
	}
	if suggestions[0].ID != locID {
		t.Errorf("expected location %s, got %s", locID, suggestions[0].ID)
	}
	if suggestions[0].Kind != "location" {
		t.Errorf("expected Kind 'location', got %q", suggestions[0].Kind)
	}
}

func TestSuggestParentsNilInventory(t *testing.T) {
	suggestions := SuggestParents(nil, OrphanItem{Kind: "device"}, 5, nil)
	if len(suggestions) != 0 {
		t.Errorf("expected 0 suggestions for nil inventory, got %d", len(suggestions))
	}
}

func TestNameSimilarity(t *testing.T) {
	tests := []struct {
		a, b string
		min  int
	}{
		{"x3000c0s1b0", "x3000", 5},
		{"blade1", "blade2", 5},
		{"unrelated", "different", 0},
		{"", "something", 0},
	}
	for _, tt := range tests {
		score := nameSimilarity(tt.a, tt.b)
		if score < tt.min {
			t.Errorf("nameSimilarity(%q, %q) = %d, want >= %d", tt.a, tt.b, score, tt.min)
		}
	}
}

func TestSearchParentCandidates(t *testing.T) {
	inv := NewInventory()

	rackID := uuid.New()
	inv.Racks[rackID] = &CaniRackType{ID: rackID, Name: "alpha-rack"}

	locID := uuid.New()
	inv.Locations[locID] = &CaniLocationType{
		ID: locID, Name: "alpha-site", LocationType: "site",
	}

	// Chassis device exists but must NOT appear in device search.
	chassisID := uuid.New()
	inv.Devices[chassisID] = &CaniDeviceType{
		ID: chassisID, Name: "alpha-chassis", Type: "Chassis",
	}

	// Search for device parents (racks only).
	results := SearchParentCandidates(inv, "alpha", "device", 10)
	if len(results) != 1 {
		t.Fatalf("expected 1 rack result, got %d", len(results))
	}
	if results[0].Name != "alpha-rack" {
		t.Errorf("expected 'alpha-rack', got %q", results[0].Name)
	}
	for _, r := range results {
		if r.Kind == "device" {
			t.Errorf("device %q should not appear in search for device parents", r.Name)
		}
	}

	// Search for rack parents (locations only).
	results = SearchParentCandidates(inv, "alpha", "rack", 10)
	if len(results) != 1 {
		t.Fatalf("expected 1 location result, got %d", len(results))
	}
	if results[0].Name != "alpha-site" {
		t.Errorf("expected 'alpha-site', got %q", results[0].Name)
	}
}

func TestProviderPrefixScore(t *testing.T) {
	xname := []string{"xname"}
	csm := func(value string) map[string]any { return map[string]any{"csm": map[string]any{"xname": value}} }
	node, cabinet := csm("x3000c0s1b0"), csm("x3000c0")

	cases := map[string]struct {
		orphan, candidate map[string]any
		keys              []string
		want              int
	}{
		"declared key with a shared prefix":      {node, cabinet, xname, 30},
		"no key declared":                        {node, cabinet, nil, 0},
		"nil metadata":                           {nil, cabinet, xname, 0},
		"no shared prefix":                       {csm("aaa111"), csm("zzz999"), xname, 0},
		"same key in another provider's bucket":  {node, map[string]any{"redfish": map[string]any{"xname": "x3000c0"}}, xname, 0},
		"values outside any bucket are not read": {map[string]any{"xname": "x3000c0s1b0"}, map[string]any{"xname": "x3000c0"}, xname, 0},
	}
	for name, tc := range cases {
		if got := providerPrefixScore(tc.orphan, tc.candidate, tc.keys); got != tc.want {
			t.Errorf("%s: providerPrefixScore = %d, want %d", name, got, tc.want)
		}
	}
}

func TestClampScore(t *testing.T) {
	cases := map[int]int{150: 100, -5: 0, 50: 50, 0: 0, 100: 100}
	for in, want := range cases {
		if got := clampScore(in); got != want {
			t.Errorf("clampScore(%d) = %d, want %d", in, got, want)
		}
	}
}

func TestMetaString(t *testing.T) {
	m := map[string]any{"s": "hello", "n": 42}
	if got := metaString(m, "s"); got != "hello" {
		t.Errorf("metaString string = %q, want hello", got)
	}
	if got := metaString(m, "n"); got != "42" {
		t.Errorf("metaString int = %q, want 42", got)
	}
	if got := metaString(m, "missing"); got != "" {
		t.Errorf("metaString missing = %q, want empty", got)
	}
}

func TestRackDetail(t *testing.T) {
	inv := NewInventory()
	locID := uuid.New()
	inv.Locations[locID] = &CaniLocationType{ID: locID, Name: "dc1"}

	rack := &CaniRackType{Model: "RackModel", UHeight: 42, Devices: []uuid.UUID{uuid.New()}, Location: locID}
	d := rackDetail(inv, rack)
	for _, want := range []string{"RackModel", "42U", "1/42 occupied", "location: dc1"} {
		if !strings.Contains(d, want) {
			t.Errorf("rackDetail = %q, missing %q", d, want)
		}
	}

	typed := rackDetail(inv, &CaniRackType{Type: "standard-rack"})
	if !strings.Contains(typed, "standard-rack") {
		t.Errorf("rackDetail (type only) = %q, want it to contain the Type", typed)
	}

	unresolved := rackDetail(inv, &CaniRackType{Model: "M", Location: uuid.New()})
	if strings.Contains(unresolved, "location:") {
		t.Errorf("rackDetail with unresolved location should omit location, got %q", unresolved)
	}
}

func TestLocationDetail(t *testing.T) {
	loc := &CaniLocationType{
		LocationType: "site",
		Racks:        []uuid.UUID{uuid.New()},
		Facility:     "fac-1",
		Description:  "primary site",
	}
	d := locationDetail(loc)
	for _, want := range []string{"site", "1 racks", "fac-1", "primary site"} {
		if !strings.Contains(d, want) {
			t.Errorf("locationDetail = %q, missing %q", d, want)
		}
	}

	if got := locationDetail(&CaniLocationType{}); got != "" {
		t.Errorf("empty locationDetail = %q, want empty", got)
	}
}

func TestScoreRackToLocation(t *testing.T) {
	orphan := OrphanItem{Name: "datacenter-rack", Kind: "rack"}

	loc := &CaniLocationType{Name: "datacenter1", Racks: []uuid.UUID{uuid.New()}}
	score, reasons := scoreRackToLocation(orphan, loc)
	if score <= 0 {
		t.Errorf("expected positive score, got %d", score)
	}
	joined := joinReasons(reasons)
	if !strings.Contains(joined, "name similarity") || !strings.Contains(joined, "existing racks") {
		t.Errorf("reasons = %q, want both name-similarity and existing-racks", joined)
	}

	zero, zeroReasons := scoreRackToLocation(OrphanItem{Name: "zzz"}, &CaniLocationType{Name: "aaa"})
	if zero != 0 || len(zeroReasons) != 0 {
		t.Errorf("unrelated pair = (%d, %v), want (0, [])", zero, zeroReasons)
	}
}

func TestSuggestDeviceParentsMinScoreAndNilSkip(t *testing.T) {
	inv := NewInventory()
	inv.Racks[uuid.New()] = nil
	realID := uuid.New()
	inv.Racks[realID] = &CaniRackType{ID: realID, Name: "zzz-no-match"}

	out := suggestDeviceParents(inv, OrphanItem{Name: "aaa-orphan", Kind: "device"}, nil)
	if len(out) != 1 {
		t.Fatalf("expected 1 suggestion (nil skipped), got %d", len(out))
	}
	if out[0].Score != 1 {
		t.Errorf("min-score rack = %d, want clamped floor 1", out[0].Score)
	}
}
