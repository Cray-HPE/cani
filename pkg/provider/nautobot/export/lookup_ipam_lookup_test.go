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
// LookupVLAN — fetch from API on a cache miss; never auto-creates.
// -----------------------------------------------------------------------------

func TestLookupVLAN_FetchesAndCachesFromAPI(t *testing.T) {
	vlanNID := uuid.New()
	var calls int
	body := `{"count":1,"results":[{"id":"` + vlanNID.String() + `","vid":100,"name":"vlan100","display":"vlan100"}]}`
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusOK, body))
	defer cleanup()

	item, err := e.Cache.LookupVLAN(100, "DC1")
	if err != nil {
		t.Fatalf("LookupVLAN() error = %v", err)
	}
	if item == nil || item.ID != vlanNID {
		t.Fatalf("expected VLAN %s, got %+v", vlanNID, item)
	}

	// A second call must be served from the cache without another HTTP request.
	if _, err := e.Cache.LookupVLAN(100, "DC1"); err != nil {
		t.Fatalf("LookupVLAN() second call error = %v", err)
	}
	if calls != 1 {
		t.Errorf("expected exactly one HTTP call (second served from cache), got %d", calls)
	}
}

func TestLookupVLAN_ReturnsNilWhenNotFound(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusOK, emptyListJSON))
	defer cleanup()

	item, err := e.Cache.LookupVLAN(999, "DC1")
	if err != nil {
		t.Fatalf("LookupVLAN() error = %v", err)
	}
	if item != nil {
		t.Errorf("expected nil item when the VLAN is not found, got %+v", item)
	}
}

func TestLookupVLAN_ReturnsErrorOnNon200(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusInternalServerError, `{"detail":"boom"}`))
	defer cleanup()

	if _, err := e.Cache.LookupVLAN(100, "DC1"); err == nil {
		t.Fatal("expected an error when the VLAN list responds with 500")
	}
}

// -----------------------------------------------------------------------------
// LookupIPAddress — raw fetch on a cache miss; never auto-creates.
// -----------------------------------------------------------------------------

func TestLookupIPAddress_FetchesAndCachesFromAPI(t *testing.T) {
	ipNID := uuid.New()
	var calls int
	body := `{"results":[{"id":"` + ipNID.String() + `","address":"10.0.0.1/24","display":"10.0.0.1/24"}]}`
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusOK, body))
	defer cleanup()

	item, err := e.Cache.LookupIPAddress("Global", "10.0.0.1/24")
	if err != nil {
		t.Fatalf("LookupIPAddress() error = %v", err)
	}
	if item == nil || item.ID != ipNID || item.Name != "10.0.0.1/24" {
		t.Fatalf("expected IP %s, got %+v", ipNID, item)
	}

	// The second lookup is served from the cache.
	if _, err := e.Cache.LookupIPAddress("Global", "10.0.0.1/24"); err != nil {
		t.Fatalf("LookupIPAddress() second call error = %v", err)
	}
	if calls != 1 {
		t.Errorf("expected exactly one HTTP call (second served from cache), got %d", calls)
	}
}

func TestLookupIPAddress_ReturnsNilWhenNotFound(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusOK, `{"results":[]}`))
	defer cleanup()

	item, err := e.Cache.LookupIPAddress("Global", "10.0.0.9/24")
	if err != nil {
		t.Fatalf("LookupIPAddress() error = %v", err)
	}
	if item != nil {
		t.Errorf("expected nil item when the IP is not found, got %+v", item)
	}
}

func TestLookupIPAddress_ReturnsErrorOnNon200(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusInternalServerError, `{"detail":"boom"}`))
	defer cleanup()

	if _, err := e.Cache.LookupIPAddress("Global", "10.0.0.1/24"); err == nil {
		t.Fatal("expected an error when the IP list responds with 500")
	}
}

func TestLookupIPAddress_ReturnsErrorOnMalformedJSON(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusOK, `{not valid json`))
	defer cleanup()

	if _, err := e.Cache.LookupIPAddress("Global", "10.0.0.1/24"); err == nil {
		t.Fatal("expected an error when the IP list body is malformed JSON")
	}
}

func TestLookupIPAddress_ReturnsErrorOnBadUUID(t *testing.T) {
	var calls int
	body := `{"results":[{"id":"not-a-uuid","address":"10.0.0.1/24","display":"10.0.0.1/24"}]}`
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusOK, body))
	defer cleanup()

	if _, err := e.Cache.LookupIPAddress("Global", "10.0.0.1/24"); err == nil {
		t.Fatal("expected an error when the returned IP ID is not a valid UUID")
	}
}
