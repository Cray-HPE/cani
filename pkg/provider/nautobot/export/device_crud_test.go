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
	"strings"
	"testing"

	"github.com/Cray-HPE/cani/pkg/devicetypes"
	"github.com/google/uuid"
)

// seedDeviceRefs pre-populates the cache with the device type, location and
// role the mapper resolves (plus the "Active" status). Keys match the device
// built by newMappableDevice, so the mapper resolves every reference from the
// cache and issues no HTTP of its own — each CRUD helper then makes exactly one
// request.
func seedDeviceRefs(t *testing.T, e *Exporter) {
	t.Helper()
	e.Cache.deviceTypesMu.Lock()
	e.Cache.deviceTypes["hpe-dl380"] = &CachedItem{ID: uuid.New(), Name: "ProLiant DL380"}
	e.Cache.deviceTypesMu.Unlock()
	e.Cache.locationsMu.Lock()
	e.Cache.locations["DC1"] = &CachedItem{ID: uuid.New(), Name: "DC1"}
	e.Cache.locationsMu.Unlock()
	e.Cache.rolesMu.Lock()
	e.Cache.roles["Compute"] = &CachedItem{ID: uuid.New(), Name: "Compute", ContentTypes: []string{contentTypeDevice}}
	e.Cache.rolesMu.Unlock()
	seedActiveStatus(t, e)
}

// newMappableDevice builds a device whose references match seedDeviceRefs.
func newMappableDevice(name string) *devicetypes.CaniDeviceType {
	return &devicetypes.CaniDeviceType{
		Name:       name,
		Slug:       "hpe-dl380",
		ObjectMeta: devicetypes.ObjectMeta{Status: "Active", Role: "Compute"},
	}
}

// newCrudMapper wires a mapper to the exporter cache with defaults that match
// the seeded references.
func newCrudMapper(e *Exporter) *DeviceMapper {
	return NewDeviceMapper(e.Cache, &MapperOpts{
		DefaultLocation: "DC1",
		DefaultStatus:   "Active",
		DefaultRole:     "Compute",
	})
}

// containsName reports whether names contains want.
func containsName(names []string, want string) bool {
	for _, n := range names {
		if n == want {
			return true
		}
	}
	return false
}

// -----------------------------------------------------------------------------
// createDevice
// -----------------------------------------------------------------------------

func TestCreateDevice_DryRunRecordsWithoutHTTP(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusCreated, `{}`))
	defer cleanup()
	seedDeviceRefs(t, e)
	e.Options.DryRun = true

	result := &LoadResult{}
	if err := e.createDevice(context.Background(), newMappableDevice("compute-001"), newCrudMapper(e), result); err != nil {
		t.Fatalf("createDevice() error = %v", err)
	}
	if !containsName(result.Created, "compute-001"+suffixDryRun) {
		t.Errorf("expected dry-run entry in Created, got %v", result.Created)
	}
	if calls != 0 {
		t.Errorf("expected no HTTP calls in dry-run, got %d", calls)
	}
}

func TestCreateDevice_CreatesOn201(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusCreated, `{}`))
	defer cleanup()
	seedDeviceRefs(t, e)

	result := &LoadResult{}
	if err := e.createDevice(context.Background(), newMappableDevice("compute-001"), newCrudMapper(e), result); err != nil {
		t.Fatalf("createDevice() error = %v", err)
	}
	if !containsName(result.Created, "compute-001") {
		t.Errorf("expected compute-001 in Created, got %v", result.Created)
	}
	if calls != 1 {
		t.Errorf("expected exactly one device POST, got %d", calls)
	}
}

func TestCreateDevice_ReturnsErrorOnNon201(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusBadRequest, `{"detail":"bad request"}`))
	defer cleanup()
	seedDeviceRefs(t, e)

	result := &LoadResult{}
	if err := e.createDevice(context.Background(), newMappableDevice("compute-001"), newCrudMapper(e), result); err == nil {
		t.Fatal("expected an error when device create responds with 400")
	}
	if calls != 1 {
		t.Errorf("expected exactly one failed device POST, got %d", calls)
	}
}

func TestCreateDevice_ReturnsFriendlyStatusContentTypeError(t *testing.T) {
	var calls int
	body := `{"status":["Related object not found using the provided value"]}`
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusBadRequest, body))
	defer cleanup()
	seedDeviceRefs(t, e)

	result := &LoadResult{}
	err := e.createDevice(context.Background(), newMappableDevice("compute-001"), newCrudMapper(e), result)
	if err == nil || !strings.Contains(err.Error(), "does not support dcim.device content type") {
		t.Fatalf("expected a friendly content-type error, got %v", err)
	}
	if calls != 1 {
		t.Errorf("expected exactly one failed device POST, got %d", calls)
	}
}

func TestCreateDevice_ReturnsMapperErrorForNilDevice(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusCreated, `{}`))
	defer cleanup()

	if err := e.createDevice(context.Background(), nil, newCrudMapper(e), &LoadResult{}); err == nil {
		t.Fatal("expected an error when the device is nil")
	}
	if calls != 0 {
		t.Errorf("expected no HTTP when mapping fails, got %d", calls)
	}
}

// -----------------------------------------------------------------------------
// updateDevice
// -----------------------------------------------------------------------------

func TestUpdateDevice_DryRunRecordsWithoutHTTP(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusOK, `{}`))
	defer cleanup()
	seedDeviceRefs(t, e)
	e.Options.DryRun = true

	result := &LoadResult{}
	if err := e.updateDevice(context.Background(), newMappableDevice("compute-001"), uuid.New(), nil, newCrudMapper(e), result); err != nil {
		t.Fatalf("updateDevice() error = %v", err)
	}
	if !containsName(result.Updated, "compute-001"+suffixDryRun) {
		t.Errorf("expected dry-run entry in Updated, got %v", result.Updated)
	}
	if calls != 0 {
		t.Errorf("expected no HTTP calls in dry-run, got %d", calls)
	}
}

func TestUpdateDevice_UpdatesOn200(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusOK, `{}`))
	defer cleanup()
	seedDeviceRefs(t, e)

	result := &LoadResult{}
	if err := e.updateDevice(context.Background(), newMappableDevice("compute-001"), uuid.New(), nil, newCrudMapper(e), result); err != nil {
		t.Fatalf("updateDevice() error = %v", err)
	}
	if !containsName(result.Updated, "compute-001") {
		t.Errorf("expected compute-001 in Updated, got %v", result.Updated)
	}
	if calls != 1 {
		t.Errorf("expected exactly one device PATCH, got %d", calls)
	}
}

func TestUpdateDevice_ReturnsErrorOnNon200(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusInternalServerError, `{}`))
	defer cleanup()
	seedDeviceRefs(t, e)

	result := &LoadResult{}
	if err := e.updateDevice(context.Background(), newMappableDevice("compute-001"), uuid.New(), nil, newCrudMapper(e), result); err == nil {
		t.Fatal("expected an error when device update responds with 500")
	}
	if calls != 1 {
		t.Errorf("expected exactly one failed device PATCH, got %d", calls)
	}
}

func TestUpdateDevice_ReturnsMapperErrorForNilDevice(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusOK, `{}`))
	defer cleanup()

	if err := e.updateDevice(context.Background(), nil, uuid.New(), nil, newCrudMapper(e), &LoadResult{}); err == nil {
		t.Fatal("expected an error when the device is nil")
	}
	if calls != 0 {
		t.Errorf("expected no HTTP when mapping fails, got %d", calls)
	}
}

// -----------------------------------------------------------------------------
// createRack
// -----------------------------------------------------------------------------

func TestCreateRack_DryRunRecordsWithoutHTTP(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusCreated, `{}`))
	defer cleanup()
	seedDeviceRefs(t, e)
	e.Options.DryRun = true

	result := &LoadResult{}
	if err := e.createRack(context.Background(), newMappableDevice("rack-1"), newCrudMapper(e), result); err != nil {
		t.Fatalf("createRack() error = %v", err)
	}
	if !containsName(result.RacksCreated, "rack-1"+suffixDryRun) {
		t.Errorf("expected dry-run entry in RacksCreated, got %v", result.RacksCreated)
	}
	if calls != 0 {
		t.Errorf("expected no HTTP calls in dry-run, got %d", calls)
	}
}

func TestCreateRack_CreatesOn201(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusCreated, `{}`))
	defer cleanup()
	seedDeviceRefs(t, e)

	result := &LoadResult{}
	if err := e.createRack(context.Background(), newMappableDevice("rack-1"), newCrudMapper(e), result); err != nil {
		t.Fatalf("createRack() error = %v", err)
	}
	if !containsName(result.RacksCreated, "rack-1") {
		t.Errorf("expected rack-1 in RacksCreated, got %v", result.RacksCreated)
	}
	if calls != 1 {
		t.Errorf("expected exactly one rack POST, got %d", calls)
	}
}

func TestCreateRack_ReturnsErrorOnNon201(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusBadRequest, `{"detail":"bad"}`))
	defer cleanup()
	seedDeviceRefs(t, e)

	result := &LoadResult{}
	if err := e.createRack(context.Background(), newMappableDevice("rack-1"), newCrudMapper(e), result); err == nil {
		t.Fatal("expected an error when rack create responds with 400")
	}
	if calls != 1 {
		t.Errorf("expected exactly one failed rack POST, got %d", calls)
	}
}

func TestCreateRack_ReturnsMapperErrorForNilDevice(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusCreated, `{}`))
	defer cleanup()

	if err := e.createRack(context.Background(), nil, newCrudMapper(e), &LoadResult{}); err == nil {
		t.Fatal("expected an error when the rack device is nil")
	}
	if calls != 0 {
		t.Errorf("expected no HTTP when mapping fails, got %d", calls)
	}
}
