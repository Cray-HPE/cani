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

// TestMergeTransformResult_RefusesLabelsTheCatalogRulesOut verifies a merge
// is refused, whole, when it brings a role the catalog rules out or a
// status that is one edit from a known one, on any kind of object.
//
// Why it matters: this is the check every provider's import passes through.
// Without it a misspelt role or status was stored, at most warned about for
// hardware and not at all for a VLAN, and then created in Nautobot.
// Inputs: a result whose catalog registers ComputeNode for devices; a device
// with role ComptueNode and status Actve, a rack with role Storge and status
// Avtive, and a VLAN with role Mgmtt and status Actve.
// Outputs: an error naming each of the four mistakes with its suggestion,
// and an inventory left empty. The rack's and the VLAN's roles are not
// among them: nothing registers a role for racks or VLANs.
// Data choice: the same misspelt status on a device and a VLAN shows the
// IPAM kinds are checked like hardware.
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

// TestMergeTransformResult_AcceptsNewLabelsWithANotice verifies a role or a
// status that is new to the inventory, and that no catalog rules out, is
// merged and named in the summary's notices.
//
// Why it matters: the catalog is optional. A sheet must be able to use a
// status that exists only in Nautobot, or a role nothing registers, and the
// operator must still see each such name once, because a misspelt one
// looks the same.
// Inputs: the result of the refusal test with its mistakes corrected: the
// device has the registered role and the status Burn-in, the rack the role
// Storge, the VLAN the role Mgmtt.
// Outputs: no error, the three objects merged, and three notices, sorted.
// Data choice: Burn-in is far from every builtin status, so it is new and
// not a typing mistake.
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

// TestMergeTransformResult_JudgesOnlyTheLabelsItBrings verifies a merge
// leaves a role or status an object already carried alone, says nothing of
// one the inventory already uses, and reports one mistake many objects
// share once.
//
// Why it matters: an inventory stored before the check existed may carry a
// misspelt status. Refusing every later import because of it would lock the
// operator out, and a notice repeated on every import would be ignored.
// Inputs: an inventory with node01, status Actve; a result that restates
// node01 with a serial, adds node02 with the status Actve as well, and adds
// node03 and node04, both with the status Plannd.
// Outputs: an error with one line for Plannd that names node03 and counts
// one more, and nothing about Actve.
// Data choice: Actve is refused for a new object in an empty inventory, so
// only its being in use already lets node02 carry it.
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
