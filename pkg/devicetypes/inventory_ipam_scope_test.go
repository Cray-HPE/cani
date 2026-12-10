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
	"strings"
	"testing"

	"github.com/google/uuid"
)

func scopeErrors(result *RelationshipResult) string {
	if err := result.Err(); err != nil {
		return err.Error()
	}
	return ""
}

func TestIPAMScopeRejectsCrossNamespaceLinks(t *testing.T) {
	inv := NewInventory()
	globalSixteen, tenantTwentyFour, globalVRF, addrID := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	inv.Prefixes[globalSixteen] = &CaniPrefix{ID: globalSixteen, Prefix: "10.0.0.0/16"}
	inv.VRFs[globalVRF] = &CaniVRF{ID: globalVRF, Name: "blue"}
	inv.Prefixes[tenantTwentyFour] = &CaniPrefix{
		ID: tenantTwentyFour, Prefix: "10.0.1.0/24", Namespace: "tenant-a",
		Parent: globalSixteen, VRFs: []uuid.UUID{globalVRF},
	}
	inv.IPAddresses[addrID] = &CaniIPAddress{
		ID: addrID, Host: "10.0.1.5", Address: "10.0.1.5/24", Namespace: "tenant-b", Parent: tenantTwentyFour,
	}

	result := &RelationshipResult{}
	inv.validateIPAMScope(result)

	if len(result.Errors) != 3 {
		t.Fatalf("errors = %d (%v), want 3", len(result.Errors), result.Errors)
	}
	msg := scopeErrors(result)
	for _, want := range []string{
		`parent prefix "10.0.0.0/16" is in namespace "Global", not "tenant-a"`,
		`VRF "blue" is in namespace "Global", not "tenant-a"`,
		`parent prefix "10.0.1.0/24" is in namespace "tenant-a", not "tenant-b"`,
	} {
		if !strings.Contains(msg, want) {
			t.Errorf("errors missing %q in:\n%s", want, msg)
		}
	}
}

func TestIPAMScopeRejectsNonContainingParent(t *testing.T) {
	inv := NewInventory()
	prefixID, addrID := uuid.New(), uuid.New()
	inv.Prefixes[prefixID] = &CaniPrefix{ID: prefixID, Prefix: "10.0.0.0/24"}
	inv.IPAddresses[addrID] = &CaniIPAddress{ID: addrID, Host: "192.168.1.1", Address: "192.168.1.1/24", Parent: prefixID}

	result := &RelationshipResult{}
	inv.validateIPAMScope(result)

	if len(result.Errors) != 1 || !strings.Contains(scopeErrors(result), "does not contain the address") {
		t.Fatalf("errors = %v, want one containment error", result.Errors)
	}
}

func TestIPAMScopeReportsLegacyDuplicatesAsUnresolved(t *testing.T) {
	inv := NewInventory()
	p1, p2, a1, a2, v1, v2 := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	inv.Prefixes[p1] = &CaniPrefix{ID: p1, Prefix: "10.0.0.0/24", VRF: "stale"}
	inv.Prefixes[p2] = &CaniPrefix{ID: p2, Prefix: "10.0.0.0/24"}
	inv.IPAddresses[a1] = &CaniIPAddress{ID: a1, Host: "10.0.0.5", Address: "10.0.0.5/24"}
	inv.IPAddresses[a2] = &CaniIPAddress{ID: a2, Host: "10.0.0.5", Address: "10.0.0.5/25"}
	inv.VRFs[v1] = &CaniVRF{ID: v1, Name: "blue"}
	inv.VRFs[v2] = &CaniVRF{ID: v2, Name: "blue"}

	result := &RelationshipResult{}
	inv.validateIPAMScope(result)

	if len(result.Errors) != 0 || len(result.Warnings) != 0 {
		t.Fatalf("errors = %v, warnings = %v; want none for legacy duplicates", result.Errors, result.Warnings)
	}
	if len(result.Unresolved) != 4 {
		t.Fatalf("unresolved = %d (%v), want 4", len(result.Unresolved), result.Unresolved)
	}
	joined := strings.Join(result.Unresolved, "\n")
	for _, want := range []string{
		`prefix 10.0.0.0/24 exists twice in namespace "Global"`,
		`IP address 10.0.0.5 exists twice in namespace "Global"`,
		`VRF "blue" exists twice in namespace "Global"`,
		`legacy VRF name "stale" does not resolve`,
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("unresolved missing %q in:\n%s", want, joined)
		}
	}
}

func TestIPAMScopeSeparatesNamespaces(t *testing.T) {
	inv := NewInventory()
	for _, namespace := range []string{"tenant-a", "tenant-b"} {
		prefixID, addrID := uuid.New(), uuid.New()
		inv.Prefixes[prefixID] = &CaniPrefix{ID: prefixID, Prefix: "10.0.0.0/24", Namespace: namespace}
		inv.IPAddresses[addrID] = &CaniIPAddress{ID: addrID, Host: "10.0.0.5", Address: "10.0.0.5/24", Parent: prefixID}
	}

	result := &RelationshipResult{}
	inv.validateIPAMScope(result)

	if len(result.Errors) != 0 || len(result.Warnings) != 0 || len(result.Unresolved) != 0 {
		t.Fatalf("errors = %v, warnings = %v, unresolved = %v; want none", result.Errors, result.Warnings, result.Unresolved)
	}
}

func TestAddPrefixRejectsMembershipOutsideItsNamespace(t *testing.T) {
	inv := NewInventory()
	vrfID := uuid.New()
	inv.VRFs[vrfID] = &CaniVRF{ID: vrfID, Name: "blue", Namespace: "tenant-a"}

	foreign := inv.AddPrefix(&CaniPrefix{ID: uuid.New(), Prefix: "10.0.0.0/24", VRFs: []uuid.UUID{vrfID}})
	missing := inv.AddPrefix(&CaniPrefix{ID: uuid.New(), Prefix: "10.0.1.0/24", VRFs: []uuid.UUID{uuid.New()}})

	if foreign == nil || !strings.Contains(foreign.Error(), `VRF "blue" is in namespace "tenant-a", not "Global"`) {
		t.Errorf("foreign membership error = %v, want a namespace mismatch", foreign)
	}
	if missing == nil || !strings.Contains(missing.Error(), "not found") {
		t.Errorf("missing membership error = %v, want VRF not found", missing)
	}
	if len(inv.Prefixes) != 0 {
		t.Errorf("prefixes = %d, want none stored", len(inv.Prefixes))
	}
}

func TestAddPrefixVRFChecksTheNamespaceAndReportsNewMemberships(t *testing.T) {
	// Arrange.
	inv := NewInventory()
	tenant, global := uuid.New(), uuid.New()
	inv.VRFs[tenant] = &CaniVRF{ID: tenant, Name: "blue", Namespace: "tenant-a"}
	inv.VRFs[global] = &CaniVRF{ID: global, Name: "blue"}
	prefix := &CaniPrefix{ID: uuid.New(), Prefix: "10.0.0.0/24", Namespace: "tenant-a"}

	// Act.
	first, firstErr := inv.AddPrefixVRF(prefix, tenant)
	again, againErr := inv.AddPrefixVRF(prefix, tenant)
	foreign, foreignErr := inv.AddPrefixVRF(prefix, global)

	// Assert.
	if !first || again || firstErr != nil || againErr != nil {
		t.Errorf("tenant-a VRF added = %v then %v (errors %v, %v); want true then false", first, again, firstErr, againErr)
	}
	if foreign || foreignErr == nil || !strings.Contains(foreignErr.Error(), `is in namespace "Global", not "tenant-a"`) {
		t.Errorf("Global VRF added = %v, error = %v; want a namespace error", foreign, foreignErr)
	}
	if len(prefix.VRFs) != 1 || prefix.VRFs[0] != tenant {
		t.Errorf("memberships = %v, want only %v", prefix.VRFs, tenant)
	}
}

func TestPrefixVRFMembershipsSupersedeTheLegacyName(t *testing.T) {
	// Arrange.
	inv := NewInventory()
	red, blue := uuid.New(), uuid.New()
	inv.VRFs[red] = &CaniVRF{ID: red, Name: "red", Namespace: "tenant-a"}
	inv.VRFs[blue] = &CaniVRF{ID: blue, Name: "blue", Namespace: "tenant-a"}
	prefix := &CaniPrefix{ID: uuid.New(), Prefix: "10.0.0.0/24", Namespace: "tenant-a", VRF: "red", VRFs: []uuid.UUID{red, blue}}
	legacyOnly := &CaniPrefix{ID: uuid.New(), Prefix: "10.0.1.0/24", Namespace: "tenant-a", VRF: "red"}
	added := &CaniPrefix{ID: uuid.New(), Prefix: "10.0.2.0/24", Namespace: "tenant-a", VRF: "red", VRFs: []uuid.UUID{red}}

	// Act.
	superseded, err := inv.AddPrefixVRF(prefix, red)
	dropped, droppedAgain := prefix.RemoveVRF(blue), prefix.RemoveVRF(blue)
	cleared, clearedAgain := legacyOnly.ClearLegacyVRF(), legacyOnly.ClearLegacyVRF()
	addErr := inv.AddPrefix(added)

	// Assert.
	if err != nil || !superseded || prefix.VRF != "" {
		t.Errorf("AddPrefixVRF(red) = %v, %v, legacy name %q; want true, nil and no legacy name", superseded, err, prefix.VRF)
	}
	if !dropped || droppedAgain || len(prefix.VRFs) != 1 || prefix.VRFs[0] != red {
		t.Errorf("RemoveVRF(blue) = %v then %v, memberships %v; want true then false and only red", dropped, droppedAgain, prefix.VRFs)
	}
	if !cleared || clearedAgain || legacyOnly.VRF != "" {
		t.Errorf("ClearLegacyVRF = %v then %v, legacy name %q; want true then false and no name", cleared, clearedAgain, legacyOnly.VRF)
	}
	if addErr != nil || added.VRF != "" || len(added.VRFs) != 1 {
		t.Errorf("AddPrefix with a membership and a legacy name = %v, legacy %q, memberships %v; want stored without the name", addErr, added.VRF, added.VRFs)
	}
}
