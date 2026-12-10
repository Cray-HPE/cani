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

// ---------- DeviceMapper nil device ----------

func TestMapToNautobotDeviceNilDevice(t *testing.T) {
	cache := NewLookupCache(nil)
	mapper := NewDeviceMapper(cache, &MapperOpts{})

	_, err := mapper.MapToNautobotDevice(nil)
	if err == nil {
		t.Fatal("expected error for nil device")
	}
	if err.Error() != "device is nil" {
		t.Errorf("unexpected error message: %s", err.Error())
	}
}

func TestMapToWritableDeviceRequestNilDevice(t *testing.T) {
	cache := NewLookupCache(nil)
	mapper := NewDeviceMapper(cache, &MapperOpts{})

	_, err := mapper.MapToWritableDeviceRequest(nil)
	if err == nil {
		t.Fatal("expected error for nil device")
	}
	if err.Error() != "device is nil" {
		t.Errorf("unexpected error message: %s", err.Error())
	}
}

// ---------- MapToNautobotDevice error propagation ----------

func TestMapToNautobotDeviceNoDeviceType(t *testing.T) {
	cache := NewLookupCache(nil)
	locID := uuid.New()
	statusID := uuid.New()
	roleID := uuid.New()

	cache.locationsMu.Lock()
	cache.locations["DC"] = &CachedItem{ID: locID, Name: "DC"}
	cache.locationsMu.Unlock()
	cache.statusesMu.Lock()
	cache.statuses["Active"] = &CachedItem{ID: statusID, Name: "Active", ContentTypes: []string{contentTypeDevice}}
	cache.statusesMu.Unlock()
	cache.rolesMu.Lock()
	cache.roles["Server"] = &CachedItem{ID: roleID, Name: "Server", ContentTypes: []string{contentTypeDevice}}
	cache.rolesMu.Unlock()

	mapper := NewDeviceMapper(cache, &MapperOpts{
		Strict:          false,
		DefaultLocation: "DC",
		DefaultStatus:   "Active",
		DefaultRole:     "Server",
	})

	dev := &devicetypes.CaniDeviceType{
		Name: "no-type-device",
		Slug: "", // no slug
	}

	_, err := mapper.MapToNautobotDevice(dev)
	if err == nil {
		t.Fatal("expected error when device type can't be resolved")
	}
	if !errors.Is(err, ErrDeviceUnclassified) {
		t.Fatalf("expected ErrDeviceUnclassified, got %v", err)
	}
}

func TestMapToNautobotDeviceNoLocation(t *testing.T) {
	cache := NewLookupCache(nil)
	dtID := uuid.New()

	cache.deviceTypesMu.Lock()
	cache.deviceTypes["dt-noloc"] = &CachedItem{ID: dtID, Name: "DT-NoLoc"}
	cache.deviceTypesMu.Unlock()

	// No location cached, no default, no createLocations → error
	mapper := NewDeviceMapper(cache, &MapperOpts{
		DefaultLocation: "",
		DefaultStatus:   "Active",
		DefaultRole:     "Server",
	})

	dev := &devicetypes.CaniDeviceType{
		Name: "noloc-device",
		Slug: "dt-noloc",
	}

	_, err := mapper.MapToNautobotDevice(dev)
	if err == nil {
		t.Fatal("expected error when location can't be resolved")
	}
}

func TestMapToNautobotDeviceNoStatus(t *testing.T) {
	cache := NewLookupCache(nil)
	dtID := uuid.New()
	locID := uuid.New()

	cache.deviceTypesMu.Lock()
	cache.deviceTypes["dt-nostat"] = &CachedItem{ID: dtID, Name: "DT-NoStat"}
	cache.deviceTypesMu.Unlock()
	cache.locationsMu.Lock()
	cache.locations["DC-S"] = &CachedItem{ID: locID, Name: "DC-S"}
	cache.locationsMu.Unlock()

	// No status cached, no default → error
	mapper := NewDeviceMapper(cache, &MapperOpts{
		DefaultLocation: "DC-S",
		DefaultStatus:   "",
		DefaultRole:     "Server",
	})

	dev := &devicetypes.CaniDeviceType{
		Name: "nostat-device",
		Slug: "dt-nostat",
	}

	_, err := mapper.MapToNautobotDevice(dev)
	if err == nil {
		t.Fatal("expected error when status can't be resolved")
	}
}

func TestMapToNautobotDeviceNoRole(t *testing.T) {
	cache := NewLookupCache(nil)
	dtID := uuid.New()
	locID := uuid.New()
	statusID := uuid.New()

	cache.deviceTypesMu.Lock()
	cache.deviceTypes["dt-norole"] = &CachedItem{ID: dtID, Name: "DT-NoRole"}
	cache.deviceTypesMu.Unlock()
	cache.locationsMu.Lock()
	cache.locations["DC-R"] = &CachedItem{ID: locID, Name: "DC-R"}
	cache.locationsMu.Unlock()
	cache.statusesMu.Lock()
	cache.statuses["Active"] = &CachedItem{ID: statusID, Name: "Active", ContentTypes: []string{contentTypeDevice}}
	cache.statusesMu.Unlock()

	// No role cached, no default → error
	mapper := NewDeviceMapper(cache, &MapperOpts{
		DefaultLocation: "DC-R",
		DefaultStatus:   "Active",
		DefaultRole:     "",
	})

	dev := &devicetypes.CaniDeviceType{
		Name: "norole-device",
		Slug: "dt-norole",
	}

	_, err := mapper.MapToNautobotDevice(dev)
	if err == nil {
		t.Fatal("expected error when role can't be resolved")
	}
}

// ---------- MapToWritableDeviceRequest error propagation ----------

func TestMapToWritableDeviceRequestNoDeviceType(t *testing.T) {
	cache := NewLookupCache(nil)
	mapper := NewDeviceMapper(cache, &MapperOpts{
		Strict:          false,
		DefaultLocation: "DC",
		DefaultStatus:   "Active",
		DefaultRole:     "Server",
	})

	dev := &devicetypes.CaniDeviceType{Name: "fail-dt"}
	_, err := mapper.MapToWritableDeviceRequest(dev)
	if err == nil {
		t.Fatal("expected error when device type can't be resolved")
	}
}

func TestMapToWritableDeviceRequestNoLocation(t *testing.T) {
	cache := NewLookupCache(nil)
	dtID := uuid.New()
	cache.deviceTypesMu.Lock()
	cache.deviceTypes["wr-noloc"] = &CachedItem{ID: dtID, Name: "WR-NoLoc"}
	cache.deviceTypesMu.Unlock()

	mapper := NewDeviceMapper(cache, &MapperOpts{DefaultLocation: ""})
	dev := &devicetypes.CaniDeviceType{Name: "wr-fail-loc", Slug: "wr-noloc"}
	_, err := mapper.MapToWritableDeviceRequest(dev)
	if err == nil {
		t.Fatal("expected error when location can't be resolved")
	}
}

func TestMapToWritableDeviceRequestNoStatus(t *testing.T) {
	cache := NewLookupCache(nil)
	dtID := uuid.New()
	locID := uuid.New()
	cache.deviceTypesMu.Lock()
	cache.deviceTypes["wr-nostat"] = &CachedItem{ID: dtID, Name: "WR-NoStat"}
	cache.deviceTypesMu.Unlock()
	cache.locationsMu.Lock()
	cache.locations["DC-WS"] = &CachedItem{ID: locID, Name: "DC-WS"}
	cache.locationsMu.Unlock()

	mapper := NewDeviceMapper(cache, &MapperOpts{
		DefaultLocation: "DC-WS",
		DefaultStatus:   "",
	})
	dev := &devicetypes.CaniDeviceType{Name: "wr-fail-stat", Slug: "wr-nostat"}
	_, err := mapper.MapToWritableDeviceRequest(dev)
	if err == nil {
		t.Fatal("expected error when status can't be resolved")
	}
}

func TestMapToWritableDeviceRequestNoRole(t *testing.T) {
	cache := NewLookupCache(nil)
	dtID := uuid.New()
	locID := uuid.New()
	statusID := uuid.New()
	cache.deviceTypesMu.Lock()
	cache.deviceTypes["wr-norole"] = &CachedItem{ID: dtID, Name: "WR-NoRole"}
	cache.deviceTypesMu.Unlock()
	cache.locationsMu.Lock()
	cache.locations["DC-WR2"] = &CachedItem{ID: locID, Name: "DC-WR2"}
	cache.locationsMu.Unlock()
	cache.statusesMu.Lock()
	cache.statuses["Active"] = &CachedItem{ID: statusID, Name: "Active", ContentTypes: []string{contentTypeDevice}}
	cache.statusesMu.Unlock()

	mapper := NewDeviceMapper(cache, &MapperOpts{
		DefaultLocation: "DC-WR2",
		DefaultStatus:   "Active",
		DefaultRole:     "",
	})
	dev := &devicetypes.CaniDeviceType{Name: "wr-fail-role", Slug: "wr-norole"}
	_, err := mapper.MapToWritableDeviceRequest(dev)
	if err == nil {
		t.Fatal("expected error when role can't be resolved")
	}
}
