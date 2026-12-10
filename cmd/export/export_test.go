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
 *  THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
 *  LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING
 *  FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS
 *  IN THE SOFTWARE.
 *
 */
package export

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Cray-HPE/cani/internal/cli"
	"github.com/Cray-HPE/cani/internal/config"
	"github.com/Cray-HPE/cani/pkg/datastores"
	"github.com/Cray-HPE/cani/pkg/devicetypes"
	"github.com/google/uuid"
)

type fakeExportProvider struct {
	exportCalls int
	exportErr   error
	mutate      func(*devicetypes.Inventory)
}

func (provider *fakeExportProvider) Transform(context.Context, devicetypes.Inventory) (*devicetypes.TransformResult, error) {
	return nil, nil
}

func (provider *fakeExportProvider) NewProviderCmd(*cli.Command) (*cli.Command, error) {
	return &cli.Command{}, nil
}

func (provider *fakeExportProvider) Slug() string {
	return "fake-export"
}

func (provider *fakeExportProvider) Export(_ context.Context, _ *cli.Command, _ []string, inventory *devicetypes.Inventory) error {
	provider.exportCalls++
	if provider.mutate != nil {
		provider.mutate(inventory)
	}
	return provider.exportErr
}

func prepareExportTest(t *testing.T, inventory *devicetypes.Inventory) (*cli.Command, string) {
	t.Helper()
	directory := t.TempDir()
	inventoryPath := filepath.Join(directory, "inventory.json")
	jsonStore := &datastores.JSONStore{Path: inventoryPath}
	if err := jsonStore.Save(inventory); err != nil {
		t.Fatalf("writing export test inventory: %v", err)
	}

	originalConfig := config.Cfg
	originalDatastore := datastores.Datastore
	config.Cfg = &config.Config{
		Path:      filepath.Join(directory, "config.yaml"),
		Datastore: inventoryPath,
	}
	t.Cleanup(func() {
		config.Cfg = originalConfig
		datastores.Datastore = originalDatastore
	})

	root := &cli.Command{Use: "cani"}
	root.PersistentFlags().String("datastore", "json", "")
	command := &cli.Command{Use: "fake-export"}
	root.AddCommand(command)
	return command, inventoryPath
}

func connectedExportInventory() (*devicetypes.Inventory, uuid.UUID) {
	deviceID := uuid.New()
	interfaceID := uuid.New()
	cableID := uuid.New()
	inventory := devicetypes.NewInventory()
	inventory.Devices[deviceID] = &devicetypes.CaniDeviceType{
		ID: deviceID, Name: "switch-01",
		Interfaces: []devicetypes.InterfaceSpec{{ID: interfaceID, Name: "port1"}},
	}
	inventory.Cables[cableID] = &devicetypes.CaniCableType{
		ID:                 cableID,
		Label:              "uplink",
		TerminationADevice: deviceID,
		TerminationAPort:   "port1",
		TerminationA:       interfaceID,
	}
	return inventory, deviceID
}

func TestRunExportRejectsInvalidCableBeforeProvider(t *testing.T) {
	deviceID := uuid.New()
	inventory := devicetypes.NewInventory()
	inventory.Devices[deviceID] = &devicetypes.CaniDeviceType{
		ID: deviceID, Name: "firewall-01",
		Interfaces: []devicetypes.InterfaceSpec{{ID: uuid.New(), Name: "port1"}},
	}
	inventory.Cables[uuid.New()] = &devicetypes.CaniCableType{
		Label:              "invalid-uplink",
		TerminationBDevice: deviceID,
		TerminationBPort:   "port3",
	}
	command, inventoryPath := prepareExportTest(t, inventory)
	before, err := os.ReadFile(inventoryPath)
	if err != nil {
		t.Fatalf("reading inventory before export: %v", err)
	}
	provider := &fakeExportProvider{}

	err = runExport(command, nil, provider)

	if err == nil {
		t.Fatal("expected invalid cable preflight to fail export")
	}
	if !strings.Contains(err.Error(), `termination B port "port3" not found on device "firewall-01"`) {
		t.Errorf("runExport() error = %q, want endpoint context", err)
	}
	if provider.exportCalls != 0 {
		t.Errorf("provider Export calls = %d, want 0", provider.exportCalls)
	}
	after, err := os.ReadFile(inventoryPath)
	if err != nil {
		t.Fatalf("reading inventory after export: %v", err)
	}
	if !bytes.Equal(after, before) {
		t.Error("invalid export rewrote the inventory datastore")
	}
}

func TestRunExportInvokesProviderForValidInventory(t *testing.T) {
	inventory, _ := connectedExportInventory()
	command, _ := prepareExportTest(t, inventory)
	provider := &fakeExportProvider{}

	if err := runExport(command, nil, provider); err != nil {
		t.Fatalf("runExport() unexpected error: %v", err)
	}
	if provider.exportCalls != 1 {
		t.Errorf("provider Export calls = %d, want 1", provider.exportCalls)
	}
}

func TestRunExportPersistsExternalIDAfterProviderError(t *testing.T) {
	inventory, deviceID := connectedExportInventory()
	command, inventoryPath := prepareExportTest(t, inventory)
	externalID := uuid.New()
	provider := &fakeExportProvider{
		exportErr: errors.New("provider failed after reconciliation"),
		mutate: func(inventory *devicetypes.Inventory) {
			inventory.Devices[deviceID].ExternalIDs = map[string]uuid.UUID{"fake-export": externalID}
		},
	}

	if err := runExport(command, nil, provider); err == nil {
		t.Fatal("expected provider error to be returned")
	}
	reloaded, err := (&datastores.JSONStore{Path: inventoryPath}).Load()
	if err != nil {
		t.Fatalf("reloading inventory after provider error: %v", err)
	}
	if got := reloaded.Devices[deviceID].ExternalIDs["fake-export"]; got != externalID {
		t.Errorf("persisted external ID = %s, want %s", got, externalID)
	}
}

func TestRunExportDryRunLeavesTheDatastoreUntouched(t *testing.T) {
	for name, exportErr := range map[string]error{"success": nil, "provider error": errors.New("boom")} {
		t.Run(name, func(t *testing.T) {
			inventory, deviceID := connectedExportInventory()
			command, inventoryPath := prepareExportTest(t, inventory)
			command.Flags().Bool("dry-run", false, "")
			if err := command.Flags().Set("dry-run", "true"); err != nil {
				t.Fatalf("setting --dry-run: %v", err)
			}
			before, err := os.ReadFile(inventoryPath)
			if err != nil {
				t.Fatalf("reading inventory before export: %v", err)
			}
			provider := &fakeExportProvider{
				exportErr: exportErr,
				mutate: func(inventory *devicetypes.Inventory) {
					inventory.Devices[deviceID].ExternalIDs = map[string]uuid.UUID{"fake-export": uuid.New()}
				},
			}

			err = runExport(command, nil, provider)

			if (err != nil) != (exportErr != nil) {
				t.Fatalf("runExport error = %v, want error: %v", err, exportErr != nil)
			}
			after, err := os.ReadFile(inventoryPath)
			if err != nil {
				t.Fatalf("reading inventory after export: %v", err)
			}
			if !bytes.Equal(before, after) {
				t.Error("dry run rewrote the inventory file")
			}
		})
	}
}
