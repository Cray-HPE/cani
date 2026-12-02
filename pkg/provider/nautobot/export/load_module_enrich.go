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
package export

import (
	"context"

	"github.com/Cray-HPE/cani/pkg/devicetypes"
	"github.com/google/uuid"
)

// portOwner names the Nautobot objects a port hangs off: the device whose
// LAGs, VRF assignments and location the port's references resolve against,
// and, for a module port, the module the port is looked up on.
type portOwner struct {
	deviceID uuid.UUID
	moduleID uuid.UUID
}

// lookup finds the port on its owner: on the module for a module port,
// since Nautobot lists a module's interfaces under the module, and on the
// device otherwise.
func (o portOwner) lookup(cache *LookupCache, name string) (*CachedItem, error) {
	if o.moduleID != uuid.Nil {
		return cache.GetInterfaceByModuleAndNameFuzzy(o.moduleID, name)
	}
	return cache.GetInterfaceByDeviceAndName(o.deviceID, name)
}

// enrichModuleInterfaces is Phase 7b over module-owned ports. Nautobot
// applies the same rules to a module's interface as to its device's, through
// the module's parent device, so LAG, mode, VLANs and VRF are sent for a
// module port too: the LAG is looked up on the parent device, the VRF is
// assigned to the parent device and VLANs resolve in its location. A module
// the run only planned has no port to look up, so its enrichment is reported
// as planned; a module that failed, or a spare with no parent device, has
// none to enrich.
func (e *Exporter) enrichModuleInterfaces(
	ctx context.Context,
	inventory *devicetypes.Inventory,
	createdDeviceIDs map[string]uuid.UUID,
	createdVLANIDs map[uuid.UUID]uuid.UUID,
	result *LoadResult,
) {
	for _, module := range inventory.Modules {
		if module == nil {
			continue
		}
		specs := moduleInterfaceSpecs(module)
		if !anyInterfaceNeedsEnrichment(specs) {
			continue
		}
		device, owner := e.modulePortOwner(inventory, module, createdDeviceIDs)
		switch {
		case owner.moduleID != uuid.Nil:
			e.enrichPorts(ctx, owner, specs, buildVIDMap(inventory, createdVLANIDs, device.Location), result)
		case owner.deviceID != uuid.Nil && e.Options.DryRun && e.Cache.ModulePlanned(module.ID):
			planModulePortEnrichment(module, specs)
		}
	}
}

// modulePortOwner returns a module's parent device and the Nautobot objects
// its ports are enriched through: the parent device this run exported and
// the module this run created or found. The module ID is uuid.Nil for a
// module that failed or that a dry run only planned; both IDs are uuid.Nil
// for a spare and for a module whose parent device was not exported.
func (e *Exporter) modulePortOwner(
	inventory *devicetypes.Inventory,
	module *devicetypes.CaniModuleType,
	createdDeviceIDs map[string]uuid.UUID,
) (*devicetypes.CaniDeviceType, portOwner) {
	device := inventory.Devices[module.ParentDevice]
	if device == nil || createdDeviceIDs[device.Name] == uuid.Nil {
		return nil, portOwner{}
	}
	return device, portOwner{deviceID: createdDeviceIDs[device.Name], moduleID: e.Cache.ExportedModuleID(module.ID)}
}

// planModulePortEnrichment reports the enrichment a dry run would apply to
// the ports of a module it only planned.
func planModulePortEnrichment(module *devicetypes.CaniModuleType, specs []interfaceSpec) {
	for _, spec := range specs {
		if interfaceNeedsEnrichment(spec) {
			clog.DryRun("Would enrich module interface: %s:%s", module.Label(), spec.Name)
		}
	}
}
