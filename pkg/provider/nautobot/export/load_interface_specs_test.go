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
)

// ---------- getDeviceInterfaceSpecs ----------

func TestGetDeviceInterfaceSpecsWithInterfaces(t *testing.T) {
	mgmt := true
	dev := &devicetypes.CaniDeviceType{
		Type: "node",
		Interfaces: []devicetypes.InterfaceSpec{
			{Name: "eth0", Type: "1000base-t"},
			{Name: "mgmt0", Type: "1000base-t", MgmtOnly: &mgmt},
			{Name: "ib0", Type: "infiniband-ndr"},
		},
	}

	specs := getDeviceInterfaceSpecs(dev)
	if len(specs) != 3 {
		t.Fatalf("expected 3 specs, got %d", len(specs))
	}
	if specs[0].Name != "eth0" || specs[0].Type != "1000base-t" {
		t.Errorf("spec[0] = %+v", specs[0])
	}
	if specs[2].Name != "ib0" || specs[2].Type != "infiniband-ndr" || specs[2].Speed != 400000000 {
		t.Errorf("spec[2] = %+v", specs[2])
	}
}

// TestGetDeviceInterfaceSpecsPreservesDescription verifies that Description
// is carried from the device-type InterfaceSpec to the export interfaceSpec.
func TestGetDeviceInterfaceSpecsPreservesDescription(t *testing.T) {
	dev := &devicetypes.CaniDeviceType{
		Type: "switch",
		Interfaces: []devicetypes.InterfaceSpec{
			{Name: "lag256", Type: "lag", Description: "ISL link"},
			{Name: "1/1/1", Type: "100gbase-x-qsfp28"},
		},
	}

	specs := getDeviceInterfaceSpecs(dev)
	if len(specs) != 2 {
		t.Fatalf("expected 2 specs, got %d", len(specs))
	}
	if specs[0].Description != "ISL link" {
		t.Errorf("spec[0].Description = %q, want %q", specs[0].Description, "ISL link")
	}
	if specs[1].Description != "" {
		t.Errorf("spec[1].Description = %q, want empty", specs[1].Description)
	}
}

func TestGetDeviceInterfaceSpecsFallbackBlade(t *testing.T) {
	dev := &devicetypes.CaniDeviceType{
		Type:  devicetypes.Type(devicetypes.Blade),
		Model: "ProLiant DL360",
	}

	specs := getDeviceInterfaceSpecs(dev)
	// Should have iLO + 4 eth = 5 interfaces
	if len(specs) < 5 {
		t.Fatalf("expected at least 5 specs for blade, got %d", len(specs))
	}
	if specs[0].Name != "iLO" {
		t.Errorf("first spec should be iLO, got %q", specs[0].Name)
	}
}

func TestGetDeviceInterfaceSpecsFallbackHSNSwitch(t *testing.T) {
	dev := &devicetypes.CaniDeviceType{
		Type: devicetypes.Type(devicetypes.HSNSwitch),
	}

	specs := getDeviceInterfaceSpecs(dev)
	// mgmt0 + 64 osfp = 65
	if len(specs) != 65 {
		t.Fatalf("expected 65 specs for HSN switch, got %d", len(specs))
	}
	if specs[0].Name != "mgmt0" {
		t.Errorf("first spec should be mgmt0, got %q", specs[0].Name)
	}
	if specs[1].Type != "infiniband-ndr" {
		t.Errorf("osfp type = %q, want infiniband-ndr", specs[1].Type)
	}
}

func TestGetDeviceInterfaceSpecsFallbackMgmtSwitch(t *testing.T) {
	dev := &devicetypes.CaniDeviceType{
		Type: devicetypes.Type(devicetypes.MgmtSwitch),
	}

	specs := getDeviceInterfaceSpecs(dev)
	// mgmt0 + 48 ports + 4 sfp = 53
	if len(specs) != 53 {
		t.Fatalf("expected 53 specs for mgmt switch, got %d", len(specs))
	}
}

func TestGetDeviceInterfaceSpecsFallbackPDU(t *testing.T) {
	dev := &devicetypes.CaniDeviceType{
		Type: devicetypes.Type(devicetypes.CabinetPDU),
	}

	specs := getDeviceInterfaceSpecs(dev)
	if len(specs) != 1 || specs[0].Name != "mgmt0" {
		t.Fatalf("expected 1 mgmt spec for PDU, got %d", len(specs))
	}
}

func TestGetDeviceInterfaceSpecsInfinibandNode(t *testing.T) {
	dev := &devicetypes.CaniDeviceType{
		Type:  devicetypes.Type(devicetypes.Node),
		Model: "Quantum InfiniBand NDR Switch",
	}

	specs := getDeviceInterfaceSpecs(dev)
	// Should have iLO + 4 eth + 2 ib = 7
	if len(specs) != 7 {
		t.Fatalf("expected 7 specs for IB node, got %d", len(specs))
	}
	// Last two should be IB
	if specs[5].Name != "ib0" || specs[6].Name != "ib1" {
		t.Errorf("IB interfaces: %q, %q", specs[5].Name, specs[6].Name)
	}
}

// ---------- getSpeedForType additional ----------

func TestGetSpeedForType200g(t *testing.T) {
	if got := getSpeedForType("200gbase-x-qsfp56"); got != 200000000 {
		t.Errorf("got %d, want 200000000", got)
	}
}

func TestGetSpeedForTypeInfinibandHDR(t *testing.T) {
	if got := getSpeedForType("infiniband-hdr"); got != 200000000 {
		t.Errorf("got %d, want 200000000", got)
	}
}

func TestGetSpeedForTypeInfinibandNDR(t *testing.T) {
	if got := getSpeedForType("infiniband-ndr"); got != 400000000 {
		t.Errorf("got %d, want 400000000", got)
	}
}

func TestGetSpeedForType400gOSFP(t *testing.T) {
	if got := getSpeedForType("400gbase-x-osfp"); got != 400000000 {
		t.Errorf("got %d, want 400000000", got)
	}
}

func TestGetSpeedForType25g(t *testing.T) {
	if got := getSpeedForType("25gbase-x-sfp28"); got != 25000000 {
		t.Errorf("got %d, want 25000000", got)
	}
}

func TestGetSpeedForTypeUnknown(t *testing.T) {
	if got := getSpeedForType("some-unknown-type"); got != 1000000 {
		t.Errorf("got %d, want 1000000 (default)", got)
	}
}

// ---------- containsInfiniband additional ----------

func TestContainsInfinibandModel(t *testing.T) {
	dev := &devicetypes.CaniDeviceType{Model: "Mellanox InfiniBand Switch"}
	if !containsInfiniband(dev) {
		t.Error("expected true for model containing 'infiniband'")
	}
}

func TestContainsInfinibandNDR(t *testing.T) {
	dev := &devicetypes.CaniDeviceType{Model: "NDR-400G Switch"}
	if !containsInfiniband(dev) {
		t.Error("expected true for model containing 'ndr'")
	}
}

func TestContainsInfinibandHDR(t *testing.T) {
	dev := &devicetypes.CaniDeviceType{Model: "QM8700 HDR Switch"}
	if !containsInfiniband(dev) {
		t.Error("expected true for model containing 'hdr'")
	}
}

func TestContainsInfinibandMCX(t *testing.T) {
	dev := &devicetypes.CaniDeviceType{Model: "MCX653105A-HDAT"}
	if !containsInfiniband(dev) {
		t.Error("expected true for model containing 'mcx'")
	}
}

func TestContainsInfinibandFalse(t *testing.T) {
	dev := &devicetypes.CaniDeviceType{Model: "HPE ProLiant DL380"}
	if containsInfiniband(dev) {
		t.Error("expected false for standard server model")
	}
}

// ---------- getSpeedForType 40g and 100g ----------

func TestGetSpeedForType40g(t *testing.T) {
	if got := getSpeedForType("40gbase-x-qsfpp"); got != 40000000 {
		t.Errorf("got %d, want 40000000", got)
	}
}

func TestGetSpeedForType100g(t *testing.T) {
	if got := getSpeedForType("100gbase-x-qsfp28"); got != 100000000 {
		t.Errorf("got %d, want 100000000", got)
	}
}

func TestGetSpeedForType10g(t *testing.T) {
	if got := getSpeedForType("10gbase-x-sfpp"); got != 10000000 {
		t.Errorf("got %d, want 10000000", got)
	}
}

func TestGetSpeedForType100baseTx(t *testing.T) {
	if got := getSpeedForType("100base-tx"); got != 100000 {
		t.Errorf("got %d, want 100000", got)
	}
}
