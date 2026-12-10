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

	"github.com/Cray-HPE/cani/pkg/devicetypes"
	nautobotapi "github.com/Cray-HPE/cani/pkg/nautobot"
	"github.com/google/uuid"
)

// ---------- sortPrefixesByLength ----------

func TestSortPrefixesByLength(t *testing.T) {
	id1 := uuid.New()
	id2 := uuid.New()
	id3 := uuid.New()

	prefixes := map[uuid.UUID]*devicetypes.CaniPrefix{
		id1: {ID: id1, Prefix: "10.0.0.0/24", PrefixLen: 24},
		id2: {ID: id2, Prefix: "10.0.0.0/8", PrefixLen: 8},
		id3: {ID: id3, Prefix: "10.0.0.0/16", PrefixLen: 16},
	}

	sorted := sortPrefixesByLength(prefixes)

	if len(sorted) != 3 {
		t.Fatalf("expected 3 prefixes, got %d", len(sorted))
	}
	if sorted[0].PrefixLen != 8 {
		t.Errorf("expected first prefix len 8, got %d", sorted[0].PrefixLen)
	}
	if sorted[1].PrefixLen != 16 {
		t.Errorf("expected second prefix len 16, got %d", sorted[1].PrefixLen)
	}
	if sorted[2].PrefixLen != 24 {
		t.Errorf("expected third prefix len 24, got %d", sorted[2].PrefixLen)
	}
}

func TestSortPrefixesByLengthSkipsNil(t *testing.T) {
	id1 := uuid.New()
	id2 := uuid.New()

	prefixes := map[uuid.UUID]*devicetypes.CaniPrefix{
		id1: nil,
		id2: {ID: id2, Prefix: "192.168.0.0/16", PrefixLen: 16},
	}

	sorted := sortPrefixesByLength(prefixes)
	if len(sorted) != 1 {
		t.Fatalf("expected 1 prefix (nil skipped), got %d", len(sorted))
	}
	if sorted[0].PrefixLen != 16 {
		t.Errorf("expected prefix len 16, got %d", sorted[0].PrefixLen)
	}
}

func TestSortPrefixesByLengthEmpty(t *testing.T) {
	sorted := sortPrefixesByLength(map[uuid.UUID]*devicetypes.CaniPrefix{})
	if len(sorted) != 0 {
		t.Fatalf("expected 0 prefixes, got %d", len(sorted))
	}
}

// ---------- mapPrefixType ----------

func TestMapPrefixType(t *testing.T) {
	tests := []struct {
		input    devicetypes.PrefixType
		expected nautobotapi.PrefixTypeChoices
	}{
		{devicetypes.PrefixTypeContainer, nautobotapi.PrefixTypeChoicesContainer},
		{devicetypes.PrefixTypeNetwork, nautobotapi.PrefixTypeChoicesNetwork},
		{devicetypes.PrefixTypePool, nautobotapi.PrefixTypeChoicesPool},
		{devicetypes.PrefixType("unknown"), nautobotapi.PrefixTypeChoicesNetwork},
		{devicetypes.PrefixType(""), nautobotapi.PrefixTypeChoicesNetwork},
	}

	for _, tt := range tests {
		t.Run(string(tt.input), func(t *testing.T) {
			got := mapPrefixType(tt.input)
			if got != tt.expected {
				t.Errorf("mapPrefixType(%q) = %v, want %v", tt.input, got, tt.expected)
			}
		})
	}
}

// ---------- mapIPAddressType ----------

func TestMapIPAddressType(t *testing.T) {
	tests := []struct {
		input    devicetypes.IPAddressType
		expected nautobotapi.IPAddressTypeChoices
	}{
		{devicetypes.IPAddressTypeHost, nautobotapi.IPAddressTypeChoicesHost},
		{devicetypes.IPAddressTypeDHCP, nautobotapi.IPAddressTypeChoicesDhcp},
		{devicetypes.IPAddressTypeSLAAC, nautobotapi.IPAddressTypeChoicesSlaac},
		{devicetypes.IPAddressType("unknown"), nautobotapi.IPAddressTypeChoicesHost},
		{devicetypes.IPAddressType(""), nautobotapi.IPAddressTypeChoicesHost},
	}

	for _, tt := range tests {
		t.Run(string(tt.input), func(t *testing.T) {
			got := mapIPAddressType(tt.input)
			if got != tt.expected {
				t.Errorf("mapIPAddressType(%q) = %v, want %v", tt.input, got, tt.expected)
			}
		})
	}
}

// ---------- IPAM cache helpers ----------

func TestCacheVLAN(t *testing.T) {
	cache := NewLookupCache(nil)
	item := &CachedItem{ID: uuid.New(), Name: "VLAN100"}
	cache.CacheVLAN(100, "site-a", item)

	cache.vlansMu.RLock()
	got, ok := cache.vlans["100:site-a"]
	cache.vlansMu.RUnlock()
	if !ok || got.ID != item.ID {
		t.Error("CacheVLAN did not cache correctly")
	}
}

func TestCachePrefix(t *testing.T) {
	cache := NewLookupCache(nil)
	item := &CachedItem{ID: uuid.New(), Name: "10.0.0.0/24"}
	cache.CachePrefix("Global", "10.0.0.0/24", item)

	cache.prefixesMu.RLock()
	got, ok := cache.prefixes[scopedKey("Global", "10.0.0.0/24")]
	cache.prefixesMu.RUnlock()
	if !ok || got.ID != item.ID {
		t.Error("CachePrefix did not cache correctly")
	}
}

func TestCacheIPAddress(t *testing.T) {
	cache := NewLookupCache(nil)
	item := &CachedItem{ID: uuid.New(), Name: "10.0.0.1/32"}
	cache.CacheIPAddress("", "10.0.0.1/32", item)

	cache.ipAddressesMu.RLock()
	got, ok := cache.ipAddresses[scopedKey("", "10.0.0.1")]
	cache.ipAddressesMu.RUnlock()
	if !ok || got.ID != item.ID {
		t.Error("CacheIPAddress did not cache correctly")
	}
}

// ---------- LookupVLAN cache hit ----------

func TestLookupVLANCacheHit(t *testing.T) {
	cache := NewLookupCache(nil)
	vlanID := uuid.New()
	cache.CacheVLAN(100, "DC1", &CachedItem{ID: vlanID, Name: "VLAN-100"})

	item, err := cache.LookupVLAN(100, "DC1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if item == nil {
		t.Fatal("expected non-nil item")
	}
	if item.ID != vlanID {
		t.Errorf("ID = %s, want %s", item.ID, vlanID)
	}
	if item.Name != "VLAN-100" {
		t.Errorf("Name = %q, want 'VLAN-100'", item.Name)
	}
}

func TestLookupVLANCacheMissDifferentKey(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusOK, emptyListJSON))
	defer cleanup()

	vlanID := uuid.New()
	e.Cache.CacheVLAN(100, "DC1", &CachedItem{ID: vlanID, Name: "VLAN-100"})

	item, err := e.Cache.LookupVLAN(200, "DC1")
	if err != nil {
		t.Fatalf("LookupVLAN() error = %v", err)
	}
	if item != nil {
		t.Fatalf("expected nil item for different VID, got %+v", item)
	}
	if calls != 1 {
		t.Errorf("expected exactly one HTTP request for cache miss, got %d", calls)
	}
}

// ---------- LookupPrefix cache hit ----------

func TestLookupPrefixCacheHit(t *testing.T) {
	cache := NewLookupCache(nil)
	prefixID := uuid.New()
	cache.CachePrefix("Global", "10.0.0.0/24", &CachedItem{ID: prefixID, Name: "10.0.0.0/24"})

	item, err := cache.LookupPrefix("Global", "10.0.0.0/24")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if item == nil {
		t.Fatal("expected non-nil item")
	}
	if item.ID != prefixID {
		t.Errorf("ID = %s, want %s", item.ID, prefixID)
	}
}

// ---------- LookupIPAddress cache hit ----------

func TestLookupIPAddressCacheHit(t *testing.T) {
	cache := NewLookupCache(nil)
	ipID := uuid.New()
	cache.CacheIPAddress("Global", "192.168.1.1/32", &CachedItem{ID: ipID, Name: "192.168.1.1/32"})

	item, err := cache.LookupIPAddress("Global", "192.168.1.1/32")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if item == nil {
		t.Fatal("expected non-nil item")
	}
	if item.ID != ipID {
		t.Errorf("ID = %s, want %s", item.ID, ipID)
	}
}
