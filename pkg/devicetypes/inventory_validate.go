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
	"fmt"
	"sort"
	"strings"

	"github.com/google/uuid"
)

// BrokenReference describes one forward foreign key that points at an object
// the inventory does not contain. Kind and Name identify the owner, Relation
// names the field in the owner's own vocabulary ("parent", "termination A
// device"), and Target is the missing UUID.
type BrokenReference struct {
	Kind     string
	Name     string
	ID       uuid.UUID
	Relation string
	Target   uuid.UUID
}

// String renders the reference in the historical Validate message form.
func (b BrokenReference) String() string {
	return fmt.Sprintf("%s %q (%s): %s %s not found", b.Kind, b.Name, b.ID, b.Relation, b.Target)
}

// unknown reports whether a reference that is set names no record.
func unknown[T any](records map[uuid.UUID]*T, ref uuid.UUID) bool {
	_, held := records[ref]
	return ref != uuid.Nil && !held
}

// unknownIn returns the references of a list that name no record.
func unknownIn[T any](records map[uuid.UUID]*T, refs []uuid.UUID) []uuid.UUID {
	var absent []uuid.UUID
	for _, ref := range refs {
		if _, held := records[ref]; !held {
			absent = append(absent, ref)
		}
	}
	return absent
}

func (inv *Inventory) brokenDeviceRefs() []BrokenReference {
	var refs []BrokenReference
	for id, device := range inv.Devices {
		if device == nil {
			continue
		}
		if device.Parent != uuid.Nil && !inv.parentExists(device.Parent) {
			refs = append(refs, BrokenReference{"device", device.Name, id, "parent", device.Parent})
		}
		for _, childID := range unknownIn(inv.Devices, device.Children) {
			refs = append(refs, BrokenReference{"device", device.Name, id, "child", childID})
		}
	}
	return refs
}

func (inv *Inventory) brokenLocationRefs() []BrokenReference {
	var refs []BrokenReference
	for id, location := range inv.Locations {
		if location == nil {
			continue
		}
		if unknown(inv.Locations, location.Parent) {
			refs = append(refs, BrokenReference{"location", location.Name, id, "parent", location.Parent})
		}
		for _, rackID := range unknownIn(inv.Racks, location.Racks) {
			refs = append(refs, BrokenReference{"location", location.Name, id, "rack", rackID})
		}
	}
	return refs
}

func (inv *Inventory) brokenRackRefs() []BrokenReference {
	var refs []BrokenReference
	for id, rack := range inv.Racks {
		if rack != nil && rack.Location != uuid.Nil {
			if _, ok := inv.Locations[rack.Location]; !ok {
				refs = append(refs, BrokenReference{"rack", rack.Name, id, "location", rack.Location})
			}
		}
	}
	return refs
}

// brokenModuleRefs checks each module's forward references: an installed
// module's parent device and, for any module, its location. A spare has no
// parent device and is valid when its location exists.
func (inv *Inventory) brokenModuleRefs() []BrokenReference {
	var refs []BrokenReference
	for id, module := range inv.Modules {
		if module == nil {
			continue
		}
		if unknown(inv.Devices, module.ParentDevice) {
			refs = append(refs, BrokenReference{"module", module.Name, id, "parent device", module.ParentDevice})
		}
		if unknown(inv.Locations, module.Location) {
			refs = append(refs, BrokenReference{"module", module.Name, id, "location", module.Location})
		}
	}
	return refs
}

func (inv *Inventory) brokenCableRefs() []BrokenReference {
	var refs []BrokenReference
	for id, cable := range inv.Cables {
		if cable == nil {
			continue
		}
		if cable.TerminationADevice != uuid.Nil && !inv.cableEndpointExists(cable.TerminationADevice) {
			refs = append(refs, BrokenReference{"cable", cable.Label, id, "termination A device", cable.TerminationADevice})
		}
		if cable.TerminationBDevice != uuid.Nil && !inv.cableEndpointExists(cable.TerminationBDevice) {
			refs = append(refs, BrokenReference{"cable", cable.Label, id, "termination B device", cable.TerminationBDevice})
		}
	}
	return refs
}

// cableEndpointExists mirrors cableEndpointOwner: a cable end may terminate on
// a device or directly on a module.
func (inv *Inventory) cableEndpointExists(ref uuid.UUID) bool {
	if device := inv.Devices[ref]; device != nil {
		return true
	}
	return inv.Modules[ref] != nil
}

func (inv *Inventory) brokenFruRefs() []BrokenReference {
	var refs []BrokenReference
	for id, fru := range inv.Frus {
		if fru != nil && fru.Device != uuid.Nil {
			if _, ok := inv.Devices[fru.Device]; !ok {
				refs = append(refs, BrokenReference{"fru", fru.Name, id, "device", fru.Device})
			}
		}
	}
	return refs
}

// BrokenReferences returns every forward foreign key across devices,
// locations, racks, modules, cables and FRUs whose target is absent from the
// inventory. An unset (nil) key is not a broken reference; only a non-nil
// target that cannot be found is reported, matching the load-time gate. The
// result is sorted by kind, name and ID so callers can render it
// deterministically. IPAM references are reported by Validate only.
func (inv *Inventory) BrokenReferences() []BrokenReference {
	if inv == nil {
		return nil
	}
	var refs []BrokenReference
	refs = append(refs, inv.brokenDeviceRefs()...)
	refs = append(refs, inv.brokenLocationRefs()...)
	refs = append(refs, inv.brokenRackRefs()...)
	refs = append(refs, inv.brokenModuleRefs()...)
	refs = append(refs, inv.brokenCableRefs()...)
	refs = append(refs, inv.brokenFruRefs()...)
	sort.SliceStable(refs, func(i, j int) bool {
		if refs[i].Kind != refs[j].Kind {
			return refs[i].Kind < refs[j].Kind
		}
		if refs[i].Name != refs[j].Name {
			return refs[i].Name < refs[j].Name
		}
		return refs[i].ID.String() < refs[j].ID.String()
	})
	return refs
}

// Validate checks referential integrity across the entire inventory.
func (inv *Inventory) Validate() error {
	if inv == nil {
		return fmt.Errorf("inventory is nil")
	}
	var errs []string
	for _, ref := range inv.BrokenReferences() {
		errs = append(errs, ref.String())
	}
	if err := inv.validateIPAMRelationships().Err(); err != nil {
		errs = append(errs, err.Error())
	}
	if len(errs) > 0 {
		return fmt.Errorf("inventory validation failed:\n  %s", strings.Join(errs, "\n  "))
	}
	return nil
}
