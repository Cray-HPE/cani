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
package export

import (
	"testing"

	"github.com/Cray-HPE/cani/pkg/devicetypes"
	"github.com/google/uuid"
)

// ---------- Exporter resolveLocationName ----------

func TestResolveLocationName(t *testing.T) {
	exporter := &Exporter{}

	locID := uuid.New()
	inv := &devicetypes.Inventory{
		Locations: map[uuid.UUID]*devicetypes.CaniLocationType{
			locID: {Name: "Building-A"},
		},
	}

	name, err := exporter.resolveLocationName(locID, inv)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if name != "Building-A" {
		t.Errorf("expected Building-A, got %s", name)
	}
}

func TestResolveLocationNameNotFound(t *testing.T) {
	exporter := &Exporter{}

	inv := &devicetypes.Inventory{
		Locations: map[uuid.UUID]*devicetypes.CaniLocationType{},
	}

	_, err := exporter.resolveLocationName(uuid.New(), inv)
	if err == nil {
		t.Fatal("expected error for missing location")
	}
}

// ---------- locationTypeSupports ----------

func TestLocationTypeSupports(t *testing.T) {
	// Register a test location type.
	devicetypes.RegisterLocationType(devicetypes.LocationTypeDefinition{
		Name:         "Test Room",
		Slug:         "test-room-export",
		ContentTypes: []string{"rack", "device"},
	})

	if !locationTypeSupports("test-room-export", "rack") {
		t.Error("expected test-room-export to support rack")
	}
	if !locationTypeSupports("test-room-export", "device") {
		t.Error("expected test-room-export to support device")
	}
	if locationTypeSupports("test-room-export", "module") {
		t.Error("expected test-room-export to NOT support module")
	}
	if !locationTypeSupports("nonexistent-slug", "rack") {
		t.Error("expected a slug the library does not define to be trusted")
	}
}

// ---------- toNautobotContentTypes ----------

func TestToNautobotContentTypes(t *testing.T) {
	tests := []struct {
		name   string
		input  []string
		expect []string
	}{
		{"device", []string{"device"}, []string{"dcim.device"}},
		{"rack", []string{"rack"}, []string{"dcim.rack"}},
		{"module", []string{"module"}, []string{"dcim.module"}},
		{"unknown passthrough", []string{"ipam.prefix"}, []string{"ipam.prefix"}},
		{"mixed", []string{"device", "rack", "foo"}, []string{"dcim.device", "dcim.rack", "foo"}},
		{"empty", []string{}, []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := toNautobotContentTypes(tt.input)
			if len(got) != len(tt.expect) {
				t.Fatalf("len = %d, want %d", len(got), len(tt.expect))
			}
			for i := range got {
				if got[i] != tt.expect[i] {
					t.Errorf("[%d] = %q, want %q", i, got[i], tt.expect[i])
				}
			}
		})
	}
}

// ---------- parentDef ----------

func TestParentDefFound(t *testing.T) {
	devicetypes.RegisterLocationType(devicetypes.LocationTypeDefinition{
		Name:         "Parent Test Type",
		Slug:         "parent-test-type",
		ContentTypes: []string{"rack"},
	})

	got := parentDef("parent-test-type")
	if got == nil {
		t.Fatal("expected non-nil definition")
	}
	if got.Slug != "parent-test-type" {
		t.Errorf("slug = %q", got.Slug)
	}
}

func TestParentDefNotFound(t *testing.T) {
	got := parentDef("nonexistent-slug-xyz")
	if got != nil {
		t.Errorf("expected nil for unknown slug, got %+v", got)
	}
}

// ---------- resolveLocationName (Exporter method in load_vlans.go) ----------

func TestResolveLocationNameFromExporter(t *testing.T) {
	e := &Exporter{Options: &ExporterOpts{}}

	locID := uuid.New()
	inv := &devicetypes.Inventory{
		Locations: map[uuid.UUID]*devicetypes.CaniLocationType{
			locID: {ID: locID, Name: "Floor-42"},
		},
	}

	name, err := e.resolveLocationName(locID, inv)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if name != "Floor-42" {
		t.Errorf("got %q, want 'Floor-42'", name)
	}
}

func TestResolveLocationNameFromExporterNotFound(t *testing.T) {
	e := &Exporter{Options: &ExporterOpts{}}
	inv := &devicetypes.Inventory{
		Locations: map[uuid.UUID]*devicetypes.CaniLocationType{},
	}

	_, err := e.resolveLocationName(uuid.New(), inv)
	if err == nil {
		t.Fatal("expected error for unknown location ID")
	}
}

// ---------- topologicalSortLocations additional cases ----------

func TestTopologicalSortLocationsEmpty(t *testing.T) {
	locs := map[uuid.UUID]*devicetypes.CaniLocationType{}
	sorted := topologicalSortLocations(locs)
	if len(sorted) != 0 {
		t.Errorf("expected 0, got %d", len(sorted))
	}
}

func TestTopologicalSortLocationsSingleRoot(t *testing.T) {
	id := uuid.New()
	locs := map[uuid.UUID]*devicetypes.CaniLocationType{
		id: {ID: id, Name: "Root", Parent: uuid.Nil},
	}
	sorted := topologicalSortLocations(locs)
	if len(sorted) != 1 {
		t.Fatalf("expected 1, got %d", len(sorted))
	}
	if sorted[0].Name != "Root" {
		t.Errorf("Name = %q, want 'Root'", sorted[0].Name)
	}
}

func TestTopologicalSortLocationsParentBeforeChild(t *testing.T) {
	parentID := uuid.New()
	childID := uuid.New()
	locs := map[uuid.UUID]*devicetypes.CaniLocationType{
		childID:  {ID: childID, Name: "Child", Parent: parentID},
		parentID: {ID: parentID, Name: "Parent", Parent: uuid.Nil},
	}
	sorted := topologicalSortLocations(locs)
	if len(sorted) != 2 {
		t.Fatalf("expected 2, got %d", len(sorted))
	}
	if sorted[0].Name != "Parent" {
		t.Errorf("expected Parent first, got %q", sorted[0].Name)
	}
	if sorted[1].Name != "Child" {
		t.Errorf("expected Child second, got %q", sorted[1].Name)
	}
}
