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
	"fmt"
	"net/http"
	"testing"

	"github.com/Cray-HPE/cani/pkg/devicetypes"
	"github.com/google/uuid"
)

// -----------------------------------------------------------------------------
// loadLocations
// -----------------------------------------------------------------------------

func TestLoadLocations_EmptyInventoryNoOp(t *testing.T) {
	e, cleanup := newExporterWithServer(t, func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected HTTP call to %s for an empty inventory", r.URL.Path)
	})
	defer cleanup()

	result := &LoadResult{}
	created, err := e.loadLocations(context.Background(), &devicetypes.Inventory{}, result)
	if err != nil {
		t.Fatalf("loadLocations() error = %v", err)
	}
	if len(created) != 0 {
		t.Errorf("expected empty mapping, got %d entries", len(created))
	}
}

func TestLoadLocations_SkipsExistingLocation(t *testing.T) {
	existingID := uuid.New()
	existingBody := fmt.Sprintf(`{"count":1,"results":[%s]}`, refObjectJSON(existingID, "DC1"))
	var locPosts int
	e, cleanup := newExporterWithServer(t, locationCreateHandler(uuid.New(), uuid.New(), http.StatusCreated, existingBody, &locPosts))
	defer cleanup()

	loc := newCaniLocation("DC1", "Section")
	inv := &devicetypes.Inventory{
		Locations: map[uuid.UUID]*devicetypes.CaniLocationType{loc.ID: loc},
	}

	result := &LoadResult{}
	created, err := e.loadLocations(context.Background(), inv, result)
	if err != nil {
		t.Fatalf("loadLocations() error = %v", err)
	}
	if created[loc.ID] != existingID {
		t.Errorf("mapping[loc] = %s, want existing %s", created[loc.ID], existingID)
	}
	if !containsName(result.LocationsSkipped, "DC1") {
		t.Errorf("LocationsSkipped = %v, want it to contain DC1", result.LocationsSkipped)
	}
	if locPosts != 0 {
		t.Errorf("expected no create POST for an existing location, got %d", locPosts)
	}
}

func TestLoadLocations_CreatesNewLocation(t *testing.T) {
	createdLocID := uuid.New()
	var locPosts int
	e, cleanup := newExporterWithServer(t, locationCreateHandler(uuid.New(), createdLocID, http.StatusCreated, emptyListJSON, &locPosts))
	defer cleanup()
	seedActiveStatus(t, e)

	loc := newCaniLocation("DC1", "Section")
	inv := &devicetypes.Inventory{
		Locations: map[uuid.UUID]*devicetypes.CaniLocationType{loc.ID: loc},
	}

	result := &LoadResult{}
	created, err := e.loadLocations(context.Background(), inv, result)
	if err != nil {
		t.Fatalf("loadLocations() error = %v", err)
	}
	if created[loc.ID] != createdLocID {
		t.Errorf("mapping[loc] = %s, want created %s", created[loc.ID], createdLocID)
	}
	if !containsName(result.LocationsCreated, "DC1") {
		t.Errorf("LocationsCreated = %v, want it to contain DC1", result.LocationsCreated)
	}
	if locPosts != 1 {
		t.Errorf("expected exactly one create POST, got %d", locPosts)
	}
}
