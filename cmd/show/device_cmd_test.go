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

package show

import (
	"testing"

	"github.com/Cray-HPE/cani/internal/testutil/cmdtest"
)

func TestShowDeviceIsReadOnly(t *testing.T) {
	inventory, rackID := cmdtest.InventoryWithRack("rack-01")
	cmdtest.AddDevice(inventory, rackID, "cn-01", 10)
	harness := cmdtest.New(t, NewCommand(), newDeviceShowCommand(), inventory)

	if err := harness.Run(t, map[string][]string{"format": {"json"}}); err != nil {
		t.Fatalf("show device: unexpected error: %v", err)
	}

	if harness.Store.Loads == 0 {
		t.Error("Loads = 0, want at least 1")
	}
	if harness.Store.Saves != 0 {
		t.Errorf("Saves = %d, want 0 (show must never write)", harness.Store.Saves)
	}
}

func TestShowDeviceRejectsUnknownName(t *testing.T) {
	inventory, rackID := cmdtest.InventoryWithRack("rack-01")
	cmdtest.AddDevice(inventory, rackID, "cn-01", 10)
	harness := cmdtest.New(t, NewCommand(), newDeviceShowCommand(), inventory)

	err := harness.Run(t, map[string][]string{"format": {"json"}}, "does-not-exist")
	if err == nil {
		t.Fatal("expected an error for an unknown device, got nil")
	}
	if harness.Store.Saves != 0 {
		t.Errorf("Saves = %d, want 0 (show must never write)", harness.Store.Saves)
	}
}

func TestShowDeviceRendersEveryFormatReadOnly(t *testing.T) {
	for _, format := range []string{"table", "tree", "json"} {
		t.Run(format, func(t *testing.T) {
			inventory, rackID := cmdtest.InventoryWithRack("rack-01")
			cmdtest.AddDevice(inventory, rackID, "cn-01", 10)
			harness := cmdtest.New(t, NewCommand(), newDeviceShowCommand(), inventory)

			if err := harness.Run(t, map[string][]string{"format": {format}}); err != nil {
				t.Fatalf("show device --format %s: unexpected error: %v", format, err)
			}
			if harness.Store.Saves != 0 {
				t.Errorf("Saves = %d, want 0 (show must never write)", harness.Store.Saves)
			}
			if got := len(harness.Inventory().Devices); got != 1 {
				t.Errorf("device count = %d, want 1 (rendering must not mutate)", got)
			}
		})
	}
}

func TestShowIsProviderAgnostic(t *testing.T) {
	cmdtest.RequireNoProviders(t)

	inventory, rackID := cmdtest.InventoryWithRack("rack-01")
	cmdtest.AddDevice(inventory, rackID, "cn-01", 10)
	harness := cmdtest.New(t, NewCommand(), newDeviceShowCommand(), inventory)

	if err := harness.Run(t, map[string][]string{"format": {"json"}}); err != nil {
		t.Fatalf("show device without providers: %v", err)
	}
	if harness.Store.Saves != 0 {
		t.Errorf("Saves = %d, want 0", harness.Store.Saves)
	}
}
