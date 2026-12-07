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
	"strings"
	"testing"
)

// billsOfMaterials are orders in the header styles quoting tools export,
// written here so the sheet's tests read no other provider's fixtures.
var billsOfMaterials = map[string]string{
	"plain header":          "Item#,Qty,Product #,Product Description\n0100,2,P9K58A,HPE 48U 800mmx1200mm G2 Enterprise Shock Rack\n",
	"extra columns":         "PartNumber,Description,Quantity,ConfigGroup,Hostname,Role\nP9K58A,HPE 48U 800mmx1200mm G2 Enterprise Shock Rack,1,0100,x9000,\n",
	"under a title block":   "\ufeffHardware Bill of Materials;;;\nCustomer: Example Lab;Quote: Q-24680;;\n;;;\nPart #;Item Description;Qty.;Config\nP9K58A#ABA;HPE 48U 800mmx1200mm G2 Enterprise Shock Rack;1;0100\n",
	"untitled first column": ",Item#,Qty.,Part #,Product Description\n1,0100,1,P9K58A,HPE 48U 800mmx1200mm G2 Enterprise Shock Rack\n",
}

// multiSectionCSV is the header of a multi-section DCIM CSV and one of its
// device rows.
const multiSectionCSV = "Section,PartNumber,Name,Qty,Rack,Position,Face,Role,Status,Serial,Device,Bay\n" +
	"device,hpe-xd670,GH-x3701u34,1,x3701,34,front,ComputeNode,Active,SN370134,,\n"

// parseText reads and parses CSV text the way the import does.
func parseText(t *testing.T, text string) ([]Row, error) {
	t.Helper()
	table, err := ReadCSV(strings.NewReader(text))
	if err != nil {
		t.Fatalf("ReadCSV: %v", err)
	}
	return Parse(table)
}

// TestParse_RefusesABillOfMaterials verifies a bill of materials is
// recognised as one and refused by name.
//
// Why it matters: sales hands over the bill of materials and every other
// team the sheet, so this is the file most likely to be passed to the wrong
// import. "header has no Kind column" told the person nothing about what
// the file was.
// Inputs: four orders, one per header style. Outputs: an error that says
// the file is a bill of materials and not a DCIM sheet.
// Data choice: the styles are the ones quoting tools export, among them a
// `;` delimiter under a title block and an untitled first column, which is
// where a check of the first line alone would miss the header.
func TestParse_RefusesABillOfMaterials(t *testing.T) {
	for name, text := range billsOfMaterials {
		t.Run(name, func(t *testing.T) {
			_, err := parseText(t, text)

			if want := "this is a bill of materials, not a DCIM sheet"; err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("error = %v, want containing %q", err, want)
			}
		})
	}
}

// TestParse_RefusesTheMultiSectionCSV verifies the multi-section DCIM CSV
// is refused by name, with the columns that gave it away.
//
// Why it matters: its Section column is an accepted spelling of Kind, so the
// file was read as a sheet. Its Rack and Device cells are not a sheet's
// Parent, so rows lost their placement or were refused one at a time for
// reasons that did not mention the format.
// Inputs: a multi-section header with a device row, and a file with only
// catalog columns. Outputs: an error naming the format and the columns
// found.
// Data choice: the second file has none of Rack, Device or Qty, to show the
// catalog-only columns are recognised too.
func TestParse_RefusesTheMultiSectionCSV(t *testing.T) {
	tests := map[string]struct{ text, want string }{
		"hardware columns": {multiSectionCSV, "its Section column comes with Qty, Rack, Device"},
		"catalog only":     {"Section,Name,ContentTypes\nrole,ComputeNode,dcim.device\n", "its Section column comes with ContentTypes"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := parseText(t, tt.text)

			for _, want := range []string{"this is the multi-section DCIM CSV, not a DCIM sheet", tt.want} {
				if err == nil || !strings.Contains(err.Error(), want) {
					t.Errorf("error = %v, want containing %q", err, want)
				}
			}
		})
	}
}

// TestParse_RefusesAQuantityColumn verifies a sheet with a quantity column
// is refused with the column named, however the column is titled.
//
// Why it matters: a sheet has one row per object. A Qty column was kept as
// an extra column, so a row meaning sixteen servers imported one, without a
// word.
// Inputs: a valid device row under headers that add Qty, Quantity and Order
// Quantity. Outputs: an error naming the column as written and the rule.
// Data choice: the three titles are the ones a bill of materials uses, so a
// column pasted from one is caught under any of them.
func TestParse_RefusesAQuantityColumn(t *testing.T) {
	for _, column := range []string{"Qty", "Quantity", "Order Quantity"} {
		t.Run(column, func(t *testing.T) {
			_, err := parseText(t, "Kind,Name,Model,"+column+"\ndevice,n1,hpe-xd670,16\n")

			for _, want := range []string{`column "` + column + `"`, "one row per object and no quantity column"} {
				if err == nil || !strings.Contains(err.Error(), want) {
					t.Errorf("error = %v, want containing %q", err, want)
				}
			}
		})
	}
}

// TestParse_FormatCheckLeavesSheetsAlone verifies the format check refuses
// nothing that is a sheet: one that titles its Kind column Section, one with
// columns of its own, and a table that is no known format at all, which
// keeps the plain header error.
//
// Why it matters: the check guesses at what a file is, and a wrong guess
// would refuse a team's sheet with advice to run the wrong import.
// Inputs: a sheet headed Section with only sheet columns; a work order with
// Technician and Units columns; a table with neither a Kind nor a quantity.
// Outputs: the first two parse to one row each; the third fails with "header
// has no Kind column".
// Data choice: Units is a quantity title only in a bill of materials, so a
// sheet keeps it as a column of its own.
func TestParse_FormatCheckLeavesSheetsAlone(t *testing.T) {
	for name, text := range map[string]string{
		"Section as Kind": "Section,Name,Model,Parent,U\ndevice,n1,hpe-xd670,x1,10\n",
		"own columns":     "Kind,Name,A Device,A Port,B Device,B Port,Technician,Units\ncable,WO-1,a,iLO,b,iLO,kim,2\n",
	} {
		t.Run(name, func(t *testing.T) {
			rows, err := parseText(t, text)

			if err != nil || len(rows) != 1 {
				t.Errorf("Parse = %d rows, %v; want the one row", len(rows), err)
			}
		})
	}

	_, err := parseText(t, "Name,Model,Parent,U\nx1,some-rack,,\n")

	if err == nil || !strings.Contains(err.Error(), "header has no Kind column") {
		t.Errorf("unknown table: error = %v, want the plain header error", err)
	}
}
