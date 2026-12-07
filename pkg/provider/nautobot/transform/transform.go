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
package transform

import (
	"github.com/Cray-HPE/cani/pkg/devicetypes"
	nautobotapi "github.com/Cray-HPE/cani/pkg/nautobot"
	"github.com/Cray-HPE/cani/pkg/provider/nautobot/logcolor"
	"github.com/google/uuid"
)

var clog = logcolor.New("[nautobot] ", false)

// RawData holds all raw API responses fetched during Import.
type RawData struct {
	LocationTypes             []nautobotapi.LocationType
	Locations                 []nautobotapi.Location
	Racks                     []nautobotapi.Rack
	Devices                   []nautobotapi.Device
	DeviceTypes               []nautobotapi.DeviceType
	Platforms                 []nautobotapi.Platform
	Interfaces                []nautobotapi.Interface
	Modules                   []nautobotapi.Module
	ModuleBays                []nautobotapi.ModuleBay
	DeviceBays                []nautobotapi.DeviceBay
	Cables                    []nautobotapi.Cable
	InventoryItems            []nautobotapi.InventoryItem
	Statuses                  []nautobotapi.Status
	Roles                     []nautobotapi.Role
	VLANs                     []nautobotapi.VLAN
	VLANLocationAssignments   []nautobotapi.VLANLocationAssignment
	Prefixes                  []nautobotapi.Prefix
	PrefixLocationAssignments []nautobotapi.PrefixLocationAssignment
	IPAddresses               []nautobotapi.IPAddress
	IPAddressAssignments      []nautobotapi.IPAddressToInterface
	VRFs                      []nautobotapi.VRF
	VRFDeviceAssignments      []nautobotapi.VRFDeviceAssignment
	VRFPrefixAssignments      []nautobotapi.VRFPrefixAssignment
	Namespaces                []nautobotapi.Namespace
	Tags                      []nautobotapi.Tag
	CustomFields              []nautobotapi.CustomField
	CustomFieldChoices        []nautobotapi.CustomFieldChoice
}

// Transform converts raw Nautobot API data into a TransformResult.
// When raw is nil (legacy path), it falls back to copying existing
// devices from the inventory.
func Transform(existing devicetypes.Inventory, raw *RawData) (*devicetypes.TransformResult, error) {
	if raw == nil {
		return transformLegacy(existing)
	}
	return transformRaw(raw)
}

// transformRaw runs all entity mappers against raw API data.
func transformRaw(raw *RawData) (*devicetypes.TransformResult, error) {
	statusNameMap := BuildStatusNameMap(raw.Statuses)
	roleNameMap := BuildRoleNameMap(raw.Roles)

	// 1. Locations – also produces Nautobot→CANI UUID map.
	locationTypeKeys := BuildLocationTypeKeyMap(raw.LocationTypes)
	locations, locationMap := MapLocations(raw.Locations, statusNameMap, locationTypeKeys)
	recordLocationContents(locations, raw.Locations, locationMap, BuildLocationTypeContents(raw.LocationTypes))
	clog.Detail("  Transformed %d locations", len(locations))

	// 2. Racks.
	racks, rackMap := MapRacks(raw.Racks, locationMap, statusNameMap, roleNameMap)
	clog.Detail("  Transformed %d racks", len(racks))

	// 3. Pre-build lookup tables needed by devices, cables, modules.
	ifacesByDevice := GroupInterfacesByDevice(raw.Interfaces)
	deviceTypeMap := BuildDeviceTypeMap(raw.DeviceTypes)
	ifaceMap := BuildInterfaceMap(raw.Interfaces)
	moduleBayMap := BuildModuleBayMap(raw.ModuleBays)

	// 4. Devices.
	devices, deviceMap := MapDevices(raw.Devices, rackMap, locationMap, deviceTypeMap, ifacesByDevice, statusNameMap, roleNameMap)
	clog.Detail("  Transformed %d devices (%d in device bays)", len(devices), ApplyDeviceBays(raw.DeviceBays, devices, deviceMap))
	clog.Detail("  Recorded %d device platforms", ApplyDevicePlatforms(devices, deviceMap, raw.Devices, raw.Platforms))
	// The bays Nautobot declares become the device's own, so the merge keeps
	// a bay name the library spells differently instead of clearing it.
	clog.Detail("  Recorded %d module bays on devices", ApplyModuleBays(raw.ModuleBays, devices, deviceMap))

	// 5. Modules, before cables: a cable on a module-owned port terminates on
	// the module, so its Nautobot→CANI index must exist first.
	modules := MapModules(raw.Modules, moduleBayMap, deviceMap, locationMap, statusNameMap, roleNameMap)
	clog.Detail("  Transformed %d modules", len(modules))
	moduleMap := nautobotIDIndex(modules, func(m *devicetypes.CaniModuleType) map[string]uuid.UUID { return m.ExternalIDs })

	// 5b. Module-owned interfaces onto their modules. The device grouping
	// skips them even when Nautobot 3.2 also names their root device.
	moduleWarnings := AttachModuleInterfaces(modules, raw.Interfaces)

	// 6. Cables.
	cables := MapCables(raw.Cables, deviceMap, ifaceMap, moduleMap, statusNameMap)
	clog.Detail("  Transformed %d cables", len(cables))

	// 7. FRUs (inventory items).
	frus := MapFrus(raw.InventoryItems, deviceMap)
	clog.Detail("  Transformed %d FRUs", len(frus))

	// 8. VLANs – also produces Nautobot→CANI UUID map for prefixes.
	vlanLocations := BuildVLANLocationMap(raw.VLANLocationAssignments)
	vlans, vlanMap := MapVLANs(raw.VLANs, vlanLocations, locationMap, statusNameMap, roleNameMap)
	clog.Detail("  Transformed %d VLANs", len(vlans))

	// 9. Prefixes.
	prefixLocations := BuildPrefixLocationMap(raw.PrefixLocationAssignments)
	prefixes := MapPrefixes(raw.Prefixes, prefixLocations, locationMap, vlanMap, statusNameMap, roleNameMap)
	clog.Detail("  Transformed %d prefixes", len(prefixes))

	// 10. IP addresses.
	ipAddresses := MapIPAddresses(raw.IPAddresses, statusNameMap, roleNameMap)
	clog.Detail("  Transformed %d IP addresses", len(ipAddresses))

	// 11. VRFs.
	vrfs := MapVRFs(raw.VRFs, raw.VRFDeviceAssignments, deviceMap, statusNameMap)
	clog.Detail("  Transformed %d VRFs", len(vrfs))

	// 12. Namespace scope and the cross-object IPAM links that depend on it:
	// VRF and prefix namespaces, prefix parents and VRF memberships, and the
	// address parent (which fixes the address's namespace). Records whose
	// scope cannot be resolved are left out and reported to the caller.
	namespaceNameMap := BuildNamespaceNameMap(raw.Namespaces)
	warnings := ScopeVRFs(vrfs, raw.VRFs, namespaceNameMap)
	warnings = append(warnings, ScopePrefixes(prefixes, raw.Prefixes, namespaceNameMap, vrfs, BuildVRFPrefixMembershipMap(raw.VRFPrefixAssignments))...)
	warnings = append(warnings, ScopeIPAddresses(ipAddresses, raw.IPAddresses, prefixes)...)
	warnings = append(warnings, moduleWarnings...)

	// 12b. Custom-field definitions into the metadata catalog, so an export
	// to a fresh destination can create them before it sends the values the
	// mappers above copied onto each object.
	customFields, cfWarnings := MapCustomFields(raw.CustomFields, raw.CustomFieldChoices)
	warnings = append(warnings, cfWarnings...)
	clog.Detail("  Transformed %d custom field definitions", len(customFields))

	result := &devicetypes.TransformResult{
		Locations:   locations,
		Racks:       racks,
		Devices:     devices,
		Modules:     modules,
		Cables:      cables,
		Frus:        frus,
		VLANs:       vlans,
		Prefixes:    prefixes,
		IPAddresses: ipAddresses,
		VRFs:        vrfs,
		Warnings:    warnings,
	}
	if len(customFields) > 0 {
		result.Metadata = &devicetypes.InventoryMetadata{CustomFields: customFields}
	}

	// 13. Cross-object links that need every family mapped: tags on each
	// record, the addresses' interface assignments (which need the device
	// and module ports placed above) and the devices' primary addresses.
	LinkTags(result, raw)
	result.Warnings = append(result.Warnings, LinkIPAssignments(result, raw.IPAddressAssignments, ifaceMap)...)
	LinkPrimaryIPs(result, raw.Devices)
	return result, nil
}

// transformLegacy is the original path: copy existing devices.
func transformLegacy(existing devicetypes.Inventory) (*devicetypes.TransformResult, error) {
	transformed := make(map[uuid.UUID]*devicetypes.CaniDeviceType, len(existing.Devices))
	for _, device := range existing.Devices {
		d := device
		transformed[d.ID] = d
	}

	clog.Detail("  %d devices existing in current inventory", len(existing.Devices))
	clog.Detail("  %d devices Transformed (not yet Loaded)", len(transformed))

	return &devicetypes.TransformResult{
		Devices: transformed,
	}, nil
}
