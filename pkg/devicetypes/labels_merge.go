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
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/google/uuid"
)

// labelFindings collects what a merge found about roles and statuses: the
// notices for values that are new and were accepted, and for each refusal
// the objects it is about, so that a mistake a hundred rows share is
// reported once.
type labelFindings struct {
	notices map[string]bool
	refused map[string]*refusedLabel // by the wording of the refusal
}

// refusedLabel is one refusal and the objects it is about, as `kind "name"`.
type refusedLabel struct {
	err     error
	objects []string
}

// judge records the outcome of one check on one object.
func (f *labelFindings) judge(object LabelledObject, notice string, err error) {
	if notice != "" {
		f.notices[notice] = true
	}
	if err == nil {
		return
	}
	refusal := f.refused[err.Error()]
	if refusal == nil {
		refusal = &refusedLabel{err: err}
		f.refused[err.Error()] = refusal
	}
	refusal.objects = append(refusal.objects, fmt.Sprintf("%s %q", object.Kind, object.Name))
}

// result returns the notices, sorted, and one error per refusal that names
// the first object it is about and counts the rest.
func (f *labelFindings) result() ([]string, error) {
	notices := make([]string, 0, len(f.notices))
	for notice := range f.notices {
		notices = append(notices, notice)
	}
	slices.Sort(notices)

	var refusals []error
	for _, wording := range slices.Sorted(mapKeys(f.refused)) {
		refusal := f.refused[wording]
		about := refusal.objects[0]
		if more := len(refusal.objects) - 1; more > 0 {
			about += fmt.Sprintf(" and %d more", more)
		}
		refusals = append(refusals, fmt.Errorf("%s: %w", about, refusal.err))
	}
	return notices, errors.Join(refusals...)
}

// mapKeys yields the keys of a map, for slices.Sorted.
func mapKeys[V any](m map[string]V) func(yield func(string) bool) {
	return func(yield func(string) bool) {
		for key := range m {
			if !yield(key) {
				return
			}
		}
	}
}

// checkNewLabels judges the roles and statuses the inventory has and before
// did not: those of new objects, and those a merge changed. They are judged
// against the catalog the inventory now holds, which includes the entries
// the merge brought, and against the values the objects of before carried.
// A value before already carried is left to the audit (rule META001), so
// that an inventory stored under older rules still merges. It returns the
// notices for the values accepted as new, and an error for those refused.
func (inv *Inventory) checkNewLabels(before *Inventory) ([]string, error) {
	type identity struct {
		contentType string
		id          uuid.UUID
	}
	had := make(map[identity]LabelledObject)
	for _, object := range before.LabelledObjects() {
		had[identity{object.ContentType, object.ID}] = object
	}
	catalog := newLabelCatalog(inv.Metadata, before)
	findings := &labelFindings{notices: map[string]bool{}, refused: map[string]*refusedLabel{}}
	for _, object := range inv.LabelledObjects() {
		was, known := had[identity{object.ContentType, object.ID}]
		if !known || !strings.EqualFold(was.Role, object.Role) {
			notice, err := catalog.Role(object.ContentType, object.Role)
			findings.judge(object, notice, err)
		}
		if !known || !strings.EqualFold(was.Status, object.Status) {
			notice, err := catalog.Status(object.ContentType, object.Status)
			findings.judge(object, notice, err)
		}
	}
	return findings.result()
}

// LabelCatalogAfter returns the rule for roles and statuses as it will
// stand once a result that brings the catalog entries of incoming has
// merged into the inventory: the entries are registered the way the merge
// registers them (RegisterMetadata), and the values the inventory's objects
// carry are known. A provider asks it while it reads its source, so that a
// refusal names where the value was written; the merge then refuses nothing
// the provider accepted. The inventory is not changed, and incoming may be
// nil.
func (inv *Inventory) LabelCatalogAfter(incoming *InventoryMetadata) *LabelCatalog {
	merged := &Inventory{Metadata: &InventoryMetadata{}}
	if inv.Metadata != nil {
		merged.Metadata.Roles, merged.Metadata.Statuses = slices.Clone(inv.Metadata.Roles), slices.Clone(inv.Metadata.Statuses)
	}
	if incoming != nil {
		// The kinds are the catalog's own, so registering cannot fail.
		_ = merged.registerAll("roles", incoming.Roles)
		_ = merged.registerAll("statuses", incoming.Statuses)
	}
	return newLabelCatalog(merged.Metadata, inv)
}
