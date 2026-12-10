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

// ---------- compareRack ----------

func TestCompareRackBothNil(t *testing.T) {
	cache := NewLookupCache(nil)
	mapper := NewDeviceMapper(cache, &MapperOpts{})
	inv := &devicetypes.Inventory{
		Racks: map[uuid.UUID]*devicetypes.CaniRackType{},
	}
	mapper.SetInventory(inv)

	dev := &devicetypes.CaniDeviceType{Rack: uuid.Nil}
	remote := &nautobotapi.Device{Rack: nil}
	diffs := compareRack(dev, remote, mapper)
	if len(diffs) != 0 {
		t.Errorf("expected no diffs when both nil, got %+v", diffs)
	}
}

func TestCompareRackLocalHasRack(t *testing.T) {
	// When the local device has a rack but the API client is nil,
	// GetRackByName panics. This scenario requires a real or mocked API.
	// We verify here that resolveLocalRackName correctly finds the rack name.
	cache := NewLookupCache(nil)
	mapper := NewDeviceMapper(cache, &MapperOpts{})
	rackID := uuid.New()
	inv := &devicetypes.Inventory{
		Racks: map[uuid.UUID]*devicetypes.CaniRackType{
			rackID: {Name: "Rack-A"},
		},
	}
	mapper.SetInventory(inv)

	dev := &devicetypes.CaniDeviceType{Rack: rackID}
	name := resolveLocalRackName(dev, mapper)
	if name != "Rack-A" {
		t.Errorf("expected 'Rack-A', got %q", name)
	}
}

// ---------- compareRack remote has rack, local doesn't ----------

func TestCompareRackRemoteHasRackLocalDoesNot(t *testing.T) {
	cache := NewLookupCache(nil)
	mapper := NewDeviceMapper(cache, &MapperOpts{})
	// Device with no parent → local rack is ""
	dev := &devicetypes.CaniDeviceType{Name: "no-rack-local"}

	// Remote device has a rack with an ID
	rackID := uuid.New()
	remote := &nautobotapi.Device{}
	mustSetRefID(t, &remote.Rack, rackID)
	diffs := compareRack(dev, remote, mapper)
	// Local is nil, remote is non-nil → should produce a diff
	if len(diffs) != 1 {
		t.Fatalf("expected 1 diff, got %d", len(diffs))
	}
	if diffs[0].Field != "rack" {
		t.Errorf("field = %q, want 'rack'", diffs[0].Field)
	}
}

// ---------- comparePosition ----------

func TestComparePositionNoLocalPosition(t *testing.T) {
	dev := &devicetypes.CaniDeviceType{
		Name:         "no-pos",
		RackPosition: 0, // zero means "no position"
	}
	remote := &nautobotapi.Device{}
	diffs := comparePosition(dev, remote)
	if len(diffs) != 0 {
		t.Errorf("expected no diffs when local position is 0, got %d", len(diffs))
	}
}

func TestComparePositionMismatch(t *testing.T) {
	dev := &devicetypes.CaniDeviceType{
		Name:         "pos-mismatch",
		RackPosition: 5,
	}
	remotePos := 3
	remote := &nautobotapi.Device{
		Position: &remotePos,
	}
	diffs := comparePosition(dev, remote)
	if len(diffs) != 1 {
		t.Fatalf("expected 1 diff, got %d", len(diffs))
	}
	if diffs[0].Field != "position" {
		t.Errorf("field = %q, want 'position'", diffs[0].Field)
	}
	if diffs[0].LocalVal != "5" {
		t.Errorf("LocalVal = %q, want '5'", diffs[0].LocalVal)
	}
}

func TestComparePositionMatch(t *testing.T) {
	dev := &devicetypes.CaniDeviceType{
		Name:         "pos-match",
		RackPosition: 7,
	}
	remotePos := 7
	remote := &nautobotapi.Device{
		Position: &remotePos,
	}
	diffs := comparePosition(dev, remote)
	if len(diffs) != 0 {
		t.Errorf("expected no diffs when positions match, got %d", len(diffs))
	}
}

// ---------- compareFace ----------

func TestCompareFaceNoLocalFace(t *testing.T) {
	dev := &devicetypes.CaniDeviceType{
		Name: "no-face",
		Face: "", // empty means "no face"
	}
	remote := &nautobotapi.Device{}
	diffs := compareFace(dev, remote)
	if len(diffs) != 0 {
		t.Errorf("expected no diffs when local face is empty, got %d", len(diffs))
	}
}

func TestCompareFaceMismatch(t *testing.T) {
	dev := &devicetypes.CaniDeviceType{
		Name: "face-mismatch",
		Face: "rear",
	}
	remote := &nautobotapi.Device{}
	setNBValue(&remote.Face, "front")
	diffs := compareFace(dev, remote)
	if len(diffs) != 1 {
		t.Fatalf("expected 1 diff, got %d", len(diffs))
	}
	if diffs[0].Field != "face" {
		t.Errorf("field = %q, want 'face'", diffs[0].Field)
	}
	if diffs[0].LocalVal != "rear" {
		t.Errorf("LocalVal = %q, want 'rear'", diffs[0].LocalVal)
	}
}

func TestCompareFaceMatch(t *testing.T) {
	dev := &devicetypes.CaniDeviceType{
		Name: "face-match",
		Face: "front",
	}
	remote := &nautobotapi.Device{}
	setNBValue(&remote.Face, "front")
	diffs := compareFace(dev, remote)
	if len(diffs) != 0 {
		t.Errorf("expected no diffs when faces match, got %d", len(diffs))
	}
}

// ---------- FieldDiff struct ----------

func TestFieldDiffStruct(t *testing.T) {
	diff := FieldDiff{
		Field:     "device_type",
		LocalVal:  "DL380",
		RemoteVal: "DL360",
	}
	if diff.Field != "device_type" {
		t.Errorf("Field = %q", diff.Field)
	}
	if diff.LocalVal != "DL380" {
		t.Errorf("LocalVal = %q", diff.LocalVal)
	}
}

// ---------- comparePosition matching (no diff) ----------

func TestComparePositionMatching(t *testing.T) {
	pos := 12
	dev := &devicetypes.CaniDeviceType{RackPosition: 12}
	remote := &nautobotapi.Device{Position: &pos}
	diffs := comparePosition(dev, remote)
	if len(diffs) != 0 {
		t.Errorf("expected no diffs when positions match, got %+v", diffs)
	}
}

func TestComparePositionLocalZero(t *testing.T) {
	pos := 5
	dev := &devicetypes.CaniDeviceType{RackPosition: 0}
	remote := &nautobotapi.Device{Position: &pos}
	diffs := comparePosition(dev, remote)
	if len(diffs) != 0 {
		t.Errorf("expected no diffs when local position is zero, got %+v", diffs)
	}
}

// ---------- compareFace matching (no diff) ----------

func TestCompareFaceMatching(t *testing.T) {
	dev := &devicetypes.CaniDeviceType{Face: "front"}
	remote := &nautobotapi.Device{}
	setNBValue(&remote.Face, "front")
	diffs := compareFace(dev, remote)
	if len(diffs) != 0 {
		t.Errorf("expected no diffs when faces match, got %+v", diffs)
	}
}

func TestCompareFaceLocalEmpty(t *testing.T) {
	dev := &devicetypes.CaniDeviceType{Face: ""}
	remote := &nautobotapi.Device{}
	setNBValue(&remote.Face, "rear")
	diffs := compareFace(dev, remote)
	if len(diffs) != 0 {
		t.Errorf("expected no diffs when local face is empty, got %+v", diffs)
	}
}

// ---------- compareRack matching UUIDs ----------

func TestCompareRackBothMatchingSameRack(t *testing.T) {
	cache := NewLookupCache(nil)
	mapper := NewDeviceMapper(cache, &MapperOpts{})
	inv := &devicetypes.Inventory{
		Racks: map[uuid.UUID]*devicetypes.CaniRackType{},
	}
	mapper.SetInventory(inv)

	// Both have no rack → match (nil)
	dev := &devicetypes.CaniDeviceType{Rack: uuid.Nil}
	remote := &nautobotapi.Device{Rack: nil}
	diffs := compareRack(dev, remote, mapper)
	if diffs != nil {
		t.Errorf("expected nil diffs, got %+v", diffs)
	}
}

func TestCompareRackRemoteHasRackLocalNil(t *testing.T) {
	cache := NewLookupCache(nil)
	mapper := NewDeviceMapper(cache, &MapperOpts{})
	inv := &devicetypes.Inventory{
		Racks: map[uuid.UUID]*devicetypes.CaniRackType{},
	}
	mapper.SetInventory(inv)

	rackUUID := uuid.New()

	dev := &devicetypes.CaniDeviceType{Rack: uuid.Nil}
	remote := &nautobotapi.Device{}
	mustSetRefID(t, &remote.Rack, rackUUID)
	diffs := compareRack(dev, remote, mapper)
	if len(diffs) != 1 {
		t.Fatalf("expected 1 diff, got %d", len(diffs))
	}
	if diffs[0].Field != "rack" {
		t.Errorf("expected field 'rack', got %q", diffs[0].Field)
	}
}
