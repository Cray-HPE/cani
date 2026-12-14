/*
 *
 *  MIT License
 *
 *  (C) Copyright 2023-2024, 2026 Hewlett Packard Enterprise Development LP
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

	"github.com/Cray-HPE/cani/pkg/devicetypes"
	nautobotapi "github.com/Cray-HPE/cani/pkg/nautobot"
	"github.com/google/uuid"
)

// MapperOpts contains options for mapping CaniDeviceType to Nautobot
type MapperOpts struct {
	DefaultLocation string
	DefaultRole     string
	DefaultStatus   string
	Strict          bool // when false, devices without a slug are skipped rather than errored
	// ProviderMetadataFields are the provider-metadata keys sent as custom
	// fields; see ExporterOpts.
	ProviderMetadataFields []ProviderMetadataField
	// DefaultPlatforms are the manufacturer platform defaults; see
	// ExporterOpts.
	DefaultPlatforms PlatformDefaults
}

// DeviceMapper converts CaniDeviceType to Nautobot API requests
type DeviceMapper struct {
	cache     *LookupCache
	defaults  *MapperOpts
	inventory *devicetypes.Inventory
}

// customFields returns the custom-field projection the mapper's options ask
// for.
func (m *DeviceMapper) customFields() customFieldProjection {
	if m == nil || m.defaults == nil {
		return nil
	}
	return m.defaults.ProviderMetadataFields
}

func setDeviceRequestRefs(
	deviceTypeField, locationField, statusField, roleField any,
	deviceTypeID, locationID, statusID, roleID uuid.UUID,
) error {
	references := []struct {
		name  string
		field any
		id    uuid.UUID
	}{
		{name: "device type", field: deviceTypeField, id: deviceTypeID},
		{name: "location", field: locationField, id: locationID},
		{name: "status", field: statusField, id: statusID},
		{name: "role", field: roleField, id: roleID},
	}
	for _, reference := range references {
		if err := setRefID(reference.field, reference.id); err != nil {
			return fmt.Errorf("set %s reference: %w", reference.name, err)
		}
	}
	return nil
}

// NewDeviceMapper creates a new device mapper
func NewDeviceMapper(cache *LookupCache, defaults *MapperOpts) *DeviceMapper {
	return &DeviceMapper{
		cache:    cache,
		defaults: defaults,
	}
}

// SetInventory sets the inventory reference for resolving parent devices
func (m *DeviceMapper) SetInventory(inv *devicetypes.Inventory) {
	m.inventory = inv
}

// errMsgDeviceNil is returned by mapper methods when given a nil device.
const errMsgDeviceNil = "device is nil"

// MapToNautobotDevice converts a CaniDeviceType to a BulkWritableDeviceRequest
func (m *DeviceMapper) MapToNautobotDevice(device *devicetypes.CaniDeviceType) (*nautobotapi.BulkWritableDeviceRequest, error) {
	if device == nil {
		return nil, errors.New(errMsgDeviceNil)
	}

	// Lookup required references
	deviceType, err := m.resolveDeviceType(device)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve device type for %s: %w", device.Name, err)
	}

	location, err := m.resolveLocation(device)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve location for %s: %w", device.Name, err)
	}

	status, err := m.resolveStatus(device, contentTypeDevice)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve status for %s: %w", device.Name, err)
	}

	role, err := m.resolveRole(device)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve role for %s: %w", device.Name, err)
	}

	// Build the request
	req := &nautobotapi.BulkWritableDeviceRequest{
		Id:   device.ID,
		Name: &device.Name,
	}
	if err := setDeviceRequestRefs(&req.DeviceType, &req.Location, &req.Status, &req.Role, deviceType.ID, location.ID, status.ID, role.ID); err != nil {
		return nil, fmt.Errorf("failed to build references for %s: %w", device.Name, err)
	}

	req.CustomFields = m.customFields().payload(kindDevice, device.Name, &device.ObjectMeta)

	// Map serial number if available
	if device.Serial != "" {
		serial := device.Serial
		req.Serial = &serial
	}

	// Map asset tag if available
	if device.AssetTag != "" {
		assetTag := device.AssetTag
		req.AssetTag = &assetTag
	}

	// Map comments if available
	if device.Comments != "" {
		comments := device.Comments
		req.Comments = &comments
	}

	return req, nil
}

// MapToWritableDeviceRequest converts a CaniDeviceType to a WritableDeviceRequest for single creates
func (m *DeviceMapper) MapToWritableDeviceRequest(device *devicetypes.CaniDeviceType) (*nautobotapi.WritableDeviceRequest, error) {
	if device == nil {
		return nil, errors.New(errMsgDeviceNil)
	}

	// Lookup required references
	deviceType, err := m.resolveDeviceType(device)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve device type for %s: %w", device.Name, err)
	}

	location, err := m.resolveLocation(device)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve location for %s: %w", device.Name, err)
	}

	status, err := m.resolveStatus(device, contentTypeDevice)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve status for %s: %w", device.Name, err)
	}

	role, err := m.resolveRole(device)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve role for %s: %w", device.Name, err)
	}

	// Build the request
	req := &nautobotapi.WritableDeviceRequest{
		Name: &device.Name,
	}
	if err := setDeviceRequestRefs(&req.DeviceType, &req.Location, &req.Status, &req.Role, deviceType.ID, location.ID, status.ID, role.ID); err != nil {
		return nil, fmt.Errorf("failed to build references for %s: %w", device.Name, err)
	}

	req.CustomFields = m.customFields().payload(kindDevice, device.Name, &device.ObjectMeta)

	// Map serial number if available
	if device.Serial != "" {
		serial := device.Serial
		req.Serial = &serial
	}

	// Map asset tag if available
	if device.AssetTag != "" {
		assetTag := device.AssetTag
		req.AssetTag = &assetTag
	}

	// Map comments if available
	if device.Comments != "" {
		req.Comments = &device.Comments
	}

	// Map rack and position if device is mounted in a rack (not a bay child)
	rackID := device.GetRackID(m.inventory)
	if rackID != uuid.Nil && m.inventory != nil {
		// First check if the parent is a rack in the Racks collection
		if parentRack, ok := m.inventory.Racks[rackID]; ok && parentRack != nil {
			// Look up the rack in Nautobot by name
			rack, err := m.cache.GetRackByName(parentRack.Name)
			if err == nil && rack != nil {
				// Build rack reference using the same pattern as other references
				if err := setRefID(&req.Rack, rack.ID); err != nil {
					return nil, fmt.Errorf("set rack reference for %s: %w", device.Name, err)
				}

				setRackSlot(device, m.inventory, &req.Position, &req.Face)
			}
		} else if parentDevice := m.inventory.Devices[rackID]; parentDevice != nil && parentDevice.Type == devicetypes.Rack {
			// Fallback: check if parent is a rack-type device in Devices collection (legacy)
			rack, err := m.cache.GetRackByName(parentDevice.Name)
			if err == nil && rack != nil {
				if err := setRefID(&req.Rack, rack.ID); err != nil {
					return nil, fmt.Errorf("set rack reference for %s: %w", device.Name, err)
				}

				setRackSlot(device, m.inventory, &req.Position, &req.Face)
			}
		}
	}

	return req, nil
}

// MapToPatchRequest converts a CaniDeviceType to a PatchedWritableDeviceRequest for updates
func (m *DeviceMapper) MapToPatchRequest(device *devicetypes.CaniDeviceType, existingID uuid.UUID) (*nautobotapi.PatchedWritableDeviceRequest, error) {
	if device == nil {
		return nil, errors.New(errMsgDeviceNil)
	}

	req := &nautobotapi.PatchedWritableDeviceRequest{
		Name: &device.Name,
	}

	// Only set device type if specified
	if device.Slug != "" {
		deviceType, err := m.resolveDeviceType(device)
		if err == nil {
			if err := setRefID(&req.DeviceType, deviceType.ID); err != nil {
				return nil, fmt.Errorf("set device type reference for %s: %w", device.Name, err)
			}
		}
	}

	// Resolve and set location
	if location, err := m.resolveLocation(device); err == nil {
		if err := setRefID(&req.Location, location.ID); err != nil {
			return nil, fmt.Errorf("set location reference for %s: %w", device.Name, err)
		}
	}

	// Resolve and set status
	if status, err := m.resolveStatus(device, contentTypeDevice); err == nil {
		if err := setRefID(&req.Status, status.ID); err != nil {
			return nil, fmt.Errorf("set status reference for %s: %w", device.Name, err)
		}
	}

	// Resolve and set role
	if role, err := m.resolveRole(device); err == nil {
		if err := setRefID(&req.Role, role.ID); err != nil {
			return nil, fmt.Errorf("set role reference for %s: %w", device.Name, err)
		}
	}

	// The comparison that leads to an update has already noted what a listed
	// provider key replaced.
	req.CustomFields = m.customFields().of(&device.ObjectMeta).payload()

	// Map serial number if available
	if device.Serial != "" {
		serial := device.Serial
		req.Serial = &serial
	}

	// Map asset tag if available
	if device.AssetTag != "" {
		assetTag := device.AssetTag
		req.AssetTag = &assetTag
	}

	// Map comments if available
	if device.Comments != "" {
		req.Comments = &device.Comments
	}

	// Map rack and position if device is mounted in a rack (not a bay child).
	rackID := device.GetRackID(m.inventory)
	if rackID != uuid.Nil && m.inventory != nil {
		// First check if the parent is a rack in the Racks collection
		if parentRack, ok := m.inventory.Racks[rackID]; ok && parentRack != nil {
			// Look up the rack in Nautobot by name
			rack, err := m.cache.GetRackByName(parentRack.Name)
			if err == nil && rack != nil {
				if err := setRefID(&req.Rack, rack.ID); err != nil {
					return nil, fmt.Errorf("set rack reference for %s: %w", device.Name, err)
				}

				setRackSlot(device, m.inventory, &req.Position, &req.Face)
			}
		} else if parentDevice := m.inventory.Devices[rackID]; parentDevice != nil && parentDevice.Type == devicetypes.Rack {
			// Fallback: check if parent is a rack-type device in Devices collection (legacy)
			rack, err := m.cache.GetRackByName(parentDevice.Name)
			if err == nil && rack != nil {
				if err := setRefID(&req.Rack, rack.ID); err != nil {
					return nil, fmt.Errorf("set rack reference for %s: %w", device.Name, err)
				}

				setRackSlot(device, m.inventory, &req.Position, &req.Face)
			}
		}
	}

	return req, nil
}

// ErrDeviceUnclassified is a sentinel indicating a device has no slug.
// Callers can check for this to skip rather than fail.
var ErrDeviceUnclassified = fmt.Errorf("device is unclassified (no slug or model)")

// resolveDeviceType gets the device type ID, erroring if not found.
// When mapper opts are non-strict, returns ErrDeviceUnclassified instead of
// a generic error so callers can choose to skip.
// Falls back to CreateDeviceTypeFromCaniDevice when the local library lookup
// fails but the inventory record has enough data to create the type.
func (m *DeviceMapper) resolveDeviceType(device *devicetypes.CaniDeviceType) (*CachedItem, error) {
	slug := device.Slug
	if slug == "" {
		slug = device.Model
	}
	if slug == "" {
		if !m.defaults.Strict {
			return nil, ErrDeviceUnclassified
		}
		return nil, fmt.Errorf("device type slug is required")
	}

	item, err := m.cache.GetDeviceType(slug)
	if err == nil {
		return item, nil
	}

	// Fallback: create the device type from inventory data when the local
	// YAML library does not contain the slug.
	if m.cache.createDeviceTypes {
		return m.cache.CreateDeviceTypeFromCaniDevice(device)
	}
	return nil, err
}

// resolveLocation gets the location ID, using default if device doesn't specify one.
// Priority: the device's placement in the inventory (its own location when it
// may record one, its rack's otherwise) → DefaultLocation.
// A device with no resolvable location is an error; the exporter never invents one.
func (m *DeviceMapper) resolveLocation(device *devicetypes.CaniDeviceType) (*CachedItem, error) {
	name := m.locationFromInventory(device)
	if name == "" {
		name = m.defaults.DefaultLocation
	}
	if name == "" {
		return nil, fmt.Errorf("location is required: place the device in a rack with a location or use --default-location")
	}
	return m.cache.GetLocation(name)
}

// resolveStatus gets the status ID for an object of contentType, a device or
// a rack kept as a device, using the default if the device doesn't specify one.
// If create_statuses is enabled and no status name is available, uses "Active" as the status name
func (m *DeviceMapper) resolveStatus(device *devicetypes.CaniDeviceType, contentType string) (*CachedItem, error) {
	name := device.Status
	if name == "" {
		name = m.defaults.DefaultStatus
	}
	if name == "" {
		// If create_statuses is enabled, use "Active" as the auto-created status name
		if m.cache.createStatuses {
			name = "Active"
			clog.Detail("[mapper] No status specified, using '%s' for auto-creation", name)
		} else {
			return nil, fmt.Errorf("status is required (use --default-status)")
		}
	}
	return m.cache.GetStatusFor(name, contentType)
}

// resolveRole gets the role ID, using default if device doesn't specify one.
// The device's role field is the only source; without one the provider
// default applies, then "Generic" if auto-creation is enabled.
func (m *DeviceMapper) resolveRole(device *devicetypes.CaniDeviceType) (*CachedItem, error) {
	name := device.Role
	if name == "" {
		name = m.defaults.DefaultRole
	}
	if name == "" {
		// If create_roles is enabled, use "Generic" as the auto-created role name
		if m.cache.createRoles {
			name = "Generic"
			clog.Detail("[mapper] No role specified, using '%s' for auto-creation", name)
		} else {
			return nil, fmt.Errorf("role is required (use --default-role)")
		}
	}
	role, err := m.cache.GetRoleFor(name, contentTypeDevice)
	if err != nil {
		return nil, err
	}
	// clog.Detail("[mapper] Resolved role '%s' to ID: %s", name, role.ID)
	return role, nil
}
