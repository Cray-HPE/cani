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

// labelledResult returns a transform result that registers the role
// ComputeNode for devices and holds one device, one rack and one VLAN with
// the given roles and statuses.
func labelledResult(device, rack, vlan ObjectMeta) *TransformResult {
	deviceID, rackID, vlanID := uuid.New(), uuid.New(), uuid.New()
	return &TransformResult{
		Metadata: &InventoryMetadata{Roles: []MetadataEntry{{Name: "ComputeNode", ContentTypes: []string{ContentTypeDevice}}}},
		Devices:  map[uuid.UUID]*CaniDeviceType{deviceID: {ID: deviceID, Name: "demo-n81", ObjectMeta: device}},
		Racks:    map[uuid.UUID]*CaniRackType{rackID: {ID: rackID, Name: "demo-r82", ObjectMeta: rack}},
		VLANs:    map[uuid.UUID]*CaniVLAN{vlanID: {ID: vlanID, Name: "demo-mgmt", VID: 10, ObjectMeta: vlan}},
	}
}

func TestMergeTransformResult_RefusesLabelsTheCatalogRulesOut(t *testing.T) {
	// Arrange.
	inv := NewInventory()
	result := labelledResult(
		ObjectMeta{Role: "ComptueNode", Status: "Actve"},
		ObjectMeta{Role: "Storge", Status: "Avtive"},
		ObjectMeta{Role: "Mgmtt", Status: "Actve"},
	)
	want := []string{
		`device "demo-n81": role "ComptueNode" is not registered for dcim.device (did you mean ComputeNode?)`,
		`device "demo-n81": status "Actve" is not a builtin status or a registered dcim.device status (did you mean Active?)`,
		`rack "demo-r82": status "Avtive" is not a builtin status or a registered dcim.rack status (did you mean Active?)`,
		`VLAN "demo-mgmt": status "Actve" is not a builtin status or a registered ipam.vlan status (did you mean Active?)`,
	}

	// Act.
	_, err := inv.MergeTransformResult(result)

	// Assert.
	if err == nil {
		t.Fatal("MergeTransformResult() succeeded, want the misspelt roles and statuses refused")
	}
	for _, refusal := range want {
		if !strings.Contains(err.Error(), refusal) {
			t.Errorf("error lacks %q:\n%v", refusal, err)
		}
	}
	if strings.Contains(err.Error(), "Storge") || strings.Contains(err.Error(), "Mgmtt") {
		t.Errorf("error refuses a role no catalog rules out:\n%v", err)
	}
	if len(inv.Devices)+len(inv.Racks)+len(inv.VLANs) != 0 {
		t.Errorf("a refused merge left %d devices, %d racks and %d VLANs", len(inv.Devices), len(inv.Racks), len(inv.VLANs))
	}
}

func TestMergeTransformResult_AcceptsNewLabelsWithANotice(t *testing.T) {
	// Arrange.
	inv := NewInventory()
	result := labelledResult(
		ObjectMeta{Role: "ComputeNode", Status: "Burn-in"},
		ObjectMeta{Role: "Storge", Status: "Active"},
		ObjectMeta{Role: "Mgmtt", Status: "Active"},
	)
	want := []string{
		`new role "Mgmtt" for ipam.vlan`,
		`new role "Storge" for dcim.rack`,
		`new status "Burn-in" for dcim.device`,
	}

	// Act.
	summary, err := inv.MergeTransformResult(result)

	// Assert.
	if err != nil {
		t.Fatalf("MergeTransformResult() error = %v, want nil", err)
	}
	if !slices.Equal(summary.Notices, want) {
		t.Errorf("Notices = %q, want %q", summary.Notices, want)
	}
	if len(inv.Devices) != 1 || len(inv.Racks) != 1 || len(inv.VLANs) != 1 {
		t.Errorf("merged %d devices, %d racks and %d VLANs, want one of each", len(inv.Devices), len(inv.Racks), len(inv.VLANs))
	}
}

func TestMergeTransformResult_JudgesOnlyTheLabelsItBrings(t *testing.T) {
	// Arrange.
	inv := NewInventory()
	stored := uuid.New()
	inv.Devices[stored] = &CaniDeviceType{ID: stored, Name: "node01", ObjectMeta: ObjectMeta{Status: "Actve"}}
	devices := map[uuid.UUID]*CaniDeviceType{stored: {ID: stored, Name: "node01", Serial: "SN-1", ObjectMeta: ObjectMeta{Status: "Actve"}}}
	for name, status := range map[string]string{"node02": "Actve", "node03": "Plannd", "node04": "Plannd"} {
		id := uuid.New()
		devices[id] = &CaniDeviceType{ID: id, Name: name, ObjectMeta: ObjectMeta{Status: status}}
	}

	// Act.
	_, err := inv.MergeTransformResult(&TransformResult{Devices: devices})

	// Assert.
	want := `device "node03" and 1 more: status "Plannd" is not a builtin status or a registered dcim.device status (did you mean Planned?)`
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("MergeTransformResult() error = %v, want it to contain %q", err, want)
	}
	if strings.Contains(err.Error(), "Actve") || strings.Count(err.Error(), "Plannd") != 1 {
		t.Errorf("error should name Plannd once and Actve never:\n%v", err)
	}
}
