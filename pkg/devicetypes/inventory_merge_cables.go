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
	"bytes"
	"fmt"

	"github.com/google/uuid"
)

// MergeCables merges incoming cables by UUID, provider identity, label, or
// unordered endpoint pair. The inventory map key remains the authoritative ID.
//
// The cables the inventory holds under the incoming UUID are applied first,
// and the others after them in UUID order. A cable applied by its UUID may
// be leaving the ports another incoming cable takes. Matching that second
// cable once the first has moved keeps it a cable of its own; matched
// before, it would replace the first by its endpoints and be replaced in
// turn, and one of the two would be lost. The fixed order also makes the
// result the same on every run.
func (inv *Inventory) MergeCables(incoming map[uuid.UUID]*CaniCableType) map[uuid.UUID]uuid.UUID {
	if inv.Cables == nil {
		inv.Cables = make(map[uuid.UUID]*CaniCableType)
	}
	remap := make(map[uuid.UUID]uuid.UUID, len(incoming))
	store := func(incomingID, storedID uuid.UUID) {
		cable := incoming[incomingID]
		cable.ID = storedID
		inv.Cables[storedID] = cable
		remap[incomingID] = storedID
	}
	var others []uuid.UUID
	for _, incomingID := range sortedIDs(incoming) {
		if incoming[incomingID] == nil {
			continue
		}
		if _, held := inv.Cables[incomingID]; held {
			store(incomingID, incomingID)
			continue
		}
		others = append(others, incomingID)
	}
	for _, incomingID := range others {
		if existingID, ok := inv.findMatchingCable(incoming[incomingID]); ok {
			store(incomingID, existingID)
			continue
		}
		store(incomingID, incomingID)
	}
	return remap
}

// FindMatchingCable returns the stored cable an incoming cable would replace
// when merged: one sharing an external ID; else, among the cables no
// external ID contradicts, one with the same label; else one with the same
// pair of endpoints. It is the identity rule MergeCables applies, exposed so
// a caller can tell a re-cabled cable from a new one before merging. Nil
// when nothing matches.
func (inv *Inventory) FindMatchingCable(incoming *CaniCableType) *CaniCableType {
	if inv == nil || incoming == nil {
		return nil
	}
	if id, ok := inv.findMatchingCable(incoming); ok {
		return inv.Cables[id]
	}
	return nil
}

// The ways a stored cable can be the one an incoming cable replaces,
// strongest first.
const (
	cableMatchExternalID = iota
	cableMatchLabel
	cableMatchEndpoints
	cableMatchWays
	cableMatchNone = -1
)

// findMatchingCable returns the stored cable that matches incoming in the
// strongest way. When several match in that way, the lowest UUID is
// returned, so the answer does not depend on the order a map is read in.
func (inv *Inventory) findMatchingCable(incoming *CaniCableType) (uuid.UUID, bool) {
	var best [cableMatchWays]uuid.UUID
	var found [cableMatchWays]bool
	for existingID, existing := range inv.Cables {
		way := cableMatch(existing, incoming)
		if way == cableMatchNone {
			continue
		}
		if !found[way] || bytes.Compare(existingID[:], best[way][:]) < 0 {
			best[way], found[way] = existingID, true
		}
	}
	for way, id := range best {
		if found[way] {
			return id, true
		}
	}
	return uuid.Nil, false
}

// cableMatch reports the way a stored cable matches an incoming one.
func cableMatch(existing, incoming *CaniCableType) int {
	switch {
	case existing == nil:
		return cableMatchNone
	case sharedExternalID(existing.ExternalIDs, incoming.ExternalIDs):
		return cableMatchExternalID
	case conflictingExternalID(existing.ExternalIDs, incoming.ExternalIDs):
		return cableMatchNone
	case incoming.Label != "" && existing.Label == incoming.Label:
		return cableMatchLabel
	case sameCableEndpoints(existing, incoming):
		return cableMatchEndpoints
	}
	return cableMatchNone
}

// mergeCableByLabel retains the legacy focused helper while preserving the
// inventory UUID when a label match replaces the cable contents.
func (inv *Inventory) mergeCableByLabel(cable *CaniCableType) bool {
	if cable == nil || cable.Label == "" {
		return false
	}
	for existingID, existing := range inv.Cables {
		if existing != nil && existing.Label == cable.Label {
			cable.ID = existingID
			inv.Cables[existingID] = cable
			return true
		}
	}
	return false
}

func sharedExternalID(existing, incoming map[string]uuid.UUID) bool {
	for source, incomingID := range incoming {
		if incomingID != uuid.Nil && existing[source] == incomingID {
			return true
		}
	}
	return false
}

func conflictingExternalID(existing, incoming map[string]uuid.UUID) bool {
	for source, incomingID := range incoming {
		if existingID := existing[source]; incomingID != uuid.Nil && existingID != uuid.Nil && existingID != incomingID {
			return true
		}
	}
	return false
}

func sameCableEndpoints(left, right *CaniCableType) bool {
	leftA, leftB := cableEndpoint(left.TerminationA, left.TerminationADevice, left.TerminationAPort),
		cableEndpoint(left.TerminationB, left.TerminationBDevice, left.TerminationBPort)
	rightA, rightB := cableEndpoint(right.TerminationA, right.TerminationADevice, right.TerminationAPort),
		cableEndpoint(right.TerminationB, right.TerminationBDevice, right.TerminationBPort)
	if leftA == "" || leftB == "" || rightA == "" || rightB == "" {
		return false
	}
	return leftA == rightA && leftB == rightB || leftA == rightB && leftB == rightA
}

func cableEndpoint(interfaceID, deviceID uuid.UUID, port string) string {
	if interfaceID != uuid.Nil {
		return "interface:" + interfaceID.String()
	}
	if deviceID != uuid.Nil && port != "" {
		return fmt.Sprintf("device:%s:%s", deviceID, port)
	}
	return ""
}
