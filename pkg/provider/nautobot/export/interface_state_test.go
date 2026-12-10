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
	"encoding/json"
	"testing"

	nautobotapi "github.com/Cray-HPE/cani/pkg/nautobot"
	"github.com/google/uuid"
)

func TestInterfaceCurrentSkipsMatchingInterface(t *testing.T) {
	statusID := uuid.New()
	cache := NewLookupCache(nil)
	cache.statuses["Active"] = &CachedItem{ID: statusID, Name: "Active", ContentTypes: []string{contentTypeInterface}}
	e := &Exporter{Cache: cache}
	existing := &CachedItem{ID: uuid.New(), Name: "eth0", Iface: &interfaceState{
		Type: "1000base-t", Mac: "AA:BB:CC:DD:EE:FF", Description: "uplink", StatusID: statusID,
	}}
	matching := interfaceSpec{Name: "eth0", Type: "1000base-t", Mac: "aa:bb:cc:dd:ee:ff", Description: "uplink"}

	if !e.interfaceCurrent(existing, matching) {
		t.Fatal("an interface that already matches must be current")
	}
	retyped := matching
	retyped.Type = "10gbase-x-sfpp"
	if e.interfaceCurrent(existing, retyped) {
		t.Fatal("a differing type must not be current")
	}
	redescribed := matching
	redescribed.Description = ""
	if e.interfaceCurrent(existing, redescribed) {
		t.Fatal("an emptied description is written unconditionally, so it must not be current")
	}
	if e.interfaceCurrent(&CachedItem{ID: uuid.New(), Name: "eth0"}, matching) {
		t.Fatal("unknown remote state must not be current")
	}
}

func TestRemoteInterfaceStateReadsGeneratedShape(t *testing.T) {
	statusID, tagA, tagB := uuid.New(), uuid.New(), uuid.New()
	first, second := tagA.String(), tagB.String()
	if second < first {
		first, second = second, first
	}
	var iface nautobotapi.Interface
	body := `{"name":"eth0","type":{"value":"1000base-t","label":"1000BASE-T"},"mgmt_only":true,` +
		`"status":{"id":"` + statusID.String() + `"},"tags":[{"id":"` + tagB.String() + `"},{"id":"` + tagA.String() + `"}]}`
	if err := json.Unmarshal([]byte(body), &iface); err != nil {
		t.Fatal(err)
	}

	state := remoteInterfaceState(iface)

	if state.Type != "1000base-t" || !state.MgmtOnly || state.StatusID != statusID {
		t.Fatalf("state = %+v", *state)
	}
	if state.Tags != first+","+second {
		t.Fatalf("tags = %q, want %q", state.Tags, first+","+second)
	}
	if got := remoteInterfaceState(nautobotapi.Interface{Name: "eth1"}); got.Tags != "" {
		t.Fatalf("an interface without tags must yield no tag key, got %q", got.Tags)
	}
}

func TestInterfaceCurrentPreservesMACAndClearsRole(t *testing.T) {
	statusID, roleID := uuid.New(), uuid.New()
	cache := NewLookupCache(nil)
	cache.statuses["Active"] = &CachedItem{ID: statusID, Name: "Active", ContentTypes: []string{contentTypeInterface}}
	cache.roles["management"] = &CachedItem{ID: roleID, Name: "management", ContentTypes: []string{contentTypeInterface}}
	exporter := &Exporter{Cache: cache}
	var remote nautobotapi.Interface
	body := `{"name":"eth0","type":{"value":"1000base-t"},"mac_address":"aa:bb:cc:dd:ee:ff",` +
		`"status":{"id":"` + statusID.String() + `"},"role":{"id":"` + roleID.String() + `"}}`
	if err := json.Unmarshal([]byte(body), &remote); err != nil {
		t.Fatal(err)
	}
	existing := &CachedItem{ID: uuid.New(), Iface: remoteInterfaceState(remote)}
	spec := interfaceSpec{Name: "eth0", Type: "1000base-t", Role: "management"}

	current := exporter.interfaceCurrent(existing, spec)
	spec.Role = ""
	cleared := exporter.interfaceCurrent(existing, spec)

	if !current {
		t.Fatal("matching role and unspecified local MAC must preserve the remote state")
	}
	if cleared {
		t.Fatal("clearing a remote role must require an update")
	}
}
