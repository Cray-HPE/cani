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
	"slices"
	"strings"

	"github.com/google/uuid"
)

// Port is an interface as a person names it on a device or a module: the
// device or module that owns it, the interface itself, and Ref, its name
// there. Ref is the interface's own name for one the owner has itself, and
// "bay/name" for one a module installed in the device owns.
type Port struct {
	Owner uuid.UUID
	Spec  *InterfaceSpec
	Ref   string
}

// Ports lists the interfaces that can be named on a device or a module. A
// device's list holds the interfaces of the modules installed in it as well,
// qualified by bay and in bay order, so two runs list them alike. Spec
// points into the inventory, so a caller may fill in what it has resolved.
// Nil for an ID that is neither a device nor a module.
func (inv *Inventory) Ports(ownerID uuid.UUID) []Port {
	if module := inv.Modules[ownerID]; module != nil {
		return portsOf(module.ID, "", module.Interfaces)
	}
	device := inv.Devices[ownerID]
	if device == nil {
		return nil
	}
	ports := portsOf(device.ID, "", device.Interfaces)
	for _, module := range inv.modulesInBayOrder(device.ID) {
		prefix := module.ModuleBayName
		if prefix != "" {
			prefix += "/"
		}
		ports = append(ports, portsOf(module.ID, prefix, module.Interfaces)...)
	}
	return ports
}

// FindPorts returns the ports a name means on a device or a module. The
// reference as written wins, then the name of an interface as written,
// which finds a module's port named without its bay. Case and spacing are
// forgiven only when nothing matches as written. One port is the answer;
// none means the owner has no such port; several mean the name is
// ambiguous, and the caller has the references to say so with.
func (inv *Inventory) FindPorts(ownerID uuid.UUID, name string) []Port {
	ports := inv.Ports(ownerID)
	folded := foldPortName(name)
	for _, matches := range []func(Port) bool{
		func(p Port) bool { return p.Ref == name },
		func(p Port) bool { return p.Spec.Name == name },
		func(p Port) bool { return foldPortName(p.Ref) == folded },
		func(p Port) bool { return foldPortName(p.Spec.Name) == folded },
	} {
		if hits := keepPorts(ports, matches); len(hits) > 0 {
			return hits
		}
	}
	return nil
}

func portsOf(owner uuid.UUID, prefix string, specs []InterfaceSpec) []Port {
	ports := make([]Port, 0, len(specs))
	for i := range specs {
		ports = append(ports, Port{Owner: owner, Spec: &specs[i], Ref: prefix + specs[i].Name})
	}
	return ports
}

// modulesInBayOrder returns the modules installed in a device, sorted by
// bay and then by name.
func (inv *Inventory) modulesInBayOrder(deviceID uuid.UUID) []*CaniModuleType {
	var modules []*CaniModuleType
	for _, module := range inv.Modules {
		if module != nil && module.ParentDevice == deviceID {
			modules = append(modules, module)
		}
	}
	slices.SortFunc(modules, func(a, b *CaniModuleType) int {
		return cmp.Or(strings.Compare(a.ModuleBayName, b.ModuleBayName), strings.Compare(a.Name, b.Name))
	})
	return modules
}

// foldPortName makes "ilo", "HSN0" and "port 1" match iLO, HSN 0 and Port 1
// without touching the slashes that keep 1/1/1 and 1/11 apart.
func foldPortName(s string) string {
	return strings.ReplaceAll(strings.ToLower(s), " ", "")
}

func keepPorts(ports []Port, keep func(Port) bool) []Port {
	var out []Port
	for _, p := range ports {
		if keep(p) {
			out = append(out, p)
		}
	}
	return out
}
