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

// swapInventoryServer routes the two requests collectPendingMoves makes: the
// rack-name lookup and the per-device retrieve.
func swapInventoryServer(rackNautobotID, deviceID uuid.UUID) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		switch {
		case strings.Contains(r.URL.Path, "dcim/racks"):
			_, _ = io.WriteString(w, fmt.Sprintf(
				`{"count":1,"results":[{"id":%q,"name":"rack-1","display":"rack-1"}]}`,
				rackNautobotID.String()))
		case strings.Contains(r.URL.Path, "dcim/devices"):
			_, _ = io.WriteString(w, deviceObjectJSON(deviceID, "compute-001"))
		default:
			_, _ = io.WriteString(w, `{"count":0,"results":[]}`)
		}
	}
}

// -----------------------------------------------------------------------------
// clearDevicePosition — PATCH /dcim/devices/{id}/ clearing rack/position/face.
// -----------------------------------------------------------------------------

func TestClearDevicePosition_SucceedsOn200(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusOK, `{}`))
	defer cleanup()

	if err := e.clearDevicePosition(context.Background(), uuid.New()); err != nil {
		t.Fatalf("clearDevicePosition() error = %v, want nil", err)
	}
	if calls != 1 {
		t.Errorf("expected exactly one PATCH call, got %d", calls)
	}
}

func TestClearDevicePosition_ReturnsErrorOnNon200(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusBadRequest, `{"detail":"bad"}`))
	defer cleanup()

	if err := e.clearDevicePosition(context.Background(), uuid.New()); err == nil {
		t.Fatal("expected an error when the position clear responds with 400")
	}
}

// -----------------------------------------------------------------------------
// collectPendingMoves — detect devices whose rack slot is changing.
// -----------------------------------------------------------------------------

func TestCollectPendingMoves_RecordsChangedPosition(t *testing.T) {
	deviceID := uuid.New()
	rackLocalID := uuid.New()
	rackNautobotID := uuid.New()

	e, cleanup := newExporterWithServer(t, swapInventoryServer(rackNautobotID, deviceID))
	defer cleanup()

	inv := &devicetypes.Inventory{
		Devices: map[uuid.UUID]*devicetypes.CaniDeviceType{
			deviceID: {
				Name:         "compute-001",
				Type:         devicetypes.TypeNode,
				RackPosition: 2,
				Face:         "front",
				Parent:       rackLocalID,
				ObjectMeta:   devicetypes.ObjectMeta{ExternalIDs: map[string]uuid.UUID{"nautobot": deviceID}},
			},
		},
		Racks: map[uuid.UUID]*devicetypes.CaniRackType{
			rackLocalID: {Name: "rack-1"},
		},
	}

	moves, _, err := e.collectPendingMoves(context.Background(), inv)
	if err != nil {
		t.Fatalf("collectPendingMoves() error = %v", err)
	}
	if len(moves) != 1 {
		t.Fatalf("expected 1 pending move, got %d", len(moves))
	}
	if moves[0].DeviceName != "compute-001" || moves[0].To.Position != 2 {
		t.Errorf("unexpected move: %+v", moves[0])
	}
}

func TestCollectPendingMoves_SkipsUnplacedDevices(t *testing.T) {
	deviceID := uuid.New()
	e, cleanup := newExporterWithServer(t, swapInventoryServer(uuid.New(), deviceID))
	defer cleanup()

	inv := &devicetypes.Inventory{
		Devices: map[uuid.UUID]*devicetypes.CaniDeviceType{
			deviceID: {
				Name:         "compute-001",
				Type:         devicetypes.TypeNode,
				RackPosition: 0, // unplaced: must be skipped
				ObjectMeta:   devicetypes.ObjectMeta{ExternalIDs: map[string]uuid.UUID{"nautobot": deviceID}},
			},
		},
	}

	moves, _, err := e.collectPendingMoves(context.Background(), inv)
	if err != nil {
		t.Fatalf("collectPendingMoves() error = %v", err)
	}
	if len(moves) != 0 {
		t.Errorf("expected no moves for an unplaced device, got %d", len(moves))
	}
}

// -----------------------------------------------------------------------------
// resolvePositionSwaps — top-level guard behavior.
// -----------------------------------------------------------------------------

func TestResolvePositionSwaps_NoopWhenNotMerging(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusOK, `{}`))
	defer cleanup()
	e.Options.Merge = false

	if err := e.resolvePositionSwaps(context.Background(), &devicetypes.Inventory{}); err != nil {
		t.Fatalf("resolvePositionSwaps() error = %v, want nil", err)
	}
	if calls != 0 {
		t.Errorf("expected no HTTP calls when merge is disabled, got %d", calls)
	}
}

func TestResolvePositionSwaps_NoopWhenNoMoves(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusOK, `{}`))
	defer cleanup()
	e.Options.Merge = true

	// An inventory with no placed devices yields no pending moves.
	if err := e.resolvePositionSwaps(context.Background(), &devicetypes.Inventory{}); err != nil {
		t.Fatalf("resolvePositionSwaps() error = %v, want nil", err)
	}
	if calls != 0 {
		t.Errorf("expected no HTTP calls when there are no pending moves, got %d", calls)
	}
}
