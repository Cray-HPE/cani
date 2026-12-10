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

	nautobotapi "github.com/Cray-HPE/cani/pkg/nautobot"
	"github.com/google/uuid"
)

// ---------- remoteSlotKey ----------

func TestRemoteSlotKeyNil(t *testing.T) {
	// nil device → nil
	if got := remoteSlotKey(nil); got != nil {
		t.Error("expected nil for nil device")
	}

	// missing position → nil
	d := &nautobotapi.Device{}
	if got := remoteSlotKey(d); got != nil {
		t.Error("expected nil for device without position")
	}

	// missing rack → nil
	pos := 5
	d = &nautobotapi.Device{Position: &pos}
	if got := remoteSlotKey(d); got != nil {
		t.Error("expected nil for device without rack")
	}
}

func TestRemoteSlotKeyValid(t *testing.T) {
	pos := 5
	rackID := uuid.MustParse("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
	d := &nautobotapi.Device{
		Position: &pos,
	}
	mustSetRefID(t, &d.Rack, rackID)
	sk := remoteSlotKey(d)
	if sk == nil {
		t.Fatal("expected non-nil slotKey")
	}
	if sk.RackID != rackID {
		t.Errorf("rackID = %s, want %s", sk.RackID, rackID)
	}
	if sk.Position != 5 {
		t.Errorf("position = %d, want 5", sk.Position)
	}
	if sk.Face != "front" {
		t.Errorf("face = %q, want 'front'", sk.Face)
	}

	// rear face
	setNBValue(&d.Face, "rear")
	sk = remoteSlotKey(d)
	if sk == nil {
		t.Fatal("expected non-nil slotKey for rear")
	}
	if sk.Face != "rear" {
		t.Errorf("face = %q, want 'rear'", sk.Face)
	}
}

// ---------- derefSlotKey ----------

func TestDerefSlotKeyNil(t *testing.T) {
	got := derefSlotKey(nil)
	if got.Position != 0 || got.Face != "" || got.RackID != uuid.Nil {
		t.Error("expected zero slotKey for nil input")
	}
}

func TestDerefSlotKeyNonNil(t *testing.T) {
	sk := &slotKey{
		RackID:   uuid.MustParse("bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb"),
		Position: 42,
		Face:     "rear",
	}
	got := derefSlotKey(sk)
	if got.RackID != sk.RackID || got.Position != 42 || got.Face != "rear" {
		t.Errorf("derefSlotKey did not dereference correctly: %+v", got)
	}
}

// ---------- pendingMove struct ----------

func TestPendingMoveFields(t *testing.T) {
	devID := uuid.New()
	rackA := uuid.New()
	rackB := uuid.New()
	move := pendingMove{
		DeviceID:   devID,
		DeviceName: "compute-001",
		From:       slotKey{RackID: rackA, Position: 1, Face: "front"},
		To:         slotKey{RackID: rackB, Position: 5, Face: "rear"},
	}
	if move.DeviceName != "compute-001" {
		t.Errorf("DeviceName = %q", move.DeviceName)
	}
	if move.From.Position != 1 {
		t.Errorf("From.Position = %d, want 1", move.From.Position)
	}
	if move.To.Face != "rear" {
		t.Errorf("To.Face = %q, want 'rear'", move.To.Face)
	}
}

// ---------- remoteSlotKey additional cases ----------

func TestRemoteSlotKeyValidFront(t *testing.T) {
	pos := 10
	rackID := uuid.New()
	d := &nautobotapi.Device{
		Position: &pos,
		Face:     nil, // nil face → defaults to "front"
	}
	mustSetRefID(t, &d.Rack, rackID)

	sk := remoteSlotKey(d)
	if sk == nil {
		t.Fatal("expected non-nil slotKey")
	}
	if sk.RackID != rackID {
		t.Errorf("RackID = %s, want %s", sk.RackID, rackID)
	}
	if sk.Position != 10 {
		t.Errorf("Position = %d, want 10", sk.Position)
	}
	if sk.Face != "front" {
		t.Errorf("Face = %q, want 'front'", sk.Face)
	}
}

func TestRemoteSlotKeyValidRear(t *testing.T) {
	pos := 5
	rackID := uuid.New()
	d := &nautobotapi.Device{
		Position: &pos,
	}
	mustSetRefID(t, &d.Rack, rackID)
	setNBValue(&d.Face, "rear")

	sk := remoteSlotKey(d)
	if sk == nil {
		t.Fatal("expected non-nil slotKey")
	}
	if sk.Face != "rear" {
		t.Errorf("Face = %q, want 'rear'", sk.Face)
	}
}

func TestRemoteSlotKeyNilPosition(t *testing.T) {
	rackID := uuid.New()
	d := &nautobotapi.Device{
		Position: nil, // no position
	}
	mustSetRefID(t, &d.Rack, rackID)
	if remoteSlotKey(d) != nil {
		t.Error("expected nil when Position is nil")
	}
}

func TestRemoteSlotKeyNilRack(t *testing.T) {
	pos := 3
	d := &nautobotapi.Device{
		Position: &pos,
		Rack:     nil,
	}
	if remoteSlotKey(d) != nil {
		t.Error("expected nil when Rack is nil")
	}
}

// ---------- derefString ----------

func TestDerefStringNil(t *testing.T) {
	if got := derefString(nil); got != "" {
		t.Errorf("got %q, want empty string", got)
	}
}

func TestDerefStringNonNil(t *testing.T) {
	s := "hello"
	if got := derefString(&s); got != "hello" {
		t.Errorf("got %q, want 'hello'", got)
	}
}
