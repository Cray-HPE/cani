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

package add

import (
	"strings"
	"testing"

	"github.com/Cray-HPE/cani/internal/testutil/cmdtest"
	"github.com/Cray-HPE/cani/pkg/devicetypes"
)

func TestAddDevicePlacesDeviceInRack(t *testing.T) {
	inventory, rackID := cmdtest.InventoryWithRack("rack-01")
	harness := cmdtest.New(t, NewCommand(), newDeviceCommand(), inventory)

	err := harness.Run(t, map[string][]string{
		"rack":     {"rack-01"},
		"position": {"10"},
		"face":     {"front"},
		"name":     {"cn-01"},
	}, cmdtest.DeviceSlug)
	if err != nil {
		t.Fatalf("add device: unexpected error: %v", err)
	}

	if harness.Store.Saves != 1 {
		t.Errorf("Saves = %d, want 1", harness.Store.Saves)
	}

	devices := harness.Inventory().Devices
	if len(devices) == 0 {
		t.Fatal("no devices were added to the inventory")
	}

	var found bool
	for _, device := range devices {
		if device.Name != "cn-01" {
			continue
		}
		found = true
		if device.Parent != rackID {
			t.Errorf("Parent = %s, want %s", device.Parent, rackID)
		}
		if device.RackPosition != 10 {
			t.Errorf("RackPosition = %d, want 10", device.RackPosition)
		}
	}
	if !found {
		t.Errorf("device %q not found among %d devices", "cn-01", len(devices))
	}
}

func TestAddDeviceRejectsUnknownSlug(t *testing.T) {
	inventory, _ := cmdtest.InventoryWithRack("rack-01")
	harness := cmdtest.New(t, NewCommand(), newDeviceCommand(), inventory)

	err := harness.Run(t, map[string][]string{"rack": {"rack-01"}}, "not-a-real-slug")
	if err == nil {
		t.Fatal("expected an error for an unknown slug, got nil")
	}
	if harness.Store.Saves != 0 {
		t.Errorf("Saves = %d, want 0 (nothing should persist on failure)", harness.Store.Saves)
	}
}

func TestAddDeviceRejectsCustomFieldMissingItsValue(t *testing.T) {
	// Arrange.
	inventory, _ := cmdtest.InventoryWithRack("rack-01")
	harness := cmdtest.New(t, NewCommand(), newDeviceCommand(), inventory)

	// Act.
	err := harness.Execute(t, "add", "device", cmdtest.DeviceSlug,
		"--rack", "rack-01", "--position", "10",
		"--custom-field", "site_code=dc1", "--custom-field", "--status", "Active")

	// Assert.
	if err == nil {
		t.Fatal("expected a parse error, got nil")
	}
	if !strings.Contains(err.Error(), "flag needs an argument: --custom-field") {
		t.Errorf("error = %q, want the missing-argument error for --custom-field", err)
	}
	if harness.Store.Saves != 0 {
		t.Errorf("Saves = %d, want 0", harness.Store.Saves)
	}
	if n := len(harness.Inventory().Devices); n != 0 {
		t.Errorf("devices = %d, want 0", n)
	}
}

func TestAddDeviceRejectsMalformedCustomField(t *testing.T) {
	// Arrange.
	inventory, _ := cmdtest.InventoryWithRack("rack-01")
	harness := cmdtest.New(t, NewCommand(), newDeviceCommand(), inventory)

	// Act.
	err := harness.Execute(t, "add", "device", cmdtest.DeviceSlug,
		"--rack", "rack-01", "--position", "10", "--custom-field", "bogus")

	// Assert.
	if err == nil {
		t.Fatal("expected a parse error, got nil")
	}
	if !strings.Contains(err.Error(), `invalid argument "bogus" for --custom-field: expected key=value`) {
		t.Errorf("error = %q, want the value and flag named", err)
	}
	if harness.Store.Saves != 0 {
		t.Errorf("Saves = %d, want 0", harness.Store.Saves)
	}
}

func TestAddDeviceAppliesCustomFieldAndStatus(t *testing.T) {
	// Arrange.
	inventory, _ := cmdtest.InventoryWithRack("rack-01")
	cmdtest.DefineCustomField(inventory, "site_code", "text", devicetypes.ContentTypeDevice)
	harness := cmdtest.New(t, NewCommand(), newDeviceCommand(), inventory)

	// Act.
	err := harness.Execute(t, "add", "device", cmdtest.DeviceSlug,
		"--rack", "rack-01", "--position", "10", "--name", "cn-01",
		"--custom-field", "site_code=dc1=east", "--status", "Active")

	// Assert.
	if err != nil {
		t.Fatalf("add device: unexpected error: %v", err)
	}
	if harness.Store.Saves != 1 {
		t.Errorf("Saves = %d, want 1", harness.Store.Saves)
	}
	devices := harness.Inventory().Devices
	if len(devices) != 1 {
		t.Fatalf("devices = %d, want 1", len(devices))
	}
	for _, device := range devices {
		if device.Status != "Active" {
			t.Errorf("Status = %q, want %q", device.Status, "Active")
		}
		if got := device.CustomFields["site_code"]; got != "dc1=east" {
			t.Errorf("custom field site_code = %v, want dc1=east", got)
		}
	}
}

func TestAddDeviceRejectsExtraPositionalArgs(t *testing.T) {
	// Arrange.
	inventory, _ := cmdtest.InventoryWithRack("rack-01")
	harness := cmdtest.New(t, NewCommand(), newDeviceCommand(), inventory)

	// Act.
	err := harness.Execute(t, "add", "device", cmdtest.DeviceSlug, "Active",
		"--rack", "rack-01", "--position", "10")

	// Assert.
	if err == nil {
		t.Fatal("expected an error for a stray positional argument, got nil")
	}
	if !strings.Contains(err.Error(), `unexpected argument(s) ["Active"]; add device takes a single slug or part number`) {
		t.Errorf("error = %q, want the stray token quoted", err)
	}
	if harness.Store.Saves != 0 {
		t.Errorf("Saves = %d, want 0", harness.Store.Saves)
	}
}
