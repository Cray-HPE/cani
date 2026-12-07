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
package update

import (
	"strings"
	"testing"

	"github.com/Cray-HPE/cani/internal/cli"
	"github.com/Cray-HPE/cani/internal/testutil/cmdtest"
	"github.com/Cray-HPE/cani/pkg/devicetypes"
)

// labelledInventory returns an inventory whose catalog registers the roles
// ComputeNode and ManagementSwitch for devices and the status Burn-in, and
// that holds rack-01 and, in it, the device cn-01 with the role ComputeNode
// and the status Active.
func labelledInventory() *devicetypes.Inventory {
	inventory, rackID := cmdtest.InventoryWithRack("rack-01")
	inventory.Metadata = &devicetypes.InventoryMetadata{
		Roles: []devicetypes.MetadataEntry{
			{Name: "ComputeNode", ContentTypes: []string{devicetypes.ContentTypeDevice}},
			{Name: "ManagementSwitch", ContentTypes: []string{devicetypes.ContentTypeDevice}},
		},
		Statuses: []devicetypes.MetadataEntry{{Name: "Burn-in"}},
	}
	device := inventory.Devices[cmdtest.AddDevice(inventory, rackID, "cn-01", 10)]
	device.Role, device.Status = "ComputeNode", "Active"
	for _, rack := range inventory.Racks {
		rack.Status = "Active"
	}
	return inventory
}

// TestUpdateChecksTheRoleAndStatusItGives verifies `update` checks a role
// and a status as `add` does, whether --role, --status or --set gives them,
// for a device and for a rack.
//
// Why it matters: `add --status` refused a misspelt status, but `update`
// stored whatever was typed for a device, a module and a cable, and
// accepted only builtin statuses for a rack. No role was checked at all.
// The Nautobot export then created the misspelt names.
// Inputs: the catalog and objects of labelledInventory; one update each.
// Outputs: a misspelt status and a role the catalog rules out are refused
// and nothing is saved; a status in another case is stored under its
// canonical name; a registered role and a registered custom status are
// stored; a rack role nothing registers is accepted.
// Data choice: each refusal is given once by its flag and once by --set,
// the path that had no check for any noun.
func TestUpdateChecksTheRoleAndStatusItGives(t *testing.T) {
	// Arrange.
	misspeltRole := `role "ComptueNode" is not registered for dcim.device (did you mean ComputeNode?)`
	tests := []struct {
		name       string
		command    func() *cli.Command
		target     string
		flags      map[string][]string
		wantError  string
		wantRole   string
		wantStatus string
	}{
		{name: "device status in another case", command: newDeviceCommand, target: "cn-01",
			flags: map[string][]string{"status": {"planned"}}, wantRole: "ComputeNode", wantStatus: "Planned"},
		{name: "device custom status", command: newDeviceCommand, target: "cn-01",
			flags: map[string][]string{"status": {"Burn-in"}}, wantRole: "ComputeNode", wantStatus: "Burn-in"},
		{name: "device registered role", command: newDeviceCommand, target: "cn-01",
			flags: map[string][]string{"role": {"ManagementSwitch"}}, wantRole: "ManagementSwitch", wantStatus: "Active"},
		{name: "device misspelt status", command: newDeviceCommand, target: "cn-01",
			flags: map[string][]string{"status": {"Actve"}}, wantError: `invalid status "Actve"`},
		{name: "device misspelt status by --set", command: newDeviceCommand, target: "cn-01",
			flags: map[string][]string{"set": {"status=Actve"}}, wantError: `invalid status "Actve"`},
		{name: "device role the catalog rules out", command: newDeviceCommand, target: "cn-01",
			flags: map[string][]string{"role": {"ComptueNode"}}, wantError: misspeltRole},
		{name: "device role the catalog rules out by --set", command: newDeviceCommand, target: "cn-01",
			flags: map[string][]string{"set": {"role=ComptueNode"}}, wantError: misspeltRole},
		{name: "rack custom status", command: newRackUpdateCommand, target: "rack-01",
			flags: map[string][]string{"status": {"Burn-in"}}, wantStatus: "Burn-in"},
		{name: "rack misspelt status by --set", command: newRackUpdateCommand, target: "rack-01",
			flags: map[string][]string{"set": {"status=Actve"}}, wantError: `invalid status "Actve"`},
		{name: "rack role nothing registers", command: newRackUpdateCommand, target: "rack-01",
			flags: map[string][]string{"role": {"Storge"}}, wantRole: "Storge", wantStatus: "Active"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			harness := cmdtest.New(t, NewCommand(), tt.command(), labelledInventory())

			// Act.
			err := harness.Run(t, tt.flags, tt.target)

			// Assert.
			if tt.wantError != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantError) || harness.Store.Saves != 0 {
					t.Fatalf("error = %v, saves = %d; want %q and no save", err, harness.Store.Saves, tt.wantError)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			role, status := storedLabels(harness.Inventory(), tt.target)
			if role != tt.wantRole || status != tt.wantStatus {
				t.Errorf("%s has role %q and status %q, want %q and %q", tt.target, role, status, tt.wantRole, tt.wantStatus)
			}
		})
	}
}

// storedLabels returns the role and status of the device or rack of the
// name.
func storedLabels(inventory *devicetypes.Inventory, name string) (role, status string) {
	for _, device := range inventory.Devices {
		if device.Name == name {
			return device.Role, device.Status
		}
	}
	for _, rack := range inventory.Racks {
		if rack.Name == name {
			return rack.Role, rack.Status
		}
	}
	return "", ""
}
