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
	"testing"

	"github.com/Cray-HPE/cani/pkg/devicetypes"
	nautobotapi "github.com/Cray-HPE/cani/pkg/nautobot"
	"github.com/google/uuid"
)

// ---------- compareDeviceFields ----------

func TestCompareDeviceFieldsSerial(t *testing.T) {
	dev := &devicetypes.CaniDeviceType{
		Serial: "NEW-SN",
	}
	oldSerial := "OLD-SN"
	remote := &nautobotapi.Device{
		Serial: &oldSerial,
	}

	cache := NewLookupCache(nil)
	mapper := NewDeviceMapper(cache, &MapperOpts{})

	diffs := compareDeviceFields(dev, remote, mapper)

	found := false
	for _, d := range diffs {
		if d.Field == "serial" && d.LocalVal == "NEW-SN" && d.RemoteVal == "OLD-SN" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected serial diff, got: %+v", diffs)
	}
}

func TestCompareDeviceFieldsAssetTag(t *testing.T) {
	dev := &devicetypes.CaniDeviceType{
		AssetTag: "NEW-TAG",
	}
	oldTag := "OLD-TAG"
	remote := &nautobotapi.Device{
		AssetTag: &oldTag,
	}

	cache := NewLookupCache(nil)
	mapper := NewDeviceMapper(cache, &MapperOpts{})

	diffs := compareDeviceFields(dev, remote, mapper)

	found := false
	for _, d := range diffs {
		if d.Field == "asset_tag" && d.LocalVal == "NEW-TAG" && d.RemoteVal == "OLD-TAG" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected asset_tag diff, got: %+v", diffs)
	}
}

func TestCompareDeviceFieldsNoChanges(t *testing.T) {
	dev := &devicetypes.CaniDeviceType{}
	remote := &nautobotapi.Device{}

	cache := NewLookupCache(nil)
	mapper := NewDeviceMapper(cache, &MapperOpts{})

	diffs := compareDeviceFields(dev, remote, mapper)
	if len(diffs) != 0 {
		t.Errorf("expected no diffs for empty device, got: %+v", diffs)
	}
}

// ---------- compareDeviceFields with position/face diffs ----------

func TestCompareDeviceFieldsPositionFace(t *testing.T) {
	pos := 5
	dev := &devicetypes.CaniDeviceType{
		RackPosition: 10,
		Face:         "rear",
	}
	remote := &nautobotapi.Device{
		Position: &pos,
	}
	setNBValue(&remote.Face, "front")

	cache := NewLookupCache(nil)
	mapper := NewDeviceMapper(cache, &MapperOpts{})

	diffs := compareDeviceFields(dev, remote, mapper)

	posFound := false
	faceFound := false
	for _, d := range diffs {
		if d.Field == "position" {
			posFound = true
		}
		if d.Field == "face" {
			faceFound = true
		}
	}
	if !posFound {
		t.Error("expected position diff")
	}
	if !faceFound {
		t.Error("expected face diff")
	}
}

// ---------- compareDeviceFields with type/location/status/role diffs ----------

func TestCompareDeviceFieldsTypeDiff(t *testing.T) {
	cache := NewLookupCache(nil)
	localDtID := uuid.New()
	remoteDtID := uuid.New()

	cache.deviceTypesMu.Lock()
	cache.deviceTypes["local-type"] = &CachedItem{ID: localDtID, Name: "LocalType"}
	cache.deviceTypesMu.Unlock()
	cache.locationsMu.Lock()
	cache.locations["Site"] = &CachedItem{ID: uuid.New(), Name: "Site"}
	cache.locationsMu.Unlock()
	cache.statusesMu.Lock()
	cache.statuses["Active"] = &CachedItem{ID: uuid.New(), Name: "Active", ContentTypes: []string{contentTypeDevice}}
	cache.statusesMu.Unlock()
	cache.rolesMu.Lock()
	cache.roles["Server"] = &CachedItem{ID: uuid.New(), Name: "Server", ContentTypes: []string{contentTypeDevice}}
	cache.rolesMu.Unlock()

	mapper := NewDeviceMapper(cache, &MapperOpts{
		DefaultLocation: "Site",
		DefaultStatus:   "Active",
		DefaultRole:     "Server",
	})

	dev := &devicetypes.CaniDeviceType{Slug: "local-type"}

	// Build remote with a different device type ID
	remote := &nautobotapi.Device{}
	mustSetRefID(t, &remote.DeviceType, remoteDtID)
	mustSetRefID(t, &remote.Location, uuid.New())
	mustSetRefID(t, &remote.Status, uuid.New())
	mustSetRefID(t, &remote.Role, uuid.New())

	diffs := compareDeviceFields(dev, remote, mapper)
	found := false
	for _, d := range diffs {
		if d.Field == "device_type" {
			found = true
			if d.LocalVal != "LocalType" {
				t.Errorf("localVal = %q, want 'LocalType'", d.LocalVal)
			}
		}
	}
	if !found {
		t.Error("expected device_type diff")
	}
}

func TestCompareDeviceFieldsStatusDiff(t *testing.T) {
	cache := NewLookupCache(nil)
	localStatusID := uuid.New()
	remoteStatusID := uuid.New()

	cache.statusesMu.Lock()
	cache.statuses["Planned"] = &CachedItem{ID: localStatusID, Name: "Planned", ContentTypes: []string{contentTypeDevice}}
	cache.statusesMu.Unlock()
	cache.locationsMu.Lock()
	cache.locations["DC"] = &CachedItem{ID: uuid.New(), Name: "DC"}
	cache.locationsMu.Unlock()
	cache.rolesMu.Lock()
	cache.roles["Server"] = &CachedItem{ID: uuid.New(), Name: "Server", ContentTypes: []string{contentTypeDevice}}
	cache.rolesMu.Unlock()

	mapper := NewDeviceMapper(cache, &MapperOpts{
		DefaultLocation: "DC",
		DefaultStatus:   "Planned",
		DefaultRole:     "Server",
	})

	dev := &devicetypes.CaniDeviceType{
		ObjectMeta: devicetypes.ObjectMeta{Status: "Planned"},
	}

	remote := &nautobotapi.Device{}
	mustSetRefID(t, &remote.DeviceType, uuid.New())
	mustSetRefID(t, &remote.Location, uuid.New())
	mustSetRefID(t, &remote.Status, remoteStatusID)
	mustSetRefID(t, &remote.Role, uuid.New())

	diffs := compareDeviceFields(dev, remote, mapper)
	found := false
	for _, d := range diffs {
		if d.Field == "status" {
			found = true
			if d.LocalVal != "Planned" {
				t.Errorf("localVal = %q, want 'Planned'", d.LocalVal)
			}
		}
	}
	if !found {
		t.Error("expected status diff")
	}
}

func TestCompareDeviceFieldsRoleDiff(t *testing.T) {
	cache := NewLookupCache(nil)
	localRoleID := uuid.New()

	cache.rolesMu.Lock()
	cache.roles["Compute"] = &CachedItem{ID: localRoleID, Name: "Compute", ContentTypes: []string{contentTypeDevice}}
	cache.rolesMu.Unlock()
	cache.locationsMu.Lock()
	cache.locations["DC"] = &CachedItem{ID: uuid.New(), Name: "DC"}
	cache.locationsMu.Unlock()
	cache.statusesMu.Lock()
	cache.statuses["Active"] = &CachedItem{ID: uuid.New(), Name: "Active", ContentTypes: []string{contentTypeDevice}}
	cache.statusesMu.Unlock()

	mapper := NewDeviceMapper(cache, &MapperOpts{
		DefaultLocation: "DC",
		DefaultStatus:   "Active",
		DefaultRole:     "Compute",
	})

	dev := &devicetypes.CaniDeviceType{}

	remote := &nautobotapi.Device{}
	mustSetRefID(t, &remote.DeviceType, uuid.New())
	mustSetRefID(t, &remote.Location, uuid.New())
	mustSetRefID(t, &remote.Status, uuid.New())
	mustSetRefID(t, &remote.Role, uuid.New()) // different from localRoleID

	diffs := compareDeviceFields(dev, remote, mapper)
	found := false
	for _, d := range diffs {
		if d.Field == "role" {
			found = true
			if d.LocalVal != "Compute" {
				t.Errorf("localVal = %q, want 'Compute'", d.LocalVal)
			}
		}
	}
	if !found {
		t.Error("expected role diff")
	}
}

func TestCompareDeviceFieldsLocationDiff(t *testing.T) {
	cache := NewLookupCache(nil)
	localLocID := uuid.New()

	cache.locationsMu.Lock()
	cache.locations["Room-Z"] = &CachedItem{ID: localLocID, Name: "Room-Z"}
	cache.locationsMu.Unlock()
	cache.statusesMu.Lock()
	cache.statuses["Active"] = &CachedItem{ID: uuid.New(), Name: "Active", ContentTypes: []string{contentTypeDevice}}
	cache.statusesMu.Unlock()
	cache.rolesMu.Lock()
	cache.roles["Server"] = &CachedItem{ID: uuid.New(), Name: "Server", ContentTypes: []string{contentTypeDevice}}
	cache.rolesMu.Unlock()

	mapper := NewDeviceMapper(cache, &MapperOpts{
		DefaultLocation: "Room-Z",
		DefaultStatus:   "Active",
		DefaultRole:     "Server",
	})

	dev := &devicetypes.CaniDeviceType{}

	remote := &nautobotapi.Device{}
	mustSetRefID(t, &remote.DeviceType, uuid.New())
	mustSetRefID(t, &remote.Location, uuid.New()) // different
	mustSetRefID(t, &remote.Status, uuid.New())
	mustSetRefID(t, &remote.Role, uuid.New())

	diffs := compareDeviceFields(dev, remote, mapper)
	found := false
	for _, d := range diffs {
		if d.Field == "location" {
			found = true
			if d.LocalVal != "Room-Z" {
				t.Errorf("localVal = %q, want 'Room-Z'", d.LocalVal)
			}
		}
	}
	if !found {
		t.Error("expected location diff")
	}
}

func TestCompareDeviceFieldsNoTypeDiffWhenMatching(t *testing.T) {
	cache := NewLookupCache(nil)
	sharedID := uuid.New()

	cache.deviceTypesMu.Lock()
	cache.deviceTypes["shared"] = &CachedItem{ID: sharedID, Name: "Shared"}
	cache.deviceTypesMu.Unlock()
	cache.locationsMu.Lock()
	cache.locations["DC"] = &CachedItem{ID: sharedID, Name: "DC"}
	cache.locationsMu.Unlock()
	cache.statusesMu.Lock()
	cache.statuses["Active"] = &CachedItem{ID: sharedID, Name: "Active", ContentTypes: []string{contentTypeDevice}}
	cache.statusesMu.Unlock()
	cache.rolesMu.Lock()
	cache.roles["Server"] = &CachedItem{ID: sharedID, Name: "Server", ContentTypes: []string{contentTypeDevice}}
	cache.rolesMu.Unlock()

	mapper := NewDeviceMapper(cache, &MapperOpts{
		DefaultLocation: "DC",
		DefaultStatus:   "Active",
		DefaultRole:     "Server",
	})

	dev := &devicetypes.CaniDeviceType{Slug: "shared"}

	remote := &nautobotapi.Device{}
	mustSetRefID(t, &remote.DeviceType, sharedID)
	mustSetRefID(t, &remote.Location, sharedID)
	mustSetRefID(t, &remote.Status, sharedID)
	mustSetRefID(t, &remote.Role, sharedID)

	diffs := compareDeviceFields(dev, remote, mapper)
	if len(diffs) != 0 {
		t.Errorf("expected no diffs when all IDs match, got %+v", diffs)
	}
}
