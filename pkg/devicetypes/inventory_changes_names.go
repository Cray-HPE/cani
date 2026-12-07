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
	"fmt"
	"strings"

	"github.com/google/uuid"
)

// How a change names what no name was given to.
const (
	unlabelledCable = "(unlabelled)"
	openCableEnd    = "(open)"
)

// maxLocationDepth bounds the walk up from a location, which a loop in
// stored data would otherwise never leave.
const maxLocationDepth = 64

// objectNameIndex names every object a stored value can refer to by UUID,
// as a person reading a change would know it.
type objectNameIndex struct {
	// names is what each object is called.
	names map[uuid.UUID]string
	// portPrefixes is what comes before the name of a port of each device
	// and module: "device:" for a device, and "device:bay/" for a module
	// in a bay, as a sheet and the cable report write such a port.
	portPrefixes map[uuid.UUID]string
}

// objectNames indexes the objects of the given inventories. An object in
// more than one of them takes its name from the first, so the state passed
// first is the one a renamed object is read from.
func objectNames(inventories ...*Inventory) objectNameIndex {
	index := objectNameIndex{names: map[uuid.UUID]string{}, portPrefixes: map[uuid.UUID]string{}}
	for i := len(inventories) - 1; i >= 0; i-- {
		if inventories[i] != nil {
			index.add(inventories[i])
		}
	}
	return index
}

// add names the objects of one inventory. Hardware is named before what is
// named after it: a module in a bay by its device, a port by its owner, a
// cable with no label by its ends.
func (n objectNameIndex) add(inv *Inventory) {
	nameAll(n, inv.Locations, func(o *CaniLocationType) string { return o.Name })
	nameAll(n, inv.Racks, func(o *CaniRackType) string { return o.Name })
	nameAll(n, inv.Devices, func(o *CaniDeviceType) string { return o.Name })
	nameAll(n, inv.Modules, n.module)
	nameAll(n, inv.Frus, func(o *CaniFruType) string { return o.Name })
	nameAll(n, inv.VRFs, vrfChangeName)
	nameAll(n, inv.VLANs, inv.vlanChangeName())
	nameAll(n, inv.Prefixes, prefixChangeName)
	nameAll(n, inv.IPAddresses, inv.addressChangeName)
	for id, device := range inv.Devices {
		if device != nil {
			n.addPorts(id, device.Name+":", device.Interfaces)
		}
	}
	for id, module := range inv.Modules {
		if module != nil {
			n.addPorts(id, n.modulePortPrefix(module), module.Interfaces)
		}
	}
	nameAll(n, inv.Cables, n.cable)
}

// A VRF, a prefix and an address are named with their namespace when it is
// not the default one, as a reference to them is written, because one name,
// CIDR or host may be in several namespaces.

func vrfChangeName(v *CaniVRF) string {
	return QualifyReference(DefaultNamespace, v.Namespace, v.Name)
}

func prefixChangeName(p *CaniPrefix) string {
	return QualifyReference(DefaultNamespace, p.Namespace, p.Prefix)
}

func (inv *Inventory) addressChangeName(a *CaniIPAddress) string {
	return QualifyReference(DefaultNamespace, inv.IPAddressNamespace(a), a.Address)
}

// vlanChangeName returns how the VLANs of an inventory are named. Every
// site may have a VLAN called mgmt, so a VLAN is named with its location
// in front once another has its name, as a reference to it is written,
// and with its ID as well once another has its name at its location.
func (inv *Inventory) vlanChangeName() func(*CaniVLAN) string {
	type place struct {
		name     string
		location uuid.UUID
	}
	names, places := map[string]int{}, map[place]int{}
	for _, vlan := range inv.VLANs {
		if vlan != nil {
			names[vlan.Name]++
			places[place{vlan.Name, vlan.Location}]++
		}
	}
	return func(vlan *CaniVLAN) string {
		switch {
		case names[vlan.Name] < 2:
			return vlan.Name
		case places[place{vlan.Name, vlan.Location}] < 2:
			return inv.locationPath(vlan.Location) + "/" + vlan.Name
		}
		return fmt.Sprintf("%s/%s (VID %d)", inv.locationPath(vlan.Location), vlan.Name, vlan.VID)
	}
}

// locationPath names a location by the locations it is in, "DC1/L1/ROW1",
// and no location as "".
func (inv *Inventory) locationPath(id uuid.UUID) string {
	var parts []string
	for len(parts) < maxLocationDepth && id != uuid.Nil {
		location := inv.Locations[id]
		if location == nil {
			break
		}
		parts = append([]string{location.Name}, parts...)
		id = location.Parent
	}
	return strings.Join(parts, "/")
}

func nameAll[T any](index objectNameIndex, objects map[uuid.UUID]*T, name func(*T) string) {
	for id, object := range objects {
		if object != nil {
			index.names[id] = name(object)
		}
	}
}

func (n objectNameIndex) addPorts(owner uuid.UUID, prefix string, specs []InterfaceSpec) {
	n.portPrefixes[owner] = prefix
	for i := range specs {
		if specs[i].ID != uuid.Nil {
			n.names[specs[i].ID] = prefix + specs[i].Name
		}
	}
}

// module names a module by the name it was given, else by the bay it is
// in, else as CaniModuleType.Label describes a spare.
func (n objectNameIndex) module(m *CaniModuleType) string {
	if m.Name == "" && m.ParentDevice != uuid.Nil && m.ModuleBayName != "" {
		return n.names[m.ParentDevice] + "/" + m.ModuleBayName
	}
	return m.Label()
}

// modulePortPrefix is what comes before the name of a port a module owns:
// the device and the bay for a module in a bay, else the module itself.
func (n objectNameIndex) modulePortPrefix(m *CaniModuleType) string {
	if m.ParentDevice != uuid.Nil && m.ModuleBayName != "" {
		return n.names[m.ParentDevice] + ":" + m.ModuleBayName + "/"
	}
	return m.Label() + ":"
}

// cable names a cable by its label, or by its two ends when it has none.
func (n objectNameIndex) cable(c *CaniCableType) string {
	return cmp.Or(c.Label, n.ends(c), unlabelledCable)
}

// ends reads where a cable runs, "device:port <-> device:port", in a fixed
// order, so a cable stored with its ends swapped reads the same. A cable
// that is not connected has no ends to read.
func (n objectNameIndex) ends(c *CaniCableType) string {
	a := n.end(c.TerminationA, c.TerminationADevice, c.TerminationAPort)
	b := n.end(c.TerminationB, c.TerminationBDevice, c.TerminationBPort)
	if a == openCableEnd && b == openCableEnd {
		return ""
	}
	if b < a {
		a, b = b, a
	}
	return a + " <-> " + b
}

// end names one end of a cable by the port it is on. A cable made against
// a chassis and the same cable made against the module in it record
// different owners for the same port, so the port decides. An end whose
// port the inventory does not have is named by its owner and port name.
func (n objectNameIndex) end(port, owner uuid.UUID, portName string) string {
	if name, known := n.names[port]; known {
		return name
	}
	if owner == uuid.Nil {
		return openCableEnd
	}
	if prefix, known := n.portPrefixes[owner]; known {
		return prefix + portName
	}
	return owner.String() + ":" + portName
}

// cableChange is the stored form a cable is compared by: every value it
// stores but the port, the owner and the port name of each end, which are
// read together as Ends.
type cableChange struct {
	*CaniCableType
	Ends string `json:"ends,omitempty"`
}

func (n objectNameIndex) cableView(c *CaniCableType) cableChange {
	own := *c
	own.TerminationA, own.TerminationADevice, own.TerminationAPort = uuid.Nil, uuid.Nil, ""
	own.TerminationB, own.TerminationBDevice, own.TerminationBPort = uuid.Nil, uuid.Nil, ""
	return cableChange{CaniCableType: &own, Ends: n.ends(c)}
}

// reference is how a UUID a stored value holds reads in a change: the name
// of the object it refers to, nothing for a reference that is not set, and
// the UUID itself when it refers to nothing the inventory has.
func (n objectNameIndex) reference(id uuid.UUID) string {
	if id == uuid.Nil {
		return ""
	}
	if name, known := n.names[id]; known {
		return name
	}
	return id.String()
}
