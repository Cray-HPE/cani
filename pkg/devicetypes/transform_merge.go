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
package devicetypes

import (
	"encoding/json"
	"errors"
	"fmt"
)

// TransformMergeSummary describes the canonical UUIDs retained while merging a
// provider transform result into an inventory, the placements the merge
// could not reconcile and left for the operator, and what the merge changed
// in the inventory: every object it added, changed or removed.
type TransformMergeSummary struct {
	Remaps     ReferenceRemaps
	Unresolved []string
	// Notices names each role and status the merge accepted that is new to
	// the inventory: one no catalog entry registers and no object carried.
	Notices []string
	Changes InventoryChanges
}

// MergeTransformResult atomically merges a complete provider transform result.
// Both inputs are cloned before mutation; the receiver is replaced only after
// every entity has merged and all relationships validate. A module bay the
// provider authored is reconciled against the bays its parent declares
// (ReconcileModuleBays) before validation, so a provider's naming cannot
// abort the import; what it could not reconcile is logged and returned, as
// is an address assignment dropped because the record a device or module
// merged onto has no port of that name. The summary's Changes compares the
// inventory as it was with the inventory as merged, so it is what the merge
// did, not what the result asked for. A result marked Complete replaces
// what it restates and removes what it lists (see makeRoomFor), in the same
// all-or-nothing step. A rack, an unracked device or a spare module that the
// result puts at a location which does not hold it refuses the merge
// (CaniLocationType.Accepts); hardware the inventory already had there is
// left to the audit. So does a role or a status the result gives an object
// that the catalog rules out (checkNewLabels); one that is merely new to the
// inventory is accepted and named in the summary's Notices.
func (inv *Inventory) MergeTransformResult(result *TransformResult) (*TransformMergeSummary, error) {
	if inv == nil {
		return nil, fmt.Errorf("inventory must not be nil")
	}
	if result == nil {
		return nil, fmt.Errorf("transform result must not be nil")
	}
	working, incoming, err := cloneForMerge(inv, result)
	if err != nil {
		return nil, err
	}
	remaps, unresolved, err := working.mergeIncoming(incoming)
	if err != nil {
		return nil, err
	}
	notices, changes, err := working.settleMerge(inv)
	if err != nil {
		return nil, err
	}
	*inv = *working
	(&RelationshipResult{Unresolved: unresolved}).LogUnresolved()
	return &TransformMergeSummary{Remaps: remaps, Unresolved: unresolved, Notices: notices, Changes: changes}, nil
}

// cloneForMerge copies the inventory and the result, so that a merge which
// fails part way has changed neither.
func cloneForMerge(inv *Inventory, result *TransformResult) (*Inventory, *TransformResult, error) {
	working, err := cloneInventory(inv)
	if err != nil {
		return nil, nil, fmt.Errorf("clone inventory: %w", err)
	}
	incoming, err := cloneTransformResult(result)
	if err != nil {
		return nil, nil, fmt.Errorf("clone transform result: %w", err)
	}
	return working, incoming, nil
}

// mergeIncoming merges every entity of the result into the working
// inventory, in dependency order, remapping the result's references to the
// records each step kept. It returns the remaps and the placements and
// assignments it could not reconcile.
func (working *Inventory) mergeIncoming(incoming *TransformResult) (ReferenceRemaps, []string, error) {
	incoming.EnsureUniqueDeviceNames()
	working.makeRoomFor(incoming)
	if err := mergeTransformMetadata(working, incoming.Metadata); err != nil {
		return ReferenceRemaps{}, nil, fmt.Errorf("merge metadata: %w", err)
	}
	remaps := ReferenceRemaps{Locations: working.MergeLocations(incoming.Locations)}
	incoming.RemapReferences(working, remaps)
	remaps.Racks = working.MergeRacks(incoming.Racks)
	incoming.RemapReferences(working, remaps)
	remaps.Devices, _ = working.mergeDevices(incoming.Devices, false, incoming.IdentityKeys)
	incoming.RemapReferences(working, remaps)
	var err error
	if remaps.Modules, err = working.MergeModules(incoming.Modules); err != nil {
		return remaps, nil, fmt.Errorf("merge modules: %w", err)
	}
	// Devices and modules merged onto existing records kept those records'
	// ports; the addresses and cables on the incoming ports follow them, and
	// an assignment to a port the kept record lacks is dropped and reported.
	ports := incoming.InterfaceRemap(working, remaps)
	remaps.Interfaces = ports.Remap
	incoming.RemapReferences(working, remaps)
	unresolved := working.ReconcileModuleBays(remaps.Modules)
	unresolved = append(unresolved, incoming.dropOrphanedAssignments(ports.Orphaned)...)
	remaps.Frus = working.MergeFrus(incoming.Frus)
	incoming.RemapReferences(working, remaps)
	remaps.Cables = working.MergeCables(incoming.Cables)
	incoming.RemapReferences(working, remaps)
	remaps.VLANs = working.MergeVLANs(incoming.VLANs)
	incoming.RemapReferences(working, remaps)
	if err := mergeTransformIPAM(working, incoming, &remaps); err != nil {
		return remaps, nil, err
	}
	return remaps, unresolved, incoming.leftOut(remaps)
}

// settleMerge rebuilds what the merged inventory derives and decides
// whether the merge stands: its relationships must validate, the hardware
// it placed must be where a location holds it, and the roles and statuses
// it brought must not be ones the catalog rules out. It returns the notices
// for roles and statuses that are new, and what the merge changed since
// before.
func (working *Inventory) settleMerge(before *Inventory) ([]string, InventoryChanges, error) {
	var none InventoryChanges
	if relationshipResult := working.RebuildDerivedState(); relationshipResult.Err() != nil {
		return nil, none, fmt.Errorf("relationship validation failed after merge: %w", relationshipResult.Err())
	}
	if err := working.refusedNewPlacements(before); err != nil {
		return nil, none, fmt.Errorf("placement refused: %w", err)
	}
	notices, err := working.checkNewLabels(before)
	if err != nil {
		return nil, none, fmt.Errorf("role or status refused: %w", err)
	}
	working.RebuildProviderKeyIndex()
	changes, err := DiffInventories(before, working)
	if err != nil {
		return nil, none, fmt.Errorf("compare the inventory before and after the merge: %w", err)
	}
	return notices, changes, nil
}

// mergeTransformIPAM merges VRFs, prefixes, and addresses in dependency
// order: VRFs first so prefix memberships can be remapped before prefixes
// merge, and parents derived before each merge so natural keys can use the
// namespace of a parent already in the working inventory. An identity
// conflict aborts the whole merge before the receiver is touched.
func mergeTransformIPAM(working *Inventory, incoming *TransformResult, remaps *ReferenceRemaps) error {
	var err error
	if remaps.VRFs, err = working.MergeVRFs(incoming.VRFs); err != nil {
		return fmt.Errorf("merge VRFs: %w", err)
	}
	incoming.RemapReferences(working, *remaps)
	incoming.DerivePrefixParents(working.Prefixes)
	if remaps.Prefixes, err = working.MergePrefixes(incoming.Prefixes); err != nil {
		return fmt.Errorf("merge prefixes: %w", err)
	}
	incoming.RemapReferences(working, *remaps)
	incoming.DeriveIPAddressParents(working.Prefixes)
	if remaps.IPAddresses, err = working.MergeIPAddresses(incoming.IPAddresses); err != nil {
		return fmt.Errorf("merge IP addresses: %w", err)
	}
	incoming.RemapReferences(working, *remaps)
	return nil
}

func cloneInventory(inventory *Inventory) (*Inventory, error) {
	data, err := json.Marshal(inventory)
	if err != nil {
		return nil, err
	}
	clone := NewInventory()
	if err := json.Unmarshal(data, clone); err != nil {
		return nil, err
	}
	restoreInventoryDynamicFields(inventory, clone)
	clone.RebuildProviderKeyIndex()
	return clone, nil
}

func cloneTransformResult(result *TransformResult) (*TransformResult, error) {
	data, err := json.Marshal(result)
	if err != nil {
		return nil, err
	}
	clone := &TransformResult{}
	if err := json.Unmarshal(data, clone); err != nil {
		return nil, err
	}
	restoreTransformDynamicFields(result, clone)
	return clone, nil
}

// mergeTransformMetadata registers the roles, statuses and tags the result
// brings (RegisterMetadata): a name the inventory lacks is added, and one it
// has gains the content types the result registers it for. The custom-field
// definitions follow.
func mergeTransformMetadata(inventory *Inventory, metadata *InventoryMetadata) error {
	if metadata == nil {
		return nil
	}
	err := errors.Join(
		inventory.registerAll("roles", metadata.Roles),
		inventory.registerAll("statuses", metadata.Statuses),
		inventory.registerAll("tags", metadata.Tags),
	)
	if err != nil {
		return err
	}
	return mergeTransformCustomFields(inventory, metadata.CustomFields)
}

// mergeTransformCustomFields adds the definitions the inventory lacks. A
// definition the inventory already holds is left as it is when the incoming
// one stores the same kind of value, and refused when it does not: values
// already stored under the key were coerced by the existing type, and a
// provider that disagrees about the type must say so rather than have its
// values stored under a definition that does not describe them.
func mergeTransformCustomFields(inventory *Inventory, definitions []CustomFieldDefinition) error {
	existing := make(map[string]CustomFieldDefinition)
	for _, definition := range inventory.ListCustomFields() {
		existing[definition.Key] = definition
	}
	for _, definition := range definitions {
		if prior, ok := existing[definition.Key]; ok {
			if !prior.SameSchema(definition) {
				return fmt.Errorf("custom field %q is already defined as type %s; the incoming definition of type %s conflicts with it",
					definition.Key, prior.Type, definition.Type)
			}
			continue
		}
		if err := inventory.AddCustomField(definition); err != nil {
			return err
		}
		existing[definition.Key] = definition
	}
	return nil
}
