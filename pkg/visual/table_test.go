/*
 *
 *  MIT License
 *
 *  (C) Copyright 2024-2026 Hewlett Packard Enterprise Development LP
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
package visual

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/Cray-HPE/cani/pkg/devicetypes"
	"github.com/google/uuid"
)

func captureStdout(t *testing.T, run func()) string {
	t.Helper()

	oldStdout := os.Stdout
	readPipe, writePipe, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe returned error: %v", err)
	}

	os.Stdout = writePipe
	run()
	if err := writePipe.Close(); err != nil {
		os.Stdout = oldStdout
		t.Fatalf("closing stdout pipe returned error: %v", err)
	}
	os.Stdout = oldStdout

	var output bytes.Buffer
	if _, err := io.Copy(&output, readPipe); err != nil {
		t.Fatalf("reading captured stdout returned error: %v", err)
	}
	if err := readPipe.Close(); err != nil {
		t.Fatalf("closing stdout reader returned error: %v", err)
	}

	return output.String()
}

func tableRow(values []string, widths []int) string {
	parts := make([]string, 0, len(values))
	for i, value := range values {
		parts = append(parts, rightPadVisible(value, widths[i]))
	}
	return strings.Join(parts, "  ")
}

func TestPrintDeviceTableWithRoles(t *testing.T) {
	inventory := sampleRackInventory()
	devices := []*devicetypes.CaniDeviceType{
		inventory.Devices[sampleNodeAID],
		inventory.Devices[sampleSwitchID],
	}

	output := captureStdout(t, func() {
		PrintDeviceTable(devices, inventory, TreeFilter{Roles: true})
	})

	widths := []int{30, 15, 30, 10, 20, 6, 14}
	want := strings.Join([]string{
		tableRow([]string{"NAME", "TYPE", "MODEL", "STATUS", "RACK", "U-POS", "ROLE"}, widths),
		tableRow([]string{strings.Repeat("-", 30), strings.Repeat("-", 15), strings.Repeat("-", 30), strings.Repeat("-", 10), strings.Repeat("-", 20), strings.Repeat("-", 6), strings.Repeat("-", 14)}, widths),
		tableRow([]string{"Node-A", "node", "HPE DL360", "Active", "Rack-006U", "1", "compute"}, widths),
		tableRow([]string{"Leaf-1", "switch", "Aruba 8325", "Active", "Rack-006U", "6", "leaf"}, widths),
		"",
		"Total: 2 device(s)",
		"",
	}, "\n")
	assertExactOutput(t, output, want)
}

func TestRoleDisplayReadsTheRoleFieldOnly(t *testing.T) {
	// Arrange.
	inventory := devicetypes.NewInventory()
	device := &devicetypes.CaniDeviceType{ID: uuid.New(), Name: "nid000001", ObjectMeta: devicetypes.ObjectMeta{
		ProviderMetadata: map[string]any{"csm": map[string]any{"role": "Compute"}},
	}}
	filter := TreeFilter{Roles: true, NoColor: true}
	render := func() (string, string) {
		table := captureStdout(t, func() { PrintDeviceTable([]*devicetypes.CaniDeviceType{device}, inventory, filter) })
		return table, deviceBaseNode(device, filter).Detail
	}

	// Act.
	tableBefore, treeBefore := render()
	device.Role = "Storage"
	tableAfter, treeAfter := render()

	// Assert.
	if strings.Contains(tableBefore, "Compute") || strings.Contains(treeBefore, "role:") {
		t.Errorf("with no role field: table = %q, tree = %q; want no role shown", tableBefore, treeBefore)
	}
	if !strings.Contains(tableAfter, "Storage") || !strings.Contains(treeAfter, "role:Storage") {
		t.Errorf("with role Storage: table = %q, tree = %q; want Storage in both", tableAfter, treeAfter)
	}
}

func TestPrintCableTableResolvesTerminations(t *testing.T) {
	inventory := sampleRackInventory()
	cables := []*devicetypes.CaniCableType{inventory.Cables[sampleCableID]}

	output := captureStdout(t, func() {
		PrintCableTable(cables, inventory)
	})

	widths := []int{25, 15, 10, 25, 25}
	want := strings.Join([]string{
		tableRow([]string{"LABEL", "TYPE", "STATUS", "A TERMINATION", "B TERMINATION"}, widths),
		tableRow([]string{strings.Repeat("-", 25), strings.Repeat("-", 15), strings.Repeat("-", 10), strings.Repeat("-", 25), strings.Repeat("-", 25)}, widths),
		tableRow([]string{"node-a-to-leaf", "cat6", "Connected", "Node-A:eth0", "Leaf-1:1/1/1"}, widths),
		"",
		"Total: 1 cable(s)",
		"",
	}, "\n")
	assertExactOutput(t, output, want)
}

func TestPrintVRFTableAlignsWithItsHeader(t *testing.T) {
	// Arrange.
	vrf := &devicetypes.CaniVRF{Name: "blue", Namespace: "tenant-a", RD: "65000:1", Description: "Tenant VRF"}

	// Act.
	output := captureStdout(t, func() {
		PrintVRFTable([]*devicetypes.CaniVRF{vrf}, devicetypes.NewInventory())
	})

	// Assert.
	widths := []int{ColName, ColNamespace, ColRole, ColCount, ColDNS}
	want := strings.Join([]string{
		tableRow([]string{"NAME", "NAMESPACE", "RD", "DEVICES", "DESCRIPTION"}, widths),
		tableRow([]string{strings.Repeat("-", ColName), strings.Repeat("-", ColNamespace), strings.Repeat("-", ColRole), strings.Repeat("-", ColCount), strings.Repeat("-", ColDNS)}, widths),
		tableRow([]string{"blue", "tenant-a", "65000:1", "0", "Tenant VRF"}, widths),
		"",
		"Total: 1 VRF(s)",
		"",
	}, "\n")
	assertExactOutput(t, output, want)
}

func TestPrintIPAddressTableShowsTheParentNamespace(t *testing.T) {
	// Arrange.
	inventory := devicetypes.NewInventory()
	parent := uuid.New()
	inventory.Prefixes[parent] = &devicetypes.CaniPrefix{ID: parent, Prefix: "10.0.0.0/24", Namespace: "tenant-a"}
	address := &devicetypes.CaniIPAddress{Address: "10.0.0.5/24", Parent: parent}
	address.Status = "active"

	// Act.
	output := captureStdout(t, func() {
		PrintIPAddressTable([]*devicetypes.CaniIPAddress{address}, inventory)
	})

	// Assert.
	widths := []int{ColAddress, ColNamespace, ColStatus, ColRole, ColDNS, ColPrefix}
	want := strings.Join([]string{
		tableRow([]string{"ADDRESS", "NAMESPACE", "STATUS", "ROLE", "DNS NAME", "PREFIX"}, widths),
		tableRow([]string{strings.Repeat("-", ColAddress), strings.Repeat("-", ColNamespace), strings.Repeat("-", ColStatus), strings.Repeat("-", ColRole), strings.Repeat("-", ColDNS), strings.Repeat("-", ColPrefix)}, widths),
		tableRow([]string{"10.0.0.5/24", "tenant-a", "active", "", "", "10.0.0.0/24"}, widths),
		"",
		"Total: 1 IP address(es)",
		"",
	}, "\n")
	assertExactOutput(t, output, want)
}

func TestPrintInterfaceTableMarksCabledInterfaces(t *testing.T) {
	// Arrange.
	inventory := sampleRackInventory()
	uncabled := &devicetypes.CaniInterface{
		ID:            uuid.New(),
		Name:          "eth1",
		InterfaceType: devicetypes.InterfacesElemTypeA1000BaseT,
		DeviceID:      sampleNodeAID,
	}
	interfaces := []*devicetypes.CaniInterface{
		inventory.Interfaces[sampleSwitchIfaceID],
		inventory.Interfaces[sampleNodeAIfaceID],
		uncabled,
	}

	// Act.
	output := captureStdout(t, func() {
		PrintInterfaceTable(interfaces, inventory)
	})

	// Assert.
	widths := []int{ColName, ColType, ColRole, ColDevice, ColLabel, ColMac, ColConnected}
	rule := func(width int) string { return strings.Repeat("-", width) }
	want := strings.Join([]string{
		tableRow([]string{"NAME", "TYPE", "ROLE", "DEVICE", "LABEL", "MAC", "CONNECTED"}, widths),
		tableRow([]string{rule(ColName), rule(ColType), rule(ColRole), rule(ColDevice), rule(ColLabel), rule(ColMac), rule(ColConnected)}, widths),
		tableRow([]string{"1/1/1", "1000base-t", "", "Leaf-1", "", "-", "yes"}, widths),
		tableRow([]string{"eth0", "1000base-t", "", "Node-A", "", "-", "yes"}, widths),
		tableRow([]string{"eth1", "1000base-t", "", "Node-A", "", "-", "-"}, widths),
		"",
		"Total: 3 interface(s)",
		"",
	}, "\n")
	assertExactOutput(t, output, want)
}

func TestCountConnectedInterfacesFollowsTheCables(t *testing.T) {
	// Arrange.
	inventory := sampleRackInventory()

	// Act.
	cabled := countConnectedInterfaces(inventory, inventory.Devices[sampleNodeAID])
	bare := countConnectedInterfaces(inventory, inventory.Devices[sampleNodeBID])
	missing := countConnectedInterfaces(inventory, nil)

	// Assert.
	if cabled != 1 || bare != 0 || missing != 0 {
		t.Errorf("connected interfaces = %d for Node-A, %d for Node-B, %d for no device; want 1, 0, 0", cabled, bare, missing)
	}
}
