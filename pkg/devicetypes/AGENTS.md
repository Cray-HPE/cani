# Devicetypes Package

## Purpose

The devicetypes package is a **foundational piece** of CANI. It defines the data structures for hardware inventory and provides the embedded hardware type library. Every device in a CANI inventory must have a corresponding YAML definition based on NetBox's devicetype-library schema. The package is provider-agnostic — its types model generic hardware hierarchy that can be exported to Nautobot, NetBox, or other systems.

## Layout

| File | Purpose |
|------|---------|
| `cani_type.go` | `CaniType` interface — shared contract for all DCIM and IPAM inventory types |
| `cani_device_types.go` | `CaniDeviceType` struct — devices (chassis, blades, switches, nodes, PDUs, CDUs) |
| `cani_rack_types.go` | `CaniRackType` struct — racks and cabinets |
| `cani_module_types.go` | `CaniModuleType` struct — modules (NICs, GPUs, CPUs, memory, PSUs) |
| `cani_cable_types.go` | `CaniCableType` struct — cables (DAC, AOC, fiber, Cat) |
| `cani_fru_types.go` | `CaniFruType` struct — field-replaceable units / inventory items |
| `cani_location_types.go` | `CaniLocationType` struct — locations (site, building, floor, room) |
| `inventory.go` | `Inventory` struct — DCIM, interface, IPAM, and metadata collections + `TransformResult` dedup helper |
| `inventory_crud.go` | Shared add/remove operations and relationship verification |
| `inventory_merge_devices.go` | Device merge; `IdentityValue` reads a declared identity key from whichever bucket holds it |
| `inventory_merge_locations.go` | Location and rack natural-key merges |
| `inventory_merge_components.go` | Module and FRU natural-key merges |
| `inventory_merge_cables.go` | Cable identity and endpoint-based merge |
| `inventory_merge_ipam.go` | VLAN, prefix, IP address, and VRF merges |
| `transform_merge.go` | Atomic full-result merge transaction |
| `transform_remap.go` | Canonical UUID remapping and IPAM parent derivation |
| `inventory_add_remove.go` | Single-item add/remove with validation and relationship rebuild |
| `inventory_queries.go` | Location, rack, component, and interface query helpers |
| `inventory_device_queries.go` | Device lookup, connectable lookup, module-bay occupancy, and parent-kind checks |
| `inventory_ports.go` | `Ports` and `FindPorts`: the interfaces that can be named on a device or a module, a module's qualified by its bay, and the rule that reads a name |
| `cable_fit.go` | `ConnectorFits`: whether a cable type's connectors seat in the cage of a port (RJ45, SFP, QSFP, OSFP) |
| `cable_preview.go`, `cable_preview_fields.go` | `PreviewCables`: what merging a result will do with the cables it carries, read before the merge |
| `inventory_validate.go` | Full-inventory referential validation; `BrokenReferences()` is the structured form consumed by `Validate()` and by `pkg/lint` rule `REF001` |
| `inventory_relationships.go` | Rebuilds and validates parent/child relationships at load time |
| `inventory_index.go` | O(1) provider-key lookup index for device dedup during merge |
| `inventory_orphans.go` | Orphan detection for devices and racks without parents |
| `component_specs.go` | Spec types: `InterfaceSpec`, `ConsolePortSpec`, `PowerPortSpec`, `ModuleBaySpec`, `DeviceBaySpec`, `Identification` |
| `registry.go` | `Type` and `Category` enums, `ClassifyForNautobot()`, global registries |
| `all.go` | Lookup functions: `GetBySlug`, `GetByPartNumber`, `GetByManufacturerModel`, `Register*` |
| `lookup_any.go` | `LookupAny()` — cross-registry slug/PN search (rack→device→module→cable) |
| `lookups.go` | Scored lookup: `Lookup`, `LookupScored`, `LookupModule`, `FuzzyMatchAll`, `scoreFields` |
| `classify.go` | `SuggestTypes()` — query decomposition and hardware-type fallback for unclassified devices |
| `classify_interactive.go` | Interactive classification prompt (`PromptForDeviceType`, `searchSlugs`) |
| `constructors.go` | Factory functions for creating typed inventory entries |
| `suggest_parent.go` | `SuggestParents(inv, orphan, max, identityKeys)` — scored parent suggestions for orphan devices/racks; a declared identity key both record in one provider's bucket scores by prefix |
| `reparent_interactive.go` | Interactive parent assignment prompt (`PromptForParent`) |
| `resolve_plan.go` | `ResolvePlan` — serializable parent assignment plan (write, read, apply) |
| `provider_metadata.go` | Provider metadata helpers, each scoped to one provider's bucket (`GetProviderSubMap`, `SetProviderMeta`, `SetImportSource`, `GetImportSource`) |
| `provider_metadata_validate.go` | Reports provider metadata that is in no provider's bucket, and buckets no registered provider owns (part of `RebuildDerivedState`) |
| `provider_buckets.go` | `RegisterProviderBucket` — the providers that are built in, told by `provider.Register`, so a bucket can be judged owned or not |
| `custom_field_values.go` | Content-type constants; parses a custom-field value by its definition's type and sets or clears it on an object (`SetCustomField`, `ClearCustomField`) |
| `custom_field_validate.go` | Checks every stored custom-field value against the catalog on `RebuildDerivedState`, one line per field and content type; `eachObjectMeta` is the walk over every object's metadata the validators share |
| `loader.go` | Loads embedded YAML definitions at init |
| `embed.go` | `embed.FS` directives for YAML directories |
| `gitloader.go` | Loads definitions from a git repository |
| `load_options.go` | `LoadOptions` and `LoadAll`: the sources hardware types are loaded from. The caller passes the directory for cloned repositories; this package imports nothing from `internal/` |

## Embedded YAML Directories

| Directory | Contents |
|-----------|----------|
| `device-types/` | Device YAML definitions by manufacturer (HPE, Intel, etc.) |
| `module-types/` | Module YAML definitions (NICs, memory, CPUs, etc.) |
| `rack-types/` | Rack YAML definitions |
| `cable-types/` | Cable type definitions |
| `inventory-types/` | FRU / inventory-item YAML definitions |

## Key Types

| Type | Purpose |
|------|---------|
| `CaniType` | Interface: `Validate()`, `GetID()`, `GetSlug()`, `GetStatus()` — implemented by all ten DCIM/IPAM object types |
| `Inventory` | Holds schema/provider context; DCIM, interface, and IPAM maps; metadata definitions; and a transient provider-key index |
| `CaniLocationType` | Location hierarchy node (site → building → floor → room) |
| `CaniRackType` | Rack instance + template fields from YAML library |
| `CaniDeviceType` | Device instance + DeviceType template fields from YAML library |
| `CaniModuleType` | Module instance + ModuleType template fields |
| `CaniCableType` | Cable instance with termination references |
| `CaniFruType` | Field-replaceable unit / inventory item |
| `InterfaceSpec` | Port definition on a device or module (name, type, label) |
| `Type` | Hardware classification enum (`rack`, `chassis`, `blade`, `node`, `switch`, `nic`, `cable`, etc.) |
| `Category` | Higher-level grouping (`device`, `module`, `cable`, `rack`, `fru`) |

## Tag Conventions

The `Cani*Type` YAML/JSON tags mirror the upstream **NetBox devicetype-library** schema (the source of truth), not an internal house style:

- **Component-collection keys are kebab-case** and must stay that way: `console-ports`, `power-ports`, `module-bays`, `device-bays`, `allowed-children`, `hardware-type`. The embedded library (`device-types/`, `rack-types/`, `module-types/`, …) and the loader depend on these exact keys — renaming them to snake_case breaks loading every bundled type.
- **Scalar fields keep NetBox's snake_case** names: `part_number`, `u_height`, `is_full_depth`, `subdevice_role`, `weight_unit`, and entry sub-fields like `mgmt_only`, `maximum_draw`.
- **JSON tags are camelCase** (`partNumber`, `uHeight`).

Do not "standardize" the kebab-case keys to snake_case; it is intentional NetBox parity.

## Relationship Model

All relationships use single-direction FKs on the child object. Reverse pointers are rebuilt at load time by `VerifyParentChildRelationships()`.

```
Location
  └─ Parent → parent Location
  └─ owns → Rack (via Rack.Location)
       └─ contains → Device (via Device.Parent → rack)
            ├─ children → Device (via Device.Parent → device)  [chassis → blade]
            ├─ modules → Module (via Module.ParentDevice)
            ├─ frus → FRU (via FRU.Device)
            │    └─ nested → FRU (via FRU.Parent)
            └─ interfaces → InterfaceSpec[] (embedded)
                 └─ connected by → Cable (via Cable.TerminationA/B)
```

Key relationships:
- `CaniDeviceType.Parent` is overloaded: can point to a rack UUID or a parent device UUID. The rebuild logic resolves which.
- `CaniDeviceType.Rack` and `.ParentDevice` are explicit FK fields set during rebuild for unambiguous export. `.Location` is persisted: a device with no parent is placed in it, a racked device keeps it only while it holds the rack's location (otherwise the rebuild gives it the rack's), and a device installed in another device takes that device's. `Inventory.SetDeviceLocation` records one and `Inventory.MoveRack` moves a rack with its devices (`device_location.go`).
- `CaniRackType.Devices` and `.OccupiedSlots` are derived from device references, not stored.

## Key Functions

**Lookups** (in `all.go`):
- `All()` / `GetBySlug(slug)` / `GetByPartNumber(pn)` / `GetByManufacturerModel(mfr, model)` — Device types
- `AllModules()` / `GetModuleBySlug(slug)` / `GetModuleByPartNumber(pn)` / `GetModuleByManufacturerModel(mfr, model)` — Module types
- `AllRackTypes()` / `GetRackTypeBySlug(slug)` / `GetRackTypeByPartNumber(pn)` — Rack types
- `AllCables()` / `GetCableTypeBySlug(slug)` / `GetCableTypeByPartNumber(pn)` — Cable types
- `AllFruTypes()` / `GetFruTypeBySlug(slug)` / `GetFruTypeByPartNumber(pn)` — FRU types
- `LookupAny(key)` — Cross-registry search: rack → device → module → cable by slug or PN

**Scored Lookups** (in `lookups.go`):
- `Lookup(query)` / `LookupScored(query)` — Exact + fuzzy device lookup with confidence score
- `LookupModule(query)` / `LookupModuleScored(query)` — Same for modules
- `FuzzyMatchAll(query, max)` — Multi-result fuzzy search across all device types
- `ScoreTierLabel(score)` — Human-readable label for a score ("exact match", "slug match", etc.)

**Registration** (in `all.go`):
- `RegisterDeviceType(dt)` / `RegisterModuleType(mt)` / `RegisterRackType(rt)` / `RegisterCableType(ct)` / `RegisterFruType(ft)`

**Classification** (in `registry.go` and `classify.go`):
- `ClassifyForNautobot(hardwareType)` — Routes a `Type` to a `Category` for export dispatch
- `ListCaniDeviceTypes(types...)` — Filter devices by hardware type
- `ListAllAvailableTypes()` — Flat list of every registered type across all registries
- `SuggestTypes(device, maxResults)` — Query decomposition + fuzzy + fallback for unclassified devices

**Inventory CRUD** (in `inventory_crud.go` and `inventory_add_remove.go`):
- `EnsureLocation()` — Guarantee at least one location exists
- `AssignRacksToLocation(locID)` — Link orphan racks to a location
- `AddDevices(batch)` / `MergeDevices(incoming)` / `MergeDevicesStrict(incoming, strict)` — Batch device operations; devices are matched by UUID, then by name
- `MergeTransformResult(result)` — atomically clone, merge, remap, validate, and commit a complete provider transform result. A device is matched by name only when the identity keys the result declares (`TransformResult.IdentityKeys`) agree: for the first declared key both devices hold, in any bucket, the values are equal
- `MergeRacks(incoming)` / `MergeLocations(incoming)` / `MergeModules(incoming)` / `MergeFrus(incoming)` / `MergeCables(incoming)` — Merge by UUID → external identity → natural key → insert
- `MergeVLANs(incoming)` / `MergePrefixes(incoming)` / `MergeIPAddresses(incoming)` / `MergeVRFs(incoming)` — IPAM natural-key merges returning canonical UUID remaps
- `RemoveDevice(id)` — Cascading delete (unlinks parent, removes cables/modules/children)
- `AddLocation(loc)` / `AddRack(rack)` / `AddModule(mod)` / `AddCable(cable)` — Single-item insert with validation
- `RemoveLocation(id)` / `RemoveRack(id)` / `RemoveModule(id)` / `RemoveCable(id)` — Single-item delete with constraints

**Queries** (in `inventory_queries.go`):
- `FindLocationByName(name)` / `FindRackByName(name)` / `FindModuleByName(name)` / `FindFruByName(name)` / `FindCableByLabel(label)`
- `LocationExists(name)` / `RackExists(name)` / `ModuleExists(name)` / `FruExists(name)`
- `GetDevicesInRack(rackID)` / `GetCablesForDevice(devID)` / `GetModulesForDevice(devID)`
- `GetInterfaceByID(ifaceID)` / `GetInterfacesByDevice(devID)`
- `Validate()` — Full referential integrity check across all maps
- `BrokenReferences()` — Structured list of non-nil forward FKs whose target is absent; a nil FK is "unset", not broken, matching the load-time gate
- `HasLocationCycle(id)` / `HasDeviceCycle(id)` — Parent-chain cycle detectors shared with `pkg/lint` rule `REF002`

**Ports and cables** (in `inventory_ports.go`, `cable_fit.go` and `cable_preview.go`):
- `Ports(ownerID)` — the interfaces that can be named on a device or a module. A device's list holds those of the modules installed in it, each as `bay/name`, in bay order; `Spec` points into the inventory
- `FindPorts(ownerID, name)` — the ports a name means: the reference as written, then an interface's own name as written, then either with case and spacing forgiven. One port is the answer, none means there is no such port, several mean the name is ambiguous. A provider that reads port names typed by people calls this and words its own errors
- `ConnectorFits(connectorType, interfaceType)` / `CableConnectorFamilies(connectorType)` / `PortConnectorFamily(interfaceType)` — whether a cable seats in a port, by cage family. A type outside every family (fibre, power, console) is not judged. The model has no field for an adapter, so the rule is not enforced on add or merge and is not a `pkg/lint` rule: a caller that knows about adapters asks
- `PreviewCables(result)` — a `CablePreview` of what `MergeTransformResult` will do with a result's cables: how many it adds and leaves as they are, and a `CableEdit` for each stored cable it re-cables or changes otherwise, named as the change report names cables. It reads the result and the stored cables only, so it can be shown even when the merge then refuses the result; the import command prints it

**IPAM references** (in `ipam_resolve.go` and `ipam_namespace.go`):
- `ResolvePrefixReference(ns, ref)` / `ResolveIPAddressReference(ns, ref)` / `ResolveVRFReference(ns, ref)` — a record by UUID, or by natural key, optionally written `namespace/key`
- `SplitPrefixReference(ns, ref)` / `SplitIPAddressReference(ns, ref)` / `SplitVRFReference(ns, ref)` / `QualifyReference(from, ns, value)` — read and write that grammar without resolving, for a caller that keys records before they are in an inventory
- `NamespaceOrDefault(name)` / `CanonicalCIDR(cidr)` / `CanonicalHost(address)` — the parts of an IPAM natural key

**Repair versus audit.** `RebuildDerivedState()` repairs derived state and gates saves; it
runs on every load and may mutate. `pkg/lint` audits a loaded inventory and never mutates.
Do not add lint-style checks (missing MACs, naming policy) to `RebuildDerivedState()`; add a
rule to `pkg/lint` instead so every command does not pay for them on load.

**Custom Fields** (in `custom_field_values.go`):
- `CustomFieldFor(contentType, key)` — the definition of a key when the metadata catalog defines it for that object kind; a key with no definition at all is `ErrCustomFieldNotDefined`, which a caller can tell from a key defined for another kind
- `SetCustomField(meta, contentType, key, raw)` — parse text into the type the definition declares (`integer`, `boolean`, `date`, `json`, `select`, `multi-select`, or text) and store it; an undefined key, a wrong type and a value outside the choices are errors
- `ClearCustomField(meta, contentType, key)` — a defined field becomes an explicit null (a required one is refused); a key with no definition is deleted
- `CustomFieldDefinition.ParseValue(raw)` — the parse `SetCustomField` applies, for a caller that holds a definition and text and no object yet. A provider that reads custom-field values as text parses them with it, so its source and the `--custom-field` flag accept and refuse the same values

**Provider Metadata** (in `provider_metadata.go`):
- `SetProviderMeta(provider, key, value)` / `GetProviderSubMap(provider)` — write and read one provider's bucket. There is no lookup across buckets and no flattened view: a bucket belongs to its provider, and what another system should receive is a base field or a custom field
- `FindDeviceByProviderKey(provider, key, value)` — O(1) index lookup for dedup
- A value stored in `ProviderMetadata` outside a bucket has no owner; `RebuildDerivedState` reports it as unresolved (`provider_metadata_validate.go`). A bucket is owned by the registered provider of that name; `provider.Register` tells the model which those are (`RegisterProviderBucket`), and a bucket named for none is reported once per name. With no provider registered, as in this package's tests, buckets are not judged
- `IdentityValue(key)` on a device is the one read across buckets: a provider declares on its `TransformResult` which keys in its bucket identify a device (CSM and OChaMi `xname`, Redfish `bmc_fqdn` and `bmc_hostname`), and declaring a key asserts it means the same in every bucket. The merge, `SuggestParents` and the OChaMi export read declared keys this way and nothing else

**Orphan Management** (in `suggest_parent.go`, `reparent_interactive.go`, `resolve_plan.go`):
- `SuggestParents(inv, orphan)` — Scored parent suggestions for devices/racks
- `PromptForParent(inv, orphan, opts)` — Interactive parent assignment
- `WritePlan(path, plan)` / `ReadPlan(path)` / `ApplyPlan(inv, plan)` — Serializable resolve plans
- `PlaceDeviceInRack(dev, devID, rack, startU, face)` — Auto-find slot and set position

## Nautobot Export Coverage

The full field-by-field mapping lives in `NAUTOBOT_MAPPING.md`. Quick reference:

| Cani Type | Nautobot Object(s) | Approx. Test Coverage | Notes |
|---|---|---|---|
| `CaniLocationType` | `Location` + `LocationType` | ~79.2% | Topological sort; custom fields mapped; Tags/Tenant not mapped |
| `CaniRackType` | `Rack` | ~79.2% | Physical fields, type, serial, asset tag, facility ID, comments, location, and create-time role and tags mapped |
| `CaniDeviceType` | `Device` + `DeviceType` | ~79.2% | Role, platform and location hierarchy mapped; create-time tags mapped; Tenant not mapped |
| `CaniModuleType` | `Module` + `ModuleType` + `ModuleBay` | ~79.2% | ModuleType + ModuleBay auto-created; module interfaces created on parent device |
| `CaniCableType` | `Cable` | ~79.2% | Color mapped; Type via multi-priority resolution; Tags not mapped |
| `CaniFruType` | `InventoryItem` | ~79.2% | Topological nesting, Manufacturer FK, Tags, and CustomFields mapped |

Coverage is Go statement coverage for the shared `pkg/provider/nautobot/export` package, reported by the `go test -cover ./...` phase of `make test`. It is not per-object coverage or field-mapping completeness.

Key export files: `pkg/provider/nautobot/export/mapper.go`, `pkg/provider/nautobot/export/load.go`, `pkg/provider/nautobot/export/lookup.go`, `pkg/provider/nautobot/export/load_locations.go`, `pkg/provider/nautobot/export/load_modules.go`, `pkg/provider/nautobot/export/load_frus.go`.

## Testing

**Run tests:**
```bash
go test ./pkg/devicetypes/... -v
```

**Test files (28):**

| Test File | Covers | Key Patterns |
|-----------|--------|--------------|
| `all_test.go` | Registry lookups, registration | Uses `resetRegistries()` helper to isolate; `seedDevice()` for fixtures |
| `cani_type_test.go` | `CaniType` interface methods | Tests all six implementors |
| `cani_device_types_test.go` | `CaniDeviceType` methods | `MergeProperties`, `InstantiateInterfaces`, getters |
| `cani_rack_types_test.go` | `CaniRackType` methods | Slot placement, `CanFitDevice`, `FindNextAvailableSlot` |
| `cani_module_types_test.go` | `CaniModuleType` methods | Interface instantiation, getters |
| `cani_cable_types_test.go` | `CaniCableType` methods | `NewCable`, `SetTerminations`, `ValidateCable` |
| `cani_fru_types_test.go` | `CaniFruType` methods | Validate, getters |
| `cani_location_types_test.go` | `CaniLocationType` methods | `AddRack`, `AddChild`, validate |
| `inventory_test.go` | `NewInventory`, `EnsureUniqueDeviceNames` | Map initialization, name dedup suffixes |
| `inventory_crud_test.go` | CRUD operations | `EnsureLocation`, `MergeDevices`, `MergeRacks`, `MergeLocations`, `RemoveDevice` |
| `inventory_merge_devices_test.go` | Device identity | `providerIdentityCompatible` with declared, undeclared and no keys and across providers' buckets; `MergeTransformResult` keeping devices apart by a declared key |
| `inventory_add_remove_test.go` | Single-item add/remove | `AddLocation`/`AddRack`/`AddModule`/`AddCable`, `RemoveLocation` constraints |
| `inventory_queries_test.go` | Find/Exists/Validate queries | Referential integrity: `validateModuleRefs`, `validateCableRefs`, `validateFruRefs` |
| `inventory_relationships_test.go` | Relationship rebuild | Location/rack/device rebuild, cycle detection, cable/FRU validation |
| `inventory_index_test.go` | Provider key index | `RebuildProviderKeyIndex`, `indexDeviceMetadata`, `toIndexValue` |
| `inventory_ports_test.go` | Port names | The list of a device with two cards and of a card alone; a name as written before a forgiven one; an ambiguous name and a name nothing has |
| `cable_fit_test.go` | Connector fit | The library's connector and interface vocabularies by family; a cable against ports of its own cage, of another, and of none |
| `cable_preview_test.go` | Cable preview | Added, re-cabled, changed and unchanged cables with their values; spare cables; a cable on the ports a moved cable leaves; a device the result renames |
| `inventory_orphans_test.go` | Orphan detection | `OrphanDevices`, `OrphanRacks` |
| `inventory_orphan_reparent_test.go` | Orphan + reparent flow | `VerifyPopulatesOrphans`, `ReparentDeviceViaParentField` |
| `inventory_export_test.go` | Export edge cases | Fixture-based tests for classification, FRU cycles, cable truncation |
| `classify_test.go` | Classification helpers | `SuggestTypes`, `normalizeHardwareType`, `hardwareTypeFallback`, `collectQueries` |
| `classify_interactive_test.go` | Interactive helpers | `searchSlugs`, `colorFuncs` |
| `constructors_test.go` | Factory functions | All `New*FromSlug`/`New*FromPartNumber` constructors |
| `lookups_test.go` | Scored lookups | `Lookup`, `LookupScored`, `LookupModule`, `LookupModuleScored`, `scoreFields`, `FuzzyMatchAll`, `tokenizeCamelNum` |
| `lookup_any_test.go` | Cross-registry lookup | `LookupAny` by slug, PN, empty key, no match |
| `registry_test.go` | Type/Category enums | `ClassifyForNautobot`, `ListCaniDeviceTypes`, `ListAllAvailableTypes` |
| `component_specs_test.go` | Spec types | JSON round-trip, unmarshal, interface constants, YAML keys (templates; `provider_metadata` spelled alike on a type and its interfaces) |
| `provider_metadata_test.go` | Provider metadata | `GetProviderSubMap`, `SetProviderMeta`, `GetImportSource`, `FindDeviceByProviderKey` |
| `provider_metadata_validate_test.go` | Provider metadata ownership | A value outside a bucket is reported by object and key, on DCIM and IPAM objects and interface specs, without failing the inventory; a bucket no registered provider owns is reported once with a count, and not at all when no provider is registered |
| `custom_field_validate_test.go` | Stored custom-field values | Each kind of problem (undefined key, other content type, wrong kind of value, bad choice, required null), aggregation across objects, interface specs, and the run from `RebuildDerivedState` |
| `custom_field_values_test.go` | Custom-field values | One value per field type, each refusal, and the three outcomes of clearing |
| `suggest_parent_test.go` | Parent suggestions | `SuggestParents`, `nameSimilarity`, `SearchParentCandidates` |
| `reparent_interactive_test.go` | Interactive reparent | `PromptForParent` with simulated input |
| `resolve_plan_test.go` | Resolve plans | `WritePlan`/`ReadPlan` round-trip, `ApplyPlan`, `PlaceDeviceInRack` |

**Test patterns:**
- Flat test functions (no subtests), each named `Test<Function><Scenario>`
- `NewInventory()` for fresh inventory; `defer func() { delete(registry, slug) }()` for registry cleanup
- `t.Errorf` for soft failures, `t.Fatalf` for critical assertions
- `resetRegistries()` in `all_test.go` clears global maps — tests in other files that depend on embedded data must register their own fixtures

## Adding a New Device Type

1. Create a YAML file under `device-types/<Manufacturer>/<slug>.yaml`
2. Follow the NetBox devicetype-library schema
3. Include required fields: `manufacturer`, `model`, `slug`
4. Include `hardware-type` to classify for export routing
5. Rebuild to embed the new definition
