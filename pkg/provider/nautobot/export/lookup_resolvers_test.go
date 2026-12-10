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
	"fmt"
	"net/http"
	"testing"

	"github.com/google/uuid"
)

// -----------------------------------------------------------------------------
// GetDeviceType / GetStatus / GetRole / GetDeviceByName — API-fetch paths.
// These complement the existing cache-hit tests by exercising the live lookup,
// the non-200 error branch, and the not-found branch with create flags off
// (the Exporter default), which is how a strict export resolves references.
// -----------------------------------------------------------------------------

func TestGetDeviceType_FetchesAndCaches(t *testing.T) {
	dtID := uuid.New()
	var calls int
	body := fmt.Sprintf(`{"count":1,"results":[{"id":%q,"model":"hpe-dl380","display":"HPE DL380"}]}`, dtID.String())
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusOK, body))
	defer cleanup()

	item, err := e.Cache.GetDeviceType("hpe-dl380")
	if err != nil {
		t.Fatalf("GetDeviceType() error = %v", err)
	}
	if item == nil || item.ID != dtID {
		t.Fatalf("expected device type %s, got %+v", dtID, item)
	}

	e.Cache.deviceTypesMu.RLock()
	cached, ok := e.Cache.deviceTypes["hpe-dl380"]
	e.Cache.deviceTypesMu.RUnlock()
	if !ok || cached.ID != dtID {
		t.Errorf("expected hpe-dl380 cached after lookup, got %+v (ok=%v)", cached, ok)
	}
}

func TestGetDeviceType_NonOKReturnsError(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusInternalServerError, `{"detail":"boom"}`))
	defer cleanup()

	if _, err := e.Cache.GetDeviceType("hpe-dl380"); err == nil {
		t.Fatal("expected an error when the device-type list responds with 500")
	}
}

func TestGetDeviceType_NotFoundWithoutCreateReturnsError(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusOK, emptyListJSON))
	defer cleanup()

	if _, err := e.Cache.GetDeviceType("ghost-device-type"); err == nil {
		t.Fatal("expected an error when the device type is missing and create is disabled")
	}
}

func TestGetStatus_FetchesAndCaches(t *testing.T) {
	stID := uuid.New()
	var calls int
	body := fmt.Sprintf(`{"count":1,"results":[%s]}`, refObjectJSON(stID, "Active"))
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusOK, body))
	defer cleanup()

	item, err := e.Cache.GetStatus("Active")
	if err != nil {
		t.Fatalf("GetStatus() error = %v", err)
	}
	if item == nil || item.ID != stID {
		t.Fatalf("expected status %s, got %+v", stID, item)
	}

	e.Cache.statusesMu.RLock()
	cached, ok := e.Cache.statuses["Active"]
	e.Cache.statusesMu.RUnlock()
	if !ok || cached.ID != stID {
		t.Errorf("expected Active cached after lookup, got %+v (ok=%v)", cached, ok)
	}
}

func TestGetStatus_NonOKReturnsError(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusServiceUnavailable, `{"detail":"down"}`))
	defer cleanup()

	if _, err := e.Cache.GetStatus("Active"); err == nil {
		t.Fatal("expected an error when the status list responds with 503")
	}
}

func TestGetStatus_NotFoundWithoutCreateReturnsError(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusOK, emptyListJSON))
	defer cleanup()

	if _, err := e.Cache.GetStatus("Ghost"); err == nil {
		t.Fatal("expected an error when the status is missing and create is disabled")
	}
}

func TestGetRole_FetchesAndCaches(t *testing.T) {
	roleID := uuid.New()
	var calls int
	body := fmt.Sprintf(`{"count":1,"results":[%s]}`, refObjectJSON(roleID, "Compute"))
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusOK, body))
	defer cleanup()

	item, err := e.Cache.GetRole("Compute")
	if err != nil {
		t.Fatalf("GetRole() error = %v", err)
	}
	if item == nil || item.ID != roleID {
		t.Fatalf("expected role %s, got %+v", roleID, item)
	}

	e.Cache.rolesMu.RLock()
	cached, ok := e.Cache.roles["Compute"]
	e.Cache.rolesMu.RUnlock()
	if !ok || cached.ID != roleID {
		t.Errorf("expected Compute cached after lookup, got %+v (ok=%v)", cached, ok)
	}
}

func TestGetRole_NonOKReturnsError(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusInternalServerError, `{"detail":"boom"}`))
	defer cleanup()

	if _, err := e.Cache.GetRole("Compute"); err == nil {
		t.Fatal("expected an error when the role list responds with 500")
	}
}

func TestGetRole_NotFoundWithoutCreateReturnsError(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusOK, emptyListJSON))
	defer cleanup()

	if _, err := e.Cache.GetRole("Ghost"); err == nil {
		t.Fatal("expected an error when the role is missing and create is disabled")
	}
}

func TestGetDeviceByName_FetchesAndCaches(t *testing.T) {
	devID := uuid.New()
	var calls int
	body := fmt.Sprintf(`{"count":1,"results":[%s]}`, refObjectJSON(devID, "compute-001"))
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusOK, body))
	defer cleanup()

	item, err := e.Cache.GetDeviceByName("compute-001")
	if err != nil {
		t.Fatalf("GetDeviceByName() error = %v", err)
	}
	if item == nil || item.ID != devID {
		t.Fatalf("expected device %s, got %+v", devID, item)
	}

	e.Cache.devicesMu.RLock()
	cached, ok := e.Cache.devices["compute-001"]
	e.Cache.devicesMu.RUnlock()
	if !ok || cached.ID != devID {
		t.Errorf("expected compute-001 cached after lookup, got %+v (ok=%v)", cached, ok)
	}
}

func TestGetDeviceByName_NonOKReturnsError(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusInternalServerError, `{"detail":"boom"}`))
	defer cleanup()

	if _, err := e.Cache.GetDeviceByName("compute-001"); err == nil {
		t.Fatal("expected an error when the device list responds with 500")
	}
}

func TestGetDeviceByName_NotFoundReturnsNilNil(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusOK, emptyListJSON))
	defer cleanup()

	item, err := e.Cache.GetDeviceByName("nope")
	if err != nil {
		t.Fatalf("GetDeviceByName() unexpected error = %v", err)
	}
	if item != nil {
		t.Errorf("expected nil item for a missing device, got %+v", item)
	}
}

func TestGetRoleFor_LeavesARoleThatListsTheKindAsItIs(t *testing.T) {
	// Arrange.
	roleID := uuid.New()
	var requests []string
	e, cleanup := newExporterWithServer(t, func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.Method)
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"count":1,"results":[{"id":%q,"name":"SpineSwitch","display":"SpineSwitch","content_types":[%q]}]}`,
			roleID.String(), contentTypeDevice)
	})
	defer cleanup()
	e.Cache.SetCreateRoles(true)

	// Act.
	first, err := e.Cache.GetRoleFor("SpineSwitch", contentTypeDevice)
	if err != nil {
		t.Fatalf("GetRoleFor() error = %v", err)
	}
	second, err := e.Cache.GetRoleFor("SpineSwitch", contentTypeDevice)
	if err != nil {
		t.Fatalf("second GetRoleFor() error = %v", err)
	}

	// Assert.
	if first.ID != roleID || second.ID != roleID {
		t.Errorf("role IDs = %s, %s, want %s", first.ID, second.ID, roleID)
	}
	if len(requests) != 1 || requests[0] != http.MethodGet {
		t.Errorf("requests = %v, want the one lookup", requests)
	}
}
