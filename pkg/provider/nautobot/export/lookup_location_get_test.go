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
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// locationCreateOnMissServer answers the requests GetLocation makes when a
// location is missing and auto-creation is enabled: the locations list GET
// (returns empty so the lookup misses), the location-type lookup (returns an
// existing "Section" type), and the locations create POST. postCalls counts
// only the create POSTs.
func locationCreateOnMissServer(locTypeID, createdLocID uuid.UUID, postCalls *int) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.Contains(r.URL.Path, "dcim/location-types"):
			w.WriteHeader(http.StatusOK)
			_, _ = io.WriteString(w, fmt.Sprintf(`{"count":1,"results":[%s]}`,
				refObjectJSON(locTypeID, "Section")))
		case strings.Contains(r.URL.Path, "dcim/locations"):
			if r.Method == http.MethodPost {
				*postCalls++
				w.WriteHeader(http.StatusCreated)
				_, _ = io.WriteString(w, refObjectJSON(createdLocID, "DC1"))
				return
			}
			w.WriteHeader(http.StatusOK)
			_, _ = io.WriteString(w, emptyListJSON)
		default:
			w.WriteHeader(http.StatusOK)
			_, _ = io.WriteString(w, emptyListJSON)
		}
	}
}

// -----------------------------------------------------------------------------
// GetLocation — caches on hit, auto-creates when enabled, errors otherwise.
// -----------------------------------------------------------------------------

func TestGetLocation_FetchesAndCachesFromAPI(t *testing.T) {
	locID := uuid.New()
	var calls int
	body := fmt.Sprintf(`{"count":1,"results":[%s]}`, refObjectJSON(locID, "DC1"))
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusOK, body))
	defer cleanup()

	item, err := e.Cache.GetLocation("DC1")
	if err != nil {
		t.Fatalf("GetLocation() error = %v", err)
	}
	if item == nil || item.ID != locID || item.Name != "DC1" {
		t.Fatalf("expected location %s, got %+v", locID, item)
	}

	e.Cache.locationsMu.RLock()
	cached, ok := e.Cache.locations["DC1"]
	e.Cache.locationsMu.RUnlock()
	if !ok || cached.ID != locID {
		t.Errorf("expected DC1 cached after lookup, got %+v (ok=%v)", cached, ok)
	}
}

func TestGetLocation_ReturnsErrorOnNon200(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusInternalServerError, `{"detail":"boom"}`))
	defer cleanup()

	if _, err := e.Cache.GetLocation("DC1"); err == nil {
		t.Fatal("expected an error when the locations list responds with 500")
	}
}

func TestGetLocation_NotFoundWithoutCreateReturnsError(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusOK, emptyListJSON))
	defer cleanup()
	// createLocations defaults to false: a missing location is an error.

	if _, err := e.Cache.GetLocation("ghost"); err == nil {
		t.Fatal("expected an error when the location is missing and creation is disabled")
	}
}

func TestGetLocation_CreatesWhenNotFoundAndCreateEnabled(t *testing.T) {
	locTypeID := uuid.New()
	createdLocID := uuid.New()
	var postCalls int
	e, cleanup := newExporterWithServer(t, locationCreateOnMissServer(locTypeID, createdLocID, &postCalls))
	defer cleanup()
	seedActiveStatus(t, e)
	e.Cache.SetCreateLocations(true)

	item, err := e.Cache.GetLocation("DC1")
	if err != nil {
		t.Fatalf("GetLocation() error = %v", err)
	}
	if item == nil || item.ID != createdLocID {
		t.Errorf("expected created location %s, got %+v", createdLocID, item)
	}
	if postCalls != 1 {
		t.Errorf("expected exactly one location create POST, got %d", postCalls)
	}
}

// -----------------------------------------------------------------------------
// LookupLocation — never creates; returns nil,nil when not found.
// -----------------------------------------------------------------------------

func TestLookupLocation_FetchesAndCachesFromAPI(t *testing.T) {
	locID := uuid.New()
	var calls int
	body := fmt.Sprintf(`{"count":1,"results":[%s]}`, refObjectJSON(locID, "Room-A"))
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusOK, body))
	defer cleanup()

	item, err := e.Cache.LookupLocation("Room-A")
	if err != nil {
		t.Fatalf("LookupLocation() error = %v", err)
	}
	if item == nil || item.ID != locID {
		t.Fatalf("expected location %s, got %+v", locID, item)
	}

	e.Cache.locationsMu.RLock()
	_, ok := e.Cache.locations["Room-A"]
	e.Cache.locationsMu.RUnlock()
	if !ok {
		t.Error("expected Room-A to be cached after lookup")
	}
}

func TestLookupLocation_ReturnsNilWhenNotFound(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusOK, emptyListJSON))
	defer cleanup()

	item, err := e.Cache.LookupLocation("ghost")
	if err != nil {
		t.Fatalf("LookupLocation() error = %v", err)
	}
	if item != nil {
		t.Errorf("expected nil item when the location is not found, got %+v", item)
	}
}

func TestLookupLocation_ReturnsErrorOnNon200(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusInternalServerError, `{"detail":"boom"}`))
	defer cleanup()

	if _, err := e.Cache.LookupLocation("Room-A"); err == nil {
		t.Fatal("expected an error when the locations list responds with 500")
	}
}
