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
	"testing"

	openapi_types "github.com/Cray-HPE/cani/internal/openapi/types"
	nautobotapi "github.com/Cray-HPE/cani/pkg/nautobot"
	"github.com/google/uuid"
)

func TestBuildModuleBayMap(t *testing.T) {
	t.Run("empty input returns empty map", func(t *testing.T) {
		got := BuildModuleBayMap(nil)
		if len(got) != 0 {
			t.Errorf("expected 0, got %d", len(got))
		}
	})

	t.Run("module bay with nil ID is skipped", func(t *testing.T) {
		bays := []nautobotapi.ModuleBay{
			{Id: nil, Name: "bay-0"},
		}
		got := BuildModuleBayMap(bays)
		if len(got) != 0 {
			t.Errorf("expected 0, got %d", len(got))
		}
	})

	t.Run("module bays are indexed correctly", func(t *testing.T) {
		bayID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
		devID := uuid.MustParse("22222222-2222-2222-2222-222222222222")
		oaBayID := openapi_types.UUID(bayID)

		bays := []nautobotapi.ModuleBay{
			{Id: &oaBayID, Name: "bay-1"},
		}
		setNBRef(&bays[0].ParentDevice, devID)

		got := BuildModuleBayMap(bays)
		if len(got) != 1 {
			t.Fatalf("expected 1, got %d", len(got))
		}
		ref := got[bayID]
		if ref.deviceID != devID {
			t.Errorf("deviceID = %s, want %s", ref.deviceID, devID)
		}
		if ref.name != "bay-1" {
			t.Errorf("name = %q, want %q", ref.name, "bay-1")
		}
	})

	t.Run("module bay without parent device has nil device ID", func(t *testing.T) {
		bayID := uuid.MustParse("33333333-3333-3333-3333-333333333333")
		oaBayID := openapi_types.UUID(bayID)

		bays := []nautobotapi.ModuleBay{
			{Id: &oaBayID, Name: "orphan-bay", ParentDevice: nil},
		}

		got := BuildModuleBayMap(bays)
		ref := got[bayID]
		if ref.deviceID != uuid.Nil {
			t.Errorf("deviceID = %s, want Nil", ref.deviceID)
		}
	})
}

func TestMapModules(t *testing.T) {
	devNBID := uuid.MustParse("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
	devCaniID := uuid.MustParse("bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb")
	deviceMap := map[uuid.UUID]uuid.UUID{devNBID: devCaniID}

	bayID := uuid.MustParse("cccccccc-cccc-cccc-cccc-cccccccccccc")
	moduleBayMap := map[uuid.UUID]moduleBayRef{
		bayID: {deviceID: devNBID, name: "bay-1"},
	}

	t.Run("empty input returns empty map", func(t *testing.T) {
		got := MapModules(nil, moduleBayMap, deviceMap, nil, nil, nil)
		if len(got) != 0 {
			t.Errorf("expected 0, got %d", len(got))
		}
	})

	t.Run("module with nil ID is skipped", func(t *testing.T) {
		raw := []nautobotapi.Module{
			{Id: nil},
		}
		got := MapModules(raw, moduleBayMap, deviceMap, nil, nil, nil)
		if len(got) != 0 {
			t.Errorf("expected 0, got %d", len(got))
		}
	})

	t.Run("module with parent bay resolves to device", func(t *testing.T) {
		modID := uuid.MustParse("dddddddd-dddd-dddd-dddd-dddddddddddd")
		oaModID := openapi_types.UUID(modID)
		serial := "MOD-SN1"
		tag := "MOD-TAG"
		statusID := uuid.MustParse("99999999-9999-9999-9999-999999999999")

		raw := []nautobotapi.Module{
			{
				Id:       &oaModID,
				Serial:   &serial,
				AssetTag: &tag,
			},
		}
		setNBRef(&raw[0].Status, statusID)
		setNBRef(&raw[0].ParentModuleBay, bayID)

		got := MapModules(raw, moduleBayMap, deviceMap, nil, map[uuid.UUID]string{statusID: "Active"}, nil)
		if len(got) != 1 {
			t.Fatalf("expected 1, got %d", len(got))
		}

		// Find the module (key is a new CANI UUID).
		var mod *struct {
			found bool
		}
		for _, m := range got {
			if m.ExternalIDs["nautobot"] != modID {
				t.Errorf("ExternalIDs[nautobot] = %s, want %s", m.ExternalIDs["nautobot"], modID)
			}
			if m.Serial != "MOD-SN1" {
				continue
			}
			if m.ParentDevice != devCaniID {
				t.Errorf("ParentDevice = %s, want %s", m.ParentDevice, devCaniID)
			}
			if m.ModuleBayName != "bay-1" {
				t.Errorf("ModuleBayName = %q, want %q", m.ModuleBayName, "bay-1")
			}
			if m.AssetTag != "MOD-TAG" {
				t.Errorf("AssetTag = %q, want %q", m.AssetTag, "MOD-TAG")
			}
			if m.Status != "Active" {
				t.Errorf("Status = %q, want %q", m.Status, "Active")
			}
			mod = &struct{ found bool }{true}
		}
		if mod == nil {
			t.Fatal("module not found in result")
		}
	})

	t.Run("custom fields are passed through", func(t *testing.T) {
		modID := uuid.MustParse("eeeeeeee-eeee-eeee-eeee-eeeeeeeeeeee")
		oaModID := openapi_types.UUID(modID)
		cf := map[string]interface{}{"firmware": "v2.1"}

		raw := []nautobotapi.Module{
			{
				Id:           &oaModID,
				CustomFields: nbCF(cf),
			},
		}
		setNBRef(&raw[0].Status, uuid.New())

		got := MapModules(raw, moduleBayMap, deviceMap, nil, nil, nil)
		for _, m := range got {
			if m.CustomFields == nil {
				t.Fatal("expected CustomFields to be set")
			}
			if m.CustomFields["firmware"] != "v2.1" {
				t.Errorf("CustomFields[firmware] = %v, want %q", m.CustomFields["firmware"], "v2.1")
			}
		}
	})
}

func TestMapModules_LocationAndRole(t *testing.T) {
	modID := uuid.MustParse("bbbbbbbb-0000-0000-0000-000000000001")
	oaModID := openapi_types.UUID(modID)
	locID := uuid.MustParse("bbbbbbbb-0000-0000-0000-000000000002")
	locCaniID := uuid.MustParse("bbbbbbbb-0000-0000-0000-000000000004")
	roleID := uuid.MustParse("bbbbbbbb-0000-0000-0000-000000000003")
	statusID := uuid.MustParse("bbbbbbbb-0000-0000-0000-000000000005")

	raw := []nautobotapi.Module{
		{
			Id: &oaModID,
		},
	}
	setNBRef(&raw[0].Status, statusID)
	setNBRef(&raw[0].Location, locID)
	setNBRef(&raw[0].Role, roleID)

	got := MapModules(
		raw,
		map[uuid.UUID]moduleBayRef{},
		map[uuid.UUID]uuid.UUID{},
		map[uuid.UUID]uuid.UUID{locID: locCaniID},
		map[uuid.UUID]string{statusID: "Active"},
		map[uuid.UUID]string{roleID: "Line Card"},
	)
	if len(got) != 1 {
		t.Fatalf("expected 1 module, got %d", len(got))
	}
	for _, m := range got {
		if m.Location != locCaniID {
			t.Errorf("Location = %s, want %s", m.Location, locCaniID)
		}
		if m.Role != "Line Card" {
			t.Errorf("Role = %q, want %q", m.Role, "Line Card")
		}
		if m.Status != "Active" {
			t.Errorf("Status = %q, want %q", m.Status, "Active")
		}
	}
}

func TestMapModulesLeavesTheNameToTheInventory(t *testing.T) {
	devNBID, devCaniID, bayID := uuid.New(), uuid.New(), uuid.New()
	moduleBayMap := map[uuid.UUID]moduleBayRef{bayID: {deviceID: devNBID, name: "PCIe1"}}
	installedID, spareID := openapi_types.UUID(uuid.New()), openapi_types.UUID(uuid.New())
	installedDisplay, spareDisplay := "CX4 installed in mn01", "CX4 (Serial: S) at location lab"
	raw := []nautobotapi.Module{
		{Id: &installedID, Display: &installedDisplay},
		{Id: &spareID, Display: &spareDisplay},
	}
	setNBRef(&raw[0].ParentModuleBay, bayID)

	got := MapModules(raw, moduleBayMap, map[uuid.UUID]uuid.UUID{devNBID: devCaniID}, nil, nil, nil)
	if len(got) != 2 {
		t.Fatalf("expected 2 modules, got %d", len(got))
	}
	for _, m := range got {
		if m.Name != "" {
			t.Errorf("imported module name = %q, want empty; display text is derived, not stored", m.Name)
		}
		if m.ParentDevice == devCaniID && m.ModuleBayName != "PCIe1" {
			t.Errorf("installed module bay = %q, want PCIe1", m.ModuleBayName)
		}
	}
}
