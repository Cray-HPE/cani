/*
 *
 *  MIT License
 *
 *  (C) Copyright 2023-2024 Hewlett Packard Enterprise Development LP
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

// sentVLAN is the minimal view of the VLANRequest body POSTed to /ipam/vlans/.
type sentVLAN struct {
	Vid         int       `json:"vid"`
	Name        string    `json:"name"`
	Status      wireIDRef `json:"status"`
	Description string    `json:"description"`
}

// -----------------------------------------------------------------------------
// loadVLANs — happy path (PASSING scenario)
// -----------------------------------------------------------------------------

func TestLoadVLANs_SendsCorrectPayloadAndReturnsMapping(t *testing.T) {
	// Arrange.

	vlanNID := uuid.New() // remote ID assigned to the created VLAN

	var posts [][]byte
	handler := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if !strings.Contains(r.URL.Path, "ipam/vlans") {
			w.WriteHeader(http.StatusOK)
			_, _ = io.WriteString(w, emptyListJSON)
			return
		}
		if r.Method == http.MethodPost {
			body, _ := io.ReadAll(r.Body)
			posts = append(posts, body)
			w.WriteHeader(http.StatusCreated)
			_, _ = io.WriteString(w,
				`{"id":"`+vlanNID.String()+`","vid":100,"name":"vlan100","display":"vlan100"}`)
			return
		}
		// GET lookup -> not found.
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, emptyListJSON)
	}

	e, cleanup := newExporterWithServer(t, handler)
	defer cleanup()
	statusID := seedActiveStatus(t, e)

	vlanID := uuid.New()
	inv := &devicetypes.Inventory{
		VLANs: map[uuid.UUID]*devicetypes.CaniVLAN{
			vlanID: {
				ID:          vlanID,
				VID:         100,
				Name:        "vlan100",
				Description: "prod",
				ObjectMeta:  devicetypes.ObjectMeta{Status: "Active"},
			},
		},
	}
	result := &LoadResult{}

	// Act.
	mapping, err := e.loadVLANs(context.Background(), inv, map[uuid.UUID]uuid.UUID{}, result)

	// Assert.
	if err != nil {
		t.Fatalf("loadVLANs returned error: %v", err)
	}
	if len(posts) != 1 {
		t.Fatalf("expected 1 VLAN create POST, got %d", len(posts))
	}

	vlan := decodeSentVLAN(t, posts[0])
	if vlan.Vid != 100 {
		t.Errorf("vid = %d, want 100", vlan.Vid)
	}
	if vlan.Name != "vlan100" {
		t.Errorf("name = %q, want vlan100", vlan.Name)
	}
	if vlan.Status.ID != statusID.String() {
		t.Errorf("status.id = %q, want %q", vlan.Status.ID, statusID)
	}
	if vlan.Description != "prod" {
		t.Errorf("description = %q, want prod", vlan.Description)
	}

	if result.VLANsCreated != 1 {
		t.Errorf("VLANsCreated = %d, want 1", result.VLANsCreated)
	}
	if mapping[vlanID] != vlanNID {
		t.Errorf("mapping[vlanID] = %s, want %s", mapping[vlanID], vlanNID)
	}
	if got := inv.VLANs[vlanID].ExternalIDs[externalIDKeyNautobot]; got != vlanNID {
		t.Errorf("ExternalIDs[nautobot] = %s, want %s", got, vlanNID)
	}
}

// -----------------------------------------------------------------------------
// loadVLANs — idempotency: an existing VLAN is skipped (negative scenario)
// -----------------------------------------------------------------------------

func TestLoadVLANs_SkipsExistingVLAN(t *testing.T) {
	// Arrange.

	existingNID := uuid.New()
	handler := func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			t.Errorf("unexpected POST to %s for an existing VLAN", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, emptyListJSON)
	}
	e, cleanup := newExporterWithServer(t, handler)
	defer cleanup()

	// Seed the cache so the lookup resolves without an API round-trip.
	// DefaultLocation is empty, so the cache key location segment is "".
	e.Cache.CacheVLAN(100, "", &CachedItem{ID: existingNID, Name: "vlan100"})

	vlanID := uuid.New()
	inv := &devicetypes.Inventory{
		VLANs: map[uuid.UUID]*devicetypes.CaniVLAN{
			vlanID: {
				ID:         vlanID,
				VID:        100,
				Name:       "vlan100",
				ObjectMeta: devicetypes.ObjectMeta{Status: "Active"},
			},
		},
	}
	result := &LoadResult{}

	// Act.
	mapping, err := e.loadVLANs(context.Background(), inv, map[uuid.UUID]uuid.UUID{}, result)

	// Assert.
	if err != nil {
		t.Fatalf("loadVLANs returned error: %v", err)
	}
	if result.VLANsSkipped != 1 {
		t.Errorf("VLANsSkipped = %d, want 1", result.VLANsSkipped)
	}
	if result.VLANsCreated != 0 {
		t.Errorf("VLANsCreated = %d, want 0", result.VLANsCreated)
	}
	if mapping[vlanID] != existingNID {
		t.Errorf("mapping[vlanID] = %s, want existing remote ID %s", mapping[vlanID], existingNID)
	}
}

func decodeSentVLAN(t *testing.T, body []byte) sentVLAN {
	t.Helper()
	var v sentVLAN
	if err := json.Unmarshal(body, &v); err != nil {
		t.Fatalf("decode VLAN payload: %v\nbody: %s", err, body)
	}
	return v
}

func TestLoadVLANs_DryRunCachesAPlannedVLAN(t *testing.T) {
	// Arrange.
	handler := func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			t.Errorf("dry run POSTed to %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, emptyListJSON)
	}
	e, cleanup := newExporterWithServer(t, handler)
	defer cleanup()
	seedActiveStatus(t, e)
	e.Options.DryRun = true
	e.Cache.SetDryRun(true)
	vlanID := uuid.New()
	inv := &devicetypes.Inventory{VLANs: map[uuid.UUID]*devicetypes.CaniVLAN{
		vlanID: {ID: vlanID, VID: 100, Name: "vlan100", ObjectMeta: devicetypes.ObjectMeta{Status: "Active"}},
	}}
	result := &LoadResult{}

	// Act.
	if _, err := e.loadVLANs(context.Background(), inv, map[uuid.UUID]uuid.UUID{}, result); err != nil {
		t.Fatalf("loadVLANs returned error: %v", err)
	}

	// Assert.
	if result.VLANsCreated != 1 {
		t.Errorf("VLANsCreated = %d, want 1", result.VLANsCreated)
	}
	cached, err := e.Cache.LookupVLAN(100, "")
	if err != nil || cached == nil || !cached.Planned {
		t.Errorf("cached VLAN = %+v, %v; want a Planned placeholder", cached, err)
	}
	if _, stamped := inv.VLANs[vlanID].ExternalIDs[externalIDKeyNautobot]; stamped {
		t.Errorf("dry run recorded a Nautobot ID on the VLAN: %v", inv.VLANs[vlanID].ExternalIDs)
	}
}
