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
	"errors"
	"fmt"
	"net/http"

	nautobotapi "github.com/Cray-HPE/cani/pkg/nautobot"
	"github.com/google/uuid"
)

// SetCreatePlatforms enables or disables auto-creation of platforms.
func (c *LookupCache) SetCreatePlatforms(create bool) {
	c.createPlatforms = create
}

// GetPlatform returns the Nautobot platform named exactly name. A platform
// Nautobot holds is reused, so a re-export never creates a second one. A
// missing platform is created only when create_platforms is set, without a
// manufacturer: Nautobot reads a platform's manufacturer as a limit on the
// device types that may use it, and one platform name serves devices of
// several manufacturers. A dry run plans the create instead.
func (c *LookupCache) GetPlatform(name string) (*CachedItem, error) {
	c.platformsMu.Lock()
	defer c.platformsMu.Unlock()
	item, err := c.cachedOrListedPlatform(name)
	if err == nil && item == nil {
		item, err = c.createPlatform(name)
	}
	if err != nil {
		return nil, err
	}
	c.platforms[name] = item
	return item, nil
}

// errPlatformLimited is the refusal of a platform Nautobot limits to the
// device types of another manufacturer.
var errPlatformLimited = errors.New("the platform is limited to another manufacturer's device types in Nautobot")

// PlatformFits returns nil when Nautobot accepts the platform on a device of
// the device type, and errPlatformLimited when the platform is limited to
// another manufacturer's device types, as Device.clean() would refuse the
// whole device write. A device type a dry run only planned has no
// manufacturer to read, so it is not checked.
func (c *LookupCache) PlatformFits(platformID, deviceTypeID uuid.UUID) error {
	c.platformsMu.Lock()
	defer c.platformsMu.Unlock()
	limit := c.platformLimits[platformID]
	if limit == uuid.Nil || deviceTypeID == uuid.Nil {
		return nil
	}
	maker, err := c.deviceTypeManufacturer(deviceTypeID)
	if err != nil {
		return err
	}
	if maker != limit {
		return errPlatformLimited
	}
	return nil
}

// deviceTypeManufacturer returns the manufacturer of a Nautobot device type,
// read once per run. The caller holds platformsMu.
func (c *LookupCache) deviceTypeManufacturer(deviceTypeID uuid.UUID) (uuid.UUID, error) {
	if maker, ok := c.deviceTypeMakers[deviceTypeID]; ok {
		return maker, nil
	}
	resp, err := c.client.DcimDeviceTypesRetrieveWithResponse(c.ctx, deviceTypeID, &nautobotapi.DcimDeviceTypesRetrieveParams{})
	if err != nil {
		return uuid.Nil, fmt.Errorf("failed to read device type %s: %w", deviceTypeID, err)
	}
	if resp.StatusCode() != http.StatusOK || resp.JSON200 == nil {
		return uuid.Nil, fmt.Errorf("failed to read device type %s: status %d", deviceTypeID, resp.StatusCode())
	}
	maker := refID(resp.JSON200.Manufacturer.Id)
	c.deviceTypeMakers[deviceTypeID] = maker
	return maker, nil
}

// findPlatform returns the Nautobot platform named exactly name, nil when
// Nautobot holds none. It never creates one, so a plan can ask without
// writing.
func (c *LookupCache) findPlatform(name string) (*CachedItem, error) {
	c.platformsMu.Lock()
	defer c.platformsMu.Unlock()
	item, err := c.cachedOrListedPlatform(name)
	if item != nil {
		c.platforms[name] = item
	}
	return item, err
}

// PlatformName returns the name of the Nautobot platform with the ID,
// "(none)" for uuid.Nil. A platform this run has not met, such as one set on
// a device by hand, is read once; one that cannot be read is named by its ID.
func (c *LookupCache) PlatformName(id uuid.UUID) string {
	if id == uuid.Nil {
		return "(none)"
	}
	c.platformsMu.Lock()
	defer c.platformsMu.Unlock()
	for _, item := range c.platforms {
		if item.ID == id {
			return item.Name
		}
	}
	item, err := c.readPlatform(id)
	if err != nil {
		return id.String()
	}
	c.platforms[item.Name] = item
	return item.Name
}

// cachedOrListedPlatform returns the cached platform, else the one Nautobot
// lists by exact name; nil when there is none. The caller holds platformsMu.
func (c *LookupCache) cachedOrListedPlatform(name string) (*CachedItem, error) {
	if item, ok := c.platforms[name]; ok {
		return item, nil
	}
	nameFilter := []string{name}
	resp, err := c.client.DcimPlatformsListWithResponse(c.ctx, &nautobotapi.DcimPlatformsListParams{Name: &nameFilter})
	if err != nil {
		return nil, fmt.Errorf("failed to lookup platform %s: %w", name, err)
	}
	if resp.StatusCode() != http.StatusOK {
		return nil, fmt.Errorf("failed to lookup platform %s: status %d", name, resp.StatusCode())
	}
	if resp.JSON200 == nil || len(resp.JSON200.Results) == 0 {
		return nil, nil
	}
	return c.platformItem(resp.JSON200.Results[0]), nil
}

// readPlatform reads the platform with the ID. The caller holds platformsMu.
func (c *LookupCache) readPlatform(id uuid.UUID) (*CachedItem, error) {
	resp, err := c.client.DcimPlatformsRetrieveWithResponse(c.ctx, id, &nautobotapi.DcimPlatformsRetrieveParams{})
	if err != nil {
		return nil, fmt.Errorf("failed to read platform %s: %w", id, err)
	}
	if resp.StatusCode() != http.StatusOK || resp.JSON200 == nil {
		return nil, fmt.Errorf("failed to read platform %s: status %d", id, resp.StatusCode())
	}
	return c.platformItem(*resp.JSON200), nil
}

// platformItem converts a Nautobot platform and records the manufacturer
// Nautobot limits it to. The caller holds platformsMu.
func (c *LookupCache) platformItem(found nautobotapi.Platform) *CachedItem {
	item := &CachedItem{ID: toUUID(found.Id), Name: found.Name, Display: derefString(found.Display)}
	if found.Manufacturer != nil {
		c.platformLimits[item.ID] = refID(found.Manufacturer.Id)
	}
	return item
}

// errPlatformNotCreated is the refusal of a platform Nautobot lacks while
// create_platforms is off.
func errPlatformNotCreated(name string) error {
	return fmt.Errorf("platform %s not found in Nautobot and create_platforms is off", name)
}

// createPlatform creates a platform with no manufacturer, or plans it in a
// dry run. The caller holds platformsMu.
func (c *LookupCache) createPlatform(name string) (*CachedItem, error) {
	if !c.createPlatforms {
		return nil, errPlatformNotCreated(name)
	}
	if c.dryRun {
		return plannedCreate("platform", name), nil
	}
	resp, err := c.client.DcimPlatformsCreateWithResponse(c.ctx, &nautobotapi.DcimPlatformsCreateParams{}, nautobotapi.PlatformRequest{Name: name})
	if err != nil {
		return nil, fmt.Errorf("failed to create platform %s: %w", name, err)
	}
	if resp.StatusCode() != http.StatusCreated || resp.JSON201 == nil {
		return nil, fmt.Errorf("failed to create platform %s: status %d: %s", name, resp.StatusCode(), string(resp.Body))
	}
	item := &CachedItem{ID: toUUID(resp.JSON201.Id), Name: resp.JSON201.Name, Display: derefString(resp.JSON201.Display)}
	clog.Created("[nautobot] Created platform: %s (ID: %s)", name, item.ID)
	return item, nil
}
