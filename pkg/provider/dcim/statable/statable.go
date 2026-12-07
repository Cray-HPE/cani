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
// Package statable says which stored objects a DCIM sheet has a row for. A
// sheet holds what a row can state and an import can find again. The export
// leaves out what fits neither, and an import that takes its sheet as the
// whole inventory must leave the same objects alone.
package statable

import (
	"github.com/Cray-HPE/cani/pkg/devicetypes"
	"github.com/google/uuid"
)

// Module reports whether a sheet has a row for a module. A spare, which is
// in no bay, is found again by its name, serial or asset tag, and one with
// none of them would be added again by every import.
func Module(m *devicetypes.CaniModuleType) bool {
	return m.ParentDevice != uuid.Nil || m.Name != "" || m.Serial != "" || m.AssetTag != ""
}

// Cable reports whether a sheet has a row for a cable. A cable row states
// both ends or neither, and a cable with neither is found again by its
// label alone. Each end a row states is an interface, so a cable with an
// end on anything else has no row (OtherEnds).
func Cable(c *devicetypes.CaniCableType) bool {
	if OtherEnds(c) {
		return false
	}
	switch ConnectedEnds(c) {
	case 0:
		return c.Label != ""
	case 1:
		return false
	}
	return true
}

// ConnectedEnds counts the ends of a cable that terminate on something.
func ConnectedEnds(c *devicetypes.CaniCableType) int {
	ends := 0
	if c.TerminationA != uuid.Nil || c.TerminationADevice != uuid.Nil {
		ends++
	}
	if c.TerminationB != uuid.Nil || c.TerminationBDevice != uuid.Nil {
		ends++
	}
	return ends
}

// OtherEnds reports whether a cable has an end that is not on an interface:
// a power, console or patch-panel port, as an import from another system
// records it by the termination type alone. The inventory holds no object
// for such a port, so the end has nothing a row could name.
func OtherEnds(c *devicetypes.CaniCableType) bool {
	return otherEnd(c.TerminationAType, c.TerminationA) || otherEnd(c.TerminationBType, c.TerminationB)
}

// otherEnd reports whether an end of the termination type, on the interface
// given, is on something other than an interface. A blank type is an
// interface.
func otherEnd(kind string, iface uuid.UUID) bool {
	return iface == uuid.Nil && kind != "" && kind != devicetypes.ContentTypeInterface
}
