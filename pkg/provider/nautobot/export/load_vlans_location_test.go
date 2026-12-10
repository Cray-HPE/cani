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
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/Cray-HPE/cani/pkg/devicetypes"
	"github.com/google/uuid"
)

func TestCreateVLAN_ScopesToLocation(t *testing.T) {
	vlanNID := uuid.New()
	var captured []byte
	e, cleanup := newExporterWithServer(t, vlanCreateServer(http.StatusCreated, vlanNID, &captured))
	defer cleanup()
	seedActiveStatus(t, e)

	locID := uuid.New()
	vlan := &devicetypes.CaniVLAN{VID: 100, Name: "vlan100"}
	vlan.Status = "Active"

	result := &LoadResult{}
	if _, err := e.createVLAN(context.Background(), vlan, locID, result); err != nil {
		t.Fatalf("createVLAN() error = %v", err)
	}
	if !strings.Contains(string(captured), locID.String()) {
		t.Errorf("VLAN payload missing location id %s:\n%s", locID, captured)
	}
}

func TestCreateVLAN_RetriesWithoutLocationOn400(t *testing.T) {
	vlanNID := uuid.New()
	locID := uuid.New()
	var bodies [][]byte
	handler := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodPost && strings.Contains(r.URL.Path, "ipam/vlans") {
			body, _ := io.ReadAll(r.Body)
			bodies = append(bodies, body)
			if strings.Contains(string(body), locID.String()) {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = io.WriteString(w, `{"location":["not allowed for this location type"]}`)
				return
			}
			w.WriteHeader(http.StatusCreated)
			_, _ = io.WriteString(w, fmt.Sprintf(`{"id":%q,"vid":100,"name":"vlan100"}`, vlanNID.String()))
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, emptyListJSON)
	}
	e, cleanup := newExporterWithServer(t, handler)
	defer cleanup()
	seedActiveStatus(t, e)

	vlan := &devicetypes.CaniVLAN{VID: 100, Name: "vlan100"}
	vlan.Status = "Active"

	result := &LoadResult{}
	got, err := e.createVLAN(context.Background(), vlan, locID, result)
	if err != nil {
		t.Fatalf("createVLAN() error = %v", err)
	}
	if got != vlanNID {
		t.Errorf("returned ID = %s, want %s", got, vlanNID)
	}
	if len(bodies) != 2 {
		t.Fatalf("expected 2 POST attempts (with then without location), got %d", len(bodies))
	}
	if !strings.Contains(string(bodies[0]), locID.String()) {
		t.Error("first attempt should include the location")
	}
	if strings.Contains(string(bodies[1]), locID.String()) {
		t.Error("retry should omit the location")
	}
}

func TestCreateVLAN_RetriesWithoutLocationOn500(t *testing.T) {
	vlanNID := uuid.New()
	locID := uuid.New()
	var bodies [][]byte
	handler := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodPost && strings.Contains(r.URL.Path, "ipam/vlans") {
			body, _ := io.ReadAll(r.Body)
			bodies = append(bodies, body)
			if strings.Contains(string(body), locID.String()) {
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = io.WriteString(w, `<!DOCTYPE html><html>Server Error</html>`)
				return
			}
			w.WriteHeader(http.StatusCreated)
			_, _ = io.WriteString(w, fmt.Sprintf(`{"id":%q,"vid":100,"name":"vlan100"}`, vlanNID.String()))
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, emptyListJSON)
	}
	e, cleanup := newExporterWithServer(t, handler)
	defer cleanup()
	seedActiveStatus(t, e)

	vlan := &devicetypes.CaniVLAN{VID: 100, Name: "vlan100"}
	vlan.Status = "Active"

	result := &LoadResult{}
	got, err := e.createVLAN(context.Background(), vlan, locID, result)
	if err != nil {
		t.Fatalf("createVLAN() error = %v", err)
	}
	if got != vlanNID {
		t.Errorf("returned ID = %s, want %s", got, vlanNID)
	}
	if len(bodies) != 2 {
		t.Fatalf("expected 2 POST attempts (with then without location), got %d", len(bodies))
	}
	if strings.Contains(string(bodies[1]), locID.String()) {
		t.Error("retry should omit the location")
	}
}
