# CANI Inventory ↔ Nautobot 3.x Mapping Guide

This document is the authoritative developer reference for how CANI's `Inventory` struct and its DCIM, interface, IPAM, and metadata collections map to Nautobot 3.x API objects. It covers the current export implementation, relationship model, and improvement recommendations.

---

## 1. Overview

The `Inventory` struct (`pkg/devicetypes/inventory.go`) holds datastore identity, provider context, eleven UUID-keyed object maps, and metadata definitions:

```go
type Inventory struct {
     SchemaVersion string
     Provider      string

     Locations  map[uuid.UUID]*CaniLocationType
     Racks      map[uuid.UUID]*CaniRackType
     Devices    map[uuid.UUID]*CaniDeviceType
     Modules    map[uuid.UUID]*CaniModuleType
     Cables     map[uuid.UUID]*CaniCableType
     Frus       map[uuid.UUID]*CaniFruType
     Interfaces map[uuid.UUID]*CaniInterface

     Prefixes    map[uuid.UUID]*CaniPrefix
     IPAddresses map[uuid.UUID]*CaniIPAddress
     VLANs       map[uuid.UUID]*CaniVLAN
     VRFs        map[uuid.UUID]*CaniVRF

     Metadata *InventoryMetadata
}
```

The concrete struct also maintains an unexported, non-serialized `pkIndex` cache for provider-key device lookups.

Each DCIM and IPAM `Cani*Type` implements the `CaniType` interface (`Validate()`, `GetID()`, `GetSlug()`, `GetStatus()`). Provider transforms are merged atomically by `Inventory.MergeTransformResult()`: the inventory and transform output are cloned, natural-key matches retain canonical inventory UUIDs, all persisted foreign keys are remapped, IPAM parents are derived, and the live inventory is replaced only after relationship validation succeeds.

**Current export coverage:**

| Inventory Map | Nautobot Object(s) | Coverage | Export Path |
|---|---|---|---|
| `Locations` | `Location` + `LocationType` | ~70% | `loadLocations()` in `load_locations.go` |
| `Racks` | `Rack` | ~50% | `createRackFromCaniRack()` in `load.go` |
| `Devices` | `Device` + `DeviceType` | ~80% | `MapToWritableDeviceRequest()` in `mapper.go` |
| `Modules` | `Module` + `ModuleType` + `ModuleBay` | ~60% | `loadModules()` in `load_modules.go` |
| `Cables` | `Cable` | ~75% | `createCaniCableType()` in `load.go` |
| `Frus` | `InventoryItem` | ~60% | `loadFrus()` in `load_frus.go` |
| `VLANs` | `VLAN` + `VLANLocationAssignment` | Import + Export | `loadVLANs()` in `load_vlans.go` |
| `Prefixes` | `Prefix` + `PrefixLocationAssignment` + `VRFPrefixAssignment` | Import + Export | `loadPrefixes()` in `load_prefixes.go`; memberships in `load_vrf_prefix_assignments.go` |
| `IPAddresses` | `IPAddress` | Import + Export | `loadIPAddresses()` in `load_ipaddresses.go` |
| `VRFs` | `VRF` + `VRFDeviceAssignment` | Import + Export | `loadVRFs()` in `load_vrfs.go` |
| (scope) | `Namespace` | Import + Export | `Namespace` fields on prefixes, addresses and VRFs (empty means `Global`); import resolves each reference to its name (`FetchNamespaces()`; `ScopeVRFs()`, `ScopePrefixes()` and `ScopeIPAddresses()` in `transform/map_ipam_scope.go`); export resolves each object's namespace by name and creates a missing one on a real run (`ensureNamespace()` in `lookup_namespace.go`; a dry run plans it) |

---

## 2. Type-by-Type Field Mapping

Status legend:

- **Mapped** — field is exported to Nautobot
- **Partial** — exported with caveats (see notes)
- **Not Mapped** — field exists on both sides but is not wired in the export
- **Not Exported** — entire type has no export path
- **Cani-Internal** — no Nautobot equivalent; exists for internal hierarchy or validation
- **Legacy** — kept only so migration can fold it and validation and export can report it; never exported

### 2.1 `CaniLocationType` → Nautobot `Location`

Source: `pkg/devicetypes/cani_location_types.go`

Locations are **exported as first-class objects** in Phase 0. `loadLocations()` in `export/load_locations.go` performs a topological sort (BFS from roots) to ensure parents are created before children. The `LocationType` field on each `CaniLocationType` is resolved as a Nautobot `LocationType` FK. Although normal model validation requires this field, export defaults an empty value to `"Site"` for backward compatibility with legacy or externally constructed inventories. Created locations are cached for downstream rack/device FK resolution.

**Location-type naming rule.** `LocationType` holds the cani key, which is the slug of a registered `LocationTypeDefinition` (`dc`, `level`, `section`). Export creates or looks up the Nautobot `LocationType` by the definition's display name (`dc` → "Data Center"), so Nautobot shows human-readable type names. Import reverses this: `BuildLocationTypeKeyMap()` in `transform/map_location_types.go` maps each Nautobot type back to the registered key by display name or slug (case-insensitive), and slugifies the name (`"Campus Building"` → `campus-building`) for types cani has no definition for. A location therefore round-trips with its original key rather than an API URL.

**Placement resolution.** A definition with an empty `content_types` list (`dc`, `level`) is a container for other locations and holds no racks or devices itself; `resolveContentLocation()` descends to the deepest child whose type lists the content type (`section`). When no such location exists for a rack or device, and no `--default-location` is configured, export fails with an actionable error naming the object. It never invents a location.

| Cani Field | Go Type | Nautobot Field | Status | Notes |
|---|---|---|---|---|
| `ID` | `uuid.UUID` | — | Cani-Internal | Primary key |
| `Name` | `string` | `Location.Name` | **Mapped** | |
| `Slug` | `string` | — | Cani-Internal | Library/lookup key |
| `LocationType` | `string` | `Location.LocationType` (FK) | **Mapped** | Cani key (definition slug); exported by the definition's display name and mapped back to the key on import. Defaults to `"Site"` if empty |
| `Parent` | `uuid.UUID` | `Location.Parent` (FK) | **Mapped** | Topological sort ensures parent exists first |
| `Children` | `[]uuid.UUID` | — | Cani-Internal | Rebuilt from `Parent` at load time |
| `Racks` | `[]uuid.UUID` | — | Cani-Internal | Rebuilt from `CaniRackType.Location` |
| `Nestable` | `bool` | — | Cani-Internal | Location-type definition hint; export resolves the registered definition by `LocationType` |
| `ContentTypes` | `[]string` | — | Cani-Internal | Controls placement resolution for racks, devices, and modules |
| `Status` | `string` | `Location.Status` (FK) | **Mapped** | Falls back to provider default. Resolved for `dcim.location` (§5, Statuses) |
| `Role` | `string` | — | Cani-Internal | Nautobot 3.x Location has no role field |
| `Facility` | `string` | `Location.Facility` | **Mapped** | Mapped when non-empty |
| `Description` | `string` | `Location.Description` | **Mapped** | Mapped when non-empty |
| `PhysicalAddress` | `string` | `Location.PhysicalAddress` | **Mapped** | Mapped when non-empty |
| `ShippingAddress` | `string` | `Location.ShippingAddress` | **Mapped** | Mapped when non-empty |
| `Latitude` | `string` | `Location.Latitude` | **Mapped** | Parsed to float64 |
| `Longitude` | `string` | `Location.Longitude` | **Mapped** | Parsed to float64 |
| `ContactName` | `string` | `Location.ContactName` | **Mapped** | Mapped when non-empty |
| `ContactPhone` | `string` | `Location.ContactPhone` | **Mapped** | Mapped when non-empty |
| `ContactEmail` | `string` | `Location.ContactEmail` | **Mapped** | Mapped when non-empty |
| `TimeZone` | `string` | `Location.TimeZone` | **Mapped** | Mapped when non-empty |
| `Asn` | `*int64` | `Location.Asn` | **Mapped** | Mapped when non-nil |
| `Comments` | `string` | `Location.Comments` | **Mapped** | Mapped when non-empty |
| `Tenant` | `string` | `Location.Tenant` (FK) | Not Mapped | |
| `Tags` | `[]string` | `Location.Tags` | Partial | Import resolves tag names through the tag catalog (`LinkTags`); export does not send them |
| `CustomFields` | `map[string]any` | `Location.CustomFields` | **Mapped** | One projection for every write (`customFieldProjection`): the object's custom fields as they are, plus any provider-metadata key `export.provider_metadata_fields` lists; `false`, `0` and `""` are sent; keys the response does not echo are counted as lossy |
| `ProviderMetadata` | `map[string]any` | — | Cani-Internal | Private to the provider that wrote it; not exported unless `export.provider_metadata_fields` lists the key (§2a.6) |
| `ExternalIDs` | `map[string]uuid.UUID` | — | Cani-Internal | Tracks source object UUIDs |
| `Source` | `string` | — | Cani-Internal | Tracks library/import origin |

---

### 2.2 `CaniRackType` → Nautobot `Rack`

Source: `pkg/devicetypes/cani_rack_types.go`
Mapper: `createRackFromCaniRack()` in `pkg/provider/nautobot/export/load.go`

Nautobot does **not** have a separate `RackType` model — it uses an enum on the `Rack` object. CANI's rack YAML library provides template fields (`Manufacturer`, `Model`, `PartNumber`, `DeviceBays`, `ModuleBays`) that pre-populate instance fields but do not create a separate Nautobot object.

| Cani Field | Go Type | Nautobot Field | Status | Notes |
|---|---|---|---|---|
| `ID` | `uuid.UUID` | — | Cani-Internal | Primary key |
| `Name` | `string` | `Rack.Name` | **Mapped** | |
| `Slug` | `string` | — | Cani-Internal | Library lookup key |
| `PartNumber` | `string` | — | Cani-Internal | Template field from YAML library |
| `Manufacturer` | `string` | — | Cani-Internal | Template field |
| `Model` | `string` | — | Cani-Internal | Template field |
| `Description` | `string` | — | Cani-Internal | Template field; no Nautobot rack description |
| `Type` | `Type` | — | Cani-Internal | Classification used by export routing |
| `UHeight` | `int` | `Rack.UHeight` | **Mapped** | Defaults to 48 if 0 |
| `OuterWidth` | `int` | `Rack.OuterWidth` | **Mapped** | Mapped when > 0 |
| `OuterDepth` | `int` | `Rack.OuterDepth` | **Mapped** | Mapped when > 0 |
| `OuterUnit` | `string` | `Rack.OuterUnit` | **Mapped** | `mm` or `in`; defaults to `mm` when dimensions are set |
| `Width` | `string` | `Rack.Width` | **Mapped** | Parsed as Nautobot WidthEnum (10/19/21/23 in) |
| `Weight` | `float64` | — | Cani-Internal | No Nautobot equivalent |
| `WeightUnit` | `string` | — | Cani-Internal | No Nautobot equivalent |
| `DeviceBays` | `[]DeviceBaySpec` | — | Cani-Internal | Template: defines available bays |
| `ModuleBays` | `[]ModuleBaySpec` | — | Cani-Internal | Template: defines available bays |
| `TopZoneHeight` | `int` | — | Cani-Internal | CANI rack-layout metadata |
| `BottomZoneHeight` | `int` | — | Cani-Internal | CANI rack-layout metadata |
| `Location` | `uuid.UUID` | `Rack.Location` (FK) | **Mapped** | Resolves the inventory location; descends to a child type that supports racks, then falls back to provider default |
| `Status` | `string` | `Rack.Status` (FK) | **Mapped** | Falls back to provider default. Resolved for `dcim.rack` (§5, Statuses) |
| `Role` | `string` | `Rack.Role` (FK) | **Mapped** | Sent on create, resolved by name (`setRackRole()` in `export/rack_role.go`). A role must list `dcim.rack` before a rack may use it; the content type is added when `create_roles` is set (`GetRoleFor()`), and otherwise a role without it is named in a warning, left off the rack and counted (`RackRolesSkipped`) so the rack and its devices are still created. Import resolves the role name. An existing rack is not updated, so its role is not reconciled |
| `RackType` | `string` | `Rack.Type` | **Mapped** | Nautobot enum: `2-post-frame`, `4-post-cabinet`, etc. |
| `Serial` | `string` | `Rack.Serial` | **Mapped** | Mapped when non-empty |
| `AssetTag` | `string` | `Rack.AssetTag` | **Mapped** | Mapped when non-empty |
| `FacilityId` | `string` | `Rack.FacilityId` | **Mapped** | Mapped when non-empty |
| `DescUnits` | `bool` | `Rack.DescUnits` | **Mapped** | Sent when true |
| `Comments` | `string` | `Rack.Comments` | **Mapped** | Mapped when non-empty |
| `Devices` | `[]uuid.UUID` | — | Cani-Internal | Rebuilt from `CaniDeviceType.Rack` |
| `OccupiedSlots` | `map[int]map[string]uuid.UUID` | — | Cani-Internal | Rebuilt from device RackPosition + Face |
| `Tenant` | `string` | `Rack.Tenant` (FK) | Not Mapped | |
| `Tags` | `[]string` | `Rack.Tags` | Partial | Import resolves tag names (`LinkTags`); export resolves and sends them on create, not on merge PATCH |
| `CustomFields` | `map[string]any` | `Rack.CustomFields` | **Mapped** | One projection for every write (`customFieldProjection`): the object's custom fields as they are, plus any provider-metadata key `export.provider_metadata_fields` lists; `false`, `0` and `""` are sent; keys the response does not echo are counted as lossy |
| `ProviderMetadata` | `map[string]any` | — | Cani-Internal | Private to the provider that wrote it; not exported unless `export.provider_metadata_fields` lists the key (§2a.6). A rack kept as a device takes its height from the device's `UHeight` (48 when unset), never from a `u_height` held here |
| `ProviderDefaults` | `map[string]any` | — | Cani-Internal | Provider-specific hardware-library defaults |
| `ExternalIDs` | `map[string]uuid.UUID` | — | Cani-Internal | Tracks source Nautobot UUIDs |
| `Source` | `string` | — | Cani-Internal | |

---

### 2.3 `CaniDeviceType` → Nautobot `Device` + `DeviceType`

Source: `pkg/devicetypes/cani_device_types.go`
Mapper: `MapToWritableDeviceRequest()`, `MapToPatchRequest()` in `pkg/provider/nautobot/export/mapper.go`
DeviceType auto-creation: `CreateDeviceTypeFromLocal()` in `pkg/provider/nautobot/export/lookup.go`

This type conflates **template fields** (from the YAML library, used to auto-create a Nautobot `DeviceType`) and **instance fields** (from the user's inventory, used to create a Nautobot `Device`). See §3 for the template/instance split.

#### Device instance fields

| Cani Field | Go Type | Nautobot Field | Status | Notes |
|---|---|---|---|---|
| `ID` | `uuid.UUID` | `BulkWritableDeviceRequest.Id` | **Mapped** | Used for bulk creates |
| `Name` | `string` | `Device.Name` | **Mapped** | |
| `Slug` | `string` | — | **Mapped** (indirectly) | Resolves `Device.DeviceType` FK via cache lookup |
| `Serial` | `string` | `Device.Serial` | **Mapped** | |
| `AssetTag` | `string` | `Device.AssetTag` | **Mapped** | |
| `Status` | `string` | `Device.Status` (FK) | **Mapped** | Falls back to provider default, then "Active". Resolved for `dcim.device` (§5, Statuses) |
| `Role` | `string` | `Device.Role` (FK) | **Mapped** | The `Role` field is the only source; without one the provider default applies, then `Generic` when roles are created. A role held in `ProviderMetadata` is not read. Resolved for `dcim.device` (§5, Roles) |
| `Parent` | `uuid.UUID` | `Device.Rack` (FK) or `Device.ParentBay` | **Mapped** | Overloaded: mapper checks Racks first, then Devices. A device parent is exported by installing the child in the parent's bay (Phase 2b) |
| `ParentBay` | `string` | `Device.parent_bay` (read) / `DeviceBay.Name`, `DeviceBay.InstalledDevice` (write) | **Mapped** | Bay occupied in the parent device. Export: Phase 2b sets the named bay's `installed_device`. Import: `ApplyDeviceBays()` sets `Parent` + `ParentBay` from each occupied bay |
| `ModuleBays` | `[]ModuleBaySpec` | `ModuleBay` objects on the device (read) | **Mapped** (import) | Import records the bays Nautobot declares on the device instance (`ApplyModuleBays()`), name and position, and `MergeProperties` carries them onto an existing device, so `Inventory.ReconcileModuleBays()` resolves a module's bay against the source system's names rather than clearing a bay the library spells differently. A device that declares none takes the library template's bays (`moduleBaysOf()`). Export creates a module's bay when placing the module (Phase 4), never from this field |
| `RackPosition` | `int` | `Device.Position` | **Mapped** | Only when parent resolves to a rack; omitted for child devices (`isChildDevice()`) |
| `Face` | `string` | `Device.Face` | **Mapped** | Written by `setDeviceFace()`: `"front"`, `"rear"`, or nil if empty; omitted for child devices, which Nautobot rejects |
| `Rack` | `uuid.UUID` | `Device.Rack` (FK) | Cani-Internal | Explicit FK; rebuilt from `Parent` at load time |
| `Location` | `uuid.UUID` | `Device.Location` (FK) | **Mapped** | Export: the location a racked device records when it holds its rack's and its type holds devices, then the parent rack's location, then the location of a device with no rack, then provider default; a location held in `ProviderMetadata` is not read. Import sets it from `Device.location`. A device with no parent is placed directly in it. A racked device keeps it only while it is the rack's location or an ancestor of it, which is what `Device.clean()` accepts; any other value is replaced by the rack's on rebuild, and it is cleared when the rack moves (`Inventory.MoveRack`, a rack merge) or the device is given another parent, because Nautobot puts the devices of a rack in the rack's location whenever the rack is saved (`handle_rack_location_change`). A device installed in another device takes that device's. Set with `add device --location` and `update device --location` (`Inventory.SetDeviceLocation`) |
| `ParentDevice` | `uuid.UUID` | `Device.ParentBay` | Cani-Internal | Explicit FK; rebuilt from `Parent` at load time |
| `AssignedVLANs` | `[]uuid.UUID` | Relationship association | **Mapped** | Device↔VLAN; exported in Phase 10 by `loadRelationships()` in `load_relationships.go`. Set by `update device --assign-vlan` |
| `BMCParent` | `uuid.UUID` | Relationship association | **Mapped** | Marks this device as the BMC of the target device; exported in Phase 10. Set by `update device --bmc-of` |
| `PrimaryIPv4` | `uuid.UUID` | `Device.primary_ip4` (FK) | **Mapped** | Import resolves `primary_ip4` through the imported address's Nautobot UUID (`LinkPrimaryIPs`); export PATCHes it in Phase 11 by `loadPrimaryIPs()` when it differs |
| `PrimaryIPv6` | `uuid.UUID` | `Device.primary_ip6` (FK) | **Mapped** | Same as `PrimaryIPv4` |
| `Comments` | `string` | `Device.Comments` | **Mapped** | Mapped when non-empty |
| `Description` | `string` | — | Cani-Internal | No Nautobot device description |
| `Vendor` | `string` | — | Cani-Internal | Cani-specific (vendor ≠ manufacturer) |
| `Type` | `Type` | — | Cani-Internal | Used by `ClassifyForNautobot()` |
| `Children` | `[]uuid.UUID` | — | Cani-Internal | Rebuilt from `Parent` at load time |
| `Weight` / `WeightUnit` | `float64` / `string` | — | Cani-Internal | No Nautobot device weight |
| `Identifications` | `[]Identification` | — | Cani-Internal | Alternate manufacturer/model IDs |
| `Platform` | `string` | `Device.Platform` (FK) | **Mapped** | The operating system the device runs. Export resolves it by exact name (`GetPlatform()` in `export/lookup_platform.go`): a platform Nautobot holds is reused, so a re-export creates none twice, and a missing one is created when `create_platforms` is set (default on), with no manufacturer, because Nautobot reads a platform's manufacturer as a limit on the device types that may use it and one platform serves several manufacturers. A platform Nautobot limits to another manufacturer's device types (`PlatformFits()`), and one that cannot be found or created, is named in a warning, left off and counted (`PlatformsSkipped`) with the objects not exported as authored, so the device is still written; Nautobot would refuse the whole device otherwise. A device type may declare `platform` (the built-in Aruba CX types declare `AOS-CX`), the counterpart of NetBox's `DeviceType.default_platform` (NetBox 3.5+), which Nautobot's `DeviceType` lacks and the netbox devicetype-library schema does not carry yet. `add device`, classification (`ApplyDeviceType()`) and the HPCM import copy it onto a device that has none; `--platform` on `add device` and `update device` overrides it. A device with none takes `default_platforms[manufacturer]` when its type is `switch` or unclassified (no netbox-library type sets one) and it holds no devices in bays (`choosePlatform()` in `export/device_platform.go`); the default is sent, not stored. Sent on create and on `--merge` PATCH, and compared by `--merge`: a default only fills a device whose platform Nautobot leaves empty, a device's own platform replaces Nautobot's, and a device with neither never clears one. `--merge` plans the platform once per device (`compareForMerge()` in `export/device_platform_plan.go`) and lists it only when the PATCH can send it, so a platform left off never updates a device on its own, and every run warns about it and counts it again. Import sets it from `Device.platform` (`ApplyDevicePlatforms()`), so a default an export sent comes back as the device's own |
| `Tenant` | `string` | `Device.Tenant` (FK) | Not Mapped | |
| `Tags` | `[]string` | `Device.Tags` | Partial | Import resolves tag names (`LinkTags`); export resolves and sends them on create, not on merge PATCH |
| `CustomFields` | `map[string]any` | `Device.CustomFields` | **Mapped** | One projection for every write (`customFieldProjection`): the object's custom fields as they are, plus any provider-metadata key `export.provider_metadata_fields` lists; `false`, `0` and `""` are sent; keys the response does not echo are counted as lossy; identical on create, bulk create and `--merge` PATCH, and compared by `--merge` |
| `ProviderMetadata` | `map[string]any` | — | Cani-Internal | Private to the provider that wrote it; not exported unless `export.provider_metadata_fields` lists the key (§2a.6). A `role` or `location` held here sets neither Nautobot field |
| `Source` | `string` | — | Cani-Internal | |

#### DeviceType template fields (auto-creation)

When `create_device_types` is enabled, `CreateDeviceTypeFromLocal()` looks up the CANI embedded library by slug and creates a Nautobot `DeviceType` + `Manufacturer`:

| Cani Field | Nautobot DeviceType Field | Status | Notes |
|---|---|---|---|
| `Model` | `DeviceType.Model` | **Mapped** | |
| `Manufacturer` | `DeviceType.Manufacturer` (FK, auto-created) | **Mapped** | |
| `PartNumber` | `DeviceType.PartNumber` | **Mapped** | |
| `UHeight` | `DeviceType.UHeight` | **Mapped** | |
| `IsFullDepth` | `DeviceType.IsFullDepth` | **Mapped** | |
| `SubdeviceRole` | `DeviceType.SubdeviceRole` | **Mapped** | `"parent"` or `"child"` for chassis/blade relationships |
| `Interfaces` | Creates `InterfaceTemplate` objects | Not Mapped | Templates not created; interfaces created on device instance |
| `ConsolePorts` | Creates `ConsolePortTemplate` objects | Not Mapped | |
| `PowerPorts` | Creates `PowerPortTemplate` objects | Not Mapped | |
| `ModuleBays` | Creates `ModuleBayTemplate` objects | Not Mapped | Templates not created; Phase 4 creates the named bay on the parent device when placing a module. On import the instance records the bays Nautobot declares (see the instance table) |
| `DeviceBays` | Creates `DeviceBayTemplate` objects | Not Mapped | Templates not created; Phase 2b creates the named bay on the parent device when it is missing |

---

### 2.4 `CaniModuleType` → Nautobot `Module` + `ModuleType`

Source: `pkg/devicetypes/cani_module_types.go`
Exported in Phase 4 by `loadModules()` in `export/load_modules.go`, spares first so a module leaving a bay vacates it before the module entering that bay is placed. For each module, the pipeline: (1) gets or creates a `ModuleType` from YAML library data, (2) resolves the placement (`load_module_placement.go`) — an installed module gets or creates a `ModuleBay` on the parent device and sends only `parent_module_bay`, a spare sends only `location`, a module with neither is reported — (3) finds the existing module (`load_module_match.go`) through its recorded external ID first, which names the module wherever Nautobot now holds it (a stale ID is dropped with a warning), otherwise through the occupant of its bay (a different known serial in the bay is a conflict) or, for a spare, through its asset tag and then its serial among modules of its own type (`findSpareByIdentity`; several matches are a conflict, never a pick), (4) skips a found module that already sits where the inventory places it, moves one that does not with `--merge` (a PATCH that sets the new placement field and clears the other; a bay another module still holds is refused with the remedy) and otherwise reports it as not exported as authored, creates a module Nautobot lacks, and (5) creates module-defined interfaces on the module itself.

| Cani Field | Go Type | Nautobot Field | Status | Notes |
|---|---|---|---|---|
| `ID` | `uuid.UUID` | — | Cani-Internal | Primary key |
| `Name` | `string` | — | Cani-Internal | Optional label. Nautobot's `Module` has no name field, so export does not send it, and a module needs none to be exported, merged or addressed: identity is the serial on a hardware type (compared only when both modules record a type, as `swap module` compares it, since import records no module type), or the asset tag, as Nautobot's uniqueness rules are, and `Inventory.MergeModules()` folds modules on identity before falling back to a shared name, visiting existing modules in a stable order; an incoming module whose identity names two existing modules is a conflict that refuses the whole merge rather than a pick. An unnamed module is shown and logged by `CaniModuleType.Label()` as Nautobot renders one, `Model (Serial: X) (Asset Tag: Y)`, and placed in tree output under its parent device or, for a spare, the location that stores it, as Nautobot's display text reads (`… installed in <device>`, `… at location <location>`). Import leaves the name empty: the display text is derived and would go stale when the module moves, so the inventory derives it. A name an operator authors is a fixed label that travels with the card through moves and swaps; a re-import keeps it |
| `Slug` | `string` | — | **Mapped** (indirectly) | Used to resolve `ModuleType` from library |
| `PartNumber` | `string` | `ModuleType.PartNumber` | **Mapped** | Template → `ModuleType` |
| `Manufacturer` | `string` | `ModuleType.Manufacturer` (FK) | **Mapped** | Template → `ModuleType`, FK resolved by name |
| `Model` | `string` | `ModuleType.Model` | **Mapped** | Template → `ModuleType` |
| `Description` | `string` | — | Cani-Internal | No Nautobot Module description |
| `Type` | `Type` | — | Cani-Internal | CANI classification |
| `Weight` / `WeightUnit` | `float64` / `string` | — | Cani-Internal | No Nautobot equivalent |
| `Comments` | `string` | `ModuleType.Comments` | **Mapped** | Template → `ModuleType.Comments` |
| `Interfaces` | `[]InterfaceSpec` | `Interface` objects owned by the module (`Interface.module`) | **Mapped** | Created on the module after it exists with the full attribute set (see §2a.1), looked up by module so same-named ports on sibling modules stay distinct; types outside Nautobot's `InterfaceTypeChoices` enum are skipped with a warning and counted (see §2a.1 `Type`). Import attaches module-owned interfaces to their module (`AttachModuleInterfaces()`); the index records the owner in `CaniInterface.ModuleID`. Names and labels containing Nautobot's `{module}` placeholder are resolved by `Inventory.ResolveModuleNames()` (`module_token.go`) to the module bay's position when the module is added or moved, so the resolved names are what get exported |
| `ParentDevice` | `uuid.UUID` | `Module.parent_module_bay` → parent device | **Mapped** | Resolved to Nautobot device ID via cache. Empty for a spare. When an import merges a module the datastore already holds, it takes the parent, bay and location as one unit (`mergeModulePlacement()`), so a module moved, installed or stored as a spare in Nautobot is placed where Nautobot reports it; a record with no placement keeps the existing one. The authoring side moves placement as one unit too: `Inventory.PlaceModule()` installs or stores a module, and `swap module <installed> <spare>` (`Inventory.SwapModules()`) stores an installed module at a location and installs a spare in the bay it leaves, validating both and restoring both when either is refused; `export nautobot --merge` then moves both modules |
| `ModuleBayName` | `string` | `Module.ParentModuleBay` (FK) | **Mapped** | Gets or creates ModuleBay on parent device. The module name is the legacy default: on a parent that declares no bays export uses it as the bay, and on a parent that declares bays it is reported as a warning and export refuses the module until a bay is set with `update module --bay`. A module with neither a bay nor a name has nothing to stand in for the bay; it is reported the same way and export refuses it rather than sending an empty bay name. A spare that still names a bay is reported as a warning; the bay is ignored until the module is installed. A re-import that names no bay on the same parent keeps the existing bay. Bay names compare case-insensitively and `add`/`update module --bay` store the spelling the parent declares (`Inventory.ResolveModuleBayName()`), so one bay yields one Nautobot ModuleBay. A provider transform result passes through `Inventory.ReconcileModuleBays()` during the merge: a declared bay is canonicalised, an undeclared one is cleared and reported as unresolved rather than aborting the import, so export never creates a bay the library does not declare. Two authored claims on one bay are a validation error, and `AddModule` refuses the module; a collision involving that legacy default is a warning, so inventories written before bays were named stay writable |
| `Location` | `uuid.UUID` | `Module.location` (FK) | **Mapped** | Sent only for a spare (no parent). An installed module inherits its parent's location; an authored location that differs from the parent's is stale and is reported as a warning, since the parent's location governs and refusing the write would leave an inventory whose device moved with no repair. A spare's location must exist and admit modules; export descends to a descendant whose type holds modules (then the default location) as it does for devices, and `RemoveLocation` refuses a location that stores spares, as Nautobot's `PROTECT` does |
| `Serial` | `string` | `Module.Serial` | **Mapped** | Mapped when non-empty |
| `AssetTag` | `string` | `Module.AssetTag` | **Mapped** | Mapped when non-empty |
| `Status` | `string` | `Module.Status` (FK) | **Mapped** | Falls back to provider default. Resolved for `dcim.module` (§5, Statuses) |
| `Role` | `string` | `Module.Role` (FK) | **Mapped** | Resolved by name when non-empty, for `dcim.module` (§5, Roles) |
| `Tenant` | `string` | `Module.Tenant` (FK) | Not Mapped | |
| `Tags` | `[]string` | `Module.Tags` | Not Mapped | |
| `CustomFields` | `map[string]any` | `Module.CustomFields` | **Mapped** | One projection for every write (`customFieldProjection`): the object's custom fields as they are, plus any provider-metadata key `export.provider_metadata_fields` lists; `false`, `0` and `""` are sent; keys the response does not echo are counted as lossy |
| `ExternalIDs` | `map[string]uuid.UUID` | — | Cani-Internal | Import records the source Nautobot UUID for stable re-import identity |
| `ProviderMetadata` | `map[string]any` | — | Cani-Internal | Private to the provider that wrote it; not exported unless `export.provider_metadata_fields` lists the key (§2a.6) |
| `Source` | `string` | — | Cani-Internal | |

---

### 2.5 `CaniCableType` → Nautobot `Cable`

Source: `pkg/devicetypes/cani_cable_types.go`
Mapper: `createCaniCableType()` in `pkg/provider/nautobot/export/load.go`

Cables use a library mechanism identical to devices: a slug/part-number resolves to a YAML definition that pre-fills specs (category, connector, length, color). No separate Nautobot cable "type" object is created.

| Cani Field | Go Type | Nautobot Field | Status | Notes |
|---|---|---|---|---|
| `ID` | `uuid.UUID` | — | Cani-Internal | Primary key |
| `Slug` | `string` | — | Partial | Pattern-matched to derive `Cable.Type` (see below) |
| `Label` | `string` | `Cable.Label` | **Mapped** | |
| `PartNumber` | `string` | — | Cani-Internal | Library/template field |
| `Manufacturer` | `string` | — | Cani-Internal | Library/template field |
| `Model` | `string` | — | Cani-Internal | Library/template field |
| `Description` | `string` | — | Cani-Internal | Library/template field |
| `Type` | `Type` | — | Cani-Internal | Classification |
| `CableCategory` | `string` | — | **Mapped** (indirectly) | Used by `resolveCableType()` to derive `Cable.Type` when `CableType` is empty |
| `ConnectorType` | `string` | — | **Mapped** (indirectly) | Used by `resolveCableType()` as third-priority heuristic for `Cable.Type` |
| `CableType` | `string` | `Cable.Type` | **Mapped** | Primary source for `Cable.Type` via `resolveCableType()` |
| `Length` | `*float64` | `Cable.Length` | **Mapped** | Truncated to `int` at export |
| `LengthUnit` | `string` | `Cable.LengthUnit` | **Mapped** | m, cm, ft, in |
| `Weight` / `WeightUnit` | `float64` / `string` | — | Cani-Internal | No Nautobot equivalent |
| `Color` | `string` | `Cable.Color` | **Mapped** | RGB hex string, mapped when non-empty |
| `Status` | `string` | `Cable.Status` (FK) | **Mapped** | "connected"→"Connected", "planned"→"Planned". Resolved for `dcim.cable` (§5, Statuses) |
| `TerminationA` | `uuid.UUID` | `Cable.TerminationAId` (FK) | **Mapped** | Resolved through device→interface chain; the interface's recorded owner (`CaniInterface.ModuleID`) decides whether export looks the port up on a module or on the device |
| `TerminationAType` | `string` | `Cable.TerminationAType` | Partial | Hardcoded to `"dcim.interface"` |
| `TerminationB` | `uuid.UUID` | `Cable.TerminationBId` (FK) | **Mapped** | Same chain |
| `TerminationBType` | `string` | `Cable.TerminationBType` | Partial | Hardcoded to `"dcim.interface"` |
| `TerminationADevice` | `uuid.UUID` | — | Cani-Internal | The device or module the end terminates on. Import records the module for a module-owned interface (`terminationOwner()` in `transform/map_cables.go`), even though Nautobot 3.2 also names the root device on a port of an installed module; an end whose module was not imported stays empty. Export accepts either and reads the owner from the interface index. Validation accepts a recorded interface that carries the port name on the named device or on a module installed in it, so a device-addressed end on one of two sibling modules with same-named ports (every library module type names its ports literally) keeps the port it recorded instead of being re-resolved to whichever module sorts first |
| `TerminationBDevice` | `uuid.UUID` | — | Cani-Internal | Same |
| `TerminationAPort` | `string` | — | Cani-Internal | Port name; used for fuzzy interface lookup |
| `TerminationBPort` | `string` | — | Cani-Internal | Same |
| `Tags` | `[]string` | `Cable.Tags` | Not Mapped | |
| `CustomFields` | `map[string]any` | `Cable.CustomFields` | **Mapped** | One projection for every write (`customFieldProjection`): the object's custom fields as they are, plus any provider-metadata key `export.provider_metadata_fields` lists; `false`, `0` and `""` are sent; keys the response does not echo are counted as lossy |
| `ExternalIDs` | `map[string]uuid.UUID` | — | Cani-Internal | Import records the source Nautobot UUID; merge falls back to label or unordered endpoints |
| `ProviderMetadata` | `map[string]any` | — | Cani-Internal | Private to the provider that wrote it; not exported unless `export.provider_metadata_fields` lists the key (§2a.6) |
| `Source` | `string` | — | Cani-Internal | |

**Cable type derivation** (`resolveCableType()` in `load_cable_types.go`):

| Priority | Source | Behavior |
|---|---|---|
| 1 | `cable.CableType` | Direct lookup in `cableTypeMap` (full Nautobot enum coverage) |
| 2 | `cable.CableCategory` | Lookup in `cableTypeMap` (same table, case-insensitive) |
| 3 | `cable.ConnectorType` | Heuristic via `connectorToCableType` (e.g. `"rj45"` → `cat6`) |
| 4 | `cable.Slug` | Legacy fallback: substring matching (`"cat"` → `cat5e`, etc.) |

---

### 2.6 `CaniFruType` → Nautobot `InventoryItem`

Source: `pkg/devicetypes/cani_fru_types.go`
Exported in Phase 5 by `loadFrus()` in `export/load_frus.go`. Uses a topological sort (BFS from roots) to ensure parent FRUs are created before nested children. Each FRU maps to a single Nautobot `InventoryItem`.

| Cani Field | Go Type | Nautobot Field | Status | Notes |
|---|---|---|---|---|
| `ID` | `uuid.UUID` | — | Cani-Internal | Primary key |
| `Name` | `string` | `InventoryItem.Name` | **Mapped** | |
| `Slug` | `string` | — | Cani-Internal | Library lookup key |
| `PartNumber` | `string` | `InventoryItem.PartId` | **Mapped** | Maps to Nautobot `part_id` |
| `Manufacturer` | `string` | `InventoryItem.Manufacturer` (FK) | **Mapped** | FK resolved by name |
| `Model` | `string` | — | Cani-Internal | Library/template field |
| `Description` | `string` | `InventoryItem.Description` | **Mapped** | Mapped when non-empty |
| `Type` | `Type` | — | Cani-Internal | CANI classification |
| `Weight` / `WeightUnit` | `float64` / `string` | — | Cani-Internal | No Nautobot equivalent |
| `Label` | `string` | `InventoryItem.Label` | **Mapped** | Mapped when non-empty |
| `Serial` | `string` | `InventoryItem.Serial` | **Mapped** | Mapped when non-empty |
| `AssetTag` | `string` | `InventoryItem.AssetTag` | **Mapped** | Mapped when non-empty |
| `Role` | `string` | — | Cani-Internal | Cani-specific; no Nautobot InventoryItem role |
| `Status` | `string` | — | Cani-Internal | No Nautobot InventoryItem status |
| `Device` | `uuid.UUID` | `InventoryItem.Device` (FK) | **Mapped** | Resolved to Nautobot device ID via cache |
| `Parent` | `uuid.UUID` | `InventoryItem.Parent` (FK) | **Mapped** | Resolved to parent InventoryItem ID (topological sort ensures order) |
| `Discovered` | `bool` | `InventoryItem.Discovered` | **Mapped** | |
| `Tags` | `[]string` | `InventoryItem.Tags` | **Mapped** | Resolved by name on create |
| `CustomFields` | `map[string]any` | `InventoryItem.CustomFields` | **Mapped** | One projection for every write (`customFieldProjection`): the object's custom fields as they are, plus any provider-metadata key `export.provider_metadata_fields` lists; `false`, `0` and `""` are sent; keys the response does not echo are counted as lossy |
| `ExternalIDs` | `map[string]uuid.UUID` | — | Cani-Internal | Import records the source Nautobot UUID for stable nested-FRU re-imports |
| `ProviderMetadata` | `map[string]any` | — | Cani-Internal | Private to the provider that wrote it; not exported unless `export.provider_metadata_fields` lists the key (§2a.6) |
| `Source` | `string` | — | Cani-Internal | |

---

## 2a. IPAM & Interface Enrichment

IPAM types (`VLANs`, `Prefixes`, `IPAddresses`, `VRFs`) and the interface
switchport fields are UUID-keyed like the DCIM types and follow the same tag
convention (camelCase JSON, snake_case YAML). They round-trip through the same
ETL: fetched on import (`FetchVLANs`/`FetchPrefixes`/`FetchIPAddresses`/`FetchVRFs`,
with `FetchNamespaces`/`FetchVRFPrefixAssignments` for scope and memberships),
mapped in `transform/map_*.go`, scoped in `transform/map_ipam_scope.go`, and
exported in Phases 6c–10 (see §5). Nautobot 3.2 exposes VLAN and prefix location
scope through separate `VLANLocationAssignment` and `PrefixLocationAssignment`
resources. Import fetches those resources and projects the first valid
assignment onto CANI's single `Location` FK.

The scoping pass runs after the entity mappers: a VRF or prefix takes its
namespace name from the Nautobot reference, a prefix keeps its Nautobot parent
and gains its VRF memberships from the assignment records, and an address keeps
its Nautobot parent and inherits that parent's namespace. A reference that is
present but cannot be resolved (an unknown namespace, or an address parent that
was not imported) leaves the object out of the result rather than filing it
under `Global`, because an unresolved imported namespace is not evidence of
`Global`; each omission is reported as a line in `TransformResult.Warnings`,
which `cani import` prints and counts in its completion message. A prefix whose
Nautobot parent was left out keeps no parent, so the merge derives one inside
its namespace. An absent reference keeps the `Global` default, so
single-namespace instances and older fixtures import as before.

### 2a.0 Interface ownership (`CaniInterface.DeviceID` / `ModuleID`)

Source: `pkg/devicetypes/component_specs.go`
Every indexed interface records the hardware it belongs to. Both fields are
forward FKs that `RebuildDerivedState()` re-indexes from the owning device or
module spec on every load (`indexInterfaceSpecs()` in
`inventory_interface_identity.go`), so a persisted value that disagrees with the
spec is replaced rather than trusted. Export writes exactly one of the two
references on an interface request (`interfaceOwnerRef.setOn()` in
`load_interface_crud.go`).

| Cani Field | Go Type | Nautobot Field | Status | Notes |
|---|---|---|---|---|
| `DeviceID` | `uuid.UUID` | `Interface.device` (FK) | **Mapped** | The device the interface is reachable through. For a module-owned interface this is the module's parent device, which Nautobot 3.2 also stores in `Interface.device` on a port of an installed module. Export sends `device` only for a device-owned port, and its device-level interface lookups filter on `module__isnull` so a module port never stands in for a same-named device port |
| `ModuleID` | `uuid.UUID` | `Interface.module` (FK) | **Mapped** | Set only for a port a module's spec declares; `CaniInterface.OwnerID()` returns it in preference to `DeviceID`. Export creates the port with `module` set and finds it again by module and exact name; import attaches module-owned interfaces through `AttachModuleInterfaces()`, and `GroupInterfacesByDevice()` leaves any interface with a `module` reference off its device even when Nautobot 3.2 sets `Interface.device` on it |

### 2a.1 Interface enrichment fields (`CaniInterface` / `InterfaceSpec`)

Source: `pkg/devicetypes/component_specs.go`
Exported in Phase 7b by `enrichInterfaces()` in `load_interface_enrich.go`, which
PATCHes an existing Nautobot interface after VLANs and VRFs exist. Device and
module ports are enriched alike; a module port's references resolve against the
module's parent device, which is the device Nautobot validates them against
(`enrichModuleInterfaces()` in `load_module_enrich.go`). These are
instance-level switchport fields set by `cani update interface`; they extend the
template (name/type/mgmt-only) and are **not** device-type template fields.

| Cani Field | Go Type | Nautobot Field | Status | Notes |
|---|---|---|---|---|
| `Lag` | `string` | `Interface.lag` (FK) | **Mapped** | Parent LAG interface name, resolved to the LAG interface FK; for a module port, the LAG on the module's parent device, where Nautobot requires it to be |
| `Mode` | `string` | `Interface.mode` | **Mapped** | `access`, `tagged`, or `tagged-all` |
| `UntaggedVLAN` | `int` | `Interface.untagged_vlan` (FK) | **Mapped** | Native VLAN ID, resolved within the device's location (a module port's parent device) to the VLAN FK created in Phase 7 |
| `TaggedVLANs` | `[]int` | `Interface.tagged_vlans` (FK) | **Mapped** | Trunk VLAN IDs, resolved within the device's location (a module port's parent device) to VLAN FKs |
| `VRF` | `string` | `Interface.vrf` (FK) | **Mapped** | VRF reference, `name` or `namespace/name`, resolved to the VRF FK created in Phase 6c and first assigned to the port's device (a module port's parent device), as Nautobot requires; a bare name shared by several exported namespaces is reported and skipped, and a VRF whose own name contains `/` cannot be referenced from an interface |
| `Description` | `string` | `Interface.description` | **Mapped** | Free-text interface description; sent unconditionally on `updateInterface`, so an emptied local value clears it in Nautobot (inventory is authoritative on reconcile) |
| `Role` | `string` | `Interface.role` (FK) | **Mapped** | e.g. `management`, `hsn`; validated against registered roles and resolved for `dcim.interface` (§5, Roles). Nautobot 3.2 marks the FK `omitempty`, so `interfacePatch` injects explicit `role: null` when the local role is empty; enrichment otherwise re-sends the role to avoid clobbering it |
| `Tags` | `[]string` | `Interface.tags` | **Mapped** | Import sets the device interface spec's tags (`LinkTags`); export sends them via the shared tag resolver and --merge compares them before a PATCH |
| `MacAddress` | `string` | `Interface.mac_address` | **Mapped** | Normalized on `update interface` |
| `Type` | `InterfacesElemType` | `Interface.type` | **Mapped** | Template field from the library `interfaces[].type`. Values in Nautobot's `InterfaceTypeChoices` enum pass through unchanged (case-folded) and the library alias `1gbase-t` becomes `1000base-t` (`export/interface_types.go`; `TestNautobotInterfaceTypesMatchGeneratedEnum` keeps the set equal to the generated client). Any other value (e.g. `nvlink`, `pcie-gen5-x16`) is skipped before dry-run reporting or create, warned per interface and counted in `LoadResult.IfacesUnsupported`, for device and module interfaces alike |
| `Label` | `string` | `Interface.label` | **Mapped** | Physical label; sent unconditionally on `updateInterface` so an emptied local value clears it |
| `NameTemplate` | `*string` | - | Cani-Internal | `InterfaceSpec` only. Persisted unresolved module-port name, retained before `{module}` substitution so custom layouts survive moves and datastore round trips; only the resolved `Name` is exported |
| `LabelTemplate` | `*string` | - | Cani-Internal | `InterfaceSpec` only. Persisted unresolved module-port label. An explicit interface-label edit replaces it, including an empty string, so later moves preserve the edit; only the resolved `Label` is exported |
| `MgmtOnly` | `bool` / `*bool` | `Interface.mgmt_only` | **Mapped** | Preserved when an instance is added to the embedded interface specs and rebuilt on load |
| `Tenant` | `string` | `Interface.tenant` (FK) | Not Mapped | Preserved in inventory specs and rebuilt instances; not sent by the interface exporter |
| `CustomFields` | `map[string]any` | `Interface.custom_fields` | Not Mapped | Preserved in inventory specs and rebuilt instances; not sent by the interface exporter |
| `ExternalIDs` | `map[string]uuid.UUID` | - | Cani-Internal | Source identities survive interface conversion and datastore round trips |
| `ContentType` | `string` | - | Cani-Internal | Persisted content-type hint for the interface instance |
| `IPAddresses` | `[]uuid.UUID` | - | Cani-Internal | Non-serialized reverse index rebuilt from `CaniIPAddress.Interfaces` |

Device and module interface specs are the persisted source of truth for authored
interface fields. `Inventory.Interfaces` is reconstructed from those specs on
load; IP assignment reverse lists are reconstructed from the addresses' forward
interface UUIDs rather than cached interface data. Device-level and
module-level specs are converted by the same `specFromInterface()` builder, so
a module port carries exactly the attribute set a device port does (type, role,
`mgmt_only`, `mac_address`, `label`, `tags`, `description`, switchport fields).

Unresolved references (LAG name, VRF name, VLAN VID) that cannot be resolved to
a Nautobot object at export time are logged as warnings and skipped. The
inventory stores these as opaque names/IDs so that forward references and
external-only references remain valid; validation is deferred to export.

Every interface spec the export does not create is named in a skip line and
counted: an unsupported type under `Skipped interfaces (type not in Nautobot)`
(see `Type` above). A module port is created on its module, so one named like
a device port (the DL380 Gen11 and CX7 "HSN 0") exists next to the device
port instead of being skipped. The summary
closes with an explicit warning whenever any object was skipped, so
`created + skipped` always accounts for every interface spec even though the
exit status stays 0. A dry run plans module ports the same way after "Would
create module".

UUID foreign keys are validated locally by both `Inventory.Validate()` and
`RebuildDerivedState()`: VLAN and prefix locations, prefix VLANs and parents,
IP parents, NAT-inside addresses, interface assignments, VRF device assignments,
and device primary-IP and assigned-VLAN references must resolve to existing
objects. Prefix parent cycles are rejected. The complete-result merge runs these
checks after canonical UUID remapping and commits nothing when validation fails.

IPAM identity is scoped by namespace (`ipam_namespace.go`). A prefix is
identified by namespace plus canonical CIDR, an address by namespace plus
canonical host (the mask is an attribute), and a VRF by namespace plus exact
name; a namespace is compared without surrounding whitespace, and an omitted
one means `Global`. Merge resolves identity in a fixed order — existing UUID,
shared provider external ID, then the single natural-key match — and returns
an error for a key match whose source identity conflicts, a key shared by
several existing records, or a source match that moves a record onto a key
another record holds, so the receiver is never changed by a guess. A
source-identity conflict is a `SourceIdentityConflictError` (unwrapping to
`ErrSourceIdentityConflict`) that names the record, the provider and both IDs;
the remedy is to remove the record and import again, and the error carries the
record's kind and UUID so a caller can name the exact removal, with
`CanRemovePrefix` telling it whether a root prefix's addresses must go with it.
Module, FRU and cable
merges instead insert an object whose source identity conflicts as a new
record; IPAM cannot, because Nautobot holds one prefix, address or VRF per
natural key in a namespace, so that record could never be exported.
Namespace-qualified VRF names are selectors, not identities: an unqualified
interface VRF name keeps working while it is unique across the exported
namespaces and must be written `namespace/name` once it is not.

Validation rejects a prefix parent, VRF membership, or address parent in
another namespace and a parent that does not contain its address; legacy
duplicates separated only by a VRF name or a mask, and legacy VRF names that do
not resolve, are preserved for explicit resolution and reported as unresolved
conflicts, logged without `--debug` on every change and once when a datastore
migration is saved, capped at ten lines unless `--debug` is set.

Authoring checks a record before it is stored; a parent is derived when none is
given, and parent scope is left to validation. `AddPrefix` refuses a VRF
membership that is missing or in another namespace, sharing one check with
validation. `AddPrefix`, `AddIPAddress` and `AddVRF` (`inventory_add_ipam.go`)
reject a record whose natural key another record holds, naming that record. VRF
names are case-sensitive, as in Nautobot, so `red` and `Red` are different VRFs;
a name lookup takes the exact name and falls back to a single case-insensitive
match only when there is none. A prefix that enters the inventory, whether
`AddPrefix` stores it or a merge inserts it, becomes the parent of the prefixes
and addresses in its namespace that it holds more closely than their current
parent, so supplying a prefix after its addresses gives them a parent; Nautobot
re-parents the records directly under the new prefix's parent on create, and
this also repairs records that had none. A merge adopts only the records the
batch leaves alone; the records it carries keep the parent, the provider set, or
the merge derived. `AddPrefixVRF` adds a VRF to a prefix once and refuses one
from another namespace; an explicit membership supersedes a legacy VRF name,
which `AddPrefix` and `AddPrefixVRF` clear. `CaniPrefix.RemoveVRF` drops one
membership and `CaniPrefix.ClearLegacyVRF` drops the legacy name;
`RemovePrefixVRFReference` takes the reference text instead, dropping a UUID
whether or not its VRF still exists, clearing a name equal to the legacy VRF
name, and resolving any other name in the prefix's namespace. `AddVRFDevice`
and `CaniVRF.RemoveDevice` edit a VRF's device assignments the same way, the
former requiring the device to exist as `AddVRF` does. Each reports whether
anything changed, so a caller can tell a no-op from a change.
`ResolveVRFReference` takes a VRF as `name`, `namespace/name` or a UUID, so
same-named VRFs in different namespaces are told apart without a UUID, and
lists the candidate UUIDs when a name is ambiguous within its namespace.

The v1alpha6 → v1alpha7 migration stamps omitted scope as `Global`, folds a
uniquely resolvable legacy prefix VRF name into `VRFs`, and keeps object UUIDs.
A legacy name it cannot fold is reported until an explicit membership replaces
it: `AddPrefixVRF` clears the name when it adds a membership, and
`RemovePrefixVRFReference` given the legacy name clears it alone, since a stale
name resolves to no VRF.

Device deletion follows forward parent FKs, removes owned modules, FRUs,
interfaces and cables, and detaches IP and VRF assignments. Module deletion uses
the same ownership cleanup. Shared IP addresses and VRFs remain in inventory,
and unrelated hardware is retained; derived relationships are rebuilt afterward.

IPAM deletion follows Nautobot's `on_delete` rules (`inventory_remove_ipam.go`).
Removing a prefix moves its child prefixes and addresses up to its own parent, a
missing parent record counting as none; a root prefix that still holds addresses
is refused, as Nautobot refuses it, because every address needs a containing
prefix, and `CanRemovePrefix` reports that refusal without removing anything.
Removing an address clears device primary IPs and NAT-inside references
that point at it; its interface assignments go with it, and the derived
interface index is rebuilt once the removal, or a cascade of removals, is done.
Removing a VRF drops its prefix memberships; interface VRF settings are names
resolved at export and are left alone, and `InterfacesNamingVRF` lists the
interfaces that still carry the name. `ResolvePrefixReference` and
`ResolveIPAddressReference` (`ipam_resolve.go`) find a record by UUID, which
names one record whatever its namespace, or by natural key, optionally written
`namespace/key` — the key is the shortest suffix that parses as a value, so a
namespace may contain a slash, and VRF references share the grammar — and list
the UUIDs when a legacy duplicate makes the key ambiguous; a refused root-prefix
removal is an `ErrPrefixHoldsAddresses`, and `RemovePrefixWithAddresses` removes
the held addresses with the prefix instead.

VLAN resolution prefers an exact device-location match and falls back to an
unscoped VLAN only when no local candidate exists. VLANs in other locations are
never selected. Duplicate candidates in the selected scope, or a local candidate
that was not exported, remain unresolved rather than falling back to another VLAN.
A device without a location can resolve only unscoped VLANs.

### 2a.2 `CaniVRF` → Nautobot `VRF`

Source: `pkg/devicetypes/ipam_vrf.go`
Imported by `FetchVRFs()` + `MapVRFs()` + `ScopeVRFs()`; exported in Phase 6c by
`loadVRFs()` in `load_vrfs.go` (find-or-create by name within the VRF's
namespace, which is resolved first).

| Cani Field | Go Type | Nautobot Field | Status | Notes |
|---|---|---|---|---|
| `ID` | `uuid.UUID` | — | Cani-Internal | Primary key |
| `Name` | `string` | `VRF.name` | **Mapped** | Natural key together with `Namespace`, exact case; a bare-name lookup prefers the exact name and falls back to a single case-insensitive match |
| `RD` | `string` | `VRF.rd` | **Mapped** | Route distinguisher (RFC 4364); mapped when non-empty |
| `Namespace` | `string` | `VRF.namespace` (FK) | **Mapped** | Scope of the VRF's identity; empty means `Global` and the v1alpha7 migration stamps it. Import resolves the reference by name and leaves out a VRF whose namespace is unknown, reporting it in `TransformResult.Warnings`, rather than filing it under `Global`. Export resolves the namespace before the VRF lookup, creating a missing one on a real run and planning it on a dry run, and a namespace lookup failure fails the VRF rather than defaulting it |
| `Description` | `string` | `VRF.description` | **Mapped** | Mapped when non-empty |
| `Devices` | `[]uuid.UUID` | `VRFDeviceAssignment` (M2M) | **Mapped** | Exported via `ensureVRFDeviceAssignment()` in `load_vrfs.go`; imported via `FetchVRFDeviceAssignments()` + `MapVRFs()` |
| `Status` | `string` | `VRF.status` (FK) | **Mapped** | Resolved by name when non-empty, for `ipam.vrf` (§5, Statuses); a status VRFs may not use is left off, which a warning names |
| `Tags` | `[]string` | `VRF.tags` | **Mapped** | Import resolves tag names (`LinkTags`); export sends them via the shared tag resolver |
| `CustomFields` | `map[string]any` | `VRF.custom_fields` | **Mapped** | One projection for every write (`customFieldProjection`): the object's custom fields as they are, plus any provider-metadata key `export.provider_metadata_fields` lists; `false`, `0` and `""` are sent; keys the response does not echo are counted as lossy |
| `ExternalIDs` | `map[string]uuid.UUID` | — | Cani-Internal | Tracks the source Nautobot UUID |
| `ProviderMetadata` | `map[string]any` | — | Cani-Internal | Private to the provider that wrote it; not exported unless `export.provider_metadata_fields` lists the key (§2a.6) |

### 2a.3 `CaniVLAN` → Nautobot `VLAN`

Source: `pkg/devicetypes/ipam_vlan.go`
Imported by `FetchVLANs()` + `FetchVLANLocationAssignments()` + `MapVLANs()`;
exported in Phase 7 by `loadVLANs()` in `load_vlans.go` (find-or-create scoped to
location).

| Cani Field | Go Type | Nautobot Field | Status | Notes |
|---|---|---|---|---|
| `ID` | `uuid.UUID` | — | Cani-Internal | Primary key |
| `VID` | `int` | `VLAN.vid` | **Mapped** | Natural key (with location) for find-or-create |
| `Name` | `string` | `VLAN.name` | **Mapped** | |
| `Description` | `string` | `VLAN.description` | **Mapped** | Mapped when non-empty |
| `Location` | `uuid.UUID` | `VLANLocationAssignment.location` | **Mapped** | Import resolves the first valid assignment; export sends `VLANRequest.location`, which creates the assignment, and retries unscoped on rejection |
| `Status` | `string` | `VLAN.status` (FK) | **Mapped** | Resolved by name, for `ipam.vlan` (§5, Statuses); falls back to provider default then `"Active"` |
| `Role` | `string` | `VLAN.role` (FK) | **Mapped** | Resolved by name when non-empty, for `ipam.vlan` (§5, Roles) |
| `Tags` | `[]string` | `VLAN.tags` | Partial | Import resolves tag names (`LinkTags`); export does not send them |
| `CustomFields` | `map[string]any` | `VLAN.custom_fields` | **Mapped** | One projection for every write (`customFieldProjection`): the object's custom fields as they are, plus any provider-metadata key `export.provider_metadata_fields` lists; `false`, `0` and `""` are sent; keys the response does not echo are counted as lossy |
| `ExternalIDs` | `map[string]uuid.UUID` | — | Cani-Internal | Tracks the source Nautobot UUID |
| `ProviderMetadata` | `map[string]any` | — | Cani-Internal | Private to the provider that wrote it; not exported unless `export.provider_metadata_fields` lists the key (§2a.6) |

### 2a.4 `CaniPrefix` → Nautobot `Prefix`

Source: `pkg/devicetypes/ipam_prefix.go`
Imported by `FetchPrefixes()` + `FetchPrefixLocationAssignments()` +
`FetchVRFPrefixAssignments()` + `MapPrefixes()` + `ScopePrefixes()`; exported in
Phase 8 by `loadPrefixes()` in `load_prefixes.go`.
The namespace is the uniqueness boundary: the same CIDR may exist once per
namespace, and export finds or creates each prefix inside its own namespace.
Its VRF memberships become `VRFPrefixAssignment` records
(`load_vrf_prefix_assignments.go`).

| Cani Field | Go Type | Nautobot Field | Status | Notes |
|---|---|---|---|---|
| `ID` | `uuid.UUID` | — | Cani-Internal | Primary key |
| `Prefix` | `string` | `Prefix.prefix` | **Mapped** | CIDR; natural key together with `Namespace`, in canonical network form so `10.0.0.5/24` and `10.0.0.0/24` are one key |
| `Namespace` | `string` | `Prefix.namespace` (FK) | **Mapped** | Scope since v1alpha7; empty means `Global` and the migration stamps it. Import resolves the reference by name and leaves out a prefix whose namespace is unknown, reporting it in `TransformResult.Warnings`, rather than filing it under `Global`. Export finds or creates each prefix inside its namespace, creating a missing namespace on a real run and planning it on a dry run |
| `Network` | `string` | `Prefix.network` | Cani-Internal | Derived from the CIDR; not sent on export |
| `Broadcast` | `string` | `Prefix.broadcast` | Cani-Internal | Derived from the CIDR; not sent on export |
| `PrefixLen` | `int` | `Prefix.prefix_length` | **Mapped** | Imported directly; Nautobot derives it from `prefix` on export |
| `IPVersion` | `int` | `Prefix.ip_version` | **Mapped** | Imported directly; Nautobot derives it from `prefix` on export |
| `Type` | `PrefixType` | `Prefix.type` | **Mapped** | `container`, `network`, or `pool` |
| `Description` | `string` | `Prefix.description` | **Mapped** | Mapped when non-empty |
| `Location` | `uuid.UUID` | `PrefixLocationAssignment.location` | **Mapped** | Import resolves the first valid assignment; export sends `WritablePrefixRequest.location`, which creates the assignment, and retries unscoped on rejection |
| `VLAN` | `uuid.UUID` | `Prefix.vlan` (FK) | **Mapped** | Resolved through the imported/exported VLAN UUID map |
| `VRF` | `string` | — | Legacy | Pre-v1alpha7 single VRF name. The migration folds it into `VRFs` when exactly one VRF of that name exists in the namespace; otherwise it is retained and reported as an unresolved conflict rather than guessed, by validation and again by export. `add prefix --vrf` no longer writes it |
| `VRFs` | `[]uuid.UUID` | `VRFPrefixAssignment` (M2M) | **Mapped** | Canonical VRF memberships, validated to exist in the prefix's namespace; written by `add prefix --vrf` and `update prefix --vrf`/`--remove-vrf`. Import reads them from the `VRFPrefixAssignment` records, skipping a VRF that was not imported, and is authoritative: a re-import replaces the list, so a membership added locally and not yet exported is removed. Export creates the records idempotently (find-or-create per VRF/prefix pair, for new and existing prefixes) |
| `Parent` | `uuid.UUID` | `Prefix.parent` (FK) | **Mapped** | Import preserves the Nautobot parent (none when that parent was not imported); derivation fills only a missing parent, stays inside the namespace and tie-breaks equal lengths on UUID; exported parent-first |
| `Status` | `string` | `Prefix.status` (FK) | **Mapped** | Resolved by name, for `ipam.prefix` (§5, Statuses); falls back to provider default then `"Active"` |
| `Role` | `string` | `Prefix.role` (FK) | **Mapped** | Resolved by name when non-empty, for `ipam.prefix` (§5, Roles) |
| `Tenant` | `string` | `Prefix.tenant` (FK) | Not Mapped | |
| `Tags` | `[]string` | `Prefix.tags` | Partial | Import resolves tag names (`LinkTags`); export does not send them |
| `CustomFields` | `map[string]any` | `Prefix.custom_fields` | **Mapped** | One projection for every write (`customFieldProjection`): the object's custom fields as they are, plus any provider-metadata key `export.provider_metadata_fields` lists; `false`, `0` and `""` are sent; keys the response does not echo are counted as lossy |
| `ExternalIDs` | `map[string]uuid.UUID` | — | Cani-Internal | Tracks the source Nautobot UUID |
| `ProviderMetadata` | `map[string]any` | — | Cani-Internal | Private to the provider that wrote it; not exported unless `export.provider_metadata_fields` lists the key (§2a.6) |

### 2a.5 `CaniIPAddress` → Nautobot `IPAddress`

Source: `pkg/devicetypes/ipam_address.go`
Imported by `FetchIPAddresses()` + `MapIPAddresses()` + `ScopeIPAddresses()`;
exported in Phase 9 by `loadIPAddresses()` in `load_ipaddresses.go`, which files
each address in its parent prefix's namespace and reports an address without a
containing prefix instead of exporting it under `Global`. Import preserves the
Nautobot parent prefix and takes the address's namespace from it; an address
whose parent was not imported has no knowable scope and is left out, reported
in `TransformResult.Warnings`. After prefix merge, an address without a
provider-mapped parent is given the most-specific retained prefix inside its
intended namespace, and the parent is remapped to its canonical inventory UUID.

| Cani Field | Go Type | Nautobot Field | Status | Notes |
|---|---|---|---|---|
| `ID` | `uuid.UUID` | — | Cani-Internal | Primary key |
| `Host` | `string` | `IPAddress.host` | **Mapped** | Derived from `Address`; natural key together with the namespace (the mask is an attribute, not identity) |
| `MaskLength` | `int` | `IPAddress.mask_length` | **Mapped** | Imported; derived from `Address` for local additions |
| `Address` | `string` | `IPAddress.address` | **Mapped** | Display form; the merge key is the bare host within the namespace |
| `Namespace` | `string` | `IPAddress.namespace` (write-only on create) | Partial | Intent only: a parented address inherits its parent prefix's namespace, and a parent in another namespace is a validation error; the field records authored or imported scope for drafts. Empty means `Global`. Export sends the parent prefix's namespace and requires that parent to be in the inventory; import sets it from the parent prefix |
| `IPVersion` | `int` | `IPAddress.ip_version` | **Mapped** | Imported; derived from `Address` for local additions |
| `Type` | `IPAddressType` | `IPAddress.type` | **Mapped** | `host`, `dhcp`, or `slaac` |
| `IPRole` | `IPAddressRole` | `IPAddress.role` | **Mapped** | Resolved by name, for `ipam.ipaddress` (§5, Roles) |
| `DNSName` | `string` | `IPAddress.dns_name` | **Mapped** | |
| `Description` | `string` | `IPAddress.description` | **Mapped** | |
| `Parent` | `uuid.UUID` | `IPAddress.parent` (FK) | **Mapped** | Preserved from Nautobot on import; otherwise derived inside the intended namespace; resolved on export and required for it |
| `Interfaces` | `[]uuid.UUID` | `IPAddressToInterface` rows (`ipam/ip-address-to-interface`) | **Mapped** | Import fetches the join table (`FetchIPAddressToInterfaces`) and links each address to the ports the result placed, device-owned or module-owned, after every port exists (`LinkIPAssignments`); many-to-many (one address on several ports) is kept. On merge the IDs follow a device or module merged onto an existing record to the same-named ports it kept (`ReferenceRemaps.Interfaces`, which cable terminations follow too); the incoming address replaces the local one, assignments included, and an assignment to a port the kept record has no port of that name for is dropped and listed as unresolved rather than refusing the import. Export reads the rows an existing address already has and creates only the missing ones (`IPAssignmentsCreated` / `IPAssignmentsSkipped`); a row on a VM interface is reported and skipped, and the rows' `is_source`/`is_destination`/`is_default`/`is_preferred`/`is_primary`/`is_secondary`/`is_standby` flags are not modelled: import keeps the assignment and names every flag the row sets in `TransformResult.Warnings` |
| `NATInside` | `uuid.UUID` | `IPAddress.nat_inside` | Not Mapped | Remapped when supplied by another provider, but Nautobot import/export does not populate it |
| `Status` | `string` | `IPAddress.status` (FK) | **Mapped** | Resolved by name, for `ipam.ipaddress` (§5, Statuses) |
| `Tags` | `[]string` | `IPAddress.tags` | Partial | Import resolves tag names (`LinkTags`); export does not send them |
| `CustomFields` | `map[string]any` | `IPAddress.custom_fields` | **Mapped** | One projection for every write (`customFieldProjection`): the object's custom fields as they are, plus any provider-metadata key `export.provider_metadata_fields` lists; `false`, `0` and `""` are sent; keys the response does not echo are counted as lossy |
| `ExternalIDs` | `map[string]uuid.UUID` | — | Cani-Internal | Tracks the source Nautobot UUID |
| `ProviderMetadata` | `map[string]any` | — | Cani-Internal | Private to the provider that wrote it; not exported unless `export.provider_metadata_fields` lists the key (§2a.6) |

### 2a.6 `InventoryMetadata` / `CustomFieldDefinition` → Nautobot Custom Fields

Source: `pkg/devicetypes/inventory_metadata.go`
Exported in Phase 0a by `EnsureCustomFields()` in `lookup_custom_fields.go`.
Runs before any object phases so custom-field definitions exist before objects
that carry values for them are created.

Import fetches `extras/custom-fields` and `extras/custom-field-choices`
(`MapCustomFields` in `transform/map_custom_fields.go`) into the catalog, so an
inventory imported from one Nautobot carries the definitions its values need
when it seeds another. Only the content types CANI exports are kept; a
definition that applies to none of them is left out and reported.

Transform metadata merges include complete custom-field definitions, keyed by
`Key`. Existing local definitions win on reimport, matching the metadata catalog's
add-only merge policy. New definitions use the same validation as `AddCustomField`;
validation errors reject the complete transform without partially applying it.

#### Custom-field value semantics (every object family)

- **One projection.** Every create, bulk-create and `--merge` PATCH builds its
  `custom_fields` with `customFieldProjection` (`export/custom_fields_payload.go`),
  and `--merge` compares with the same set, so the write and the comparison
  cannot disagree.
- **Custom fields are the only source.** An object's `CustomFields` are sent
  as they are. `ProviderMetadata` is not exported: it belongs to the provider
  that wrote it. A role, location or height named there sets nothing either;
  `Role`, the device's placement and `UHeight` are the only sources of those
  Nautobot fields.
- **Opting provider metadata in.** The export option `provider_metadata_fields`
  lists the provider-metadata keys to send as custom fields, and
  `--provider-metadata-field` replaces that list for one export. An entry is
  `provider.key`, which sends `providerMetadata.<provider>.<key>` as the
  custom field `key`, or `provider.key=custom_field`, which sends it under
  another name. The provider is the text before the first dot, and only that
  provider's bucket is read. A listed key belongs to its provider, so its
  value is sent in place of a custom field of the same name; while the two
  differ the export names the object and the key (never the value), at the
  comparison when there is one, so the note is made whether or not a write
  follows. The list defines nothing: the custom field needs a definition for
  the object's content type, in the inventory or already in Nautobot, like
  any other.
- **Import leaves provider metadata alone.** A custom field that import reads
  back sets the custom field and nothing else. No provider's bucket is
  touched, the importing system's own included. A bucket key that is not
  listed is not exported, so there is no copy to retire. A listed key stays
  its provider's: an edit made to that custom field in Nautobot is imported
  as the object's custom field and overwritten by the next export, which
  makes the note described above.
- **Falsy values travel.** `false`, `0` and `""` are sent. Nautobot fills an
  *omitted* key from the definition's default, so omission and `false` are
  different writes.
- **Nautobot accepts undefined keys with a 2xx and never exposes them.** For a
  key with no definition for the object's content type, `CustomFieldModel.clean()`
  logs a server-side warning and keeps the value in the object's data, but the
  API omits it from every response. The export compares the keys it sent with
  the `custom_fields` the response carries and counts each missing key as lossy
  (`CustomFieldsDropped`, named per object and key in the log and the summary).
- **Definition drift under `--merge`.** `type` and `key` are immutable in
  Nautobot and are never PATCHed; a type mismatch is reported. `content_types`
  is sent as remote ∪ local and never shrunk, because removing a content type
  makes Nautobot delete the field's values on every object of that type; a
  remote-only content type is reported and kept.

| Cani Field | Go Type | Nautobot Object | Status | Notes |
|---|---|---|---|---|
| `CustomFieldDefinition.Key` | `string` | `CustomField.key` | **Mapped** | Internal field name; used as the stable idempotency key |
| `CustomFieldDefinition.Label` | `string` | `CustomField.label` | **Mapped** | Human-readable display name |
| `CustomFieldDefinition.Type` | `string` | `CustomField.type` | **Mapped** | text, integer, boolean, date, url, json, select, multi-select, markdown |
| `CustomFieldDefinition.ContentTypes` | `[]string` | `CustomField.content_types` | **Mapped** | e.g. `dcim.device`, `dcim.rack` |
| `CustomFieldDefinition.Description` | `string` | `CustomField.description` | **Mapped** | Mapped when non-empty |
| `CustomFieldDefinition.Required` | `bool` | `CustomField.required` | **Mapped** | |
| `CustomFieldDefinition.Default` | `any` | `CustomField.default` | **Mapped** | |
| `CustomFieldDefinition.Choices` | `[]string` | `CustomFieldChoice.value` | **Mapped** | One choice object per value; idempotent |
| `CustomFieldDefinition.Weight` | `int` | `CustomField.weight` | **Mapped** | Mapped when non-zero |
| - | - | `CustomField.validation_minimum`, `validation_maximum`, `validation_regex` | Not Mapped | Not modelled by the catalog; import names a definition that sets one (never the value), and a fresh destination gets the definition without it |
| - | - | `CustomField.filter_logic` | Not Mapped | Not modelled; a destination definition gets Nautobot's default `loose`, and import names a definition that sets another |
| - | - | `CustomField.grouping`, `advanced_ui`, `scope_filter` | Not Mapped | Not modelled; import names a definition that sets one |
| - | - | `CustomFieldChoice.weight` | Not Mapped | Choices keep their order; export recreates them with weights 100, 200, …, and import names a field whose weights differ from those |

---

## 3. Template vs. Instance Fields

Racks, Devices, and Modules carry both **template fields** (from the YAML library, used to create Nautobot type objects) and **instance fields** (from the user's inventory, used to create Nautobot instances). Understanding the split is critical for the mapper.

### Device: template → `DeviceType`, instance → `Device`

| Template Fields (→ DeviceType) | Instance Fields (→ Device) |
|---|---|
| `Model`, `Manufacturer`, `PartNumber` | `Name`, `Serial`, `AssetTag` |
| `UHeight`, `IsFullDepth`, `SubdeviceRole` | `Status`, `Role`, `Platform` |
| `Interfaces`, `ConsolePorts`, `PowerPorts` | `Rack`, `Location`, `RackPosition`, `Face` |
| `ModuleBays`, `DeviceBays` | `Parent`, `ParentBay`, `Children`, `ParentDevice` |
| `Identifications` | `Tenant`, `Tags`, `CustomFields` |

### Module: template → `ModuleType`, instance → `Module`

| Template Fields (→ ModuleType) | Instance Fields (→ Module) |
|---|---|
| `Model`, `Manufacturer`, `PartNumber`, `Comments` | `Serial`, `AssetTag`, `Status`, `Role` |
| | `ParentDevice`, `ModuleBayName`, `Location` |

`Interfaces` come from the library type but are exported as `Interface` instances owned by the
module; no `InterfaceTemplate` is created on the `ModuleType`. `Name` has no Nautobot field (see
§2.4).

### Rack: no separate Nautobot type object

| Template Fields (informational only) | Instance Fields (→ Rack) |
|---|---|
| `Manufacturer`, `Model`, `PartNumber` | `Name`, `Location`, `Status`, `Role` |
| `DeviceBays`, `ModuleBays` | `UHeight`, `OuterWidth`, `OuterDepth` |
| | `RackType`, `Serial`, `AssetTag` |

### Cable & FRU: no Nautobot type object

YAML library definitions populate instance fields directly. The slug resolves to a definition that pre-fills `CableCategory`, `ConnectorType`, `Length`, `Color` (cables) or `Manufacturer`, `Model`, `Description` (FRUs). No separate type object is created in Nautobot.

---

## 4. Relationship Model

All relationships are expressed as single-direction FKs on the child object — matching Nautobot's model. Reverse pointers (`Children`, `Racks`, `Devices`, `OccupiedSlots`) are **rebuilt at load time** by `VerifyParentChildRelationships()` in `inventory_relationships.go`.

### 4.1 Relationship Table

| Relationship | Child Field (source of truth) | Nautobot FK | Cani Reverse (rebuilt) |
|---|---|---|---|
| Location → Location | `CaniLocationType.Parent` | `Location.Parent` | `CaniLocationType.Children` |
| Rack → Location | `CaniRackType.Location` | `Rack.Location` | `CaniLocationType.Racks` |
| Device → Rack | `CaniDeviceType.Parent` (when target is a rack) | `Device.Rack` + `Device.Position` + `Device.Face` | `CaniRackType.Devices` + `.OccupiedSlots` |
| Device → Device | `CaniDeviceType.Parent` (when target is a device) + `.ParentBay` | `DeviceBay.InstalledDevice` (read back as `Device.ParentBay`) | `CaniDeviceType.Children` |
| Module → Device | `CaniModuleType.ParentDevice` + `.ModuleBayName` | `Module.Device` + `Module.ModuleBay` | — |
| FRU → Device | `CaniFruType.Device` | `InventoryItem.Device` | — |
| FRU → FRU | `CaniFruType.Parent` | `InventoryItem.Parent` | — |
| Cable → Interface | `CaniCableType.TerminationA/B` + `TerminationA/BDevice` + port name | `Cable.TerminationAId/BId` + content types | — |

### 4.2 The Overloaded `Parent` Field

`CaniDeviceType.Parent` is overloaded — it can point to either a rack UUID or another device UUID. The mapper resolves this with a sequential check:

1. Look up `Parent` in `inventory.Racks` → if found, map to `Device.Rack` + `Device.Position` + `Device.Face`
2. Look up `Parent` in `inventory.Devices` → if found, the device is a child: it is created with the ancestor rack but no position or face, then installed into the parent's `ParentBay` in Phase 2b
3. If neither, report error

`ParentBay` is only meaningful when `Parent` is a device. `Inventory.InstallInBay()` in `device_bays.go` assigns it (used by `add device --parent/--bay`, `update device --parent/--bay`): the bay must exist on the parent's device type, be free, and allow the child's slug; an empty bay name picks the first free bay. Device-bay defaults expanded by `ExpandChildren()` also record their bay. A parent device without device bays accepts children without a bay, as before.

The `rebuildDeviceRelationships()` function in `inventory_relationships.go` performs the same logic at load time, setting the explicit FK fields:
- `device.Rack = device.Parent` (when parent is a rack)
- `device.ParentDevice = device.Parent` (when parent is a device)
- `device.Location` is the rack's unless the device records a location that holds the rack's, and the parent device's for a device installed in one (`device_location.go`)

### 4.3 Relationship Verification

`VerifyParentChildRelationships()` runs eight phases:

1. **`rebuildLocationRelationships()`** — Clears and rebuilds `Location.Children` from `Parent`
2. **`rebuildRackRelationships()`** — Clears and rebuilds `Location.Racks` from `Rack.Location`
3. **`rebuildDeviceRelationships()`** — Clears and rebuilds `Rack.Devices`, `Device.Children`, and explicit FK fields from `Device.Parent`
4. **`validateModuleRelationships()`** — Verifies `Module.ParentDevice` exists in `Devices`
5. **`validateFruRelationships()`** — Verifies `FRU.Device` and `FRU.Parent` exist
6. **`validateCableRelationships()`** — Verifies cable termination devices and interfaces exist
7. **`detectCircularLocationRefs()`** — Cycle detection on location parent chains
8. **`detectCircularDeviceRefs()`** — Cycle detection on device parent chains

### 4.4 Hierarchy Diagram

```
CaniLocationType (site/building/floor/room)
  └─ CaniLocationType.Parent → parent Location
  └─ owns → CaniRackType (via Rack.Location)
       └─ contains → CaniDeviceType (via Device.Parent → rack)
            ├─ children → CaniDeviceType (via Device.Parent → device, in Device.ParentBay)  [chassis→blade]
            ├─ modules → CaniModuleType (via Module.ParentDevice)
            ├─ frus → CaniFruType (via FRU.Device)
            │    └─ nested → CaniFruType (via FRU.Parent)
            └─ interfaces → InterfaceSpec[] (embedded, not normalized)
                 └─ connected by → CaniCableType (via Cable.TerminationA/B)
```

---

## 5. Export Pipeline

The multi-phase export pipeline is orchestrated by `Load()` in `pkg/provider/nautobot/export/load.go`.
Each loader records the Nautobot ID of an object it found or created on the
record's `ExternalIDs`. A dry run records no ID for anything it would create
and none at all for the IPAM records: it plans missing namespaces and
reference data, hands out placeholder IDs that never reach the inventory, and
`cani alpha export --dry-run` does not save the inventory, so the next import
cannot mistake a placeholder for a conflicting source identity. A location,
rack or device a dry run finds keeps its real ID in memory; a dry run
requested through the provider's `export.dry_run` setting alone is reported
back through the `ExportDryRunner` capability, so the command skips the save
for it as well.

**Roles.** Every phase that sends a role resolves it with
`GetRoleFor(name, contentType)` in `export/rack_role.go`, for the content type
of the object that carries it: `dcim.rack`, `dcim.device`, `dcim.interface`,
`dcim.module`, `ipam.vlan`, `ipam.prefix` or `ipam.ipaddress`. With
`create_roles` set, a role Nautobot lacks is created for that content type
alone, and a role that does not list it gains it; the update is built from a
fresh read of the role, so no content type is dropped, and a role is never
given a content type no exported object uses. Without the option no role is
changed: a device or an interface whose role does not list its content type
fails, and a rack, module, VLAN, prefix or IP address is created without the
role, which a warning names.

**Statuses.** Every phase that sends a status resolves it with
`GetStatusFor(name, contentType)` in `export/lookup_status.go`, for the content
type of the object that carries it: `dcim.location`, `dcim.rack`,
`dcim.device`, `dcim.module`, `dcim.interface`, `dcim.cable`, `ipam.vrf`,
`ipam.vlan`, `ipam.prefix` or `ipam.ipaddress`. With `create_statuses` set, a
status Nautobot lacks is created for that content type alone, and a status
that does not list it gains it; the update is built from a fresh read of the
status, so no content type is dropped, and a status is never given a content
type no exported object uses. Without the option no status is changed: an
object whose status does not list its content type fails with an error that
names both, and a VRF is created without the status, which a warning names.
The pre-flight looks a status up by name alone, with `GetStatus`.

### Phase 0a: Custom Fields

Implemented in `EnsureCustomFields()` in `lookup_custom_fields.go`. Iterates `inventory.ListCustomFields()`. For each `CustomFieldDefinition`:
- Looks up existing field by key
- Creates the field if missing (skipped under `--dry-run`)
- Under `--merge`, reconciles label, description, required, weight and added content types; never changes `type` or `key` and never removes a content type (see §2a.6)
- For `select`/`multi-select` types, ensures each declared choice exists (skipped under `--dry-run`)

Must run before Phase 0b so locations/devices/VLANs carrying custom-field values reference valid definitions.

### Phase 0b: Locations

Implemented in `loadLocations()` in `load_locations.go`. Iterates `inventory.Locations` in topological order (BFS from roots, parents before children). For each location:
- Resolves `LocationType` by name (defaults to `"Site"` if empty), auto-creates if `create_location_types` is enabled
- Resolves `Parent` FK from previously created locations
- Resolves `Status` (`location.Status` → provider default → `"Active"`)
- Maps all optional fields: `Facility`, `Description`, `PhysicalAddress`, `ShippingAddress`, `ContactName`, `ContactPhone`, `ContactEmail`, `TimeZone`, `Latitude`, `Longitude`, `Asn`, `Comments`, `CustomFields`
- Creates via `DcimLocationsCreate` and caches result for downstream rack/device FK resolution

### Phase 1: Racks

Iterates `inventory.Racks`. For each rack:
- Reuses a recorded Nautobot ID only when the destination holds it (`DcimRacksRetrieve`; a 404 drops the stale ID with a warning, as for devices and modules), otherwise finds the rack by name and creates it when missing, so an inventory imported from one Nautobot seeds another
- Resolves `rack.Location` through the inventory hierarchy, descending to the deepest child location that supports racks; falls back to the provider default or `"Default"`
- Resolves status (`rack.Status` → default → `"Active"`)
- Creates via `DcimRacksCreate` with `Name`, `Location`, `Status`, `Role`, dimensions/unit, width, rack type, facility ID, serial, asset tag, descending-units flag, comments, and tags
- Also checks `inventory.Devices` for legacy rack-type devices (fallback)

### Phase 2: Devices

Iterates `inventory.Devices` where `ClassifyForNautobot(string(device.Type)) == CategoryDevice`. For each:
- Checks if device already exists by name
- If exists and `--merge`: updates via `DcimDevicesPartialUpdate`
- If exists and no `--merge`: skips with conflict info
- If new: creates via `DcimDevicesCreate` using `MapToWritableDeviceRequest()`
- Maps `Comments` and `Face` (via `setDeviceFace()`) in both create and patch paths; tags are sent on create
- Sends the platform on create and patch (`setDevicePlatform()` in `device_platform.go`): the device's own, else its manufacturer's default from `default_platforms` for a switch or unclassified device that holds no devices in bays. A `--merge` PATCH sends a default only when the Nautobot device has no platform, so one set there by hand is kept. A platform Nautobot limits to another manufacturer's device types is left off. `--merge` lists a platform change only when the PATCH can send it (`compareForMerge()` in `device_platform_plan.go`), so a platform left off never updates a device on its own. The summary counts the devices sent a default and the platforms left off
- Child devices (parent is a device, or `SubdeviceRole == "child"`) get the rack but no `Position` or `Face` (`setRackSlot()` in `child_device.go`); diff and swap detection skip those fields for them

### Phase 2b: Device bays

Implemented in `loadDeviceBays()` in `load_device_bays.go`. For each device with a `ParentBay` whose parent and self both resolved to Nautobot IDs in Phase 2:
- Looks up the bay by name on the parent device (`DcimDeviceBaysList`); creates it with `DcimDeviceBaysCreate` when the parent's device type has no matching bay template
- Skips when the bay already holds the child; reports an error when it holds a different device
- Otherwise PATCHes `installed_device` via `DcimDeviceBaysPartialUpdate`

Nautobot only accepts the install when the parent's device type is `subdevice_role: parent` and the child's is `child`. Counts are reported as `DeviceBaysInstalled` / `DeviceBaysSkipped`.

On import, `FetchDeviceBays()` reads all device bays and `ApplyDeviceBays()` in `transform/map_device_bays.go` re-parents each installed device to the bay's device with the bay name, clearing its own position and face. A merge keeps an existing `ParentBay` when the incoming device has none.

### Phase 3: Interfaces

For each device created/found in Phase 2:
- Gets interface specs from `device.Interfaces` (from YAML library) or falls back to hardcoded defaults based on `device.Type`
- Creates each interface via `DcimInterfacesCreate` with device FK, name, type, status
- Caches created interface IDs for cable creation

### Phase 4: Modules

Implemented in `loadModules()` in `load_modules.go`. Iterates `inventory.Modules` with spares first (`moduleExportOrder()`), so a module a swap stores vacates its bay before the module the swap installs claims it. For each module:
- Resolves the placement (`load_module_placement.go`): an installed module's parent device Nautobot ID from Phase 2 and its `ModuleBay` (found or created by `ModuleBayName`), or a spare's location; a dry run plans the bay, and plans the whole placement when Phase 2 only planned the parent
- Finds the module Nautobot already holds (`load_module_match.go`): by recorded external ID first (`DcimModulesRetrieve`; a 404 drops the stale ID with a warning), otherwise by the occupant of its bay or, for a spare, by serial
- Leaves a found module that sits where the inventory places it (`Skipped module (already exists)`); moves one that does not with `--merge` by PATCHing `parent_module_bay` or `location` and clearing the other (`Moved module`), after refusing a bay another module holds; without `--merge` reports it (`Skipped module (placement differs; use --merge to move)`) and counts it among the objects not exported as authored
- Gets or creates `ModuleType` (from YAML library: `Model`, `Manufacturer`, `PartNumber`, `Comments`)
- Creates `Module` with `ModuleType` FK, `Status`, exactly one of `ParentModuleBay` or `Location`, and optional `Serial`, `AssetTag`, `Role`
- Creates via `DcimModulesCreate`, then records the module's Nautobot ID for this run (`LookupCache.RecordModule`), or marks the module planned in a dry run (`PlanModule`); later phases resolve module-owned ports through that record, never through a persisted external ID

### Phase 5: FRUs

Implemented in `loadFrus()` in `load_frus.go`. Iterates `inventory.Frus` in topological order (BFS from roots). For each FRU:
- Resolves parent device Nautobot ID from cache
- Resolves `Manufacturer` FK by name
- Maps `PartNumber` → `PartId`, `Description`, `Label`, `Serial`, `AssetTag`, `Discovered`
- Resolves `Parent` FK for nested FRUs from previously created InventoryItems
- Creates via `DcimInventoryItemsCreate`

### Phase 6: Cables

Iterates `inventory.Cables`. For each cable:
- Resolves both termination devices from `inventory.Devices`, and the owning module of a module-owned port from the interface index
- Looks up Nautobot device IDs from Phase 2 results, and module IDs from the record Phase 4 made this run; a dry run previews a cable whose end belongs to a device or module the run only planned instead of looking its interface up
- Finds interface IDs via fuzzy name matching through the cache, on the module for a module-owned port
- Checks for existing cables to avoid duplicates
- Maps `Color` (RGB hex) when non-empty
- Resolves `Type` via `resolveCableType()`: `CableType` → `CableCategory` → `ConnectorType` → slug fallback
- Creates via `DcimCablesCreate` with termination FKs, label, type, length, color, status

### Phase 6c: VRFs

Implemented in `loadVRFs()` in `load_vrfs.go`. Iterates `inventory.VRFs`. Resolves the VRF's namespace first (`ensureNamespace()`: created on a real run, planned on a dry run, because Nautobot rejects a VRF lookup filtered by a namespace it does not hold), then find-or-create by name within it, several matches being an error; resolves status/tags. After creating/skipping the VRF, iterates `vrf.Devices` and calls `ensureVRFDeviceAssignment()` to create `VRFDeviceAssignment` links (find-or-create). VRFs are created **before** interface enrichment so interface `VRF` references resolve; the VRF cache is keyed by namespace with a by-name index so a bare reference resolves while it is unique.

### Phase 7: VLANs

Implemented in `loadVLANs()` in `load_vlans.go`. Iterates `inventory.VLANs`. Find-or-create scoped to the VLAN's location; the create request's `location` field materializes a Nautobot 3.2 `VLANLocationAssignment`. Caches created VLAN IDs for interface enrichment and prefix FK resolution. Sends the VLAN's `CustomFields`, and any provider-metadata key the export options list, as the `custom_fields` payload on create.

### Phase 7b: Interface enrichment

Implemented in `enrichInterfaces()` in `load_interface_enrich.go` and, for module-owned ports, `enrichModuleInterfaces()` in `load_module_enrich.go`. PATCHes existing Nautobot interfaces with LAG, mode, untagged/tagged VLANs, and VRF (see §2a.1); a module port is looked up on its module, and its references resolve against the module's parent device (LAG on the device, VRF assigned to the device, VLANs in the device's location), which is how Nautobot validates them through `Interface.parent`. A module that a dry run only plans has its port enrichment reported rather than looked up. Runs after VRFs and VLANs exist so the FK references resolve. Unresolved references are logged as warnings and skipped; an interface VRF name that exists in several exported namespaces must be qualified as `namespace/name`.

### Phase 8: Prefixes

Implemented in `loadPrefixes()` in `load_prefixes.go`. Iterates `inventory.Prefixes` parent-first. Find-or-create by CIDR within the prefix's namespace, scoped to location; the create request's `location` field materializes a Nautobot 3.2 `PrefixLocationAssignment`. Resolves the optional VLAN FK from Phase 7. `ensureVRFPrefixAssignments()` in `load_vrf_prefix_assignments.go` then links the prefix to each VRF in `VRFs`, find-or-create per pair so a re-export creates no duplicate (a VRF's existing assignments are listed once per export, not once per prefix), and reports a legacy `VRF` name that never resolved into a membership.

### Phase 9: IP Addresses

Implemented in `loadIPAddresses()` in `load_ipaddresses.go`. Iterates `inventory.IPAddresses`. Find-or-create by host within the parent prefix's namespace (the mask is an attribute); an address without a containing prefix in the inventory is reported. Resolves the parent prefix and assigns the address to its interface(s): for an address Nautobot already held, the existing `ipam/ip-address-to-interface` rows are read first and counted as skipped, so a repeated export posts no duplicate (`load_ipaddress_assignments.go`). The join row has no change-log entry of its own (Nautobot 3.2 records its creation as an update of the address and of the interface), so the round-trip specs count its rows directly as well as reading the object-change ledger.

### Phase 10: Relationships

Implemented in `loadRelationships()` in `load_relationships.go`. Creates Nautobot relationship associations for `CaniDeviceType.AssignedVLANs` (device↔VLAN) and `CaniDeviceType.BMCParent` (device↔device BMC).

### Phase 11: Primary IPs

Implemented in `loadPrimaryIPs()` in `load_primary_ips.go`. PATCHes devices that have `PrimaryIPv4` or `PrimaryIPv6` set, resolving each family independently to its Nautobot IP UUID: the ID Phase 9 loaded in this run when there is one, else the one recorded on the address, so a dry run previews the PATCH without recording anything. Runs after IP address creation (Phase 9) so the FKs are available. Aggregates per-device errors rather than aborting on the first failure.

---

## 6. Classification Routing

`ClassifyForNautobot()` in `registry.go` determines how each hardware type is handled during export:

| CANI `Type` Constants | Category | Export Behavior |
|---|---|---|
| `rack`, `cabinet` | `CategoryRack` | Phase 1 → Nautobot `Rack` |
| `chassis`, `blade`, `node`, `nodecard`, `switch`, `mgmt-switch`, `hsn-switch`, `cabinet-pdu`, `cdu` | `CategoryDevice` | Phase 2 → Nautobot `Device` |
| `nic`, `gpu`, `cpu`, `memory`, `power-supply` | `CategoryModule` | Phase 4 → Nautobot `Module` + `ModuleType` + `ModuleBay` |
| `cable` | `CategoryCable` | Phase 6 → Nautobot `Cable` |
| `fru` | `CategoryFru` | Phase 5 → Nautobot `InventoryItem` |

---

## 7. Improvement Suggestions

### High Impact — IMPLEMENTED

1. **~~Export `CaniLocationType` properly~~** — ✅ Implemented in `load_locations.go`. Topological sort walks locations root-first. `LocationType` resolved by name (defaults to `"Site"`). Parent FKs wired. All optional fields mapped.

2. **~~Export `CaniModuleType`~~** — ✅ Implemented in `load_modules.go`. Creates `ModuleType` + `ModuleBay` + `Module`. Template fields → `ModuleType`, instance fields → `Module`. Parent device bay resolved dynamically.

3. **~~Export `CaniFruType`~~** — ✅ Implemented in `load_frus.go`. Topological sort for nested FRUs. Maps `PartNumber` → `PartId`, `Manufacturer` → FK, `Device` → FK, `Parent` → FK, `Description`, `Label`.

4. **~~Map free-win fields~~** — ✅ All wired:
   - `CaniRackType.OuterWidth/OuterDepth` → `Rack.OuterWidth/OuterDepth` (in `createRackFromCaniRack()`)
   - `CaniRackType.Comments` → `Rack.Comments` (in `createRackFromCaniRack()`)
   - `CaniCableType.Color` → `Cable.Color` (in `createCaniCableType()`)
   - `CaniDeviceType.Comments` → `Device.Comments` (in `MapToWritableDeviceRequest()`, `MapToNautobotDevice()`, `MapToPatchRequest()`)
   - `CaniDeviceType.Face` → `Device.Face` via `setDeviceFace()` (in `MapToWritableDeviceRequest()`, `MapToPatchRequest()`)
   - `CaniFruType.Description` → `InventoryItem.Description` (in `createFruFromCani()`)
   - `CaniFruType.Label` → `InventoryItem.Label` (in `createFruFromCani()`)

### Medium Impact — IMPLEMENTED

5. **~~Promote `Role` from `ProviderMetadata` to first-class field~~** — ✅ Implemented in `resolveRole()` in `mapper.go`. `device.Role` is the only source, then the provider default, then `"Generic"`; a role held in `ProviderMetadata` is no longer read.

6. **~~Add `SubdeviceRole` to DeviceType auto-creation~~** — ✅ Implemented in `CreateDeviceTypeFromLocal()` in `lookup.go`. Maps `"parent"` → `nautobotapi.Parent` and `"child"` → `nautobotapi.Child` via `ParentChildStatus.FromSubdeviceRoleEnum()`.

7. **~~Improve cable type mapping~~** — ✅ Implemented via `resolveCableType()` in `load_cable_types.go`. Four-tier resolution: (1) explicit `CableType` field → direct enum lookup, (2) `CableCategory` → enum lookup, (3) `ConnectorType` → heuristic mapping, (4) legacy slug-based fallback. Full `CableTypeChoices` coverage via `cableTypeMap` and `connectorToCableType` tables.

8. **~~Use actual `Face` value~~** — ✅ Implemented via `setDeviceFace()` in `export/ref_write.go`. Maps `"front"` → `FaceEnumFront`, `"rear"` → `FaceEnumRear`, empty → nil (Nautobot default).

8a. **~~Install child devices in device bays~~** — ✅ Implemented. `CaniDeviceType.ParentBay` records the bay; Phase 2b (`load_device_bays.go`) installs children on export and `ApplyDeviceBays()` restores them on import. Child devices no longer send rack position or face, which Nautobot rejects.

### Lower Priority

9. **~~Normalize interfaces into `Inventory.Interfaces`~~** — ✅ Implemented. Added `Interfaces map[uuid.UUID]*CaniInterface` to `Inventory` struct in `inventory.go`. `rebuildInterfaceRelationships()` in `inventory_relationships.go` populates the map from device and module `Interfaces` slices during `VerifyParentChildRelationships()`. `GetInterfaceByID()` in `inventory_queries.go` rewritten from O(n×m) scan to O(1) map lookup. Added `GetInterfacesByDevice()` helper. `CaniInterface` YAML tags fixed from PascalCase to snake_case.

10. **YAML/JSON tag style — NetBox devicetype-library parity (do NOT "standardize" to snake_case)** — The devicetype YAML schema mirrors the upstream NetBox devicetype-library, which is the source of truth. Component-collection keys are **kebab-case** and MUST stay that way: `console-ports`, `power-ports`, `module-bays`, `device-bays`, `allowed-children`, `hardware-type`. 50+ on-disk library files (`device-types/`, `rack-types/`, `module-types/`, …) and the `yaml:"…"` struct tags use these exact kebab keys, so renaming them to snake_case breaks loading the entire hardware library. NetBox scalar fields and entry sub-fields keep their upstream snake_case names (`part_number`, `u_height`, `is_full_depth`, `subdevice_role`, `weight_unit`, `mgmt_only`, `maximum_draw`); JSON tags are camelCase. This split is intentional NetBox parity, not a tag-convention violation.

11. **~~Clean stale netbox references~~** — ✅ Implemented. Removed 3 stale Makefile targets (`netbox-dt-schema`, `netbox-mt-schema`, `nbschema`) that referenced the deleted `pkg/netbox/` directory. No stale Go import references remained. AGENTS.md mentions of "NetBox" refer to the schema origin and are valid documentation.

---

## 8. Key File Index

| Purpose | Path |
|---|---|
| Inventory struct | `pkg/devicetypes/inventory.go` |
| Inventory queries | `pkg/devicetypes/inventory_queries.go` |
| CaniType interface | `pkg/devicetypes/cani_type.go` |
| CaniLocationType | `pkg/devicetypes/cani_location_types.go` |
| CaniRackType | `pkg/devicetypes/cani_rack_types.go` |
| CaniDeviceType | `pkg/devicetypes/cani_device_types.go` |
| CaniModuleType | `pkg/devicetypes/cani_module_types.go` |
| CaniCableType | `pkg/devicetypes/cani_cable_types.go` |
| CaniFruType | `pkg/devicetypes/cani_fru_types.go` |
| Component specs | `pkg/devicetypes/component_specs.go` |
| Type enums & classification | `pkg/devicetypes/registry.go` |
| Relationship rebuild logic | `pkg/devicetypes/inventory_relationships.go` |
| Device bay assignment | `pkg/devicetypes/device_bays.go` |
| Lookup functions | `pkg/devicetypes/all.go` |
| Nautobot mapper | `pkg/provider/nautobot/export/mapper.go` |
| Nautobot child-device placement | `pkg/provider/nautobot/export/child_device.go` |
| Nautobot export pipeline | `pkg/provider/nautobot/export/load.go` |
| Nautobot device bay export | `pkg/provider/nautobot/export/load_device_bays.go` |
| Nautobot device bay import | `pkg/provider/nautobot/transform/map_device_bays.go` |
| Nautobot location export | `pkg/provider/nautobot/export/load_locations.go` |
| Nautobot module export | `pkg/provider/nautobot/export/load_modules.go` |
| Nautobot FRU export | `pkg/provider/nautobot/export/load_frus.go` |
| Nautobot lookup cache | `pkg/provider/nautobot/export/lookup.go` |
| Generated Nautobot API client | `pkg/nautobot/nautobot_api.go` |
