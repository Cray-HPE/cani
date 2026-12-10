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
