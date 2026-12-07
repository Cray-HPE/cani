package devicetypes

import (
	"maps"
	"reflect"
	"slices"

	"github.com/google/uuid"
)

// mergeDeviceDetails carries onto an existing device what MergeProperties
// leaves alone: the interface specs, the object metadata (tags, custom
// fields, external IDs), the assigned VLANs and the primary addresses. It
// follows the same rule as the scalar merge — a value the incoming device
// sets replaces the existing one, a value it leaves empty is kept — so a
// provider that knows only part of a device never erases the rest. It
// reports whether anything changed.
func mergeDeviceDetails(existing, incoming *CaniDeviceType) bool {
	changed := mergeInterfaceSpecs(&existing.Interfaces, incoming.Interfaces)
	if existing.ObjectMeta.Merge(incoming.ObjectMeta) {
		changed = true
	}
	if incoming.AssignedVLANs != nil && !slices.Equal(existing.AssignedVLANs, incoming.AssignedVLANs) {
		existing.AssignedVLANs = slices.Clone(incoming.AssignedVLANs)
		changed = true
	}
	if incoming.PrimaryIPv4 != uuid.Nil && existing.PrimaryIPv4 != incoming.PrimaryIPv4 {
		existing.PrimaryIPv4 = incoming.PrimaryIPv4
		changed = true
	}
	if incoming.PrimaryIPv6 != uuid.Nil && existing.PrimaryIPv6 != incoming.PrimaryIPv6 {
		existing.PrimaryIPv6 = incoming.PrimaryIPv6
		changed = true
	}
	return changed
}

// mergeInterfaceSpecs overlays incoming specs onto existing ones by name. A
// matched spec keeps its UUID so the cables and addresses that reference it
// stay valid. A spec the existing record lacks is appended only when
// MergeAddsInterface admits it, and keeps the incoming UUID, which is what
// any address bound to it references. One that is left out is orphaned by
// InterfaceRemap, so an assignment to it is dropped and reported.
func mergeInterfaceSpecs(existing *[]InterfaceSpec, incoming []InterfaceSpec) bool {
	changed := false
	before := *existing // the record's specs as the merge found them
	for i := range incoming {
		in := &incoming[i]
		idx := slices.IndexFunc(*existing, func(s InterfaceSpec) bool { return s.Name == in.Name })
		if idx < 0 {
			if MergeAddsInterface(before, in.Type) {
				*existing = append(*existing, *in)
				changed = true
			}
			continue
		}
		if mergeInterfaceSpec(&(*existing)[idx], in) {
			changed = true
		}
	}
	return changed
}

// MergeAddsInterface reports whether the merge adds an interface of type t to
// a record whose specs have none of that name.
//
// A record that has specs gains only an interface a source configures on top
// of the hardware: a LAG, or a virtual interface such as an SVI or a
// loopback, added after the device was first recorded. A hardware port it
// lacks is left out, because the record's ports are the ones the inventory
// keeps and a source may only be naming one of them differently; adding it
// would give the device a second copy of a port.
//
// A record with no specs at all has no ports to keep or to duplicate, so it
// takes every incoming one, the way ApplyDeviceType fills a device that gains
// its type.
func MergeAddsInterface(existing []InterfaceSpec, t InterfacesElemType) bool {
	return len(existing) == 0 || IsConfiguredInterfaceType(t)
}

// mergeInterfaceSpec copies every value the incoming spec sets onto the
// existing one, keeping the existing UUID, and reports whether anything
// changed.
func mergeInterfaceSpec(existing, incoming *InterfaceSpec) bool {
	// Each part is merged before it is counted: an || that came first would
	// stop at the part that changed.
	changed := mergeSpecNames(existing, incoming)
	changed = mergeSpecSwitching(existing, incoming) || changed
	changed = mergeSpecMeta(existing, incoming) || changed
	return changed
}

// mergeSpecNames merges the values of a spec that are text, and its UUID
// when the existing spec has none.
func mergeSpecNames(existing, incoming *InterfaceSpec) bool {
	changed := false
	set := func(dst *string, src string) {
		if src != "" && *dst != src {
			*dst = src
			changed = true
		}
	}
	set((*string)(&existing.Type), string(incoming.Type))
	set(&existing.Label, incoming.Label)
	set(&existing.Role, incoming.Role)
	set(&existing.MacAddress, incoming.MacAddress)
	set(&existing.Lag, incoming.Lag)
	set(&existing.Mode, incoming.Mode)
	set(&existing.VRF, incoming.VRF)
	set(&existing.Description, incoming.Description)
	set(&existing.Status, incoming.Status)
	set(&existing.Tenant, incoming.Tenant)
	set(&existing.ContentType, incoming.ContentType)
	if existing.ID == uuid.Nil && incoming.ID != uuid.Nil {
		existing.ID = incoming.ID
		changed = true
	}
	return changed
}

// mergeSpecSwitching merges what a spec says of its use as a switch port:
// whether it is for management only, and its VLANs.
func mergeSpecSwitching(existing, incoming *InterfaceSpec) bool {
	changed := false
	if incoming.MgmtOnly != nil && (existing.MgmtOnly == nil || *existing.MgmtOnly != *incoming.MgmtOnly) {
		v := *incoming.MgmtOnly
		existing.MgmtOnly = &v
		changed = true
	}
	if incoming.UntaggedVLAN != 0 && existing.UntaggedVLAN != incoming.UntaggedVLAN {
		existing.UntaggedVLAN = incoming.UntaggedVLAN
		changed = true
	}
	return mergeList(&existing.TaggedVLANs, incoming.TaggedVLANs) || changed
}

// mergeSpecMeta merges the tags, custom fields, external IDs and provider
// metadata of a spec.
func mergeSpecMeta(existing, incoming *InterfaceSpec) bool {
	changed := mergeList(&existing.Tags, incoming.Tags)
	changed = mergeEntries(&existing.CustomFields, incoming.CustomFields) || changed
	changed = mergeEntries(&existing.ExternalIDs, incoming.ExternalIDs) || changed
	if len(incoming.ProviderMetadata) == 0 {
		return changed
	}
	meta := ObjectMeta{ProviderMetadata: cloneAnyMap(existing.ProviderMetadata)}
	meta.mergeProviderMetadata(incoming.ProviderMetadata)
	if reflect.DeepEqual(existing.ProviderMetadata, meta.ProviderMetadata) {
		return changed
	}
	existing.ProviderMetadata = meta.ProviderMetadata
	return true
}

// mergeList replaces a list with a copy of the incoming one when that
// states a list, empty or not, that differs, and reports whether it did.
func mergeList[T comparable](existing *[]T, incoming []T) bool {
	if incoming == nil || slices.Equal(*existing, incoming) {
		return false
	}
	*existing = slices.Clone(incoming)
	return true
}

// mergeEntries copies the incoming entries over the existing ones when
// there are any and the two maps differ, and reports whether it did.
func mergeEntries[V comparable](existing *map[string]V, incoming map[string]V) bool {
	if len(incoming) == 0 || maps.Equal(*existing, incoming) {
		return false
	}
	if *existing == nil {
		*existing = map[string]V{}
	}
	maps.Copy(*existing, incoming)
	return true
}
