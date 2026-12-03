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
package transform

import (
	"github.com/Cray-HPE/cani/pkg/devicetypes"
	nautobotapi "github.com/Cray-HPE/cani/pkg/nautobot"
	"github.com/google/uuid"
)

// ApplyDevicePlatforms gives each device the name of the platform it records
// in Nautobot, so a re-export sends the same platform back. deviceMap maps
// Nautobot device UUIDs to CANI device UUIDs. A reference to a platform the
// fetch did not return is left unset rather than named by its URL. Returns
// the number of devices given a platform.
func ApplyDevicePlatforms(
	devices map[uuid.UUID]*devicetypes.CaniDeviceType,
	deviceMap map[uuid.UUID]uuid.UUID,
	raw []nautobotapi.Device,
	platforms []nautobotapi.Platform,
) int {
	names := platformNames(platforms)
	set := 0
	for _, dev := range raw {
		device := devices[deviceMap[directUUID(dev.Id)]]
		name := names[devicePlatformID(dev)]
		if device != nil && name != "" {
			device.Platform = name
			set++
		}
	}
	return set
}

// platformNames maps each platform's UUID to its name.
func platformNames(platforms []nautobotapi.Platform) map[uuid.UUID]string {
	names := make(map[uuid.UUID]string, len(platforms))
	for _, platform := range platforms {
		if id := directUUID(platform.Id); id != uuid.Nil {
			names[id] = platform.Name
		}
	}
	return names
}

// devicePlatformID returns the platform a Nautobot device records, uuid.Nil
// for none.
func devicePlatformID(dev nautobotapi.Device) uuid.UUID {
	if dev.Platform == nil {
		return uuid.Nil
	}
	return refID(dev.Platform)
}
