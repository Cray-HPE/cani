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

// TestAddressing_ARecordThatSharesWhatFindsItHasNoRow verifies that a
// sheet has a row for a VRF, a prefix and an address that is the only one
// of its name, CIDR or host in its namespace, and none for records that
// share it or have none.
//
// Why it matters: a row finds each of these by namespace and name, CIDR or
// host, and is refused when several records have what it names. An
// inventory from before a namespace was kept may hold such records. The
// export leaves them out so the sheet imports back, and an import that
// takes its sheet as the whole inventory must not remove them for having
// no row.
// Inputs: a VRF name, a CIDR and a host each held twice in the default
// namespace, once by a record that stores the namespace as "Global" and
// once by one that stores nothing; the same name, CIDR and host once in
// tenant-a; a VRF with no name; a prefix that spells its CIDR with host
// bits; and an address that has its namespace from its prefix alone.
// Outputs: true for the records of tenant-a and false for the others.
// Data choice: each pair differs in how it spells what it shares, the
// namespace, the CIDR and the mask, because the inventory takes those
// spellings as one and a comparison of the text would not.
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

// TestAddressing_OneOfSeveralRecordsOfAVLANHasTheRow verifies that a sheet
// has a row for a VLAN with a name, and, of several records with one name,
// location and ID, for the first by UUID alone.
//
// Why it matters: `cani alpha add vlan` run twice stores a VLAN twice, and
// no command removes one. A row finds a VLAN by its name, its location and
// its ID, so two rows for such a pair would be the same row. The first
// record keeps the row, so the VLAN stays in the sheet and what refers to
// it still can.
// Inputs: mgmt with the ID 10 and no location stored three times; mgmt at
// a location; mgmt with the ID 11; and a VLAN with no name. Outputs: true
// for the record of the three with the lowest UUID and for the two that
// differ in location or ID; false for the other two records and for the
// VLAN with no name.
// Data choice: the three records are added highest UUID first, so the one
// kept is not the first that was stored.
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
