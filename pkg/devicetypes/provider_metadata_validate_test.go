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
package devicetypes

import (
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestRebuildDerivedStateReportsProviderMetadataOutsideABucket(t *testing.T) {
	// Arrange.
	inv := NewInventory()
	rackID, vlanID, deviceID, moduleID := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	inv.Racks[rackID] = &CaniRackType{ID: rackID, Name: "rack-9000", ObjectMeta: ObjectMeta{
		ProviderMetadata: map[string]any{"hpcm": map[string]any{"rack_number": 9000}, "rack_number": "value-9000"},
	}}
	inv.VLANs[vlanID] = &CaniVLAN{ID: vlanID, VID: 100, Name: "storage", ObjectMeta: ObjectMeta{
		ProviderMetadata: map[string]any{"note": "value-note"},
	}}
	inv.Devices[deviceID] = &CaniDeviceType{ID: deviceID, Name: "leaf-1",
		ObjectMeta: ObjectMeta{ProviderMetadata: map[string]any{"csm": map[string]any{"xname": "x3000c0w1"}}},
		Interfaces: []InterfaceSpec{{Name: "1/1/1", ProviderMetadata: map[string]any{"speed": "value-speed"}}},
	}
	inv.Modules[moduleID] = &CaniModuleType{ID: moduleID, Name: "nic-1", ObjectMeta: ObjectMeta{
		ProviderMetadata: map[string]any{"hpcm": map[string]any{"geoloc": "x9000c1s0b0n0"}, "redfish": map[string]any{}},
	}}

	// Act.
	result := inv.RebuildDerivedState()

	// Assert.
	var reported []string
	for _, line := range result.Unresolved {
		if strings.Contains(line, "provider metadata") {
			reported = append(reported, line)
		}
	}
	slices.Sort(reported)
	const remedy = ` is outside every provider's bucket, so nothing reads it; move it into a bucket or into customFields`
	want := []string{
		`VLAN "storage" (` + vlanID.String() + `): provider metadata "note"` + remedy,
		`interface "1/1/1" of device "leaf-1": provider metadata "speed"` + remedy,
		`rack "rack-9000" (` + rackID.String() + `): provider metadata "rack_number"` + remedy,
	}
	if !slices.Equal(reported, want) {
		t.Errorf("reported = %q\nwant %q", reported, want)
	}
	if strings.Contains(strings.Join(reported, "\n"), "value-") {
		t.Errorf("a report line prints a value: %q", reported)
	}
	if err := result.Err(); err != nil {
		t.Errorf("Err() = %v, want the inventory still usable", err)
	}
}

// withRegisteredBuckets makes only the given provider slugs known for the
// rest of the test, restoring whatever was registered before.
func withRegisteredBuckets(t *testing.T, slugs ...string) {
	t.Helper()
	bucketsMu.Lock()
	saved := knownBuckets
	knownBuckets = make(map[string]bool, len(slugs))
	for _, slug := range slugs {
		knownBuckets[slug] = true
	}
	bucketsMu.Unlock()
	t.Cleanup(func() {
		bucketsMu.Lock()
		knownBuckets = saved
		bucketsMu.Unlock()
	})
}

func TestValidateProviderMetadataReportsBucketsNoProviderOwns(t *testing.T) {
	// Arrange.
	withRegisteredBuckets(t, "csm")
	inv := NewInventory()
	deviceID, rackID := uuid.New(), uuid.New()
	inv.Devices[deviceID] = &CaniDeviceType{ID: deviceID, Name: "n1", ObjectMeta: ObjectMeta{
		ProviderMetadata: map[string]any{"acme": map[string]any{"tag": 1}, "csm": map[string]any{"xname": "x3000c0s1b0n0"}},
	}}
	inv.Racks[rackID] = &CaniRackType{ID: rackID, Name: "x3000", ObjectMeta: ObjectMeta{
		ProviderMetadata: map[string]any{"acme": map[string]any{"tag": 2}},
	}}

	// Act.
	result := inv.validateProviderMetadata()

	// Assert.
	if len(result.Unresolved) != 1 {
		t.Fatalf("Unresolved = %q, want one line", result.Unresolved)
	}
	for _, want := range []string{`bucket "acme" is held by 2 object(s)`, `e.g. device "n1" (` + deviceID.String() + `)`, `no provider "acme" is built in`} {
		if !strings.Contains(result.Unresolved[0], want) {
			t.Errorf("Unresolved[0] = %q, want it to contain %q", result.Unresolved[0], want)
		}
	}
}

func TestValidateProviderMetadataSkipsBucketsWhenNoProviderIsRegistered(t *testing.T) {
	// Arrange.
	withRegisteredBuckets(t)
	inv := NewInventory()
	deviceID := uuid.New()
	inv.Devices[deviceID] = &CaniDeviceType{ID: deviceID, Name: "n1", ObjectMeta: ObjectMeta{
		ProviderMetadata: map[string]any{"acme": map[string]any{"tag": 1}},
	}}

	// Act.
	result := inv.validateProviderMetadata()

	// Assert.
	if len(result.Unresolved) != 0 {
		t.Errorf("Unresolved = %q, want none", result.Unresolved)
	}
}
