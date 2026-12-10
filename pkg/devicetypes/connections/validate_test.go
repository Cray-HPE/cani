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
package connections

import (
	"strings"
	"testing"

	"github.com/Cray-HPE/cani/pkg/devicetypes"
	"github.com/google/uuid"
)

func TestFilterInterfaceConflicts_DropsSecondCableOnSamePort(t *testing.T) {
	nas := uuid.New()
	leaf1 := uuid.New()
	leaf2 := uuid.New()

	first := ResolvedConnection{ADevice: nas, APort: "e0e", BDevice: leaf1, BPort: "1/1/26"}
	second := ResolvedConnection{ADevice: nas, APort: "e0e", BDevice: leaf2, BPort: "1/1/26"}

	kept, dropped := FilterInterfaceConflicts([]ResolvedConnection{first, second})

	if len(kept) != 1 || kept[0].BDevice != leaf1 {
		t.Fatalf("kept = %+v, want exactly the first connection (B=leaf1)", kept)
	}
	if len(dropped) != 1 {
		t.Fatalf("dropped = %d, want 1", len(dropped))
	}
	got := dropped[0]
	if got.ConflictDevice != nas || got.ConflictPort != "e0e" {
		t.Errorf("conflict endpoint = %s:%s, want %s:e0e", got.ConflictDevice, got.ConflictPort, nas)
	}
	if got.Dropped.BDevice != leaf2 {
		t.Errorf("dropped connection B = %s, want leaf2 %s", got.Dropped.BDevice, leaf2)
	}
	if got.Winner.BDevice != leaf1 {
		t.Errorf("winner B = %s, want leaf1 %s", got.Winner.BDevice, leaf1)
	}
}

func TestFilterInterfaceConflicts_DetectsReuseOnBSide(t *testing.T) {
	spine := uuid.New()
	leaf := uuid.New()
	nas := uuid.New()

	uplink := ResolvedConnection{ADevice: spine, APort: "1/1/1", BDevice: leaf, BPort: "1/1/28"}
	storage := ResolvedConnection{ADevice: leaf, APort: "1/1/28", BDevice: nas, BPort: "e0f"}

	kept, dropped := FilterInterfaceConflicts([]ResolvedConnection{uplink, storage})

	if len(kept) != 1 || kept[0].ADevice != spine {
		t.Fatalf("kept = %+v, want only the uplink", kept)
	}
	if len(dropped) != 1 {
		t.Fatalf("dropped = %d, want 1", len(dropped))
	}
	if dropped[0].ConflictDevice != leaf || dropped[0].ConflictPort != "1/1/28" {
		t.Errorf("conflict endpoint = %s:%s, want leaf:1/1/28",
			dropped[0].ConflictDevice, dropped[0].ConflictPort)
	}
}

func TestFilterInterfaceConflicts_KeepsDistinctEndpoints(t *testing.T) {
	a, b, c, d := uuid.New(), uuid.New(), uuid.New(), uuid.New()

	conns := []ResolvedConnection{
		{ADevice: a, APort: "p1", BDevice: b, BPort: "p1"},
		{ADevice: a, APort: "p2", BDevice: c, BPort: "p1"},
		{ADevice: b, APort: "p2", BDevice: d, BPort: "p1"},
	}

	kept, dropped := FilterInterfaceConflicts(conns)

	if len(dropped) != 0 {
		t.Fatalf("dropped = %d, want 0", len(dropped))
	}
	if len(kept) != 3 {
		t.Fatalf("kept = %d, want 3", len(kept))
	}
	for i := range conns {
		if kept[i].APort != conns[i].APort || kept[i].BPort != conns[i].BPort {
			t.Errorf("kept[%d] = %s/%s, want %s/%s", i,
				kept[i].APort, kept[i].BPort, conns[i].APort, conns[i].BPort)
		}
	}
}

func TestInterfaceConflict_Describe(t *testing.T) {
	inv := devicetypes.NewInventory()
	nas, leaf1, leaf2 := uuid.New(), uuid.New(), uuid.New()
	inv.Devices[nas] = &devicetypes.CaniDeviceType{ID: nas, Name: "NAS-01"}
	inv.Devices[leaf1] = &devicetypes.CaniDeviceType{ID: leaf1, Name: "leaf-1"}
	inv.Devices[leaf2] = &devicetypes.CaniDeviceType{ID: leaf2, Name: "leaf-2"}

	conflict := InterfaceConflict{
		Dropped:        ResolvedConnection{ADevice: nas, APort: "e0e", BDevice: leaf2, BPort: "1/1/26"},
		Winner:         ResolvedConnection{ADevice: nas, APort: "e0e", BDevice: leaf1, BPort: "1/1/26"},
		ConflictDevice: nas,
		ConflictPort:   "e0e",
	}

	msg := conflict.Describe(inv)

	for _, want := range []string{"NAS-01:e0e", "leaf-2:1/1/26", "leaf-1:1/1/26", "already cabled"} {
		if !strings.Contains(msg, want) {
			t.Errorf("Describe() = %q, want it to contain %q", msg, want)
		}
	}
}
