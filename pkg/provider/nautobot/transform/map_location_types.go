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
package transform

import (
	"slices"
	"strings"

	"github.com/Cray-HPE/cani/pkg/devicetypes"
	nautobotapi "github.com/Cray-HPE/cani/pkg/nautobot"
	"github.com/google/uuid"
)

// BuildLocationTypeKeyMap maps each Nautobot LocationType UUID to the cani
// location-type key a CaniLocationType stores. Export writes the registered
// definition's display name ("Data Center") for the key ("dc"), so import
// reverses that through the registry and falls back to a slug of the name
// for types cani has no definition for.
func BuildLocationTypeKeyMap(raw []nautobotapi.LocationType) map[uuid.UUID]string {
	keys := make(map[uuid.UUID]string, len(raw))
	for _, lt := range raw {
		if lt.Id != nil {
			keys[uuid.UUID(*lt.Id)] = LocationTypeKey(lt.Name)
		}
	}
	return keys
}

// LocationTypeKey returns the cani key for a Nautobot location type name:
// the registered definition whose name or slug matches (case-insensitive),
// otherwise the name lower-cased with spaces as hyphens.
func LocationTypeKey(name string) string {
	for slug, def := range devicetypes.AllLocationTypes() {
		if strings.EqualFold(def.Name, name) || strings.EqualFold(slug, name) {
			return slug
		}
	}
	return strings.ToLower(strings.Join(strings.Fields(name), "-"))
}

// BuildLocationTypeContents maps each Nautobot LocationType UUID to the
// content types a location of the type records as its own, which is what
// the inventory's one rule for what a location holds reads first
// (CaniLocationType.Accepts). Nautobot keeps the list on the type, so every
// location of a type gets the same one.
//
// A type that holds the hardware cani's definition of it holds is left out:
// its locations record nothing, the definition speaks for them, and a list
// the inventory already keeps for such a location survives the import. Any
// other type is judged by what Nautobot allows, so an import never refuses
// what Nautobot holds.
func BuildLocationTypeContents(raw []nautobotapi.LocationType) map[uuid.UUID][]string {
	contents := make(map[uuid.UUID][]string, len(raw))
	for _, lt := range raw {
		if lt.Id == nil || lt.ContentTypes == nil {
			continue
		}
		if own := ownContentTypes(lt.Name, *lt.ContentTypes); len(own) > 0 {
			contents[uuid.UUID(*lt.Id)] = own
		}
	}
	return contents
}

// ownContentTypes returns the type's content types, qualified and sorted,
// or nil when the hardware among them is what cani's definition of the type
// holds.
func ownContentTypes(typeName string, listed []string) []string {
	listed = devicetypes.QualifyContentTypes(listed)
	slices.Sort(listed)
	listed = slices.Compact(listed)
	definition, defined := devicetypes.GetLocationTypeBySlug(LocationTypeKey(typeName))
	if defined && sameHardware(listed, devicetypes.QualifyContentTypes(definition.ContentTypes)) {
		return nil
	}
	return listed
}

// sameHardware reports whether two content-type lists hold the same of
// racks, devices and modules. What else they list, such as VLANs, is not
// hardware and does not count.
func sameHardware(a, b []string) bool {
	for _, kind := range []string{devicetypes.HoldsRack, devicetypes.HoldsDevice, devicetypes.HoldsModule} {
		name := devicetypes.QualifyContentType(kind)
		if slices.Contains(a, name) != slices.Contains(b, name) {
			return false
		}
	}
	return true
}

// recordLocationContents gives each imported location the content types of
// its Nautobot location type (BuildLocationTypeContents).
func recordLocationContents(
	locations map[uuid.UUID]*devicetypes.CaniLocationType, raw []nautobotapi.Location,
	nbToCani map[uuid.UUID]uuid.UUID, contents map[uuid.UUID][]string,
) {
	for _, loc := range raw {
		location := locations[nbToCani[directUUID(loc.Id)]]
		if own := contents[refID(loc.LocationType)]; location != nil && len(own) > 0 {
			location.ContentTypes = slices.Clone(own)
		}
	}
}
