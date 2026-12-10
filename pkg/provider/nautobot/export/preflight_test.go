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
	"reflect"
	"strings"
	"testing"

	"github.com/Cray-HPE/cani/pkg/devicetypes"
	"github.com/google/uuid"
)

// preflightInventory is a location of the default type and one device whose
// status exists in the fake Nautobot while its device type and role do not,
// carrying one module whose type does not either.
func preflightInventory() *devicetypes.Inventory {
	inv := devicetypes.NewInventory()
	locID, devID, modID := uuid.New(), uuid.New(), uuid.New()
	inv.Locations[locID] = &devicetypes.CaniLocationType{ID: locID, Name: "test-dc"}
	inv.Devices[devID] = &devicetypes.CaniDeviceType{
		ID: devID, Name: "compute-001", Slug: "probe-slug", Type: devicetypes.Node,
		ObjectMeta: devicetypes.ObjectMeta{Status: "Active", Role: "Compute"},
	}
	inv.Modules[modID] = &devicetypes.CaniModuleType{ID: modID, Name: "nic-1", Model: "probe-module", ParentDevice: devID}
	return inv
}

func TestLoadRefusesMissingReferencesBeforeWriting(t *testing.T) {
	ensureTypesLoaded(t)
	server := &emptyNautobot{}
	e, cleanup := newExporterWithServer(t, server.handler)
	defer cleanup()

	err := e.Load(preflightInventory())

	if err == nil || !strings.Contains(err.Error(), "4 missing reference object(s)") {
		t.Fatalf("expected a pre-flight refusal, got %v", err)
	}
	if writes := server.writes(); len(writes) != 0 {
		t.Fatalf("pre-flight refusal must not write, saw %v", writes)
	}
	missing := e.preflight(preflightInventory())
	want := []string{
		"device type not found: probe-slug",
		`location type "Site" not found in Nautobot (enable create_location_types)`,
		`module type "probe-module" not in Nautobot (enable create_module_types)`,
		"role not found: Compute",
	}
	if !reflect.DeepEqual(missing, want) {
		t.Fatalf("missing = %q, want %q", missing, want)
	}
}

func TestPreflightSkipsKindsThePhasesWillCreate(t *testing.T) {
	ensureTypesLoaded(t)
	server := &emptyNautobot{}
	e, cleanup := newExporterWithServer(t, server.handler)
	defer cleanup()
	for _, enable := range []func(bool){
		e.Cache.SetCreateDeviceTypes, e.Cache.SetCreateLocationTypes, e.Cache.SetCreateStatuses, e.Cache.SetCreateRoles,
	} {
		enable(true)
	}
	e.Options.CreateModuleTypes = true

	missing := e.preflight(preflightInventory())

	if len(missing) != 0 {
		t.Fatalf("kinds the phases create must not be reported, got %q", missing)
	}
	if writes := server.writes(); len(writes) != 0 {
		t.Fatalf("pre-flight must not write, saw %v", writes)
	}
	if !e.Cache.createDeviceTypes || !e.Cache.createLocationTypes || !e.Cache.createStatuses || !e.Cache.createRoles {
		t.Fatal("create options were not restored after the pre-flight")
	}
}

func TestCollectCatalogRefsAppliesLoaderDefaults(t *testing.T) {
	inv := preflightInventory()
	mgmtOnly := true
	for _, device := range inv.Devices {
		device.Status, device.Role = "", ""
		device.ProviderMetadata = map[string]any{"role": "Storage", "csm": map[string]any{"role": "Storage"}}
		device.Interfaces = []devicetypes.InterfaceSpec{
			{Name: "eth0", Type: ifaceType1000BaseT, Role: "uplink"},
			{Name: "bmc", Type: ifaceType1000BaseT, MgmtOnly: &mgmtOnly},
		}
	}
	vlanID, prefixID, moduleID, cableA, cableB := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	inv.VLANs[vlanID] = &devicetypes.CaniVLAN{ID: vlanID, VID: 100}
	inv.Prefixes[prefixID] = &devicetypes.CaniPrefix{ID: prefixID, Prefix: "10.0.0.0/24", ObjectMeta: devicetypes.ObjectMeta{Role: "network"}}
	inv.Modules[moduleID] = &devicetypes.CaniModuleType{ID: moduleID, Name: "nic-1", Model: "probe-module"}
	inv.Cables[cableA] = &devicetypes.CaniCableType{ID: cableA, TerminationADevice: uuid.New(), TerminationBDevice: uuid.New()}
	inv.Cables[cableB] = &devicetypes.CaniCableType{ID: cableB, TerminationADevice: uuid.New(), TerminationBDevice: uuid.New(),
		ObjectMeta: devicetypes.ObjectMeta{Status: "planned"}}

	refs := collectCatalogRefs(inv, "Planned", "")

	want := catalogRefs{
		locationTypes: map[string]bool{"Site": true}, deviceTypes: map[string]bool{"probe-slug": true},
		moduleTypes: map[string]bool{"probe-module": true},
		statuses:    map[string]bool{"Planned": true, "Active": true, "Connected": true},
		roles:       map[string]bool{"network": true, "uplink": true, "management": true},
	}
	if !reflect.DeepEqual(refs, want) {
		t.Fatalf("refs = %+v, want %+v", refs, want)
	}
}

func TestCollectCatalogRefsSkipsWhatThePhasesSkip(t *testing.T) {
	inv := devicetypes.NewInventory()
	devID, moduleID, cableID := uuid.New(), uuid.New(), uuid.New()
	inv.Devices[devID] = &devicetypes.CaniDeviceType{ID: devID, Name: "compute-001", Slug: "probe-slug", Type: devicetypes.Node,
		ObjectMeta: devicetypes.ObjectMeta{Status: "Active", Role: "Compute"},
		Interfaces: []devicetypes.InterfaceSpec{{Name: "odd0", Type: "not-a-nautobot-type", Role: "uplink"}}}
	inv.Modules[moduleID] = &devicetypes.CaniModuleType{ID: moduleID, Name: "nic-1", ObjectMeta: devicetypes.ObjectMeta{Role: "NIC"}}
	inv.Cables[cableID] = &devicetypes.CaniCableType{ID: cableID, TerminationADevice: uuid.New()}

	refs := collectCatalogRefs(inv, "", "")

	want := catalogRefs{
		locationTypes: map[string]bool{}, deviceTypes: map[string]bool{"probe-slug": true},
		moduleTypes: map[string]bool{"nic-1": true},
		statuses:    map[string]bool{"Active": true}, roles: map[string]bool{"Compute": true},
	}
	if !reflect.DeepEqual(refs, want) {
		t.Fatalf("refs = %+v, want %+v", refs, want)
	}
}
