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
	"slices"
	"strings"
)

// MetadataOutcome says what registering a catalog entry did.
type MetadataOutcome int

const (
	// MetadataUnchanged means the catalog already registered the name for
	// those content types.
	MetadataUnchanged MetadataOutcome = iota
	// MetadataAdded means the catalog had no entry of that name.
	MetadataAdded
	// MetadataWidened means the entry of that name gained content types.
	MetadataWidened
)

// RegisterMetadata registers a role, a status or a tag in the inventory's
// metadata catalog for the content types entry lists; kind is "roles",
// "statuses" or "tags". With no entry of that name it stores entry whole.
// Otherwise the stored entry keeps its own colour, description and weight,
// and gains the content types of entry it does not cover: a sheet, a
// command and another system each register a name for the kinds of object
// they give it to, and what a name is registered for is never taken away.
//
// An entry that lists no content types applies to every kind of object,
// so a stored one of that sort gains nothing. Registering a name the catalog
// holds without content types says nothing about them and changes nothing:
// a sheet that lists its roles by name only must not widen each of them.
func (inv *Inventory) RegisterMetadata(kind string, entry MetadataEntry) (MetadataOutcome, error) {
	entries := inv.metadataEntries(kind)
	if entries == nil {
		return MetadataUnchanged, fmt.Errorf("unknown metadata kind %q", kind)
	}
	for i := range *entries {
		stored := &(*entries)[i]
		if stored.Name != entry.Name {
			continue
		}
		if stored.widen(entry.ContentTypes) {
			return MetadataWidened, nil
		}
		return MetadataUnchanged, nil
	}
	*entries = append(*entries, entry)
	return MetadataAdded, nil
}

// metadataEntries returns the roles, the statuses or the tags of the
// catalog, which it creates when the inventory has none, and nil for any
// other kind.
func (inv *Inventory) metadataEntries(kind string) *[]MetadataEntry {
	if inv.Metadata == nil {
		inv.Metadata = &InventoryMetadata{}
	}
	switch kind {
	case "roles":
		return &inv.Metadata.Roles
	case "statuses":
		return &inv.Metadata.Statuses
	case "tags":
		return &inv.Metadata.Tags
	}
	return nil
}

// widen adds the content types the entry does not cover, and reports
// whether it gained any.
func (e *MetadataEntry) widen(contentTypes []string) bool {
	if len(e.ContentTypes) == 0 {
		return false
	}
	gained := false
	for _, contentType := range contentTypes {
		if strings.TrimSpace(contentType) == "" || e.covers(contentType) {
			continue
		}
		// Clip, so that the entry never grows into an array it shares.
		e.ContentTypes = append(slices.Clip(e.ContentTypes), contentType)
		gained = true
	}
	return gained
}

// covers reports whether the entry lists the content type, whichever way
// each is spelt: rack and dcim.rack are one.
func (e *MetadataEntry) covers(contentType string) bool {
	qualified := QualifyContentType(contentType)
	return slices.ContainsFunc(e.ContentTypes, func(own string) bool { return QualifyContentType(own) == qualified })
}

// registerAll registers the entries of one kind.
func (inv *Inventory) registerAll(kind string, entries []MetadataEntry) error {
	for _, entry := range entries {
		if _, err := inv.RegisterMetadata(kind, entry); err != nil {
			return err
		}
	}
	return nil
}
