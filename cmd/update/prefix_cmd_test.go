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
package update

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Cray-HPE/cani/internal/testutil/cmdtest"
	"github.com/Cray-HPE/cani/pkg/devicetypes"
	"github.com/google/uuid"
)

// legacyPrefixInventory returns a tenant-a 10.0.0.0/24 whose legacy VRF name
// is legacy, and tenant-a VRFs with the given names.
func legacyPrefixInventory(legacy string, vrfNames ...string) (*devicetypes.Inventory, uuid.UUID, []uuid.UUID) {
	inventory := devicetypes.NewInventory()
	prefix := uuid.New()
	inventory.Prefixes[prefix] = &devicetypes.CaniPrefix{ID: prefix, Prefix: "10.0.0.0/24", Namespace: "tenant-a", VRF: legacy}
	vrfs := make([]uuid.UUID, 0, len(vrfNames))
	for _, name := range vrfNames {
		id := uuid.New()
		inventory.VRFs[id] = &devicetypes.CaniVRF{ID: id, Name: name, Namespace: "tenant-a"}
		vrfs = append(vrfs, id)
	}
	return inventory, prefix, vrfs
}

func TestUpdatePrefixAddsAVRFAndClearsTheLegacyName(t *testing.T) {
	// Arrange.
	inventory, prefix, vrfs := legacyPrefixInventory("red", "red", "red")
	harness := cmdtest.New(t, NewCommand(), newPrefixCommand(), inventory)

	// Act.
	err := harness.Run(t, map[string][]string{flagVRF: {vrfs[0].String()}}, "tenant-a/10.0.0.0/24")

	// Assert.
	if err != nil || harness.Store.Saves != 1 {
		t.Fatalf("update prefix: error = %v, saves = %d; want nil, 1", err, harness.Store.Saves)
	}
	got := harness.Inventory().Prefixes[prefix]
	if !reflect.DeepEqual(got.VRFs, []uuid.UUID{vrfs[0]}) || got.VRF != "" {
		t.Errorf("VRFs = %v, legacy name = %q; want [%v] and none", got.VRFs, got.VRF, vrfs[0])
	}
}

func TestUpdatePrefixRemoveVRFClearsALegacyName(t *testing.T) {
	// Arrange.
	inventory, prefix, vrfs := legacyPrefixInventory("stale", "blue")
	inventory.Prefixes[prefix].VRFs = []uuid.UUID{vrfs[0]}
	harness := cmdtest.New(t, NewCommand(), newPrefixCommand(), inventory)

	// Act.
	err := harness.Run(t, map[string][]string{flagRemoveVRF: {"stale", "blue"}, flagNamespace: {"tenant-a"}}, "10.0.0.0/24")

	// Assert.
	if err != nil || harness.Store.Saves != 1 {
		t.Fatalf("update prefix: error = %v, saves = %d; want nil, 1", err, harness.Store.Saves)
	}
	if got := harness.Inventory().Prefixes[prefix]; len(got.VRFs) != 0 || got.VRF != "" {
		t.Errorf("VRFs = %v, legacy name = %q; want none", got.VRFs, got.VRF)
	}
}

func TestUpdatePrefixRemoveVRFDropsAMembershipWhoseVRFIsGone(t *testing.T) {
	// Arrange.
	inventory, prefix, _ := legacyPrefixInventory("")
	gone := uuid.New()
	inventory.Prefixes[prefix].VRFs = []uuid.UUID{gone}
	harness := cmdtest.New(t, NewCommand(), newPrefixCommand(), inventory)

	// Act.
	err := harness.Run(t, map[string][]string{flagRemoveVRF: {gone.String()}}, "tenant-a/10.0.0.0/24")

	// Assert.
	if err != nil || harness.Store.Saves != 1 {
		t.Fatalf("update prefix: error = %v, saves = %d; want nil, 1", err, harness.Store.Saves)
	}
	if got := harness.Inventory().Prefixes[prefix].VRFs; len(got) != 0 {
		t.Errorf("VRFs = %v, want none", got)
	}
}

func TestUpdatePrefixRejectsAVRFFromAnotherNamespace(t *testing.T) {
	// Arrange.
	inventory, _, _ := legacyPrefixInventory("")
	global := uuid.New()
	inventory.VRFs[global] = &devicetypes.CaniVRF{ID: global, Name: "blue"}
	harness := cmdtest.New(t, NewCommand(), newPrefixCommand(), inventory)

	// Act.
	err := harness.Run(t, map[string][]string{flagVRF: {global.String()}}, "tenant-a/10.0.0.0/24")

	// Assert.
	if err == nil || !strings.Contains(err.Error(), `is in namespace "Global", not "tenant-a"`) || harness.Store.Saves != 0 {
		t.Errorf("error = %v, saves = %d; want a namespace error and no save", err, harness.Store.Saves)
	}
}

func TestUpdatePrefixSetsTheDescription(t *testing.T) {
	// Arrange.
	inventory, prefix, _ := legacyPrefixInventory("")
	harness := cmdtest.New(t, NewCommand(), newPrefixCommand(), inventory)

	// Act.
	err := harness.Run(t, map[string][]string{flagDescription: {"Management"}}, "tenant-a/10.0.0.0/24")

	// Assert.
	if err != nil || harness.Store.Saves != 1 || harness.Inventory().Prefixes[prefix].Description != "Management" {
		t.Errorf("error = %v, saves = %d, description = %q; want nil, 1, Management",
			err, harness.Store.Saves, harness.Inventory().Prefixes[prefix].Description)
	}
}

func TestUpdatePrefixWithoutChangesFails(t *testing.T) {
	// Arrange.
	inventory, _, _ := legacyPrefixInventory("")
	harness := cmdtest.New(t, NewCommand(), newPrefixCommand(), inventory)

	// Act.
	err := harness.Run(t, nil, "tenant-a/10.0.0.0/24")

	// Assert.
	if err == nil || !strings.Contains(err.Error(), "no changes specified") || harness.Store.Saves != 0 {
		t.Errorf("error = %v, saves = %d; want no changes specified and no save", err, harness.Store.Saves)
	}
}
