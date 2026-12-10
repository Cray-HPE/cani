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

// moduleListCreateServer routes a GET (list lookup) and a POST (create) on the
// same resource path to distinct responses. The exporter's get-or-create
// helpers list first and create on a miss, so a single handler can drive both
// branches.
func moduleListCreateServer(listBody string, createStatus int, createBody string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodPost {
			w.WriteHeader(createStatus)
			_, _ = w.Write([]byte(createBody))
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(listBody))
	}
}

// moduleIfaceServer answers the interface-create POST with the supplied body
// and every other request (the prefetch list and best-effort role lookup) with
// an empty result set. postCalls counts only the interface POSTs.
func moduleIfaceServer(postCalls *int, createStatus int, createBody string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodPost && strings.Contains(r.URL.Path, "dcim/interfaces") {
			*postCalls++
			w.WriteHeader(createStatus)
			_, _ = w.Write([]byte(createBody))
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"count":0,"results":[]}`))
	}
}

// -----------------------------------------------------------------------------
// getOrCreateModuleType
// -----------------------------------------------------------------------------

func TestGetOrCreateModuleType_FindsExisting(t *testing.T) {
	mtID := uuid.New()
	body := fmt.Sprintf(`{"count":1,"results":[{"id":%q,"model":"NVIDIA A100","display":"NVIDIA A100"}]}`, mtID.String())
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusOK, body))
	defer cleanup()

	module := &devicetypes.CaniModuleType{Model: "NVIDIA A100"}
	item, err := e.getOrCreateModuleType(context.Background(), module)
	if err != nil {
		t.Fatalf("getOrCreateModuleType() error = %v", err)
	}
	if item == nil || item.ID != mtID || item.Name != "NVIDIA A100" {
		t.Errorf("expected existing module type %s/NVIDIA A100, got %+v", mtID, item)
	}
}

func TestGetOrCreateModuleType_ErrorsWhenNotFoundAndCreateDisabled(t *testing.T) {
	// CreateModuleTypes defaults to false, so an absent module type is fatal.
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusOK, `{"count":0,"results":[]}`))
	defer cleanup()

	module := &devicetypes.CaniModuleType{Model: "Unknown NIC"}
	if _, err := e.getOrCreateModuleType(context.Background(), module); err == nil {
		t.Fatal("expected an error when the module type is absent and creation is disabled")
	}
}

func TestGetOrCreateModuleType_CreatesWhenEnabled(t *testing.T) {
	mtID := uuid.New()
	createBody := fmt.Sprintf(`{"id":%q,"model":"ConnectX-6","display":"ConnectX-6"}`, mtID.String())
	e, cleanup := newExporterWithServer(t, moduleListCreateServer(`{"count":0,"results":[]}`, http.StatusCreated, createBody))
	defer cleanup()
	e.Options.CreateModuleTypes = true
	seedManufacturer(e, "NVIDIA")

	module := &devicetypes.CaniModuleType{Model: "ConnectX-6", Manufacturer: "NVIDIA", PartNumber: "MCX653"}
	item, err := e.getOrCreateModuleType(context.Background(), module)
	if err != nil {
		t.Fatalf("getOrCreateModuleType() error = %v", err)
	}
	if item == nil || item.ID != mtID || item.Name != "ConnectX-6" {
		t.Errorf("expected created module type %s/ConnectX-6, got %+v", mtID, item)
	}
}

func TestGetOrCreateModuleType_ErrorsOnCreateNon201(t *testing.T) {
	e, cleanup := newExporterWithServer(t, moduleListCreateServer(`{"count":0,"results":[]}`, http.StatusBadRequest, `{"detail":"bad"}`))
	defer cleanup()
	e.Options.CreateModuleTypes = true
	seedManufacturer(e, "NVIDIA")

	module := &devicetypes.CaniModuleType{Model: "ConnectX-6", Manufacturer: "NVIDIA"}
	if _, err := e.getOrCreateModuleType(context.Background(), module); err == nil {
		t.Fatal("expected an error when module type creation responds with 400")
	}
}

// -----------------------------------------------------------------------------
// getOrCreateModuleBay
// -----------------------------------------------------------------------------

func TestGetOrCreateModuleBay_FindsExisting(t *testing.T) {
	bayID := uuid.New()
	body := fmt.Sprintf(`{"count":1,"results":[{"id":%q,"name":"GPU Bay 0","display":"GPU Bay 0"}]}`, bayID.String())
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusOK, body))
	defer cleanup()

	item, err := e.getOrCreateModuleBay(context.Background(), uuid.New(), "GPU Bay 0")
	if err != nil {
		t.Fatalf("getOrCreateModuleBay() error = %v", err)
	}
	if item == nil || item.ID != bayID || item.Name != "GPU Bay 0" {
		t.Errorf("expected existing module bay %s/GPU Bay 0, got %+v", bayID, item)
	}
}

func TestGetOrCreateModuleBay_CreatesWhenNotFound(t *testing.T) {
	bayID := uuid.New()
	createBody := fmt.Sprintf(`{"id":%q,"name":"GPU Bay 1","display":"GPU Bay 1"}`, bayID.String())
	e, cleanup := newExporterWithServer(t, moduleListCreateServer(`{"count":0,"results":[]}`, http.StatusCreated, createBody))
	defer cleanup()

	item, err := e.getOrCreateModuleBay(context.Background(), uuid.New(), "GPU Bay 1")
	if err != nil {
		t.Fatalf("getOrCreateModuleBay() error = %v", err)
	}
	if item == nil || item.ID != bayID || item.Name != "GPU Bay 1" {
		t.Errorf("expected created module bay %s/GPU Bay 1, got %+v", bayID, item)
	}
}

func TestGetOrCreateModuleBay_ErrorsOnCreateNon201(t *testing.T) {
	e, cleanup := newExporterWithServer(t, moduleListCreateServer(`{"count":0,"results":[]}`, http.StatusInternalServerError, `{}`))
	defer cleanup()

	if _, err := e.getOrCreateModuleBay(context.Background(), uuid.New(), "GPU Bay 2"); err == nil {
		t.Fatal("expected an error when module bay creation responds with 500")
	}
}

// -----------------------------------------------------------------------------
// createModuleInterfaces
// -----------------------------------------------------------------------------

func TestCreateModuleInterfaces_CreatesValidSkipsInvalid(t *testing.T) {
	var postCalls int
	created := fmt.Sprintf(`{"id":%q,"name":"hsn0","display":"hsn0"}`, uuid.NewString())
	e, cleanup := newExporterWithServer(t, moduleIfaceServer(&postCalls, http.StatusCreated, created))
	defer cleanup()
	seedActiveStatus(t, e)
	e.Cache.roles["hsn"] = &CachedItem{ID: uuid.New(), Name: "hsn", ContentTypes: []string{contentTypeInterface}}

	module := &devicetypes.CaniModuleType{
		Name: "ConnectX-6",
		Interfaces: []devicetypes.InterfaceSpec{
			{Name: "hsn0", Type: devicetypes.InterfacesElemType("100gbase-x-qsfp28")},
			{Name: "nvlink0", Type: devicetypes.InterfacesElemType("nvlink")},
		},
	}

	result := &LoadResult{}
	if err := e.createModuleInterfaces(context.Background(), module, uuid.New(), result); err != nil {
		t.Fatalf("createModuleInterfaces() error = %v", err)
	}
	if result.IfacesCreated != 1 {
		t.Errorf("IfacesCreated = %d, want 1 (only the Nautobot-supported interface)", result.IfacesCreated)
	}
	if result.IfacesUnsupported != 1 {
		t.Errorf("IfacesUnsupported = %d, want 1 (the nvlink interface)", result.IfacesUnsupported)
	}
	if postCalls != 1 {
		t.Errorf("expected exactly one interface POST, got %d", postCalls)
	}
}

func TestCreateModuleInterfaces_SkipsExistingInterface(t *testing.T) {
	var postCalls int
	e, cleanup := newExporterWithServer(t, moduleIfaceServer(&postCalls, http.StatusCreated, `{}`))
	defer cleanup()
	moduleID := uuid.New()
	// Pre-seed the cache so the interface is treated as already present.
	e.Cache.CacheInterface(moduleID, "hsn0", &CachedItem{ID: uuid.New(), Name: "hsn0"})

	module := &devicetypes.CaniModuleType{
		Name: "ConnectX-6",
		Interfaces: []devicetypes.InterfaceSpec{
			{Name: "hsn0", Type: devicetypes.InterfacesElemType("100gbase-x-qsfp28")},
		},
	}

	result := &LoadResult{}
	if err := e.createModuleInterfaces(context.Background(), module, moduleID, result); err != nil {
		t.Fatalf("createModuleInterfaces() error = %v", err)
	}
	if result.IfacesCreated != 0 || result.IfacesSkipped != 1 {
		t.Errorf("created=%d skipped=%d, want 0/1", result.IfacesCreated, result.IfacesSkipped)
	}
	if postCalls != 0 {
		t.Errorf("expected no interface POST for an existing interface, got %d", postCalls)
	}
}

func TestCreateModuleInterfaces_KeepsPortNamedLikeDevicePort(t *testing.T) {
	var postCalls int
	created := fmt.Sprintf(`{"id":%q,"name":"HSN 0","display":"HSN 0"}`, uuid.NewString())
	e, cleanup := newExporterWithServer(t, moduleIfaceServer(&postCalls, http.StatusCreated, created))
	defer cleanup()
	seedActiveStatus(t, e)
	e.Cache.roles["hsn"] = &CachedItem{ID: uuid.New(), Name: "hsn", ContentTypes: []string{contentTypeInterface}}
	parentDeviceID := uuid.New()
	e.Cache.CacheInterface(parentDeviceID, "HSN 0", &CachedItem{ID: uuid.New(), Name: "HSN 0"})
	module := &devicetypes.CaniModuleType{Name: "cx7-a",
		Interfaces: []devicetypes.InterfaceSpec{{Name: "HSN 0", Type: devicetypes.InterfacesElemTypeA400GbaseXQsfpdd}}}

	result := &LoadResult{}
	if err := e.createModuleInterfaces(context.Background(), module, uuid.New(), result); err != nil {
		t.Fatalf("createModuleInterfaces() error = %v", err)
	}
	if result.IfacesCreated != 1 || result.IfacesSkipped != 0 || postCalls != 1 {
		t.Errorf("created=%d skipped=%d posts=%d, want 1/0/1",
			result.IfacesCreated, result.IfacesSkipped, postCalls)
	}
}

func TestCreateModuleInterfaces_DryRunPlansPortsWithoutModuleID(t *testing.T) {
	e, cleanup := newExporterWithServer(t, func(_ http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected %s %s during a dry run", r.Method, r.URL)
	})
	defer cleanup()
	e.Options.DryRun = true
	module := &devicetypes.CaniModuleType{
		Name: "ConnectX-6",
		Interfaces: []devicetypes.InterfaceSpec{
			{Name: "hsn0", Type: devicetypes.InterfacesElemType("100gbase-x-qsfp28")},
			{Name: "nvlink0", Type: devicetypes.InterfacesElemType("nvlink")},
		},
	}

	result := &LoadResult{}
	if err := e.createModuleInterfaces(context.Background(), module, uuid.Nil, result); err != nil {
		t.Fatalf("createModuleInterfaces() error = %v", err)
	}
	if result.IfacesCreated != 1 || result.IfacesUnsupported != 1 || result.IfacesSkipped != 0 {
		t.Errorf("created=%d unsupported=%d skipped=%d, want 1/1/0",
			result.IfacesCreated, result.IfacesUnsupported, result.IfacesSkipped)
	}
}

func TestCreateModuleInterfaces_ReturnsErrorWhenCreateFails(t *testing.T) {
	var postCalls int
	e, cleanup := newExporterWithServer(t, moduleIfaceServer(&postCalls, http.StatusBadRequest, `{"detail":"bad"}`))
	defer cleanup()
	seedActiveStatus(t, e)

	module := &devicetypes.CaniModuleType{
		Name: "ConnectX-6",
		Interfaces: []devicetypes.InterfaceSpec{
			{Name: "hsn0", Type: devicetypes.InterfacesElemType("100gbase-x-qsfp28")},
		},
	}

	result := &LoadResult{}
	if err := e.createModuleInterfaces(context.Background(), module, uuid.New(), result); err == nil {
		t.Fatal("expected an error when the underlying interface create fails")
	}
}

func TestCreateModuleInterfaces_EmptyInterfacesNoOp(t *testing.T) {
	var postCalls int
	e, cleanup := newExporterWithServer(t, moduleIfaceServer(&postCalls, http.StatusCreated, `{}`))
	defer cleanup()

	module := &devicetypes.CaniModuleType{Name: "Empty"}
	result := &LoadResult{}
	if err := e.createModuleInterfaces(context.Background(), module, uuid.New(), result); err != nil {
		t.Fatalf("createModuleInterfaces() error = %v", err)
	}
	if result.IfacesCreated != 0 || postCalls != 0 {
		t.Errorf("expected no work for a module with no interfaces, got created=%d posts=%d",
			result.IfacesCreated, postCalls)
	}
}
