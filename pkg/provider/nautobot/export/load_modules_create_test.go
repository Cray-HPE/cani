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
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/Cray-HPE/cani/pkg/devicetypes"
	"github.com/google/uuid"
)

// moduleCreateConfig configures the fake Nautobot server used by
// createModuleFromCani tests.
type moduleCreateConfig struct {
	moduleTypeID    uuid.UUID
	moduleBayID     uuid.UUID
	moduleID        uuid.UUID
	idempotencyBody string // body for the modules-list (idempotency) GET
	createStatus    int    // status for the modules POST
}

// moduleCreateServer routes the four request kinds createModuleFromCani issues:
// the module-type lookup, the module-bay lookup (both returning an existing
// object so no sub-create is needed), the modules-list idempotency GET, and the
// modules create POST. modPostCalls counts only the module create POSTs.
func moduleCreateServer(cfg moduleCreateConfig, modPostCalls *int) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.Contains(r.URL.Path, "dcim/module-types"):
			w.WriteHeader(http.StatusOK)
			fmt.Fprintf(w, `{"count":1,"results":[{"id":%q,"model":"NVIDIA A100","display":"NVIDIA A100"}]}`, cfg.moduleTypeID.String())
		case strings.Contains(r.URL.Path, "dcim/module-bays"):
			w.WriteHeader(http.StatusOK)
			fmt.Fprintf(w, `{"count":1,"results":[{"id":%q,"name":"GPU Bay 0","display":"GPU Bay 0"}]}`, cfg.moduleBayID.String())
		case strings.Contains(r.URL.Path, "dcim/modules"):
			if r.Method == http.MethodPost {
				*modPostCalls++
				w.WriteHeader(cfg.createStatus)
				fmt.Fprintf(w, `{"id":%q,"display":"gpu-0"}`, cfg.moduleID.String())
				return
			}
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(cfg.idempotencyBody))
		default:
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"count":0,"results":[]}`))
		}
	}
}

// newModuleFixture builds a module plus the inventory and device-ID map needed
// to resolve its parent device.
func newModuleFixture(deviceName string) (*devicetypes.CaniModuleType, *devicetypes.Inventory, map[string]uuid.UUID) {
	parentDeviceID := uuid.New()
	parentNautobotID := uuid.New()
	dev := &devicetypes.CaniDeviceType{Name: deviceName}
	module := &devicetypes.CaniModuleType{
		Name:          "gpu-0",
		Model:         "NVIDIA A100",
		ParentDevice:  parentDeviceID,
		ModuleBayName: "GPU Bay 0",
		Serial:        "SN-GPU-001",
	}
	inv := &devicetypes.Inventory{
		Devices: map[uuid.UUID]*devicetypes.CaniDeviceType{parentDeviceID: dev},
	}
	createdDeviceIDs := map[string]uuid.UUID{deviceName: parentNautobotID}
	return module, inv, createdDeviceIDs
}

// defaultModuleCfg returns a config whose module type and bay already exist and
// whose bay is unoccupied, so the create POST proceeds.
func defaultModuleCfg(createStatus int) (moduleCreateConfig, *int) {
	var modPostCalls int
	return moduleCreateConfig{
		moduleTypeID:    uuid.New(),
		moduleBayID:     uuid.New(),
		moduleID:        uuid.New(),
		idempotencyBody: `{"count":0,"results":[]}`,
		createStatus:    createStatus,
	}, &modPostCalls
}

// -----------------------------------------------------------------------------
// createModuleFromCani
// -----------------------------------------------------------------------------

func TestCreateModuleFromCani_CreatesOn201(t *testing.T) {
	cfg, modPostCalls := defaultModuleCfg(http.StatusCreated)
	e, cleanup := newExporterWithServer(t, moduleCreateServer(cfg, modPostCalls))
	defer cleanup()
	seedActiveStatus(t, e, contentTypeModule)

	module, inv, createdDeviceIDs := newModuleFixture("compute-001")

	result := &LoadResult{}
	if err := e.createModuleFromCani(context.Background(), module, inv, createdDeviceIDs, result); err != nil {
		t.Fatalf("createModuleFromCani() error = %v", err)
	}
	if result.ModulesCreated != 1 {
		t.Errorf("ModulesCreated = %d, want 1", result.ModulesCreated)
	}
	if *modPostCalls != 1 {
		t.Errorf("expected exactly one module create POST, got %d", *modPostCalls)
	}
}

func TestCreateModuleFromCani_SkipsWhenBayOccupied(t *testing.T) {
	cfg, modPostCalls := defaultModuleCfg(http.StatusCreated)
	cfg.idempotencyBody = fmt.Sprintf(`{"count":1,"results":[{"id":%q,"display":"gpu-0"}]}`, uuid.NewString())
	e, cleanup := newExporterWithServer(t, moduleCreateServer(cfg, modPostCalls))
	defer cleanup()
	seedActiveStatus(t, e)

	module, inv, createdDeviceIDs := newModuleFixture("compute-001")

	result := &LoadResult{}
	if err := e.createModuleFromCani(context.Background(), module, inv, createdDeviceIDs, result); err != nil {
		t.Fatalf("createModuleFromCani() error = %v", err)
	}
	if result.ModulesSkipped != 1 {
		t.Errorf("ModulesSkipped = %d, want 1", result.ModulesSkipped)
	}
	if *modPostCalls != 0 {
		t.Errorf("expected no module create POST when the bay is occupied, got %d", *modPostCalls)
	}
}

func TestCreateModuleFromCani_DryRunSkipsCreate(t *testing.T) {
	cfg, modPostCalls := defaultModuleCfg(http.StatusCreated)
	e, cleanup := newExporterWithServer(t, moduleCreateServer(cfg, modPostCalls))
	defer cleanup()
	seedActiveStatus(t, e, contentTypeModule)
	e.Options.DryRun = true

	module, inv, createdDeviceIDs := newModuleFixture("compute-001")

	result := &LoadResult{}
	if err := e.createModuleFromCani(context.Background(), module, inv, createdDeviceIDs, result); err != nil {
		t.Fatalf("createModuleFromCani() error = %v", err)
	}
	if result.ModulesCreated != 1 {
		t.Errorf("ModulesCreated = %d, want 1", result.ModulesCreated)
	}
	if *modPostCalls != 0 {
		t.Errorf("expected no module create POST in dry-run, got %d", *modPostCalls)
	}
}

func TestCreateModuleFromCani_ErrorsWhenParentDeviceNotInInventory(t *testing.T) {
	cfg, modPostCalls := defaultModuleCfg(http.StatusCreated)
	e, cleanup := newExporterWithServer(t, moduleCreateServer(cfg, modPostCalls))
	defer cleanup()

	module, inv, createdDeviceIDs := newModuleFixture("compute-001")
	module.ParentDevice = uuid.New() // absent from the inventory

	result := &LoadResult{}
	if err := e.createModuleFromCani(context.Background(), module, inv, createdDeviceIDs, result); err == nil {
		t.Fatal("expected an error when the parent device is not in the inventory")
	}
}

func TestCreateModuleFromCani_ErrorsWhenParentDeviceNotInNautobot(t *testing.T) {
	cfg, modPostCalls := defaultModuleCfg(http.StatusCreated)
	e, cleanup := newExporterWithServer(t, moduleCreateServer(cfg, modPostCalls))
	defer cleanup()

	module, inv, _ := newModuleFixture("compute-001")

	result := &LoadResult{}
	// Empty createdDeviceIDs: the parent device was never created in Nautobot.
	if err := e.createModuleFromCani(context.Background(), module, inv, map[string]uuid.UUID{}, result); err == nil {
		t.Fatal("expected an error when the parent device is not in Nautobot")
	}
}

func TestCreateModuleFromCani_ErrorsWhenModuleTypeUnresolvable(t *testing.T) {
	// The module-type lookup returns an empty list and CreateModuleTypes is off
	// (default), so getOrCreateModuleType — and createModuleFromCani — fail.
	handler := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"count":0,"results":[]}`))
	}
	e, cleanup := newExporterWithServer(t, handler)
	defer cleanup()
	seedActiveStatus(t, e)

	module, inv, createdDeviceIDs := newModuleFixture("compute-001")

	result := &LoadResult{}
	if err := e.createModuleFromCani(context.Background(), module, inv, createdDeviceIDs, result); err == nil {
		t.Fatal("expected an error when the module type cannot be resolved")
	}
}

func TestCreateModuleFromCani_ReturnsErrorOnNon201(t *testing.T) {
	cfg, modPostCalls := defaultModuleCfg(http.StatusBadRequest)
	e, cleanup := newExporterWithServer(t, moduleCreateServer(cfg, modPostCalls))
	defer cleanup()
	seedActiveStatus(t, e)

	module, inv, createdDeviceIDs := newModuleFixture("compute-001")

	result := &LoadResult{}
	if err := e.createModuleFromCani(context.Background(), module, inv, createdDeviceIDs, result); err == nil {
		t.Fatal("expected an error when module create responds with 400")
	}
}
