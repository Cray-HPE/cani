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
	"cmp"
	"maps"
	"slices"

	"github.com/google/uuid"
)

// unconnectedCable is how a cable with no ends reads where the run of a
// cable is asked for.
const unconnectedCable = "not connected"

// CablePreview is what merging a result will do with the cables it
// carries: how many it adds and how many it leaves as they are, and each
// stored cable it re-cables or changes otherwise, by label and then by
// where the cable runs, so two runs read the same.
type CablePreview struct {
	Added     int
	Unchanged int
	Recabled  []CableEdit
	Changed   []CableEdit
}

// CableEdit is one stored cable a result replaces with a cable that
// differs. Name is the incoming cable's label, or "(unlabelled)". Was and
// Ends are where the stored and the incoming cable run: "device:port <->
// device:port" in a fixed order, a module's port qualified by its bay, and
// "not connected" for a cable with no ends. Fields are the other values
// that differ, and Values the keys of the custom fields and the provider
// metadata that do.
type CableEdit struct {
	Name   string
	Was    string
	Ends   string
	Fields []FieldChange
	Values []string
}

// PreviewCables reports what MergeTransformResult will do with the cables
// of a result, without merging: which are new, which re-cable a stored
// cable and where it moves, and every other value that changes on a stored
// cable. It reads the result and the inventory and changes neither, so a
// cabling work order can be reviewed even when the merge then refuses it,
// and an edit that would reach the datastore is never counted as
// unchanged. A device or a module is named as the result leaves it, so one
// the same import renames or adds reads by its new name, and so does a
// port of a stored module in it.
func (inv *Inventory) PreviewCables(result *TransformResult) CablePreview {
	var preview CablePreview
	if inv == nil || result == nil {
		return preview
	}
	names := objectNames(&Inventory{
		Devices: overlaid(inv.Devices, result.Devices),
		Modules: overlaid(inv.Modules, result.Modules),
	})
	priors := inv.priorCables(result.Cables)
	for _, cable := range cablesInReadingOrder(names, result.Cables) {
		preview.note(names, priors[cable], cable)
	}
	return preview
}

// overlaid returns the stored objects with each one the result carries in
// the place of the stored one of its UUID.
func overlaid[T any](stored, incoming map[uuid.UUID]*T) map[uuid.UUID]*T {
	merged := make(map[uuid.UUID]*T, len(stored)+len(incoming))
	maps.Copy(merged, stored)
	for id, object := range incoming {
		if object != nil {
			merged[id] = object
		}
	}
	return merged
}

// note counts an incoming cable against the stored cable it replaces, or
// as one to add when it replaces none.
func (p *CablePreview) note(names objectNameIndex, prior, cable *CaniCableType) {
	if prior == nil {
		p.Added++
		return
	}
	edit := CableEdit{
		Name:   cmp.Or(cable.Label, unlabelledCable),
		Was:    names.run(prior),
		Ends:   names.run(cable),
		Fields: cableFieldChanges(prior, cable),
		Values: changedMetaKeys(prior.ObjectMeta, cable.ObjectMeta),
	}
	switch {
	case !names.sameRun(prior, cable):
		p.Recabled = append(p.Recabled, edit)
	case len(edit.Fields)+len(edit.Values) > 0:
		p.Changed = append(p.Changed, edit)
	default:
		p.Unchanged++
	}
}

// priorCables pairs each incoming cable with the stored cable the merge
// replaces with it, in the merge's order. A cable that carries a stored
// UUID, because the provider adopted it, replaces that cable. The others
// are matched once those have moved, so a cable on the ports one of them
// leaves is new, not a change to the cable that left.
func (inv *Inventory) priorCables(incoming map[uuid.UUID]*CaniCableType) map[*CaniCableType]*CaniCableType {
	priors, moved := inv.adoptedCables(incoming)
	for _, cable := range incoming {
		if cable == nil || priors[cable] != nil {
			continue
		}
		if match := moved.FindMatchingCable(cable); match != nil {
			priors[cable] = cmp.Or(inv.Cables[match.ID], match)
		}
	}
	return priors
}

// adoptedCables pairs each incoming cable that carries a stored UUID with
// the stored cable of that UUID, and returns the stored cables as they are
// once those have taken their place.
func (inv *Inventory) adoptedCables(incoming map[uuid.UUID]*CaniCableType) (map[*CaniCableType]*CaniCableType, *Inventory) {
	priors := make(map[*CaniCableType]*CaniCableType, len(incoming))
	moved := &Inventory{Cables: maps.Clone(inv.Cables)}
	for _, cable := range incoming {
		if cable != nil && inv.Cables[cable.ID] != nil {
			priors[cable] = inv.Cables[cable.ID]
			moved.Cables[cable.ID] = cable
		}
	}
	return priors, moved
}

// cablesInReadingOrder lists the cables of a result by label and then by
// where they run.
func cablesInReadingOrder(names objectNameIndex, cables map[uuid.UUID]*CaniCableType) []*CaniCableType {
	list := make([]*CaniCableType, 0, len(cables))
	for _, c := range cables {
		if c != nil {
			list = append(list, c)
		}
	}
	slices.SortFunc(list, func(a, b *CaniCableType) int {
		return cmp.Or(cmp.Compare(a.Label, b.Label), cmp.Compare(names.run(a), names.run(b)))
	})
	return list
}

// run reads where a cable runs, or that it is not connected.
func (n objectNameIndex) run(c *CaniCableType) string {
	return cmp.Or(n.ends(c), unconnectedCable)
}

// sameRun reports whether two cables terminate on the same two interfaces:
// by interface UUID when both cables carry them, else by where they read
// as running. The owner recorded for an end differs between a cable made
// against a chassis and the same cable made against the module in it, so
// UUIDs decide first.
func (n objectNameIndex) sameRun(prior, cable *CaniCableType) bool {
	ids := []uuid.UUID{prior.TerminationA, prior.TerminationB, cable.TerminationA, cable.TerminationB}
	if !slices.Contains(ids, uuid.Nil) {
		return (prior.TerminationA == cable.TerminationA && prior.TerminationB == cable.TerminationB) ||
			(prior.TerminationA == cable.TerminationB && prior.TerminationB == cable.TerminationA)
	}
	return n.run(prior) == n.run(cable)
}
