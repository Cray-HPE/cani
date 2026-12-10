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

// platformTestSwitchSlug is a library switch whose device type declares a
// platform, so a device added from it has one without --platform.
const platformTestSwitchSlug = "hpe-aruba-8325-32c"

func TestAddDeviceTakesItsTypesPlatformUnlessGivenOne(t *testing.T) {
	// Arrange.
	inventory, _ := cmdtest.InventoryWithRack("rack-01")

	// Act.
	typed := cmdtest.New(t, NewCommand(), newDeviceCommand(), inventory)
	if err := typed.Run(t, map[string][]string{
		"rack": {"rack-01"}, "position": {"10"}, "name": {"sw-01"},
	}, platformTestSwitchSlug); err != nil {
		t.Fatalf("add device: unexpected error: %v", err)
	}
	given := cmdtest.New(t, NewCommand(), newDeviceCommand(), typed.Inventory())
	if err := given.Run(t, map[string][]string{
		"rack": {"rack-01"}, "position": {"12"}, "name": {"sw-02"}, flagPlatform: {"Custom OS"},
	}, platformTestSwitchSlug); err != nil {
		t.Fatalf("add device --platform: unexpected error: %v", err)
	}
	placed := cmdtest.New(t, NewCommand(), newDeviceCommand(), given.Inventory())
	if err := placed.Run(t, map[string][]string{
		"rack": {"%{FILL}"}, flagPlatform: {"Junos OS"},
	}, platformTestSwitchSlug); err != nil {
		t.Fatalf("add device --rack %%{FILL} --platform: unexpected error: %v", err)
	}

	// Assert.
	final := placed.Inventory()
	if got := deviceNamed(t, final, "sw-01").Platform; got != "AOS-CX" {
		t.Errorf("platform from the device type = %q, want AOS-CX", got)
	}
	if got := deviceNamed(t, final, "sw-02").Platform; got != "Custom OS" {
		t.Errorf("platform from --platform = %q, want Custom OS", got)
	}
	counts := map[string]int{}
	for _, device := range final.Devices {
		counts[device.Platform]++
	}
	if counts["Junos OS"] != 1 {
		t.Errorf("devices on Junos OS after a %%{FILL} add = %d, want 1 (platforms %v)", counts["Junos OS"], counts)
	}
}

func TestAddBySlugStampsPlatformAndRefusesItForACable(t *testing.T) {
	// Arrange.
	inventory, _ := cmdtest.InventoryWithRack("rack-01")
	harness := cmdtest.New(t, NewCommand(), newDeviceCommand(), inventory)

	// Act.
	deviceErr := harness.Execute(t, "add", cmdtest.DeviceSlug, "--name", "cn-01", "--platform", "Custom OS")
	savesAfterDevice := harness.Store.Saves
	cableErr := harness.Execute(t, "add", roleTestCableSlug, "--platform", "Custom OS")

	// Assert.
	if deviceErr != nil {
		t.Fatalf("add <device slug> --platform: unexpected error: %v", deviceErr)
	}
	if got := deviceNamed(t, harness.Inventory(), "cn-01").Platform; got != "Custom OS" {
		t.Errorf("device platform = %q, want Custom OS", got)
	}
	if cableErr == nil || !strings.Contains(cableErr.Error(), "--platform does not apply to a cable") {
		t.Errorf("add <cable slug> --platform error = %v, want a refusal naming --platform", cableErr)
	}
	if harness.Store.Saves != savesAfterDevice || len(harness.Inventory().Cables) != 0 {
		t.Errorf("after the refused cable: saves = %d (was %d), cables = %d; want nothing written",
			harness.Store.Saves, savesAfterDevice, len(harness.Inventory().Cables))
	}
}
