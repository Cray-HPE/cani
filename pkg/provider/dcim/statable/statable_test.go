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
package statable

import (
	"testing"

	"github.com/Cray-HPE/cani/pkg/devicetypes"
	"github.com/google/uuid"
)

// TestModule_ASpareNeedsSomethingToBeFoundBy verifies that a sheet has a
// row for an installed module and for a spare with a name, a serial or an
// asset tag, and has none for a spare with none of them.
//
// Why it matters: the export writes a row for exactly these modules, and
// an import that takes its sheet as the whole inventory removes a stored
// module that has a row in no sheet. A spare nothing identifies has no row
// to be left out of, and must not be removed for lacking one.
// Inputs: a module in a bay with no name, and spares with a name, a serial,
// an asset tag, and nothing. Outputs: true for the first four, false for
// the last.
// Data choice: each spare has one identifying value, so each is checked on
// its own.
func TestModule_ASpareNeedsSomethingToBeFoundBy(t *testing.T) {
	for name, tc := range map[string]struct {
		module devicetypes.CaniModuleType
		want   bool
	}{
		"installed":          {devicetypes.CaniModuleType{ParentDevice: uuid.New()}, true},
		"spare with a name":  {devicetypes.CaniModuleType{Name: "nic-1"}, true},
		"spare with serial":  {devicetypes.CaniModuleType{Serial: "S-1"}, true},
		"spare with a tag":   {devicetypes.CaniModuleType{AssetTag: "A-1"}, true},
		"spare with nothing": {devicetypes.CaniModuleType{Slug: "hpe-2p-25gbe-pcie-nic"}, false},
	} {
		if got := Module(&tc.module); got != tc.want {
			t.Errorf("%s: Module = %v, want %v", name, got, tc.want)
		}
	}
}

// TestCable_HasARowWithBothEndsOrWithALabel verifies that a sheet has a
// row for a cable connected at both ends and for an unconnected cable with
// a label, and has none for a cable with one end or for an unconnected
// cable without a label, and that an end counts however it is recorded.
//
// Why it matters: a cable row states both ends or neither, and a cable
// with neither is found again by its label alone. The export leaves the
// others out and a complete import leaves them in place, and both ask
// here, so they cannot come to different answers.
// Inputs: cables with both ends recorded by interface, both by device and
// port, one end with a label, no end with a label, and no end without one;
// then a labelled cable between a power port and a power outlet, one from
// an interface to a patch-panel port, and one whose ends are recorded as
// interfaces by their type as well.
// Outputs: the count of connected ends of each, and true for the first,
// second, fourth and last only.
// Data choice: the one-ended cable has a label, to show that a label does
// not give it a row. The power cable has one too: without its termination
// types it would be a spare cable in stock, which it is not.
func TestCable_HasARowWithBothEndsOrWithALabel(t *testing.T) {
	a, b := uuid.New(), uuid.New()
	for name, tc := range map[string]struct {
		cable devicetypes.CaniCableType
		ends  int
		want  bool
	}{
		"both ends by interface":       {devicetypes.CaniCableType{TerminationA: a, TerminationB: b}, 2, true},
		"both ends by device and port": {devicetypes.CaniCableType{TerminationADevice: a, TerminationAPort: "1", TerminationBDevice: b, TerminationBPort: "2"}, 2, true},
		"one end and a label":          {devicetypes.CaniCableType{Label: "C-1", TerminationBDevice: b, TerminationBPort: "2"}, 1, false},
		"no end and a label":           {devicetypes.CaniCableType{Label: "C-2"}, 0, true},
		"no end and no label":          {devicetypes.CaniCableType{Slug: "hpe-3m-cat6-stp"}, 0, false},
		"a power cable with a label": {devicetypes.CaniCableType{Label: "PWR-1",
			TerminationAType: "dcim.powerport", TerminationBType: "dcim.poweroutlet"}, 0, false},
		"an interface to a patch panel": {devicetypes.CaniCableType{Label: "PP-1", TerminationA: a,
			TerminationAType: "dcim.interface", TerminationBType: "dcim.frontport"}, 1, false},
		"both ends typed as interfaces": {devicetypes.CaniCableType{TerminationA: a, TerminationB: b,
			TerminationAType: "dcim.interface", TerminationBType: "dcim.interface"}, 2, true},
	} {
		if got := ConnectedEnds(&tc.cable); got != tc.ends {
			t.Errorf("%s: ConnectedEnds = %d, want %d", name, got, tc.ends)
		}
		if got := Cable(&tc.cable); got != tc.want {
			t.Errorf("%s: Cable = %v, want %v", name, got, tc.want)
		}
	}
}
