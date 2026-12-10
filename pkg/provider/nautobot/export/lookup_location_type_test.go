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

	"github.com/Cray-HPE/cani/pkg/devicetypes"
	"github.com/google/uuid"
)

// -----------------------------------------------------------------------------
// createLocationType — the def != nil branch (Nestable / Description /
// ContentTypes / Parent) is only reachable when a definition is supplied.
// -----------------------------------------------------------------------------

func TestCreateLocationType_CreatesWithDefinition(t *testing.T) {
	parentID, createdID := uuid.New(), uuid.New()
	var postCalls int
	// The parent lookup (GET) resolves to an existing type; the create (POST)
	// returns the new location type.
	handler := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.Contains(r.URL.Path, "dcim/location-types") {
			if r.Method == http.MethodPost {
				postCalls++
				w.WriteHeader(http.StatusCreated)
				_, _ = io.WriteString(w, refObjectJSON(createdID, "Section"))
				return
			}
			w.WriteHeader(http.StatusOK)
			_, _ = io.WriteString(w, fmt.Sprintf(`{"count":1,"results":[%s]}`,
				refObjectJSON(parentID, "Building")))
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, emptyListJSON)
	}
	e, cleanup := newExporterWithServer(t, handler)
	defer cleanup()

	def := &devicetypes.LocationTypeDefinition{
		Name:         "Section",
		Slug:         "section",
		Description:  "a section",
		Nestable:     true,
		ContentTypes: []string{"device", "rack", "module"},
		Parent:       "building",
	}

	item, err := e.Cache.createLocationType("Section", def)
	if err != nil {
		t.Fatalf("createLocationType() error = %v", err)
	}
	if item == nil || item.ID != createdID {
		t.Errorf("expected created location type %s, got %+v", createdID, item)
	}
	if postCalls != 1 {
		t.Errorf("expected exactly one location-type create POST, got %d", postCalls)
	}
}

func TestCreateLocationType_ContinuesWhenParentUnresolvable(t *testing.T) {
	createdID := uuid.New()
	var postCalls int
	// The parent lookup (GET) returns nothing and auto-creation is disabled, so
	// the parent cannot be resolved. createLocationType must still create the
	// type, simply omitting the parent reference.
	handler := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.Contains(r.URL.Path, "dcim/location-types") && r.Method == http.MethodPost {
			postCalls++
			w.WriteHeader(http.StatusCreated)
			_, _ = io.WriteString(w, refObjectJSON(createdID, "Section"))
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, emptyListJSON)
	}
	e, cleanup := newExporterWithServer(t, handler)
	defer cleanup()
	e.Cache.createLocationTypes = false

	def := &devicetypes.LocationTypeDefinition{
		Name:     "Section",
		Slug:     "section",
		Nestable: false,
		Parent:   "ghost-parent",
	}

	item, err := e.Cache.createLocationType("Section", def)
	if err != nil {
		t.Fatalf("createLocationType() error = %v", err)
	}
	if item == nil || item.ID != createdID {
		t.Errorf("expected created location type %s, got %+v", createdID, item)
	}
	if postCalls != 1 {
		t.Errorf("expected exactly one location-type create POST, got %d", postCalls)
	}
}
