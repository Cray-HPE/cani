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
	"errors"
	"reflect"
	"strings"
	"testing"
	"testing/iotest"
)

// TestReadCSV_ExcelArtefacts verifies ReadCSV accepts a byte-order mark, CRLF
// line endings, a semicolon delimiter, comment and blank lines, padding
// whitespace, and ragged rows, while keeping true source line numbers.
//
// Why it matters: the sheet is edited in Excel by non-engineers; every one of
// these artefacts appears in real saves and must not break an import.
// Inputs: one hand-built byte string exercising all artefacts at once.
// Outputs: a trimmed header, two records with Line 4 and 5, and untouched
// ragged field counts.
// Data choice: the semicolon locale is the common European Excel default;
// lines 2-3 are skipped so line numbers prove FieldPos, not a record counter.
func TestReadCSV_ExcelArtefacts(t *testing.T) {
	input := "\xef\xbb\xbfKind; Name ;U\r\n# comment\r\n\r\nrack; x1 ;\r\ndevice;n1;34;\r\n"

	got, err := ReadCSV(strings.NewReader(input))
	if err != nil {
		t.Fatalf("ReadCSV() error = %v", err)
	}

	want := &Table{
		Header: []string{"Kind", "Name", "U"},
		Records: []Record{
			{Line: 4, Fields: []string{"rack", "x1", ""}},
			{Line: 5, Fields: []string{"device", "n1", "34", ""}},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ReadCSV() = %+v, want %+v", got, want)
	}
}

// TestReadCSV_QuotedCommentAboveHeader verifies a comment line that a
// spreadsheet has quoted, placed above the header, is skipped like an
// unquoted one, and that its prose does not choose the delimiter.
//
// Why it matters: a cabling work order carries its ticket text as a comment
// on line 1; Excel quotes that line when it contains a quote or a comma, and
// the file came back unreadable ("header has no Kind column").
// Inputs: a quoted comment holding quotes and three semicolons above a
// comma-delimited header, then a blank line, then one record. Outputs: the
// header Kind, Name, Status and one record on line 4.
// Data choice: three semicolons against two header commas prove the comment
// is excluded from delimiter detection, not merely from the records.
func TestReadCSV_QuotedCommentAboveHeader(t *testing.T) {
	input := "\"# WO-1042 - ports show \"\"Unknown adapter\"\"; reseat; replace; confirm\"\r\nKind,Name,Status\r\n\r\ncable,WO-1,Planned\r\n"

	got, err := ReadCSV(strings.NewReader(input))
	if err != nil {
		t.Fatalf("ReadCSV() error = %v", err)
	}
	want := &Table{
		Header:  []string{"Kind", "Name", "Status"},
		Records: []Record{{Line: 4, Fields: []string{"cable", "WO-1", "Planned"}}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ReadCSV() = %+v, want %+v", got, want)
	}
}

// TestReadCSV_TabDelimiter verifies ReadCSV detects a tab-delimited sheet.
//
// Why it matters: "Save as Text (tab delimited)" is the other common Excel
// export; commas inside quoted cells must not sway the detection.
// Inputs: a two-line tab-delimited string whose data row contains a comma.
// Outputs: three header columns and a data field holding the comma intact.
// Data choice: the header has two tabs and zero commas, so tab wins the count.
func TestReadCSV_TabDelimiter(t *testing.T) {
	input := "Kind\tName\tAttributes\nrole\tr1\tcontent_types=dcim.device,dcim.rack\n"

	got, err := ReadCSV(strings.NewReader(input))
	if err != nil {
		t.Fatalf("ReadCSV() error = %v", err)
	}

	if len(got.Header) != 3 || got.Records[0].Fields[2] != "content_types=dcim.device,dcim.rack" {
		t.Errorf("ReadCSV() = %+v, want tab-split header and comma kept in field", got)
	}
}

// TestReadCSV_LeadingSpaceIsNotTakenForADelimiter verifies an empty cell of a
// tab-delimited sheet stays a cell of its own, and that a quoted cell after
// a comma and a space is still read as quoted.
//
// Why it matters: a tab is white space as well as a delimiter. A reader that
// trims leading space takes the tabs around an empty cell for it, and every
// later value moves one column to the left, so a Status is read as a Parent.
// A comma-delimited sheet needs that trimming, or a hand-typed space before
// a quoted list splits the list at its commas.
// Inputs: a tab-delimited location row with an empty Parent and a padded
// Name; a comma-delimited role row with a space before a quoted Attributes
// cell. Outputs: each value under its own column, trimmed and unquoted.
// Data choice: one empty cell before a filled one is the smallest row that
// shifts, and the quoted list is the one cell of a sheet that needs quotes.
func TestReadCSV_LeadingSpaceIsNotTakenForADelimiter(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{"tab-delimited empty cell", "Kind\tName\tModel\tParent\tStatus\nlocation\t DC1 \tdc\t\tActive\n",
			[]string{"location", "DC1", "dc", "", "Active"}},
		{"space before a quoted cell", "Kind,Name,Attributes\nrole,r1, \"content_types=dcim.device,dcim.rack\"\n",
			[]string{"role", "r1", "content_types=dcim.device,dcim.rack"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ReadCSV(strings.NewReader(tt.input))
			if err != nil {
				t.Fatalf("ReadCSV() error = %v", err)
			}
			if len(got.Records) != 1 || !reflect.DeepEqual(got.Records[0].Fields, tt.want) {
				t.Errorf("ReadCSV() records = %+v, want one with fields %q", got.Records, tt.want)
			}
		})
	}
}

// TestReadCSV_Errors verifies ReadCSV rejects input without a header row and
// surfaces reader failures.
//
// Why it matters: an empty or unreadable file must fail before the transform
// runs, with a message that says why.
// Inputs: an empty string, a comments-only file, and a reader that fails.
// Outputs: errors mentioning the header or the reader's message.
// Data choice: comments-only proves the header check happens after comment
// skipping rather than on raw byte length.
func TestReadCSV_Errors(t *testing.T) {
	for _, input := range []string{"", "# only a comment\n\n"} {
		if _, err := ReadCSV(strings.NewReader(input)); err == nil || !strings.Contains(err.Error(), "header row") {
			t.Errorf("ReadCSV(%q) error = %v, want header-row error", input, err)
		}
	}

	_, err := ReadCSV(iotest.ErrReader(errors.New("disk on fire")))
	if err == nil || !strings.Contains(err.Error(), "disk on fire") {
		t.Errorf("ReadCSV(failing reader) error = %v, want wrapped reader error", err)
	}
}

// TestWriteCSV verifies WriteCSV emits comma-delimited, LF-terminated output
// with quoting only where a field needs it, and reports writer failures.
//
// Why it matters: export output is diffed in git and re-opened in Excel, so
// it must be byte-stable and standard.
// Inputs: a two-column table whose data field contains a comma; then the same
// table written to a failing writer. Outputs: the exact expected bytes; an
// error naming the writer failure.
// Data choice: the comma-bearing field is the minimal case that forces quotes.
func TestWriteCSV(t *testing.T) {
	table := &Table{
		Header:  []string{"Kind", "Name"},
		Records: []Record{{Line: 2, Fields: []string{"rack", "x,1"}}},
	}

	var buf bytes.Buffer
	if err := WriteCSV(&buf, table); err != nil {
		t.Fatalf("WriteCSV() error = %v", err)
	}
	if want := "Kind,Name\nrack,\"x,1\"\n"; buf.String() != want {
		t.Errorf("WriteCSV() = %q, want %q", buf.String(), want)
	}

	err := WriteCSV(failWriter{}, table)
	if err == nil || !strings.Contains(err.Error(), "no space") {
		t.Errorf("WriteCSV(failing writer) error = %v, want wrapped writer error", err)
	}
}

type failWriter struct{}

func (failWriter) Write([]byte) (int, error) { return 0, errors.New("no space") }
