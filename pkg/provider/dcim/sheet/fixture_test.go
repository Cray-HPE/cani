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
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

const fixtureDir = "../../../../testdata/fixtures/dcim"

// loadFixture reads and parses a sheet from testdata/fixtures/dcim.
func loadFixture(t *testing.T, name string) ([]Row, error) {
	t.Helper()
	f, err := os.Open(filepath.Join(fixtureDir, name))
	if err != nil {
		t.Fatalf("open fixture %s: %v", name, err)
	}
	defer f.Close()
	table, err := ReadCSV(f)
	if err != nil {
		return nil, err
	}
	return Parse(table)
}

// canonical strips source line numbers and sorts rows by content so two
// sheets with the same objects compare equal regardless of row order.
func canonical(rows []Row) []Row {
	out := make([]Row, len(rows))
	for i, r := range rows {
		r.Line = 0
		out[i] = r
	}
	slices.SortFunc(out, func(a, b Row) int {
		return strings.Compare(strings.Join(a.Fields(), "\x00"), strings.Join(b.Fields(), "\x00"))
	})
	return out
}

// TestFixture_Datacenter verifies the reference datacenter fixture parses
// into the documented mix of kinds and that the row-shuffled copy yields the
// same objects.
//
// Why it matters: dcim.csv is the canonical example for docs, specs
// and later transform tests; shuffled.csv is the executable claim that row
// order carries no meaning.
// Inputs: dcim.csv and shuffled.csv. Outputs: 36 rows with the
// expected per-kind counts, and identical canonical row sets.
// Data choice: counts mirror the legacy example dcim.csv it was ported from,
// with the brace-expanded HSN connection expanded into two cable rows, a
// NIC module added so one cable ends on a module-owned port, an interface
// role and a custom field added so the catalog shows both, and the hmn
// VLAN with its prefix and three addresses added so the sheet shows IPAM.
func TestFixture_Datacenter(t *testing.T) {
	rows, err := loadFixture(t, "dcim.csv")
	if err != nil {
		t.Fatalf("dcim.csv: %v", err)
	}

	counts := map[Kind]int{}
	for _, r := range rows {
		counts[r.Kind]++
	}
	want := map[Kind]int{
		KindRole: 4, KindStatus: 2, KindCustomField: 1, KindLocation: 5, KindRack: 2,
		KindDevice: 6, KindModule: 4, KindInterface: 2, KindCable: 5,
		KindVLAN: 1, KindPrefix: 1, KindIP: 3,
	}
	if !reflect.DeepEqual(counts, want) {
		t.Errorf("kind counts = %v, want %v", counts, want)
	}

	shuffled, err := loadFixture(t, "shuffled.csv")
	if err != nil {
		t.Fatalf("shuffled.csv: %v", err)
	}
	if !reflect.DeepEqual(canonical(shuffled), canonical(rows)) {
		t.Error("shuffled.csv parses to a different row set than dcim.csv")
	}
}

// TestFixture_RoundTrip verifies Parse -> ToTable -> WriteCSV -> ReadCSV ->
// Parse reproduces the same rows, and that a second write is byte-identical
// to the first.
//
// Why it matters: lossless round trip is a hard requirement of the format;
// the exported sheet is what sales and engineers keep editing.
// Inputs: dcim.csv. Outputs: an equal canonical row set after one trip
// and identical bytes after two writes.
// Data choice: the fixture has quoted attribute values, blank names and
// every DCIM kind, so it covers the cells most likely to drift.
func TestFixture_RoundTrip(t *testing.T) {
	rows, err := loadFixture(t, "dcim.csv")
	if err != nil {
		t.Fatalf("dcim.csv: %v", err)
	}

	var first bytes.Buffer
	if err := WriteCSV(&first, ToTable(rows)); err != nil {
		t.Fatalf("WriteCSV() error = %v", err)
	}
	table, err := ReadCSV(bytes.NewReader(first.Bytes()))
	if err != nil {
		t.Fatalf("ReadCSV(exported) error = %v", err)
	}
	again, err := Parse(table)
	if err != nil {
		t.Fatalf("Parse(exported) error = %v", err)
	}
	if !reflect.DeepEqual(canonical(again), canonical(rows)) {
		t.Error("re-parsed export differs from original rows")
	}

	var second bytes.Buffer
	if err := WriteCSV(&second, ToTable(again)); err != nil {
		t.Fatalf("WriteCSV() second error = %v", err)
	}
	if !bytes.Equal(first.Bytes(), second.Bytes()) {
		t.Errorf("second export differs from first:\n%s\n---\n%s", first.String(), second.String())
	}
}

// TestFixture_Others verifies the remaining fixtures behave as their names
// promise: the sales-subset and IPAM sheets parse, and the two bad sheets fail
// with errors that point at the problem.
//
// Why it matters: functional specs and later transform tests rely on these
// fixtures; pinning their shape here catches accidental edits.
// Inputs: minimal.csv, ipam.csv, bad_header.csv, bad_rows.csv. Outputs: 4
// and 11 rows respectively; a "no Kind column" error; an error naming lines
// 4, 5 and 6.
// Data choice: minimal.csv uses only the seven sales-facing columns, proving
// the other seven are optional.
func TestFixture_Others(t *testing.T) {
	if rows, err := loadFixture(t, "minimal.csv"); err != nil || len(rows) != 4 {
		t.Errorf("minimal.csv = %d rows, %v; want 4 rows, nil", len(rows), err)
	}
	if rows, err := loadFixture(t, "ipam.csv"); err != nil || len(rows) != 11 {
		t.Errorf("ipam.csv = %d rows, %v; want 11 rows, nil", len(rows), err)
	}

	if _, err := loadFixture(t, "bad_header.csv"); err == nil || !strings.Contains(err.Error(), "no Kind column") {
		t.Errorf("bad_header.csv error = %v, want no-Kind-column error", err)
	}

	_, err := loadFixture(t, "bad_rows.csv")
	if err == nil {
		t.Fatal("bad_rows.csv error = nil, want row errors")
	}
	for _, want := range []string{"line 4:", "line 5:", "line 6:"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("bad_rows.csv error missing %q; got:\n%v", want, err)
		}
	}
}
