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
	"slices"
	"testing"
)

func TestMergePropertiesCarriesDeclaredModuleBays(t *testing.T) {
	d := &CaniDeviceType{Name: "srv", ModuleBays: []ModuleBaySpec{{Name: "PCIe1"}}}
	declared := []ModuleBaySpec{{Name: "Slot B", Position: "2"}}

	if !d.MergeProperties(&CaniDeviceType{Name: "srv", ModuleBays: declared}) || !slices.Equal(d.ModuleBays, declared) {
		t.Fatalf("bays after merge = %+v, want %+v and a reported change", d.ModuleBays, declared)
	}
	if d.MergeProperties(&CaniDeviceType{Name: "srv"}) || !slices.Equal(d.ModuleBays, declared) {
		t.Fatalf("bays after empty merge = %+v, want %+v and no change", d.ModuleBays, declared)
	}
}

func TestMergePropertiesCarriesPlatform(t *testing.T) {
	d := &CaniDeviceType{Name: "sw", Platform: "Cumulus Linux"}

	if !d.MergeProperties(&CaniDeviceType{Name: "sw", Platform: "AOS-CX"}) || d.Platform != "AOS-CX" {
		t.Fatalf("platform after merge = %q, want %q and a reported change", d.Platform, "AOS-CX")
	}
	if d.MergeProperties(&CaniDeviceType{Name: "sw"}) || d.Platform != "AOS-CX" {
		t.Fatalf("platform after empty merge = %q, want %q and no change", d.Platform, "AOS-CX")
	}
}
