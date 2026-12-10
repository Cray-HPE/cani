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
