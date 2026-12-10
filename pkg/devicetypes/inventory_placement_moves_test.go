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
	"strings"
	"testing"

	"github.com/google/uuid"
)

// positionedChassis returns the fixture chassis with bay positions, so a port
// template resolves to a name that records which bay the module sits in.
func positionedChassis() (*Inventory, *CaniDeviceType, uuid.UUID) {
	inv, chassis := chassisWithBays()
	chassis.ModuleBays = []ModuleBaySpec{{Name: "slot1", Position: "1"}, {Name: "slot2", Position: "2"}}
	return inv, chassis, siteOf(inv, chassis)
}

// templatedModule returns a module whose single port is named after its bay.
func templatedModule(name string) *CaniModuleType {
	return &CaniModuleType{ID: uuid.New(), Name: name, Model: "nic", Interfaces: []InterfaceSpec{{Name: "p" + ModuleToken}}}
}

// placementOf reports a module's placement and first port name on one line.
func placementOf(mod *CaniModuleType) string {
	parent := "-"
	if mod.ParentDevice != uuid.Nil {
		parent = "device"
	}
	location := "-"
	if mod.Location != uuid.Nil {
		location = "location"
	}
	return parent + " " + mod.ModuleBayName + " " + location + " " + mod.Interfaces[0].Name
}

func TestPlaceModuleMovesPlacementAsOneUnit(t *testing.T) {
	inv, chassis, site := positionedChassis()
	mod := templatedModule("nic")
	mod.Location = site
	if err := inv.AddModule(mod); err != nil {
		t.Fatalf("seed spare: %v", err)
	}
	steps := []struct {
		target ModulePlacement
		want   string
	}{
		{ModulePlacement{ParentDevice: chassis.ID, Bay: "SLOT2"}, "device slot2 - p2"},
		{ModulePlacement{ParentDevice: chassis.ID, Bay: "slot1"}, "device slot1 - p1"},
		{ModulePlacement{Location: site}, "-  location p1"},
	}
	for _, step := range steps {
		if err := inv.PlaceModule(mod.ID, step.target); err != nil {
			t.Fatalf("PlaceModule(%+v): %v", step.target, err)
		}
		if got := placementOf(mod); got != step.want {
			t.Errorf("after PlaceModule(%+v) = %q, want %q", step.target, got, step.want)
		}
	}
	if res := inv.validatePlacement(); len(res.Errors) != 0 || len(res.Warnings) != 0 {
		t.Errorf("placement diagnostics after moves = %v / %v, want none", res.Errors, res.Warnings)
	}
}

func TestPlaceModuleRefusesAndRestores(t *testing.T) {
	inv, chassis, site := positionedChassis()
	racksOnly := uuid.New()
	inv.Locations[racksOnly] = &CaniLocationType{ID: racksOnly, Name: "racks-only", ContentTypes: []string{"rack"}}
	occupant := templatedModule("occupant")
	occupant.ParentDevice, occupant.ModuleBayName = chassis.ID, "slot1"
	spare := templatedModule("spare")
	spare.Location = site
	for _, mod := range []*CaniModuleType{occupant, spare} {
		if err := inv.AddModule(mod); err != nil {
			t.Fatalf("seed %s: %v", mod.Name, err)
		}
	}
	before := placementOf(spare)

	cases := []struct {
		name   string
		target ModulePlacement
		want   string
	}{
		{"undeclared bay", ModulePlacement{ParentDevice: chassis.ID, Bay: "slot9"}, `has no module bay "slot9" (bays: slot1, slot2)`},
		{"occupied bay", ModulePlacement{ParentDevice: chassis.ID, Bay: "slot1"}, `module bay "slot1" on "chassis" is already`},
		{"device and location", ModulePlacement{ParentDevice: chassis.ID, Bay: "slot2", Location: site}, "not both"},
		{"neither", ModulePlacement{}, "name a parent device or a location"},
		{"unknown device", ModulePlacement{ParentDevice: uuid.New(), Bay: "slot2"}, "not found"},
		{"no bay on a parent with bays", ModulePlacement{ParentDevice: chassis.ID}, "declares module bays; name the bay"},
		{"unknown location", ModulePlacement{Location: uuid.New()}, "not found"},
		{"location excludes modules", ModulePlacement{Location: racksOnly}, `does not hold modules: its content types allow racks only`},
	}
	for _, tc := range cases {
		err := inv.PlaceModule(spare.ID, tc.target)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: error = %v, want %q", tc.name, err, tc.want)
		}
		if got := placementOf(spare); got != before {
			t.Errorf("%s: spare after refusal = %q, want unchanged %q", tc.name, got, before)
		}
	}
	if err := inv.PlaceModule(uuid.New(), ModulePlacement{Location: site}); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Errorf("unknown module error = %v, want not found", err)
	}
	if res := inv.validatePlacement(); len(res.Errors) != 0 {
		t.Errorf("placement errors after refusals = %v, want none", res.Errors)
	}
}

func TestSwapModulesExchangesPlacements(t *testing.T) {
	inv, chassis, site := positionedChassis()
	stock := uuid.New()
	inv.Locations[stock] = &CaniLocationType{ID: stock, Name: "stock"}
	installed, spare := templatedModule("bad"), templatedModule("spare")
	installed.ParentDevice, installed.ModuleBayName = chassis.ID, "slot1"
	spare.Location = site
	for _, mod := range []*CaniModuleType{installed, spare} {
		if err := inv.AddModule(mod); err != nil {
			t.Fatalf("seed %s: %v", mod.Name, err)
		}
	}

	if err := inv.SwapModules(installed.ID, spare.ID, uuid.Nil); err != nil {
		t.Fatalf("SwapModules: %v", err)
	}
	if got := placementOf(spare); got != "device slot1 - p1" {
		t.Errorf("spare after swap = %q, want installed in slot1", got)
	}
	if got := placementOf(installed); got != "-  location p1" || installed.Location != site {
		t.Errorf("outgoing after swap = %q at %s, want stored at the parent's site %s", got, installed.Location, site)
	}

	if err := inv.SwapModules(spare.ID, installed.ID, stock); err != nil {
		t.Fatalf("reverse SwapModules: %v", err)
	}
	if installed.ParentDevice != chassis.ID || installed.ModuleBayName != "slot1" || spare.Location != stock || !spare.IsSpare() {
		t.Errorf("reverse swap = installed {%v %q} spare {%v}; want installed back in slot1 and spare at stock",
			installed.ParentDevice, installed.ModuleBayName, spare.Location)
	}
	if res := inv.validatePlacement(); len(res.Errors) != 0 || len(res.Warnings) != 0 {
		t.Errorf("placement diagnostics after swaps = %v / %v, want none", res.Errors, res.Warnings)
	}
}

func TestSwapModulesRefusesInvalidPairs(t *testing.T) {
	inv, chassis, site := positionedChassis()
	racksOnly := uuid.New()
	inv.Locations[racksOnly] = &CaniLocationType{ID: racksOnly, Name: "racks-only", ContentTypes: []string{"rack"}}
	installed, spare, gpu := templatedModule("nic-a"), templatedModule("nic-spare"), templatedModule("gpu-spare")
	installed.ParentDevice, installed.ModuleBayName = chassis.ID, "slot1"
	spare.Location, gpu.Location, gpu.Model = site, site, "gpu"
	for _, mod := range []*CaniModuleType{installed, spare, gpu} {
		if err := inv.AddModule(mod); err != nil {
			t.Fatalf("seed %s: %v", mod.Name, err)
		}
	}
	legacy := &CaniModuleType{ID: uuid.New(), Name: "legacy", ParentDevice: chassis.ID}
	inv.Modules[legacy.ID] = legacy
	homeless := &CaniDeviceType{ID: uuid.New(), Name: "homeless", ModuleBays: []ModuleBaySpec{{Name: "s1"}}}
	inv.Devices[homeless.ID] = homeless
	stranded := &CaniModuleType{ID: uuid.New(), Name: "stranded", ParentDevice: homeless.ID, ModuleBayName: "s1"}
	inv.Modules[stranded.ID] = stranded

	cases := []struct {
		name                 string
		installedID, spareID uuid.UUID
		storeAt              uuid.UUID
		want                 string
	}{
		{"same module", installed.ID, installed.ID, uuid.Nil, "cannot be swapped with itself"},
		{"spare as installed side", spare.ID, gpu.ID, uuid.Nil, "is not installed in a device"},
		{"installed as spare side", installed.ID, legacy.ID, uuid.Nil, "is not a spare stored at a location"},
		{"different hardware types", installed.ID, gpu.ID, uuid.Nil, "swap like for like"},
		{"outgoing module without a bay", legacy.ID, spare.ID, uuid.Nil, "has no named bay"},
		{"parent without a location", stranded.ID, spare.ID, uuid.Nil, "has no location to store"},
		{"location excludes modules", installed.ID, spare.ID, racksOnly, `does not hold modules: its content types allow racks only`},
		{"unknown module", uuid.New(), spare.ID, uuid.Nil, "not found"},
	}
	for _, tc := range cases {
		err := inv.SwapModules(tc.installedID, tc.spareID, tc.storeAt)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: error = %v, want %q", tc.name, err, tc.want)
		}
	}

	rival := &CaniModuleType{ID: uuid.New(), Name: "rival", ParentDevice: chassis.ID, ModuleBayName: "slot1"}
	inv.Modules[rival.ID] = rival
	err := inv.SwapModules(installed.ID, spare.ID, uuid.Nil)
	if err == nil || !strings.Contains(err.Error(), "already occupied") {
		t.Errorf("contested bay error = %v, want already occupied", err)
	}
	if installed.ParentDevice != chassis.ID || installed.ModuleBayName != "slot1" || installed.Location != uuid.Nil {
		t.Errorf("outgoing module after refused swap = {%v %q %v}, want unchanged in slot1", installed.ParentDevice, installed.ModuleBayName, installed.Location)
	}
	if got := placementOf(spare); got != "-  location p"+ModuleToken {
		t.Errorf("spare after refused swap = %q, want unchanged spare with its template port", got)
	}
}

// cabledSwapFixture returns the positioned chassis with templated module
// "bad" in slot1 and spare "spare" at the site, a switch, and two cables on
// the installed module's single port "p1": one owned by the module and one
// addressed through the chassis by the bay-derived port name, the form
// `add cable --a-device <device>` and connection imports record.
func cabledSwapFixture(t *testing.T) (inv *Inventory, installed, spare *CaniModuleType, byModule, byDevice *CaniCableType) {
	t.Helper()
	inv, chassis, site := positionedChassis()
	installed, spare = templatedModule("bad"), templatedModule("spare")
	installed.ParentDevice, installed.ModuleBayName = chassis.ID, "slot1"
	spare.Location = site
	for _, mod := range []*CaniModuleType{installed, spare} {
		if err := inv.AddModule(mod); err != nil {
			t.Fatalf("seed %s: %v", mod.Name, err)
		}
	}
	sw := &CaniDeviceType{ID: uuid.New(), Name: "switch", Parent: chassis.Parent,
		Interfaces: []InterfaceSpec{{ID: uuid.New(), Name: "swp1"}, {ID: uuid.New(), Name: "swp2"}}}
	inv.Devices[sw.ID] = sw
	byModule = &CaniCableType{ID: uuid.New(), Label: "by-module",
		TerminationADevice: installed.ID, TerminationAPort: "p1",
		TerminationBDevice: sw.ID, TerminationBPort: "swp1"}
	byDevice = &CaniCableType{ID: uuid.New(), Label: "by-device",
		TerminationADevice: chassis.ID, TerminationAPort: "p1",
		TerminationBDevice: sw.ID, TerminationBPort: "swp2"}
	for _, cable := range []*CaniCableType{byModule, byDevice} {
		if err := inv.AddCable(cable); err != nil {
			t.Fatalf("seed cable %s: %v", cable.Label, err)
		}
	}
	if byDevice.TerminationA != installed.Interfaces[0].ID {
		t.Fatalf("device-addressed cable resolved to %s, want the installed module's port %s", byDevice.TerminationA, installed.Interfaces[0].ID)
	}
	return inv, installed, spare, byModule, byDevice
}

func TestSwapModulesKeepsCablesOnTheBay(t *testing.T) {
	inv, installed, spare, byModule, byDevice := cabledSwapFixture(t)
	chassis := installed.ParentDevice

	if err := inv.SwapModules(installed.ID, spare.ID, uuid.Nil); err != nil {
		t.Fatalf("SwapModules: %v", err)
	}
	want := spare.Interfaces[0].ID
	if byModule.TerminationADevice != spare.ID || byModule.TerminationAPort != "p1" || byModule.TerminationA != want {
		t.Errorf("module-owned end = {%v %q %v}, want owned by the spare on p1 %v", byModule.TerminationADevice, byModule.TerminationAPort, byModule.TerminationA, want)
	}
	if byDevice.TerminationADevice != chassis || byDevice.TerminationAPort != "p1" || byDevice.TerminationA != want {
		t.Errorf("device-addressed end = {%v %q %v}, want the chassis, p1 and the spare's port %v", byDevice.TerminationADevice, byDevice.TerminationAPort, byDevice.TerminationA, want)
	}
	if n := len(inv.CablesOnModule(installed.ID)); n != 0 {
		t.Errorf("cables on the stored module = %d, want 0", n)
	}
	if n := len(inv.CablesOnModule(spare.ID)); n != 2 {
		t.Errorf("cables on the spare = %d, want 2", n)
	}
	if res := inv.VerifyParentChildRelationships(); len(res.Errors) != 0 {
		t.Errorf("relationship errors after swap = %v, want none", res.Errors)
	}
}

func TestSwapModulesRestoresCablesWhenRefused(t *testing.T) {
	inv, installed, spare, byModule, byDevice := cabledSwapFixture(t)
	chassis, port := installed.ParentDevice, installed.Interfaces[0].ID
	unchanged := func(step string) {
		t.Helper()
		if byModule.TerminationADevice != installed.ID || byModule.TerminationA != port || byDevice.TerminationADevice != chassis || byDevice.TerminationA != port {
			t.Errorf("%s: cable ends = {%v %v} {%v %v}, want unchanged on %v", step, byModule.TerminationADevice, byModule.TerminationA, byDevice.TerminationADevice, byDevice.TerminationA, port)
		}
		if installed.ParentDevice != chassis || !spare.IsSpare() {
			t.Errorf("%s: placements changed after a refused swap", step)
		}
	}

	rival := &CaniModuleType{ID: uuid.New(), Name: "rival", ParentDevice: chassis, ModuleBayName: "slot1"}
	inv.Modules[rival.ID] = rival
	err := inv.SwapModules(installed.ID, spare.ID, uuid.Nil)
	if err == nil || !strings.Contains(err.Error(), "already occupied") {
		t.Errorf("contested bay error = %v, want already occupied", err)
	}
	unchanged("contested bay")

	delete(inv.Modules, rival.ID)
	spare.Interfaces[0].Name = "q" + ModuleToken
	err = inv.SwapModules(installed.ID, spare.ID, uuid.Nil)
	if err == nil || !strings.Contains(err.Error(), `has no port "p1"`) {
		t.Errorf("missing port error = %v, want has no port", err)
	}
	unchanged("missing port")
}
