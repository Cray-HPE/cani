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
	"encoding/json"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/google/uuid"
)

const (
	// identityField is the stored value that says which object a record
	// is. It is what two states are matched on and never a change.
	identityField = "id"
	// elementNameField is the stored value that names one entry of a list
	// of components, such as the bays of a device.
	elementNameField = "name"
	// listSeparator joins the entries of a list of plain values.
	listSeparator = ", "
)

// changedFields compares the stored form of one object in two states and
// returns the values that differ, in path order.
func changedFields(before, after []byte, names objectNameIndex) ([]FieldChange, error) {
	if bytes.Equal(before, after) {
		return nil, nil
	}
	was, err := storedFields(before, names)
	if err != nil {
		return nil, err
	}
	is, err := storedFields(after, names)
	if err != nil {
		return nil, err
	}
	var changes []FieldChange
	for _, field := range fieldPaths(was, is) {
		if was[field] != is[field] {
			changes = append(changes, FieldChange{Field: field, Old: was[field], New: is[field]})
		}
	}
	return changes, nil
}

// fieldPaths returns every path either state has a value under, in order.
func fieldPaths(was, is map[string]string) []string {
	paths := slices.Collect(maps.Keys(was))
	for path := range is {
		if _, both := was[path]; !both {
			paths = append(paths, path)
		}
	}
	slices.Sort(paths)
	return paths
}

// storedFields reads the stored form of an object as text: one entry for
// each value it writes, under the path to that value. A value that is not
// set reads as nothing however the stored form writes it, so a blank, an
// all-zero UUID, an empty list and a key that is not there are the same.
func storedFields(stored []byte, names objectNameIndex) (map[string]string, error) {
	decoder := json.NewDecoder(bytes.NewReader(stored))
	decoder.UseNumber()
	var form map[string]any
	if err := decoder.Decode(&form); err != nil {
		return nil, err
	}
	delete(form, identityField)
	fields := map[string]string{}
	names.flatten(fields, "", form)
	return fields, nil
}

// flatten writes the values under one path. A nested object contributes
// its keys, "customFields.owner".
func (n objectNameIndex) flatten(out map[string]string, path string, value any) {
	switch v := value.(type) {
	case map[string]any:
		for key, inner := range v {
			n.flatten(out, strings.TrimPrefix(path+"."+key, "."), inner)
		}
	case []any:
		n.flattenList(out, path, v)
	default:
		out[path] = n.text(v)
	}
}

// flattenList writes a list. A list of components contributes each one
// under its name, "moduleBays[Slot 1].position", so a component added in
// the middle does not read as a change to every one after it. A list of
// plain values is one value, read in sorted order: the stored order of
// such a list says nothing, and some are rebuilt in no fixed order.
func (n objectNameIndex) flattenList(out map[string]string, path string, list []any) {
	if keys := elementKeys(list); keys != nil {
		for i, element := range list {
			n.flatten(out, path+"["+keys[i]+"]", element)
		}
		return
	}
	texts := make([]string, 0, len(list))
	for _, element := range list {
		texts = append(texts, n.text(element))
	}
	slices.Sort(texts)
	out[path] = strings.Join(texts, listSeparator)
}

// elementKeys returns what each entry of a list of objects is known by:
// its name when every entry has one of its own, else its position. It
// returns nil for a list that is not a list of objects.
func elementKeys(list []any) []string {
	names, positions := make([]string, len(list)), make([]string, len(list))
	seen := map[string]bool{}
	named := true
	for i, element := range list {
		object, ok := element.(map[string]any)
		if !ok {
			return nil
		}
		name, _ := object[elementNameField].(string)
		named = named && name != "" && !seen[name]
		seen[name] = true
		names[i], positions[i] = name, strconv.Itoa(i)
	}
	if named {
		return names
	}
	return positions
}

// text is how one stored value reads. A UUID reads as the object it
// refers to.
func (n objectNameIndex) text(value any) string {
	switch v := value.(type) {
	case nil:
		return ""
	case string:
		if id, err := uuid.Parse(v); err == nil && len(v) == len(uuid.Nil.String()) {
			return n.reference(id)
		}
		return v
	case json.Number:
		return v.String()
	case bool:
		return strconv.FormatBool(v)
	default:
		encoded, _ := json.Marshal(v)
		return string(encoded)
	}
}
