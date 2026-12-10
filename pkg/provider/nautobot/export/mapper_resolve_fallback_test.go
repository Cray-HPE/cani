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
	"strings"
	"testing"

	"github.com/Cray-HPE/cani/pkg/devicetypes"
	"github.com/google/uuid"
)

// ---------- resolveDeviceType error paths ----------

func TestResolveDeviceTypeStrictNoSlug(t *testing.T) {
	cache := NewLookupCache(nil)
	mapper := NewDeviceMapper(cache, &MapperOpts{Strict: true})
	dev := &devicetypes.CaniDeviceType{Slug: "", Model: ""}

	_, err := mapper.resolveDeviceType(dev)
	if err == nil {
		t.Fatal("expected error for strict mode with no slug/model")
	}
	if err.Error() != "device type slug is required" {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestResolveDeviceTypeNonStrictNoSlug(t *testing.T) {
	cache := NewLookupCache(nil)
	mapper := NewDeviceMapper(cache, &MapperOpts{Strict: false})
	dev := &devicetypes.CaniDeviceType{Slug: "", Model: ""}

	_, err := mapper.resolveDeviceType(dev)
	if !errors.Is(err, ErrDeviceUnclassified) {
		t.Errorf("expected ErrDeviceUnclassified, got %v", err)
	}
}

// ---------- resolveStatus error path ----------

func TestResolveStatusNoDefaultNoCreate(t *testing.T) {
	cache := NewLookupCache(nil)
	mapper := NewDeviceMapper(cache, &MapperOpts{DefaultStatus: ""})
	dev := &devicetypes.CaniDeviceType{}

	_, err := mapper.resolveStatus(dev, contentTypeDevice)
	if err == nil {
		t.Fatal("expected error when no status and no default")
	}
	if err.Error() != "status is required (use --default-status)" {
		t.Errorf("unexpected error: %v", err)
	}
}

// ---------- resolveRole error path ----------

func TestResolveRoleNoDefaultNoCreate(t *testing.T) {
	cache := NewLookupCache(nil)
	mapper := NewDeviceMapper(cache, &MapperOpts{DefaultRole: ""})
	dev := &devicetypes.CaniDeviceType{}

	_, err := mapper.resolveRole(dev)
	if err == nil {
		t.Fatal("expected error when no role and no default")
	}
	if err.Error() != "role is required (use --default-role)" {
		t.Errorf("unexpected error: %v", err)
	}
}

// ---------- resolveLocation error path ----------

func TestResolveLocationNoDefaultNoCreate(t *testing.T) {
	cache := NewLookupCache(nil)
	mapper := NewDeviceMapper(cache, &MapperOpts{DefaultLocation: ""})
	dev := &devicetypes.CaniDeviceType{}

	_, err := mapper.resolveLocation(dev)
	if err == nil {
		t.Fatal("expected error when no location and no default")
	}
	if !strings.Contains(err.Error(), "location is required") || !strings.Contains(err.Error(), "--default-location") {
		t.Errorf("unexpected error: %v", err)
	}
}

// ---------- resolveStatus auto-create path ----------

func TestResolveStatusAutoCreateActive(t *testing.T) {
	cache := NewLookupCache(nil)
	cache.SetCreateStatuses(true)
	// Pre-populate cache with "Active" so the lookup succeeds
	cache.statusesMu.Lock()
	cache.statuses["Active"] = &CachedItem{ID: uuid.New(), Name: "Active", ContentTypes: []string{contentTypeDevice}}
	cache.statusesMu.Unlock()

	mapper := NewDeviceMapper(cache, &MapperOpts{})
	dev := &devicetypes.CaniDeviceType{} // no status set
	item, err := mapper.resolveStatus(dev, contentTypeDevice)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if item.Name != "Active" {
		t.Errorf("expected auto-created 'Active', got %q", item.Name)
	}
}

func TestResolveStatusNoAutoCreateFails(t *testing.T) {
	cache := NewLookupCache(nil)
	// createStatuses is false by default
	mapper := NewDeviceMapper(cache, &MapperOpts{})
	dev := &devicetypes.CaniDeviceType{} // no status set, no default
	_, err := mapper.resolveStatus(dev, contentTypeDevice)
	if err == nil {
		t.Fatal("expected error when no status and no auto-create")
	}
}

// ---------- resolveRole auto-create path ----------

func TestResolveRoleAutoCreateGeneric(t *testing.T) {
	cache := NewLookupCache(nil)
	cache.SetCreateRoles(true)
	cache.rolesMu.Lock()
	cache.roles["Generic"] = &CachedItem{ID: uuid.New(), Name: "Generic", ContentTypes: []string{contentTypeDevice}}
	cache.rolesMu.Unlock()

	mapper := NewDeviceMapper(cache, &MapperOpts{})
	dev := &devicetypes.CaniDeviceType{} // no role set
	item, err := mapper.resolveRole(dev)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if item.Name != "Generic" {
		t.Errorf("expected auto-created 'Generic', got %q", item.Name)
	}
}

func TestResolveRoleNoAutoCreateFails(t *testing.T) {
	cache := NewLookupCache(nil)
	mapper := NewDeviceMapper(cache, &MapperOpts{})
	dev := &devicetypes.CaniDeviceType{}
	_, err := mapper.resolveRole(dev)
	if err == nil {
		t.Fatal("expected error when no role and no auto-create")
	}
}

// ---------- resolveLocation without any location ----------

func TestResolveLocationWithoutLocationFails(t *testing.T) {
	cache := NewLookupCache(nil)
	cache.SetCreateLocations(true)
	cache.locationsMu.Lock()
	cache.locations["Default"] = &CachedItem{ID: uuid.New(), Name: "Default"}
	cache.locationsMu.Unlock()

	mapper := NewDeviceMapper(cache, &MapperOpts{})
	dev := &devicetypes.CaniDeviceType{} // no location
	if _, err := mapper.resolveLocation(dev); err == nil {
		t.Fatal("expected an error for a device with no location source")
	}
}

func TestResolveLocationNoAutoCreateFails(t *testing.T) {
	cache := NewLookupCache(nil)
	mapper := NewDeviceMapper(cache, &MapperOpts{})
	dev := &devicetypes.CaniDeviceType{}
	_, err := mapper.resolveLocation(dev)
	if err == nil {
		t.Fatal("expected error when no location and no auto-create")
	}
}
