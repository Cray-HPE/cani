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
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/Cray-HPE/cani/pkg/devicetypes"
	nautobotapi "github.com/Cray-HPE/cani/pkg/nautobot"
	"github.com/Cray-HPE/cani/pkg/provider/nautobot/transform"
	"github.com/google/uuid"
)

// rackLookupServer returns a handler that answers the rack-name lookup
// (GET /dcim/racks/) with a single rack carrying nautobotRackID and replies to
// every other request with an empty result list. seedDeviceRefs pre-caches the
// device type, location, role and status so the mapper resolves those offline,
// leaving the rack lookup as the only HTTP call this handler must satisfy.
func rackLookupServer(nautobotRackID uuid.UUID) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if strings.Contains(r.URL.Path, "dcim/racks") {
			_, _ = fmt.Fprintf(w, `{"count":1,"results":[%s]}`,
				createdItemJSON(nautobotRackID, "rack-1"))
			return
		}
		_, _ = w.Write([]byte(emptyListJSON))
	}
}

// extractRackID unwraps the rack reference union on a write request into a UUID.
func extractRackID(t *testing.T, id json.Marshaler) uuid.UUID {
	t.Helper()
	return transform.RefUUID(id)
}

func TestMapToWritableDeviceRequest_FullRackPlacement(t *testing.T) {
	caniRackID := uuid.New()
	nautobotRackID := uuid.New()
	e, cleanup := newExporterWithServer(t, rackLookupServer(nautobotRackID))
	defer cleanup()
	seedDeviceRefs(t, e)

	device := &devicetypes.CaniDeviceType{
		Name:         "compute-001",
		Slug:         "hpe-dl380",
		Serial:       "SGH123",
		AssetTag:     "ASSET-9",
		Comments:     "rack unit 12",
		Rack:         caniRackID,
		RackPosition: 12,
		Face:         "rear",
		ObjectMeta: devicetypes.ObjectMeta{
			Status:       "Active",
			Role:         "Compute",
			CustomFields: map[string]any{"nid": "42"},
		},
	}

	inv := devicetypes.NewInventory()
	inv.Racks[caniRackID] = &devicetypes.CaniRackType{ID: caniRackID, Name: "rack-1"}
	mapper := newCrudMapper(e)
	mapper.SetInventory(inv)

	req, err := mapper.MapToWritableDeviceRequest(device)
	if err != nil {
		t.Fatalf("MapToWritableDeviceRequest() error = %v", err)
	}

	if req.Rack == nil || req.Rack.Id == nil {
		t.Fatal("expected rack reference to be set")
	}
	if got := extractRackID(t, req.Rack.Id); got != nautobotRackID {
		t.Errorf("rack id = %s, want %s", got, nautobotRackID)
	}
	if req.Position == nil || *req.Position != 12 {
		t.Errorf("position = %v, want 12", req.Position)
	}
	if req.Face == nil {
		t.Fatal("expected face to be set")
	}
	if face, _ := req.Face.AsFaceEnum(); face != nautobotapi.FaceEnumRear {
		t.Errorf("face = %v, want rear", face)
	}
	if req.Serial == nil || *req.Serial != "SGH123" {
		t.Errorf("serial = %v, want SGH123", req.Serial)
	}
	if req.AssetTag == nil || *req.AssetTag != "ASSET-9" {
		t.Errorf("asset tag = %v, want ASSET-9", req.AssetTag)
	}
	if req.Comments == nil || *req.Comments != "rack unit 12" {
		t.Errorf("comments = %v, want 'rack unit 12'", req.Comments)
	}
	if req.CustomFields == nil || derefCustomFields(req.CustomFields)["nid"] != "42" {
		t.Errorf("custom fields = %v, want nid=42", req.CustomFields)
	}
}

func TestMapToWritableDeviceRequest_LegacyRackDevice(t *testing.T) {
	legacyRackID := uuid.New()
	nautobotRackID := uuid.New()
	e, cleanup := newExporterWithServer(t, rackLookupServer(nautobotRackID))
	defer cleanup()
	seedDeviceRefs(t, e)

	device := &devicetypes.CaniDeviceType{
		Name:         "compute-002",
		Slug:         "hpe-dl380",
		Rack:         legacyRackID,
		RackPosition: 3,
		ObjectMeta:   devicetypes.ObjectMeta{Status: "Active", Role: "Compute"},
	}

	inv := devicetypes.NewInventory()
	inv.Devices[legacyRackID] = &devicetypes.CaniDeviceType{
		ID: legacyRackID, Name: "rack-1", Type: devicetypes.Rack,
	}
	mapper := newCrudMapper(e)
	mapper.SetInventory(inv)

	req, err := mapper.MapToWritableDeviceRequest(device)
	if err != nil {
		t.Fatalf("MapToWritableDeviceRequest() error = %v", err)
	}
	if req.Rack == nil || req.Rack.Id == nil {
		t.Fatal("expected rack reference from legacy device-as-rack fallback")
	}
	if got := extractRackID(t, req.Rack.Id); got != nautobotRackID {
		t.Errorf("rack id = %s, want %s", got, nautobotRackID)
	}
	if req.Position == nil || *req.Position != 3 {
		t.Errorf("position = %v, want 3", req.Position)
	}
}

func TestMapToPatchRequest_FullRackPlacement(t *testing.T) {
	caniRackID := uuid.New()
	nautobotRackID := uuid.New()
	e, cleanup := newExporterWithServer(t, rackLookupServer(nautobotRackID))
	defer cleanup()
	seedDeviceRefs(t, e)

	device := &devicetypes.CaniDeviceType{
		Name:         "compute-003",
		Slug:         "hpe-dl380",
		Serial:       "SGH777",
		AssetTag:     "ASSET-7",
		Comments:     "updated placement",
		Rack:         caniRackID,
		RackPosition: 7,
		Face:         "rear",
		ObjectMeta: devicetypes.ObjectMeta{
			Status:       "Active",
			Role:         "Compute",
			CustomFields: map[string]any{"alias": "c3"},
		},
	}

	inv := devicetypes.NewInventory()
	inv.Racks[caniRackID] = &devicetypes.CaniRackType{ID: caniRackID, Name: "rack-1"}
	mapper := newCrudMapper(e)
	mapper.SetInventory(inv)

	req, err := mapper.MapToPatchRequest(device, uuid.New())
	if err != nil {
		t.Fatalf("MapToPatchRequest() error = %v", err)
	}

	if req.Rack == nil || req.Rack.Id == nil {
		t.Fatal("expected rack reference to be set on patch")
	}
	if got := extractRackID(t, req.Rack.Id); got != nautobotRackID {
		t.Errorf("rack id = %s, want %s", got, nautobotRackID)
	}
	if req.Position == nil || *req.Position != 7 {
		t.Errorf("position = %v, want 7", req.Position)
	}
	if req.Face == nil {
		t.Fatal("expected face to be set on patch")
	}
	if face, _ := req.Face.AsFaceEnum(); face != nautobotapi.FaceEnumRear {
		t.Errorf("face = %v, want rear", face)
	}
	if req.Serial == nil || *req.Serial != "SGH777" {
		t.Errorf("serial = %v, want SGH777", req.Serial)
	}
	if req.AssetTag == nil || *req.AssetTag != "ASSET-7" {
		t.Errorf("asset tag = %v, want ASSET-7", req.AssetTag)
	}
	if req.Comments == nil || *req.Comments != "updated placement" {
		t.Errorf("comments = %v, want 'updated placement'", req.Comments)
	}
	if req.CustomFields == nil || derefCustomFields(req.CustomFields)["alias"] != "c3" {
		t.Errorf("custom fields = %v, want alias=c3", req.CustomFields)
	}
}

func TestMapToPatchRequest_LegacyRackDevice(t *testing.T) {
	legacyRackID := uuid.New()
	nautobotRackID := uuid.New()
	e, cleanup := newExporterWithServer(t, rackLookupServer(nautobotRackID))
	defer cleanup()
	seedDeviceRefs(t, e)

	device := &devicetypes.CaniDeviceType{
		Name:         "compute-004",
		Slug:         "hpe-dl380",
		Rack:         legacyRackID,
		RackPosition: 5,
		ObjectMeta:   devicetypes.ObjectMeta{Status: "Active", Role: "Compute"},
	}

	inv := devicetypes.NewInventory()
	inv.Devices[legacyRackID] = &devicetypes.CaniDeviceType{
		ID: legacyRackID, Name: "rack-1", Type: devicetypes.Rack,
	}
	mapper := newCrudMapper(e)
	mapper.SetInventory(inv)

	req, err := mapper.MapToPatchRequest(device, uuid.New())
	if err != nil {
		t.Fatalf("MapToPatchRequest() error = %v", err)
	}
	if req.Rack == nil || req.Rack.Id == nil {
		t.Fatal("expected rack reference from legacy device-as-rack fallback")
	}
	if got := extractRackID(t, req.Rack.Id); got != nautobotRackID {
		t.Errorf("rack id = %s, want %s", got, nautobotRackID)
	}
	if req.Position == nil || *req.Position != 5 {
		t.Errorf("position = %v, want 5", req.Position)
	}
}

func TestMapToPatchRequestExplicitRackTakesPrecedence(t *testing.T) {
	explicitRackID, parentRackID := uuid.New(), uuid.New()
	explicitNautobotID, parentNautobotID := uuid.New(), uuid.New()
	e, cleanup := newExporterWithServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if !strings.Contains(r.URL.Path, "dcim/racks") {
			_, _ = w.Write([]byte(emptyListJSON))
			return
		}
		name := strings.Join(r.URL.Query()["name"], "")
		id := parentNautobotID
		if name == "explicit-rack" {
			id = explicitNautobotID
		}
		_, _ = fmt.Fprintf(w, `{"count":1,"results":[%s]}`, createdItemJSON(id, name))
	})
	defer cleanup()
	seedDeviceRefs(t, e)

	device := &devicetypes.CaniDeviceType{
		Name:   "compute-005",
		Slug:   "hpe-dl380",
		Rack:   explicitRackID,
		Parent: parentRackID,
		ObjectMeta: devicetypes.ObjectMeta{
			Status: "Active",
			Role:   "Compute",
		},
	}
	inv := devicetypes.NewInventory()
	inv.Racks[explicitRackID] = &devicetypes.CaniRackType{ID: explicitRackID, Name: "explicit-rack"}
	inv.Racks[parentRackID] = &devicetypes.CaniRackType{ID: parentRackID, Name: "parent-rack"}
	mapper := newCrudMapper(e)
	mapper.SetInventory(inv)

	req, err := mapper.MapToPatchRequest(device, uuid.New())
	if err != nil {
		t.Fatalf("MapToPatchRequest() error = %v", err)
	}
	if req.Rack == nil || req.Rack.Id == nil {
		t.Fatal("expected explicit rack reference on patch")
	}
	if got := extractRackID(t, req.Rack.Id); got != explicitNautobotID {
		t.Errorf("rack id = %s, want explicit rack %s", got, explicitNautobotID)
	}
}
