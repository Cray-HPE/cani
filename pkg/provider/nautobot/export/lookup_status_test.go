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

// TestGetStatusFor_LeavesAStatusThatListsTheKindAsItIs verifies that a status
// Nautobot already lists for the kind of object asking is used as it is,
// with create_statuses on.
//
// Why it matters: the export used to give every status it found the device,
// module, rack and IPAM content types, so Connected, which Nautobot lists for
// cables alone, was offered for devices, modules, racks, prefixes, IP
// addresses and VLANs as well.
// Inputs: a status Connected whose Nautobot record lists dcim.cable, asked
// for twice for cables, with create_statuses on.
// Outputs: the status, and one request in all: the lookup.
// Data choice: create_statuses on is the setting the status was widened
// under; asking twice proves the content types are cached with the status.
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

// TestGetStatusFor_AddsContentTypeOnceWhenStatusesMayChange verifies that a
// status missing the content type of the object asking gains that one,
// keeping the types it had, and is not read again for the next object.
//
// Why it matters: Nautobot refuses an object whose status does not list its
// kind; an update that replaced the status's content types would break the
// objects that already use it, and one that added more would offer the status
// where it does not belong.
// Inputs: a status Reserved whose Nautobot record lists dcim.rack and
// ipam.ipaddress, asked for twice for devices, with create_statuses on.
// Outputs: one PATCH carrying the two types it had and dcim.device, after the
// lookup and one fresh read.
// Data choice: two existing types prove the update appends instead of
// replacing; two calls prove the content types are cached.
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

// TestGetStatusFor_CreatesAMissingStatusForTheKindAsking verifies that a
// status Nautobot lacks is created for the content type of the object asking
// for it, and for no other.
//
// Why it matters: every status the export created listed devices, racks,
// modules and three IPAM kinds, whatever used it. That list left out
// locations, so Nautobot refused the location the status was created for.
// Inputs: a status Nautobot does not hold, asked for by a location, with
// create_statuses on.
// Outputs: the created status, and one POST whose content types are
// dcim.location alone.
// Data choice: a location is the first object an export writes, and its
// content type is one the old list lacked.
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

// TestGetStatusFor_RefusesAStatusItMayNotChange verifies that a status
// without the content type is an error, and is left alone, when
// create_statuses is off.
//
// Why it matters: with create_statuses off the export must not edit catalog
// objects, and sending the status anyway would make Nautobot refuse the
// object with an error that names neither the status nor the kind.
// Inputs: a status Reserved whose Nautobot record lists dcim.rack only, asked
// for by a device, with create_statuses off.
// Outputs: an error naming the status and the content type, and no PATCH.
// Data choice: the status exists, so only its content types refuse it.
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

// TestCreateRackFromCaniRack_NamesTheStatusRacksMayNotUse verifies that a
// rack whose status does not list racks is refused with the reason, when
// create_statuses is off.
//
// Why it matters: the rack phase reported every status failure as "status
// not found", which sent the operator looking for a status Nautobot holds.
// Inputs: a rack with the status Reserved, which the fake Nautobot lists for
// dcim.device alone, at a cached location, with create_statuses off.
// Outputs: an error naming the status and dcim.rack, after the lookup and
// one read, with no rack sent.
// Data choice: the status lists devices, so a rack phase that asked for the
// device content type would pass.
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
