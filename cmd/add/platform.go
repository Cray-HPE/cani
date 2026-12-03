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
	"fmt"

	"github.com/Cray-HPE/cani/internal/cli"
	"github.com/Cray-HPE/cani/pkg/devicetypes"
)

// flagPlatform sets the platform a device records: the operating system it
// runs, which a consumer such as Nautobot selects a driver by.
const flagPlatform = "platform"

// platformFlagHelp describes --platform on the forms that add a device.
const platformFlagHelp = "Platform, the operating system the device runs (e.g. AOS-CX, Cumulus Linux, Junos OS); default: the device type's"

// devicePlatform is the platform an add stamps on each device it creates,
// read once from --platform. Empty keeps the platform the device type
// declares.
type devicePlatform string

// platformFromFlags reads --platform.
func platformFromFlags(cmd *cli.Command) devicePlatform {
	value, _ := cmd.Flags().GetString(flagPlatform)
	return devicePlatform(value)
}

// apply sets the platform that was given in place of the device type's.
func (p devicePlatform) apply(device *devicetypes.CaniDeviceType) {
	if p != "" {
		device.Platform = string(p)
	}
}

// refusePlatform refuses --platform when the bare form resolves to anything
// but a device: only a device records a platform, and a value typed for a
// rack, module or cable would otherwise vanish without a word.
func refusePlatform(cmd *cli.Command, category devicetypes.Category) error {
	if category == devicetypes.CategoryDevice || platformFromFlags(cmd) == "" {
		return nil
	}
	return fmt.Errorf("--%s does not apply to a %s", flagPlatform, category)
}
