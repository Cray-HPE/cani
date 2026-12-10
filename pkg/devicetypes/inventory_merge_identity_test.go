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
	"fmt"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestMergePrefixesFreesTheOldKeyOfAMovedRecord(t *testing.T) {
	// Arrange.
	inv := NewInventory()
	original, sourceID := uuid.New(), uuid.New()
	inv.Prefixes[original] = &CaniPrefix{ID: original, Prefix: "10.0.0.0/24", Namespace: "Global",
		ObjectMeta: ObjectMeta{ExternalIDs: map[string]uuid.UUID{"nautobot": sourceID}}}
	moved := uuid.MustParse("00000000-0000-0000-0000-000000000001")
	fresh := uuid.MustParse("00000000-0000-0000-0000-000000000002")
	incoming := map[uuid.UUID]*CaniPrefix{
		moved: {ID: moved, Prefix: "10.0.0.0/24", Namespace: "tenant-a",
			ObjectMeta: ObjectMeta{ExternalIDs: map[string]uuid.UUID{"nautobot": sourceID}}},
		fresh: {ID: fresh, Prefix: "10.0.0.0/24", Namespace: "Global"},
	}

	// Act.
	remap, err := inv.MergePrefixes(incoming)

	// Assert.
	if err != nil {
		t.Fatalf("MergePrefixes returned error: %v", err)
	}
	if remap[moved] != original || remap[fresh] != fresh || len(inv.Prefixes) != 2 {
		t.Fatalf("remap = %v with %d records, want moved -> %v, fresh kept, 2 records", remap, len(inv.Prefixes), original)
	}
	if got := inv.Prefixes[original].Namespace; got != "tenant-a" {
		t.Errorf("moved record namespace = %q, want tenant-a", got)
	}
}

func TestMergePrefixesRejectsTakeoverOfAnOccupiedKey(t *testing.T) {
	// Arrange.
	inv := NewInventory()
	local, imported, sourceID := uuid.New(), uuid.New(), uuid.New()
	inv.Prefixes[local] = &CaniPrefix{ID: local, Prefix: "10.0.0.0/24", Namespace: "Global"}
	inv.Prefixes[imported] = &CaniPrefix{ID: imported, Prefix: "10.1.0.0/24", Namespace: "Global",
		ObjectMeta: ObjectMeta{ExternalIDs: map[string]uuid.UUID{"nautobot": sourceID}}}
	incoming := map[uuid.UUID]*CaniPrefix{uuid.New(): {Prefix: "10.0.0.0/24", Namespace: "Global",
		ObjectMeta: ObjectMeta{ExternalIDs: map[string]uuid.UUID{"nautobot": sourceID}}}}

	// Act.
	_, err := inv.MergePrefixes(incoming)

	// Assert.
	want := fmt.Sprintf(`prefix 10.0.0.0/24 in namespace "Global": record %s now holds the natural key of record %s`, imported, local)
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("MergePrefixes error = %v, want containing %q", err, want)
	}
	if inv.Prefixes[imported].Prefix != "10.1.0.0/24" || inv.Prefixes[local].Prefix != "10.0.0.0/24" || len(inv.Prefixes) != 2 {
		t.Errorf("collection changed on error: %d prefixes, imported = %q", len(inv.Prefixes), inv.Prefixes[imported].Prefix)
	}
}

func TestMergePrefixesAllowsRecordsToSwapKeys(t *testing.T) {
	// Arrange.
	inv := NewInventory()
	first, second, sourceA, sourceB := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	inv.Prefixes[first] = &CaniPrefix{ID: first, Prefix: "10.0.0.0/24", Namespace: "Global",
		ObjectMeta: ObjectMeta{ExternalIDs: map[string]uuid.UUID{"nautobot": sourceA}}}
	inv.Prefixes[second] = &CaniPrefix{ID: second, Prefix: "10.1.0.0/24", Namespace: "Global",
		ObjectMeta: ObjectMeta{ExternalIDs: map[string]uuid.UUID{"nautobot": sourceB}}}
	incoming := map[uuid.UUID]*CaniPrefix{
		uuid.New(): {Prefix: "10.1.0.0/24", Namespace: "Global", ObjectMeta: ObjectMeta{ExternalIDs: map[string]uuid.UUID{"nautobot": sourceA}}},
		uuid.New(): {Prefix: "10.0.0.0/24", Namespace: "Global", ObjectMeta: ObjectMeta{ExternalIDs: map[string]uuid.UUID{"nautobot": sourceB}}},
	}

	// Act.
	_, err := inv.MergePrefixes(incoming)

	// Assert.
	if err != nil {
		t.Fatalf("MergePrefixes returned error for a key swap: %v", err)
	}
	if len(inv.Prefixes) != 2 || inv.Prefixes[first].Prefix != "10.1.0.0/24" || inv.Prefixes[second].Prefix != "10.0.0.0/24" {
		t.Errorf("after swap: %d records, first = %q, second = %q; want 2 records with exchanged CIDRs",
			len(inv.Prefixes), inv.Prefixes[first].Prefix, inv.Prefixes[second].Prefix)
	}
}

func TestMergePrefixesRejectsSourceIDsNamingTwoRecords(t *testing.T) {
	// Arrange.
	inv := NewInventory()
	byNautobot := uuid.MustParse("00000000-0000-0000-0000-00000000000a")
	byCSM := uuid.MustParse("00000000-0000-0000-0000-00000000000b")
	x, y := uuid.New(), uuid.New()
	inv.Prefixes[byNautobot] = &CaniPrefix{ID: byNautobot, Prefix: "10.0.0.0/24",
		ObjectMeta: ObjectMeta{ExternalIDs: map[string]uuid.UUID{"nautobot": x}}}
	inv.Prefixes[byCSM] = &CaniPrefix{ID: byCSM, Prefix: "10.1.0.0/24",
		ObjectMeta: ObjectMeta{ExternalIDs: map[string]uuid.UUID{"csm": y}}}
	incoming := map[uuid.UUID]*CaniPrefix{uuid.New(): {Prefix: "10.2.0.0/24",
		ObjectMeta: ObjectMeta{ExternalIDs: map[string]uuid.UUID{"nautobot": x, "csm": y}}}}

	// Act.
	_, err := inv.MergePrefixes(incoming)

	// Assert.
	want := fmt.Sprintf(`prefix 10.2.0.0/24 in namespace "Global": source IDs name 2 existing records ([%s %s])`, byNautobot, byCSM)
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("MergePrefixes error = %v, want containing %q", err, want)
	}
	if len(inv.Prefixes) != 2 || inv.Prefixes[byNautobot].Prefix != "10.0.0.0/24" || inv.Prefixes[byCSM].Prefix != "10.1.0.0/24" {
		t.Errorf("collection changed on error: %d prefixes, %q and %q", len(inv.Prefixes), inv.Prefixes[byNautobot].Prefix, inv.Prefixes[byCSM].Prefix)
	}
}

func TestMergePrefixesFollowsTwoSourcesOnOneRecord(t *testing.T) {
	// Arrange.
	inv := NewInventory()
	record, x, y := uuid.New(), uuid.New(), uuid.New()
	inv.Prefixes[record] = &CaniPrefix{ID: record, Prefix: "10.0.0.0/24",
		ObjectMeta: ObjectMeta{ExternalIDs: map[string]uuid.UUID{"nautobot": x, "csm": y}}}
	incomingID := uuid.New()
	incoming := map[uuid.UUID]*CaniPrefix{incomingID: {ID: incomingID, Prefix: "10.2.0.0/24",
		ObjectMeta: ObjectMeta{ExternalIDs: map[string]uuid.UUID{"nautobot": x, "csm": y}}}}

	// Act.
	remap, err := inv.MergePrefixes(incoming)

	// Assert.
	if err != nil {
		t.Fatalf("MergePrefixes returned error: %v", err)
	}
	if remap[incomingID] != record || len(inv.Prefixes) != 1 || inv.Prefixes[record].Prefix != "10.2.0.0/24" {
		t.Errorf("remap = %v with %d records, prefix %q; want %v, 1 record at 10.2.0.0/24",
			remap, len(inv.Prefixes), inv.Prefixes[record].Prefix, record)
	}
}

// reimportFixture returns n addresses already in an inventory and the same n
// as a Nautobot re-import delivers them: fresh UUIDs, same hosts and source IDs.
func reimportFixture(n int) (*Inventory, map[uuid.UUID]*CaniIPAddress) {
	inv := NewInventory()
	incoming := make(map[uuid.UUID]*CaniIPAddress, n)
	for i := 0; i < n; i++ {
		host := fmt.Sprintf("10.%d.%d.%d", i/65536, (i/256)%256, i%256)
		source := map[string]uuid.UUID{"nautobot": uuid.New()}
		existingID, incomingID := uuid.New(), uuid.New()
		inv.IPAddresses[existingID] = &CaniIPAddress{ID: existingID, Host: host, Address: host + "/8",
			ObjectMeta: ObjectMeta{ExternalIDs: source}}
		incoming[incomingID] = &CaniIPAddress{ID: incomingID, Host: host, Address: host + "/8",
			ObjectMeta: ObjectMeta{ExternalIDs: map[string]uuid.UUID{"nautobot": source["nautobot"]}}}
	}
	return inv, incoming
}

// mergeAllocatedBytes reports the bytes allocated while merging a re-import of
// n addresses.
func mergeAllocatedBytes(t *testing.T, n int) uint64 {
	t.Helper()
	inv, incoming := reimportFixture(n)
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	if _, err := inv.MergeIPAddresses(incoming); err != nil {
		t.Fatalf("MergeIPAddresses(%d addresses): %v", n, err)
	}
	runtime.ReadMemStats(&after)
	return after.TotalAlloc - before.TotalAlloc
}

func TestMergeIPAddressesReimportScalesLinearly(t *testing.T) {
	small, large := mergeAllocatedBytes(t, 1000), mergeAllocatedBytes(t, 4000)

	if large > 8*small {
		t.Errorf("allocated %d bytes for 4,000 addresses and %d for 1,000 (%.1fx), want under 8x",
			large, small, float64(large)/float64(small))
	}
}

func BenchmarkMergeIPAddressesReimport(b *testing.B) {
	for _, n := range []int{1000, 4000} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				b.StopTimer()
				inv, incoming := reimportFixture(n)
				b.StartTimer()
				if _, err := inv.MergeIPAddresses(incoming); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
