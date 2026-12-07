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
	"testing"

	"github.com/google/uuid"
)

// Two UUIDs that sort first and last, so a test can put either cable of a
// pair ahead of the other in the merge's UUID order.
var (
	lowID  = uuid.MustParse("00000000-0000-4000-8000-000000000001")
	highID = uuid.MustParse("ffffffff-ffff-4fff-bfff-ffffffffffff")
)

// mapOrderRuns is how often a test repeats a step whose result must not
// depend on map order. Measured with Go 1.26, a map of two entries is read
// in the less likely of its two orders about one time in eight, so a result
// that did depend on it would survive this many runs with a chance below
// one in a billion.
const mapOrderRuns = 200

// cableBetween returns a cable that joins two interfaces.
func cableBetween(id uuid.UUID, label string, a, b uuid.UUID) *CaniCableType {
	return &CaniCableType{ID: id, Label: label, TerminationA: a, TerminationB: b}
}

// TestMergeCablesMovesAStoredCableBeforeMatchingTheCableThatTakesItsPorts
// verifies that when one incoming cable moves a stored cable and a second
// takes the two ports it leaves, both are stored, whichever UUID sorts
// first.
//
// Why it matters: this is a cabling work order that moves a labelled cable
// and reuses its ports. The merge read its input in map order. When the new
// cable came first it matched the stored cable by its endpoints and
// replaced it, the moving cable then replaced that under the same UUID, and
// the new cable was gone without an error.
// Inputs: a stored cable C-1 between ports 1 and 2; an incoming cable with
// C-1's UUID between ports 3 and 4, and an unlabelled incoming cable between
// ports 1 and 2. Run with the new cable's UUID below and above C-1's, many
// times each. Outputs: two cables every time, C-1 on ports 3 and 4 and the
// new cable on ports 1 and 2 under its own UUID.
// Data choice: fixed UUIDs at the two ends of the order cover both orders a
// sorted merge can take, and the repeats cover a merge that reads its input
// in map order, which loses the cable on some runs only.
func TestMergeCablesMovesAStoredCableBeforeMatchingTheCableThatTakesItsPorts(t *testing.T) {
	port := []uuid.UUID{uuid.New(), uuid.New(), uuid.New(), uuid.New()}
	for name, ids := range map[string][2]uuid.UUID{
		"new cable sorts first": {highID, lowID},
		"new cable sorts last":  {lowID, highID},
	} {
		t.Run(name, func(t *testing.T) {
			storedID, newID := ids[0], ids[1]
			for run := 0; run < mapOrderRuns; run++ {
				inv := NewInventory()
				inv.Cables[storedID] = cableBetween(storedID, "C-1", port[0], port[1])

				remap := inv.MergeCables(map[uuid.UUID]*CaniCableType{
					storedID: cableBetween(storedID, "C-1", port[2], port[3]),
					newID:    cableBetween(newID, "", port[0], port[1]),
				})

				if len(inv.Cables) != 2 || remap[newID] != newID || remap[storedID] != storedID {
					t.Fatalf("run %d: cables = %d, remap = %v; want 2 cables, each under its own UUID", run, len(inv.Cables), remap)
				}
				if moved := inv.Cables[storedID]; moved.Label != "C-1" || moved.TerminationA != port[2] || moved.TerminationB != port[3] {
					t.Fatalf("run %d: stored cable = %q on %s and %s, want C-1 on ports 3 and 4", run, moved.Label, moved.TerminationA, moved.TerminationB)
				}
				if added := inv.Cables[newID]; added.Label != "" || added.TerminationA != port[0] || added.TerminationB != port[1] {
					t.Fatalf("run %d: new cable = %q on %s and %s, want an unlabelled cable on ports 1 and 2", run, added.Label, added.TerminationA, added.TerminationB)
				}
			}
		})
	}
}

// TestMergeCablesFoldsTwoIncomingCablesTheSameWayOnEveryRun verifies two
// incoming cables that are one cable, neither of them stored, end up as
// one cable under the lower UUID with the other's values.
//
// Why it matters: a provider may list one cable twice. The merge folds the
// second into the first, so which UUID survives, and whose values, depends
// on the order they are taken in. Read in map order, the same import gave
// two different inventories.
// Inputs: an empty inventory and two incoming cables between the same two
// ports with different types, merged many times. Outputs: one cable every
// time, stored under the lower UUID with the higher cable's type, and both
// incoming UUIDs remapped to it.
// Data choice: the two cables differ in Type, so the test tells which
// one's values were kept as well as which UUID.
func TestMergeCablesFoldsTwoIncomingCablesTheSameWayOnEveryRun(t *testing.T) {
	a, b := uuid.New(), uuid.New()
	for run := 0; run < mapOrderRuns; run++ {
		inv := NewInventory()
		first, second := cableBetween(lowID, "", a, b), cableBetween(highID, "", b, a)
		first.Type, second.Type = "first", "second"

		remap := inv.MergeCables(map[uuid.UUID]*CaniCableType{lowID: first, highID: second})

		if len(inv.Cables) != 1 || inv.Cables[lowID] == nil || inv.Cables[lowID].Type != "second" || remap[lowID] != lowID || remap[highID] != lowID {
			t.Fatalf("run %d: cables = %v, remap = %v; want one cable under %s with the second's values", run, inv.Cables, remap, lowID)
		}
	}
}

// TestFindMatchingCablePrefersTheLabelToTheEndpoints verifies an incoming
// cable that carries one stored cable's label and sits on another stored
// cable's ports is matched to the cable with its label, whichever UUID
// sorts first.
//
// Why it matters: the label is what a person gave the cable, and a labelled
// cable moved onto ports another cable holds is that cable moving. The
// match took the first stored cable that qualified either way, in map
// order, so the same import could update one cable or the other.
// Inputs: a stored cable WO-1 between ports 1 and 2 and an unlabelled
// stored cable between ports 3 and 4; an incoming cable WO-1 between ports
// 3 and 4. Run with WO-1's UUID below and above the other's, many times
// each. Outputs: WO-1 every time.
// Data choice: the unlabelled cable matches by endpoints alone, the
// weakest way, so only the order of preference can choose WO-1 over it.
func TestFindMatchingCablePrefersTheLabelToTheEndpoints(t *testing.T) {
	port := []uuid.UUID{uuid.New(), uuid.New(), uuid.New(), uuid.New()}
	for name, ids := range map[string][2]uuid.UUID{
		"labelled cable sorts first": {lowID, highID},
		"labelled cable sorts last":  {highID, lowID},
	} {
		t.Run(name, func(t *testing.T) {
			labelledID, unlabelledID := ids[0], ids[1]
			inv := NewInventory()
			inv.Cables[labelledID] = cableBetween(labelledID, "WO-1", port[0], port[1])
			inv.Cables[unlabelledID] = cableBetween(unlabelledID, "", port[2], port[3])
			incoming := cableBetween(uuid.New(), "WO-1", port[2], port[3])

			for run := 0; run < mapOrderRuns; run++ {
				if match := inv.FindMatchingCable(incoming); match == nil || match.ID != labelledID {
					t.Fatalf("run %d: match = %+v, want the cable labelled WO-1 (%s)", run, match, labelledID)
				}
			}
		})
	}
}

// TestFindMatchingCableIsTheSameOnEveryRun verifies that when two stored
// cables match an incoming cable in the same way, the one with the lower
// UUID is returned, and that a cable an external ID contradicts is never
// returned.
//
// Why it matters: two stored cables can carry one label, since nothing
// forbids it. Which of them an import updates must not change from run to
// run, or the same sheet would give two inventories. A cable that another
// system knows under a different ID is a different cable whatever its
// label.
// Inputs: two stored cables labelled DUP, and an incoming cable labelled
// DUP, matched many times; then the lower cable given a Nautobot ID that
// differs from the incoming cable's. Outputs: the lower UUID every time,
// then the higher one.
// Data choice: the repeats, because one read of a map of two entries can
// agree with any fixed answer by chance.
func TestFindMatchingCableIsTheSameOnEveryRun(t *testing.T) {
	inv := NewInventory()
	inv.Cables[lowID] = &CaniCableType{ID: lowID, Label: "DUP"}
	inv.Cables[highID] = &CaniCableType{ID: highID, Label: "DUP"}
	incoming := &CaniCableType{ID: uuid.New(), Label: "DUP"}

	for run := 0; run < mapOrderRuns; run++ {
		if match := inv.FindMatchingCable(incoming); match == nil || match.ID != lowID {
			t.Fatalf("run %d: match = %+v, want the lower UUID %s", run, match, lowID)
		}
	}

	inv.Cables[lowID].ExternalIDs = map[string]uuid.UUID{"nautobot": uuid.New()}
	incoming.ExternalIDs = map[string]uuid.UUID{"nautobot": uuid.New()}
	if match := inv.FindMatchingCable(incoming); match == nil || match.ID != highID {
		t.Errorf("match = %+v, want %s, the cable no external ID contradicts", match, highID)
	}
}

// TestFindMatchingCableFindsACableStoredUnderTheZeroUUID verifies a stored
// cable whose key is the zero UUID can still be the match.
//
// Why it matters: the match keeps the lowest UUID seen so far for each way
// of matching. If the zero UUID also meant "none seen yet", a cable stored
// under it would never be matched, and an import that restated it would
// add a second cable. Nothing creates such a key on purpose, but a merge
// stores a cable under whatever key the provider's result used.
// Inputs: an inventory with one cable labelled Z under the zero UUID; an
// incoming cable labelled Z. Outputs: the stored cable.
// Data choice: a single stored cable, so the only way to miss it is to
// mistake its key for no key.
func TestFindMatchingCableFindsACableStoredUnderTheZeroUUID(t *testing.T) {
	inv := NewInventory()
	stored := &CaniCableType{Label: "Z"}
	inv.Cables[uuid.Nil] = stored

	if match := inv.FindMatchingCable(&CaniCableType{ID: uuid.New(), Label: "Z"}); match != stored {
		t.Errorf("match = %+v, want the cable stored under the zero UUID", match)
	}
}
