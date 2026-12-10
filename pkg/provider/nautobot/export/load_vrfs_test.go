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
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/Cray-HPE/cani/pkg/devicetypes"
	"github.com/google/uuid"
)

func TestLoadVRFs_CreatesWhenMissing(t *testing.T) {
	vrfNID := uuid.New()
	posted := false
	handler := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.Contains(r.URL.Path, "ipam/vrfs") {
			if r.Method == http.MethodPost {
				posted = true
				w.WriteHeader(http.StatusCreated)
				_, _ = io.WriteString(w, fmt.Sprintf(`{"id":%q,"name":"LEGACY"}`, vrfNID.String()))
				return
			}
			w.WriteHeader(http.StatusOK)
			_, _ = io.WriteString(w, emptyListJSON)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, emptyListJSON)
	}
	e, cleanup := newExporterWithServer(t, handler)
	defer cleanup()
	seedGlobalNamespace(e, uuid.New())

	vrfID := uuid.New()
	inv := &devicetypes.Inventory{
		VRFs: map[uuid.UUID]*devicetypes.CaniVRF{
			vrfID: {ID: vrfID, Name: "LEGACY", RD: "65000:2000"},
		},
	}
	result := &LoadResult{}
	if err := e.loadVRFs(context.Background(), inv, result); err != nil {
		t.Fatalf("loadVRFs: %v", err)
	}
	if result.VRFsCreated != 1 {
		t.Errorf("VRFsCreated = %d, want 1", result.VRFsCreated)
	}
	if !posted {
		t.Error("expected a VRF create POST")
	}
	item, err := e.Cache.LookupCachedVRF("LEGACY")
	if err != nil || item == nil || item.ID != vrfNID {
		t.Errorf("cached VRF = %v (%v), want id %s", item, err, vrfNID)
	}
}

func TestLoadVRFs_SkipsExisting(t *testing.T) {
	vrfNID := uuid.New()
	handler := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.Contains(r.URL.Path, "ipam/vrfs") {
			if r.Method == http.MethodPost {
				t.Error("unexpected POST: VRF already exists and must not be recreated")
			}
			w.WriteHeader(http.StatusOK)
			_, _ = io.WriteString(w, fmt.Sprintf(`{"count":1,"results":[{"id":%q,"name":"LEGACY"}]}`, vrfNID.String()))
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, emptyListJSON)
	}
	e, cleanup := newExporterWithServer(t, handler)
	defer cleanup()
	seedGlobalNamespace(e, uuid.New())

	vrfID := uuid.New()
	inv := &devicetypes.Inventory{
		VRFs: map[uuid.UUID]*devicetypes.CaniVRF{
			vrfID: {ID: vrfID, Name: "LEGACY"},
		},
	}
	result := &LoadResult{}
	if err := e.loadVRFs(context.Background(), inv, result); err != nil {
		t.Fatalf("loadVRFs: %v", err)
	}
	if result.VRFsSkipped != 1 {
		t.Errorf("VRFsSkipped = %d, want 1", result.VRFsSkipped)
	}
	item, err := e.Cache.LookupCachedVRF("LEGACY")
	if err != nil || item == nil || item.ID != vrfNID {
		t.Errorf("cached VRF = %v (%v), want id %s", item, err, vrfNID)
	}
}

func TestBuildInterfaceEnrichment_AssignsVRF(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusOK, `{}`))
	defer cleanup()

	vrfNID := uuid.New()
	e.Cache.CacheVRF("Global", "LEGACY", &CachedItem{ID: vrfNID, Name: "LEGACY"})

	deviceID := uuid.New()
	spec := interfaceSpec{Name: "1/1/25", VRF: "LEGACY"}

	req, changed, unresolved, err := e.buildInterfaceEnrichment(deviceID, spec, map[int]uuid.UUID{})
	if err != nil {
		t.Fatalf("buildInterfaceEnrichment() error = %v", err)
	}
	if !changed {
		t.Fatal("buildInterfaceEnrichment: changed = false, want true")
	}
	if unresolved != 0 {
		t.Errorf("buildInterfaceEnrichment: unresolved = %d, want 0", unresolved)
	}
	blob, _ := json.Marshal(req)
	if !strings.Contains(string(blob), vrfNID.String()) {
		t.Errorf("enrichment payload missing vrf id %s:\n%s", vrfNID, blob)
	}
}

func TestEnsureVRFDeviceAssignment_CreatesWhenMissing(t *testing.T) {
	posted := false
	handler := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.Contains(r.URL.Path, "vrf-device-assignments") {
			if r.Method == http.MethodPost {
				posted = true
				w.WriteHeader(http.StatusCreated)
				_, _ = io.WriteString(w, fmt.Sprintf(`{"id":%q}`, uuid.New().String()))
				return
			}
			w.WriteHeader(http.StatusOK)
			_, _ = io.WriteString(w, emptyListJSON)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, emptyListJSON)
	}
	e, cleanup := newExporterWithServer(t, handler)
	defer cleanup()
	e.Cache.CacheVRF("Global", "LEGACY", &CachedItem{ID: uuid.New(), Name: "LEGACY"})

	if err := e.ensureVRFDeviceAssignment(context.Background(), uuid.New(), "LEGACY"); err != nil {
		t.Fatalf("ensureVRFDeviceAssignment() error = %v", err)
	}
	if !posted {
		t.Error("expected a vrf-device-assignment create POST")
	}
}

func TestEnsureVRFDeviceAssignment_SkipsWhenPresent(t *testing.T) {
	handler := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.Contains(r.URL.Path, "vrf-device-assignments") {
			if r.Method == http.MethodPost {
				t.Error("unexpected POST: assignment already exists and must not be recreated")
			}
			w.WriteHeader(http.StatusOK)
			_, _ = io.WriteString(w, fmt.Sprintf(`{"count":1,"results":[{"id":%q}]}`, uuid.New().String()))
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, emptyListJSON)
	}
	e, cleanup := newExporterWithServer(t, handler)
	defer cleanup()
	e.Cache.CacheVRF("Global", "LEGACY", &CachedItem{ID: uuid.New(), Name: "LEGACY"})

	if err := e.ensureVRFDeviceAssignment(context.Background(), uuid.New(), "LEGACY"); err != nil {
		t.Fatalf("ensureVRFDeviceAssignment() error = %v", err)
	}
}

func TestVRFRequest_LeavesOffAStatusVRFsMayNotUse(t *testing.T) {
	// Arrange.
	e, _, cleanup := statusExporter(t, "Reserved", contentTypeRack)
	defer cleanup()
	logged := captureClog(t)
	vrf := &devicetypes.CaniVRF{Name: "blue", ObjectMeta: devicetypes.ObjectMeta{Status: "Reserved"}}

	// Act.
	req, err := e.vrfRequest(vrf, uuid.New())

	// Assert.
	if err != nil {
		t.Fatalf("vrfRequest() error = %v", err)
	}
	if req.Status != nil {
		t.Errorf("request status = %+v, want none", req.Status)
	}
	for _, want := range []string{`VRF blue: status "Reserved" not sent`, contentTypeVRF} {
		if !strings.Contains(logged.String(), want) {
			t.Errorf("log = %q, want it to contain %q", logged.String(), want)
		}
	}
}
