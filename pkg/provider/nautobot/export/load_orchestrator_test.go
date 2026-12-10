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
	"strings"
	"testing"

	"github.com/Cray-HPE/cani/pkg/devicetypes"
	"github.com/google/uuid"
)

// loadDeviceServer answers the requests a single-device export makes:
//   - the device-create POST returns the supplied deviceID,
//   - the interface bulk POST returns one created interface,
//   - every list lookup (device-by-name, interface prefetch, role) is empty so
//     the orchestrator takes the create branch.
//
// calls counts every request so a test can assert the network was (or was not)
// touched.
func loadDeviceServer(deviceID, ifaceID uuid.UUID, calls *int) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		*calls++
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && strings.Contains(r.URL.Path, "dcim/interfaces"):
			w.WriteHeader(http.StatusCreated)
			fmt.Fprintf(w, `[{"id":%q,"name":"eth0","display":"eth0"}]`, ifaceID.String())
		case r.Method == http.MethodPost && strings.Contains(r.URL.Path, "dcim/devices"):
			w.WriteHeader(http.StatusCreated)
			fmt.Fprintf(w, `{"id":%q,"name":"compute-001","display":"compute-001"}`, deviceID.String())
		default:
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"count":0,"results":[]}`))
		}
	}
}

// -----------------------------------------------------------------------------
// Load — top-level orchestrator
// -----------------------------------------------------------------------------

func TestLoad_EmptyInventorySucceedsWithoutNetwork(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusOK, emptyListJSON))
	defer cleanup()
	// Seeding Active lets the interface phase resolve its status from cache, so
	// an empty inventory needs no network at all.
	seedActiveStatus(t, e)

	if err := e.Load(&devicetypes.Inventory{}); err != nil {
		t.Fatalf("Load(empty) error = %v", err)
	}
	if calls != 0 {
		t.Errorf("expected no HTTP for an empty inventory, got %d calls", calls)
	}
}

func TestLoad_AggregatesPhaseErrors(t *testing.T) {
	// The rack lookup fails, so Phase 1 records an error and Load surfaces it as
	// an aggregated failure after running the remaining phases.
	handler := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.Contains(r.URL.Path, "dcim/racks") {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"detail":"boom"}`))
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(emptyListJSON))
	}
	e, cleanup := newExporterWithServer(t, handler)
	defer cleanup()
	seedActiveStatus(t, e)

	inv := &devicetypes.Inventory{
		Racks: map[uuid.UUID]*devicetypes.CaniRackType{
			uuid.New(): {Name: "rack-1"},
		},
	}

	err := e.Load(inv)
	if err == nil || !strings.Contains(err.Error(), "errors during sync") {
		t.Fatalf("expected an aggregated sync error, got %v", err)
	}
}

func TestLoad_CreatesDeviceAndStampsExternalID(t *testing.T) {
	deviceID := uuid.New()
	ifaceID := uuid.New()
	var calls int
	e, cleanup := newExporterWithServer(t, loadDeviceServer(deviceID, ifaceID, &calls))
	defer cleanup()

	// Seed the references Load's internal mapper resolves, plus Active status.
	seedDeviceRefs(t, e)
	e.Options.DefaultLocation = "DC1"
	e.Options.DefaultStatus = "Active"
	e.Options.DefaultRole = "Compute"

	device := newMappableDevice("compute-001")
	device.Interfaces = []devicetypes.InterfaceSpec{
		{Name: "eth0", Type: devicetypes.InterfacesElemType("1000base-t")},
	}
	inv := &devicetypes.Inventory{
		Devices: map[uuid.UUID]*devicetypes.CaniDeviceType{
			uuid.New(): device,
		},
	}

	if err := e.Load(inv); err != nil {
		t.Fatalf("Load(single device) error = %v", err)
	}

	// Load stamps the new Nautobot ID back onto the device so later exports
	// resolve it directly.
	if got := device.ExternalIDs[externalIDKeyNautobot]; got != deviceID {
		t.Errorf("device external ID = %s, want %s", got, deviceID)
	}
}
