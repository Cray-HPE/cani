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
package sheet

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// A DCIM sheet is one of three files the people around an inventory pass to
// each other. The other two are the bill of materials sales hands over and
// the multi-section DCIM CSV. Both are tables with a header, so read as a
// sheet one is refused for a missing column and the other half-imports.
// checkFormat recognises them, and a sheet that carries a quantity, and says
// which file it was handed.

// scanDepth is how many rows are searched for a bill of materials' header,
// which a quoting tool may put under a title block.
const scanDepth = 15

var (
	// quantityNames are the header names that hold a count of items.
	quantityNames = []string{"qty", "quantity", "orderquantity", "orderqty"}
	// billQuantityNames adds the count titles only a quote uses.
	billQuantityNames = append([]string{"units"}, quantityNames...)
	// billItemNames are the header names a bill of materials gives the part
	// or its description.
	billItemNames = []string{
		"partnumber", "part", "productnumber", "product", "sku", "material", "materialnumber",
		"description", "itemdescription", "productdescription", "productname", "itemdetails",
	}
	// legacyNames are columns only the multi-section DCIM CSV has; a sheet
	// names a parent in Parent and puts the rest in Attributes.
	legacyNames = []string{"rack", "device", "qty", "locationtype", "contenttypes", "lengthunit"}
)

// checkFormat refuses a table that is a bill of materials, a multi-section
// DCIM CSV, or a sheet with a quantity column, each by name.
func checkFormat(t *Table) error {
	kind := kindHeader(t.Header)
	switch {
	case kind == "" && isBillOfMaterials(t):
		return errors.New("this is a bill of materials, not a DCIM sheet: it lists parts and quantities and has no Kind column")
	case normalize(kind) == "section":
		if cols := matching(t.Header, legacyNames); len(cols) > 0 {
			return fmt.Errorf("this is the multi-section DCIM CSV, not a DCIM sheet: its Section column comes with %s",
				strings.Join(cols, ", "))
		}
	}
	if cols := matching(t.Header, quantityNames); len(cols) > 0 {
		return fmt.Errorf("column %q: a DCIM sheet has one row per object and no quantity column. Write a row for each object", cols[0])
	}
	return nil
}

// kindHeader returns the header cell that names the Kind column, or "".
func kindHeader(header []string) string {
	for _, name := range header {
		if aliases[normalize(name)] == ColKind {
			return name
		}
	}
	return ""
}

// isBillOfMaterials reports whether the header, or one of the first rows
// under a title block, titles both an item and a quantity.
func isBillOfMaterials(t *Table) bool {
	if isBillHeader(t.Header) {
		return true
	}
	for i, rec := range t.Records {
		if i >= scanDepth {
			break
		}
		if isBillHeader(rec.Fields) {
			return true
		}
	}
	return false
}

func isBillHeader(cells []string) bool {
	return len(matching(cells, billQuantityNames)) > 0 && len(matching(cells, billItemNames)) > 0
}

// matching returns the cells whose normalized text is one of names.
func matching(cells, names []string) []string {
	var found []string
	for _, cell := range cells {
		if slices.Contains(names, normalize(cell)) {
			found = append(found, cell)
		}
	}
	return found
}
