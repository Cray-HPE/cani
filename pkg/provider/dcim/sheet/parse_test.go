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
