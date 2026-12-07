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
	"cmp"
	"slices"
	"strconv"

	"github.com/Cray-HPE/cani/pkg/devicetypes"
	"github.com/google/uuid"
)

// separator stands between the parts of what a row finds a record by. No
// cell can hold it, so two keys are equal only when every part is.
const separator = "\x00"

// Addressing says which VRFs, VLANs, prefixes and addresses of one
// inventory a sheet has a row for. A row finds a VRF by its namespace and
// name, a prefix by its namespace and CIDR, and an address by its
// namespace and host. An inventory from before it kept one record for
// each may hold several, and a row that names what they share is refused,
// so the sheet has a row for none of them. A row finds a VLAN by its name,
// its location and its ID; no command removes a VLAN stored twice, so of
// several such records the first by UUID has the row and the others have
// none. A record with no name, CIDR or address has nothing to be found by.
type Addressing struct {
	without map[uuid.UUID]bool
}

// NewAddressing reads which addressing records of an inventory have a row
// as the inventory is now.
func NewAddressing(inv *devicetypes.Inventory) *Addressing {
	a := &Addressing{without: map[uuid.UUID]bool{}}
	const none, afterFirst = 0, 1
	mark(a, inv.VRFs, none, func(v *devicetypes.CaniVRF) string {
		return devicetypes.NamespaceOrDefault(v.Namespace) + separator + v.Name
	})
	mark(a, inv.Prefixes, none, func(p *devicetypes.CaniPrefix) string {
		return devicetypes.NamespaceOrDefault(p.Namespace) + separator + devicetypes.CanonicalCIDR(p.Prefix)
	})
	mark(a, inv.IPAddresses, none, func(ip *devicetypes.CaniIPAddress) string {
		return inv.IPAddressNamespace(ip) + separator + devicetypes.CanonicalHost(cmp.Or(ip.Host, ip.Address))
	})
	mark(a, inv.VLANs, afterFirst, func(v *devicetypes.CaniVLAN) string {
		return v.Name + separator + v.Location.String() + separator + strconv.Itoa(v.VID)
	})
	return a
}

// mark records, of the records that share a key, those from position keep
// on in UUID order as having no row: all of them, or all but the first.
func mark[T any](a *Addressing, records map[uuid.UUID]*T, keep int, key func(*T) string) {
	groups := map[string][]uuid.UUID{}
	for id, record := range records {
		if record != nil {
			groups[key(record)] = append(groups[key(record)], id)
		}
	}
	for _, ids := range groups {
		if len(ids) < 2 {
			continue
		}
		slices.SortFunc(ids, func(x, y uuid.UUID) int { return slices.Compare(x[:], y[:]) })
		for _, id := range ids[keep:] {
			a.without[id] = true
		}
	}
}

// VRF reports whether a sheet has a row for a VRF.
func (a *Addressing) VRF(v *devicetypes.CaniVRF) bool {
	return v.Name != "" && !a.without[v.ID]
}

// VLAN reports whether a sheet has a row for a VLAN.
func (a *Addressing) VLAN(v *devicetypes.CaniVLAN) bool {
	return v.Name != "" && !a.without[v.ID]
}

// Prefix reports whether a sheet has a row for a prefix.
func (a *Addressing) Prefix(p *devicetypes.CaniPrefix) bool {
	return p.Prefix != "" && !a.without[p.ID]
}

// Address reports whether a sheet has a row for an address.
func (a *Addressing) Address(ip *devicetypes.CaniIPAddress) bool {
	return cmp.Or(ip.Address, ip.Host) != "" && !a.without[ip.ID]
}
