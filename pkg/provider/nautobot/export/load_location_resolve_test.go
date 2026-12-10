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
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/Cray-HPE/cani/pkg/devicetypes"
	"github.com/google/uuid"
)

// ---------- findContentChild ----------

func TestFindContentChild(t *testing.T) {
	// Register location types for the test.
	devicetypes.RegisterLocationType(devicetypes.LocationTypeDefinition{
		Name:         "Building",
		Slug:         "building-test-fc",
		ContentTypes: []string{},
	})
	devicetypes.RegisterLocationType(devicetypes.LocationTypeDefinition{
		Name:         "Room",
		Slug:         "room-test-fc",
		ContentTypes: []string{"rack", "device"},
	})

	parentID := uuid.New()
	childID := uuid.New()

	inv := &devicetypes.Inventory{
		Locations: map[uuid.UUID]*devicetypes.CaniLocationType{
			parentID: {
				ID:           parentID,
				Name:         "HQ",
				LocationType: "building-test-fc",
				Children:     []uuid.UUID{childID},
			},
			childID: {
				ID:           childID,
				Name:         "Server-Room",
				LocationType: "room-test-fc",
			},
		},
	}

	parent := inv.Locations[parentID]
	got := findContentChild(parent, "rack", inv)
	if got != "Server-Room" {
		t.Errorf("expected Server-Room, got %q", got)
	}

	// Non-matching content type
	got = findContentChild(parent, "nonexistent", inv)
	if got != "" {
		t.Errorf("expected empty string for unsupported content type, got %q", got)
	}
}

// ---------- resolveContentLocation ----------

func TestResolveContentLocation(t *testing.T) {
	// Register location types.
	devicetypes.RegisterLocationType(devicetypes.LocationTypeDefinition{
		Name:         "DC",
		Slug:         "dc-test-rcl",
		ContentTypes: []string{},
	})
	devicetypes.RegisterLocationType(devicetypes.LocationTypeDefinition{
		Name:         "Section",
		Slug:         "section-test-rcl",
		ContentTypes: []string{"rack", "device"},
	})

	dcID := uuid.New()
	sectionID := uuid.New()

	inv := &devicetypes.Inventory{
		Locations: map[uuid.UUID]*devicetypes.CaniLocationType{
			dcID: {
				ID:           dcID,
				Name:         "DC-01",
				LocationType: "dc-test-rcl",
				Children:     []uuid.UUID{sectionID},
			},
			sectionID: {
				ID:           sectionID,
				Name:         "Section-A",
				LocationType: "section-test-rcl",
			},
		},
	}

	// DC itself doesn't support "rack", but its child does.
	got := resolveContentLocation(dcID, "rack", inv)
	if got != "Section-A" {
		t.Errorf("expected Section-A, got %q", got)
	}

	// nil inventory
	got = resolveContentLocation(dcID, "rack", nil)
	if got != "" {
		t.Errorf("expected empty for nil inventory, got %q", got)
	}

	// Nil UUID
	got = resolveContentLocation(uuid.Nil, "rack", inv)
	if got != "" {
		t.Errorf("expected empty for nil UUID, got %q", got)
	}

	// Location that directly supports content type.
	got = resolveContentLocation(sectionID, "rack", inv)
	if got != "Section-A" {
		t.Errorf("expected Section-A for direct support, got %q", got)
	}
}

func TestResolveContentLocationNilInventory(t *testing.T) {
	got := resolveContentLocation(uuid.New(), "device", nil)
	if got != "" {
		t.Errorf("expected empty, got %q", got)
	}
}

func TestResolveContentLocationNilID(t *testing.T) {
	inv := &devicetypes.Inventory{
		Locations: map[uuid.UUID]*devicetypes.CaniLocationType{},
	}
	got := resolveContentLocation(uuid.Nil, "device", inv)
	if got != "" {
		t.Errorf("expected empty, got %q", got)
	}
}

func TestResolveContentLocationNotFound(t *testing.T) {
	inv := &devicetypes.Inventory{
		Locations: map[uuid.UUID]*devicetypes.CaniLocationType{},
	}
	got := resolveContentLocation(uuid.New(), "device", inv)
	if got != "" {
		t.Errorf("expected empty for missing location, got %q", got)
	}
}

func TestResolveContentLocationDirect(t *testing.T) {
	// Register a type that directly supports "device"
	devicetypes.RegisterLocationType(devicetypes.LocationTypeDefinition{
		Name:         "Server Room RCL",
		Slug:         "server-room-rcl",
		ContentTypes: []string{"rack", "device"},
	})

	locID := uuid.New()
	inv := &devicetypes.Inventory{
		Locations: map[uuid.UUID]*devicetypes.CaniLocationType{
			locID: {
				ID:           locID,
				Name:         "Room-A-RCL",
				LocationType: "server-room-rcl",
			},
		},
	}

	got := resolveContentLocation(locID, "device", inv)
	if got != "Room-A-RCL" {
		t.Errorf("expected 'Room-A-RCL', got %q", got)
	}
}

func TestResolveContentLocationChildResolution(t *testing.T) {
	// Parent type doesn't support "rack", child type does
	devicetypes.RegisterLocationType(devicetypes.LocationTypeDefinition{
		Name:         "Building RCL",
		Slug:         "building-rcl",
		ContentTypes: []string{},
	})
	devicetypes.RegisterLocationType(devicetypes.LocationTypeDefinition{
		Name:         "Floor RCL",
		Slug:         "floor-rcl",
		ContentTypes: []string{"rack", "device"},
	})

	parentID := uuid.New()
	childID := uuid.New()

	inv := &devicetypes.Inventory{
		Locations: map[uuid.UUID]*devicetypes.CaniLocationType{
			parentID: {
				ID:           parentID,
				Name:         "Building-1-RCL",
				LocationType: "building-rcl",
				Children:     []uuid.UUID{childID},
			},
			childID: {
				ID:           childID,
				Name:         "Floor-2-RCL",
				LocationType: "floor-rcl",
			},
		},
	}

	got := resolveContentLocation(parentID, "rack", inv)
	if got != "Floor-2-RCL" {
		t.Errorf("expected 'Floor-2-RCL', got %q", got)
	}
}

func TestResolveContentLocationNoMatch(t *testing.T) {
	// Type that supports nothing
	devicetypes.RegisterLocationType(devicetypes.LocationTypeDefinition{
		Name:         "Campus RCL",
		Slug:         "campus-rcl",
		ContentTypes: []string{},
	})

	locID := uuid.New()
	inv := &devicetypes.Inventory{
		Locations: map[uuid.UUID]*devicetypes.CaniLocationType{
			locID: {
				ID:           locID,
				Name:         "Campus-RCL",
				LocationType: "campus-rcl",
			},
		},
	}

	got := resolveContentLocation(locID, "device", inv)
	if got != "" {
		t.Errorf("expected empty (no descendant supports device), got %q", got)
	}
}

// ---------- resolveContentLocation sibling path ----------

func TestResolveContentLocationSiblingResolution(t *testing.T) {
	devicetypes.RegisterLocationType(devicetypes.LocationTypeDefinition{
		Name:         "Sibling DC RCL",
		Slug:         "sibling-dc-rcl",
		ContentTypes: []string{},
	})
	devicetypes.RegisterLocationType(devicetypes.LocationTypeDefinition{
		Name:         "Sibling Row RCL",
		Slug:         "sibling-row-rcl",
		ContentTypes: []string{"device"},
	})

	locID := uuid.New()
	siblingID := uuid.New()
	childID := uuid.New()

	inv := &devicetypes.Inventory{
		Locations: map[uuid.UUID]*devicetypes.CaniLocationType{
			locID: {
				ID:           locID,
				Name:         "DC-Main",
				LocationType: "sibling-dc-rcl",
				Children:     []uuid.UUID{},
			},
			siblingID: {
				ID:           siblingID,
				Name:         "DC-Main",
				LocationType: "sibling-dc-rcl",
				Children:     []uuid.UUID{childID},
			},
			childID: {
				ID:           childID,
				Name:         "Row-1",
				LocationType: "sibling-row-rcl",
			},
		},
	}

	result := resolveContentLocation(locID, "device", inv)
	if result != "Row-1" {
		t.Errorf("resolveContentLocation() = %q, want Row-1", result)
	}
}

// ---------- locationFromInventory ----------

func TestLocationFromInventoryUsesRecordedLocationThatHoldsTheRack(t *testing.T) {
	// Arrange.
	campus, hall, room, annex, rackID := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	inv := devicetypes.NewInventory()
	inv.Locations[campus] = &devicetypes.CaniLocationType{ID: campus, Name: "campus", LocationType: "site-unregistered"}
	inv.Locations[hall] = &devicetypes.CaniLocationType{ID: hall, Name: "hall", LocationType: "dc", Parent: campus}
	inv.Locations[room] = &devicetypes.CaniLocationType{ID: room, Name: "room", LocationType: "site-unregistered", Parent: hall}
	inv.Locations[annex] = &devicetypes.CaniLocationType{ID: annex, Name: "annex", LocationType: "site-unregistered"}
	inv.Racks[rackID] = &devicetypes.CaniRackType{ID: rackID, Name: "rack-01", Location: room}
	mapper := NewDeviceMapper(NewLookupCache(nil), &MapperOpts{})
	mapper.SetInventory(inv)
	recorded := map[string]uuid.UUID{"at-campus": campus, "at-room": room, "at-annex": annex, "at-hall": hall}

	for name, location := range recorded {
		// Act.
		got := mapper.locationFromInventory(&devicetypes.CaniDeviceType{Name: name, Parent: rackID, Location: location})

		// Assert.
		want := "room"
		switch name {
		case "at-campus":
			want = "campus"
		case "at-hall":
			want = "hall"
		}
		if got != want {
			t.Errorf("%s: exported location = %q, want %q", name, got, want)
		}
	}
}

// ---------- createRackFromCaniRack location ----------

func TestCreateRackFromCaniRack_RefusesARackWithNoLocationThatHoldsRacks(t *testing.T) {
	// Arrange.
	devicetypes.RegisterLocationType(devicetypes.LocationTypeDefinition{
		Name:         "Device Room CRR",
		Slug:         "device-room-crr",
		ContentTypes: []string{"device"},
	})
	roomID := uuid.New()
	inv := devicetypes.NewInventory()
	inv.Locations[roomID] = &devicetypes.CaniLocationType{ID: roomID, Name: "room-crr", LocationType: "device-room-crr"}
	placements := map[string]uuid.UUID{"at a location that holds no racks": roomID, "with no location": uuid.Nil}

	for name, location := range placements {
		t.Run(name, func(t *testing.T) {
			e, cleanup := newExporterWithServer(t, func(http.ResponseWriter, *http.Request) {
				t.Error("a rack with no location that holds racks reached Nautobot")
			})
			defer cleanup()
			rack := &devicetypes.CaniRackType{Name: "flat-rack", Location: location}

			// Act.
			_, err := e.createRackFromCaniRack(context.Background(), rack, inv, nil, &LoadResult{})

			// Assert.
			if err == nil || !strings.Contains(err.Error(), "flat-rack has no location that accepts racks") {
				t.Errorf("error = %v, want one naming flat-rack and the racks it needs", err)
			}
		})
	}
}
