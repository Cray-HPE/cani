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
	"github.com/Cray-HPE/cani/pkg/devicetypes"
	nautobotapi "github.com/Cray-HPE/cani/pkg/nautobot"
	"github.com/google/uuid"
)

// platformPlan is what a write of one device does with its platform,
// decided without writing to Nautobot. A plan with no name sends nothing. A
// plan with a skip names a platform the write cannot send, and why. Any
// other plan sends item, the platform Nautobot holds by that name, or
// creates the platform when item is nil.
type platformPlan struct {
	platformChoice
	item *CachedItem
	skip error
}

// sends reports whether a write following the plan sends a platform.
func (p platformPlan) sends() bool {
	return p.name != "" && p.skip == nil
}

// diffs lists the platform change a --merge PATCH following the plan writes
// onto the device Nautobot holds.
func (p platformPlan) diffs(remote *nautobotapi.Device, cache *LookupCache) []FieldDiff {
	if !p.sends() {
		return nil
	}
	return []FieldDiff{{Field: "platform", LocalVal: p.name, RemoteVal: cache.PlatformName(remotePlatformID(remote))}}
}

// planPlatform plans the write of the chosen platform for a device of
// deviceType onto a device on the platform remoteID, uuid.Nil for none and
// for a create. A manufacturer default only fills a device without a
// platform, so one set in Nautobot by hand is kept, while the device's own
// platform replaces it; a platform the device already has is not sent again.
// The platform is skipped when its lookup fails, when Nautobot lacks it and
// create_platforms is off, and when Nautobot limits it to another
// manufacturer's device types, as Device.clean() would refuse the whole
// device write.
func (c *LookupCache) planPlatform(choice platformChoice, remoteID, deviceType uuid.UUID) platformPlan {
	if choice.name == "" || (choice.isDefault && remoteID != uuid.Nil) {
		return platformPlan{}
	}
	platform, err := c.findPlatform(choice.name)
	switch {
	case err != nil:
		return platformPlan{platformChoice: choice, skip: err}
	case platform == nil && !c.createPlatforms:
		return platformPlan{platformChoice: choice, skip: errPlatformNotCreated(choice.name)}
	case platform == nil:
		return platformPlan{platformChoice: choice}
	case remoteID != uuid.Nil && platform.ID == remoteID:
		return platformPlan{}
	}
	return platformPlan{platformChoice: choice, item: platform, skip: c.PlatformFits(platform.ID, deviceType)}
}

// platformPlan plans the platform of a --merge PATCH of the device onto the
// one Nautobot holds.
func (m *DeviceMapper) platformPlan(device *devicetypes.CaniDeviceType, remote *nautobotapi.Device) platformPlan {
	choice := choosePlatform(device, m.platformDefaults())
	// A device without a platform resolves no device type.
	if choice.name == "" {
		return platformPlan{}
	}
	return m.cache.planPlatform(choice, remotePlatformID(remote), m.patchedDeviceType(device, remote))
}

// patchedDeviceType returns the device type a --merge PATCH leaves the
// device on: the one MapToPatchRequest sends for a device with a slug, else
// the one Nautobot holds.
func (m *DeviceMapper) patchedDeviceType(device *devicetypes.CaniDeviceType, remote *nautobotapi.Device) uuid.UUID {
	if device.Slug != "" {
		if deviceType, err := m.resolveDeviceType(device); err == nil {
			return deviceType.ID
		}
	}
	if remote != nil {
		return refID(remote.DeviceType.Id)
	}
	return uuid.Nil
}

// compareForMerge compares a device with the one Nautobot holds for a
// --merge, planning its platform once. A platform the PATCH cannot send is
// noted here, as the comparison notes custom fields, so every run notes it
// whether or not another field leads to a PATCH. The comparison lists no
// change for it, so it never PATCHes a device on its own.
func (e *Exporter) compareForMerge(device *devicetypes.CaniDeviceType, remote *nautobotapi.Device, mapper *DeviceMapper, result *LoadResult) []FieldDiff {
	plan := mapper.platformPlan(device, remote)
	if plan.skip != nil {
		notePlatformSkip(device, plan.name, plan.skip, result)
	}
	return compareDeviceFieldsWith(device, remote, mapper, plan)
}
