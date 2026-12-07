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

// TestOneEditApart verifies which pairs of names count as one typing
// mistake apart: one character added, dropped or replaced, or two
// neighbours exchanged, whatever the case, and never for a short name.
//
// Why it matters: a status one edit from a known one is refused as a typing
// mistake. Too loose a rule refuses real statuses; too tight a rule lets
// "Actve" through to Nautobot, where the export creates it.
// Inputs: pairs of names. Outputs: whether each pair is one edit apart.
// Data choice: one pair for each kind of edit, the pairs that must not
// match (equal names, two edits, the builtin pair Staged and Staging), and
// "Done" beside the builtin "Down", which a four-letter rule would refuse.
func TestOneEditApart(t *testing.T) {
	// Arrange.
	tests := []struct {
		a, b string
		want bool
	}{
		{"Actve", "Active", true},            // dropped
		{"Acttive", "Active", true},          // added
		{"Avtive", "Active", true},           // replaced
		{"Acitve", "Active", true},           // neighbours exchanged
		{"ComptueNode", "ComputeNode", true}, // neighbours exchanged
		{"actve", "ACTIVE", true},            // case is not an edit
		{"Active", "Active", false},
		{"active", "Active", false},
		{"Atcvie", "Active", false}, // two edits
		{"Staged", "Staging", false},
		{"Burn-in", "Active", false},
		{"Done", "Down", false}, // too short to judge
	}
	for _, tt := range tests {
		// Act.
		got, mirrored := oneEditApart(tt.a, tt.b), oneEditApart(tt.b, tt.a)

		// Assert.
		if got != tt.want || mirrored != tt.want {
			t.Errorf("oneEditApart(%q, %q) = %t (%t the other way round), want %t", tt.a, tt.b, got, mirrored, tt.want)
		}
	}
}

// labelInventory returns an inventory whose catalog registers the role
// ComputeNode for devices and the status Burn-in for racks, and that holds
// one device with the role ComputeNode and the status Quarantined.
func labelInventory() *Inventory {
	inv := NewInventory()
	inv.Metadata = &InventoryMetadata{
		Roles:    []MetadataEntry{{Name: "ComputeNode", ContentTypes: []string{ContentTypeDevice}}},
		Statuses: []MetadataEntry{{Name: "Burn-in", ContentTypes: []string{ContentTypeRack}}},
	}
	id := uuid.New()
	inv.Devices[id] = &CaniDeviceType{ID: id, Name: "node01", ObjectMeta: ObjectMeta{Role: "ComputeNode", Status: "Quarantined"}}
	return inv
}

// TestCheckLabels verifies how a role and a status are judged against what
// the inventory knows: known values pass, a value the catalog rules out and
// a status one edit from a known one are refused, and a value that is
// merely new is accepted with a notice.
//
// Why it matters: a misspelt role or status used to be stored as written,
// warned about at most, and then created in Nautobot by the export. The
// catalog is optional, so a sheet without one must still import its own
// statuses, and must still be told when one looks like a typing mistake.
// Inputs: the catalog and device of labelInventory, and a role or a status
// for an object of a content type.
// Outputs: nothing for a known value; the refusal, with a suggestion where
// there is one; or the notice.
// Data choice: devices have a role catalog and racks a status catalog, so
// each rule is seen with and without one.
func TestCheckLabels(t *testing.T) {
	// Arrange.
	tests := []struct {
		name                string
		contentType         string
		role, status        string
		wantError, wantNote string
	}{
		{name: "builtin status", contentType: ContentTypeDevice, status: "Active"},
		{name: "builtin status in another case", contentType: ContentTypeDevice, status: "planned"},
		{name: "registered status", contentType: ContentTypeRack, status: "Burn-in"},
		{name: "status already in use", contentType: ContentTypeDevice, status: "Quarantined"},
		{name: "registered role", contentType: ContentTypeDevice, role: "ComputeNode"},
		{name: "well-known interface role", contentType: ContentTypeInterface, role: "ManagementInterface"},
		{name: "nothing given", contentType: ContentTypeDevice},
		{name: "role the catalog rules out", contentType: ContentTypeDevice, role: "ComptueNode",
			wantError: `role "ComptueNode" is not registered for dcim.device (did you mean ComputeNode?)`},
		{name: "role the catalog rules out, unlike any", contentType: ContentTypeDevice, role: "Storage",
			wantError: `role "Storage" is not registered for dcim.device`},
		{name: "status the catalog rules out", contentType: ContentTypeRack, status: "Soak",
			wantError: `status "Soak" is not a builtin status or a registered dcim.rack status`},
		{name: "status one edit from a builtin", contentType: ContentTypeDevice, status: "Actve",
			wantError: `status "Actve" is not a builtin status or a registered dcim.device status (did you mean Active?)`},
		{name: "status one edit from one in use", contentType: ContentTypeDevice, status: "Quarantine",
			wantError: `status "Quarantine" is not a builtin status or a registered dcim.device status (did you mean Quarantined?)`},
		{name: "new status where there is no catalog", contentType: ContentTypeDevice, status: "Burn-in",
			wantNote: `new status "Burn-in" for dcim.device`},
		{name: "new role where there is no catalog", contentType: ContentTypeRack, role: "Storge",
			wantNote: `new role "Storge" for dcim.rack`},
		{name: "bare content type", contentType: "rack", role: "Storge",
			wantNote: `new role "Storge" for dcim.rack`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act.
			notices, err := labelInventory().CheckLabels(tt.contentType, tt.role, tt.status)

			// Assert.
			gotError := ""
			if err != nil {
				gotError = err.Error()
			}
			if gotError != tt.wantError || strings.Join(notices, "; ") != tt.wantNote {
				t.Errorf("CheckLabels() = %q, error %q; want %q, error %q", notices, gotError, tt.wantNote, tt.wantError)
			}
		})
	}
}

// TestLabelledObjects verifies every kind of object that carries a role and
// a status is listed with its content type, in a fixed order.
//
// Why it matters: the merge check and the audit both walk this list, so a
// kind missing from it is never checked. The IPAM kinds were not checked at
// all before.
// Inputs: one object of each of the ten kinds, each with a status.
// Outputs: ten entries, sorted by kind, each with its content type.
// Data choice: one of each kind is the smallest inventory that shows none
// is left out.
func TestLabelledObjects(t *testing.T) {
	// Arrange.
	inv := NewInventory()
	meta := ObjectMeta{Status: "Active", Role: "r"}
	id := uuid.New()
	inv.Locations[id] = &CaniLocationType{ID: id, Name: "dc1", ObjectMeta: meta}
	inv.Racks[id] = &CaniRackType{ID: id, Name: "r01", ObjectMeta: meta}
	inv.Devices[id] = &CaniDeviceType{ID: id, Name: "node01", ObjectMeta: meta}
	inv.Modules[id] = &CaniModuleType{ID: id, Name: "nic01", ObjectMeta: meta}
	inv.Cables[id] = &CaniCableType{ID: id, Label: "CAB-1", ObjectMeta: meta}
	inv.Interfaces[id] = &CaniInterface{ID: id, Name: "eth0", ObjectMeta: meta}
	inv.VRFs[id] = &CaniVRF{ID: id, Name: "mgmt", ObjectMeta: meta}
	inv.VLANs[id] = &CaniVLAN{ID: id, Name: "vlan10", ObjectMeta: meta}
	inv.Prefixes[id] = &CaniPrefix{ID: id, Prefix: "10.0.0.0/24", ObjectMeta: meta}
	inv.IPAddresses[id] = &CaniIPAddress{ID: id, Address: "10.0.0.1/24", ObjectMeta: meta}
	want := []string{
		"IP address 10.0.0.1/24 ipam.ipaddress", "VLAN vlan10 ipam.vlan", "VRF mgmt ipam.vrf",
		"cable CAB-1 dcim.cable", "device node01 dcim.device", "interface eth0 dcim.interface",
		"location dc1 dcim.location", "module nic01 dcim.module", "prefix 10.0.0.0/24 ipam.prefix", "rack r01 dcim.rack",
	}

	// Act.
	var got []string
	for _, object := range inv.LabelledObjects() {
		got = append(got, object.Kind+" "+object.Name+" "+object.ContentType)
		if object.Role != "r" || object.Status != "Active" || object.ID != id {
			t.Errorf("%s %s carries role %q, status %q and ID %s; want r, Active and %s",
				object.Kind, object.Name, object.Role, object.Status, object.ID, id)
		}
	}

	// Assert.
	if !slices.Equal(got, want) {
		t.Errorf("LabelledObjects() = %q, want %q", got, want)
	}
}
