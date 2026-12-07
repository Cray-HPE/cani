/*
 *
 *  MIT License
 *
 *  (C) Copyright 2023, 2026 Hewlett Packard Enterprise Development LP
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
package devicetypes

import (
	"fmt"
	"sort"

	"github.com/google/uuid"
)

// Schema version constants for the inventory datastore.
const (
	SchemaVersionV1Alpha1  = "v1alpha1"
	SchemaVersionV1Alpha2  = "v1alpha2"
	SchemaVersionV1Alpha3  = "v1alpha3"
	SchemaVersionV1Alpha4  = "v1alpha4"
	SchemaVersionV1Alpha5  = "v1alpha5"
	SchemaVersionV1Alpha6  = "v1alpha6"
	SchemaVersionV1Alpha7  = "v1alpha7"
	SchemaVersionV1Alpha8  = "v1alpha8"
	SchemaVersionV1Alpha9  = "v1alpha9"
	SchemaVersionV1Alpha10 = "v1alpha10"
	CurrentSchemaVersion   = SchemaVersionV1Alpha10
)

// Inventory represents the entire inventory of devices, racks, locations, etc.
// This is the structure stored in datastore.
type Inventory struct {
	SchemaVersion string `json:"schemaVersion" yaml:"schema_version"`
	Provider      string `json:"provider,omitempty" yaml:"provider,omitempty"`

	Locations  map[uuid.UUID]*CaniLocationType `json:"locations"  yaml:"locations"`
	Racks      map[uuid.UUID]*CaniRackType     `json:"racks"      yaml:"racks"`
	Devices    map[uuid.UUID]*CaniDeviceType   `json:"devices"    yaml:"devices"`
	Modules    map[uuid.UUID]*CaniModuleType   `json:"modules"    yaml:"modules"`
	Cables     map[uuid.UUID]*CaniCableType    `json:"cables"     yaml:"cables"`
	Frus       map[uuid.UUID]*CaniFruType      `json:"frus"       yaml:"frus"`
	Interfaces map[uuid.UUID]*CaniInterface    `json:"interfaces" yaml:"interfaces"`

	// IPAM
	Prefixes    map[uuid.UUID]*CaniPrefix    `json:"prefixes,omitempty"    yaml:"prefixes,omitempty"`
	IPAddresses map[uuid.UUID]*CaniIPAddress `json:"ipAddresses,omitempty" yaml:"ip_addresses,omitempty"`
	VLANs       map[uuid.UUID]*CaniVLAN      `json:"vlans,omitempty"       yaml:"vlans,omitempty"`
	VRFs        map[uuid.UUID]*CaniVRF       `json:"vrfs,omitempty"        yaml:"vrfs,omitempty"`

	// Metadata stores the catalog of metadata definitions (roles,
	// statuses, tags) that individual inventory items reference.
	Metadata *InventoryMetadata `json:"metadata,omitempty" yaml:"metadata,omitempty"`

	// pkIndex is a transient (non-serialized) provider-key lookup cache.
	// Maps [provider][key][value] → device UUID for O(1) dedup lookups.
	// Rebuilt by RebuildProviderKeyIndex after datastore load.
	pkIndex providerKeyIndex `yaml:"-" json:"-"`
}

// TransformResult holds the combined output of the Transform step.
// Nil maps indicate the provider does not produce that type.
type TransformResult struct {
	Locations   map[uuid.UUID]*CaniLocationType
	Racks       map[uuid.UUID]*CaniRackType
	Devices     map[uuid.UUID]*CaniDeviceType
	Modules     map[uuid.UUID]*CaniModuleType
	Cables      map[uuid.UUID]*CaniCableType
	Frus        map[uuid.UUID]*CaniFruType
	Metadata    *InventoryMetadata
	Prefixes    map[uuid.UUID]*CaniPrefix
	IPAddresses map[uuid.UUID]*CaniIPAddress
	VLANs       map[uuid.UUID]*CaniVLAN
	VRFs        map[uuid.UUID]*CaniVRF

	// Warnings lists source records the provider could not translate and
	// left out of the result, one line each, for the caller to report.
	// The merge does not read it.
	Warnings []string

	// IdentityKeys names the keys in the provider's bucket that identify
	// one physical device, such as a CSM xname or a Redfish BMC FQDN. The
	// merge joins an incoming device to a record of the same name only
	// when, for the first declared key both hold, their values agree.
	// Declaring a key asserts it means the same thing in any provider's
	// bucket, so the value is read from whichever bucket holds it: an
	// xname CSM recorded is compared with the one OChaMi did. A provider
	// that declares none merges by name alone.
	IdentityKeys []string
	// Notices lists conditions in the result that deserve the operator's
	// attention but did not stop the import, such as a cable whose
	// connectors do not fit the ports it joins, one line each, for the
	// caller to report. The merge does not read it.
	Notices []string

	// Complete says the result is the whole of what its provider can state,
	// not an overlay on what is stored. A stored location, rack, device or
	// module that the result restates under its UUID is then replaced by
	// the result's object, so a value the result leaves blank is cleared,
	// and the stored objects in Remove are removed. The provider must hand
	// over objects that keep what it cannot state. Unset, a result is
	// merged field by field and removes nothing.
	Complete bool
	// Remove lists the stored objects a complete result does not restate.
	// The merge reads it only when Complete is set.
	Remove TransformRemovals
}

// EnsureUniqueDeviceNames detects duplicate names within the transform
// result and appends an incrementing number to make each name unique.
// Existing names are reserved, and suffixes are assigned in UUID order
// before the result is merged into the inventory.
func (tr *TransformResult) EnsureUniqueDeviceNames() {
	if len(tr.Devices) == 0 {
		return
	}

	nameCount := make(map[string]int)
	deviceIDs := make([]uuid.UUID, 0, len(tr.Devices))
	for deviceID, device := range tr.Devices {
		if device == nil || device.Name == "" {
			continue
		}
		nameCount[device.Name]++
		deviceIDs = append(deviceIDs, deviceID)
	}
	sort.Slice(deviceIDs, func(leftIndex, rightIndex int) bool {
		return deviceIDs[leftIndex].String() < deviceIDs[rightIndex].String()
	})

	nameSeq := make(map[string]int)
	for _, deviceID := range deviceIDs {
		device := tr.Devices[deviceID]
		if nameCount[device.Name] > 1 {
			device.Name = nextUniqueTransformDeviceName(device.Name, nameCount, nameSeq)
		}
	}
}

func nextUniqueTransformDeviceName(baseName string, nameCount, nameSeq map[string]int) string {
	for {
		nameSeq[baseName]++
		name := fmt.Sprintf("%s-%d", baseName, nameSeq[baseName])
		if nameCount[name] == 0 {
			nameCount[name] = 1
			return name
		}
	}
}

// NewInventory creates an Inventory with all maps initialized.
func NewInventory() *Inventory {
	return &Inventory{
		SchemaVersion: CurrentSchemaVersion,
		Locations:     make(map[uuid.UUID]*CaniLocationType),
		Racks:         make(map[uuid.UUID]*CaniRackType),
		Devices:       make(map[uuid.UUID]*CaniDeviceType),
		Modules:       make(map[uuid.UUID]*CaniModuleType),
		Cables:        make(map[uuid.UUID]*CaniCableType),
		Frus:          make(map[uuid.UUID]*CaniFruType),
		Interfaces:    make(map[uuid.UUID]*CaniInterface),
		Prefixes:      make(map[uuid.UUID]*CaniPrefix),
		IPAddresses:   make(map[uuid.UUID]*CaniIPAddress),
		VLANs:         make(map[uuid.UUID]*CaniVLAN),
		VRFs:          make(map[uuid.UUID]*CaniVRF),
		Metadata:      &InventoryMetadata{},
		pkIndex:       make(providerKeyIndex),
	}
}
