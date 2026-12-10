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
	"errors"
	"testing"

	"github.com/Cray-HPE/cani/pkg/devicetypes"
	"github.com/google/uuid"
)

// ---------- NewNautobotClient ----------

func TestNewNautobotClientErrors(t *testing.T) {
	_, err := NewNautobotClient("", "token")
	if err == nil {
		t.Error("expected error for empty URL")
	}

	_, err = NewNautobotClient("http://example.com", "")
	if err == nil {
		t.Error("expected error for empty token")
	}
}

func TestNewNautobotClientSuccess(t *testing.T) {
	client, err := NewNautobotClient("http://example.com", "test-token")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if client == nil {
		t.Fatal("expected non-nil client")
	}
}

// ---------- ValidateInventory (additional edge cases) ----------

func TestValidateInventoryNil(t *testing.T) {
	if err := ValidateInventory(nil); err == nil {
		t.Error("expected error for nil inventory")
	}
}

func TestValidateInventoryEmpty(t *testing.T) {
	if err := ValidateInventory(&devicetypes.Inventory{
		Devices: map[uuid.UUID]*devicetypes.CaniDeviceType{},
	}); err == nil {
		t.Error("expected error for empty devices")
	}
}

func TestValidateInventoryAllNilDevices(t *testing.T) {
	if err := ValidateInventory(&devicetypes.Inventory{
		Devices: map[uuid.UUID]*devicetypes.CaniDeviceType{
			uuid.New(): nil,
		},
	}); err == nil {
		t.Error("expected error for all nil devices")
	}
}

func TestValidateInventoryOnlySystem(t *testing.T) {
	if err := ValidateInventory(&devicetypes.Inventory{
		Devices: map[uuid.UUID]*devicetypes.CaniDeviceType{
			uuid.New(): {Name: "sys", Type: "system"},
		},
	}); err == nil {
		t.Error("expected error for only system devices")
	}
}

func TestValidateInventoryOnlyUnnamed(t *testing.T) {
	if err := ValidateInventory(&devicetypes.Inventory{
		Devices: map[uuid.UUID]*devicetypes.CaniDeviceType{
			uuid.New(): {Name: "", Type: "node"},
		},
	}); err == nil {
		t.Error("expected error for only unnamed devices")
	}
}

func TestValidateInventoryValid(t *testing.T) {
	if err := ValidateInventory(&devicetypes.Inventory{
		Devices: map[uuid.UUID]*devicetypes.CaniDeviceType{
			uuid.New(): {Name: "server-1", Type: "node"},
		},
	}); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

// ---------- NewExporter ----------

func TestNewExporterOptions(t *testing.T) {
	cache := NewLookupCache(nil)
	opts := &ExporterOpts{
		DryRun:          true,
		Merge:           true,
		DefaultLocation: "Site-1",
		DefaultStatus:   "Active",
		DefaultRole:     "Server",
	}

	exp := NewExporter(nil, cache, opts)
	if exp == nil {
		t.Fatal("expected non-nil exporter")
	}
	if exp.Options.DryRun != true {
		t.Error("DryRun not set")
	}
	if exp.Options.Merge != true {
		t.Error("Merge not set")
	}
}

// ---------- ExporterOpts fields ----------

func TestExporterOptsAllFlags(t *testing.T) {
	opts := &ExporterOpts{
		DefaultLocation:     "DC1",
		DefaultRole:         "Leaf",
		DefaultStatus:       "Planned",
		Merge:               true,
		DryRun:              false,
		Strict:              true,
		CreateDeviceTypes:   true,
		CreateLocationTypes: true,
		CreateModuleTypes:   true,
		CreateLocations:     true,
		CreateStatuses:      true,
		CreateRoles:         true,
	}
	if opts.DefaultLocation != "DC1" {
		t.Errorf("DefaultLocation = %q", opts.DefaultLocation)
	}
	if !opts.CreateDeviceTypes {
		t.Error("CreateDeviceTypes should be true")
	}
	if !opts.Strict {
		t.Error("Strict should be true")
	}
}

// ---------- ErrDeviceUnclassified sentinel ----------

func TestErrDeviceUnclassifiedSentinel(t *testing.T) {
	cache := NewLookupCache(nil)
	mapper := NewDeviceMapper(cache, &MapperOpts{Strict: false})
	dev := &devicetypes.CaniDeviceType{} // no slug or model

	_, err := mapper.resolveDeviceType(dev)
	if !errors.Is(err, ErrDeviceUnclassified) {
		t.Errorf("expected ErrDeviceUnclassified, got %v", err)
	}
}
