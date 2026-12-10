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

	"github.com/google/uuid"
)

// ---------- CacheLocation / CacheInterface ----------

func TestCacheLocationAndInterface(t *testing.T) {
	cache := NewLookupCache(nil)

	locID := uuid.New()
	cache.CacheLocation("test-loc", &CachedItem{ID: locID, Name: "test-loc"})

	// Verify it was cached.
	cache.locationsMu.RLock()
	item, ok := cache.locations["test-loc"]
	cache.locationsMu.RUnlock()
	if !ok || item.ID != locID {
		t.Error("CacheLocation did not cache correctly")
	}

	// Cache an interface.
	ifaceID := uuid.New()
	deviceID := uuid.New()
	cache.CacheInterface(deviceID, "eth0", &CachedItem{ID: ifaceID, Name: "eth0"})

	cache.interfacesMu.RLock()
	key := interfaceCacheKey(deviceID, "eth0")
	iitem, ok := cache.interfaces[key]
	cache.interfacesMu.RUnlock()
	if !ok || iitem.ID != ifaceID {
		t.Error("CacheInterface did not cache correctly")
	}
}

// ---------- InvalidateInterfacePrefetch ----------

func TestInvalidateInterfacePrefetch(t *testing.T) {
	cache := NewLookupCache(nil)
	deviceID := uuid.New()

	// Mark as prefetched.
	cache.interfacesMu.Lock()
	cache.interfacesPrefetched[deviceID] = true
	cache.interfacesMu.Unlock()

	cache.InvalidateInterfacePrefetch(deviceID)

	cache.interfacesMu.RLock()
	_, ok := cache.interfacesPrefetched[deviceID]
	cache.interfacesMu.RUnlock()
	if ok {
		t.Error("expected prefetch entry to be deleted")
	}
}

func TestInvalidateInterfacePrefetchNoEntry(t *testing.T) {
	cache := NewLookupCache(nil)
	// Should not panic even when no entry exists
	cache.InvalidateInterfacePrefetch(uuid.New())
}

// ---------- CacheInterface ----------

func TestCacheInterfaceStore(t *testing.T) {
	cache := NewLookupCache(nil)
	deviceID := uuid.New()
	ifaceID := uuid.New()
	cache.CacheInterface(deviceID, "eth0", &CachedItem{ID: ifaceID, Name: "eth0"})

	key := deviceID.String() + ":eth0"
	cache.interfacesMu.RLock()
	got, ok := cache.interfaces[key]
	cache.interfacesMu.RUnlock()
	if !ok || got.ID != ifaceID {
		t.Error("CacheInterface did not store correctly")
	}
}

// ---------- GetInterfaceByDeviceAndName (cache hit) ----------

func TestGetInterfaceByDeviceAndNameCacheHit(t *testing.T) {
	cache := NewLookupCache(nil)
	deviceID := uuid.New()
	ifaceID := uuid.New()

	cache.CacheInterface(deviceID, "eth0", &CachedItem{ID: ifaceID, Name: "eth0"})

	item, err := cache.GetInterfaceByDeviceAndName(deviceID, "eth0")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if item == nil || item.ID != ifaceID {
		t.Error("expected to find cached interface")
	}
}

// ---------- CacheInterface / GetInterfaceByDeviceAndName cache hit ----------

func TestCacheInterfaceAndLookup(t *testing.T) {
	cache := NewLookupCache(nil)
	devID := uuid.New()
	ifaceID := uuid.New()

	cache.CacheInterface(devID, "eth0", &CachedItem{ID: ifaceID, Name: "eth0"})

	item, err := cache.GetInterfaceByDeviceAndName(devID, "eth0")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if item == nil {
		t.Fatal("expected non-nil item")
	}
	if item.ID != ifaceID {
		t.Errorf("ID = %s, want %s", item.ID, ifaceID)
	}
}
