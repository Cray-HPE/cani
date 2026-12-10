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
	"strings"
	"testing"
)

func TestRegisterMetadataEachKind(t *testing.T) {
	inv := NewInventory()
	inv.Metadata = nil // force lazy allocation path

	kinds := []string{"roles", "statuses", "tags"}
	for _, kind := range kinds {
		entry := MetadataEntry{Name: kind + "-entry", Color: "ff0000"}
		if outcome, err := inv.RegisterMetadata(kind, entry); err != nil || outcome != MetadataAdded {
			t.Fatalf("RegisterMetadata(%q) = %v, %v; want MetadataAdded", kind, outcome, err)
		}
		got := inv.ListMetadata(kind)
		if len(got) != 1 || got[0].Name != kind+"-entry" {
			t.Errorf("ListMetadata(%q) = %+v, want one entry named %q", kind, got, kind+"-entry")
		}
	}
}

func TestRegisterMetadataUnknownKind(t *testing.T) {
	inv := NewInventory()
	if _, err := inv.RegisterMetadata("widgets", MetadataEntry{Name: "x"}); err == nil {
		t.Error("RegisterMetadata(unknown kind) should return an error")
	}
}

func TestListMetadataNilAndUnknown(t *testing.T) {
	inv := NewInventory()
	inv.Metadata = nil
	if got := inv.ListMetadata("roles"); got != nil {
		t.Errorf("ListMetadata on nil catalog = %+v, want nil", got)
	}

	inv.Metadata = &InventoryMetadata{}
	if got := inv.ListMetadata("widgets"); got != nil {
		t.Errorf("ListMetadata(unknown kind) = %+v, want nil", got)
	}
}

func TestAddCustomFieldHappyPath(t *testing.T) {
	inv := NewInventory()
	inv.Metadata = nil // force lazy allocation

	def := CustomFieldDefinition{
		Key:          "xname",
		Label:        "XName",
		Type:         "text",
		ContentTypes: []string{"dcim.device"},
	}
	if err := inv.AddCustomField(def); err != nil {
		t.Fatalf("AddCustomField() unexpected error: %v", err)
	}

	got := inv.ListCustomFields()
	if len(got) != 1 {
		t.Fatalf("ListCustomFields() returned %d entries, want 1", len(got))
	}
	if got[0].Key != "xname" || got[0].Label != "XName" || got[0].Type != "text" {
		t.Errorf("ListCustomFields()[0] = %+v, want key=xname label=XName type=text", got[0])
	}
}

func TestAddCustomFieldDuplicate(t *testing.T) {
	inv := NewInventory()
	def := CustomFieldDefinition{Key: "tier", Label: "Tier", Type: "select", ContentTypes: []string{"dcim.location"}}

	if err := inv.AddCustomField(def); err != nil {
		t.Fatalf("first AddCustomField() error: %v", err)
	}
	if err := inv.AddCustomField(def); err == nil {
		t.Error("AddCustomField(duplicate key) should return an error")
	}
}

func TestListCustomFieldsNilMetadata(t *testing.T) {
	inv := NewInventory()
	inv.Metadata = nil
	if got := inv.ListCustomFields(); got != nil {
		t.Errorf("ListCustomFields() on nil metadata = %+v, want nil", got)
	}
}

func TestAddCustomFieldMultiple(t *testing.T) {
	inv := NewInventory()
	defs := []CustomFieldDefinition{
		{Key: "xname", Label: "XName", Type: "text", ContentTypes: []string{"dcim.device"}},
		{Key: "tier", Label: "Tier", Type: "select", ContentTypes: []string{"dcim.location"}, Choices: []string{"1", "2", "3"}},
		{Key: "import_date", Label: "Import Date", Type: "date", ContentTypes: []string{"dcim.device", "dcim.rack"}},
	}

	for _, d := range defs {
		if err := inv.AddCustomField(d); err != nil {
			t.Fatalf("AddCustomField(%q) error: %v", d.Key, err)
		}
	}

	got := inv.ListCustomFields()
	if len(got) != 3 {
		t.Fatalf("ListCustomFields() returned %d entries, want 3", len(got))
	}
	for i, d := range defs {
		if got[i].Key != d.Key {
			t.Errorf("entry %d key = %q, want %q", i, got[i].Key, d.Key)
		}
	}
}

func TestAddCustomFieldInvalidContentType(t *testing.T) {
	inv := NewInventory()
	def := CustomFieldDefinition{
		Key:          "bad",
		Label:        "Bad",
		Type:         "text",
		ContentTypes: []string{"dcim.device", "fake.model"},
	}
	err := inv.AddCustomField(def)
	if err == nil {
		t.Fatal("expected error for invalid content type")
	}
	if !strings.Contains(err.Error(), "fake.model") {
		t.Errorf("error = %q, want it to mention the invalid type", err)
	}
}

func TestAddCustomFieldEmptyContentTypes(t *testing.T) {
	inv := NewInventory()
	def := CustomFieldDefinition{
		Key:   "empty",
		Label: "Empty",
		Type:  "text",
	}
	err := inv.AddCustomField(def)
	if err == nil {
		t.Fatal("expected error for empty content types")
	}
}
