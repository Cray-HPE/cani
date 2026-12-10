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
	"testing"

	"github.com/google/uuid"
)

// ---------- LookupCache setters ----------

func TestLookupCacheSetters(t *testing.T) {
	cache := NewLookupCache(nil)

	ctx := context.Background()
	cache.SetContext(ctx)
	if cache.ctx != ctx {
		t.Error("SetContext did not set context")
	}

	cache.SetCreateDeviceTypes(true)
	if !cache.createDeviceTypes {
		t.Error("SetCreateDeviceTypes(true) did not take effect")
	}

	cache.SetCreateStatuses(true)
	if !cache.createStatuses {
		t.Error("SetCreateStatuses(true) did not take effect")
	}

	cache.SetCreateRoles(true)
	if !cache.createRoles {
		t.Error("SetCreateRoles(true) did not take effect")
	}

	cache.SetCreateLocations(true)
	if !cache.createLocations {
		t.Error("SetCreateLocations(true) did not take effect")
	}

	cache.SetCreateLocationTypes(true)
	if !cache.createLocationTypes {
		t.Error("SetCreateLocationTypes(true) did not take effect")
	}

	// SetCreateModuleTypes is a no-op (gated at Exporter.Options level),
	// just verify it doesn't panic.
	cache.SetCreateModuleTypes(true)
}

// ---------- SetCreateModuleTypes ----------

func TestSetCreateModuleTypes(t *testing.T) {
	cache := NewLookupCache(nil)
	// Should not panic — it's a no-op.
	cache.SetCreateModuleTypes(true)
	cache.SetCreateModuleTypes(false)
}

// ---------- GetDeviceType / GetLocation / GetStatus / GetRole cache hit ----------

func TestGetDeviceTypeCacheHit(t *testing.T) {
	cache := NewLookupCache(nil)
	dtID := uuid.New()
	cache.deviceTypesMu.Lock()
	cache.deviceTypes["cached-dt"] = &CachedItem{ID: dtID, Name: "Cached DT"}
	cache.deviceTypesMu.Unlock()

	item, err := cache.GetDeviceType("cached-dt")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if item.ID != dtID {
		t.Errorf("ID = %s, want %s", item.ID, dtID)
	}
}

func TestGetLocationCacheHit(t *testing.T) {
	cache := NewLookupCache(nil)
	locID := uuid.New()
	cache.locationsMu.Lock()
	cache.locations["cached-loc"] = &CachedItem{ID: locID, Name: "cached-loc"}
	cache.locationsMu.Unlock()

	item, err := cache.GetLocation("cached-loc")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if item.ID != locID {
		t.Errorf("ID = %s, want %s", item.ID, locID)
	}
}

func TestGetStatusCacheHit(t *testing.T) {
	cache := NewLookupCache(nil)
	statusID := uuid.New()
	cache.statusesMu.Lock()
	cache.statuses["cached-status"] = &CachedItem{ID: statusID, Name: "cached-status"}
	cache.statusesMu.Unlock()

	item, err := cache.GetStatus("cached-status")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if item.ID != statusID {
		t.Errorf("ID = %s, want %s", item.ID, statusID)
	}
}

func TestGetRoleCacheHit(t *testing.T) {
	cache := NewLookupCache(nil)
	roleID := uuid.New()
	cache.rolesMu.Lock()
	cache.roles["cached-role"] = &CachedItem{ID: roleID, Name: "cached-role"}
	cache.rolesMu.Unlock()

	item, err := cache.GetRole("cached-role")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if item.ID != roleID {
		t.Errorf("ID = %s, want %s", item.ID, roleID)
	}
}

// ---------- FindNameByID cache searches ----------

func TestFindNameByIDDeviceType(t *testing.T) {
	cache := NewLookupCache(nil)
	dtID := uuid.New()
	cache.deviceTypesMu.Lock()
	cache.deviceTypes["my-dt"] = &CachedItem{ID: dtID, Name: "My Device Type"}
	cache.deviceTypesMu.Unlock()

	got := cache.FindNameByID("deviceType", dtID)
	if got != "My Device Type" {
		t.Errorf("got %q, want 'My Device Type'", got)
	}
}

func TestFindNameByIDLocation(t *testing.T) {
	cache := NewLookupCache(nil)
	locID := uuid.New()
	cache.locationsMu.Lock()
	cache.locations["room"] = &CachedItem{ID: locID, Name: "Room-X", Display: "Room-X Display"}
	cache.locationsMu.Unlock()

	got := cache.FindNameByID("location", locID)
	if got != "Room-X" {
		t.Errorf("got %q, want 'Room-X'", got)
	}
}

func TestFindNameByIDStatus(t *testing.T) {
	cache := NewLookupCache(nil)
	statusID := uuid.New()
	cache.statusesMu.Lock()
	cache.statuses["active"] = &CachedItem{ID: statusID, Name: "Active"}
	cache.statusesMu.Unlock()

	got := cache.FindNameByID("status", statusID)
	if got != "Active" {
		t.Errorf("got %q, want 'Active'", got)
	}
}

func TestFindNameByIDRole(t *testing.T) {
	cache := NewLookupCache(nil)
	roleID := uuid.New()
	cache.rolesMu.Lock()
	cache.roles["svr"] = &CachedItem{ID: roleID, Name: "Server"}
	cache.rolesMu.Unlock()

	got := cache.FindNameByID("role", roleID)
	if got != "Server" {
		t.Errorf("got %q, want 'Server'", got)
	}
}

func TestFindNameByIDNotFound(t *testing.T) {
	cache := NewLookupCache(nil)
	got := cache.FindNameByID("deviceType", uuid.New())
	// Should return the UUID string when not found in any cache
	if got == "" {
		t.Error("expected non-empty UUID string fallback")
	}
}

// ---------- GetDeviceByName cache hit ----------

func TestGetDeviceByNameCacheHit(t *testing.T) {
	cache := NewLookupCache(nil)
	devID := uuid.New()
	cache.devicesMu.Lock()
	cache.devices["my-server"] = &CachedItem{ID: devID, Name: "my-server", Display: "My Server"}
	cache.devicesMu.Unlock()

	item, err := cache.GetDeviceByName("my-server")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if item == nil {
		t.Fatal("expected non-nil item")
	}
	if item.ID != devID {
		t.Errorf("ID = %s, want %s", item.ID, devID)
	}
}

func TestGetDeviceByNameCacheMissReturnsNilFromAPI(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusOK, emptyListJSON))
	defer cleanup()

	item, err := e.Cache.GetDeviceByName("missing-server")
	if err != nil {
		t.Fatalf("GetDeviceByName() error = %v", err)
	}
	if item != nil {
		t.Fatalf("expected nil item for missing device, got %+v", item)
	}
	if calls != 1 {
		t.Errorf("expected exactly one HTTP request for cache miss, got %d", calls)
	}
}

// ---------- LookupLocation cache hit ----------

func TestLookupLocationCacheHit(t *testing.T) {
	cache := NewLookupCache(nil)
	locID := uuid.New()
	cache.locationsMu.Lock()
	cache.locations["cached-room"] = &CachedItem{ID: locID, Name: "cached-room", Display: "Cached Room"}
	cache.locationsMu.Unlock()

	item, err := cache.LookupLocation("cached-room")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if item == nil {
		t.Fatal("expected non-nil item")
	}
	if item.ID != locID {
		t.Errorf("ID = %s, want %s", item.ID, locID)
	}
}
