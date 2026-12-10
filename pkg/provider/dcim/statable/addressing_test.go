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

// id returns a UUID that sorts by n, so a test can say which of two
// records is the first.
func id(n byte) uuid.UUID {
	return uuid.UUID{15: n}
}

func TestAddressing_ARecordThatSharesWhatFindsItHasNoRow(t *testing.T) {
	inv := devicetypes.NewInventory()
	vrf := func(n byte, name, namespace string) *devicetypes.CaniVRF {
		v := &devicetypes.CaniVRF{ID: id(n), Name: name, Namespace: namespace}
		inv.VRFs[v.ID] = v
		return v
	}
	prefix := func(n byte, cidr, namespace string) *devicetypes.CaniPrefix {
		p := &devicetypes.CaniPrefix{ID: id(n), Prefix: cidr, Namespace: namespace}
		inv.Prefixes[p.ID] = p
		return p
	}
	address := func(n byte, text string, parent uuid.UUID) *devicetypes.CaniIPAddress {
		a := &devicetypes.CaniIPAddress{ID: id(n), Address: text, Parent: parent}
		inv.IPAddresses[a.ID] = a
		return a
	}
	vrfs := map[*devicetypes.CaniVRF]bool{vrf(1, "blue", "Global"): false, vrf(2, "blue", ""): false, vrf(3, "blue", "tenant-a"): true, vrf(4, "", ""): false}
	tenant := prefix(13, "10.0.0.0/24", "tenant-a")
	prefixes := map[*devicetypes.CaniPrefix]bool{prefix(11, "10.0.0.0/24", "Global"): false, prefix(12, "10.0.0.7/24", ""): false, tenant: true}
	addresses := map[*devicetypes.CaniIPAddress]bool{address(21, "10.0.0.5/24", uuid.Nil): false, address(22, "10.0.0.5/25", uuid.Nil): false, address(23, "10.0.0.5/24", tenant.ID): true}

	has := NewAddressing(inv)
	for v, want := range vrfs {
		if got := has.VRF(v); got != want {
			t.Errorf("VRF %q in %q: %v, want %v", v.Name, v.Namespace, got, want)
		}
	}
	for p, want := range prefixes {
		if got := has.Prefix(p); got != want {
			t.Errorf("prefix %s in %q: %v, want %v", p.Prefix, p.Namespace, got, want)
		}
	}
	for a, want := range addresses {
		if got := has.Address(a); got != want {
			t.Errorf("address %s under %s: %v, want %v", a.Address, a.Parent, got, want)
		}
	}
}

func TestAddressing_OneOfSeveralRecordsOfAVLANHasTheRow(t *testing.T) {
	inv := devicetypes.NewInventory()
	vlan := func(n byte, name string, vid int, location uuid.UUID) *devicetypes.CaniVLAN {
		v := &devicetypes.CaniVLAN{ID: id(n), Name: name, VID: vid, Location: location}
		inv.VLANs[v.ID] = v
		return v
	}
	want := map[*devicetypes.CaniVLAN]bool{
		vlan(9, "mgmt", 10, uuid.Nil): false, vlan(5, "mgmt", 10, uuid.Nil): false, vlan(2, "mgmt", 10, uuid.Nil): true,
		vlan(6, "mgmt", 10, id(100)): true, vlan(7, "mgmt", 11, uuid.Nil): true, vlan(8, "", 12, uuid.Nil): false,
	}

	has := NewAddressing(inv)
	for v, expected := range want {
		if got := has.VLAN(v); got != expected {
			t.Errorf("VLAN %q %d at %s (%s): %v, want %v", v.Name, v.VID, v.Location, v.ID, got, expected)
		}
	}
}
