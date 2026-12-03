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
package export

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/Cray-HPE/cani/pkg/devicetypes"
	nautobotapi "github.com/Cray-HPE/cani/pkg/nautobot"
	"github.com/google/uuid"
)

// subdeviceRoleParent marks a device type that holds other devices in bays.
const subdeviceRoleParent = "parent"

// PlatformDefaults maps a manufacturer name, folded by foldManufacturer, to
// the platform the export sends for a device of that manufacturer that
// records none of its own.
type PlatformDefaults map[string]string

// NewPlatformDefaults folds the manufacturer names of a configured map so a
// lookup ignores case and surrounding spaces. Two names that fold to one are
// refused, since which platform applied would otherwise depend on map order;
// an entry that names no platform is dropped.
func NewPlatformDefaults(configured map[string]string) (PlatformDefaults, error) {
	defaults := make(PlatformDefaults, len(configured))
	named := make(map[string]string, len(configured))
	for _, manufacturer := range slices.Sorted(maps.Keys(configured)) {
		key := foldManufacturer(manufacturer)
		if earlier, ok := named[key]; ok {
			return nil, fmt.Errorf("default_platforms: %q and %q name the same manufacturer", earlier, manufacturer)
		}
		named[key] = manufacturer
		if platform := strings.TrimSpace(configured[manufacturer]); platform != "" && key != "" {
			defaults[key] = platform
		}
	}
	return defaults, nil
}

// forManufacturer returns the platform configured for a manufacturer, "" for
// none.
func (d PlatformDefaults) forManufacturer(manufacturer string) string {
	return d[foldManufacturer(manufacturer)]
}

func foldManufacturer(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

// platformDefaults returns the manufacturer defaults the mapper's options
// carry.
func (m *DeviceMapper) platformDefaults() PlatformDefaults {
	if m == nil || m.defaults == nil {
		return nil
	}
	return m.defaults.DefaultPlatforms
}

// platformChoice is the platform the export sends for a device; isDefault
// marks a manufacturer default rather than the device's own platform.
type platformChoice struct {
	name      string
	isDefault bool
}

// choosePlatform picks the platform the export sends for a device: the one
// the device records, otherwise its manufacturer's default when the device
// may take one. An empty name sends none.
func choosePlatform(device *devicetypes.CaniDeviceType, defaults PlatformDefaults) platformChoice {
	if device.Platform != "" {
		return platformChoice{name: device.Platform}
	}
	if !takesDefaultPlatform(device) {
		return platformChoice{}
	}
	name := defaults.forManufacturer(device.Manufacturer)
	return platformChoice{name: name, isDefault: name != ""}
}

// takesDefaultPlatform reports whether a device may take its manufacturer's
// default platform: a switch, or a device whose type is not classified at
// all, as no type from the netbox library is, that holds no devices in bays,
// since a chassis tray runs no operating system of its own.
func takesDefaultPlatform(device *devicetypes.CaniDeviceType) bool {
	if device.SubdeviceRole == subdeviceRoleParent {
		return false
	}
	return device.Type == "" || device.Type == devicetypes.TypeSwitch
}

// remotePlatformID returns the platform a Nautobot device records, uuid.Nil
// for none and for no device at all (a create).
func remotePlatformID(remote *nautobotapi.Device) uuid.UUID {
	if remote == nil || remote.Platform == nil || remote.Platform.Id == nil {
		return uuid.Nil
	}
	return refID(remote.Platform.Id)
}

// setDevicePlatform puts the platform planned for a device on a device
// create or --merge PATCH request, for a device of the given Nautobot device
// type; remote is the device Nautobot holds, nil for a create. A platform
// the plan skips is left off and the device is still written. A create notes
// the skip here; a PATCH does not, since compareForMerge noted it whether or
// not the PATCH followed. A platform the write fails to create is noted
// either way.
func (e *Exporter) setDevicePlatform(field any, deviceType uuid.UUID, device *devicetypes.CaniDeviceType, remote *nautobotapi.Device, result *LoadResult) {
	plan := e.Cache.planPlatform(choosePlatform(device, e.Options.DefaultPlatforms), remotePlatformID(remote), deviceType)
	if plan.skip != nil && remote == nil {
		notePlatformSkip(device, plan.name, plan.skip, result)
	}
	if !plan.sends() {
		return
	}
	if err := e.sendPlatform(field, plan, deviceType); err != nil {
		notePlatformSkip(device, plan.name, err, result)
		return
	}
	if plan.isDefault {
		result.PlatformsDefaulted++
		clog.Detail("device %s: default platform %s for manufacturer %s", device.Name, plan.name, device.Manufacturer)
	}
}

// sendPlatform puts the planned platform on the request: the one Nautobot
// holds, else the one created now, when Nautobot accepts it on the device
// type. A platform a dry run only planned has no ID to send.
func (e *Exporter) sendPlatform(field any, plan platformPlan, deviceType uuid.UUID) error {
	platform := plan.item
	if platform == nil {
		created, err := e.Cache.GetPlatform(plan.name)
		if err != nil {
			return err
		}
		platform = created
	}
	if platform.Planned {
		return nil
	}
	if err := e.Cache.PlatformFits(platform.ID, deviceType); err != nil {
		return err
	}
	return setRefID(field, platform.ID)
}

// notePlatformSkip warns that a device's platform is not sent and counts it
// with the objects not exported as authored.
func notePlatformSkip(device *devicetypes.CaniDeviceType, name string, err error, result *LoadResult) {
	result.PlatformsSkipped++
	clog.Warn("device %s: platform %q not sent: %v", device.Name, name, err)
}

// printPlatformSummary reports the devices sent their manufacturer's default
// platform and the platforms left off.
func printPlatformSummary(result *LoadResult) {
	if result.PlatformsDefaulted > 0 {
		clog.Info("Devices sent their manufacturer's default platform: %d", result.PlatformsDefaulted)
	}
	if result.PlatformsSkipped > 0 {
		clog.Warn("Device platforms not sent: %d", result.PlatformsSkipped)
	}
}
