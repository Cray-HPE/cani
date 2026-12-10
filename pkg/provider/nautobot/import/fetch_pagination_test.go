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
package imprt

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

// twoPageServer returns a fake Nautobot server that serves the given path as two
// pages: the first carries a non-empty "next" URL (forcing the fetcher to
// continue) and the second clears it (ending the loop). It records the number of
// requests in calls so a test can assert both pages were fetched.
func twoPageServer(t *testing.T, path string, page1, page2 []map[string]interface{}, calls *int32) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != path {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		page := atomic.AddInt32(calls, 1)
		w.Header().Set("Content-Type", "application/json")
		if page == 1 {
			next := fmt.Sprintf("http://%s%s?limit=100&offset=100", r.Host, path)
			_, _ = w.Write(paginatedResponse(2, page1, next))
			return
		}
		_, _ = w.Write(paginatedResponse(2, page2, ""))
	}))
}

func TestFetchDevices_Pagination(t *testing.T) {
	var calls int32
	srv := twoPageServer(t, "/dcim/devices/",
		[]map[string]interface{}{{"name": "dev1"}},
		[]map[string]interface{}{{"name": "dev2"}}, &calls)
	defer srv.Close()

	got, err := FetchDevices(context.Background(), newTestClient(t, srv.URL))
	if err != nil {
		t.Fatalf("FetchDevices: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("expected 2 devices, got %d", len(got))
	}
	if atomic.LoadInt32(&calls) != 2 {
		t.Fatalf("expected 2 API calls, got %d", calls)
	}
}

func TestFetchDeviceTypes_Pagination(t *testing.T) {
	var calls int32
	srv := twoPageServer(t, "/dcim/device-types/",
		[]map[string]interface{}{{"model": "dt1"}},
		[]map[string]interface{}{{"model": "dt2"}}, &calls)
	defer srv.Close()

	got, err := FetchDeviceTypes(context.Background(), newTestClient(t, srv.URL))
	if err != nil {
		t.Fatalf("FetchDeviceTypes: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("expected 2 device types, got %d", len(got))
	}
	if atomic.LoadInt32(&calls) != 2 {
		t.Fatalf("expected 2 API calls, got %d", calls)
	}
}

func TestFetchInterfaces_Pagination(t *testing.T) {
	var calls int32
	srv := twoPageServer(t, "/dcim/interfaces/",
		[]map[string]interface{}{{"name": "eth0"}},
		[]map[string]interface{}{{"name": "eth1"}}, &calls)
	defer srv.Close()

	got, err := FetchInterfaces(context.Background(), newTestClient(t, srv.URL))
	if err != nil {
		t.Fatalf("FetchInterfaces: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("expected 2 interfaces, got %d", len(got))
	}
	if atomic.LoadInt32(&calls) != 2 {
		t.Fatalf("expected 2 API calls, got %d", calls)
	}
}

func TestFetchModules_Pagination(t *testing.T) {
	var calls int32
	srv := twoPageServer(t, "/dcim/modules/",
		[]map[string]interface{}{{"serial": "m1"}},
		[]map[string]interface{}{{"serial": "m2"}}, &calls)
	defer srv.Close()

	got, err := FetchModules(context.Background(), newTestClient(t, srv.URL))
	if err != nil {
		t.Fatalf("FetchModules: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("expected 2 modules, got %d", len(got))
	}
	if atomic.LoadInt32(&calls) != 2 {
		t.Fatalf("expected 2 API calls, got %d", calls)
	}
}

func TestFetchModuleBays_Pagination(t *testing.T) {
	var calls int32
	srv := twoPageServer(t, "/dcim/module-bays/",
		[]map[string]interface{}{{"name": "bay1"}},
		[]map[string]interface{}{{"name": "bay2"}}, &calls)
	defer srv.Close()

	got, err := FetchModuleBays(context.Background(), newTestClient(t, srv.URL))
	if err != nil {
		t.Fatalf("FetchModuleBays: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("expected 2 module bays, got %d", len(got))
	}
	if atomic.LoadInt32(&calls) != 2 {
		t.Fatalf("expected 2 API calls, got %d", calls)
	}
}

func TestFetchDeviceBays_Pagination(t *testing.T) {
	var calls int32
	srv := twoPageServer(t, "/dcim/device-bays/",
		[]map[string]interface{}{{"name": "Bay 1"}},
		[]map[string]interface{}{{"name": "Bay 2"}}, &calls)
	defer srv.Close()

	got, err := FetchDeviceBays(context.Background(), newTestClient(t, srv.URL))
	if err != nil {
		t.Fatalf("FetchDeviceBays: %v", err)
	}
	if len(got) != 2 || atomic.LoadInt32(&calls) != 2 {
		t.Fatalf("got %d device bays from %d calls, want 2 from 2", len(got), calls)
	}
}

func TestFetchInventoryItems_Pagination(t *testing.T) {
	var calls int32
	srv := twoPageServer(t, "/dcim/inventory-items/",
		[]map[string]interface{}{{"name": "item1"}},
		[]map[string]interface{}{{"name": "item2"}}, &calls)
	defer srv.Close()

	got, err := FetchInventoryItems(context.Background(), newTestClient(t, srv.URL))
	if err != nil {
		t.Fatalf("FetchInventoryItems: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("expected 2 inventory items, got %d", len(got))
	}
	if atomic.LoadInt32(&calls) != 2 {
		t.Fatalf("expected 2 API calls, got %d", calls)
	}
}

func TestFetchStatuses_Pagination(t *testing.T) {
	var calls int32
	srv := twoPageServer(t, "/extras/statuses/",
		[]map[string]interface{}{{"name": "Active", "content_types": []string{"dcim.device"}}},
		[]map[string]interface{}{{"name": "Staged", "content_types": []string{"dcim.device"}}}, &calls)
	defer srv.Close()

	got, err := FetchStatuses(context.Background(), newTestClient(t, srv.URL))
	if err != nil {
		t.Fatalf("FetchStatuses: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("expected 2 statuses, got %d", len(got))
	}
	if atomic.LoadInt32(&calls) != 2 {
		t.Fatalf("expected 2 API calls, got %d", calls)
	}
}

func TestFetchVLANs_Pagination(t *testing.T) {
	var calls int32
	srv := twoPageServer(t, "/ipam/vlans/",
		[]map[string]interface{}{{"name": "vlan100"}},
		[]map[string]interface{}{{"name": "vlan200"}}, &calls)
	defer srv.Close()

	got, err := FetchVLANs(context.Background(), newTestClient(t, srv.URL))
	if err != nil {
		t.Fatalf("FetchVLANs: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("expected 2 vlans, got %d", len(got))
	}
	if atomic.LoadInt32(&calls) != 2 {
		t.Fatalf("expected 2 API calls, got %d", calls)
	}
}

func TestFetchPrefixes_Pagination(t *testing.T) {
	var calls int32
	srv := twoPageServer(t, "/ipam/prefixes/",
		[]map[string]interface{}{{"prefix": "10.0.0.0/24"}},
		[]map[string]interface{}{{"prefix": "10.0.1.0/24"}}, &calls)
	defer srv.Close()

	got, err := FetchPrefixes(context.Background(), newTestClient(t, srv.URL))
	if err != nil {
		t.Fatalf("FetchPrefixes: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("expected 2 prefixes, got %d", len(got))
	}
	if atomic.LoadInt32(&calls) != 2 {
		t.Fatalf("expected 2 API calls, got %d", calls)
	}
}

func TestFetchIPAddresses_Pagination(t *testing.T) {
	var calls int32
	srv := twoPageServer(t, "/ipam/ip-addresses/",
		[]map[string]interface{}{{"address": "10.0.0.1/32"}},
		[]map[string]interface{}{{"address": "10.0.0.2/32"}}, &calls)
	defer srv.Close()

	got, err := FetchIPAddresses(context.Background(), newTestClient(t, srv.URL))
	if err != nil {
		t.Fatalf("FetchIPAddresses: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("expected 2 ip addresses, got %d", len(got))
	}
	if atomic.LoadInt32(&calls) != 2 {
		t.Fatalf("expected 2 API calls, got %d", calls)
	}
}

func TestFetchPrefixes_DecodesStringAddressFields(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(paginatedResponse(1, []map[string]interface{}{
			{"prefix": "10.0.0.0/24", "network": "10.0.0.0", "broadcast": "10.0.0.255"},
		}, ""))
	}))
	defer srv.Close()

	got, err := FetchPrefixes(context.Background(), newTestClient(t, srv.URL))
	if err != nil {
		t.Fatalf("FetchPrefixes: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("expected 1 prefix, got %d", len(got))
	}
	if got[0].Prefix != "10.0.0.0/24" {
		t.Errorf("Prefix = %q, want 10.0.0.0/24", got[0].Prefix)
	}
}

func TestFetchIPAddresses_DecodesStringHostField(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(paginatedResponse(1, []map[string]interface{}{
			{"address": "10.0.0.9/24", "host": "10.0.0.9"},
		}, ""))
	}))
	defer srv.Close()

	got, err := FetchIPAddresses(context.Background(), newTestClient(t, srv.URL))
	if err != nil {
		t.Fatalf("FetchIPAddresses: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("expected 1 ip address, got %d", len(got))
	}
	if got[0].Address != "10.0.0.9/24" {
		t.Errorf("Address = %q, want 10.0.0.9/24", got[0].Address)
	}
}

func TestFetchTransportErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	client := newTestClient(t, srv.URL)
	srv.Close() // subsequent dials are refused

	ctx := context.Background()
	cases := []struct {
		name  string
		fetch func() error
	}{
		{"locations", func() error { _, err := FetchLocations(ctx, client); return err }},
		{"racks", func() error { _, err := FetchRacks(ctx, client); return err }},
		{"devices", func() error { _, err := FetchDevices(ctx, client); return err }},
		{"device-types", func() error { _, err := FetchDeviceTypes(ctx, client); return err }},
		{"interfaces", func() error { _, err := FetchInterfaces(ctx, client); return err }},
		{"modules", func() error { _, err := FetchModules(ctx, client); return err }},
		{"module-bays", func() error { _, err := FetchModuleBays(ctx, client); return err }},
		{"device-bays", func() error { _, err := FetchDeviceBays(ctx, client); return err }},
		{"cables", func() error { _, err := FetchCables(ctx, client); return err }},
		{"inventory-items", func() error { _, err := FetchInventoryItems(ctx, client); return err }},
		{"statuses", func() error { _, err := FetchStatuses(ctx, client); return err }},
		{"roles", func() error { _, err := FetchRoles(ctx, client); return err }},
		{"vlans", func() error { _, err := FetchVLANs(ctx, client); return err }},
		{"prefixes", func() error { _, err := FetchPrefixes(ctx, client); return err }},
		{"ip-addresses", func() error { _, err := FetchIPAddresses(ctx, client); return err }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.fetch(); err == nil {
				t.Errorf("expected transport error for %s, got nil", tc.name)
			}
		})
	}
}
