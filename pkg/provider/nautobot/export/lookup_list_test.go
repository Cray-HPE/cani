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
	"net/http"
	"testing"

	"github.com/google/uuid"
)

// -----------------------------------------------------------------------------
// LookupCache.List* helpers — each performs a single GET, populates its cache,
// and short-circuits on subsequent calls. These tests cover the three branches
// every List* method shares: cached short-circuit, HTTP success, HTTP error.
// -----------------------------------------------------------------------------

// jsonHandler returns a handler that always replies with the given status code
// and JSON body, recording how many times it was invoked.
func jsonHandler(calls *int, status int, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		*calls++
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}
}

func TestListLocations_ReturnsCachedItemsWithoutHTTP(t *testing.T) {
	cache := NewLookupCache(nil) // nil client: any HTTP call would panic
	id := uuid.New()
	cache.locationsMu.Lock()
	cache.locations["Site-A"] = &CachedItem{ID: id, Name: "Site-A"}
	cache.locationsLoaded = true
	cache.locationsMu.Unlock()

	items, err := cache.ListLocations()
	if err != nil {
		t.Fatalf("ListLocations() error = %v", err)
	}
	if len(items) != 1 || items[0].ID != id {
		t.Errorf("expected the single cached location %s, got %+v", id, items)
	}
}

func TestListLocations_FetchesAndCachesOnFirstCall(t *testing.T) {
	id := uuid.New()
	var calls int
	body := `{"count":1,"results":[{"id":"` + id.String() + `","name":"Site-A","display":"Site-A"}]}`
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusOK, body))
	defer cleanup()

	items, err := e.Cache.ListLocations()
	if err != nil {
		t.Fatalf("ListLocations() error = %v", err)
	}
	if len(items) != 1 || items[0].Name != "Site-A" {
		t.Fatalf("expected one location named Site-A, got %+v", items)
	}

	// A second call must be served from cache, issuing no further HTTP request.
	if _, err := e.Cache.ListLocations(); err != nil {
		t.Fatalf("second ListLocations() error = %v", err)
	}
	if calls != 1 {
		t.Errorf("expected exactly 1 HTTP call, got %d", calls)
	}
}

func TestListLocations_ReturnsErrorOnNon200(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusInternalServerError, `{}`))
	defer cleanup()

	if _, err := e.Cache.ListLocations(); err == nil {
		t.Fatal("expected an error when the API responds with 500")
	}
}

func TestListStatuses_FetchesAndCaches(t *testing.T) {
	id := uuid.New()
	var calls int
	body := `{"count":1,"results":[{"id":"` + id.String() + `","name":"Active","display":"Active"}]}`
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusOK, body))
	defer cleanup()

	items, err := e.Cache.ListStatuses()
	if err != nil {
		t.Fatalf("ListStatuses() error = %v", err)
	}
	if len(items) != 1 || items[0].Name != "Active" {
		t.Errorf("expected one status named Active, got %+v", items)
	}
}

func TestListStatuses_ReturnsErrorOnNon200(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusBadGateway, `{}`))
	defer cleanup()

	if _, err := e.Cache.ListStatuses(); err == nil {
		t.Fatal("expected an error when the API responds with 502")
	}
}

func TestListStatuses_ReturnsCachedItemsWithoutHTTP(t *testing.T) {
	cache := NewLookupCache(nil)
	id := uuid.New()
	cache.statusesMu.Lock()
	cache.statuses["Active"] = &CachedItem{ID: id, Name: "Active"}
	cache.statusesLoaded = true
	cache.statusesMu.Unlock()

	items, err := cache.ListStatuses()
	if err != nil {
		t.Fatalf("ListStatuses() error = %v", err)
	}
	if len(items) != 1 || items[0].ID != id {
		t.Errorf("expected the single cached status %s, got %+v", id, items)
	}
}

func TestListRoles_FetchesAndCaches(t *testing.T) {
	id := uuid.New()
	var calls int
	body := `{"count":1,"results":[{"id":"` + id.String() + `","name":"Compute","display":"Compute"}]}`
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusOK, body))
	defer cleanup()

	items, err := e.Cache.ListRoles()
	if err != nil {
		t.Fatalf("ListRoles() error = %v", err)
	}
	if len(items) != 1 || items[0].Name != "Compute" {
		t.Errorf("expected one role named Compute, got %+v", items)
	}
}

func TestListRoles_ReturnsCachedItemsWithoutHTTP(t *testing.T) {
	cache := NewLookupCache(nil)
	id := uuid.New()
	cache.rolesMu.Lock()
	cache.roles["Compute"] = &CachedItem{ID: id, Name: "Compute"}
	cache.rolesLoaded = true
	cache.rolesMu.Unlock()

	items, err := cache.ListRoles()
	if err != nil {
		t.Fatalf("ListRoles() error = %v", err)
	}
	if len(items) != 1 || items[0].ID != id {
		t.Errorf("expected the single cached role %s, got %+v", id, items)
	}
}

func TestListDeviceTypes_FetchesAndCachesByModel(t *testing.T) {
	id := uuid.New()
	var calls int
	body := `{"count":1,"results":[{"id":"` + id.String() + `","model":"DL380","display":"DL380"}]}`
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusOK, body))
	defer cleanup()

	items, err := e.Cache.ListDeviceTypes()
	if err != nil {
		t.Fatalf("ListDeviceTypes() error = %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected one device type, got %d", len(items))
	}
	// The model is used as both the cache key and the item's Name/Slug.
	if items[0].Name != "DL380" || items[0].Slug != "DL380" {
		t.Errorf("device type Name/Slug = %q/%q, want DL380/DL380", items[0].Name, items[0].Slug)
	}
}

func TestListDeviceTypes_ReturnsErrorOnNon200(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusForbidden, `{}`))
	defer cleanup()

	if _, err := e.Cache.ListDeviceTypes(); err == nil {
		t.Fatal("expected an error when the API responds with 403")
	}
}

func TestListDeviceTypes_ReturnsCachedItemsWithoutHTTP(t *testing.T) {
	cache := NewLookupCache(nil)
	id := uuid.New()
	cache.deviceTypesMu.Lock()
	cache.deviceTypes["DL380"] = &CachedItem{ID: id, Name: "DL380", Slug: "DL380"}
	cache.deviceTypesLoaded = true
	cache.deviceTypesMu.Unlock()

	items, err := cache.ListDeviceTypes()
	if err != nil {
		t.Fatalf("ListDeviceTypes() error = %v", err)
	}
	if len(items) != 1 || items[0].ID != id {
		t.Errorf("expected the single cached device type %s, got %+v", id, items)
	}
}

// -----------------------------------------------------------------------------
// GetAllDevicesByName — unlike GetDeviceByName, returns every match uncached.
// -----------------------------------------------------------------------------

func TestGetAllDevicesByName_ReturnsEveryMatch(t *testing.T) {
	id1, id2 := uuid.New(), uuid.New()
	var calls int
	body := `{"count":2,"results":[` +
		`{"id":"` + id1.String() + `","name":"dup","display":"dup #1"},` +
		`{"id":"` + id2.String() + `","name":"dup","display":"dup #2"}]}`
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusOK, body))
	defer cleanup()

	items, err := e.Cache.GetAllDevicesByName("dup")
	if err != nil {
		t.Fatalf("GetAllDevicesByName() error = %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 matching devices, got %d", len(items))
	}
	if items[0].ID != id1 || items[0].Name != "dup" || items[0].Display != "dup #1" {
		t.Errorf("items[0] = %+v, want id=%s name=dup display='dup #1'", items[0], id1)
	}
	if items[1].ID != id2 || items[1].Name != "dup" || items[1].Display != "dup #2" {
		t.Errorf("items[1] = %+v, want id=%s name=dup display='dup #2'", items[1], id2)
	}
	if calls != 1 {
		t.Errorf("expected exactly one device-list request, got %d", calls)
	}
}

func TestGetAllDevicesByName_ReturnsErrorOnNon200(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusInternalServerError, `{}`))
	defer cleanup()

	if _, err := e.Cache.GetAllDevicesByName("anything"); err == nil {
		t.Fatal("expected an error when the API responds with 500")
	}
}
