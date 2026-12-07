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

// TestLayout_WritesTheColumnsOfTheHeaderGiven verifies rows are laid out
// under the header given and no other: a canonical column by its name, an
// extra one as written, in the header's order, blank where a row has no
// value.
//
// Why it matters: a slice is a sheet with some of the columns. The cells
// must land under the right header whatever columns were left out, or an
// import would read a serial as a parent.
// Inputs: a device row and a module row, the device with an Owner column
// of its own; a header of Kind, Name, Slot, Serial and Owner. Outputs: two
// records with those five cells in that order, lines 2 and 3, the module's
// Owner blank and the device's Slot blank.
// Data choice: the header skips columns between the ones it keeps, and
// ends with an extra column only one row has.
func TestLayout_WritesTheColumnsOfTheHeaderGiven(t *testing.T) {
	rows := []Row{
		{Kind: KindDevice, Name: "n1", Model: "hpe-xd670", Parent: "x1", U: 10, Serial: "S-1", Extra: map[string]string{"Owner": "ops"}},
		{Kind: KindModule, Name: "n1-nic", Parent: "n1", Slot: "PCIe 9", Serial: "S-2"},
	}
	header := []string{ColKind, ColName, ColSlot, ColSerial, "Owner"}

	table := Layout(rows, header)

	want := []Record{
		{Line: 2, Fields: []string{"device", "n1", "", "S-1", "ops"}},
		{Line: 3, Fields: []string{"module", "n1-nic", "PCIe 9", "S-2", ""}},
	}
	if !reflect.DeepEqual(table.Header, header) || !reflect.DeepEqual(table.Records, want) {
		t.Errorf("table = %q %+v, want %q %+v", table.Header, table.Records, header, want)
	}
}

// TestRow_KeepLeavesOnlyTheCellsNamed verifies Keep returns the row with
// its kind, its line and the cells under the columns named, canonical or
// extra, and every other cell blank.
//
// Why it matters: a slice writes for each row the cells that find it and
// the ones asked for. A cell that came along uninvited is a statement the
// import acts on: an address row's Parent without its Slot is refused, and
// a device row's Parent without its U moves the device.
// Inputs: a row with every canonical cell and two extra columns filled,
// kept under Name, U, Attributes, one of the extra columns and a column
// the row does not have; then kept under every canonical column. Outputs:
// a row with its kind, line, name, U, attributes and that extra column,
// and nothing else; the row it was made from is unchanged; under every
// canonical column, the row without its extra columns.
// Data choice: every cell is filled with a value of its own, so a cell
// kept by mistake, or copied to another column, would show.
func TestRow_KeepLeavesOnlyTheCellsNamed(t *testing.T) {
	row := Row{
		Line: 7, Kind: KindDevice, Name: "n1", Model: "hpe-xd670", Parent: "x1", U: 10, Face: "front", Slot: "Bay 1",
		ADevice: "a", APort: "p1", BDevice: "b", BPort: "p2", Serial: "S-1", MAC: "aa:bb:cc:dd:ee:01", Namespace: "tenant-a", Status: "Active", Role: "Compute",
		Attributes: map[string]string{"asset_tag": "A-1"}, Extra: map[string]string{"Owner": "ops", "Ticket": "T-1"},
	}
	before := row

	kept := row.Keep([]string{ColName, ColU, ColAttributes, "Owner", "Absent"})

	want := Row{Line: 7, Kind: KindDevice, Name: "n1", U: 10, Attributes: map[string]string{"asset_tag": "A-1"}, Extra: map[string]string{"Owner": "ops"}}
	if !reflect.DeepEqual(kept, want) {
		t.Errorf("Keep = %+v, want %+v", kept, want)
	}
	if !reflect.DeepEqual(row, before) {
		t.Errorf("Keep changed the row it was called on: %+v", row)
	}

	every := row
	every.Extra = nil
	if got := row.Keep(Columns); !reflect.DeepEqual(got, every) {
		t.Errorf("Keep under every canonical column = %+v, want each cell where it was and no extra column: %+v", got, every)
	}
}

// TestCanonicalColumn verifies a header name is resolved to the canonical
// column it means, by the names an import accepts, and that a name that
// means none is reported as such.
//
// Why it matters: the export's --columns flag takes the names people type,
// and must mean by them what the import means, so "position" asks for the
// column that the import reads "position" as.
// Inputs: "U", "position", "Part Number", "mac_address", and "Owner".
// Outputs: U, U, Model and MAC, each found; Owner not found.
// Data choice: a canonical name, two aliases with other spelling and
// punctuation, and a team's own column.
func TestCanonicalColumn(t *testing.T) {
	for name, want := range map[string]string{"U": ColU, "position": ColU, "Part Number": ColModel, "mac_address": ColMAC} {
		if got, ok := CanonicalColumn(name); !ok || got != want {
			t.Errorf("CanonicalColumn(%q) = %q, %v; want %q", name, got, ok, want)
		}
	}
	if got, ok := CanonicalColumn("Owner"); ok {
		t.Errorf("CanonicalColumn(Owner) = %q, want no canonical column", got)
	}
}

// TestMissingColumns verifies the canonical columns a header lacks are
// returned in the order of a full sheet, whatever names the header gives
// the ones it has, and that a full header lacks none.
//
// Why it matters: a sheet is taken as the whole inventory only when it has
// every column, and the refusal names the ones it lacks. A header that
// calls U "Position" has that column.
// Inputs: a header of Kind, Name, "Position", "mac address" and a column
// of a team's own; then the canonical header. Outputs: every other
// canonical column, in order; then none.
// Data choice: two columns under an alias and one that is not canonical at
// all.
func TestMissingColumns(t *testing.T) {
	got := MissingColumns([]string{"Kind", "Name", "Position", "mac address", "Owner"})
	want := []string{ColModel, ColParent, ColFace, ColSlot, ColADevice, ColAPort, ColBDevice, ColBPort, ColSerial, ColNamespace, ColStatus, ColRole, ColAttributes}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("MissingColumns = %q, want %q", got, want)
	}
	if got := MissingColumns(Columns); len(got) != 0 {
		t.Errorf("MissingColumns of the canonical header = %q, want none", got)
	}
}
