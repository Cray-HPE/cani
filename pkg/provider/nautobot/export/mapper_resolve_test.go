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

// ---------- resolveDeviceType (cache hit) ----------

func TestResolveDeviceTypeCacheHit(t *testing.T) {
	cache := NewLookupCache(nil)
	dtID := uuid.New()
	cache.deviceTypesMu.Lock()
	cache.deviceTypes["dl360"] = &CachedItem{ID: dtID, Name: "DL360"}
	cache.deviceTypesMu.Unlock()

	mapper := NewDeviceMapper(cache, &MapperOpts{})
	dev := &devicetypes.CaniDeviceType{Slug: "dl360"}

	item, err := mapper.resolveDeviceType(dev)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if item.ID != dtID {
		t.Errorf("expected ID %s, got %s", dtID, item.ID)
	}
}

func TestResolveDeviceTypeNoSlug(t *testing.T) {
	cache := NewLookupCache(nil)
	mapper := NewDeviceMapper(cache, &MapperOpts{Strict: false})
	dev := &devicetypes.CaniDeviceType{Slug: "", Model: ""}

	_, err := mapper.resolveDeviceType(dev)
	if err == nil {
		t.Error("expected error for empty slug/model")
	}
}

func TestResolveDeviceTypeFallbackModel(t *testing.T) {
	cache := NewLookupCache(nil)
	dtID := uuid.New()
	cache.deviceTypesMu.Lock()
	cache.deviceTypes["DL380"] = &CachedItem{ID: dtID, Name: "DL380"}
	cache.deviceTypesMu.Unlock()

	mapper := NewDeviceMapper(cache, &MapperOpts{})
	dev := &devicetypes.CaniDeviceType{Slug: "", Model: "DL380"}

	item, err := mapper.resolveDeviceType(dev)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if item.ID != dtID {
		t.Errorf("expected ID %s, got %s", dtID, item.ID)
	}
}

// ---------- resolveStatus (cache hit) ----------

func TestResolveStatusCacheHit(t *testing.T) {
	cache := NewLookupCache(nil)
	statusID := uuid.New()
	cache.statusesMu.Lock()
	cache.statuses["Active"] = &CachedItem{ID: statusID, Name: "Active", ContentTypes: []string{contentTypeDevice}}
	cache.statusesMu.Unlock()

	mapper := NewDeviceMapper(cache, &MapperOpts{DefaultStatus: "Active"})
	dev := &devicetypes.CaniDeviceType{}

	item, err := mapper.resolveStatus(dev, contentTypeDevice)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if item.ID != statusID {
		t.Errorf("expected ID %s, got %s", statusID, item.ID)
	}
}

func TestResolveStatusExplicit(t *testing.T) {
	cache := NewLookupCache(nil)
	statusID := uuid.New()
	cache.statusesMu.Lock()
	cache.statuses["Planned"] = &CachedItem{ID: statusID, Name: "Planned", ContentTypes: []string{contentTypeDevice}}
	cache.statusesMu.Unlock()

	mapper := NewDeviceMapper(cache, &MapperOpts{DefaultStatus: "Active"})
	dev := &devicetypes.CaniDeviceType{ObjectMeta: devicetypes.ObjectMeta{Status: "Planned"}}

	item, err := mapper.resolveStatus(dev, contentTypeDevice)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if item.ID != statusID {
		t.Errorf("expected ID %s, got %s", statusID, item.ID)
	}
}

// ---------- resolveRole (cache hit) ----------

func TestResolveRoleCacheHit(t *testing.T) {
	cache := NewLookupCache(nil)
	roleID := uuid.New()
	cache.rolesMu.Lock()
	cache.roles["Server"] = &CachedItem{ID: roleID, Name: "Server", ContentTypes: []string{contentTypeDevice}}
	cache.rolesMu.Unlock()

	mapper := NewDeviceMapper(cache, &MapperOpts{DefaultRole: "Server"})
	dev := &devicetypes.CaniDeviceType{}

	item, err := mapper.resolveRole(dev)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if item.ID != roleID {
		t.Errorf("expected ID %s, got %s", roleID, item.ID)
	}
}

func TestResolveRoleExplicit(t *testing.T) {
	cache := NewLookupCache(nil)
	roleID := uuid.New()
	cache.rolesMu.Lock()
	cache.roles["Compute"] = &CachedItem{ID: roleID, Name: "Compute", ContentTypes: []string{contentTypeDevice}}
	cache.rolesMu.Unlock()

	mapper := NewDeviceMapper(cache, &MapperOpts{DefaultRole: "Server"})
	dev := &devicetypes.CaniDeviceType{ObjectMeta: devicetypes.ObjectMeta{Role: "Compute"}}

	item, err := mapper.resolveRole(dev)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if item.ID != roleID {
		t.Errorf("expected ID %s, got %s", roleID, item.ID)
	}
}

func TestResolveRoleIgnoresProviderMetadata(t *testing.T) {
	cache := NewLookupCache(nil)
	roleID := uuid.New()
	cache.rolesMu.Lock()
	cache.roles["Gateway"] = &CachedItem{ID: uuid.New(), Name: "Gateway", ContentTypes: []string{contentTypeDevice}}
	cache.roles["Compute"] = &CachedItem{ID: roleID, Name: "Compute", ContentTypes: []string{contentTypeDevice}}
	cache.rolesMu.Unlock()

	mapper := NewDeviceMapper(cache, &MapperOpts{DefaultRole: "Compute"})
	named := map[string]any{"role": "Gateway"}
	dev := &devicetypes.CaniDeviceType{
		ObjectMeta: devicetypes.ObjectMeta{ProviderMetadata: map[string]any{"role": "Gateway", "csm": named, "nautobot": named}},
	}

	item, err := mapper.resolveRole(dev)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if item.ID != roleID {
		t.Errorf("expected the default role %s, got %s (%s)", roleID, item.ID, item.Name)
	}
}

// ---------- resolveLocation (cache hit) ----------

func TestResolveLocationDefault(t *testing.T) {
	cache := NewLookupCache(nil)
	locID := uuid.New()
	cache.locationsMu.Lock()
	cache.locations["Site-A"] = &CachedItem{ID: locID, Name: "Site-A"}
	cache.locationsMu.Unlock()

	mapper := NewDeviceMapper(cache, &MapperOpts{DefaultLocation: "Site-A"})
	dev := &devicetypes.CaniDeviceType{}

	item, err := mapper.resolveLocation(dev)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if item.ID != locID {
		t.Errorf("expected ID %s, got %s", locID, item.ID)
	}
}

func TestResolveLocationIgnoresProviderMetadata(t *testing.T) {
	cache := NewLookupCache(nil)
	locID := uuid.New()
	cache.locationsMu.Lock()
	cache.locations["Room-B"] = &CachedItem{ID: uuid.New(), Name: "Room-B"}
	cache.locations["Site-A"] = &CachedItem{ID: locID, Name: "Site-A"}
	cache.locationsMu.Unlock()

	mapper := NewDeviceMapper(cache, &MapperOpts{DefaultLocation: "Site-A"})
	dev := &devicetypes.CaniDeviceType{
		ObjectMeta: devicetypes.ObjectMeta{ProviderMetadata: map[string]any{
			"location": "Room-B", "nautobot": map[string]any{"location": "Room-B"},
		}},
	}

	item, err := mapper.resolveLocation(dev)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if item.ID != locID {
		t.Errorf("expected the default location %s, got %s (%s)", locID, item.ID, item.Name)
	}
}

// ---------- resolveLocalDeviceType / resolveLocalLocation / resolveLocalStatus / resolveLocalRole ----------

func TestResolveLocalDeviceTypeHit(t *testing.T) {
	cache := NewLookupCache(nil)
	dtID := uuid.New()
	cache.deviceTypesMu.Lock()
	cache.deviceTypes["dt-x"] = &CachedItem{ID: dtID, Name: "DT-X"}
	cache.deviceTypesMu.Unlock()

	mapper := NewDeviceMapper(cache, &MapperOpts{})
	dev := &devicetypes.CaniDeviceType{Slug: "dt-x"}
	item := resolveLocalDeviceType(dev, mapper)
	if item == nil || item.ID != dtID {
		t.Errorf("expected cached item with ID %s", dtID)
	}
}

func TestResolveLocalDeviceTypeMiss(t *testing.T) {
	// When the slug is empty and Strict is false, resolveDeviceType returns
	// ErrDeviceUnclassified without hitting the API.
	cache := NewLookupCache(nil)
	mapper := NewDeviceMapper(cache, &MapperOpts{Strict: false})
	dev := &devicetypes.CaniDeviceType{Slug: "", Model: ""}
	item := resolveLocalDeviceType(dev, mapper)
	if item != nil {
		t.Error("expected nil for unclassified device (no slug/model)")
	}
}

func TestResolveLocalLocationHit(t *testing.T) {
	cache := NewLookupCache(nil)
	locID := uuid.New()
	cache.locationsMu.Lock()
	cache.locations["Room-RL"] = &CachedItem{ID: locID, Name: "Room-RL"}
	cache.locationsMu.Unlock()

	mapper := NewDeviceMapper(cache, &MapperOpts{DefaultLocation: "Room-RL"})
	dev := &devicetypes.CaniDeviceType{}
	item := resolveLocalLocation(dev, mapper)
	if item == nil || item.ID != locID {
		t.Errorf("expected cached item with ID %s", locID)
	}
}

func TestResolveLocalStatusHit(t *testing.T) {
	cache := NewLookupCache(nil)
	statusID := uuid.New()
	cache.statusesMu.Lock()
	cache.statuses["Planned"] = &CachedItem{ID: statusID, Name: "Planned", ContentTypes: []string{contentTypeDevice}}
	cache.statusesMu.Unlock()

	mapper := NewDeviceMapper(cache, &MapperOpts{DefaultStatus: "Planned"})
	dev := &devicetypes.CaniDeviceType{}
	item := resolveLocalStatus(dev, mapper)
	if item == nil || item.ID != statusID {
		t.Errorf("expected cached item with ID %s", statusID)
	}
}

func TestResolveLocalRoleHit(t *testing.T) {
	cache := NewLookupCache(nil)
	roleID := uuid.New()
	cache.rolesMu.Lock()
	cache.roles["Gateway"] = &CachedItem{ID: roleID, Name: "Gateway", ContentTypes: []string{contentTypeDevice}}
	cache.rolesMu.Unlock()

	mapper := NewDeviceMapper(cache, &MapperOpts{DefaultRole: "Gateway"})
	dev := &devicetypes.CaniDeviceType{}
	item := resolveLocalRole(dev, mapper)
	if item == nil || item.ID != roleID {
		t.Errorf("expected cached item with ID %s", roleID)
	}
}
