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
	"testing"
)

// TestParseKind verifies ParseKind accepts every canonical kind regardless of
// case and punctuation, maps the legacy and spelled-out aliases, and rejects
// anything else.
//
// Why it matters: Kind is the one mandatory column; a value a spreadsheet
// user would reasonably type must resolve, and a typo must be caught.
// Inputs: each kind in Kinds, the two aliases in several spellings, and two
// invalid values. Outputs: the matching Kind with ok=true, or ok=false.
// Data choice: "IP_Address" and "Connection " cover both normalization rules
// (punctuation removal, trimming) on the alias path.
func TestParseKind(t *testing.T) {
	for _, k := range Kinds {
		if got, ok := ParseKind(" " + string(k) + " "); !ok || got != k {
			t.Errorf("ParseKind(%q) = %q, %v; want %q, true", k, got, ok, k)
		}
	}

	aliases := map[string]Kind{"Connection ": KindCable, "IP_Address": KindIP, "ip-address": KindIP}
	for in, want := range aliases {
		if got, ok := ParseKind(in); !ok || got != want {
			t.Errorf("ParseKind(%q) = %q, %v; want %q, true", in, got, ok, want)
		}
	}

	for _, in := range []string{"", "widget", "devices"} {
		if got, ok := ParseKind(in); ok {
			t.Errorf("ParseKind(%q) = %q, true; want ok=false", in, got)
		}
	}
}

// TestRow_Fields verifies Fields renders a Row in Columns order, writing a
// blank for U 0 and a formatted attribute string.
//
// Why it matters: Fields is the single point where export decides what a
// cell says; its column order must match Columns exactly.
// Inputs: a fully populated cable row and a zero-U rack row. Outputs: two
// 17-element slices with the expected cell values.
// Data choice: the cable row populates every column at once so a misplaced
// field shows up as a specific wrong cell rather than a length mismatch.
func TestRow_Fields(t *testing.T) {
	cable := Row{
		Kind: KindCable, Name: "c1", Model: "hpe-3m-cat6-stp", Parent: "rackA", U: 7, Face: "front", Slot: "GPU0",
		ADevice: "node1", APort: "iLO", BDevice: "sw1", BPort: "1", Serial: "SN1", MAC: "aa:bb", Namespace: "tenant-a", Status: "Active", Role: "Mgmt",
		Attributes: map[string]string{"length": "3", "color": "blue"},
	}
	want := []string{"cable", "c1", "hpe-3m-cat6-stp", "rackA", "7", "front", "GPU0", "node1", "iLO", "sw1", "1", "SN1", "aa:bb", "tenant-a", "Active", "Mgmt", "color=blue; length=3"}
	if got := cable.Fields(); !reflect.DeepEqual(got, want) {
		t.Errorf("Fields() = %q, want %q", got, want)
	}
	if len(want) != len(Columns) {
		t.Fatalf("test expects %d fields but Columns has %d", len(want), len(Columns))
	}

	rack := Row{Kind: KindRack, Name: "x1"}
	if got := rack.Fields(); got[4] != "" || got[16] != "" {
		t.Errorf("Fields() U/Attributes = %q/%q, want blanks", got[4], got[16])
	}
}

// TestToTable verifies ToTable emits the canonical header followed by the
// sorted union of extra columns, fills missing extras with blanks, and numbers
// records from line 2.
//
// Why it matters: export must be deterministic and lossless for columns cani
// does not own, or a sales sheet round trip would scramble or drop them.
// Inputs: two rows whose Extra maps hold different, unsorted keys. Outputs: a
// 19-column header ending "Notes, UCID" and records padded with "".
// Data choice: each row carries one key the other lacks, so both the union
// and the blank-fill are exercised.
func TestToTable(t *testing.T) {
	rows := []Row{
		{Kind: KindRack, Name: "x1", Extra: map[string]string{"UCID": "u-1"}},
		{Kind: KindRack, Name: "x2", Extra: map[string]string{"Notes": "spare"}},
	}

	got := ToTable(rows)

	wantHeader := append(append([]string{}, Columns...), "Notes", "UCID")
	if !reflect.DeepEqual(got.Header, wantHeader) {
		t.Errorf("Header = %q, want %q", got.Header, wantHeader)
	}
	if len(got.Records) != 2 || got.Records[0].Line != 2 || got.Records[1].Line != 3 {
		t.Fatalf("Records = %+v, want two records on lines 2 and 3", got.Records)
	}
	if r := got.Records[0].Fields; r[17] != "" || r[18] != "u-1" {
		t.Errorf("Records[0] extras = %q, want [\"\" \"u-1\"]", r[17:])
	}
	if r := got.Records[1].Fields; r[17] != "spare" || r[18] != "" {
		t.Errorf("Records[1] extras = %q, want [\"spare\" \"\"]", r[17:])
	}
}
