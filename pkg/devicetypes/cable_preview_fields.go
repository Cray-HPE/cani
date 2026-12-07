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
	"maps"
	"reflect"
	"slices"
	"strings"
)

// cableFieldChanges lists every value, other than the ends, that differs
// between a stored cable and its replacement: label, type, status, color,
// length and tags, in that order. A value a cable does not have is empty.
func cableFieldChanges(prior, cable *CaniCableType) []FieldChange {
	var changes []FieldChange
	note := func(field, before, after string) {
		if before != after {
			changes = append(changes, FieldChange{Field: field, Old: before, New: after})
		}
	}
	note("label", prior.Label, cable.Label)
	note("type", prior.Slug, cable.Slug)
	note("status", prior.Status, cable.Status)
	note("color", prior.Color, cable.Color)
	note("length", cableLengthText(prior), cableLengthText(cable))
	note("tags", sortedList(prior.Tags), sortedList(cable.Tags))
	return changes
}

func cableLengthText(c *CaniCableType) string {
	if c.Length == nil {
		return ""
	}
	return fmt.Sprintf("%g %s", *c.Length, c.LengthUnit)
}

func sortedList(items []string) string {
	return strings.Join(slices.Sorted(slices.Values(items)), ",")
}

// changedMetaKeys returns the leaf keys of the custom fields and the
// provider metadata whose values differ between two objects, sorted. A
// nested map, such as the columns a provider keeps for an object,
// contributes the keys inside it.
func changedMetaKeys(prior, incoming ObjectMeta) []string {
	before, after := metaLeafValues(prior), metaLeafValues(incoming)
	keys := map[string]bool{}
	for k := range before {
		if !reflect.DeepEqual(before[k], after[k]) {
			keys[k] = true
		}
	}
	for k := range after {
		if _, ok := before[k]; !ok {
			keys[k] = true
		}
	}
	return slices.Sorted(maps.Keys(keys))
}

func metaLeafValues(meta ObjectMeta) map[string]any {
	out := map[string]any{}
	for k, v := range meta.CustomFields {
		out[k] = v
	}
	for _, sub := range meta.ProviderMetadata {
		if m, ok := sub.(map[string]any); ok {
			flattenInto(out, m)
		}
	}
	return out
}

func flattenInto(out map[string]any, m map[string]any) {
	for k, v := range m {
		if nested, ok := v.(map[string]any); ok {
			flattenInto(out, nested)
			continue
		}
		out[k] = v
	}
}
