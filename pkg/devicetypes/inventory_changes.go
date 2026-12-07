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
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/google/uuid"
)

// The kinds of object an inventory holds, as a change names them, in the
// order changes are listed: the catalog, the hardware from the building
// down to the cable, then addressing.
const (
	KindRole        = "role"
	KindStatus      = "status"
	KindTag         = "tag"
	KindCustomField = "custom field"
	KindLocation    = "location"
	KindRack        = "rack"
	KindDevice      = "device"
	KindModule      = "module"
	KindInterface   = "interface"
	KindCable       = "cable"
	KindFRU         = "FRU"
	KindVRF         = string(IPAMKindVRF)
	KindVLAN        = "VLAN"
	KindPrefix      = string(IPAMKindPrefix)
	KindIPAddress   = string(IPAMKindIPAddress)
)

var changeKinds = []string{
	KindRole, KindStatus, KindTag, KindCustomField,
	KindLocation, KindRack, KindDevice, KindModule, KindInterface, KindCable, KindFRU,
	KindVRF, KindVLAN, KindPrefix, KindIPAddress,
}

// InventoryChanges lists what differs between two states of an inventory,
// one entry for each object, ordered by kind and then by name.
type InventoryChanges struct {
	Added   []ObjectChange
	Changed []ObjectChange
	Removed []ObjectChange
}

// ObjectChange is one object that was added, changed or removed. Fields
// says what changed on it and is empty for an object added or removed. ID
// is nil for a catalog entry, which is known by its name alone.
type ObjectChange struct {
	Kind   string
	ID     uuid.UUID
	Name   string
	Fields []FieldChange
}

// FieldChange is one stored value that differs: its path in the stored
// form, and the value before and after as text. A value the object did not
// have is empty, and a reference to another object reads as that object's
// name.
type FieldChange struct {
	Field string
	Old   string
	New   string
}

// Empty reports whether the two states were the same.
func (c InventoryChanges) Empty() bool {
	return len(c.Added)+len(c.Changed)+len(c.Removed) == 0
}

// record is one stored object as the comparison sees it: what it is, what
// a person calls it, and its stored form.
type record struct {
	kind   string
	id     uuid.UUID
	name   string
	stored []byte
}

func (r record) change(fields []FieldChange) ObjectChange {
	return ObjectChange{Kind: r.kind, ID: r.id, Name: r.name, Fields: fields}
}

// DiffInventories compares two states of an inventory and returns every
// object the second has and the first lacks, every object stored
// differently, and every object only the first has. It compares the stored
// form of each object, so it covers every value the datastore keeps without
// naming any, and reports nothing for state that is derived on load. Two
// things are read as a person reads them and not as they are stored. An
// interface is an object of its own, known by its owner and its name, so a
// change to a port is not reported as a change to the hardware that has it.
// The two ends of a cable are one value, "ends", read in a fixed order, so
// a cable that moves reads as one change and a cable stored with its ends
// swapped as none. A nil inventory is an empty one.
func DiffInventories(before, after *Inventory) (InventoryChanges, error) {
	names := objectNames(after, before)
	was, err := records(before, names)
	if err != nil {
		return InventoryChanges{}, err
	}
	is, err := records(after, names)
	if err != nil {
		return InventoryChanges{}, err
	}
	changed, err := changedObjects(was, is, names)
	if err != nil {
		return InventoryChanges{}, err
	}
	return InventoryChanges{Added: missingFrom(was, is), Changed: changed, Removed: missingFrom(is, was)}, nil
}

// missingFrom lists the objects of all that other lacks, in order.
func missingFrom(other, all map[string]record) []ObjectChange {
	var missing []ObjectChange
	for key, object := range all {
		if _, has := other[key]; !has {
			missing = append(missing, object.change(nil))
		}
	}
	slices.SortFunc(missing, compareChanges)
	return missing
}

// changedObjects lists the objects both states have whose stored form
// differs, in order, each with the values that changed.
func changedObjects(was, is map[string]record, names objectNameIndex) ([]ObjectChange, error) {
	var changed []ObjectChange
	for key, now := range is {
		prior, existed := was[key]
		if !existed {
			continue
		}
		fields, err := changedFields(prior.stored, now.stored, names)
		if err != nil {
			return nil, fmt.Errorf("%s %q: %w", now.kind, now.name, err)
		}
		if len(fields) > 0 {
			changed = append(changed, now.change(fields))
		}
	}
	slices.SortFunc(changed, compareChanges)
	return changed, nil
}

func compareChanges(a, b ObjectChange) int {
	return cmp.Or(
		cmp.Compare(slices.Index(changeKinds, a.Kind), slices.Index(changeKinds, b.Kind)),
		strings.Compare(a.Name, b.Name),
		strings.Compare(a.ID.String(), b.ID.String()),
	)
}

// recordSet collects the objects of one inventory under keys that are the
// same in both states, and keeps the first failure to store one.
type recordSet struct {
	records map[string]record
	names   objectNameIndex
	err     error
}

func records(inv *Inventory, names objectNameIndex) (map[string]record, error) {
	set := &recordSet{records: map[string]record{}, names: names}
	if inv == nil {
		return set.records, nil
	}
	collect(set, KindLocation, inv.Locations, func(o *CaniLocationType) string { return o.Name })
	collect(set, KindRack, inv.Racks, func(o *CaniRackType) string { return o.Name })
	collect(set, KindFRU, inv.Frus, func(o *CaniFruType) string { return o.Name })
	collect(set, KindVRF, inv.VRFs, vrfChangeName)
	collect(set, KindVLAN, inv.VLANs, inv.vlanChangeName())
	collect(set, KindPrefix, inv.Prefixes, prefixChangeName)
	collect(set, KindIPAddress, inv.IPAddresses, inv.addressChangeName)
	set.addHardware(inv)
	set.addCables(inv.Cables)
	set.addCatalog(inv.Metadata)
	return set.records, set.err
}

// addHardware stores the devices and modules without their interfaces, and
// each interface as an object of its own.
func (s *recordSet) addHardware(inv *Inventory) {
	for id, device := range inv.Devices {
		if device != nil {
			own := *device
			own.Interfaces = nil
			s.add(KindDevice, id.String(), id, device.Name, &own)
			s.addInterfaces(id, device.Name+":", device.Interfaces)
		}
	}
	for id, module := range inv.Modules {
		if module != nil {
			own := *module
			own.Interfaces = nil
			s.add(KindModule, id.String(), id, s.names.module(module), &own)
			s.addInterfaces(id, s.names.modulePortPrefix(module), module.Interfaces)
		}
	}
}

// addCables stores each cable with its two ends read as one value.
func (s *recordSet) addCables(cables map[uuid.UUID]*CaniCableType) {
	for id, cable := range cables {
		if cable != nil {
			s.add(KindCable, id.String(), id, s.names.cable(cable), s.names.cableView(cable))
		}
	}
}

func collect[T any](set *recordSet, kind string, objects map[uuid.UUID]*T, name func(*T) string) {
	for id, object := range objects {
		if object != nil {
			set.add(kind, id.String(), id, name(object), object)
		}
	}
}

// add stores one object under its kind and the key that identifies it
// within the kind.
func (s *recordSet) add(kind, key string, id uuid.UUID, name string, value any) {
	stored, err := json.Marshal(value)
	if err != nil {
		s.err = cmp.Or(s.err, fmt.Errorf("%s %q: %w", kind, name, err))
		return
	}
	s.records[kind+":"+key] = record{kind: kind, id: id, name: name, stored: stored}
}

// addInterfaces stores the interfaces of one device or module. An interface
// is known by its owner and its name, which both states always have; its
// UUID is assigned on load and an inventory not yet loaded has none.
func (s *recordSet) addInterfaces(owner uuid.UUID, prefix string, specs []InterfaceSpec) {
	for i := range specs {
		spec := &specs[i]
		s.add(KindInterface, owner.String()+"/"+spec.Name, spec.ID, prefix+spec.Name, spec)
	}
}

func (s *recordSet) addCatalog(catalog *InventoryMetadata) {
	if catalog == nil {
		return
	}
	for kind, entries := range map[string][]MetadataEntry{KindRole: catalog.Roles, KindStatus: catalog.Statuses, KindTag: catalog.Tags} {
		for i := range entries {
			s.add(kind, entries[i].Name, uuid.Nil, entries[i].Name, &entries[i])
		}
	}
	for i := range catalog.CustomFields {
		s.add(KindCustomField, catalog.CustomFields[i].Key, uuid.Nil, catalog.CustomFields[i].Key, &catalog.CustomFields[i])
	}
}
