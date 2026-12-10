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

package schema

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/Cray-HPE/cani/pkg/devicetypes"
)

// schemaFile is the committed artifact, resolved relative to this package's
// directory (the working directory used by `go test`).
const schemaFile = "inventory.schema.json"

func TestGeneratedSchemaMatchesCommittedFile(t *testing.T) {
	want, err := os.ReadFile(schemaFile)
	if err != nil {
		t.Fatalf("reading committed schema %q: %v (run `make schema` to create it)", schemaFile, err)
	}

	got, err := Generate()
	if err != nil {
		t.Fatalf("Generate() returned an unexpected error: %v", err)
	}

	if string(got) != string(want) {
		t.Errorf("generated schema differs from %s: an inventory struct changed.\n"+
			"Run `make schema` to regenerate and commit the updated artifact.", schemaFile)
	}
}

func TestGeneratedSchemaStructure(t *testing.T) {
	var doc map[string]any
	if err := json.Unmarshal(mustGenerate(t), &doc); err != nil {
		t.Fatalf("generated schema is not valid JSON: %v", err)
	}

	if got := doc["$schema"]; got != dialect {
		t.Errorf("$schema = %v, want %s", got, dialect)
	}
	if got := doc["x-cani-schema-version"]; got != devicetypes.CurrentSchemaVersion {
		t.Errorf("x-cani-schema-version = %v, want %s", got, devicetypes.CurrentSchemaVersion)
	}
	if got := doc["$id"]; got != schemaID {
		t.Errorf("$id = %v, want %s", got, schemaID)
	}

	version := childMap(t, childMap(t, doc, "properties"), "schemaVersion")
	if got := version["const"]; got != devicetypes.CurrentSchemaVersion {
		t.Errorf("schemaVersion.const = %v, want %s", got, devicetypes.CurrentSchemaVersion)
	}
	required, ok := doc["required"].([]any)
	if !ok || len(required) != 1 || required[0] != "schemaVersion" {
		t.Errorf("required = %#v, want [schemaVersion]", doc["required"])
	}

	defs := childMap(t, doc, "$defs")
	for _, name := range []string{
		"CaniDeviceType", "CaniRackType", "CaniLocationType", "CaniModuleType",
		"CaniCableType", "CaniFruType", "CaniInterface", "CaniPrefix",
		"CaniIPAddress", "CaniVLAN", "CaniVRF", "InventoryMetadata",
	} {
		if _, ok := defs[name]; !ok {
			t.Errorf("$defs missing expected type %q", name)
		}
	}
	if _, ok := defs["ObjectMeta"]; ok {
		t.Error("$defs must not contain ObjectMeta; its fields should be flattened into each type")
	}

	assertUUIDKeyedRef(t, childMap(t, doc, "properties"), "devices", "#/$defs/CaniDeviceType")

	// The embedded ObjectMeta.Status field must be promoted onto each type.
	device := childMap(t, defs, "CaniDeviceType")
	deviceProps := childMap(t, device, "properties")
	if _, ok := deviceProps["status"]; !ok {
		t.Error("CaniDeviceType is missing the promoted 'status' property from ObjectMeta")
	}
}

func TestInterfaceTemplateSchemaFields(t *testing.T) {
	var doc map[string]any
	if err := json.Unmarshal(mustGenerate(t), &doc); err != nil {
		t.Fatal(err)
	}
	spec := childMap(t, childMap(t, doc, "$defs"), "InterfaceSpec")
	assertOptionalTemplateString(t, spec, "nameTemplate")
	assertOptionalTemplateString(t, spec, "labelTemplate")
}

func assertOptionalTemplateString(t *testing.T, spec map[string]any, field string) {
	t.Helper()
	property := childMap(t, childMap(t, spec, "properties"), field)
	if property["type"] != "string" {
		t.Errorf("%s.type=%v, want string", field, property["type"])
	}
	value, present := spec["required"]
	if !present {
		return
	}
	required, ok := value.([]any)
	if !ok {
		t.Fatal("InterfaceSpec required fields are invalid")
	}
	for _, name := range required {
		if name == field {
			t.Errorf("%s must remain optional", field)
		}
	}
}

// mustGenerate returns the generated schema bytes or fails the test.
func mustGenerate(t *testing.T) []byte {
	t.Helper()
	data, err := Generate()
	if err != nil {
		t.Fatalf("Generate() returned an unexpected error: %v", err)
	}
	return data
}

// childMap fetches a nested object by key, failing if it is absent or not an object.
func childMap(t *testing.T, parent map[string]any, key string) map[string]any {
	t.Helper()
	child, ok := parent[key].(map[string]any)
	if !ok {
		t.Fatalf("expected %q to be a JSON object, got %T", key, parent[key])
	}
	return child
}

// assertUUIDKeyedRef checks that a collection property is a UUID-keyed object
// whose values reference the expected definition.
func assertUUIDKeyedRef(t *testing.T, props map[string]any, field, ref string) {
	t.Helper()
	coll := childMap(t, props, field)
	if coll["type"] != "object" {
		t.Errorf("%s.type = %v, want object", field, coll["type"])
	}
	names := childMap(t, coll, "propertyNames")
	if names["format"] != "uuid" {
		t.Errorf("%s.propertyNames.format = %v, want uuid", field, names["format"])
	}
	values := childMap(t, coll, "additionalProperties")
	if values["$ref"] != ref {
		t.Errorf("%s.additionalProperties.$ref = %v, want %s", field, values["$ref"], ref)
	}
}
