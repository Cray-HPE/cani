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
	"net/http"
	"strings"
	"testing"

	"github.com/Cray-HPE/cani/pkg/devicetypes"
	"github.com/google/uuid"
)

// fruServer answers the two requests createFruFromCani makes: a GET list for
// the idempotency check and a POST to create the inventory item. postCalls
// counts only the create POSTs.
func fruServer(idempotencyBody string, createStatus int, createBody string, postCalls *int) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodPost && strings.Contains(r.URL.Path, "dcim/inventory-items") {
			*postCalls++
			w.WriteHeader(createStatus)
			_, _ = w.Write([]byte(createBody))
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(idempotencyBody))
	}
}

// newFruFixture builds a FRU plus the inventory and device-ID map needed to
// resolve its parent device. The parent device is named deviceName and is
// already "created" in Nautobot under a fresh UUID.
func newFruFixture(deviceName string) (*devicetypes.CaniFruType, *devicetypes.Inventory, map[string]uuid.UUID) {
	parentDeviceID := uuid.New()
	parentNautobotID := uuid.New()
	dev := &devicetypes.CaniDeviceType{Name: deviceName}
	fru := &devicetypes.CaniFruType{
		Name:       "psu-0",
		Device:     parentDeviceID,
		PartNumber: "P12345",
		Serial:     "SN-001",
	}
	inv := &devicetypes.Inventory{
		Devices: map[uuid.UUID]*devicetypes.CaniDeviceType{parentDeviceID: dev},
	}
	createdDeviceIDs := map[string]uuid.UUID{deviceName: parentNautobotID}
	return fru, inv, createdDeviceIDs
}

// -----------------------------------------------------------------------------
// createFruFromCani
// -----------------------------------------------------------------------------

func TestCreateFruFromCani_CreatesOn201(t *testing.T) {
	fruID := uuid.New()
	var postCalls int
	e, cleanup := newExporterWithServer(t, fruServer(emptyListJSON, http.StatusCreated,
		fmt.Sprintf(`{"id":%q,"display":"psu-0"}`, fruID.String()), &postCalls))
	defer cleanup()

	fru, inv, createdDeviceIDs := newFruFixture("compute-001")
	// Exercise the manufacturer and parent-FRU FK branches without extra HTTP.
	fru.Manufacturer = "HPE"
	seedManufacturer(e, "HPE")
	parentFru := uuid.New()
	fru.Parent = parentFru
	createdFruIDs := map[uuid.UUID]uuid.UUID{parentFru: uuid.New()}

	result := &LoadResult{}
	got, err := e.createFruFromCani(context.Background(), fru, inv, createdDeviceIDs, createdFruIDs, result)
	if err != nil {
		t.Fatalf("createFruFromCani() error = %v", err)
	}
	if got != fruID {
		t.Errorf("returned ID = %s, want %s", got, fruID)
	}
	if result.FrusCreated != 1 {
		t.Errorf("FrusCreated = %d, want 1", result.FrusCreated)
	}
	if postCalls != 1 {
		t.Errorf("expected exactly one create POST, got %d", postCalls)
	}
}

func TestCreateFruFromCani_SkipsWhenAlreadyExists(t *testing.T) {
	existingID := uuid.New()
	idempotency := fmt.Sprintf(`{"count":1,"results":[{"id":%q,"display":"psu-0"}]}`, existingID.String())
	var postCalls int
	e, cleanup := newExporterWithServer(t, fruServer(idempotency, http.StatusCreated, `{}`, &postCalls))
	defer cleanup()

	fru, inv, createdDeviceIDs := newFruFixture("compute-001")

	result := &LoadResult{}
	got, err := e.createFruFromCani(context.Background(), fru, inv, createdDeviceIDs, map[uuid.UUID]uuid.UUID{}, result)
	if err != nil {
		t.Fatalf("createFruFromCani() error = %v", err)
	}
	if got != existingID {
		t.Errorf("returned ID = %s, want existing %s", got, existingID)
	}
	if result.FrusSkipped != 1 {
		t.Errorf("FrusSkipped = %d, want 1", result.FrusSkipped)
	}
	if postCalls != 0 {
		t.Errorf("expected no create POST when the item already exists, got %d", postCalls)
	}
}

func TestCreateFruFromCani_DryRunSkipsCreate(t *testing.T) {
	var postCalls int
	e, cleanup := newExporterWithServer(t, fruServer(emptyListJSON, http.StatusCreated, `{}`, &postCalls))
	defer cleanup()
	e.Options.DryRun = true

	fru, inv, createdDeviceIDs := newFruFixture("compute-001")

	result := &LoadResult{}
	got, err := e.createFruFromCani(context.Background(), fru, inv, createdDeviceIDs, map[uuid.UUID]uuid.UUID{}, result)
	if err != nil {
		t.Fatalf("createFruFromCani() error = %v", err)
	}
	if got != uuid.Nil {
		t.Errorf("dry-run returned ID = %s, want Nil", got)
	}
	if result.FrusCreated != 1 {
		t.Errorf("FrusCreated = %d, want 1", result.FrusCreated)
	}
	if postCalls != 0 {
		t.Errorf("expected no create POST in dry-run, got %d", postCalls)
	}
}

func TestCreateFruFromCani_ErrorsWhenParentDeviceNotInInventory(t *testing.T) {
	var postCalls int
	e, cleanup := newExporterWithServer(t, fruServer(emptyListJSON, http.StatusCreated, `{}`, &postCalls))
	defer cleanup()

	fru, inv, createdDeviceIDs := newFruFixture("compute-001")
	fru.Device = uuid.New() // points at a device absent from the inventory

	result := &LoadResult{}
	if _, err := e.createFruFromCani(context.Background(), fru, inv, createdDeviceIDs, map[uuid.UUID]uuid.UUID{}, result); err == nil {
		t.Fatal("expected an error when the parent device is not in the inventory")
	}
}

func TestCreateFruFromCani_ErrorsWhenParentDeviceNotInNautobot(t *testing.T) {
	var postCalls int
	e, cleanup := newExporterWithServer(t, fruServer(emptyListJSON, http.StatusCreated, `{}`, &postCalls))
	defer cleanup()

	fru, inv, _ := newFruFixture("compute-001")

	result := &LoadResult{}
	// Empty createdDeviceIDs: the parent device was never created in Nautobot.
	if _, err := e.createFruFromCani(context.Background(), fru, inv, map[string]uuid.UUID{}, map[uuid.UUID]uuid.UUID{}, result); err == nil {
		t.Fatal("expected an error when the parent device is not in Nautobot")
	}
}

func TestCreateFruFromCani_ReturnsErrorOnNon201(t *testing.T) {
	var postCalls int
	e, cleanup := newExporterWithServer(t, fruServer(emptyListJSON, http.StatusBadRequest, `{"detail":"bad"}`, &postCalls))
	defer cleanup()

	fru, inv, createdDeviceIDs := newFruFixture("compute-001")

	result := &LoadResult{}
	if _, err := e.createFruFromCani(context.Background(), fru, inv, createdDeviceIDs, map[uuid.UUID]uuid.UUID{}, result); err == nil {
		t.Fatal("expected an error when inventory-item create responds with 400")
	}
}
