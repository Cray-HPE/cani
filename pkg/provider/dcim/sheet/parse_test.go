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
	"reflect"
	"strings"
	"testing"
)

// parseCSV is a test helper that runs ReadCSV then Parse on a literal.
func parseCSV(t *testing.T, input string) ([]Row, error) {
	t.Helper()
	table, err := ReadCSV(strings.NewReader(input))
	if err != nil {
		t.Fatalf("ReadCSV() error = %v", err)
	}
	return Parse(table)
}

// TestParse_HeaderAliases verifies Parse maps legacy dcim.csv, spreadsheet,
// connections-CSV, Nautobot and NetBox header spellings onto the canonical
// columns.
//
// Why it matters: a sales sheet titled "Part Number", an old sheet using
// "Peer", or a cable list exported with Nautobot's "termination_a_device"
// must load without the user renaming columns.
// Inputs: a header built entirely from aliases with mixed case, spaces and
// underscores, plus one data row. Outputs: a Row with every canonical field
// populated from the aliased column.
// Data choice: one alias per column, chosen from the set most likely in
// practice, so a regression in any alias fails a distinct assertion; the four
// cable-end aliases come from four different sources.
func TestParse_HeaderAliases(t *testing.T) {
	input := "Section,Label,Part Number,Parent Name,Rack_Position,Side,Bay,termination_a_device,a_port,Peer,side_b_name,Serial Number,MAC Address,Status,Role,Properties\n" +
		"connection,c1,hpe-3m-cat6-stp,rackA,7,Rear,GPU0,node1,iLO,sw1,1,SN1,aa:bb,Active,Mgmt,color=blue\n"

	rows, err := parseCSV(t, input)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	want := []Row{{
		Line: 2, Kind: KindCable, Name: "c1", Model: "hpe-3m-cat6-stp", Parent: "rackA", U: 7, Face: "rear", Slot: "GPU0",
		ADevice: "node1", APort: "iLO", BDevice: "sw1", BPort: "1", Serial: "SN1", MAC: "aa:bb", Status: "Active", Role: "Mgmt",
		Attributes: map[string]string{"color": "blue"},
	}}
	if !reflect.DeepEqual(rows, want) {
		t.Errorf("Parse() = %+v, want %+v", rows, want)
	}
}

// TestParse_ExtraColumns verifies Parse keeps unrecognized columns on
// Row.Extra by their original header name, omitting empty cells, and drops
// trailing unnamed header cells.
//
// Why it matters: quote IDs, prices and notes that sales keep beside the
// inventory columns must survive an import/export round trip untouched.
// Inputs: a header with a "Notes" column, a "UCID" column and two trailing
// empty header cells; two rows, one leaving Notes blank. Outputs: Extra maps
// holding only the non-empty values, nil when there are none.
// Data choice: the trailing empty header cells reproduce Excel's habit of
// saving stray columns.
func TestParse_ExtraColumns(t *testing.T) {
	input := "Kind,Name,Notes,UCID,,\n" +
		"rack,x1,first rack,1234567890-01,,\n" +
		"rack,x2,,,,\n"

	rows, err := parseCSV(t, input)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	if want := map[string]string{"Notes": "first rack", "UCID": "1234567890-01"}; !reflect.DeepEqual(rows[0].Extra, want) {
		t.Errorf("rows[0].Extra = %#v, want %#v", rows[0].Extra, want)
	}
	if rows[1].Extra != nil {
		t.Errorf("rows[1].Extra = %#v, want nil", rows[1].Extra)
	}
}

// TestParse_HeaderErrors verifies Parse rejects headers with no Kind column,
// two columns meaning the same thing, duplicate extra columns, or an unnamed
// interior column.
//
// Why it matters: each of these would otherwise make cell values land in the
// wrong field silently; failing at the header names the exact columns.
// Inputs: five headers, each with a single data row. Outputs: errors whose
// text names the offending column(s).
// Data choice: "Slot" and "Bay" collide only through the alias table, proving
// the check runs on canonical names rather than raw strings; "Peer" and
// "B Device" prove the legacy cable spelling maps onto the new column.
func TestParse_HeaderErrors(t *testing.T) {
	tests := []struct {
		name    string
		header  string
		wantMsg string
	}{
		{name: "no kind", header: "Name,Model", wantMsg: "no Kind column"},
		{name: "alias collision", header: "Kind,Slot,Bay", wantMsg: `"Slot" and "Bay" both mean Slot`},
		{name: "legacy cable alias", header: "Kind,Peer,B Device", wantMsg: `"Peer" and "B Device" both mean B Device`},
		{name: "duplicate extra", header: "Kind,Notes,Notes", wantMsg: `duplicate column "Notes"`},
		{name: "unnamed interior", header: "Kind,,Name", wantMsg: "column 2 is unnamed"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parseCSV(t, tt.header+"\nrack,a,b\n")
			if err == nil || !strings.Contains(err.Error(), tt.wantMsg) {
				t.Errorf("Parse() error = %v, want containing %q", err, tt.wantMsg)
			}
		})
	}
}

// TestParse_RowErrors verifies Parse reports every malformed row in one pass
// with its line number, and returns no rows when any row is bad.
//
// Why it matters: a spreadsheet user should see all problems at once rather
// than fixing one, re-running, and finding the next.
// Inputs: a sheet with one valid row followed by an unknown kind, a
// non-numeric U, malformed attributes, and a value beyond the header.
// Outputs: nil rows and an error naming lines 3, 4, 5 and 6 with the cause.
// Data choice: line 2 is valid to prove good rows do not mask bad ones and
// that partial results are withheld.
func TestParse_RowErrors(t *testing.T) {
	input := "Kind,Name,U,Attributes\n" +
		"rack,x1,,\n" +
		"widget,thing,,\n" +
		"device,n1,thirty-four,\n" +
		"cable,c1,,color blue\n" +
		"device,n2,3,,stray\n"

	rows, err := parseCSV(t, input)
	if rows != nil {
		t.Errorf("Parse() rows = %+v, want nil on error", rows)
	}
	if err == nil {
		t.Fatal("Parse() error = nil, want joined row errors")
	}

	for _, want := range []string{
		`line 3: unknown kind "widget"`,
		`line 4: rack unit "thirty-four" is not a whole number`,
		`line 5: attribute "color blue" must be key=value`,
		`line 6: value "stray" in column 5 has no header`,
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("Parse() error missing %q; got:\n%v", want, err)
		}
	}
}

// TestParse_Leniencies verifies Parse skips blank rows, tolerates short rows,
// lowercases Kind and Face, accepts kind aliases, and leaves U at 0 when
// blank.
//
// Why it matters: these are the everyday differences between a hand-edited
// sheet and canonical output; none of them should be an error.
// Inputs: rows using "Connection", "IP Address" and "DEVICE" as kinds, a
// "Front" face, an all-empty row, and a row shorter than the header.
// Outputs: three rows with normalized kinds and face, blank row dropped.
// Data choice: "IP Address" contains a space so normalization of the kind
// value, not just the header, is exercised.
func TestParse_Leniencies(t *testing.T) {
	input := "Kind,Name,Parent,U,Face,Slot\n" +
		",,,,,\n" +
		"Connection,,node1,,,iLO\n" +
		"IP Address,10.0.0.1/24,node1\n" +
		"DEVICE,node1,rack1,34,Front,\n"

	rows, err := parseCSV(t, input)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	got := make([]Kind, len(rows))
	for i, r := range rows {
		got[i] = r.Kind
	}
	if want := []Kind{KindCable, KindIP, KindDevice}; !reflect.DeepEqual(got, want) {
		t.Fatalf("kinds = %v, want %v", got, want)
	}
	if rows[2].Face != "front" || rows[2].U != 34 || rows[1].U != 0 {
		t.Errorf("rows = %+v, want lowercase face, U 34, and U 0 for the short row", rows)
	}
}

// TestParse_QuotedComments verifies a comment line Excel re-saved as a quoted
// first cell, padded with empty columns, is still skipped.
//
// Why it matters: Excel quotes any cell holding a quote or the delimiter and
// pads every row to the header width, so a comment such as
// `# Cables ("bay/port")` comes back as `"# Cables (""bay/port"")",,,,` —
// no longer a line starting with '#', which is all the CSV reader skips.
// Inputs: an unquoted comment, a quoted one with doubled quotes and padding,
// and one data row. Outputs: exactly the data row.
// Data choice: the quoted comment is the one from the reference fixture that
// failed after a real Excel round trip.
func TestParse_QuotedComments(t *testing.T) {
	input := "Kind,Name,Model\n" +
		"# Racks,,\n" +
		"\"# Cables (one row per cable; a module port is \"\"bay/port\"\")\",,\n" +
		"rack,x1,r\n"

	rows, err := parseCSV(t, input)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if len(rows) != 1 || rows[0].Kind != KindRack || rows[0].Name != "x1" {
		t.Errorf("rows = %+v, want only the rack row", rows)
	}
}
