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
	"net/http"
	"testing"

	"github.com/Cray-HPE/cani/pkg/devicetypes"
	"github.com/google/uuid"
)

// -----------------------------------------------------------------------------
// deviceExistsByID maps Nautobot's retrieve status onto a tri-state result:
// 200 -> exists, 404 -> definitively gone (no error), anything else -> error so
// a transient failure is never mistaken for a deletion.
// -----------------------------------------------------------------------------

func TestDeviceExistsByID_TrueWhenFound(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusOK, `{}`))
	defer cleanup()

	exists, err := e.deviceExistsByID(context.Background(), uuid.New())
	if err != nil {
		t.Fatalf("deviceExistsByID() error = %v", err)
	}
	if !exists {
		t.Error("expected exists=true for a 200 response")
	}
}

func TestDeviceExistsByID_FalseWithoutErrorOn404(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusNotFound, `{}`))
	defer cleanup()

	exists, err := e.deviceExistsByID(context.Background(), uuid.New())
	if err != nil {
		t.Fatalf("deviceExistsByID() error = %v, want nil for a 404", err)
	}
	if exists {
		t.Error("expected exists=false for a 404 response")
	}
}

func TestDeviceExistsByID_ErrorOnUnexpectedStatus(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusInternalServerError, `{}`))
	defer cleanup()

	if _, err := e.deviceExistsByID(context.Background(), uuid.New()); err == nil {
		t.Fatal("expected an error for a 500 response so a transient failure is not read as a deletion")
	}
}

// -----------------------------------------------------------------------------
// pruneStaleDeviceID drops a stored Nautobot ID only when the remote device is
// confirmed gone (404). It must leave the ID in place otherwise.
// -----------------------------------------------------------------------------

func TestPruneStaleDeviceID_NoStoredIDIsNoOp(t *testing.T) {
	// No client is needed: with no stored ID the method returns before any HTTP.
	e := &Exporter{}
	device := &devicetypes.CaniDeviceType{Name: "node-1"}

	e.pruneStaleDeviceID(context.Background(), device)

	if device.ExternalIDs != nil {
		t.Errorf("ExternalIDs should remain nil, got %+v", device.ExternalIDs)
	}
}

func TestPruneStaleDeviceID_RemovesIDWhenRemoteGone(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusNotFound, `{}`))
	defer cleanup()

	stale := uuid.New()
	device := &devicetypes.CaniDeviceType{
		Name:       "node-1",
		ObjectMeta: devicetypes.ObjectMeta{ExternalIDs: map[string]uuid.UUID{externalIDKeyNautobot: stale}},
	}

	e.pruneStaleDeviceID(context.Background(), device)

	if _, ok := device.ExternalIDs[externalIDKeyNautobot]; ok {
		t.Error("expected the stale Nautobot ID to be removed after a 404")
	}
}

func TestPruneStaleDeviceID_KeepsIDWhenRemoteExists(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusOK, `{}`))
	defer cleanup()

	live := uuid.New()
	device := &devicetypes.CaniDeviceType{
		Name:       "node-1",
		ObjectMeta: devicetypes.ObjectMeta{ExternalIDs: map[string]uuid.UUID{externalIDKeyNautobot: live}},
	}

	e.pruneStaleDeviceID(context.Background(), device)

	if device.ExternalIDs[externalIDKeyNautobot] != live {
		t.Error("expected the Nautobot ID to be retained when the remote device still exists")
	}
}

func TestPruneStaleDeviceID_KeepsIDOnTransientError(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusInternalServerError, `{}`))
	defer cleanup()

	id := uuid.New()
	device := &devicetypes.CaniDeviceType{
		Name:       "node-1",
		ObjectMeta: devicetypes.ObjectMeta{ExternalIDs: map[string]uuid.UUID{externalIDKeyNautobot: id}},
	}

	e.pruneStaleDeviceID(context.Background(), device)

	if device.ExternalIDs[externalIDKeyNautobot] != id {
		t.Error("a transient 500 must not delete the stored ID")
	}
}

// -----------------------------------------------------------------------------
// statusRef resolves a status name into a Nautobot reference union.
// -----------------------------------------------------------------------------

func TestStatusRef_BuildsReferenceFromCachedStatus(t *testing.T) {
	cache := NewLookupCache(nil)
	statusID := uuid.New()
	cache.statusesMu.Lock()
	cache.statuses["Active"] = &CachedItem{ID: statusID, Name: "Active", ContentTypes: []string{contentTypeInterface}}
	cache.statusesMu.Unlock()

	e := &Exporter{Cache: cache}
	got, err := e.statusRef("Active", contentTypeInterface)
	if err != nil {
		t.Fatalf("statusRef() error = %v", err)
	}
	if got != statusID {
		t.Errorf("status reference ID = %s, want %s", got, statusID)
	}
}

func TestStatusRef_ReturnsErrorWhenStatusUnresolvable(t *testing.T) {
	// Server reports no matching status and auto-creation is off (the default),
	// so GetStatus — and therefore statusRef — fails.
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusOK, `{"count":0,"results":[]}`))
	defer cleanup()

	if _, err := e.statusRef("Nonexistent", contentTypeInterface); err == nil {
		t.Fatal("expected an error when the status cannot be resolved")
	}
}
