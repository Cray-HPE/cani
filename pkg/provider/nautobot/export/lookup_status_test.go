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

// fakeStatus is a Nautobot that holds at most one status. It answers a list
// lookup, a retrieve, a create and a PATCH, and records what it was asked.
type fakeStatus struct {
	id           uuid.UUID
	name         string
	contentTypes []string // nil while Nautobot holds no such status
	requests     []string // the method of each request, in order
	written      []string // the content types of the last POST or PATCH
}

// object is the status as Nautobot returns it.
func (s *fakeStatus) object() map[string]any {
	return map[string]any{"id": s.id.String(), "name": s.name, "display": s.name, "content_types": s.contentTypes}
}

func (s *fakeStatus) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.requests = append(s.requests, r.Method)
	w.Header().Set("Content-Type", "application/json")
	switch {
	case r.Method == http.MethodPost || r.Method == http.MethodPatch:
		s.write(w, r)
	case strings.Contains(r.URL.Path, s.id.String()) || s.contentTypes != nil:
		s.read(w, r)
	default:
		_, _ = io.WriteString(w, emptyListJSON)
	}
}

// write stores the content types a POST or a PATCH carries and answers with
// the status as it then is.
func (s *fakeStatus) write(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ContentTypes []string `json:"content_types"`
	}
	raw, _ := io.ReadAll(r.Body)
	_ = json.Unmarshal(raw, &body)
	s.written, s.contentTypes = body.ContentTypes, body.ContentTypes
	if r.Method == http.MethodPost {
		w.WriteHeader(http.StatusCreated)
	}
	_ = json.NewEncoder(w).Encode(s.object())
}

// read answers a retrieve with the status and a list lookup with a page that
// holds it.
func (s *fakeStatus) read(w http.ResponseWriter, r *http.Request) {
	if strings.Contains(r.URL.Path, s.id.String()) {
		_ = json.NewEncoder(w).Encode(s.object())
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"count": 1, "results": []any{s.object()}})
}

// statusExporter wires an exporter to a fake Nautobot that holds the status
// name with the given content types, or no status when there are none.
func statusExporter(t *testing.T, name string, contentTypes ...string) (*Exporter, *fakeStatus, func()) {
	t.Helper()
	status := &fakeStatus{id: uuid.New(), name: name, contentTypes: contentTypes}
	e, cleanup := newExporterWithServer(t, status.ServeHTTP)
	return e, status, cleanup
}

func TestGetStatusFor_LeavesAStatusThatListsTheKindAsItIs(t *testing.T) {
	// Arrange.
	e, nautobot, cleanup := statusExporter(t, "Connected", contentTypeCable)
	defer cleanup()
	e.Cache.SetCreateStatuses(true)

	// Act.
	first, err := e.Cache.GetStatusFor("Connected", contentTypeCable)
	if err != nil {
		t.Fatalf("GetStatusFor() error = %v", err)
	}
	second, err := e.Cache.GetStatusFor("Connected", contentTypeCable)
	if err != nil {
		t.Fatalf("second GetStatusFor() error = %v", err)
	}

	// Assert.
	if first.ID != nautobot.id || second.ID != nautobot.id {
		t.Errorf("status IDs = %s, %s, want %s", first.ID, second.ID, nautobot.id)
	}
	if got := strings.Join(nautobot.requests, ","); got != http.MethodGet {
		t.Errorf("requests = %s, want the one lookup", got)
	}
}

func TestGetStatusFor_AddsContentTypeOnceWhenStatusesMayChange(t *testing.T) {
	// Arrange.
	e, nautobot, cleanup := statusExporter(t, "Reserved", contentTypeRack, contentTypeIPAddress)
	defer cleanup()
	e.Cache.SetCreateStatuses(true)

	// Act.
	first, err := e.Cache.GetStatusFor("Reserved", contentTypeDevice)
	if err != nil {
		t.Fatalf("GetStatusFor() error = %v", err)
	}
	second, err := e.Cache.GetStatusFor("Reserved", contentTypeDevice)
	if err != nil {
		t.Fatalf("second GetStatusFor() error = %v", err)
	}

	// Assert.
	if first.ID != nautobot.id || second.ID != nautobot.id {
		t.Errorf("status IDs = %s, %s, want %s", first.ID, second.ID, nautobot.id)
	}
	want := strings.Join([]string{contentTypeRack, contentTypeIPAddress, contentTypeDevice}, ",")
	if got := strings.Join(nautobot.written, ","); got != want {
		t.Errorf("PATCH content_types = %s, want %s", got, want)
	}
	if got := strings.Join(nautobot.requests, ","); got != "GET,GET,PATCH" {
		t.Errorf("requests = %s, want the lookup, one read and one PATCH", got)
	}
}

func TestGetStatusFor_CreatesAMissingStatusForTheKindAsking(t *testing.T) {
	// Arrange.
	e, nautobot, cleanup := statusExporter(t, "Burn-in")
	defer cleanup()
	e.Cache.SetCreateStatuses(true)

	// Act.
	status, err := e.Cache.GetStatusFor("Burn-in", contentTypeLocation)

	// Assert.
	if err != nil {
		t.Fatalf("GetStatusFor() error = %v", err)
	}
	if status.ID != nautobot.id {
		t.Errorf("status ID = %s, want the created status %s", status.ID, nautobot.id)
	}
	if got := strings.Join(nautobot.written, ","); got != contentTypeLocation {
		t.Errorf("POSTed content types = %s, want %s alone", got, contentTypeLocation)
	}
	if got := strings.Join(nautobot.requests, ","); got != "GET,POST" {
		t.Errorf("requests = %s, want the lookup and one POST", got)
	}
}

func TestGetStatusFor_RefusesAStatusItMayNotChange(t *testing.T) {
	// Arrange.
	e, nautobot, cleanup := statusExporter(t, "Reserved", contentTypeRack)
	defer cleanup()

	// Act.
	_, err := e.Cache.GetStatusFor("Reserved", contentTypeDevice)

	// Assert.
	if err == nil || !strings.Contains(err.Error(), "Reserved") || !strings.Contains(err.Error(), contentTypeDevice) {
		t.Errorf("error = %v, want one naming the status and %s", err, contentTypeDevice)
	}
	if nautobot.written != nil {
		t.Errorf("status was written with %v, want no PATCH", nautobot.written)
	}
}

func TestCreateRackFromCaniRack_NamesTheStatusRacksMayNotUse(t *testing.T) {
	// Arrange.
	e, nautobot, cleanup := statusExporter(t, "Reserved", contentTypeDevice)
	defer cleanup()
	e.Options.DefaultLocation = "DC1"
	e.Cache.locations["DC1"] = &CachedItem{ID: uuid.New(), Name: "DC1"}
	rack := &devicetypes.CaniRackType{Name: "R1", ObjectMeta: devicetypes.ObjectMeta{Status: "Reserved"}}

	// Act.
	_, err := e.createRackFromCaniRack(context.Background(), rack, devicetypes.NewInventory(), nil, &LoadResult{})

	// Assert.
	if err == nil || !strings.Contains(err.Error(), "Reserved") || !strings.Contains(err.Error(), contentTypeRack) {
		t.Errorf("error = %v, want one naming the status and %s", err, contentTypeRack)
	}
	if got := strings.Join(nautobot.requests, ","); got != "GET,GET" {
		t.Errorf("requests = %s, want the lookup and one read", got)
	}
}
