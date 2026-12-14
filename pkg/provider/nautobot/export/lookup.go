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
	"context"
	"sync"

	openapi_types "github.com/Cray-HPE/cani/internal/openapi/types"
	"github.com/google/uuid"
)

// Nautobot content-type identifiers used when assigning statuses and roles.
const (
	contentTypeDevice        = "dcim.device"
	contentTypeRack          = "dcim.rack"
	contentTypeLocation      = "dcim.location"
	contentTypeModule        = "dcim.module"
	contentTypeInterface     = "dcim.interface"
	contentTypeInventoryItem = "dcim.inventoryitem"
	contentTypeCable         = "dcim.cable"
	contentTypePrefix        = "ipam.prefix"
	contentTypeIPAddress     = "ipam.ipaddress"
	contentTypeVLAN          = "ipam.vlan"
	contentTypeVRF           = "ipam.vrf"
)

// taggableContentTypes lists the Nautobot object types cani attaches tags to:
// devices, racks, interfaces, and inventory items (FRUs). A tag must advertise
// these content types or Nautobot rejects the assignment with "Related object
// not found using the provided attributes".
func taggableContentTypes() []string {
	return []string{contentTypeDevice, contentTypeRack, contentTypeInterface, contentTypeInventoryItem}
}

// missingContentTypes returns the entries in required that are absent from
// existing, preserving the order given in required.
func missingContentTypes(existing, required []string) []string {
	have := make(map[string]bool, len(existing))
	for _, ct := range existing {
		have[ct] = true
	}
	var missing []string
	for _, ct := range required {
		if !have[ct] {
			missing = append(missing, ct)
		}
	}
	return missing
}

// CachedItem represents a cached Nautobot object with its ID and display name
type CachedItem struct {
	ID      uuid.UUID
	Name    string
	Slug    string
	Display string
	CableID uuid.UUID       // For interfaces: the ID of the attached cable (if any)
	Iface   *interfaceState // For interfaces: the fields --merge compares before a PATCH
	Planned bool            // Set when a dry run stands in for an object it would create
	// For roles and statuses: the content types Nautobot listed when the
	// object was last read or written; nil when it was cached without them.
	ContentTypes []string
}

// toUUID converts an openapi_types.UUID pointer to uuid.UUID
func toUUID(id *openapi_types.UUID) uuid.UUID {
	if id == nil {
		return uuid.Nil
	}
	return uuid.UUID(*id)
}

// LookupCache provides cached lookups for Nautobot reference objects
// All lookups are cached in memory to avoid repeated API calls during a session
type LookupCache struct {
	client *NautobotClient
	ctx    context.Context

	// Caches for different object types
	deviceTypes          map[string]*CachedItem  // keyed by slug
	locations            map[string]*CachedItem  // keyed by name
	statuses             map[string]*CachedItem  // keyed by name
	roles                map[string]*CachedItem  // keyed by name
	devices              map[string]*CachedItem  // keyed by name
	plannedDevices       map[string]bool         // devices a dry run would create, by name
	exportedModules      map[uuid.UUID]uuid.UUID // modules this run created or found, inventory ID -> Nautobot ID
	plannedModules       map[uuid.UUID]bool      // modules a dry run would create, by inventory ID
	manufacturers        map[string]*CachedItem  // keyed by name
	platforms            map[string]*CachedItem  // keyed by name
	platformLimits       map[uuid.UUID]uuid.UUID // platform ID -> the manufacturer Nautobot limits it to
	deviceTypeMakers     map[uuid.UUID]uuid.UUID // device type ID -> its manufacturer, read to check a limit
	interfaces           map[string]*CachedItem  // keyed by "deviceID:ifaceName"
	interfacesPrefetched map[uuid.UUID]bool      // tracks devices whose interfaces have been prefetched
	tags                 map[string]*CachedItem  // keyed by name

	// IPAM caches. Prefixes, addresses and VRFs are keyed by scopedKey, so the
	// same CIDR, host or name in two namespaces stays distinct.
	namespaces  map[string]*CachedItem           // keyed by name
	vlans       map[string]*CachedItem           // keyed by "vid:locationName"
	prefixes    map[ipamKey]*CachedItem          // keyed by namespace and CIDR
	ipAddresses map[ipamKey]*CachedItem          // keyed by namespace and host
	vrfs        map[ipamKey]*CachedItem          // keyed by namespace and name
	vrfsByName  map[string][]ipamKey             // VRF name -> the keys that carry it
	vrfPrefixes map[uuid.UUID]map[uuid.UUID]bool // VRF ID -> IDs of the prefixes assigned to it, once listed

	// Mutexes for thread-safe access
	deviceTypesMu   sync.RWMutex
	locationsMu     sync.RWMutex
	statusesMu      sync.RWMutex
	rolesMu         sync.RWMutex
	devicesMu       sync.RWMutex
	modulesMu       sync.RWMutex
	manufacturersMu sync.RWMutex
	platformsMu     sync.RWMutex
	interfacesMu    sync.RWMutex
	tagsMu          sync.RWMutex
	namespacesMu    sync.RWMutex
	vlansMu         sync.RWMutex
	prefixesMu      sync.RWMutex
	ipAddressesMu   sync.RWMutex
	vrfsMu          sync.RWMutex

	// Track if full list has been fetched
	deviceTypesLoaded bool
	locationsLoaded   bool
	statusesLoaded    bool
	rolesLoaded       bool

	// Options for auto-creation
	createDeviceTypes   bool
	createLocationTypes bool
	createStatuses      bool
	createRoles         bool
	createLocations     bool
	createPlatforms     bool

	// dryRun plans every write the cache would make on its own instead of
	// issuing it.
	dryRun bool
}

// NewLookupCache creates a new lookup cache for the given client
func NewLookupCache(client *NautobotClient) *LookupCache {
	return &LookupCache{
		client:               client,
		ctx:                  context.Background(),
		deviceTypes:          make(map[string]*CachedItem),
		locations:            make(map[string]*CachedItem),
		statuses:             make(map[string]*CachedItem),
		roles:                make(map[string]*CachedItem),
		devices:              make(map[string]*CachedItem),
		plannedDevices:       make(map[string]bool),
		exportedModules:      make(map[uuid.UUID]uuid.UUID),
		plannedModules:       make(map[uuid.UUID]bool),
		manufacturers:        make(map[string]*CachedItem),
		platforms:            make(map[string]*CachedItem),
		platformLimits:       make(map[uuid.UUID]uuid.UUID),
		deviceTypeMakers:     make(map[uuid.UUID]uuid.UUID),
		interfaces:           make(map[string]*CachedItem),
		interfacesPrefetched: make(map[uuid.UUID]bool),
		tags:                 make(map[string]*CachedItem),
		namespaces:           make(map[string]*CachedItem),
		vlans:                make(map[string]*CachedItem),
		prefixes:             make(map[ipamKey]*CachedItem),
		ipAddresses:          make(map[ipamKey]*CachedItem),
		vrfs:                 make(map[ipamKey]*CachedItem),
		vrfsByName:           make(map[string][]ipamKey),
		vrfPrefixes:          make(map[uuid.UUID]map[uuid.UUID]bool),
	}
}

// SetContext sets the context for API calls
func (c *LookupCache) SetContext(ctx context.Context) {
	c.ctx = ctx
}

// SetDryRun makes the cache plan, rather than issue, the writes it makes on
// its own: auto-created reference data and content-type reconciliation.
func (c *LookupCache) SetDryRun(dryRun bool) {
	c.dryRun = dryRun
}

// plannedCreate logs a create a dry run skips and returns a placeholder with a
// nil ID in its place, marked Planned.
func plannedCreate(kind, name string) *CachedItem {
	clog.DryRun("Would create %s: %s", kind, name)
	return &CachedItem{Name: name, Display: name, Planned: true}
}

// plannedContentTypes logs a content-type update a dry run skips and returns
// the object unchanged.
func plannedContentTypes(kind string, id uuid.UUID, name string, contentTypes []string) *CachedItem {
	clog.DryRun("Would set %s %s content types to: %v", kind, name, contentTypes)
	return &CachedItem{ID: id, Name: name, Display: name}
}

// SetCreateDeviceTypes enables or disables auto-creation of device types
func (c *LookupCache) SetCreateDeviceTypes(create bool) {
	c.createDeviceTypes = create
}

// SetCreateStatuses enables or disables auto-creation of statuses
func (c *LookupCache) SetCreateStatuses(create bool) {
	c.createStatuses = create
}

// SetCreateRoles enables or disables auto-creation of roles
func (c *LookupCache) SetCreateRoles(create bool) {
	c.createRoles = create
}

// SetCreateLocations enables or disables auto-creation of locations
func (c *LookupCache) SetCreateLocations(create bool) {
	c.createLocations = create
}

// SetCreateLocationTypes enables or disables auto-creation of location types
func (c *LookupCache) SetCreateLocationTypes(create bool) {
	c.createLocationTypes = create
}

// SetCreateModuleTypes enables or disables auto-creation of module types
func (c *LookupCache) SetCreateModuleTypes(create bool) {
	// Module type creation is gated at the Exporter.Options level,
	// but this setter is provided for symmetry with the other flags.
}
