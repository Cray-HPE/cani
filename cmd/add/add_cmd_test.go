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
)

func TestAddDeviceQuantityFansOut(t *testing.T) {
	inventory, _ := cmdtest.InventoryWithRack("rack-01")
	harness := cmdtest.New(t, NewCommand(), newDeviceCommand(), inventory)

	err := harness.Run(t, map[string][]string{
		"rack":   {"rack-01"},
		"qty":    {"3"},
		"prefix": {"cn-"},
		"start":  {"1"},
	}, cmdtest.DeviceSlug)
	if err != nil {
		t.Fatalf("add device --qty 3: unexpected error: %v", err)
	}

	if harness.Store.Saves != 1 {
		t.Errorf("Saves = %d, want 1 (bulk add should persist once)", harness.Store.Saves)
	}

	names := map[string]bool{}
	ids := map[string]bool{}
	for id, device := range harness.Inventory().Devices {
		names[device.Name] = true
		ids[id.String()] = true
	}
	if len(ids) < 3 {
		t.Errorf("distinct device IDs = %d, want at least 3", len(ids))
	}
	for _, want := range []string{"cn-1", "cn-2", "cn-3"} {
		if !names[want] {
			t.Errorf("device %q missing; got names %v", want, names)
		}
	}
}

func TestAddDeviceDryRunDoesNotPersist(t *testing.T) {
	inventory, _ := cmdtest.InventoryWithRack("rack-01")
	before := len(inventory.Devices)
	harness := cmdtest.New(t, NewCommand(), newDeviceCommand(), inventory)

	err := harness.Run(t, map[string][]string{
		"rack":    {"%{FILL}"},
		"qty":     {"2"},
		"dry-run": {"true"},
	}, cmdtest.DeviceSlug)
	if err != nil {
		t.Fatalf("add device --dry-run: unexpected error: %v", err)
	}

	if harness.Store.Saves != 0 {
		t.Errorf("Saves = %d, want 0 (dry-run must not persist)", harness.Store.Saves)
	}
	if got := len(harness.Inventory().Devices); got != before {
		t.Errorf("device count = %d, want %d (unchanged)", got, before)
	}
}

func TestAddDeviceRejectsOccupiedPosition(t *testing.T) {
	inventory, rackID := cmdtest.InventoryWithRack("rack-01")
	cmdtest.AddDevice(inventory, rackID, "cn-01", 10)
	harness := cmdtest.New(t, NewCommand(), newDeviceCommand(), inventory)

	err := harness.Run(t, map[string][]string{
		"rack":     {"rack-01"},
		"position": {"10"},
		"face":     {"front"},
		"name":     {"cn-02"},
	}, cmdtest.DeviceSlug)
	if err == nil {
		t.Fatal("expected an error placing a device into an occupied slot, got nil")
	}
	if harness.Store.Saves != 0 {
		t.Errorf("Saves = %d, want 0 (nothing should persist on failure)", harness.Store.Saves)
	}
}

func TestAddRackAddsRackFromSlug(t *testing.T) {
	harness := cmdtest.New(t, NewCommand(), newRackAddCommand(), nil)

	err := harness.Run(t, map[string][]string{"name": {"rack-99"}}, "hpe-42u-800mmx1200mm-g2-enterprise-shock-rack")
	if err != nil {
		t.Fatalf("add rack: unexpected error: %v", err)
	}

	if harness.Store.Saves != 1 {
		t.Errorf("Saves = %d, want 1", harness.Store.Saves)
	}

	var found bool
	for _, rack := range harness.Inventory().Racks {
		if rack.Name != "rack-99" {
			continue
		}
		found = true
		if rack.UHeight != 42 {
			t.Errorf("UHeight = %d, want 42 (should come from the device-type library)", rack.UHeight)
		}
	}
	if !found {
		t.Error("rack \"rack-99\" not found in inventory")
	}
}

func TestAddIsProviderAgnostic(t *testing.T) {
	cmdtest.RequireNoProviders(t)

	inventory, _ := cmdtest.InventoryWithRack("rack-01")
	harness := cmdtest.New(t, NewCommand(), newDeviceCommand(), inventory)

	err := harness.Run(t, map[string][]string{
		"rack": {"rack-01"},
		"name": {"cn-01"},
	}, cmdtest.DeviceSlug)
	if err != nil {
		t.Fatalf("add device without providers: %v", err)
	}
	if len(harness.Inventory().Devices) == 0 {
		t.Error("no device was added")
	}
}

func TestAddRejectsExtraPositionalArgs(t *testing.T) {
	// Arrange.
	cmd := NewCommand()

	// Act.
	err := cmd.Args(cmd, []string{"some-slug", "Active"})
	single := cmd.Args(cmd, []string{"some-slug"})

	// Assert.
	if err == nil {
		t.Fatal("expected an error for two positional arguments, got nil")
	}
	if !strings.Contains(err.Error(), `unexpected argument(s) ["Active"]; add takes a single slug or part number`) {
		t.Errorf("error = %q, want the stray token quoted", err)
	}
	if single != nil {
		t.Errorf("one argument: unexpected error: %v", single)
	}
}
