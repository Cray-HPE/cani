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
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/Cray-HPE/cani/pkg/devicetypes"
	"github.com/google/uuid"
)

// memberPrefixInventory holds VRF "blue" and a Global prefix that is a member
// of it.
func memberPrefixInventory() (*devicetypes.Inventory, uuid.UUID) {
	inv := devicetypes.NewInventory()
	vrfID, prefixID := uuid.New(), uuid.New()
	inv.VRFs[vrfID] = &devicetypes.CaniVRF{ID: vrfID, Name: "blue"}
	inv.Prefixes[prefixID] = &devicetypes.CaniPrefix{ID: prefixID, Prefix: "10.0.0.0/24", PrefixLen: 24, VRFs: []uuid.UUID{vrfID}}
	return inv, prefixID
}

// assignmentJSON renders one VRF-prefix assignment the way Nautobot lists it,
// with the prefix as a nested reference.
func assignmentJSON(prefixID uuid.UUID) string {
	return `{"id":"` + uuid.New().String() + `","prefix":{"id":"` + prefixID.String() + `"}}`
}

// remotePrefixJSON renders a prefix list holding one prefix with the given ID.
func remotePrefixJSON(id uuid.UUID, cidr string) string {
	return `{"count":1,"results":[{"id":"` + id.String() + `","prefix":"` + cidr + `","display":"` + cidr + `"}]}`
}

func TestLoadPrefixes_DryRunReportsAnExistingVRFAssignmentAsSkipped(t *testing.T) {
	// Arrange.
	server := newNamespaceServer()
	remotePrefix := uuid.New()
	handler := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && strings.Contains(r.URL.Path, "vrf-prefix-assignments"):
			_, _ = io.WriteString(w, `{"count":1,"results":[`+assignmentJSON(remotePrefix)+`]}`)
		case r.Method == http.MethodGet && strings.Contains(r.URL.Path, "ipam/prefixes"):
			_, _ = io.WriteString(w, remotePrefixJSON(remotePrefix, "10.0.0.0/24"))
		default:
			server.handler(w, r)
		}
	}
	e, cleanup := newExporterWithServer(t, handler)
	defer cleanup()
	seedActiveStatus(t, e)
	e.Options.DryRun = true
	e.Cache.SetDryRun(true)
	e.Cache.CacheVRF("Global", "blue", &CachedItem{ID: uuid.New(), Name: "blue"})
	inv, _ := memberPrefixInventory()
	result := &LoadResult{}

	// Act.
	if _, err := e.loadPrefixes(context.Background(), inv, nil, nil, result); err != nil {
		t.Fatalf("loadPrefixes returned error: %v", err)
	}

	// Assert.
	if result.VRFPrefixAssignmentsSkipped != 1 || result.VRFPrefixAssignmentsCreated != 0 || len(result.Errors) != 0 {
		t.Errorf("skipped = %d, created = %d, errors = %v; want 1, 0, none",
			result.VRFPrefixAssignmentsSkipped, result.VRFPrefixAssignmentsCreated, result.Errors)
	}
	if writes := server.requestsMatching("POST "); len(writes) != 0 {
		t.Errorf("dry run wrote to Nautobot: %v", writes)
	}
}

func TestLoadPrefixes_DryRunPlansTheAssignmentOfAPlannedPrefix(t *testing.T) {
	// Arrange.
	server := newNamespaceServer()
	e, cleanup := newExporterWithServer(t, server.handler)
	defer cleanup()
	seedActiveStatus(t, e)
	e.Options.DryRun = true
	e.Cache.SetDryRun(true)
	e.Cache.CacheVRF("Global", "blue", &CachedItem{ID: uuid.New(), Name: "blue"})
	inv, _ := memberPrefixInventory()
	result := &LoadResult{}

	// Act.
	if _, err := e.loadPrefixes(context.Background(), inv, nil, nil, result); err != nil {
		t.Fatalf("loadPrefixes returned error: %v", err)
	}

	// Assert.
	if result.VRFPrefixAssignmentsCreated != 1 || result.VRFPrefixAssignmentsSkipped != 0 || len(result.Errors) != 0 {
		t.Errorf("created = %d, skipped = %d, errors = %v; want 1, 0, none",
			result.VRFPrefixAssignmentsCreated, result.VRFPrefixAssignmentsSkipped, result.Errors)
	}
	if lookups := server.requestsMatching("vrf-prefix-assignments"); len(lookups) != 0 {
		t.Errorf("assignment lookups = %v, want none for a planned prefix", lookups)
	}
	if writes := server.requestsMatching("POST "); len(writes) != 0 {
		t.Errorf("dry run wrote to Nautobot: %v", writes)
	}
}

func TestLoadPrefixes_ListsAVRFsAssignmentsOncePerExport(t *testing.T) {
	// Arrange.
	server := newNamespaceServer()
	vrfNID := uuid.New()
	remote := map[string]uuid.UUID{"10.0.1.0/24": uuid.New(), "10.0.2.0/24": uuid.New(), "10.0.3.0/24": uuid.New()}
	var listings []string
	handler := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && strings.Contains(r.URL.Path, "vrf-prefix-assignments"):
			listings = append(listings, r.URL.RawQuery)
			if r.URL.Query().Get("offset") == "0" {
				_, _ = io.WriteString(w, `{"count":2,"next":"http://nautobot/api/ipam/vrf-prefix-assignments/?offset=1","results":[`+assignmentJSON(remote["10.0.1.0/24"])+`]}`)
				return
			}
			if r.URL.Query().Get("offset") != "1" {
				t.Errorf("second listing offset = %q, want 1, the number of results the first page returned", r.URL.Query().Get("offset"))
			}
			_, _ = io.WriteString(w, `{"count":2,"results":[`+assignmentJSON(remote["10.0.2.0/24"])+`]}`)
		case r.Method == http.MethodGet && strings.Contains(r.URL.Path, "ipam/prefixes"):
			cidr := r.URL.Query().Get("prefix")
			_, _ = io.WriteString(w, remotePrefixJSON(remote[cidr], cidr))
		default:
			server.handler(w, r)
		}
	}
	e, cleanup := newExporterWithServer(t, handler)
	defer cleanup()
	seedActiveStatus(t, e)
	e.Cache.CacheVRF("Global", "blue", &CachedItem{ID: vrfNID, Name: "blue"})
	inv := devicetypes.NewInventory()
	blue := uuid.New()
	inv.VRFs[blue] = &devicetypes.CaniVRF{ID: blue, Name: "blue"}
	for cidr := range remote {
		id := uuid.New()
		inv.Prefixes[id] = &devicetypes.CaniPrefix{ID: id, Prefix: cidr, PrefixLen: 24, VRFs: []uuid.UUID{blue}}
	}
	result := &LoadResult{}

	// Act.
	if _, err := e.loadPrefixes(context.Background(), inv, nil, nil, result); err != nil {
		t.Fatalf("loadPrefixes returned error: %v", err)
	}

	// Assert.
	if len(listings) != 2 {
		t.Fatalf("assignment listings = %v, want one request per page of the VRF", listings)
	}
	for _, query := range listings {
		if !strings.Contains(query, "vrf="+vrfNID.String()) || strings.Contains(query, "prefix=") {
			t.Errorf("listing %q should filter by the VRF alone", query)
		}
	}
	if result.VRFPrefixAssignmentsSkipped != 2 || result.VRFPrefixAssignmentsCreated != 1 || len(result.Errors) != 0 {
		t.Errorf("skipped = %d, created = %d, errors = %v; want 2, 1, none",
			result.VRFPrefixAssignmentsSkipped, result.VRFPrefixAssignmentsCreated, result.Errors)
	}
	posts := server.posts["/ipam/vrf-prefix-assignments/"]
	if len(posts) != 1 {
		t.Fatalf("assignment POSTs = %d, want 1", len(posts))
	}
	var sent struct {
		Prefix wireIDRef `json:"prefix"`
	}
	if err := json.Unmarshal(posts[0], &sent); err != nil {
		t.Fatalf("decoding assignment: %v", err)
	}
	if sent.Prefix.ID != remote["10.0.3.0/24"].String() {
		t.Errorf("assigned prefix = %s, want the one the listing did not hold (%s)", sent.Prefix.ID, remote["10.0.3.0/24"])
	}
}

func TestLoadPrefixes_AssignsAVRFWhoseNameContainsASlash(t *testing.T) {
	// Arrange.
	server := newNamespaceServer()
	e, cleanup := newExporterWithServer(t, server.handler)
	defer cleanup()
	seedActiveStatus(t, e)
	vrfNID := uuid.New()
	e.Cache.CacheVRF("Global", "blue/green", &CachedItem{ID: vrfNID, Name: "blue/green"})
	inv := devicetypes.NewInventory()
	vrfID, prefixID := uuid.New(), uuid.New()
	inv.VRFs[vrfID] = &devicetypes.CaniVRF{ID: vrfID, Name: "blue/green"}
	inv.Prefixes[prefixID] = &devicetypes.CaniPrefix{ID: prefixID, Prefix: "10.0.0.0/24", PrefixLen: 24, VRFs: []uuid.UUID{vrfID}}
	result := &LoadResult{}

	// Act.
	if _, err := e.loadPrefixes(context.Background(), inv, nil, nil, result); err != nil {
		t.Fatalf("loadPrefixes returned error: %v", err)
	}

	// Assert.
	if len(result.Errors) != 0 || result.VRFPrefixAssignmentsCreated != 1 {
		t.Fatalf("created = %d, errors = %v; want 1 and none", result.VRFPrefixAssignmentsCreated, result.Errors)
	}
	posts := server.posts["/ipam/vrf-prefix-assignments/"]
	if len(posts) != 1 {
		t.Fatalf("assignment POSTs = %d, want 1", len(posts))
	}
	var sent struct {
		Vrf wireIDRef `json:"vrf"`
	}
	if err := json.Unmarshal(posts[0], &sent); err != nil {
		t.Fatalf("decoding assignment: %v", err)
	}
	if sent.Vrf.ID != vrfNID.String() {
		t.Errorf("assignment VRF = %s, want %s", sent.Vrf.ID, vrfNID)
	}
}

func TestLoadPrefixes_AssignsADuplicatedMembershipOnce(t *testing.T) {
	// Arrange.
	server := newNamespaceServer()
	e, cleanup := newExporterWithServer(t, server.handler)
	defer cleanup()
	seedActiveStatus(t, e)
	e.Cache.CacheVRF("Global", "blue", &CachedItem{ID: uuid.New(), Name: "blue"})
	inv, prefixID := memberPrefixInventory()
	inv.Prefixes[prefixID].VRFs = append(inv.Prefixes[prefixID].VRFs, inv.Prefixes[prefixID].VRFs[0])
	result := &LoadResult{}

	// Act.
	if _, err := e.loadPrefixes(context.Background(), inv, nil, nil, result); err != nil {
		t.Fatalf("loadPrefixes returned error: %v", err)
	}

	// Assert.
	if posts := server.posts["/ipam/vrf-prefix-assignments/"]; len(posts) != 1 {
		t.Errorf("assignment POSTs = %d, want 1", len(posts))
	}
	if result.VRFPrefixAssignmentsCreated != 1 || result.VRFPrefixAssignmentsSkipped != 1 || len(result.Errors) != 0 {
		t.Errorf("created = %d, skipped = %d, errors = %v; want 1, 1, none",
			result.VRFPrefixAssignmentsCreated, result.VRFPrefixAssignmentsSkipped, result.Errors)
	}
}
