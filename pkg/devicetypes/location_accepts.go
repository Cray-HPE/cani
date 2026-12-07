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
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/google/uuid"
)

// The kinds of hardware a location holds directly. Everything else in the
// inventory is held by one of these: a device by its rack or its parent
// device, an installed module by its device.
const (
	HoldsRack   = "rack"
	HoldsDevice = "device"
	HoldsModule = "module"
)

// ErrLocationRefuses matches the error Accepts returns (errors.Is), so a
// caller can tell a placement the location does not allow from any other
// failure.
var ErrLocationRefuses = errors.New("the location does not hold hardware of this kind")

// locationRefusal is the error of a location that does not hold a kind. It
// carries its own wording and matches ErrLocationRefuses.
type locationRefusal struct {
	message string
}

func (r *locationRefusal) Error() string { return r.message }

// Is reports whether target is ErrLocationRefuses.
func (r *locationRefusal) Is(target error) bool { return target == ErrLocationRefuses }

// ipamContentTypes are the bare content-type names that belong to Nautobot's
// ipam app; any other bare name belongs to dcim.
var ipamContentTypes = map[string]bool{
	"prefix": true, "ipaddress": true, "vlan": true, "vlangroup": true, "namespace": true, "vrf": true,
}

// QualifyContentType returns a content type in Nautobot's "<app>.<model>"
// form, lower-cased, so that "rack", "Rack" and "dcim.rack" are one name.
// A blank name stays blank.
func QualifyContentType(contentType string) string {
	contentType = strings.ToLower(strings.TrimSpace(contentType))
	switch {
	case contentType == "" || strings.Contains(contentType, "."):
		return contentType
	case ipamContentTypes[contentType]:
		return "ipam." + contentType
	}
	return "dcim." + contentType
}

// QualifyContentTypes qualifies each name and drops the blank ones. It
// returns nil for a list with no names, which is how a location says
// nothing of its own about what it holds.
func QualifyContentTypes(contentTypes []string) []string {
	var qualified []string
	for _, contentType := range contentTypes {
		if name := QualifyContentType(contentType); name != "" {
			qualified = append(qualified, name)
		}
	}
	return qualified
}

// Accepts reports whether the location may hold hardware of the kind
// (HoldsRack, HoldsDevice or HoldsModule) directly, and returns nil when it
// may. One rule answers for every way hardware reaches a location, and for
// every provider:
//
//   - A location that lists content types of its own holds exactly those.
//   - Otherwise it holds what the definition of its type lists; a
//     definition that lists none is of a type that holds only other
//     locations.
//   - Otherwise its type is one cani's library does not define, as a
//     provider may import, and the location holds anything.
//
// The error names the location, its type and what it does hold, and matches
// ErrLocationRefuses.
func (l *CaniLocationType) Accepts(kind string) error {
	if l == nil {
		return nil
	}
	held, source, stated := l.heldContentTypes()
	if !stated || slices.Contains(held, QualifyContentType(kind)) {
		return nil
	}
	return &locationRefusal{message: fmt.Sprintf("location %q (%s) does not hold %ss: %s %s",
		l.Name, l.LocationType, kind, source, describeHeld(held))}
}

// heldContentTypes returns the qualified content types the location holds
// and where the list comes from, for a message. stated is false when
// neither the location nor a definition of its type says what it holds.
func (l *CaniLocationType) heldContentTypes() (held []string, source string, stated bool) {
	if own := QualifyContentTypes(l.ContentTypes); len(own) > 0 {
		return own, "its content types allow", true
	}
	definition, defined := GetLocationTypeBySlug(l.LocationType)
	if !defined {
		return nil, "", false
	}
	return QualifyContentTypes(definition.ContentTypes), "a " + l.LocationType + " holds", true
}

// describeHeld words the hardware among the content types: "racks and
// devices", or "no racks, devices or modules" when there is none.
func describeHeld(contentTypes []string) string {
	var kinds []string
	for _, kind := range []string{HoldsRack, HoldsDevice, HoldsModule} {
		if slices.Contains(contentTypes, QualifyContentType(kind)) {
			kinds = append(kinds, kind+"s")
		}
	}
	switch len(kinds) {
	case 0:
		return "no racks, devices or modules"
	case 1:
		return kinds[0] + " only"
	}
	return strings.Join(kinds[:len(kinds)-1], ", ") + " and " + kinds[len(kinds)-1]
}

// LocationAccepts applies Accepts to the location with the ID. No location,
// or one the inventory does not have, refuses nothing here: a reference to
// a location that does not exist is reported by the relationship checks.
func (inv *Inventory) LocationAccepts(locationID uuid.UUID, kind string) error {
	return inv.Locations[locationID].Accepts(kind)
}

// LocationPlacement is one piece of hardware a location holds directly: a
// rack, a device that stands in no rack and no other device, or a spare
// module.
type LocationPlacement struct {
	Kind     string // HoldsRack, HoldsDevice or HoldsModule
	ID       uuid.UUID
	Name     string
	Location uuid.UUID
}

// LocationPlacements lists the hardware the inventory's locations hold
// directly, by kind and then name. A device mounted in a rack or installed
// in another device is not among them, and neither is a module installed in
// a device: each is held by what it is in.
func (inv *Inventory) LocationPlacements() []LocationPlacement {
	placed := slices.Concat(inv.placedRacks(), inv.placedDevices(), inv.placedSpares())
	slices.SortFunc(placed, func(a, b LocationPlacement) int {
		return strings.Compare(a.Kind+"\x00"+a.Name+"\x00"+a.ID.String(), b.Kind+"\x00"+b.Name+"\x00"+b.ID.String())
	})
	return placed
}

// placedRacks lists the racks that stand at a location.
func (inv *Inventory) placedRacks() []LocationPlacement {
	var placed []LocationPlacement
	for id, rack := range inv.Racks {
		if rack != nil && rack.Location != uuid.Nil {
			placed = append(placed, LocationPlacement{Kind: HoldsRack, ID: id, Name: rack.Name, Location: rack.Location})
		}
	}
	return placed
}

// placedDevices lists the devices that stand at a location outside any rack
// and any other device.
func (inv *Inventory) placedDevices() []LocationPlacement {
	var placed []LocationPlacement
	for id, device := range inv.Devices {
		if device != nil && device.Parent == uuid.Nil && device.Location != uuid.Nil {
			placed = append(placed, LocationPlacement{Kind: HoldsDevice, ID: id, Name: device.Name, Location: device.Location})
		}
	}
	return placed
}

// placedSpares lists the spare modules stored at a location.
func (inv *Inventory) placedSpares() []LocationPlacement {
	var placed []LocationPlacement
	for id, module := range inv.Modules {
		if module != nil && module.IsSpare() && module.Location != uuid.Nil {
			placed = append(placed, LocationPlacement{Kind: HoldsModule, ID: id, Name: module.Label(), Location: module.Location})
		}
	}
	return placed
}

// CheckPlacement returns nil when the placement's location holds its kind,
// and otherwise the refusal with the hardware named in front of it.
func (inv *Inventory) CheckPlacement(placed LocationPlacement) error {
	if err := inv.LocationAccepts(placed.Location, placed.Kind); err != nil {
		return fmt.Errorf("%s %q: %w", placed.Kind, placed.Name, err)
	}
	return nil
}

// refusedNewPlacements checks the placements the inventory has and before
// did not: hardware that is new, and hardware that moved to another
// location. A placement before already had is left to the audit (rule
// LOC001), so that an inventory stored under older rules still merges.
func (inv *Inventory) refusedNewPlacements(before *Inventory) error {
	had := make(map[LocationPlacement]bool)
	for _, placed := range before.LocationPlacements() {
		placed.Name = ""
		had[placed] = true
	}
	var refused []error
	for _, placed := range inv.LocationPlacements() {
		known := placed
		known.Name = ""
		if had[known] {
			continue
		}
		if err := inv.CheckPlacement(placed); err != nil {
			refused = append(refused, err)
		}
	}
	return errors.Join(refused...)
}
