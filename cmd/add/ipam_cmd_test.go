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
package add

import (
	"strings"
	"testing"

	"github.com/Cray-HPE/cani/internal/testutil/cmdtest"
	"github.com/Cray-HPE/cani/pkg/devicetypes"
	"github.com/google/uuid"
)

// ipamInventory seeds a Global and a tenant-a 10.0.0.0/16 plus a VRF named
// "blue" in each namespace, the shape every namespace flag test needs.
func ipamInventory() (*devicetypes.Inventory, map[string]uuid.UUID) {
	inventory := devicetypes.NewInventory()
	ids := map[string]uuid.UUID{}
	for _, namespace := range []string{"Global", "tenant-a"} {
		prefixID, vrfID := uuid.New(), uuid.New()
		ids[namespace+"/16"], ids[namespace+"/vrf"] = prefixID, vrfID
		inventory.Prefixes[prefixID] = &devicetypes.CaniPrefix{ID: prefixID, Prefix: "10.0.0.0/16", PrefixLen: 16, Namespace: namespace}
		inventory.VRFs[vrfID] = &devicetypes.CaniVRF{ID: vrfID, Name: "blue", Namespace: namespace}
	}
	return inventory, ids
}

// onlyNewPrefix returns the single prefix that was not seeded by ipamInventory.
func onlyNewPrefix(t *testing.T, inventory *devicetypes.Inventory, ids map[string]uuid.UUID) *devicetypes.CaniPrefix {
	t.Helper()
	for id, prefix := range inventory.Prefixes {
		if id != ids["Global/16"] && id != ids["tenant-a/16"] {
			return prefix
		}
	}
	t.Fatal("no new prefix was added")
	return nil
}

func TestAddPrefixScopesNamespaceParentAndVRF(t *testing.T) {
	inventory, ids := ipamInventory()
	harness := cmdtest.New(t, NewCommand(), newPrefixCommand(), inventory)

	err := harness.Run(t, map[string][]string{
		"namespace": {"tenant-a"},
		"vrf":       {"blue"},
	}, "10.0.1.0/24")
	if err != nil {
		t.Fatalf("add prefix --namespace tenant-a --vrf blue: unexpected error: %v", err)
	}

	if harness.Store.Saves != 1 {
		t.Errorf("Saves = %d, want 1", harness.Store.Saves)
	}
	prefix := onlyNewPrefix(t, harness.Inventory(), ids)
	if prefix.Namespace != "tenant-a" || prefix.Parent != ids["tenant-a/16"] {
		t.Errorf("prefix = {ns %q, parent %v}, want tenant-a parented to %v", prefix.Namespace, prefix.Parent, ids["tenant-a/16"])
	}
	if len(prefix.VRFs) != 1 || prefix.VRFs[0] != ids["tenant-a/vrf"] || prefix.VRF != "" {
		t.Errorf("prefix VRFs = %v, legacy = %q; want [%v] and no legacy name", prefix.VRFs, prefix.VRF, ids["tenant-a/vrf"])
	}
}

func TestAddPrefixDefaultsToGlobal(t *testing.T) {
	inventory, ids := ipamInventory()
	harness := cmdtest.New(t, NewCommand(), newPrefixCommand(), inventory)

	if err := harness.Run(t, nil, "10.0.2.0/24"); err != nil {
		t.Fatalf("add prefix without flags: unexpected error: %v", err)
	}

	if harness.Store.Saves != 1 {
		t.Errorf("Saves = %d, want 1", harness.Store.Saves)
	}
	prefix := onlyNewPrefix(t, harness.Inventory(), ids)
	if prefix.Namespace != devicetypes.DefaultNamespace || prefix.Parent != ids["Global/16"] {
		t.Errorf("prefix = {ns %q, parent %v}, want Global parented to %v", prefix.Namespace, prefix.Parent, ids["Global/16"])
	}
}

func TestAddIPScopesParentByNamespace(t *testing.T) {
	inventory, ids := ipamInventory()
	harness := cmdtest.New(t, NewCommand(), newIPCommand(), inventory)

	if err := harness.Run(t, map[string][]string{"namespace": {"tenant-a"}}, "10.0.0.5/24"); err != nil {
		t.Fatalf("add ip --namespace tenant-a: unexpected error: %v", err)
	}

	if len(harness.Inventory().IPAddresses) != 1 {
		t.Fatalf("addresses = %d, want 1", len(harness.Inventory().IPAddresses))
	}
	for _, addr := range harness.Inventory().IPAddresses {
		if addr.Namespace != "tenant-a" || addr.Parent != ids["tenant-a/16"] {
			t.Errorf("address = {ns %q, parent %v}, want tenant-a parented to %v", addr.Namespace, addr.Parent, ids["tenant-a/16"])
		}
	}
}

func TestAddVRFStoresGlobalByDefault(t *testing.T) {
	harness := cmdtest.New(t, NewCommand(), newVRFCommand(), nil)

	if err := harness.Run(t, nil, "red"); err != nil {
		t.Fatalf("add vrf red: unexpected error: %v", err)
	}
	if err := harness.Run(t, map[string][]string{flagNamespace: {"tenant-a"}}, "red"); err != nil {
		t.Fatalf("add vrf red --namespace tenant-a: unexpected error: %v", err)
	}

	stored := map[string]int{}
	for _, vrf := range harness.Inventory().VRFs {
		stored[vrf.Namespace]++
	}
	if len(stored) != 2 || stored[devicetypes.DefaultNamespace] != 1 || stored["tenant-a"] != 1 {
		t.Errorf("stored VRF namespaces = %v, want one Global and one tenant-a", stored)
	}
}

// vrfInventory seeds one Global VRF named blue and returns its ID.
func vrfInventory() (*devicetypes.Inventory, uuid.UUID) {
	inventory := devicetypes.NewInventory()
	vrfID := uuid.New()
	inventory.VRFs[vrfID] = &devicetypes.CaniVRF{ID: vrfID, Name: "blue"}
	return inventory, vrfID
}

// onlyPrefix returns the single prefix in the inventory.
func onlyPrefix(t *testing.T, inventory *devicetypes.Inventory) *devicetypes.CaniPrefix {
	t.Helper()
	if len(inventory.Prefixes) != 1 {
		t.Fatalf("prefixes = %d, want 1", len(inventory.Prefixes))
	}
	for _, prefix := range inventory.Prefixes {
		return prefix
	}
	return nil
}

func TestAddPrefixResolvesVRFToMembership(t *testing.T) {
	// Arrange.
	inventory, vrfID := vrfInventory()
	harness := cmdtest.New(t, NewCommand(), newPrefixCommand(), inventory)

	// Act.
	err := harness.Run(t, map[string][]string{"vrf": {"blue"}}, "10.0.0.0/24")

	// Assert.
	if err != nil {
		t.Fatalf("add prefix --vrf blue: unexpected error: %v", err)
	}
	if harness.Store.Saves != 1 {
		t.Errorf("Saves = %d, want 1", harness.Store.Saves)
	}
	prefix := onlyPrefix(t, harness.Inventory())
	if len(prefix.VRFs) != 1 || prefix.VRFs[0] != vrfID || prefix.VRF != "" {
		t.Errorf("prefix VRFs = %v, legacy = %q; want [%v] and no legacy name", prefix.VRFs, prefix.VRF, vrfID)
	}
}

func TestAddPrefixRejectsUnknownVRF(t *testing.T) {
	// Arrange.
	inventory, _ := vrfInventory()
	harness := cmdtest.New(t, NewCommand(), newPrefixCommand(), inventory)

	// Act.
	err := harness.Run(t, map[string][]string{"vrf": {"red"}}, "10.0.0.0/24")

	// Assert.
	if err == nil || !strings.Contains(err.Error(), `resolving --vrf "red"`) {
		t.Fatalf("add prefix --vrf red error = %v, want a resolution error naming the reference", err)
	}
	if harness.Store.Saves != 0 {
		t.Errorf("Saves = %d, want 0 (nothing should persist on failure)", harness.Store.Saves)
	}
}

func TestAddPrefixRejectsForeignVRF(t *testing.T) {
	// Arrange.
	inventory := devicetypes.NewInventory()
	vrfID := uuid.New()
	inventory.VRFs[vrfID] = &devicetypes.CaniVRF{ID: vrfID, Name: "blue", Namespace: "tenant-a"}
	harness := cmdtest.New(t, NewCommand(), newPrefixCommand(), inventory)

	// Act.
	err := harness.Run(t, map[string][]string{"vrf": {"tenant-a/blue"}}, "10.0.0.0/24")

	// Assert.
	want := `VRF "blue" is in namespace "tenant-a", not "Global"`
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("add prefix --vrf tenant-a/blue error = %v, want it to contain %q", err, want)
	}
	if harness.Store.Saves != 0 {
		t.Errorf("Saves = %d, want 0 (nothing should persist on failure)", harness.Store.Saves)
	}
}
