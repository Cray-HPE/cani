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

// sentVLANRole is a minimal view of the VLAN create payload that exposes the
// optional role reference so tests can assert it was resolved and attached.
type sentVLANRole struct {
	Role *wireIDRef `json:"role"`
}

// vlanCreateServer captures the body of the ipam/vlans create POST and replies
// with the supplied status. Any other request receives an empty result list.
func vlanCreateServer(createStatus int, vlanNID uuid.UUID, captured *[]byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.Contains(r.URL.Path, "ipam/vlans") && r.Method == http.MethodPost {
			body, _ := io.ReadAll(r.Body)
			*captured = body
			w.WriteHeader(createStatus)
			_, _ = io.WriteString(w,
				`{"id":"`+vlanNID.String()+`","vid":100,"name":"vlan100","display":"vlan100"}`)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, emptyListJSON)
	}
}

// -----------------------------------------------------------------------------
// createVLAN — direct unit tests for the inner VLAN creator
// -----------------------------------------------------------------------------

func TestCreateVLAN_CreatesWithStatusFallback(t *testing.T) {
	vlanNID := uuid.New()
	var captured []byte
	e, cleanup := newExporterWithServer(t, vlanCreateServer(http.StatusCreated, vlanNID, &captured))
	defer cleanup()
	seedActiveStatus(t, e, contentTypeVLAN) // empty vlan.Status must fall back to "Active"

	// No Status set on the VLAN or in the exporter options: the default applies.
	vlan := &devicetypes.CaniVLAN{VID: 100, Name: "vlan100"}

	result := &LoadResult{}
	got, err := e.createVLAN(context.Background(), vlan, uuid.Nil, result)
	if err != nil {
		t.Fatalf("createVLAN() error = %v", err)
	}
	if got != vlanNID {
		t.Errorf("returned ID = %s, want %s", got, vlanNID)
	}
	if len(captured) == 0 {
		t.Fatal("expected a create POST body to be captured")
	}
}

func TestCreateVLAN_ResolvesRoleIntoPayload(t *testing.T) {
	vlanNID := uuid.New()
	var captured []byte
	e, cleanup := newExporterWithServer(t, vlanCreateServer(http.StatusCreated, vlanNID, &captured))
	defer cleanup()
	seedActiveStatus(t, e)

	roleID := uuid.New()
	e.Cache.roles["compute"] = &CachedItem{ID: roleID, Name: "compute", ContentTypes: []string{contentTypeVLAN}}

	vlan := &devicetypes.CaniVLAN{VID: 100, Name: "vlan100"}
	vlan.Status = "Active"
	vlan.Role = "compute"

	result := &LoadResult{}
	if _, err := e.createVLAN(context.Background(), vlan, uuid.Nil, result); err != nil {
		t.Fatalf("createVLAN() error = %v", err)
	}

	var payload sentVLANRole
	if err := json.Unmarshal(captured, &payload); err != nil {
		t.Fatalf("decode VLAN payload: %v\nbody: %s", err, captured)
	}
	if payload.Role == nil || payload.Role.ID != roleID.String() {
		t.Errorf("payload role = %v, want id %s", payload.Role, roleID)
	}
}

func TestCreateVLAN_DryRunSkipsCreate(t *testing.T) {
	var captured []byte
	e, cleanup := newExporterWithServer(t, vlanCreateServer(http.StatusCreated, uuid.New(), &captured))
	defer cleanup()
	seedActiveStatus(t, e)
	e.Options.DryRun = true

	vlan := &devicetypes.CaniVLAN{VID: 100, Name: "vlan100"}
	vlan.Status = "Active"

	result := &LoadResult{}
	got, err := e.createVLAN(context.Background(), vlan, uuid.Nil, result)
	if err != nil {
		t.Fatalf("createVLAN() error = %v", err)
	}
	if got == uuid.Nil {
		t.Error("dry-run should still return a non-nil placeholder ID")
	}
	if len(captured) != 0 {
		t.Errorf("expected no create POST in dry-run, captured %d bytes", len(captured))
	}
}

func TestCreateVLAN_ReturnsErrorWhenStatusLookupFails(t *testing.T) {
	// The status lookup returns 500 and "Active" is not seeded, so GetStatus —
	// and therefore createVLAN — fails before any VLAN POST.
	handler := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.Contains(r.URL.Path, "extras/statuses") {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = io.WriteString(w, `{"detail":"boom"}`)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, emptyListJSON)
	}
	e, cleanup := newExporterWithServer(t, handler)
	defer cleanup()

	vlan := &devicetypes.CaniVLAN{VID: 100, Name: "vlan100"}

	result := &LoadResult{}
	if _, err := e.createVLAN(context.Background(), vlan, uuid.Nil, result); err == nil {
		t.Fatal("expected an error when the status cannot be resolved")
	}
}

func TestCreateVLAN_ReturnsErrorOnNon201(t *testing.T) {
	var captured []byte
	e, cleanup := newExporterWithServer(t, vlanCreateServer(http.StatusBadRequest, uuid.New(), &captured))
	defer cleanup()
	seedActiveStatus(t, e)

	vlan := &devicetypes.CaniVLAN{VID: 100, Name: "vlan100"}
	vlan.Status = "Active"

	result := &LoadResult{}
	if _, err := e.createVLAN(context.Background(), vlan, uuid.Nil, result); err == nil {
		t.Fatal("expected an error when the VLAN create responds with 400")
	}
}
