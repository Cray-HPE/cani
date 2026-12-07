/*
 *
 *  MIT License
 *
 *  (C) Copyright 2023-2026 Hewlett Packard Enterprise Development LP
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
)

// MetadataEntry represents a role, status, or tag definition stored
// in the inventory metadata catalog.
type MetadataEntry struct {
	Name         string   `json:"name" yaml:"name"`
	Color        string   `json:"color,omitempty" yaml:"color,omitempty"`
	Description  string   `json:"description,omitempty" yaml:"description,omitempty"`
	ContentTypes []string `json:"contentTypes,omitempty" yaml:"content_types,omitempty"`
	Weight       int      `json:"weight,omitempty" yaml:"weight,omitempty"`
}

// CustomFieldDefinition represents a Nautobot custom field definition stored
// in the inventory metadata catalog. It declares the field's schema (type,
// applicable content types, choices for select/multi-select) so the export
// phase can ensure the definition exists in Nautobot before objects reference it.
type CustomFieldDefinition struct {
	Key          string   `json:"key" yaml:"key"`
	Label        string   `json:"label" yaml:"label"`
	Type         string   `json:"type" yaml:"type"`
	ContentTypes []string `json:"contentTypes" yaml:"content_types"`
	Description  string   `json:"description,omitempty" yaml:"description,omitempty"`
	Required     bool     `json:"required,omitempty" yaml:"required,omitempty"`
	Default      any      `json:"default,omitempty" yaml:"default,omitempty"`
	Choices      []string `json:"choices,omitempty" yaml:"choices,omitempty"`
	Weight       int      `json:"weight,omitempty" yaml:"weight,omitempty"`
}

// InventoryMetadata holds the catalog of metadata definitions (roles,
// statuses, tags, custom fields) that can be referenced by individual
// inventory items. It lives at the top level of the Inventory struct.
type InventoryMetadata struct {
	Roles        []MetadataEntry         `json:"roles,omitempty"        yaml:"roles,omitempty"`
	Statuses     []MetadataEntry         `json:"statuses,omitempty"     yaml:"statuses,omitempty"`
	Tags         []MetadataEntry         `json:"tags,omitempty"         yaml:"tags,omitempty"`
	CustomFields []CustomFieldDefinition `json:"customFields,omitempty" yaml:"custom_fields,omitempty"`
}

// ValidCustomFieldTypes lists the allowed values for CustomFieldDefinition.Type.
var ValidCustomFieldTypes = []string{
	"text", "integer", "boolean", "date",
	"url", "json", "select", "multi-select", "markdown",
}

// ValidContentTypes lists the content-type strings accepted for metadata definitions.
var ValidContentTypes = []string{
	ContentTypeDevice, ContentTypeRack, ContentTypeLocation, ContentTypeModule,
	ContentTypeInterface, ContentTypeInventoryItem, ContentTypeCable,
	ContentTypeVLAN, ContentTypePrefix, ContentTypeIPAddress, ContentTypeVRF,
}

// validateContentTypes returns an error if any content type is not recognized.
func validateContentTypes(types []string) error {
	for _, ct := range types {
		valid := false
		for _, allowed := range ValidContentTypes {
			if ct == allowed {
				valid = true
				break
			}
		}
		if !valid {
			return fmt.Errorf("invalid content type %q; valid types: %v", ct, ValidContentTypes)
		}
	}
	return nil
}

// ValidateContentTypes returns an error naming the first content type that
// is not one of ValidContentTypes.
func ValidateContentTypes(types []string) error {
	return validateContentTypes(types)
}

// SameSchema reports whether two definitions of one key store the same kind
// of value: the same type and, for a select, the same choices. Content
// types say where a field applies, not what it holds, and label,
// description, weight, default and required are presentation, so all of
// those may differ without the values stored under the key changing meaning.
func (d CustomFieldDefinition) SameSchema(other CustomFieldDefinition) bool {
	return d.Type == other.Type && sameStringSet(d.Choices, other.Choices)
}

func sameStringSet(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	sa, sb := slices.Clone(a), slices.Clone(b)
	slices.Sort(sa)
	slices.Sort(sb)
	return slices.Equal(sa, sb)
}

// AddCustomField stores a custom field definition in the inventory metadata
// catalog. Returns an error if a field with the same key already exists.
func (inv *Inventory) AddCustomField(def CustomFieldDefinition) error {
	if inv.Metadata == nil {
		inv.Metadata = &InventoryMetadata{}
	}
	if len(def.ContentTypes) == 0 {
		return fmt.Errorf("custom field %q: content types are required", def.Key)
	}
	if err := validateContentTypes(def.ContentTypes); err != nil {
		return fmt.Errorf("custom field %q: %w", def.Key, err)
	}
	for _, existing := range inv.Metadata.CustomFields {
		if existing.Key == def.Key {
			return fmt.Errorf("custom field %q already exists", def.Key)
		}
	}
	inv.Metadata.CustomFields = append(inv.Metadata.CustomFields, def)
	return nil
}

// ListCustomFields returns all custom field definitions from the metadata catalog.
func (inv *Inventory) ListCustomFields() []CustomFieldDefinition {
	if inv.Metadata == nil {
		return nil
	}
	return inv.Metadata.CustomFields
}

// ListMetadata returns all metadata entries for a given kind.
func (inv *Inventory) ListMetadata(kind string) []MetadataEntry {
	return inv.listMetadataSlice(kind)
}

// listMetadataSlice returns the slice pointer for the given kind.
func (inv *Inventory) listMetadataSlice(kind string) []MetadataEntry {
	if inv.Metadata == nil {
		return nil
	}
	switch kind {
	case "roles":
		return inv.Metadata.Roles
	case "statuses":
		return inv.Metadata.Statuses
	case "tags":
		return inv.Metadata.Tags
	default:
		return nil
	}
}
