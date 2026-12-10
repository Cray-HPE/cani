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

// refObjectJSON renders a generic Nautobot reference object with id/name/display.
func refObjectJSON(id uuid.UUID, name string) string {
	return fmt.Sprintf(`{"id":%q,"name":%q,"display":%q}`, id.String(), name, name)
}

// locationServer routes the requests CreateLocation makes: the location-type
// lookup (which returns an existing "Section" type) and the location create.
func locationServer(locTypeID, locID uuid.UUID) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.Contains(r.URL.Path, "dcim/location-types"):
			w.WriteHeader(http.StatusOK)
			_, _ = io.WriteString(w, fmt.Sprintf(`{"count":1,"results":[%s]}`,
				refObjectJSON(locTypeID, "Section")))
		case strings.Contains(r.URL.Path, "dcim/locations"):
			w.WriteHeader(http.StatusCreated)
			_, _ = io.WriteString(w, refObjectJSON(locID, "DC1"))
		default:
			w.WriteHeader(http.StatusOK)
			_, _ = io.WriteString(w, `{}`)
		}
	}
}

// -----------------------------------------------------------------------------
// createLocationType — POST /dcim/location-types/
// -----------------------------------------------------------------------------

func TestCreateLocationType_CreatesWithDefaults(t *testing.T) {
	ltID := uuid.New()
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusCreated, refObjectJSON(ltID, "section")))
	defer cleanup()

	item, err := e.Cache.createLocationType("section", nil)
	if err != nil {
		t.Fatalf("createLocationType() error = %v", err)
	}
	if item == nil || item.ID != ltID || item.Name != "section" {
		t.Errorf("expected location type %s, got %+v", ltID, item)
	}
}

func TestCreateLocationType_ReturnsErrorOnNon201(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusBadRequest, `{"detail":"bad"}`))
	defer cleanup()

	if _, err := e.Cache.createLocationType("section", nil); err == nil {
		t.Fatal("expected an error when location-type create responds with 400")
	}
}

// -----------------------------------------------------------------------------
// CreateLocation — resolves a location type + status, then POSTs the location.
// -----------------------------------------------------------------------------

func TestCreateLocation_CreatesAndCaches(t *testing.T) {
	locTypeID := uuid.New()
	locID := uuid.New()
	e, cleanup := newExporterWithServer(t, locationServer(locTypeID, locID))
	defer cleanup()
	seedActiveStatus(t, e, contentTypeLocation)

	item, err := e.Cache.CreateLocation("DC1")
	if err != nil {
		t.Fatalf("CreateLocation() error = %v", err)
	}
	if item == nil || item.ID != locID || item.Name != "DC1" {
		t.Errorf("expected location %s, got %+v", locID, item)
	}

	e.Cache.locationsMu.RLock()
	cached, ok := e.Cache.locations["DC1"]
	e.Cache.locationsMu.RUnlock()
	if !ok || cached.ID != locID {
		t.Errorf("expected location DC1 cached, got %+v (ok=%v)", cached, ok)
	}
}

func TestCreateLocation_ReturnsErrorWhenLocationCreateFails(t *testing.T) {
	locTypeID := uuid.New()
	handler := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.Contains(r.URL.Path, "dcim/location-types") {
			w.WriteHeader(http.StatusOK)
			_, _ = io.WriteString(w, fmt.Sprintf(`{"count":1,"results":[%s]}`,
				refObjectJSON(locTypeID, "Section")))
			return
		}
		// The location POST fails.
		w.WriteHeader(http.StatusBadRequest)
		_, _ = io.WriteString(w, `{"detail":"bad"}`)
	}
	e, cleanup := newExporterWithServer(t, handler)
	defer cleanup()
	seedActiveStatus(t, e)

	if _, err := e.Cache.CreateLocation("DC1"); err == nil {
		t.Fatal("expected an error when the location create responds with 400")
	}
}

func TestCreateLocation_ReturnsErrorWhenLocationTypeUnresolvable(t *testing.T) {
	// The location-type lookup returns no match and auto-creation is disabled,
	// so the location type cannot be resolved and CreateLocation fails early.
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusOK, `{"count":0,"results":[]}`))
	defer cleanup()
	seedActiveStatus(t, e)
	e.Cache.createLocationTypes = false

	if _, err := e.Cache.CreateLocation("DC1"); err == nil {
		t.Fatal("expected an error when the location type cannot be resolved")
	}
}
