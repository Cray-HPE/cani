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

	"github.com/google/uuid"
)

// portInventory returns a server with two ports of its own, iLO and Port
// 1, a two-port card in bay PCIe 2 and a four-port card in bay PCIe 9, and
// the UUIDs of the server and the two cards.
func portInventory() (*Inventory, uuid.UUID, uuid.UUID, uuid.UUID) {
	inv := NewInventory()
	server, card2, card9 := uuid.New(), uuid.New(), uuid.New()
	inv.Devices[server] = &CaniDeviceType{ID: server, Name: "srv1",
		Interfaces: []InterfaceSpec{{Name: "iLO", Type: "1000base-t"}, {Name: "Port 1", Type: "1000base-t"}}}
	inv.Modules[card9] = &CaniModuleType{ID: card9, Name: "srv1-PCIe 9", ParentDevice: server, ModuleBayName: "PCIe 9",
		Interfaces: []InterfaceSpec{{Name: "Port 1"}, {Name: "Port 2"}, {Name: "Port 3"}, {Name: "Port 4"}}}
	inv.Modules[card2] = &CaniModuleType{ID: card2, Name: "srv1-PCIe 2", ParentDevice: server, ModuleBayName: "PCIe 2",
		Interfaces: []InterfaceSpec{{Name: "Port 1"}, {Name: "Port 2"}}}
	return inv, server, card2, card9
}

func portRefs(ports []Port) []string {
	refs := make([]string, 0, len(ports))
	for _, p := range ports {
		refs = append(refs, p.Ref)
	}
	return refs
}

// TestPorts_ListsAModulesPortsUnderItsBay verifies the ports that can be
// named on a device are its own and then those of the cards in it, each
// card's qualified by its bay and the cards in bay order; that a card asked
// for by itself lists its ports unqualified; and that each port is the
// stored interface itself.
//
// Why it matters: two cards in one server each have a "Port 1", and the bay
// is the only thing that tells them apart. A caller that resolves a name
// writes what it learns, a MAC or a new UUID, onto the port it was given,
// which has to be the inventory's own.
// Inputs: a server with iLO and Port 1 of its own and cards in bays PCIe 2
// and PCIe 9; the server, the PCIe 9 card and a UUID the inventory does not
// have. Outputs: the server's two ports, then the two of PCIe 2 before the
// four of PCIe 9; the card's four names as they are; nothing for the
// unknown UUID; a MAC written through a listed port is on the stored server.
// Data choice: the cards are stored in the order 9, 2, so only sorting by
// bay can list PCIe 2 first.
func TestPorts_ListsAModulesPortsUnderItsBay(t *testing.T) {
	inv, server, _, card9 := portInventory()

	onServer, onCard, onNothing := inv.Ports(server), inv.Ports(card9), inv.Ports(uuid.New())

	wantServer := []string{"iLO", "Port 1", "PCIe 2/Port 1", "PCIe 2/Port 2", "PCIe 9/Port 1", "PCIe 9/Port 2", "PCIe 9/Port 3", "PCIe 9/Port 4"}
	if got := portRefs(onServer); !slices.Equal(got, wantServer) {
		t.Errorf("ports of the server = %q, want %q", got, wantServer)
	}
	if got, want := portRefs(onCard), []string{"Port 1", "Port 2", "Port 3", "Port 4"}; !slices.Equal(got, want) {
		t.Errorf("ports of the card = %q, want %q", got, want)
	}
	if onNothing != nil {
		t.Errorf("ports of a UUID the inventory does not have = %v, want none", onNothing)
	}
	if len(onServer) > 0 {
		onServer[0].Spec.MacAddress = "aa:bb:cc:dd:ee:01"
	}
	if got := inv.Devices[server].Interfaces[0].MacAddress; got != "aa:bb:cc:dd:ee:01" {
		t.Errorf("a MAC written through the first listed port left the stored iLO with %q", got)
	}
}

// TestFindPorts_ReadsANameAsWrittenBeforeForgivingIt verifies a name finds
// the port written that way first: the owner's own port before a card's
// port of the same name, a card's port named without its bay when only one
// card has it, and a port by its bay; and that case and spacing are forgiven
// only when nothing is written that way.
//
// Why it matters: names are typed by people reading labels off hardware, so
// "ilo" has to find iLO, but forgiving must never turn a name that means
// one port into a choice between two.
// Inputs: the server of portInventory and one name per rule.
// Outputs: the one port each name means, by owner and reference.
// Data choice: the server and both cards have a "Port 1", so "Port 1" as
// written has to mean the server's own, and "Port 3" exists on the PCIe 9
// card alone, so it needs no bay.
func TestFindPorts_ReadsANameAsWrittenBeforeForgivingIt(t *testing.T) {
	inv, server, card2, card9 := portInventory()
	tests := []struct {
		name  string
		owner uuid.UUID
		ref   string
	}{
		{"iLO", server, "iLO"},
		{"Port 1", server, "Port 1"},
		{"PCIe 2/Port 1", card2, "PCIe 2/Port 1"},
		{"Port 3", card9, "PCIe 9/Port 3"},
		{"ilo", server, "iLO"},
		{"pcie9/port1", card9, "PCIe 9/Port 1"},
		{"port4", card9, "PCIe 9/Port 4"},
	}

	for _, tt := range tests {
		found := inv.FindPorts(server, tt.name)

		if len(found) != 1 || found[0].Owner != tt.owner || found[0].Ref != tt.ref {
			t.Errorf("FindPorts(server, %q) = %q, want the one port %q of %s", tt.name, portRefs(found), tt.ref, tt.owner)
		}
	}
}

// TestFindPorts_ReturnsEveryPortANameCouldMean verifies a name two cards
// both have comes back as both ports, in bay order, and that a name nothing
// has, or an owner the inventory does not have, comes back as none.
//
// Why it matters: the caller tells "ambiguous" from "no such port" by how
// many come back, and words its error from the references, so a name must
// not be settled by picking the first card.
// Inputs: "Port 2", which both cards have and the server does not; "1/11"
// on the server; "iLO" on a UUID the inventory does not have.
// Outputs: PCIe 2/Port 2 and PCIe 9/Port 2; none; none.
// Data choice: "1/11" is what a slip makes of "1/1/1", and folding must not
// drop the slashes that keep such names apart.
func TestFindPorts_ReturnsEveryPortANameCouldMean(t *testing.T) {
	inv, server, _, _ := portInventory()
	inv.Devices[server].Interfaces = append(inv.Devices[server].Interfaces, InterfaceSpec{Name: "1/1/1"})

	both, typo, noOwner := inv.FindPorts(server, "Port 2"), inv.FindPorts(server, "1/11"), inv.FindPorts(uuid.New(), "iLO")

	if got, want := portRefs(both), []string{"PCIe 2/Port 2", "PCIe 9/Port 2"}; !slices.Equal(got, want) {
		t.Errorf("FindPorts(server, \"Port 2\") = %q, want %q", got, want)
	}
	if typo != nil {
		t.Errorf("FindPorts(server, \"1/11\") = %q, want none: 1/1/1 is another name", portRefs(typo))
	}
	if noOwner != nil {
		t.Errorf("FindPorts on a UUID the inventory does not have = %q, want none", portRefs(noOwner))
	}
}
