/* *
 *  MIT License
 *
 *  (C) Copyright 2023-2026 Hewlett Packard Enterprise Development LP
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

// Test coverage for cache.go
//
// | Function             | Happy-path test                 | Failure / edge test            |
// |----------------------|---------------------------------|--------------------------------|
// | writeDirCache        | TestDirCacheRoundTrip           | -                              |
// | readDirCache         | TestDirCacheRoundTrip           | TestReadDirCacheErrors         |
// | registerCachedTypes  | TestRegisterCachedTypes         | TestRegisterCachedTypes        |
// | removeDirCache       | TestRemoveDirCache              | TestRemoveDirCache             |

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDirCacheRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nested", cacheFileName)
	in := &dirCache{DeviceTypes: []CaniDeviceType{{Slug: "cache-rt-dev", Model: "M"}}}

	writeDirCache(path, in)

	out, err := readDirCache(path)
	if err != nil {
		t.Fatalf("readDirCache error: %v", err)
	}
	if len(out.DeviceTypes) != 1 || out.DeviceTypes[0].Slug != "cache-rt-dev" {
		t.Errorf("round-trip device types = %+v, want one slug cache-rt-dev", out.DeviceTypes)
	}
}

func TestReadDirCacheErrors(t *testing.T) {
	if _, err := readDirCache(filepath.Join(t.TempDir(), "absent.json")); err == nil {
		t.Error("expected error for missing cache file, got nil")
	}

	bad := filepath.Join(t.TempDir(), "bad.json")
	if err := os.WriteFile(bad, []byte("{not json"), 0o644); err != nil {
		t.Fatalf("setup write failed: %v", err)
	}
	if _, err := readDirCache(bad); err == nil {
		t.Error("expected error for malformed JSON, got nil")
	}
}

func TestReadDirCacheRejectsOldVersion(t *testing.T) {
	old := filepath.Join(t.TempDir(), cacheFileName)
	if err := os.WriteFile(old, []byte(`{"device_types":[]}`), 0o644); err != nil {
		t.Fatalf("setup write failed: %v", err)
	}
	if _, err := readDirCache(old); err == nil {
		t.Error("expected error for unversioned cache, got nil")
	}
}

func TestRegisterCachedTypes(t *testing.T) {
	t.Cleanup(func() {
		delete(allDeviceTypes, "cache-dev")
		delete(allModuleTypes, "cache-mod")
		delete(allCableTypes, "cache-cable")
		delete(allRackTypes, "cache-rack")
		delete(allFruTypes, "cache-fru")
		delete(allLocationTypes, "cache-loc")
	})

	c := &dirCache{
		DeviceTypes:   []CaniDeviceType{{Slug: "cache-dev"}, {Slug: ""}},
		ModuleTypes:   []CaniModuleType{{Slug: "cache-mod"}},
		CableTypes:    []CaniCableType{{Slug: "cache-cable"}},
		RackTypes:     []CaniRackType{{Slug: "cache-rack"}},
		FruTypes:      []CaniFruType{{Slug: "cache-fru"}},
		LocationTypes: []LocationTypeDefinition{{Slug: "cache-loc"}},
	}

	registerCachedTypes(c, "cache")

	if dt, ok := allDeviceTypes["cache-dev"]; !ok || dt.Source != "cache" {
		t.Errorf("device type not registered with source: %+v ok=%v", dt, ok)
	}
	if _, ok := allModuleTypes["cache-mod"]; !ok {
		t.Error("module type not registered")
	}
	if _, ok := allCableTypes["cache-cable"]; !ok {
		t.Error("cable type not registered")
	}
	if _, ok := allRackTypes["cache-rack"]; !ok {
		t.Error("rack type not registered")
	}
	if _, ok := allFruTypes["cache-fru"]; !ok {
		t.Error("fru type not registered")
	}
	if _, ok := allLocationTypes["cache-loc"]; !ok {
		t.Error("location type not registered")
	}
	if _, ok := allDeviceTypes[""]; ok {
		t.Error("empty-slug device type should not be registered")
	}

	before := len(allDeviceTypes)
	registerCachedTypes(c, "second") // already-exists path
	if len(allDeviceTypes) != before {
		t.Errorf("second registration changed device count: %d -> %d", before, len(allDeviceTypes))
	}
	if allDeviceTypes["cache-dev"].Source != "cache" {
		t.Error("second pass overwrote existing source")
	}
}

func TestRemoveDirCache(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, cacheFileName)
	if err := os.WriteFile(path, []byte("{}"), 0o644); err != nil {
		t.Fatalf("setup write failed: %v", err)
	}

	removeDirCache(dir)
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("cache file still present after removeDirCache, stat err = %v", err)
	}

	// Absent file: must not panic or error.
	removeDirCache(t.TempDir())
}
