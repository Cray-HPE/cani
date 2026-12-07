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
package vlanref

import (
	"slices"
	"testing"

	"github.com/Cray-HPE/cani/pkg/devicetypes"
	"github.com/google/uuid"
)

// site is an inventory of two sites: DC01 with level L1 and row ROW1 under
// it, and DC02. It has the VLANs given, each at the location named, or at
// none for "".
type site struct {
	inv       *devicetypes.Inventory
	locations map[string]uuid.UUID
}

func newSite(t *testing.T) *site {
	t.Helper()
	s := &site{inv: devicetypes.NewInventory(), locations: map[string]uuid.UUID{"": uuid.Nil}}
	for _, loc := range [][2]string{{"DC01", ""}, {"L1", "DC01"}, {"ROW1", "L1"}, {"DC02", ""}} {
		id := uuid.New()
		s.inv.Locations[id] = &devicetypes.CaniLocationType{ID: id, Name: loc[0], Parent: s.locations[loc[1]]}
		s.locations[loc[0]] = id
	}
	return s
}

// every is the choice of VLANs that leaves none out.
func every(*devicetypes.CaniVLAN) bool { return true }

// vlan adds a VLAN and returns it.
func (s *site) vlan(name string, vid int, location string) *devicetypes.CaniVLAN {
	v := &devicetypes.CaniVLAN{ID: uuid.New(), Name: name, VID: vid, Location: s.locations[location]}
	s.inv.VLANs[v.ID] = v
	return v
}

// TestIndex_MatchingReadsANumberAsAnIDAndAnythingElseAsAName verifies
// which VLANs the last part of a reference names: those with the ID when
// it is a number some VLAN has, those with the name otherwise, and none
// when nothing has either.
//
// Why it matters: the export writes a VLAN by its ID or its name and the
// import reads what it wrote. Both ask this index, so that a name that
// happens to be a number is read the same way on the way out and on the
// way in.
// Inputs: VLANs mgmt (10) at two sites, data (20), and one named "30" with
// the ID 99. Outputs: "10" and "mgmt" are both mgmt VLANs, "20" and "data"
// the one data VLAN, "30" the VLAN of that name, "99" the same VLAN by its
// ID, and "nope" and "40" nothing; an index told that one mgmt VLAN has
// no row finds the other alone.
// Data choice: the VLAN named "30" is the case where a number is a name,
// because no VLAN has that ID. Two VLANs share a name and an ID, as the
// same VLAN at two sites does.
func TestIndex_MatchingReadsANumberAsAnIDAndAnythingElseAsAName(t *testing.T) {
	s := newSite(t)
	a, b := s.vlan("mgmt", 10, "DC01"), s.vlan("mgmt", 10, "DC02")
	data, odd := s.vlan("data", 20, ""), s.vlan("30", 99, "")
	x := NewIndex(s.inv, every)

	same := func(got []*devicetypes.CaniVLAN, want ...*devicetypes.CaniVLAN) bool {
		return len(got) == len(want) && !slices.ContainsFunc(want, func(v *devicetypes.CaniVLAN) bool { return !slices.Contains(got, v) })
	}
	for ref, want := range map[string][]*devicetypes.CaniVLAN{
		"10": {a, b}, "mgmt": {a, b}, "20": {data}, "data": {data}, "30": {odd}, "99": {odd}, "nope": nil, "40": nil,
	} {
		if got := x.Matching(ref); !same(got, want...) {
			t.Errorf("Matching(%q) = %d VLAN(s), want %d", ref, len(got), len(want))
		}
	}
	if got := x.Named("mgmt"); !same(got, a, b) {
		t.Errorf("Named(mgmt) = %d VLAN(s), want the two", len(got))
	}
	if first, again := x.Matching("mgmt"), NewIndex(s.inv, every).Matching("mgmt"); !slices.Equal(first, again) {
		t.Error("two indexes of one inventory list the VLANs of a name in different orders")
	}
	if got := NewIndex(s.inv, func(v *devicetypes.CaniVLAN) bool { return v != b }).Matching("mgmt"); !same(got, a) {
		t.Errorf("with one mgmt VLAN that has no row, Matching(mgmt) = %d VLAN(s), want the other alone", len(got))
	}
}

// TestIndex_NearestIsTheVLANOfTheRowsOwnPlace verifies which of several
// VLANs a reference means from a row at a location: the only one there is;
// else the one at that location, or at the nearest location it is in that
// has any, where a VLAN with no location is above every location; and none
// when two are equally near or none is on the way up.
//
// Why it matters: a site's switches name their VLANs by ID, and every site
// has a VLAN 10. Without the place of the row, each of those cells would
// need a location written in front, or would be refused as ambiguous.
// Inputs: the two sites with a VLAN at each place a case names, asked from
// ROW1, from DC02 and from no location. Outputs: the VLAN, or none, for
// each case.
// Data choice: each case is one step of the walk upward: the row's own
// location, one above it, the top, and the VLAN with no location. The two
// refusals are the ones a guess would hide: two candidates at one level,
// and candidates only at other sites.
func TestIndex_NearestIsTheVLANOfTheRowsOwnPlace(t *testing.T) {
	for _, tt := range []struct {
		name       string
		at         []string
		from, want string
	}{
		{"the only one is meant from anywhere", []string{"DC02"}, "ROW1", "DC02"},
		{"the one at the row's location", []string{"ROW1", "DC01", "DC02"}, "ROW1", "ROW1"},
		{"the nearest one above", []string{"L1", "DC01", "DC02"}, "ROW1", "L1"},
		{"the one at the top of the row's site", []string{"DC01", "DC02", ""}, "ROW1", "DC01"},
		{"the one with no location, when the site has none", []string{"DC02", ""}, "ROW1", ""},
		{"the one at the row's site, with another at a site it is not in", []string{"DC02", "L1"}, "DC02", "DC02"},
		{"from no location, the one with none", []string{"DC01", "DC02", ""}, "", ""},
	} {
		s := newSite(t)
		byPlace := map[string]*devicetypes.CaniVLAN{}
		var candidates []*devicetypes.CaniVLAN
		for _, place := range tt.at {
			byPlace[place] = s.vlan("mgmt", 10, place)
			candidates = append(candidates, byPlace[place])
		}
		if got := NewIndex(s.inv, every).Nearest(candidates, s.locations[tt.from]); got != byPlace[tt.want] {
			t.Errorf("%s: from %q among %q got %+v, want the one at %q", tt.name, tt.from, tt.at, got, tt.want)
		}
	}

	s := newSite(t)
	x := NewIndex(s.inv, every)
	two := []*devicetypes.CaniVLAN{s.vlan("mgmt", 10, "DC01"), s.vlan("mgmt", 11, "DC01")}
	if got := x.Nearest(two, s.locations["ROW1"]); got != nil {
		t.Errorf("two VLANs at one location: got %+v, want none", got)
	}
	elsewhere := []*devicetypes.CaniVLAN{s.vlan("mgmt", 10, "DC02"), s.vlan("mgmt", 10, "L1")}
	if got := x.Nearest(elsewhere, uuid.Nil); got != nil {
		t.Errorf("from no location with every VLAN at one: got %+v, want none", got)
	}
	if got := x.Nearest(nil, s.locations["ROW1"]); got != nil {
		t.Errorf("no candidates: got %+v, want none", got)
	}
}

// TestDeviceLocation_FollowsADeviceToWhereItStands verifies the location a
// device is at: that of its rack, that of the rack of the device it is in,
// the location it stands at when it is in no rack, and none when it is
// placed nowhere.
//
// Why it matters: this is the place a device row's VLANs are looked for
// from. The import asks before the inventory has worked out where each
// device is, and the export after, and both must get the same answer or a
// sheet would not import back as it was written.
// Inputs: a rack at ROW1 with a chassis and a node in a bay of it, a
// device standing at DC02, and a device with no place. Outputs: ROW1 for
// the chassis and the node, DC02, and no location.
// Data choice: only the parent of each device is set, as on a device a row
// has just built, and not the rack and location the inventory derives.
func TestDeviceLocation_FollowsADeviceToWhereItStands(t *testing.T) {
	s := newSite(t)
	rack := &devicetypes.CaniRackType{ID: uuid.New(), Name: "x1", Location: s.locations["ROW1"]}
	s.inv.Racks[rack.ID] = rack
	device := func(name string, parent, location uuid.UUID) *devicetypes.CaniDeviceType {
		d := &devicetypes.CaniDeviceType{ID: uuid.New(), Name: name, Parent: parent, Location: location}
		s.inv.Devices[d.ID] = d
		return d
	}
	chassis := device("ch", rack.ID, uuid.Nil)
	node := device("n1", chassis.ID, uuid.Nil)
	standing := device("cdu", uuid.Nil, s.locations["DC02"])
	loose := device("spare", uuid.Nil, uuid.Nil)

	for d, want := range map[*devicetypes.CaniDeviceType]string{chassis: "ROW1", node: "ROW1", standing: "DC02", loose: ""} {
		if got := DeviceLocation(s.inv, d); got != s.locations[want] {
			t.Errorf("%s is at %s, want %q (%s)", d.Name, got, want, s.locations[want])
		}
	}
	if got := DeviceLocation(s.inv, nil); got != uuid.Nil {
		t.Errorf("no device is at %s, want no location", got)
	}
}
