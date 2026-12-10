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
package datastores

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/Cray-HPE/cani/pkg/devicetypes"
)

// v1Alpha9ModuleInventory returns the v1alpha8 fixture stamped v1alpha9. It
// holds provider metadata in a CSM bucket only, so nothing in it is unowned.
func v1Alpha9ModuleInventory(t *testing.T) *devicetypes.Inventory {
	t.Helper()
	inventory := v1Alpha8ModuleInventory(t)
	inventory.SchemaVersion = devicetypes.SchemaVersionV1Alpha9
	return inventory
}

func TestJSONStoreMigratesV1Alpha9WithoutDataLoss(t *testing.T) {
	assertStoreUpgrade(t, v1Alpha9ModuleInventory(t), devicetypes.SchemaVersionV1Alpha9)
}

func TestJSONStoreMovesV1Alpha9MetadataOnLoad(t *testing.T) {
	inventory, ids := newCRUDInventory(t)
	inventory.SchemaVersion = devicetypes.SchemaVersionV1Alpha9
	node := inventory.Devices[ids.nodeID]
	node.Role = "Storage"
	node.ProviderMetadata["nautobot"] = map[string]any{"role": "typed-role-value", "asset_owner": "hpc-ops"}
	original := schemaMigrationJSON(t, inventory)
	path := filepath.Join(t.TempDir(), "inventory.json")
	if err := os.WriteFile(path, original, 0600); err != nil {
		t.Fatal(err)
	}
	var logged bytes.Buffer
	writer := log.Writer()
	log.SetOutput(&logged)
	t.Cleanup(func() { log.SetOutput(writer) })
	store := &JSONStore{Path: path}

	loaded, err := store.Load()

	if err != nil {
		t.Fatal(err)
	}
	saved := readSchemaMigrationFile(t, path)
	var persisted devicetypes.Inventory
	if err := json.Unmarshal(saved, &persisted); err != nil {
		t.Fatal(err)
	}
	if persisted.SchemaVersion != devicetypes.CurrentSchemaVersion {
		t.Errorf("saved version = %q, want %q", persisted.SchemaVersion, devicetypes.CurrentSchemaVersion)
	}
	for source, device := range map[string]*devicetypes.CaniDeviceType{
		"loaded": loaded.Devices[ids.nodeID], "saved": persisted.Devices[ids.nodeID],
	} {
		if device.Role != "Storage" {
			t.Errorf("%s role = %q, want the role field kept", source, device.Role)
		}
		if wantCustom := map[string]any{"asset_owner": "hpc-ops"}; !reflect.DeepEqual(device.CustomFields, wantCustom) {
			t.Errorf("%s custom fields = %v, want %v", source, device.CustomFields, wantCustom)
		}
		if _, held := device.ProviderMetadata["nautobot"]; held || device.ProviderMetadata["csm"] == nil {
			t.Errorf("%s provider metadata = %v, want the CSM bucket alone", source, device.ProviderMetadata)
		}
	}
	if !bytes.Equal(readSchemaMigrationFile(t, path+".canisave"), original) {
		t.Error("migration backup does not preserve the original v1alpha9 data")
	}
	wantLine := `Migration to v1alpha10: device "node-a" (` + ids.nodeID.String() + `): provider metadata "role" was dropped`
	if !strings.Contains(logged.String(), wantLine) {
		t.Errorf("log = %q, want a line containing %q", logged.String(), wantLine)
	}
	if strings.Contains(logged.String(), "typed-role-value") {
		t.Errorf("log prints the dropped value: %q", logged.String())
	}
	if _, err := store.Load(); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(readSchemaMigrationFile(t, path), saved) {
		t.Error("repeated load changed the migrated datastore")
	}
}

func TestJSONStoreRejectsV1Alpha9Writes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "inventory.json")
	store := &JSONStore{Path: path}

	if err := store.Save(v1Alpha9ModuleInventory(t)); !errors.Is(err, ErrUnsupportedSchemaVersion) {
		t.Fatalf("Save() error=%v, want ErrUnsupportedSchemaVersion for an unmigrated inventory", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("rejected write created a datastore: %v", err)
	}
}
