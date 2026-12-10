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
package devicetypes

import (
	"reflect"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// vrfWithDevice returns an inventory holding one device and one Global VRF,
// and both IDs.
func vrfWithDevice() (*Inventory, *CaniVRF, uuid.UUID) {
	inv := NewInventory()
	device := uuid.New()
	inv.Devices[device] = &CaniDeviceType{ID: device, Name: "cn-01"}
	vrf := &CaniVRF{ID: uuid.New(), Name: "blue"}
	inv.VRFs[vrf.ID] = vrf
	return inv, vrf, device
}

func TestAddVRFDeviceAssignsOnceAndRequiresTheDevice(t *testing.T) {
	// Arrange.
	inv, vrf, device := vrfWithDevice()
	unknown := uuid.New()

	// Act.
	first, firstErr := inv.AddVRFDevice(vrf, device)
	again, againErr := inv.AddVRFDevice(vrf, device)
	_, unknownErr := inv.AddVRFDevice(vrf, unknown)

	// Assert.
	if !first || firstErr != nil || again || againErr != nil {
		t.Fatalf("AddVRFDevice = (%v, %v) then (%v, %v); want (true, nil) then (false, nil)", first, firstErr, again, againErr)
	}
	if unknownErr == nil || !strings.Contains(unknownErr.Error(), unknown.String()) {
		t.Errorf("unknown device error = %v, want one naming %s", unknownErr, unknown)
	}
	if !reflect.DeepEqual(vrf.Devices, []uuid.UUID{device}) {
		t.Errorf("Devices = %v, want [%v]", vrf.Devices, device)
	}
}

func TestRemoveDeviceDropsAnAssignmentWhoseDeviceIsGone(t *testing.T) {
	// Arrange.
	gone := uuid.New()
	vrf := &CaniVRF{ID: uuid.New(), Name: "blue", Devices: []uuid.UUID{gone}}

	// Act.
	removed := vrf.RemoveDevice(gone)
	again := vrf.RemoveDevice(gone)

	// Assert.
	if !removed || again || len(vrf.Devices) != 0 {
		t.Errorf("RemoveDevice = %v then %v with %v left; want true, false, none", removed, again, vrf.Devices)
	}
}

func TestRemovePrefixVRFReferenceByUUIDNeedsNoVRF(t *testing.T) {
	// Arrange.
	inv := NewInventory()
	gone := uuid.New()
	prefix := &CaniPrefix{ID: uuid.New(), Prefix: "10.0.0.0/24", VRFs: []uuid.UUID{gone}}

	// Act.
	changed, err := inv.RemovePrefixVRFReference(prefix, gone.String())

	// Assert.
	if !changed || err != nil || len(prefix.VRFs) != 0 {
		t.Errorf("RemovePrefixVRFReference = (%v, %v) with %v left; want (true, nil) and none", changed, err, prefix.VRFs)
	}
}

func TestRemovePrefixVRFReferenceByName(t *testing.T) {
	// Arrange.
	inv := NewInventory()
	blue := &CaniVRF{ID: uuid.New(), Name: "blue", Namespace: "tenant-a"}
	inv.VRFs[blue.ID] = blue
	prefix := &CaniPrefix{ID: uuid.New(), Prefix: "10.0.0.0/24", Namespace: "tenant-a", VRF: "stale", VRFs: []uuid.UUID{blue.ID}}

	// Act.
	legacy, legacyErr := inv.RemovePrefixVRFReference(prefix, "stale")
	member, memberErr := inv.RemovePrefixVRFReference(prefix, "blue")
	_, unknownErr := inv.RemovePrefixVRFReference(prefix, "red")

	// Assert.
	if !legacy || legacyErr != nil || prefix.VRF != "" {
		t.Errorf("legacy ref = (%v, %v) leaving %q; want (true, nil) and no name", legacy, legacyErr, prefix.VRF)
	}
	if !member || memberErr != nil || len(prefix.VRFs) != 0 {
		t.Errorf("member ref = (%v, %v) leaving %v; want (true, nil) and none", member, memberErr, prefix.VRFs)
	}
	if unknownErr == nil || !strings.Contains(unknownErr.Error(), `"red" not found`) {
		t.Errorf("unknown ref error = %v, want one naming red", unknownErr)
	}
}

func TestResolveVRFReferenceListsAmbiguousCandidates(t *testing.T) {
	// Arrange.
	inv := NewInventory()
	first, second := uuid.New(), uuid.New()
	inv.VRFs[first] = &CaniVRF{ID: first, Name: "blue"}
	inv.VRFs[second] = &CaniVRF{ID: second, Name: "blue"}

	// Act.
	_, err := inv.ResolveVRFReference("Global", "blue")

	// Assert.
	if err == nil || !strings.Contains(err.Error(), first.String()) || !strings.Contains(err.Error(), second.String()) {
		t.Errorf("error = %v, want both %s and %s", err, first, second)
	}
}
