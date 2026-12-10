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
