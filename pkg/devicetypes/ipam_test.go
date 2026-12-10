/*
 *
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

import (
	"net"
	"testing"

	"github.com/google/uuid"
)

func TestBroadcastInvalidIP(t *testing.T) {
	_, n6, err := net.ParseCIDR("2001:db8::/32")
	if err != nil {
		t.Fatalf("ParseCIDR: %v", err)
	}
	if got := broadcastIPv4(n6); got != "" {
		t.Errorf("broadcastIPv4(ipv6) = %q, want empty", got)
	}

	bad := &net.IPNet{IP: net.IP{1, 2, 3}, Mask: net.CIDRMask(24, 32)}
	if got := broadcastIPv6(bad); got != "" {
		t.Errorf("broadcastIPv6(malformed) = %q, want empty", got)
	}
}

// ---------- ParsePrefix ----------

func TestParsePrefixNil(t *testing.T) {
	if err := ParsePrefix(nil); err == nil {
		t.Error("ParsePrefix(nil) should return an error")
	}
}

func TestParsePrefixInvalidCIDR(t *testing.T) {
	p := &CaniPrefix{Prefix: "not-a-cidr"}
	if err := ParsePrefix(p); err == nil {
		t.Error("ParsePrefix with invalid CIDR should return an error")
	}
}

func TestParsePrefixIPv4(t *testing.T) {
	p := &CaniPrefix{Prefix: "10.0.0.0/24"}
	if err := ParsePrefix(p); err != nil {
		t.Fatalf("ParsePrefix() unexpected error: %v", err)
	}
	if p.IPVersion != 4 {
		t.Errorf("IPVersion = %d, want 4", p.IPVersion)
	}
	if p.PrefixLen != 24 {
		t.Errorf("PrefixLen = %d, want 24", p.PrefixLen)
	}
	if p.Network != "10.0.0.0" {
		t.Errorf("Network = %q, want %q", p.Network, "10.0.0.0")
	}
	if p.Broadcast != "10.0.0.255" {
		t.Errorf("Broadcast = %q, want %q", p.Broadcast, "10.0.0.255")
	}
}

func TestParsePrefixIPv6(t *testing.T) {
	p := &CaniPrefix{Prefix: "2001:db8::/64"}
	if err := ParsePrefix(p); err != nil {
		t.Fatalf("ParsePrefix() unexpected error: %v", err)
	}
	if p.IPVersion != 6 {
		t.Errorf("IPVersion = %d, want 6", p.IPVersion)
	}
	if p.PrefixLen != 64 {
		t.Errorf("PrefixLen = %d, want 64", p.PrefixLen)
	}
	if p.Broadcast != "2001:db8::ffff:ffff:ffff:ffff" {
		t.Errorf("Broadcast = %q, want %q", p.Broadcast, "2001:db8::ffff:ffff:ffff:ffff")
	}
}

// ---------- ParseIPAddress ----------

func TestParseIPAddressNil(t *testing.T) {
	if err := ParseIPAddress(nil); err == nil {
		t.Error("ParseIPAddress(nil) should return an error")
	}
}

func TestParseIPAddressCIDR(t *testing.T) {
	addr := &CaniIPAddress{Address: "10.0.0.5/24"}
	if err := ParseIPAddress(addr); err != nil {
		t.Fatalf("ParseIPAddress() unexpected error: %v", err)
	}
	if addr.Host != "10.0.0.5" {
		t.Errorf("Host = %q, want %q", addr.Host, "10.0.0.5")
	}
	if addr.MaskLength != 24 {
		t.Errorf("MaskLength = %d, want 24", addr.MaskLength)
	}
	if addr.IPVersion != 4 {
		t.Errorf("IPVersion = %d, want 4", addr.IPVersion)
	}
	if addr.Address != "10.0.0.5/24" {
		t.Errorf("Address = %q, want %q", addr.Address, "10.0.0.5/24")
	}
}

func TestParseIPAddressBareIPv4(t *testing.T) {
	addr := &CaniIPAddress{Address: "10.0.0.7"}
	if err := ParseIPAddress(addr); err != nil {
		t.Fatalf("ParseIPAddress() unexpected error: %v", err)
	}
	if addr.MaskLength != 32 {
		t.Errorf("MaskLength = %d, want 32", addr.MaskLength)
	}
	if addr.Address != "10.0.0.7/32" {
		t.Errorf("Address = %q, want %q", addr.Address, "10.0.0.7/32")
	}
}

func TestParseIPAddressBareIPv6(t *testing.T) {
	addr := &CaniIPAddress{Address: "2001:db8::1"}
	if err := ParseIPAddress(addr); err != nil {
		t.Fatalf("ParseIPAddress() unexpected error: %v", err)
	}
	if addr.MaskLength != 128 {
		t.Errorf("MaskLength = %d, want 128", addr.MaskLength)
	}
	if addr.IPVersion != 6 {
		t.Errorf("IPVersion = %d, want 6", addr.IPVersion)
	}
}

func TestParseIPAddressInvalid(t *testing.T) {
	cases := []struct {
		name string
		in   string
	}{
		{"invalid cidr", "bad/24"},
		{"invalid bare ip", "999.1.1.1"},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			addr := &CaniIPAddress{Address: tt.in}
			if err := ParseIPAddress(addr); err == nil {
				t.Errorf("ParseIPAddress(%q) should return an error", tt.in)
			}
		})
	}
}

// ---------- FindParentPrefix ----------

func TestFindParentPrefixMostSpecific(t *testing.T) {
	eightID := uuid.New()
	sixteenID := uuid.New()
	prefixes := map[uuid.UUID]*CaniPrefix{
		eightID:   {ID: eightID, Prefix: "10.0.0.0/8"},
		sixteenID: {ID: sixteenID, Prefix: "10.1.0.0/16"},
	}
	target := &CaniPrefix{ID: uuid.New(), Prefix: "10.1.2.0/24", PrefixLen: 24}

	got := FindParentPrefix(target, prefixes)
	if got != sixteenID {
		t.Errorf("FindParentPrefix() = %v, want %v (the /16)", got, sixteenID)
	}
}

func TestFindParentPrefixNoParent(t *testing.T) {
	otherID := uuid.New()
	prefixes := map[uuid.UUID]*CaniPrefix{
		otherID: {ID: otherID, Prefix: "192.168.0.0/16"},
	}
	target := &CaniPrefix{ID: uuid.New(), Prefix: "10.0.0.0/24", PrefixLen: 24}

	if got := FindParentPrefix(target, prefixes); got != uuid.Nil {
		t.Errorf("FindParentPrefix() = %v, want uuid.Nil", got)
	}
}

func TestFindParentPrefixGuards(t *testing.T) {
	if got := FindParentPrefix(nil, nil); got != uuid.Nil {
		t.Errorf("FindParentPrefix(nil) = %v, want uuid.Nil", got)
	}
	target := &CaniPrefix{ID: uuid.New(), Prefix: "garbage", PrefixLen: 24}
	if got := FindParentPrefix(target, map[uuid.UUID]*CaniPrefix{}); got != uuid.Nil {
		t.Errorf("FindParentPrefix(invalid) = %v, want uuid.Nil", got)
	}
}

func TestFindParentPrefixSkipsSelfAndEqualMask(t *testing.T) {
	targetID := uuid.New()
	peerID := uuid.New()
	prefixes := map[uuid.UUID]*CaniPrefix{
		targetID: {ID: targetID, Prefix: "10.1.2.0/24"},
		peerID:   {ID: peerID, Prefix: "10.1.2.0/24"},
	}
	target := &CaniPrefix{ID: targetID, Prefix: "10.1.2.0/24", PrefixLen: 24}

	if got := FindParentPrefix(target, prefixes); got != uuid.Nil {
		t.Errorf("FindParentPrefix() = %v, want uuid.Nil", got)
	}
}

// ---------- FindParentPrefixForIP ----------

func TestFindParentPrefixForIPMostSpecific(t *testing.T) {
	eightID := uuid.New()
	twentyFourID := uuid.New()
	prefixes := map[uuid.UUID]*CaniPrefix{
		eightID:      {ID: eightID, Prefix: "10.0.0.0/8"},
		twentyFourID: {ID: twentyFourID, Prefix: "10.1.2.0/24"},
	}
	addr := &CaniIPAddress{ID: uuid.New(), Host: "10.1.2.3"}

	if got := FindParentPrefixForIP(addr, prefixes); got != twentyFourID {
		t.Errorf("FindParentPrefixForIP() = %v, want %v (the /24)", got, twentyFourID)
	}
}

func TestFindParentPrefixForIPGuards(t *testing.T) {
	if got := FindParentPrefixForIP(nil, nil); got != uuid.Nil {
		t.Errorf("FindParentPrefixForIP(nil) = %v, want uuid.Nil", got)
	}
	bad := &CaniIPAddress{ID: uuid.New(), Host: "nope"}
	if got := FindParentPrefixForIP(bad, map[uuid.UUID]*CaniPrefix{}); got != uuid.Nil {
		t.Errorf("FindParentPrefixForIP(bad host) = %v, want uuid.Nil", got)
	}
	otherID := uuid.New()
	prefixes := map[uuid.UUID]*CaniPrefix{
		otherID: {ID: otherID, Prefix: "192.168.0.0/16"},
	}
	addr := &CaniIPAddress{ID: uuid.New(), Host: "10.0.0.1"}
	if got := FindParentPrefixForIP(addr, prefixes); got != uuid.Nil {
		t.Errorf("FindParentPrefixForIP(no match) = %v, want uuid.Nil", got)
	}
}

// ---------- GetID ----------

func TestIPAMGetID(t *testing.T) {
	pid := uuid.New()
	if got := (&CaniPrefix{ID: pid}).GetID(); got != pid {
		t.Errorf("CaniPrefix.GetID() = %v, want %v", got, pid)
	}
	var nilPrefix *CaniPrefix
	if got := nilPrefix.GetID(); got != uuid.Nil {
		t.Errorf("nil CaniPrefix.GetID() = %v, want uuid.Nil", got)
	}

	aid := uuid.New()
	if got := (&CaniIPAddress{ID: aid}).GetID(); got != aid {
		t.Errorf("CaniIPAddress.GetID() = %v, want %v", got, aid)
	}
	var nilAddr *CaniIPAddress
	if got := nilAddr.GetID(); got != uuid.Nil {
		t.Errorf("nil CaniIPAddress.GetID() = %v, want uuid.Nil", got)
	}

	vid := uuid.New()
	if got := (&CaniVLAN{ID: vid}).GetID(); got != vid {
		t.Errorf("CaniVLAN.GetID() = %v, want %v", got, vid)
	}
	var nilVLAN *CaniVLAN
	if got := nilVLAN.GetID(); got != uuid.Nil {
		t.Errorf("nil CaniVLAN.GetID() = %v, want uuid.Nil", got)
	}
}

func TestIPAMTypesImplementCaniType(t *testing.T) {
	tests := []struct {
		name   string
		object CaniType
		slug   string
	}{
		{name: "VLAN", object: &CaniVLAN{VID: 100, Name: "management", ObjectMeta: ObjectMeta{Status: "Active"}}, slug: "management"},
		{name: "prefix", object: &CaniPrefix{Prefix: "10.0.0.0/24", ObjectMeta: ObjectMeta{Status: "Active"}}, slug: "10.0.0.0/24"},
		{name: "IP address", object: &CaniIPAddress{Address: "10.0.0.1/24", ObjectMeta: ObjectMeta{Status: "Active"}}, slug: "10.0.0.1/24"},
		{name: "VRF", object: &CaniVRF{Name: "BLUE", ObjectMeta: ObjectMeta{Status: "Active"}}, slug: "BLUE"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := test.object.Validate(); err != nil {
				t.Fatalf("Validate() error = %v", err)
			}
			if got := test.object.GetSlug(); got != test.slug {
				t.Errorf("GetSlug() = %q, want %q", got, test.slug)
			}
			if got := test.object.GetStatus(); got != "Active" {
				t.Errorf("GetStatus() = %q, want Active", got)
			}
		})
	}
}

func TestIPAMTypesRejectInvalidValues(t *testing.T) {
	tests := []CaniType{
		&CaniVLAN{VID: 0, Name: "invalid"},
		&CaniPrefix{Prefix: "not-a-prefix"},
		&CaniIPAddress{Address: "not-an-address"},
		&CaniVRF{},
	}
	for _, object := range tests {
		if err := object.Validate(); err == nil {
			t.Errorf("%T.Validate() error = nil, want validation failure", object)
		}
	}
}

// ---------- AddVLAN ----------

func TestAddVLAN(t *testing.T) {
	inv := NewInventory()
	id := uuid.New()
	vlan := &CaniVLAN{ID: id, VID: 100, Name: "vlan100"}

	if err := inv.AddVLAN(vlan); err != nil {
		t.Fatalf("AddVLAN() unexpected error: %v", err)
	}
	if _, ok := inv.VLANs[id]; !ok {
		t.Error("expected VLAN to be present after AddVLAN")
	}
	if err := inv.AddVLAN(nil); err == nil {
		t.Error("AddVLAN(nil) should return an error")
	}
	if err := inv.AddVLAN(&CaniVLAN{ID: id, VID: 200, Name: "dup"}); err == nil {
		t.Error("AddVLAN(duplicate ID) should return an error")
	}
}

// ---------- AddPrefix ----------

func TestAddPrefixComputesParent(t *testing.T) {
	inv := NewInventory()
	parentID := uuid.New()
	parent := &CaniPrefix{ID: parentID, Prefix: "10.1.0.0/16"}
	if err := inv.AddPrefix(parent); err != nil {
		t.Fatalf("AddPrefix(parent) error: %v", err)
	}

	childID := uuid.New()
	child := &CaniPrefix{ID: childID, Prefix: "10.1.2.0/24"}
	if err := inv.AddPrefix(child); err != nil {
		t.Fatalf("AddPrefix(child) error: %v", err)
	}
	if child.Parent != parentID {
		t.Errorf("child.Parent = %v, want %v", child.Parent, parentID)
	}
}

func TestAddPrefixErrors(t *testing.T) {
	inv := NewInventory()
	if err := inv.AddPrefix(nil); err == nil {
		t.Error("AddPrefix(nil) should return an error")
	}
	id := uuid.New()
	inv.Prefixes[id] = &CaniPrefix{ID: id, Prefix: "10.0.0.0/24"}
	if err := inv.AddPrefix(&CaniPrefix{ID: id, Prefix: "10.0.0.0/24"}); err == nil {
		t.Error("AddPrefix(duplicate) should return an error")
	}
	if err := inv.AddPrefix(&CaniPrefix{ID: uuid.New(), Prefix: "not-cidr"}); err == nil {
		t.Error("AddPrefix(invalid CIDR) should return an error")
	}
}

// ---------- AddIPAddress ----------

func TestAddIPAddressComputesParent(t *testing.T) {
	inv := NewInventory()
	prefixID := uuid.New()
	if err := inv.AddPrefix(&CaniPrefix{ID: prefixID, Prefix: "10.1.2.0/24"}); err != nil {
		t.Fatalf("AddPrefix() error: %v", err)
	}

	addrID := uuid.New()
	addr := &CaniIPAddress{ID: addrID, Address: "10.1.2.3/24"}
	if err := inv.AddIPAddress(addr); err != nil {
		t.Fatalf("AddIPAddress() error: %v", err)
	}
	if addr.Parent != prefixID {
		t.Errorf("addr.Parent = %v, want %v", addr.Parent, prefixID)
	}
}

func TestAddIPAddressErrors(t *testing.T) {
	inv := NewInventory()
	if err := inv.AddIPAddress(nil); err == nil {
		t.Error("AddIPAddress(nil) should return an error")
	}
	id := uuid.New()
	inv.IPAddresses[id] = &CaniIPAddress{ID: id, Host: "10.0.0.1"}
	if err := inv.AddIPAddress(&CaniIPAddress{ID: id, Address: "10.0.0.1/24"}); err == nil {
		t.Error("AddIPAddress(duplicate) should return an error")
	}
	if err := inv.AddIPAddress(&CaniIPAddress{ID: uuid.New(), Address: "bad/24"}); err == nil {
		t.Error("AddIPAddress(invalid) should return an error")
	}
}

// ---------- AddVRF with Devices ----------

func TestAddVRFWithDevices(t *testing.T) {
	inv := NewInventory()
	devID := uuid.New()
	inv.Devices[devID] = &CaniDeviceType{ID: devID, Name: "sw-01"}

	vrf := &CaniVRF{
		ID:      uuid.New(),
		Name:    "keepalive",
		Devices: []uuid.UUID{devID},
	}

	if err := inv.AddVRF(vrf); err != nil {
		t.Fatalf("AddVRF() unexpected error: %v", err)
	}
	stored := inv.VRFs[vrf.ID]
	if len(stored.Devices) != 1 || stored.Devices[0] != devID {
		t.Errorf("VRF devices = %v, want [%s]", stored.Devices, devID)
	}
}

func TestAddVRFRejectsUnknownDevice(t *testing.T) {
	inv := NewInventory()
	vrf := &CaniVRF{
		ID:      uuid.New(),
		Name:    "bad-ref",
		Devices: []uuid.UUID{uuid.New()},
	}
	if err := inv.AddVRF(vrf); err == nil {
		t.Error("AddVRF() with non-existent device should return an error")
	}
	if _, exists := inv.VRFs[vrf.ID]; exists {
		t.Error("VRF should not be stored when device validation fails")
	}
}
