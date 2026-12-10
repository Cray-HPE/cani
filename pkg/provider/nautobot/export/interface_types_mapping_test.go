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

// ---------- isValidNautobotInterfaceType ----------

func TestIsValidNautobotInterfaceType(t *testing.T) {
	validTypes := []string{
		"100base-tx", "1000base-t", "10gbase-x-sfpp", "25gbase-x-sfp28",
		"40gbase-x-qsfpp", "100gbase-x-qsfp28", "200gbase-x-qsfp56",
		"400gbase-x-osfp", "400gbase-x-qsfpdd",
		"infiniband-hdr", "infiniband-ndr",
		"virtual", "lag", "other",
	}
	for _, vt := range validTypes {
		if !isValidNautobotInterfaceType(vt) {
			t.Errorf("expected %q to be valid", vt)
		}
	}

	invalidTypes := []string{
		"nvlink", "pcie-gen5-x16", "spi", "", "garbage",
	}
	for _, ivt := range invalidTypes {
		if isValidNautobotInterfaceType(ivt) {
			t.Errorf("expected %q to be invalid", ivt)
		}
	}
}

func TestIsValidNautobotInterfaceTypeValid(t *testing.T) {
	validTypes := []string{
		"100base-tx", "1000base-t", "10gbase-x-sfpp", "25gbase-x-sfp28",
		"40gbase-x-qsfpp", "100gbase-x-qsfp28", "200gbase-x-qsfp56",
		"400gbase-x-osfp", "400gbase-x-qsfpdd",
		"infiniband-hdr", "infiniband-ndr",
		"virtual", "lag", "other",
	}
	for _, vt := range validTypes {
		if !isValidNautobotInterfaceType(vt) {
			t.Errorf("expected true for %q", vt)
		}
	}
}

func TestIsValidNautobotInterfaceTypeInvalid(t *testing.T) {
	invalidTypes := []string{"not-a-type", "ethernet", "1gbase-t", ""}
	for _, vt := range invalidTypes {
		if isValidNautobotInterfaceType(vt) {
			t.Errorf("expected false for %q", vt)
		}
	}
}

// ---------- mapInterfaceType additional cases ----------

func TestMapInterfaceType25g(t *testing.T) {
	got := mapInterfaceType("25gbase-x-sfp28")
	if got != "25gbase-x-sfp28" {
		t.Errorf("got %q, want '25gbase-x-sfp28'", got)
	}
}

func TestMapInterfaceType40g(t *testing.T) {
	got := mapInterfaceType("40gbase-x-qsfpp")
	if got != "40gbase-x-qsfpp" {
		t.Errorf("got %q, want '40gbase-x-qsfpp'", got)
	}
}

func TestMapInterfaceType100g(t *testing.T) {
	got := mapInterfaceType("100gbase-x-qsfp28")
	if got != "100gbase-x-qsfp28" {
		t.Errorf("got %q, want '100gbase-x-qsfp28'", got)
	}
}

func TestMapInterfaceType200g(t *testing.T) {
	got := mapInterfaceType("200gbase-x-qsfp56")
	if got != "200gbase-x-qsfp56" {
		t.Errorf("got %q, want '200gbase-x-qsfp56'", got)
	}
}

func TestMapInterfaceType100baseTx(t *testing.T) {
	got := mapInterfaceType("100base-tx")
	if got != "100base-tx" {
		t.Errorf("got %q, want '100base-tx'", got)
	}
}

func TestMapInterfaceType1gBaseT(t *testing.T) {
	got := mapInterfaceType("1gbase-t")
	if got != "1000base-t" {
		t.Errorf("got %q, want '1000base-t'", got)
	}
}

func TestMapInterfaceTypeInfinibandHDR(t *testing.T) {
	got := mapInterfaceType("infiniband-hdr")
	if got != "infiniband-hdr" {
		t.Errorf("got %q, want 'infiniband-hdr'", got)
	}
}

func TestMapInterfaceType400gQSFPDD(t *testing.T) {
	got := mapInterfaceType("400gbase-x-qsfpdd")
	if got != "400gbase-x-qsfpdd" {
		t.Errorf("got %q, want '400gbase-x-qsfpdd'", got)
	}
}

// ---------- resolveCableType slug-based fallback ----------

func TestResolveCableTypeSlugCat(t *testing.T) {
	cable := &devicetypes.CaniCableType{Slug: "some-cat5e-cable"}
	got := resolveCableType(cable)
	if got == nil {
		t.Fatal("expected non-nil for slug containing 'cat'")
	}
}

func TestResolveCableTypeSlugDAC(t *testing.T) {
	cable := &devicetypes.CaniCableType{Slug: "hpe-dac-1m"}
	got := resolveCableType(cable)
	if got == nil {
		t.Fatal("expected non-nil for slug containing 'dac'")
	}
}

func TestResolveCableTypeSlugAOC(t *testing.T) {
	cable := &devicetypes.CaniCableType{Slug: "mellanox-aoc-10m"}
	got := resolveCableType(cable)
	if got == nil {
		t.Fatal("expected non-nil for slug containing 'aoc'")
	}
}

func TestResolveCableTypeSlugFiber(t *testing.T) {
	cable := &devicetypes.CaniCableType{Slug: "fiber-lc-om4-5m"}
	got := resolveCableType(cable)
	if got == nil {
		t.Fatal("expected non-nil for slug containing 'fiber'")
	}
}

func TestResolveCableTypeSlugMMF(t *testing.T) {
	cable := &devicetypes.CaniCableType{Slug: "mmf-om3-cable"}
	got := resolveCableType(cable)
	if got == nil {
		t.Fatal("expected non-nil for slug containing 'mmf'")
	}
}

func TestResolveCableTypeConnectorLC(t *testing.T) {
	cable := &devicetypes.CaniCableType{ConnectorType: "lc"}
	got := resolveCableType(cable)
	if got == nil {
		t.Fatal("expected non-nil for LC connector")
	}
}

func TestResolveCableTypeConnectorMPO(t *testing.T) {
	cable := &devicetypes.CaniCableType{ConnectorType: "mpo"}
	got := resolveCableType(cable)
	if got == nil {
		t.Fatal("expected non-nil for MPO connector")
	}
}

func TestResolveCableTypeCategoryMMF(t *testing.T) {
	cable := &devicetypes.CaniCableType{CableCategory: "mmf-om3"}
	got := resolveCableType(cable)
	if got == nil {
		t.Fatal("expected non-nil for mmf-om3 category")
	}
}

func TestResolveCableTypeCategorySMF(t *testing.T) {
	cable := &devicetypes.CaniCableType{CableCategory: "smf-os2"}
	got := resolveCableType(cable)
	if got == nil {
		t.Fatal("expected non-nil for smf-os2 category")
	}
}
