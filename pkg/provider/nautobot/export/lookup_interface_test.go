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
	"net/url"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// ifaceResultJSON builds one entry of a /dcim/interfaces/ list response.
func ifaceResultJSON(id uuid.UUID, name string) string {
	return fmt.Sprintf(`{"id":%q,"name":%q,"display":%q}`, id.String(), name, name)
}

// interfaceListServer returns a handler that replies to any GET on
// /dcim/interfaces/ with the supplied result entries, counting invocations so
// tests can assert caching behavior.
func interfaceListServer(calls *int, results ...string) http.HandlerFunc {
	body := fmt.Sprintf(`{"count":%d,"results":[%s]}`, len(results), strings.Join(results, ","))
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.Contains(r.URL.Path, "dcim/interfaces") {
			*calls++
			w.WriteHeader(http.StatusOK)
			_, _ = io.WriteString(w, body)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, `{}`)
	}
}

// -----------------------------------------------------------------------------
// GetInterfacesByDevice — single GET returning every interface on a device.
// -----------------------------------------------------------------------------

func TestGetInterfacesByDevice_MapsResults(t *testing.T) {
	ifaceID := uuid.New()
	var calls int
	e, cleanup := newExporterWithServer(t, interfaceListServer(&calls, ifaceResultJSON(ifaceID, "eth0")))
	defer cleanup()

	items, err := e.Cache.GetInterfacesByDevice(uuid.New())
	if err != nil {
		t.Fatalf("GetInterfacesByDevice() error = %v", err)
	}
	if len(items) != 1 || items[0].ID != ifaceID || items[0].Name != "eth0" {
		t.Errorf("unexpected interfaces: %+v", items)
	}
}

func TestGetInterfacesByDevice_ExtractsAttachedCableID(t *testing.T) {
	ifaceID := uuid.New()
	cableID := uuid.New()
	result := fmt.Sprintf(`{"id":%q,"name":"eth0","display":"eth0","cable":{"id":%q}}`,
		ifaceID.String(), cableID.String())
	var calls int
	e, cleanup := newExporterWithServer(t, interfaceListServer(&calls, result))
	defer cleanup()

	items, err := e.Cache.GetInterfacesByDevice(uuid.New())
	if err != nil {
		t.Fatalf("GetInterfacesByDevice() error = %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 interface, got %d", len(items))
	}
	if items[0].CableID != cableID {
		t.Errorf("CableID = %s, want %s", items[0].CableID, cableID)
	}
}

func TestGetInterfacesByDevice_ListsOnlyDeviceOwnedPorts(t *testing.T) {
	deviceID := uuid.New()
	var queries []url.Values
	e, cleanup := newExporterWithServer(t, func(w http.ResponseWriter, r *http.Request) {
		queries = append(queries, r.URL.Query())
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"count":0,"results":[]}`)
	})
	defer cleanup()

	if _, err := e.Cache.GetInterfacesByDevice(deviceID); err != nil {
		t.Fatalf("GetInterfacesByDevice() error = %v", err)
	}
	if len(queries) != 1 {
		t.Fatalf("list calls = %d, want 1", len(queries))
	}
	if got := queries[0].Get("device"); got != deviceID.String() {
		t.Errorf("device filter = %q, want %s", got, deviceID)
	}
	if got := queries[0].Get("module__isnull"); got != "true" {
		t.Errorf("module__isnull = %q, want true", got)
	}
}

func TestGetInterfacesByDevice_ReturnsErrorOnNon200(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusInternalServerError, `{}`))
	defer cleanup()

	if _, err := e.Cache.GetInterfacesByDevice(uuid.New()); err == nil {
		t.Fatal("expected an error when the interface list responds with 500")
	}
}

// -----------------------------------------------------------------------------
// PrefetchInterfacesForDevice — fetch once, then serve from the local cache.
// -----------------------------------------------------------------------------

func TestPrefetchInterfacesForDevice_FetchesOnceThenShortCircuits(t *testing.T) {
	deviceID := uuid.New()
	var calls int
	e, cleanup := newExporterWithServer(t, interfaceListServer(&calls, ifaceResultJSON(uuid.New(), "eth0")))
	defer cleanup()

	if err := e.Cache.PrefetchInterfacesForDevice(deviceID); err != nil {
		t.Fatalf("first PrefetchInterfacesForDevice() error = %v", err)
	}
	// A second prefetch must be a no-op because the device is flagged as done.
	if err := e.Cache.PrefetchInterfacesForDevice(deviceID); err != nil {
		t.Fatalf("second PrefetchInterfacesForDevice() error = %v", err)
	}
	if calls != 1 {
		t.Errorf("expected exactly 1 HTTP fetch, got %d", calls)
	}

	// The prefetched interface must now be resolvable from the cache.
	item, err := e.Cache.GetInterfaceByDeviceAndName(deviceID, "eth0")
	if err != nil {
		t.Fatalf("GetInterfaceByDeviceAndName() error = %v", err)
	}
	if item == nil {
		t.Error("expected the prefetched interface to be cached")
	}
}

func TestPrefetchInterfacesForDevice_PropagatesError(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusInternalServerError, `{}`))
	defer cleanup()

	if err := e.Cache.PrefetchInterfacesForDevice(uuid.New()); err == nil {
		t.Fatal("expected an error to propagate from the underlying interface list")
	}
}

// -----------------------------------------------------------------------------
// GetInterfaceByDeviceAndNameFuzzy — exact first, then normalized matching.
// -----------------------------------------------------------------------------

func TestGetInterfaceByDeviceAndNameFuzzy_FindsExactMatch(t *testing.T) {
	deviceID := uuid.New()
	ifaceID := uuid.New()
	var calls int
	e, cleanup := newExporterWithServer(t, interfaceListServer(&calls, ifaceResultJSON(ifaceID, "eth0")))
	defer cleanup()

	item, err := e.Cache.GetInterfaceByDeviceAndNameFuzzy(deviceID, "eth0")
	if err != nil {
		t.Fatalf("GetInterfaceByDeviceAndNameFuzzy() error = %v", err)
	}
	if item == nil || item.ID != ifaceID {
		t.Errorf("expected the exact interface %s, got %+v", ifaceID, item)
	}
}

func TestGetInterfaceByDeviceAndNameFuzzy_FindsNormalizedMatch(t *testing.T) {
	deviceID := uuid.New()
	ifaceID := uuid.New()
	// The remote interface is named "Gig-E 0"; both it and the search term
	// "eth0" normalize to "0", so fuzzy matching must connect them.
	var calls int
	e, cleanup := newExporterWithServer(t, interfaceListServer(&calls, ifaceResultJSON(ifaceID, "Gig-E 0")))
	defer cleanup()

	item, err := e.Cache.GetInterfaceByDeviceAndNameFuzzy(deviceID, "eth0")
	if err != nil {
		t.Fatalf("GetInterfaceByDeviceAndNameFuzzy() error = %v", err)
	}
	if item == nil || item.ID != ifaceID {
		t.Errorf("expected a fuzzy match to %s, got %+v", ifaceID, item)
	}
}

func TestGetInterfaceByDeviceAndNameFuzzy_ReturnsNilWhenNoMatch(t *testing.T) {
	deviceID := uuid.New()
	var calls int
	e, cleanup := newExporterWithServer(t, interfaceListServer(&calls, ifaceResultJSON(uuid.New(), "mgmt")))
	defer cleanup()

	item, err := e.Cache.GetInterfaceByDeviceAndNameFuzzy(deviceID, "Ethernet99")
	if err != nil {
		t.Fatalf("GetInterfaceByDeviceAndNameFuzzy() error = %v", err)
	}
	if item != nil {
		t.Errorf("expected no match, got %+v", item)
	}
}
