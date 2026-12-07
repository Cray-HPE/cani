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
package transform

import (
	"reflect"
	"testing"

	"github.com/Cray-HPE/cani/pkg/devicetypes"

	openapi_types "github.com/Cray-HPE/cani/internal/openapi/types"
	nautobotapi "github.com/Cray-HPE/cani/pkg/nautobot"
	"github.com/google/uuid"
)

// TestLocationTypeKeyResolvesRegistryNamesAndSlugs verifies LocationTypeKey
// maps a Nautobot location type name back to the registered cani key by
// display name or slug, case-insensitively, and slugifies unknown names.
//
// Why it matters: export writes the definition's display name ("Data Center")
// for the key ("dc"); import must reverse it or a re-export cannot resolve the
// type and the datastore holds an API URL instead of a key.
// Inputs: "Data Center", "DC", "section", "Campus Building". Outputs: "dc",
// "dc", "section", "campus-building".
// Data choice: the bundled dc/section definitions cover both match branches;
// the unknown two-word name covers the slug fallback.
func TestLocationTypeKeyResolvesRegistryNamesAndSlugs(t *testing.T) {
	cases := map[string]string{
		"Data Center":     "dc",
		"DC":              "dc",
		"section":         "section",
		"Campus Building": "campus-building",
	}
	for name, want := range cases {
		if got := LocationTypeKey(name); got != want {
			t.Errorf("LocationTypeKey(%q) = %q, want %q", name, got, want)
		}
	}
}

// TestBuildLocationTypeKeyMapKeysByNautobotID verifies BuildLocationTypeKeyMap
// keys resolved cani keys by the Nautobot UUID and ignores entries without one.
//
// Why it matters: MapLocations resolves each location's LocationType reference
// through this map; a wrong key or a nil-ID crash would break every import.
// Inputs: two location types with IDs ("Data Center", "Level") and one with a
// nil ID. Outputs: a two-entry map with "dc" and "level".
// Data choice: the nil-ID entry models a malformed API object.
func TestBuildLocationTypeKeyMapKeysByNautobotID(t *testing.T) {
	dcID := openapi_types.UUID(uuid.New())
	levelID := openapi_types.UUID(uuid.New())
	raw := []nautobotapi.LocationType{
		{Id: &dcID, Name: "Data Center"},
		{Id: &levelID, Name: "Level"},
		{Name: "orphan"},
	}

	keys := BuildLocationTypeKeyMap(raw)

	if len(keys) != 2 || keys[uuid.UUID(dcID)] != "dc" || keys[uuid.UUID(levelID)] != "level" {
		t.Fatalf("keys = %v, want dc and level keyed by their IDs", keys)
	}
}

// TestRecordLocationContents_TakesWhatTheNautobotTypeHolds verifies an
// imported location records the content types of its Nautobot location
// type, unless the type holds the hardware cani's definition of it holds.
//
// Why it matters: the inventory refuses hardware at a location that does
// not hold it. Nautobot decides that per location type, and its types need
// not agree with cani's library: without the type's own list an import
// would refuse a spare that Nautobot stores at a data center. A type that
// agrees with the library records nothing, so that a list the inventory
// keeps for one of its locations is not overwritten by every import.
// Inputs: a "Data Center" type that also holds modules, a "Level" type that
// holds what the library's level holds plus VLANs, and a "Region" type the
// library does not define that holds VLANs only; one location of each.
// Outputs: the data center and the region record their type's list,
// sorted; the level records nothing.
// Data choice: the level lists an IPAM type besides its hardware, which
// must not count as a difference from the library.
func TestRecordLocationContents_TakesWhatTheNautobotTypeHolds(t *testing.T) {
	// Arrange.
	types := map[string][]string{
		"Data Center": {"dcim.rack", "dcim.module", "dcim.device"},
		"Level":       {"ipam.vlan", "dcim.device", "dcim.rack"},
		"Region":      {"ipam.vlan"},
	}
	want := map[string][]string{
		"Data Center": {"dcim.device", "dcim.module", "dcim.rack"},
		"Level":       nil,
		"Region":      {"ipam.vlan"},
	}
	var rawTypes []nautobotapi.LocationType
	var rawLocations []nautobotapi.Location
	for name, contentTypes := range types {
		typeID, locationID := openapi_types.UUID(uuid.New()), openapi_types.UUID(uuid.New())
		rawTypes = append(rawTypes, nautobotapi.LocationType{Id: &typeID, Name: name, ContentTypes: &contentTypes})
		location := nautobotapi.Location{Id: &locationID, Name: name}
		setNBRef(&location.LocationType, uuid.UUID(typeID))
		rawLocations = append(rawLocations, location)
	}
	locations, nbToCani := MapLocations(rawLocations, nil, BuildLocationTypeKeyMap(rawTypes))

	// Act.
	recordLocationContents(locations, rawLocations, nbToCani, BuildLocationTypeContents(rawTypes))

	// Assert.
	for _, location := range locations {
		if got := location.ContentTypes; !reflect.DeepEqual(got, want[location.Name]) {
			t.Errorf("%s records %v, want %v", location.Name, got, want[location.Name])
		}
	}
	held := map[string]error{}
	for _, location := range locations {
		held[location.Name] = location.Accepts(devicetypes.HoldsModule)
	}
	if held["Data Center"] != nil || held["Level"] == nil || held["Region"] == nil {
		t.Errorf("modules held: data center %v, level %v, region %v; want held by the data center only",
			held["Data Center"], held["Level"], held["Region"])
	}
}
