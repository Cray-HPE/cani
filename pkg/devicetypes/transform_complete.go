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
	"fmt"

	"github.com/google/uuid"
)

// TransformRemovals lists, by kind, the stored objects a complete result
// does not restate, for the merge to remove.
type TransformRemovals struct {
	Locations   []uuid.UUID
	Racks       []uuid.UUID
	Devices     []uuid.UUID
	Modules     []uuid.UUID
	Cables      []uuid.UUID
	VRFs        []uuid.UUID
	VLANs       []uuid.UUID
	Prefixes    []uuid.UUID
	IPAddresses []uuid.UUID
}

// makeRoomFor prepares the inventory for a complete result, before any of
// the result is merged. It removes what the result says to remove, so that
// nothing the result brings is matched to an object that is about to go.
// It then takes out the stored locations, racks, devices and modules the
// result restates under their UUIDs, so the merge puts the result's objects
// in their place whole and a value the result leaves blank is cleared. The
// other kinds are replaced by the merge as it is.
//
// A device goes with what cannot be without it: its modules, its parts, the
// devices in its bays and the cables on its ports. Everything else that
// refers to a removed object is either restated by the result or removed
// too; what is left dangling fails the validation that ends the merge, and
// the merge then changes nothing.
func (inv *Inventory) makeRoomFor(incoming *TransformResult) {
	if !incoming.Complete {
		return
	}
	inv.remove(incoming.Remove)
	for id := range incoming.Locations {
		delete(inv.Locations, id)
	}
	for id := range incoming.Racks {
		delete(inv.Racks, id)
	}
	for id := range incoming.Devices {
		if stored := inv.Devices[id]; stored != nil {
			inv.unindexDevice(id, stored)
			delete(inv.Devices, id)
		}
	}
	for id := range incoming.Modules {
		delete(inv.Modules, id)
	}
}

// remove deletes the listed objects, leaves first: what is attached before
// what it is attached to.
func (inv *Inventory) remove(removals TransformRemovals) {
	for _, id := range removals.Cables {
		_ = inv.RemoveCable(id)
	}
	inv.removeAddressing(removals)
	inv.removeHardware(removals)
}

// removeAddressing deletes the listed addresses, prefixes, VLANs and VRFs,
// in that order: an address before its prefix, and a prefix before the VLAN
// and the VRFs it refers to.
func (inv *Inventory) removeAddressing(removals TransformRemovals) {
	for _, id := range removals.IPAddresses {
		_ = inv.removeIPAddress(id)
	}
	for _, id := range removals.Prefixes {
		delete(inv.Prefixes, id)
	}
	for _, id := range removals.VLANs {
		delete(inv.VLANs, id)
	}
	for _, id := range removals.VRFs {
		_ = inv.RemoveVRF(id)
	}
}

// removeHardware deletes the listed modules, devices, racks and locations,
// in that order: what is installed before what holds it.
func (inv *Inventory) removeHardware(removals TransformRemovals) {
	for _, id := range removals.Modules {
		if inv.Modules[id] != nil {
			inv.removeModule(id)
		}
	}
	for _, id := range removals.Devices {
		inv.removeDeviceTree(id)
	}
	for _, id := range removals.Racks {
		delete(inv.Racks, id)
	}
	for _, id := range removals.Locations {
		delete(inv.Locations, id)
	}
}

// leftOut refuses a complete result when the merge passed over a device or
// a module it brought: one with no name, or of a type the hardware library
// does not have. An overlay loses nothing to that, because the stored
// object stays. A complete result has had the stored object taken out to
// make room, so the object would be gone.
func (r *TransformResult) leftOut(remaps ReferenceRemaps) error {
	if !r.Complete {
		return nil
	}
	for _, id := range sortedIDs(r.Devices) {
		if _, merged := remaps.Devices[id]; !merged && r.Devices[id] != nil {
			return fmt.Errorf("device %q was not merged: it has no name, or its type %q is not in the hardware library; nothing was changed", r.Devices[id].Name, r.Devices[id].Slug)
		}
	}
	for _, id := range sortedIDs(r.Modules) {
		if _, merged := remaps.Modules[id]; !merged && r.Modules[id] != nil {
			return fmt.Errorf("module %q was not merged: its type %q is not in the hardware library; nothing was changed", r.Modules[id].Label(), r.Modules[id].Slug)
		}
	}
	return nil
}
