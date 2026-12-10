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
	"testing"

	"github.com/Cray-HPE/cani/pkg/devicetypes"
	nautobotapi "github.com/Cray-HPE/cani/pkg/nautobot"
	"github.com/google/uuid"
)

// ---------- SetInventory ----------

func TestDeviceMapperSetInventory(t *testing.T) {
	cache := NewLookupCache(nil)
	mapper := NewDeviceMapper(cache, &MapperOpts{})

	inv := &devicetypes.Inventory{
		Devices: map[uuid.UUID]*devicetypes.CaniDeviceType{},
	}
	mapper.SetInventory(inv)

	if mapper.inventory != inv {
		t.Error("SetInventory did not set inventory")
	}
}

func TestSetInventory(t *testing.T) {
	cache := NewLookupCache(nil)
	mapper := NewDeviceMapper(cache, &MapperOpts{})

	inv := &devicetypes.Inventory{
		Devices: map[uuid.UUID]*devicetypes.CaniDeviceType{},
		Racks:   map[uuid.UUID]*devicetypes.CaniRackType{},
	}
	mapper.SetInventory(inv)

	// Verify mapper now has the inventory (used by resolveLocalRackName)
	if mapper.inventory == nil {
		t.Fatal("expected non-nil inventory after SetInventory")
	}
}

// ---------- resolveLocalRackName ----------

func TestResolveLocalRackNameNilInventory(t *testing.T) {
	cache := NewLookupCache(nil)
	mapper := NewDeviceMapper(cache, &MapperOpts{})
	dev := &devicetypes.CaniDeviceType{Rack: uuid.New()}
	if got := resolveLocalRackName(dev, mapper); got != "" {
		t.Errorf("expected empty string for nil inventory, got %q", got)
	}
}

func TestResolveLocalRackNameNoRack(t *testing.T) {
	cache := NewLookupCache(nil)
	mapper := NewDeviceMapper(cache, &MapperOpts{})
	inv := &devicetypes.Inventory{
		Racks: map[uuid.UUID]*devicetypes.CaniRackType{},
	}
	mapper.SetInventory(inv)

	dev := &devicetypes.CaniDeviceType{Rack: uuid.Nil, Parent: uuid.Nil}
	if got := resolveLocalRackName(dev, mapper); got != "" {
		t.Errorf("expected empty string for no rack, got %q", got)
	}
}

func TestResolveLocalRackNameFound(t *testing.T) {
	cache := NewLookupCache(nil)
	mapper := NewDeviceMapper(cache, &MapperOpts{})
	rackID := uuid.New()
	inv := &devicetypes.Inventory{
		Racks: map[uuid.UUID]*devicetypes.CaniRackType{
			rackID: {Name: "Rack-42"},
		},
	}
	mapper.SetInventory(inv)

	dev := &devicetypes.CaniDeviceType{Rack: rackID}
	if got := resolveLocalRackName(dev, mapper); got != "Rack-42" {
		t.Errorf("expected 'Rack-42', got %q", got)
	}
}

// ---------- locationFromParentRack ----------

func TestLocationFromParentRackNilInventory(t *testing.T) {
	cache := NewLookupCache(nil)
	mapper := NewDeviceMapper(cache, &MapperOpts{})
	dev := &devicetypes.CaniDeviceType{Rack: uuid.New()}

	if got := mapper.locationFromParentRack(dev); got != "" {
		t.Errorf("expected empty, got %q", got)
	}
}

func TestLocationFromParentRackNoRack(t *testing.T) {
	cache := NewLookupCache(nil)
	mapper := NewDeviceMapper(cache, &MapperOpts{})
	inv := &devicetypes.Inventory{
		Racks: map[uuid.UUID]*devicetypes.CaniRackType{},
	}
	mapper.SetInventory(inv)

	dev := &devicetypes.CaniDeviceType{Rack: uuid.Nil, Parent: uuid.Nil}
	if got := mapper.locationFromParentRack(dev); got != "" {
		t.Errorf("expected empty, got %q", got)
	}
}

func TestLocationFromParentRackResolvesChild(t *testing.T) {
	cache := NewLookupCache(nil)
	mapper := NewDeviceMapper(cache, &MapperOpts{})

	// Register a location type that supports devices.
	devicetypes.RegisterLocationType(devicetypes.LocationTypeDefinition{
		Name:         "Server Room LFP",
		Slug:         "server-room-lfp",
		ContentTypes: []string{"rack", "device"},
	})

	locID := uuid.New()
	rackID := uuid.New()

	inv := &devicetypes.Inventory{
		Racks: map[uuid.UUID]*devicetypes.CaniRackType{
			rackID: {Name: "Rack-X", Location: locID},
		},
		Locations: map[uuid.UUID]*devicetypes.CaniLocationType{
			locID: {
				ID:           locID,
				Name:         "Server-Room-LFP",
				LocationType: "server-room-lfp",
			},
		},
	}
	mapper.SetInventory(inv)

	dev := &devicetypes.CaniDeviceType{Rack: rackID}
	got := mapper.locationFromParentRack(dev)
	if got != "Server-Room-LFP" {
		t.Errorf("expected 'Server-Room-LFP', got %q", got)
	}
}

// ---------- setDeviceFace ----------

func TestSetDeviceFaceRear(t *testing.T) {
	var req nautobotapi.WritableDeviceRequest
	setDeviceFace(&req.Face, "rear")
	if req.Face == nil {
		t.Fatal("expected non-nil RackFace")
	}
	face, err := req.Face.AsFaceEnum()
	if err != nil {
		t.Fatalf("decode RackFace: %v", err)
	}
	if face != nautobotapi.FaceEnumRear {
		t.Errorf("face = %v, want %v", face, nautobotapi.FaceEnumRear)
	}
}

func TestSetDeviceFaceFront(t *testing.T) {
	var req nautobotapi.WritableDeviceRequest
	setDeviceFace(&req.Face, "front")
	if req.Face == nil {
		t.Fatal("expected non-nil RackFace")
	}
	face, err := req.Face.AsFaceEnum()
	if err != nil {
		t.Fatalf("decode RackFace: %v", err)
	}
	if face != nautobotapi.FaceEnumFront {
		t.Errorf("face = %v, want %v", face, nautobotapi.FaceEnumFront)
	}
}

func TestSetDeviceFaceEmpty(t *testing.T) {
	var req nautobotapi.WritableDeviceRequest
	setDeviceFace(&req.Face, "")
	if req.Face == nil {
		t.Fatal("expected non-nil RackFace (default to front)")
	}
	face, err := req.Face.AsFaceEnum()
	if err != nil {
		t.Fatalf("decode RackFace: %v", err)
	}
	if face != nautobotapi.FaceEnumFront {
		t.Errorf("face = %v, want %v", face, nautobotapi.FaceEnumFront)
	}
}
