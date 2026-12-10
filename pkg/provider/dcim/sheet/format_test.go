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
