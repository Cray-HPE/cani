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

// createdItemJSON is the canonical 201 body Nautobot returns for a freshly
// created reference object (status, role, manufacturer, rack): an id, a name,
// and the human-friendly display string the exporter dereferences.
func createdItemJSON(id uuid.UUID, name string) string {
	return fmt.Sprintf(`{"id":%q,"name":%q,"display":%q}`, id.String(), name, name)
}

// -----------------------------------------------------------------------------
// CreateStatus — single POST to /extras/statuses/.
// -----------------------------------------------------------------------------

func TestCreateStatus_CachesCreatedStatus(t *testing.T) {
	id := uuid.New()
	handler := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodPost && strings.Contains(r.URL.Path, "extras/statuses") {
			w.WriteHeader(http.StatusCreated)
			_, _ = io.WriteString(w, createdItemJSON(id, "Burned-In"))
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, `{}`)
	}
	e, cleanup := newExporterWithServer(t, handler)
	defer cleanup()

	item, err := e.Cache.CreateStatus("Burned-In", contentTypeDevice)
	if err != nil {
		t.Fatalf("CreateStatus() error = %v", err)
	}
	if item.ID != id {
		t.Errorf("status ID = %s, want %s", item.ID, id)
	}
	// The created status must be cached under its name for later lookups.
	if cached := e.Cache.statuses["Burned-In"]; cached == nil || cached.ID != id {
		t.Errorf("status was not cached under its name: %+v", cached)
	}
}

func TestCreateStatus_ReturnsErrorOnNon201(t *testing.T) {
	handler := func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = io.WriteString(w, `{"name":["already exists"]}`)
	}
	e, cleanup := newExporterWithServer(t, handler)
	defer cleanup()

	if _, err := e.Cache.CreateStatus("Burned-In", contentTypeDevice); err == nil {
		t.Fatal("expected an error when the create responds with 400")
	}
}

// -----------------------------------------------------------------------------
// CreateRole — single POST to /extras/roles/.
// -----------------------------------------------------------------------------

func TestCreateRole_CachesCreatedRole(t *testing.T) {
	id := uuid.New()
	handler := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodPost && strings.Contains(r.URL.Path, "extras/roles") {
			w.WriteHeader(http.StatusCreated)
			_, _ = io.WriteString(w, createdItemJSON(id, "Leaf"))
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, `{}`)
	}
	e, cleanup := newExporterWithServer(t, handler)
	defer cleanup()

	item, err := e.Cache.CreateRole("Leaf", contentTypeDevice)
	if err != nil {
		t.Fatalf("CreateRole() error = %v", err)
	}
	if item.ID != id {
		t.Errorf("role ID = %s, want %s", item.ID, id)
	}
	if cached := e.Cache.roles["Leaf"]; cached == nil || cached.ID != id {
		t.Errorf("role was not cached under its name: %+v", cached)
	}
}

func TestCreateRole_ReturnsErrorOnNon201(t *testing.T) {
	handler := func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = io.WriteString(w, `{}`)
	}
	e, cleanup := newExporterWithServer(t, handler)
	defer cleanup()

	if _, err := e.Cache.CreateRole("Leaf", contentTypeDevice); err == nil {
		t.Fatal("expected an error when the create responds with 500")
	}
}

// -----------------------------------------------------------------------------
// GetOrCreateManufacturer — GET to find, then POST to create on a miss.
// -----------------------------------------------------------------------------

func TestGetOrCreateManufacturer_ReturnsCachedWithoutHTTP(t *testing.T) {
	cache := NewLookupCache(nil) // nil client: any HTTP would panic
	id := uuid.New()
	cache.manufacturersMu.Lock()
	cache.manufacturers["HPE"] = &CachedItem{ID: id, Name: "HPE"}
	cache.manufacturersMu.Unlock()

	item, err := cache.GetOrCreateManufacturer("HPE")
	if err != nil {
		t.Fatalf("GetOrCreateManufacturer() error = %v", err)
	}
	if item.ID != id {
		t.Errorf("manufacturer ID = %s, want cached %s", item.ID, id)
	}
}

func TestGetOrCreateManufacturer_ReturnsExistingFromList(t *testing.T) {
	id := uuid.New()
	var posted bool
	handler := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && strings.Contains(r.URL.Path, "dcim/manufacturers"):
			w.WriteHeader(http.StatusOK)
			_, _ = fmt.Fprintf(w, `{"count":1,"results":[%s]}`, createdItemJSON(id, "HPE"))
		case r.Method == http.MethodPost && strings.Contains(r.URL.Path, "dcim/manufacturers"):
			posted = true
			w.WriteHeader(http.StatusCreated)
			_, _ = io.WriteString(w, createdItemJSON(uuid.New(), "HPE"))
		default:
			w.WriteHeader(http.StatusOK)
			_, _ = io.WriteString(w, `{}`)
		}
	}
	e, cleanup := newExporterWithServer(t, handler)
	defer cleanup()

	item, err := e.Cache.GetOrCreateManufacturer("HPE")
	if err != nil {
		t.Fatalf("GetOrCreateManufacturer() error = %v", err)
	}
	if item.ID != id {
		t.Errorf("manufacturer ID = %s, want the existing %s", item.ID, id)
	}
	if posted {
		t.Error("must not POST a create when the manufacturer already exists")
	}
}

func TestGetOrCreateManufacturer_CreatesOnMiss(t *testing.T) {
	createdID := uuid.New()
	handler := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && strings.Contains(r.URL.Path, "dcim/manufacturers"):
			w.WriteHeader(http.StatusOK)
			_, _ = io.WriteString(w, `{"count":0,"results":[]}`)
		case r.Method == http.MethodPost && strings.Contains(r.URL.Path, "dcim/manufacturers"):
			w.WriteHeader(http.StatusCreated)
			_, _ = io.WriteString(w, createdItemJSON(createdID, "Acme"))
		default:
			w.WriteHeader(http.StatusOK)
			_, _ = io.WriteString(w, `{}`)
		}
	}
	e, cleanup := newExporterWithServer(t, handler)
	defer cleanup()

	item, err := e.Cache.GetOrCreateManufacturer("Acme")
	if err != nil {
		t.Fatalf("GetOrCreateManufacturer() error = %v", err)
	}
	if item.ID != createdID {
		t.Errorf("manufacturer ID = %s, want the created %s", item.ID, createdID)
	}
}

func TestGetOrCreateManufacturer_ReturnsErrorOnListFailure(t *testing.T) {
	handler := func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = io.WriteString(w, `{}`)
	}
	e, cleanup := newExporterWithServer(t, handler)
	defer cleanup()

	if _, err := e.Cache.GetOrCreateManufacturer("Acme"); err == nil {
		t.Fatal("expected an error when the manufacturer lookup responds with 500")
	}
}

func TestGetOrCreateManufacturer_ReturnsErrorWhenCreateFails(t *testing.T) {
	handler := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && strings.Contains(r.URL.Path, "dcim/manufacturers"):
			w.WriteHeader(http.StatusOK)
			_, _ = io.WriteString(w, `{"count":0,"results":[]}`)
		default:
			w.WriteHeader(http.StatusBadRequest)
			_, _ = io.WriteString(w, `{}`)
		}
	}
	e, cleanup := newExporterWithServer(t, handler)
	defer cleanup()

	if _, err := e.Cache.GetOrCreateManufacturer("Acme"); err == nil {
		t.Fatal("expected an error when the manufacturer create responds with 400")
	}
}

// -----------------------------------------------------------------------------
// GetRackByName + resolveRackNautobotID — rack lookups have no dedicated cache.
// -----------------------------------------------------------------------------

func TestGetRackByName_ReturnsMatch(t *testing.T) {
	id := uuid.New()
	var calls int
	body := fmt.Sprintf(`{"count":1,"results":[%s]}`, createdItemJSON(id, "Rack-1"))
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusOK, body))
	defer cleanup()

	item, err := e.Cache.GetRackByName("Rack-1")
	if err != nil {
		t.Fatalf("GetRackByName() error = %v", err)
	}
	if item == nil || item.ID != id {
		t.Errorf("rack = %+v, want ID %s", item, id)
	}
}

func TestGetRackByName_ReturnsNilWithoutErrorWhenAbsent(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusOK, `{"count":0,"results":[]}`))
	defer cleanup()

	item, err := e.Cache.GetRackByName("Missing")
	if err != nil {
		t.Fatalf("GetRackByName() error = %v, want nil for an absent rack", err)
	}
	if item != nil {
		t.Errorf("expected nil item for an absent rack, got %+v", item)
	}
}

func TestGetRackByName_ReturnsErrorOnNon200(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusInternalServerError, `{}`))
	defer cleanup()

	if _, err := e.Cache.GetRackByName("Rack-1"); err == nil {
		t.Fatal("expected an error when the rack lookup responds with 500")
	}
}

func TestResolveRackNautobotID_ResolvesViaInventoryAndCache(t *testing.T) {
	rackID := uuid.New()
	nautobotRackID := uuid.New()
	var calls int
	body := fmt.Sprintf(`{"count":1,"results":[%s]}`, createdItemJSON(nautobotRackID, "Rack-1"))
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusOK, body))
	defer cleanup()

	device := &devicetypes.CaniDeviceType{Name: "node-1", Parent: rackID}
	inv := &devicetypes.Inventory{
		Racks: map[uuid.UUID]*devicetypes.CaniRackType{
			rackID: {ID: rackID, Name: "Rack-1"},
		},
	}

	got := e.resolveRackNautobotID(device, inv)
	if got != nautobotRackID {
		t.Errorf("resolveRackNautobotID = %s, want %s", got, nautobotRackID)
	}
}

func TestResolveRackNautobotID_ReturnsNilWhenDeviceHasNoParent(t *testing.T) {
	// No parent means no rack to resolve; a nil client proves no HTTP occurs.
	e := &Exporter{Cache: NewLookupCache(nil)}
	device := &devicetypes.CaniDeviceType{Name: "orphan"}

	if got := e.resolveRackNautobotID(device, &devicetypes.Inventory{}); got != uuid.Nil {
		t.Errorf("resolveRackNautobotID = %s, want uuid.Nil", got)
	}
}

func TestResolveRackNautobotID_ReturnsNilWhenRackMissingFromInventory(t *testing.T) {
	e := &Exporter{Cache: NewLookupCache(nil)}
	device := &devicetypes.CaniDeviceType{Name: "node-1", Parent: uuid.New()}

	if got := e.resolveRackNautobotID(device, &devicetypes.Inventory{}); got != uuid.Nil {
		t.Errorf("resolveRackNautobotID = %s, want uuid.Nil for an unknown rack", got)
	}
}
