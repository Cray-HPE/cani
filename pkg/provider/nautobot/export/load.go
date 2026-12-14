/*
 *
 *  MIT License
 *
 *  (C) Copyright 2023-2026 Hewlett Packard Enterprise Development LP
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
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/Cray-HPE/cani/pkg/devicetypes"
	nautobotapi "github.com/Cray-HPE/cani/pkg/nautobot"
	"github.com/google/uuid"
)

// Nautobot interface type slugs used when synthesizing interface specs and
// mapping device-type library interface types to the Nautobot API.
const (
	ifaceType1000BaseT       = "1000base-t"
	ifaceType100BaseTX       = "100base-tx"
	ifaceType10GBaseXSFPP    = "10gbase-x-sfpp"
	ifaceType25GBaseXSFP28   = "25gbase-x-sfp28"
	ifaceType40GBaseXQSFPP   = "40gbase-x-qsfpp"
	ifaceType100GBaseXQSFP28 = "100gbase-x-qsfp28"
	ifaceType200GBaseXQSFP56 = "200gbase-x-qsfp56"
	ifaceType400GBaseXOSFP   = "400gbase-x-osfp"
	ifaceTypeInfinibandNDR   = "infiniband-ndr"
	ifaceTypeInfinibandHDR   = "infiniband-hdr"
)

// Reused format strings and keys for Nautobot load operations.
const (
	errFmtAPIError         = "API error: %w"
	errFmtUnexpectedStatus = "unexpected status %d: %s"
	errFmtCreateStatusID   = "failed to create status ID: %w"
	errFmtFindInterface    = "cannot find interface %s on device %s: %v"
	msgSkippedUnclassified = "  ~ %s: skipped (unclassified, no device type slug)"
	suffixDryRun           = " (dry-run)"
	externalIDKeyNautobot  = "nautobot"
)

// LoadResult contains the results of a Load operation
type LoadResult struct {
	Created                     []string       // Names of devices created
	Updated                     []string       // Names of devices updated (merged)
	Skipped                     []string       // Names of devices skipped (already exist, no --merge)
	Errors                      []string       // Error messages
	Conflicts                   []ConflictInfo // Detailed conflict information
	LocationsCreated            []string       // Names of locations created
	LocationsUpdated            []string       // Names of locations updated (merged)
	LocationsSkipped            []string       // Names of locations skipped (already exist)
	RacksCreated                []string       // Names of racks created
	RacksSkipped                int            // Number of racks skipped (already exist)
	RackRolesSkipped            int            // Number of rack roles left off a rack (Nautobot holds no role racks may use)
	PlatformsSkipped            int            // Number of device platforms left off a device (could not be found or created)
	PlatformsDefaulted          int            // Number of devices sent their manufacturer's default platform
	IfacesCreated               int            // Number of interfaces created
	IfacesSkipped               int            // Number of interfaces skipped (already exist)
	IfacesUnsupported           int            // Number of interfaces skipped (type not in Nautobot's InterfaceTypeChoices enum)
	IfacesUnresolvedRefs        int            // Number of interface refs (LAG/VRF/VLAN) skipped as unresolved during enrichment
	CustomFieldsDropped         int            // Number of custom-field values a write sent that Nautobot's response did not carry
	ModulesCreated              int            // Number of modules created
	ModulesMoved                int            // Number of modules moved to the placement the inventory records
	ModulesSkipped              int            // Number of modules skipped (already exist)
	ModulesMisplaced            int            // Number of modules whose placement differs, left in place without --merge
	DeviceBayCounts                            // Child devices installed into / already in parent device bays
	FrusCreated                 int            // Number of FRUs (inventory items) created
	FrusSkipped                 int            // Number of FRUs skipped (already exist)
	CablesCreated               int            // Number of cables created
	CablesSkipped               int            // Number of cables skipped (already exist in Nautobot)
	CablesConflicted            int            // Number of cables skipped (an endpoint interface is already cabled)
	VLANsCreated                int            // Number of VLANs created
	VLANsUpdated                int            // Number of VLANs updated (merged)
	VLANsSkipped                int            // Number of VLANs skipped (already exist)
	VRFsCreated                 int            // Number of VRFs created
	VRFsSkipped                 int            // Number of VRFs skipped (already exist)
	VRFDeviceAssignmentsCreated int            // Number of VRF-device assignments created
	VRFDeviceAssignmentsSkipped int            // Number of VRF-device assignments skipped
	VRFPrefixAssignmentsCreated int            // Number of VRF-prefix assignments created
	VRFPrefixAssignmentsSkipped int            // Number of VRF-prefix assignments skipped (already exist)
	PrefixesCreated             int            // Number of prefixes created
	PrefixesSkipped             int            // Number of prefixes skipped (already exist)
	IPAddressesCreated          int            // Number of IP addresses created
	IPAddressesSkipped          int            // Number of IP addresses skipped (already exist)
	IPAssignmentsCreated        int            // Number of IP-to-interface assignments created
	IPAssignmentsSkipped        int            // Number of IP-to-interface assignments skipped (already exist)
	RelationshipsCreated        int            // Number of relationship associations created
	RelationshipsSkipped        int            // Number of relationship associations skipped (already exist)
}

// ConflictInfo contains information about a device conflict
type ConflictInfo struct {
	DeviceName string
	ExistingID uuid.UUID
	LocalID    uuid.UUID
	Reason     string
	Diffs      []FieldDiff // fields that would change with --merge
}

// setExternalID stores a remote UUID under the given provider key.
// It initialises the map when nil.
func setExternalID(m *map[string]uuid.UUID, provider string, id uuid.UUID) {
	if *m == nil {
		*m = make(map[string]uuid.UUID)
	}
	(*m)[provider] = id
}

// recordExternalID stores the Nautobot ID of an exported IPAM record unless
// this is a dry run. A dry run hands out placeholder IDs for the objects it
// would create; stored and saved, a placeholder differs from the real ID the
// next import carries for the same record, which the merge rejects as a
// conflicting source identity.
func (e *Exporter) recordExternalID(m *map[string]uuid.UUID, id uuid.UUID) {
	if e.Options.DryRun {
		return
	}
	setExternalID(m, externalIDKeyNautobot, id)
}

// recordCreatedExternalID stores the Nautobot ID of a location or rack this
// run created. A dry run stands in for the object with a nil ID, which is not
// recorded.
func recordCreatedExternalID(m *map[string]uuid.UUID, id uuid.UUID) {
	if id == uuid.Nil {
		return
	}
	setExternalID(m, externalIDKeyNautobot, id)
}

// Load syncs the local inventory to Nautobot using a multi-phase pipeline:
//
//	Phase 0a  – Custom-field definitions (ensure CF schema exists before objects reference them)
//	Phase 0b  – Locations (topological order, parents first)
//	Phase 1   – Racks (from inventory.Racks)
//	Phase 1b  – Racks (legacy: from inventory.Devices with rack category)
//	Phase 2   – Devices
//	Phase 2b  – Device bays (install child devices into parent bays)
//	Phase 3   – Interfaces (bulk batched)
//	Phase 4   – Modules
//	Phase 5   – FRUs (inventory items)
//	Phase 6   – Cables
//	Phase 6c  – VRFs
//	Phase 7   – VLANs
//	Phase 7b  – Interface enrichment (LAG, switchport mode, VLAN assignment)
//	Phase 8   – Prefixes
//	Phase 9   – IP Addresses
//	Phase 10  – Relationship associations (assigned_vlans, bmc_device)
//	Phase 11  – Primary IPs (assign to devices)
//
// With --merge each phase uses fetch-compare-patch: it fetches the remote
// object, compares fields against the portable model, and PATCHes only if
// drift is detected. Without --merge, existing objects that conflict are
// reported but not modified. --dry-run prevents all mutations while still
// reporting what would change.
//
// The caller must initialise Client, Cache (with context) and Options before calling Load.
func (e *Exporter) Load(inventory *devicetypes.Inventory) error {
	ctx := context.Background()
	e.Cache.SetContext(ctx)
	e.Cache.SetDryRun(e.Options.DryRun)

	result := &LoadResult{
		Created:          make([]string, 0),
		Updated:          make([]string, 0),
		Skipped:          make([]string, 0),
		Errors:           make([]string, 0),
		Conflicts:        make([]ConflictInfo, 0),
		LocationsCreated: make([]string, 0),
		LocationsUpdated: make([]string, 0),
		LocationsSkipped: make([]string, 0),
		RacksCreated:     make([]string, 0),
	}

	// Create mapper with defaults from provider-global settings
	mapper := NewDeviceMapper(e.Cache, &MapperOpts{
		DefaultLocation:        e.Options.DefaultLocation,
		DefaultRole:            e.Options.DefaultRole,
		DefaultStatus:          e.Options.DefaultStatus,
		Strict:                 e.Options.Strict,
		ProviderMetadataFields: e.Options.ProviderMetadataFields,
		DefaultPlatforms:       e.Options.DefaultPlatforms,
	})

	// Set inventory reference so mapper can resolve parent devices for rack positions
	mapper.SetInventory(inventory)

	// Pre-flight: every status, role, device type and location type the
	// inventory names must exist or be creatable before any phase writes.
	if err := e.refuseMissingRefs(inventory, result); err != nil {
		return err
	}

	// Phase 0a: Ensure custom field definitions exist in Nautobot before objects
	// that carry values for them are exported (must precede location creation).
	if err := e.EnsureCustomFields(ctx, inventory); err != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("custom fields phase error: %v", err))
	}

	// Phase 0b: Create locations from inventory.Locations (top-down tree walk)
	createdLocationIDs, err := e.loadLocations(ctx, inventory, result)
	if err != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("location phase error: %v", err))
	}
	// createdLocationIDs used for rack/device location resolution and IPAM phases

	// Track created device IDs for interface creation
	createdDeviceIDs := make(map[string]uuid.UUID) // deviceName -> Nautobot UUID

	// Track Nautobot IDs created in this session for same-name device detection
	createdThisSession := make(map[uuid.UUID]bool)

	// Track created rack IDs for device placement
	createdRackIDs := make(map[uuid.UUID]uuid.UUID) // cani rack ID -> Nautobot rack ID

	// Phase 1: Create racks from inventory.Racks (the primary rack storage)
	for rackID, rack := range inventory.Racks {
		if rack == nil {
			continue
		}

		// Resolve rack name: prefer Name, fall back to Model or Slug
		if rack.Name == "" {
			if rack.Model != "" {
				rack.Name = rack.Model
			} else if rack.Slug != "" {
				rack.Name = rack.Slug
			} else {
				continue
			}
		}

		// A stored ID the destination lacks is dropped; one it holds is reused.
		e.pruneStaleRackID(ctx, rack)
		if nid, ok := rack.ExternalIDs[externalIDKeyNautobot]; ok && nid != uuid.Nil {
			createdRackIDs[rackID] = nid
			clog.Skipped("Skipped rack (already exported): %s", rack.Name)
			result.RacksSkipped++
			continue
		}

		// Check if rack already exists in Nautobot by name
		existing, err := e.Cache.GetRackByName(rack.Name)
		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("%s: rack lookup error: %v", rack.Name, err))
			continue
		}

		if existing != nil {
			clog.Skipped("Skipped rack (already exists): %s", rack.Name)
			result.RacksSkipped++
			createdRackIDs[rackID] = existing.ID
			setExternalID(&rack.ExternalIDs, externalIDKeyNautobot, existing.ID)
			continue
		}

		// Create rack in Nautobot
		nautobotRackID, err := e.createRackFromCaniRack(ctx, rack, inventory, mapper, result)
		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("%s: rack create error: %v", rack.Name, err))
			continue
		}
		createdRackIDs[rackID] = nautobotRackID
		recordCreatedExternalID(&rack.ExternalIDs, nautobotRackID)
	}

	// Phase 1b: Also check for racks in inventory.Devices (legacy/fallback)
	for id, device := range inventory.Devices {
		if device == nil || device.Name == "" {
			continue
		}

		category := devicetypes.ClassifyForNautobot(string(device.Type))
		if category != devicetypes.CategoryRack {
			continue
		}

		// Check if rack already exists
		existing, err := e.Cache.GetRackByName(device.Name)
		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("%s: rack lookup error: %v", device.Name, err))
			continue
		}

		if existing != nil {
			clog.Skipped("Skipped rack (already exists): %s", device.Name)
			result.RacksSkipped++
			continue
		}

		// Create rack
		if err := e.createRack(ctx, device, mapper, result); err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("%s: rack create error: %v", device.Name, err))
		}
		_ = id // Prevent unused variable warning
	}

	// Pre-Phase 2: Ensure every device has a name, then disambiguate duplicates
	inventory.GenerateDeviceNames()
	inventory.DisambiguateDeviceNames()

	// Pre-Phase 2b: Clear obsolete bay assignments and resolve rack swaps
	// before device updates encounter placement constraints.
	if err := e.prepareDeviceMoves(ctx, inventory, result); err != nil {
		return err
	}

	// Phase 2: Create devices
	for id, device := range inventory.Devices {
		if device == nil || device.Name == "" {
			continue
		}

		category := devicetypes.ClassifyForNautobot(string(device.Type))
		if category != devicetypes.CategoryDevice {
			continue
		}

		// Drop any stale stored Nautobot UUID so we re-resolve by name instead
		// of poisoning downstream interface and cable lookups with HTTP 400
		// "not one of the available choices" errors.
		e.pruneStaleDeviceID(ctx, device)

		// If this device already has a stored Nautobot UUID, use it directly.
		if nid, ok := device.ExternalIDs[externalIDKeyNautobot]; ok && nid != uuid.Nil {
			createdDeviceIDs[device.Name] = nid

			if e.Options.Merge {
				// Only update if there are actual field differences.
				var diffs []FieldDiff
				fullDevice, ferr := e.fetchFullDeviceByID(ctx, nid)
				if ferr == nil {
					diffs = e.compareForMerge(device, fullDevice, mapper, result)
				}
				if len(diffs) == 0 {
					result.Skipped = append(result.Skipped, device.Name)
					continue
				}
				if err := e.updateDevice(ctx, device, nid, fullDevice, mapper, result); err != nil {
					if errors.Is(err, ErrDeviceUnclassified) {
						clog.Skipped(msgSkippedUnclassified, device.Name)
						result.Skipped = append(result.Skipped, device.Name)
					} else {
						result.Errors = append(result.Errors, fmt.Sprintf("%s: update error: %v", device.Name, err))
					}
				}
			} else {
				// Diff against the known Nautobot device
				var diffs []FieldDiff
				if fullDevice, err := e.fetchFullDeviceByID(ctx, nid); err == nil {
					diffs = compareDeviceFields(device, fullDevice, mapper)
				}
				if len(diffs) > 0 {
					result.Skipped = append(result.Skipped, device.Name)
					result.Conflicts = append(result.Conflicts, ConflictInfo{
						DeviceName: device.Name,
						ExistingID: nid,
						LocalID:    id,
						Reason:     "device already exists in Nautobot (use --merge to update)",
						Diffs:      diffs,
					})
				} else {
					result.Skipped = append(result.Skipped, device.Name)
				}
			}
			continue
		}

		// No stored Nautobot UUID — check by name for first-time export.
		existing, err := e.Cache.GetDeviceByName(device.Name)
		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("%s: lookup error: %v", device.Name, err))
			continue
		}

		if existing != nil && !createdThisSession[existing.ID] {
			// Found an existing Nautobot device not created this session.
			createdDeviceIDs[device.Name] = existing.ID
			setExternalID(&device.ExternalIDs, externalIDKeyNautobot, existing.ID)

			if e.Options.Merge {
				// Only update if there are actual field differences.
				var diffs []FieldDiff
				fullDevice, ferr := e.fetchFullDeviceByID(ctx, existing.ID)
				if ferr == nil {
					diffs = e.compareForMerge(device, fullDevice, mapper, result)
				}
				if len(diffs) == 0 {
					result.Skipped = append(result.Skipped, device.Name)
					continue
				}
				if err := e.updateDevice(ctx, device, existing.ID, fullDevice, mapper, result); err != nil {
					if errors.Is(err, ErrDeviceUnclassified) {
						clog.Skipped(msgSkippedUnclassified, device.Name)
						result.Skipped = append(result.Skipped, device.Name)
					} else {
						result.Errors = append(result.Errors, fmt.Sprintf("%s: update error: %v", device.Name, err))
					}
				}
			} else {
				var diffs []FieldDiff
				if fullDevice, err := e.fetchFullDeviceByID(ctx, existing.ID); err == nil {
					diffs = compareDeviceFields(device, fullDevice, mapper)
				}
				result.Skipped = append(result.Skipped, device.Name)
				result.Conflicts = append(result.Conflicts, ConflictInfo{
					DeviceName: device.Name,
					ExistingID: existing.ID,
					LocalID:    id,
					Reason:     "device already exists in Nautobot (use --merge to update)",
					Diffs:      diffs,
				})
			}
		} else {
			// Create new device
			nautobotID, err := e.createDeviceWithID(ctx, device, mapper, result)
			if err != nil {
				if errors.Is(err, ErrDeviceUnclassified) {
					clog.Skipped(msgSkippedUnclassified, device.Name)
					result.Skipped = append(result.Skipped, device.Name)
				} else {
					result.Errors = append(result.Errors, fmt.Sprintf("%s: create error: %v", device.Name, err))
				}
			} else if nautobotID != uuid.Nil {
				createdDeviceIDs[device.Name] = nautobotID
				createdThisSession[nautobotID] = true
				setExternalID(&device.ExternalIDs, externalIDKeyNautobot, nautobotID)
			}
		}
	}

	e.loadDeviceBays(ctx, inventory, createdDeviceIDs, result) // Phase 2b: install child devices into parent bays

	// Phase 3: Create interfaces for devices (bulk batched)
	if err := e.loadInterfaces(ctx, inventory, createdDeviceIDs, result); err != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("interface phase error: %v", err))
	}

	// Phase 4: Create modules from inventory.Modules
	if err := e.loadModules(ctx, inventory, createdDeviceIDs, result); err != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("module phase error: %v", err))
	}

	// Phase 5: Create FRUs (inventory items) from inventory.Frus
	if err := e.loadFrus(ctx, inventory, createdDeviceIDs, result); err != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("fru phase error: %v", err))
	}

	// Phase 6: Create cables (connecting interfaces)
	if inventory.Cables != nil {
		for cableID, cable := range inventory.Cables {
			if cable == nil {
				continue
			}
			if err := e.createCaniCableType(ctx, cableID, cable, inventory, createdDeviceIDs, result); err != nil {
				result.Errors = append(result.Errors, fmt.Sprintf("cable %s: create error: %v", cable.Label, err))
			}
		}
	}

	// Phase 6c: Create VRFs before VLANs and interface enrichment can reference them.
	if err := e.loadVRFs(ctx, inventory, result); err != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("vrf phase error: %v", err))
	}

	// Phase 7: Create VLANs
	createdVLANIDs, err := e.loadVLANs(ctx, inventory, createdLocationIDs, result)
	if err != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("vlan phase error: %v", err))
	}

	// Phase 7b: Enrich interfaces with LAG membership, switchport mode, and
	// untagged/tagged VLAN assignment now that the VLANs exist.
	if err := e.enrichInterfaces(ctx, inventory, createdDeviceIDs, createdVLANIDs, result); err != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("interface enrichment phase error: %v", err))
	}

	// Phase 8: Create Prefixes
	createdPrefixIDs, err := e.loadPrefixes(ctx, inventory, createdLocationIDs, createdVLANIDs, result)
	if err != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("prefix phase error: %v", err))
	}

	// Phase 9: Create IP Addresses
	loadedIPIDs, err := e.loadIPAddresses(ctx, inventory, createdPrefixIDs, createdDeviceIDs, result)
	if err != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("ip address phase error: %v", err))
	}

	// Phase 10: Create relationship associations (assigned_vlans, bmc_device).
	if err := e.loadRelationships(ctx, inventory, createdVLANIDs, result); err != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("relationship phase error: %v", err))
	}

	// Phase 11: Set primary IPs on devices (must follow IP creation in Phase 9).
	if err := e.loadPrimaryIPs(ctx, inventory, loadedIPIDs); err != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("primary IP phase error: %v", err))
	}

	// Print field diffs for skipped devices before the summary
	e.printConflictDiffs(result)

	// Print summary
	e.printLoadSummary(result)

	// Return error if there were any errors
	if len(result.Errors) > 0 {
		return fmt.Errorf("encountered %d errors during sync", len(result.Errors))
	}

	return nil
}

// createDevice creates a new device in Nautobot
func (e *Exporter) createDevice(ctx context.Context, device *devicetypes.CaniDeviceType, mapper *DeviceMapper, result *LoadResult) error {
	req, err := mapper.MapToWritableDeviceRequest(device)
	if err != nil {
		return err
	}
	if err := setRefSlice(&req.Tags, e.Cache.resolveTagRefs(device.Tags)); err != nil {
		return fmt.Errorf("set device tag references: %w", err)
	}
	e.setDevicePlatform(&req.Platform, refID(req.DeviceType.Id), device, nil, result)

	if e.Options.DryRun {
		clog.DryRun("Would create device: %s", device.Name)
		result.Created = append(result.Created, device.Name+suffixDryRun)
		return nil
	}

	resp, err := e.Client.DcimDevicesCreateWithResponse(ctx, &nautobotapi.DcimDevicesCreateParams{}, *req)
	if err != nil {
		return fmt.Errorf(errFmtAPIError, err)
	}

	if resp.StatusCode() != http.StatusCreated && resp.StatusCode() != http.StatusOK {
		body := string(resp.Body)
		if resp.StatusCode() == http.StatusBadRequest && strings.Contains(body, "status") && strings.Contains(body, "Related object not found") {
			return fmt.Errorf("status '%s' does not support dcim.device content type in Nautobot — use a status like Active or Planned instead", device.Status)
		}
		return fmt.Errorf(errFmtUnexpectedStatus, resp.StatusCode(), body)
	}
	recordDroppedCustomFields("device", device.Name, req.CustomFields, resp.Body, result)

	clog.Created("Created device: %s", device.Name)
	result.Created = append(result.Created, device.Name)
	return nil
}

// updateDevice updates an existing device in Nautobot. remote is the device
// Nautobot holds, which decides whether a default platform may fill its own.
func (e *Exporter) updateDevice(ctx context.Context, device *devicetypes.CaniDeviceType, existingID uuid.UUID, remote *nautobotapi.Device, mapper *DeviceMapper, result *LoadResult) error {
	req, err := mapper.MapToPatchRequest(device, existingID)
	if err != nil {
		return err
	}
	e.setDevicePlatform(&req.Platform, mapper.patchedDeviceType(device, remote), device, remote, result)

	if e.Options.DryRun {
		clog.DryRun("Would update device: %s (ID: %s)", device.Name, existingID)
		result.Updated = append(result.Updated, device.Name+suffixDryRun)
		return nil
	}

	resp, err := e.Client.DcimDevicesPartialUpdateWithResponse(ctx, existingID, &nautobotapi.DcimDevicesPartialUpdateParams{}, *req)
	if err != nil {
		return fmt.Errorf(errFmtAPIError, err)
	}

	if resp.StatusCode() != http.StatusOK {
		return fmt.Errorf(errFmtUnexpectedStatus, resp.StatusCode(), string(resp.Body))
	}
	recordDroppedCustomFields("device", device.Name, req.CustomFields, resp.Body, result)

	clog.Changed("Updated device: %s", device.Name)
	result.Updated = append(result.Updated, device.Name)
	return nil
}

// createRack creates a new rack in Nautobot
func (e *Exporter) createRack(ctx context.Context, device *devicetypes.CaniDeviceType, mapper *DeviceMapper, result *LoadResult) error {
	req, err := mapper.MapToWritableRackRequest(device)
	if err != nil {
		return err
	}
	if err := setRefSlice(&req.Tags, e.Cache.resolveTagRefs(device.Tags)); err != nil {
		return fmt.Errorf("set rack tag references: %w", err)
	}

	if e.Options.DryRun {
		clog.DryRun("Would create rack: %s", device.Name)
		result.RacksCreated = append(result.RacksCreated, device.Name+suffixDryRun)
		return nil
	}

	resp, err := e.Client.DcimRacksCreateWithResponse(ctx, &nautobotapi.DcimRacksCreateParams{}, *req)
	if err != nil {
		return fmt.Errorf(errFmtAPIError, err)
	}

	if resp.StatusCode() != http.StatusCreated && resp.StatusCode() != http.StatusOK {
		return fmt.Errorf(errFmtUnexpectedStatus, resp.StatusCode(), string(resp.Body))
	}
	recordDroppedCustomFields("rack", device.Name, req.CustomFields, resp.Body, result)

	clog.Created("Created rack: %s", device.Name)
	result.RacksCreated = append(result.RacksCreated, device.Name)
	return nil
}

// createRackFromCaniRack creates a new rack in Nautobot from a CaniRackType
func (e *Exporter) createRackFromCaniRack(ctx context.Context, rack *devicetypes.CaniRackType, inventory *devicetypes.Inventory, mapper *DeviceMapper, result *LoadResult) (uuid.UUID, error) {
	// Resolve location - prefer rack-level UUID, fall back to provider default.
	// If the location's type doesn't allow racks, walk down the tree to find
	// the deepest descendant that does.
	locationName := e.Options.DefaultLocation
	if rack.Location != uuid.Nil {
		resolved := resolveContentLocation(rack.Location, "rack", inventory)
		if resolved != "" {
			locationName = resolved
		}
	}
	if locationName == "" {
		return uuid.Nil, fmt.Errorf("rack %s has no location that accepts racks (set one with 'cani update rack --location' or use --default-location)", rack.Name)
	}

	// Inventory locations were created in Phase 0b, so a miss here means the
	// name is not in Nautobot; never invent a location to stand in for it.
	location, err := e.Cache.GetLocation(locationName)
	if err != nil || location == nil {
		return uuid.Nil, fmt.Errorf("location %q for rack %s not found in Nautobot", locationName, rack.Name)
	}

	// Resolve status
	statusName := rack.Status
	if statusName == "" {
		statusName = e.Options.DefaultStatus
	}
	if statusName == "" {
		statusName = "Active"
	}
	status, err := e.Cache.GetStatusFor(statusName, contentTypeRack)
	if err != nil {
		return uuid.Nil, fmt.Errorf("failed to resolve status %q: %w", statusName, err)
	}

	// Build the request
	uHeight := rack.UHeight
	if uHeight == 0 {
		uHeight = 48 // default to 48U
	}

	req := nautobotapi.WritableRackRequest{
		Name:    rack.Name,
		UHeight: &uHeight,
	}
	if err := setRefID(&req.Location, location.ID); err != nil {
		return uuid.Nil, fmt.Errorf("set rack location reference: %w", err)
	}
	if err := setRefID(&req.Status, status.ID); err != nil {
		return uuid.Nil, fmt.Errorf("set rack status reference: %w", err)
	}
	if err := setRefSlice(&req.Tags, e.Cache.resolveTagRefs(rack.Tags)); err != nil {
		return uuid.Nil, fmt.Errorf("set rack tag references: %w", err)
	}
	e.setRackRole(&req, rack, result)

	// Map OuterWidth, OuterDepth, and OuterUnit if present.
	if rack.OuterWidth > 0 {
		ow := rack.OuterWidth
		req.OuterWidth = &ow
	}
	if rack.OuterDepth > 0 {
		od := rack.OuterDepth
		req.OuterDepth = &od
	}
	if rack.OuterWidth > 0 || rack.OuterDepth > 0 {
		unit := &nautobotapi.WritableRackRequest_OuterUnit{}
		switch rack.OuterUnit {
		case "mm":
			_ = unit.FromOuterUnitEnum(nautobotapi.OuterUnitEnumMm)
		case "in":
			_ = unit.FromOuterUnitEnum(nautobotapi.OuterUnitEnumIn)
		default:
			_ = unit.FromOuterUnitEnum(nautobotapi.OuterUnitEnumMm) // default to mm
		}
		req.OuterUnit = unit
	}
	if rack.Comments != "" {
		req.Comments = &rack.Comments
	}

	// Map Width (rail-to-rail, enum: 10, 19, 21, 23)
	if rack.Width != "" {
		if w, err := strconv.Atoi(rack.Width); err == nil {
			we := nautobotapi.WidthEnum(w)
			req.Width = &we
		}
	}

	// Map RackType (enum: 2-post-frame, 4-post-cabinet, etc.)
	if rack.RackType != "" {
		rt := &nautobotapi.WritableRackRequest_Type{}
		if err := rt.FromRackTypeChoices(nautobotapi.RackTypeChoices(rack.RackType)); err == nil {
			req.Type = rt
		}
	}

	// Map scalar optional fields
	if rack.FacilityId != "" {
		req.FacilityId = &rack.FacilityId
	}
	if rack.Serial != "" {
		req.Serial = &rack.Serial
	}
	if rack.AssetTag != "" {
		req.AssetTag = &rack.AssetTag
	}
	if rack.DescUnits {
		req.DescUnits = &rack.DescUnits
	}
	req.CustomFields = e.customFields().payload("rack", rack.Name, &rack.ObjectMeta)

	if e.Options.DryRun {
		clog.DryRun("Would create rack: %s", rack.Name)
		result.RacksCreated = append(result.RacksCreated, rack.Name+suffixDryRun)
		return uuid.Nil, nil
	}

	resp, err := e.Client.DcimRacksCreateWithResponse(ctx, &nautobotapi.DcimRacksCreateParams{}, req)
	if err != nil {
		return uuid.Nil, fmt.Errorf(errFmtAPIError, err)
	}

	if resp.StatusCode() != http.StatusCreated && resp.StatusCode() != http.StatusOK {
		return uuid.Nil, fmt.Errorf(errFmtUnexpectedStatus, resp.StatusCode(), string(resp.Body))
	}
	recordDroppedCustomFields("rack", rack.Name, req.CustomFields, resp.Body, result)

	var nautobotID uuid.UUID
	if resp.JSON201 != nil && resp.JSON201.Id != nil {
		nautobotID = *resp.JSON201.Id
	}

	clog.Created("Created rack: %s (ID: %s)", rack.Name, nautobotID)
	result.RacksCreated = append(result.RacksCreated, rack.Name)
	return nautobotID, nil
}

// pruneStaleDeviceID removes a stored Nautobot UUID from the device when that
// UUID no longer exists in Nautobot (e.g. the device was deleted or Nautobot
// was rebuilt).  Clearing it lets the caller fall through to name-based
// resolution instead of trusting a dead ID.
func (e *Exporter) pruneStaleDeviceID(ctx context.Context, device *devicetypes.CaniDeviceType) {
	nid, ok := device.ExternalIDs[externalIDKeyNautobot]
	if !ok || nid == uuid.Nil {
		return
	}
	if exists, err := e.deviceExistsByID(ctx, nid); err == nil && !exists {
		clog.Warn("Stored Nautobot ID %s for %q no longer exists; re-resolving by name", nid, device.Name)
		delete(device.ExternalIDs, externalIDKeyNautobot)
	}
}

// deviceExistsByID reports whether a device with the given ID currently exists
// in Nautobot.  A definitive 404 returns (false, nil); a transient failure
// (network, auth, 5xx) returns (false, err) so callers do not mistake a
// momentary error for a deleted device.
func (e *Exporter) deviceExistsByID(ctx context.Context, id uuid.UUID) (bool, error) {
	resp, err := e.Client.DcimDevicesRetrieveWithResponse(ctx, id, &nautobotapi.DcimDevicesRetrieveParams{})
	if err != nil {
		return false, fmt.Errorf(errFmtAPIError, err)
	}
	switch resp.StatusCode() {
	case http.StatusOK:
		return true, nil
	case http.StatusNotFound:
		return false, nil
	default:
		return false, fmt.Errorf("unexpected status %d checking device %s", resp.StatusCode(), id)
	}
}

// createDeviceWithID creates a new device in Nautobot and returns its Nautobot UUID
func (e *Exporter) createDeviceWithID(ctx context.Context, device *devicetypes.CaniDeviceType, mapper *DeviceMapper, result *LoadResult) (uuid.UUID, error) {
	req, err := mapper.MapToWritableDeviceRequest(device)
	if err != nil {
		return uuid.Nil, err
	}
	if err := setRefSlice(&req.Tags, e.Cache.resolveTagRefs(device.Tags)); err != nil {
		return uuid.Nil, fmt.Errorf("set device tag references: %w", err)
	}
	e.setDevicePlatform(&req.Platform, refID(req.DeviceType.Id), device, nil, result)

	if e.Options.DryRun {
		clog.DryRun("Would create device: %s", device.Name)
		result.Created = append(result.Created, device.Name+suffixDryRun)
		e.Cache.PlanDevice(device.Name)
		return uuid.Nil, nil
	}

	resp, err := e.Client.DcimDevicesCreateWithResponse(ctx, &nautobotapi.DcimDevicesCreateParams{}, *req)
	if err != nil {
		return uuid.Nil, fmt.Errorf(errFmtAPIError, err)
	}

	if resp.StatusCode() != http.StatusCreated && resp.StatusCode() != http.StatusOK {
		body := string(resp.Body)
		if resp.StatusCode() == http.StatusBadRequest && strings.Contains(body, "status") && strings.Contains(body, "Related object not found") {
			return uuid.Nil, fmt.Errorf("status '%s' does not support dcim.device content type in Nautobot — use a status like Active or Planned instead", device.Status)
		}
		return uuid.Nil, fmt.Errorf(errFmtUnexpectedStatus, resp.StatusCode(), body)
	}

	// Parse response to get the created device's ID
	var nautobotID uuid.UUID
	if resp.JSON201 != nil && resp.JSON201.Id != nil {
		nautobotID = *resp.JSON201.Id
	}
	recordDroppedCustomFields("device", device.Name, req.CustomFields, resp.Body, result)

	clog.Created("Created device: %s (ID: %s)", device.Name, nautobotID)
	result.Created = append(result.Created, device.Name)
	return nautobotID, nil
}

// interfaceSpec describes an interface to create
type interfaceSpec struct {
	Name         string
	Type         string   // 1000base-t, 10gbase-x-sfpp, etc.
	Speed        int      // Speed in Kbps
	Role         string   // Interface role name (e.g. "management", "hsn")
	MgmtOnly     bool     // Out-of-band management-only interface (Nautobot mgmt_only)
	Mac          string   // MAC address (Nautobot mac_address)
	Label        string   // Physical label (Nautobot label)
	Tags         []string // Tag names to attach (Nautobot tags)
	Lag          string   // Parent LAG interface name (Nautobot lag)
	Mode         string   // Switchport mode: access, tagged, tagged-all
	UntaggedVLAN int      // Untagged (native) VLAN ID
	TaggedVLANs  []int    // Tagged VLAN IDs
	VRF          string   // VRF name (Nautobot vrf)
	Description  string   // Interface description
}

// getDeviceInterfaceSpecs returns interface specifications based on device type.
// It first tries to use the device's instantiated interfaces (from device type library),
// falling back to hardcoded defaults if no interfaces are defined.
func getDeviceInterfaceSpecs(device *devicetypes.CaniDeviceType) []interfaceSpec {
	var specs []interfaceSpec

	// If device has instantiated interfaces from the device type library, use those
	if len(device.Interfaces) > 0 {
		for _, iface := range device.Interfaces {
			specs = append(specs, specFromInterface(iface))
		}
		return specs
	}

	// Fallback: Determine interface set based on hardware type and model
	switch devicetypes.Type(string(device.Type)) {
	case devicetypes.Blade, devicetypes.Node:
		// ProLiant servers typically have iLO + 4 Ethernet + optional IB
		specs = append(specs, interfaceSpec{Name: "iLO", Type: ifaceType1000BaseT, Speed: 1000000, MgmtOnly: true})
		for i := 0; i < 4; i++ {
			specs = append(specs, interfaceSpec{Name: fmt.Sprintf("eth%d", i), Type: ifaceType1000BaseT, Speed: 1000000})
		}
		// Check for InfiniBand adapters in metadata or model
		if containsInfiniband(device) {
			specs = append(specs, interfaceSpec{Name: "ib0", Type: ifaceTypeInfinibandHDR, Speed: 200000000})
			specs = append(specs, interfaceSpec{Name: "ib1", Type: ifaceTypeInfinibandHDR, Speed: 200000000})
		}

	case devicetypes.MgmtSwitch:
		// Management switches - use Aruba 2930F as template
		specs = append(specs, interfaceSpec{Name: "mgmt0", Type: ifaceType1000BaseT, Speed: 1000000, MgmtOnly: true})
		for i := 1; i <= 48; i++ {
			specs = append(specs, interfaceSpec{Name: fmt.Sprintf("port%d", i), Type: ifaceType1000BaseT, Speed: 1000000})
		}
		for i := 1; i <= 4; i++ {
			specs = append(specs, interfaceSpec{Name: fmt.Sprintf("sfp%d", i), Type: ifaceType10GBaseXSFPP, Speed: 10000000})
		}

	case devicetypes.HSNSwitch:
		// InfiniBand NDR switches
		specs = append(specs, interfaceSpec{Name: "mgmt0", Type: ifaceType1000BaseT, Speed: 1000000, MgmtOnly: true})
		for i := 1; i <= 64; i++ {
			specs = append(specs, interfaceSpec{Name: fmt.Sprintf("osfp%d", i), Type: ifaceTypeInfinibandNDR, Speed: 400000000})
		}

	case devicetypes.CabinetPDU:
		// PDUs just have management interface
		specs = append(specs, interfaceSpec{Name: "mgmt0", Type: ifaceType100BaseTX, Speed: 100000, MgmtOnly: true})
	}

	return specs
}

// containsInfiniband checks if device has InfiniBand adapters
func containsInfiniband(device *devicetypes.CaniDeviceType) bool {
	// Check model name
	modelLower := strings.ToLower(device.Model)
	if strings.Contains(modelLower, "infiniband") || strings.Contains(modelLower, "ndr") ||
		strings.Contains(modelLower, "hdr") || strings.Contains(modelLower, "mcx") {
		return true
	}
	// Could also check children for NIC modules
	return false
}

// getSpeedForType returns the speed in Kbps for a given interface type
func getSpeedForType(ifaceType string) int {
	switch ifaceType {
	case ifaceType100BaseTX:
		return 100000
	case ifaceType1000BaseT:
		return 1000000
	case ifaceType10GBaseXSFPP:
		return 10000000
	case ifaceType25GBaseXSFP28:
		return 25000000
	case ifaceType40GBaseXQSFPP:
		return 40000000
	case ifaceType100GBaseXQSFP28:
		return 100000000
	case ifaceType200GBaseXQSFP56, ifaceTypeInfinibandHDR:
		return 200000000
	case ifaceType400GBaseXOSFP, "400gbase-x-qsfpdd", ifaceTypeInfinibandNDR:
		return 400000000
	default:
		return 1000000 // Default 1Gbps
	}
}

func (e *Exporter) printConflictDiffs(result *LoadResult) {
	hasAnyDiffs := false
	for _, c := range result.Conflicts {
		if len(c.Diffs) > 0 {
			hasAnyDiffs = true
			break
		}
	}
	if !hasAnyDiffs {
		return
	}

	clog.Header("\n=== Devices with pending changes (use --merge to apply) ===")
	for _, c := range result.Conflicts {
		printDeviceDiffs(c.DeviceName, c.Diffs)
	}
}

// printLoadSummary prints a summary of the load operation
func (e *Exporter) printLoadSummary(result *LoadResult) {
	clog.Header("\n=== Nautobot Sync Summary ===")

	// Locations
	if len(result.LocationsCreated) > 0 {
		clog.Created("Created locations: %d", len(result.LocationsCreated))
		for _, name := range result.LocationsCreated {
			clog.SummaryCreated("%s", name)
		}
	}
	if len(result.LocationsUpdated) > 0 {
		clog.Changed("Updated locations: %d", len(result.LocationsUpdated))
	}
	if len(result.LocationsSkipped) > 0 {
		clog.Skipped("Skipped locations (already exist): %d", len(result.LocationsSkipped))
	}

	// Racks
	if len(result.RacksCreated) > 0 {
		clog.Created("Created racks: %d", len(result.RacksCreated))
		for _, name := range result.RacksCreated {
			clog.SummaryCreated("%s", name)
		}
	}
	if result.RacksSkipped > 0 {
		clog.Skipped("Skipped racks (already exist): %d", result.RacksSkipped)
	}
	if result.RackRolesSkipped > 0 {
		clog.Warn("Rack roles not sent (no role in Nautobot that racks may use): %d", result.RackRolesSkipped)
	}
	printPlatformSummary(result)

	// Devices
	if len(result.Created) > 0 {
		clog.Created("Created devices: %d", len(result.Created))
		for _, name := range result.Created {
			clog.SummaryCreated("%s", name)
		}
	}
	if len(result.Updated) > 0 {
		clog.Changed("Updated devices: %d", len(result.Updated))
		for _, name := range result.Updated {
			clog.SummaryChanged("%s", name)
		}
	}
	if len(result.Skipped) > 0 {
		clog.Skipped("Skipped devices (conflicts): %d", len(result.Skipped))
		for _, conflict := range result.Conflicts {
			if len(conflict.Diffs) > 0 {
				clog.SummaryChanged("%s: %d field(s) would change (use --merge to update)", conflict.DeviceName, len(conflict.Diffs))
			} else {
				clog.SummarySkipped("%s: up to date", conflict.DeviceName)
			}
		}
	}

	// Interfaces
	if result.IfacesCreated > 0 {
		clog.Created("Created interfaces: %d", result.IfacesCreated)
	}
	if result.IfacesSkipped > 0 {
		clog.Skipped("Skipped interfaces (already exist): %d", result.IfacesSkipped)
	}
	if result.IfacesUnsupported > 0 {
		clog.Warn("Skipped interfaces (type not in Nautobot): %d", result.IfacesUnsupported)
	}
	if result.IfacesUnresolvedRefs > 0 {
		clog.Warn("Unresolved interface references skipped during enrichment: %d", result.IfacesUnresolvedRefs)
	}
	if result.CustomFieldsDropped > 0 {
		clog.Warn("Custom field values not accepted by Nautobot (no definition for the object type): %d", result.CustomFieldsDropped)
	}

	// Modules and device bays
	printModuleSummary(result)
	printDeviceBaySummary(result)

	// Inventory items (FRUs)
	if result.FrusCreated > 0 {
		clog.Created("Created inventory items: %d", result.FrusCreated)
	}
	if result.FrusSkipped > 0 {
		clog.Skipped("Skipped inventory items (already exist): %d", result.FrusSkipped)
	}

	// Cables
	if result.CablesCreated > 0 {
		clog.Created("Created cables: %d", result.CablesCreated)
	}
	if result.CablesSkipped > 0 {
		clog.Skipped("Skipped cables (already exist): %d", result.CablesSkipped)
	}
	if result.CablesConflicted > 0 {
		clog.Skipped("Skipped cables (interface already cabled): %d", result.CablesConflicted)
	}

	// VLANs
	if result.VLANsCreated > 0 {
		clog.Created("Created VLANs: %d", result.VLANsCreated)
	}
	if result.VLANsUpdated > 0 {
		clog.Changed("Updated VLANs: %d", result.VLANsUpdated)
	}
	if result.VLANsSkipped > 0 {
		clog.Skipped("Skipped VLANs (already exist): %d", result.VLANsSkipped)
	}

	// Prefixes
	if result.PrefixesCreated > 0 {
		clog.Created("Created prefixes: %d", result.PrefixesCreated)
	}
	if result.PrefixesSkipped > 0 {
		clog.Skipped("Skipped prefixes (already exist): %d", result.PrefixesSkipped)
	}

	// IP Addresses
	if result.IPAddressesCreated > 0 {
		clog.Created("Created IP addresses: %d", result.IPAddressesCreated)
	}
	if result.IPAddressesSkipped > 0 {
		clog.Skipped("Skipped IP addresses (already exist): %d", result.IPAddressesSkipped)
	}
	if result.IPAssignmentsCreated > 0 {
		clog.Created("Created IP address assignments: %d", result.IPAssignmentsCreated)
	}
	if result.IPAssignmentsSkipped > 0 {
		clog.Skipped("Skipped IP address assignments (already exist): %d", result.IPAssignmentsSkipped)
	}

	// Errors
	if len(result.Errors) > 0 {
		clog.Error("Errors: %d", len(result.Errors))
		for _, errMsg := range result.Errors {
			clog.SummaryError("%s", errMsg)
		}
	}
	printLossyExportWarning(result)
}
