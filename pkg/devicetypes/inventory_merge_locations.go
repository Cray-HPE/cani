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
	"slices"
	"sort"

	"github.com/google/uuid"
)

// MergeRacks merges incoming racks by UUID, source identity, or name.
func (inv *Inventory) MergeRacks(incoming map[uuid.UUID]*CaniRackType) map[uuid.UUID]uuid.UUID {
	remap := make(map[uuid.UUID]uuid.UUID)
	if inv.Racks == nil {
		inv.Racks = make(map[uuid.UUID]*CaniRackType)
	}
	for incomingID, rack := range incoming {
		if rack == nil || rack.Name == "" {
			continue
		}
		if existing, ok := inv.Racks[incomingID]; ok {
			inv.mergeRack(incomingID, existing, rack)
			continue
		}
		matched := false
		for existingID, existing := range inv.Racks {
			if existing != nil && (sharedExternalID(existing.ExternalIDs, rack.ExternalIDs) ||
				(!conflictingExternalID(existing.ExternalIDs, rack.ExternalIDs) && existing.Name == rack.Name)) {
				rack.ID = existingID
				inv.mergeRack(existingID, existing, rack)
				remap[incomingID] = existingID
				matched = true
				break
			}
		}
		if !matched {
			inv.Racks[incomingID] = rack
		}
	}
	return remap
}

// mergeRack merges incoming into an existing rack. When that moves the rack
// to another location, the devices mounted in it stop recording a location
// of their own and follow the rack, unless the same result gives them one.
func (inv *Inventory) mergeRack(id uuid.UUID, existing, incoming *CaniRackType) {
	before := existing.Location
	mergeRackProperties(existing, incoming)
	if existing.Location != before {
		inv.releaseRackedDevices(id)
	}
}

func mergeRackProperties(existing, incoming *CaniRackType) {
	if incoming.UHeight > 0 {
		existing.UHeight = incoming.UHeight
	}
	if incoming.Slug != "" {
		existing.Slug = incoming.Slug
	}
	if incoming.Manufacturer != "" {
		existing.Manufacturer = incoming.Manufacturer
	}
	if incoming.Model != "" {
		existing.Model = incoming.Model
	}
	if incoming.Serial != "" {
		existing.Serial = incoming.Serial
	}
	if incoming.Type != "" {
		existing.Type = incoming.Type
	}
	if incoming.Location != uuid.Nil {
		existing.Location = incoming.Location
	}
	mergeSet(&existing.Comments, incoming.Comments)
	mergeSet(&existing.AssetTag, incoming.AssetTag)
	mergeSet(&existing.FacilityId, incoming.FacilityId)
	existing.ObjectMeta.Merge(incoming.ObjectMeta)
}

// MergeLocations merges incoming locations by UUID, source identity, or name
// under the same parent: Nautobot scopes location names to their parent, so
// two sections both called ROW1 on different levels are different places.
// Incoming locations are visited parents first, so a child's Parent has
// already been remapped when it is compared.
func (inv *Inventory) MergeLocations(incoming map[uuid.UUID]*CaniLocationType) map[uuid.UUID]uuid.UUID {
	remap := make(map[uuid.UUID]uuid.UUID)
	if inv.Locations == nil {
		inv.Locations = make(map[uuid.UUID]*CaniLocationType)
	}
	for _, incomingID := range parentsFirst(incoming) {
		location := incoming[incomingID]
		if location == nil || location.Name == "" {
			continue
		}
		if existing, ok := inv.Locations[incomingID]; ok {
			mergeLocationProperties(existing, location)
			continue
		}
		existingID := inv.matchLocation(location, remapUUID(location.Parent, remap))
		if existingID == uuid.Nil {
			inv.Locations[incomingID] = location
			continue
		}
		location.ID = existingID
		mergeLocationProperties(inv.Locations[existingID], location)
		remap[incomingID] = existingID
	}
	return remap
}

// matchLocation finds the existing location an incoming one stands for: a
// shared source identity, or the same name under the same parent without a
// conflicting source identity.
func (inv *Inventory) matchLocation(location *CaniLocationType, parent uuid.UUID) uuid.UUID {
	for existingID, existing := range inv.Locations {
		if existing == nil {
			continue
		}
		if sharedExternalID(existing.ExternalIDs, location.ExternalIDs) {
			return existingID
		}
		if !conflictingExternalID(existing.ExternalIDs, location.ExternalIDs) &&
			existing.Name == location.Name && existing.Parent == parent {
			return existingID
		}
	}
	return uuid.Nil
}

// parentsFirst orders incoming location IDs by depth within the incoming set,
// ties broken by ID, so the order is deterministic and parents lead.
func parentsFirst(incoming map[uuid.UUID]*CaniLocationType) []uuid.UUID {
	depth := func(id uuid.UUID) int {
		d := 0
		for loc := incoming[id]; loc != nil && d < len(incoming); loc = incoming[loc.Parent] {
			d++
		}
		return d
	}
	ids := make([]uuid.UUID, 0, len(incoming))
	for id := range incoming {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool {
		di, dj := depth(ids[i]), depth(ids[j])
		if di != dj {
			return di < dj
		}
		return ids[i].String() < ids[j].String()
	})
	return ids
}

func mergeLocationProperties(existing, incoming *CaniLocationType) {
	if incoming.LocationType != "" {
		existing.LocationType = incoming.LocationType
	}
	if incoming.Description != "" {
		existing.Description = incoming.Description
	}
	if incoming.Facility != "" {
		existing.Facility = incoming.Facility
	}
	if len(incoming.ContentTypes) > 0 {
		existing.ContentTypes = slices.Clone(incoming.ContentTypes)
	}
	mergeSet(&existing.Comments, incoming.Comments)
	existing.ObjectMeta.Merge(incoming.ObjectMeta)
}
