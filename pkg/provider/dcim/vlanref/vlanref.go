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
// Package vlanref says which VLAN a DCIM sheet means by an ID or a name. A
// site has its own VLAN 10, so an ID or a name alone may be several VLANs,
// and a row means the one of its own place. The import resolves a
// reference and the export decides how to write one by the same rule here,
// so that a sheet imports back as it was written.
package vlanref

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"github.com/Cray-HPE/cani/pkg/devicetypes"
	"github.com/google/uuid"
)

// maxDepth bounds a walk up a hierarchy, which a loop in stored data would
// otherwise never leave.
const maxDepth = 64

// Index finds the VLANs of one inventory by ID and by name.
type Index struct {
	inv    *devicetypes.Inventory
	byName map[string][]*devicetypes.CaniVLAN
	byVID  map[int][]*devicetypes.CaniVLAN
}

// NewIndex indexes the VLANs an inventory holds now that a sheet has a row
// for, which hasRow says: a row can refer to no other. The VLANs of one ID
// or name are in the same order whenever the inventory is the same.
func NewIndex(inv *devicetypes.Inventory, hasRow func(*devicetypes.CaniVLAN) bool) *Index {
	x := &Index{inv: inv, byName: map[string][]*devicetypes.CaniVLAN{}, byVID: map[int][]*devicetypes.CaniVLAN{}}
	var all []*devicetypes.CaniVLAN
	for _, vlan := range inv.VLANs {
		if vlan != nil && hasRow(vlan) {
			all = append(all, vlan)
		}
	}
	slices.SortFunc(all, func(a, b *devicetypes.CaniVLAN) int {
		return cmp.Or(cmp.Compare(a.VID, b.VID), strings.Compare(a.Name, b.Name), slices.Compare(a.ID[:], b.ID[:]))
	})
	for _, vlan := range all {
		x.byName[vlan.Name] = append(x.byName[vlan.Name], vlan)
		x.byVID[vlan.VID] = append(x.byVID[vlan.VID], vlan)
	}
	return x
}

// Named returns the VLANs with exactly this name.
func (x *Index) Named(name string) []*devicetypes.CaniVLAN {
	return x.byName[name]
}

// Matching returns the VLANs an ID or a name stands for: those with the ID
// when it is a number some VLAN has, and those with the name otherwise.
func (x *Index) Matching(ref string) []*devicetypes.CaniVLAN {
	if vid, err := strconv.Atoi(ref); err == nil && len(x.byVID[vid]) > 0 {
		return x.byVID[vid]
	}
	return x.byName[ref]
}

// At returns the VLANs among candidates that are at a location; uuid.Nil
// is those with no location.
func At(candidates []*devicetypes.CaniVLAN, location uuid.UUID) []*devicetypes.CaniVLAN {
	var at []*devicetypes.CaniVLAN
	for _, vlan := range candidates {
		if vlan.Location == location {
			at = append(at, vlan)
		}
	}
	return at
}

// Nearest returns the one of candidates that a row at a location means,
// or nil when it cannot be told. A single candidate is meant from
// anywhere. Of several, it is the one at the row's location, or at the
// nearest location that one is in which has any. A VLAN with no location
// is above every location, so it is meant where no site has its own. Two
// at one level, or none on the way up, is no answer.
func (x *Index) Nearest(candidates []*devicetypes.CaniVLAN, from uuid.UUID) *devicetypes.CaniVLAN {
	if len(candidates) == 1 {
		return candidates[0]
	}
	for _, level := range x.above(from) {
		if at := At(candidates, level); len(at) > 0 {
			if len(at) == 1 {
				return at[0]
			}
			return nil
		}
	}
	return nil
}

// above lists a location and each location it is in, nearest first, and
// then no location, which is above them all.
func (x *Index) above(id uuid.UUID) []uuid.UUID {
	var levels []uuid.UUID
	for len(levels) < maxDepth && id != uuid.Nil {
		levels = append(levels, id)
		location := x.inv.Locations[id]
		if location == nil {
			break
		}
		id = location.Parent
	}
	return append(levels, uuid.Nil)
}

// DeviceLocation returns the location a device is at: that of its rack,
// that of the device it is in, or the one it stands at outside any rack;
// uuid.Nil when it is placed nowhere. It follows the device's parent, so
// it holds for a device a row has just built as for one the inventory has
// worked out the place of.
func DeviceLocation(inv *devicetypes.Inventory, device *devicetypes.CaniDeviceType) uuid.UUID {
	for depth := 0; device != nil && depth < maxDepth; depth++ {
		if rack := inv.Racks[device.Parent]; rack != nil {
			return rack.Location
		}
		parent := inv.Devices[cmp.Or(device.ParentDevice, device.Parent)]
		if parent == nil {
			return device.Location
		}
		device = parent
	}
	return uuid.Nil
}
