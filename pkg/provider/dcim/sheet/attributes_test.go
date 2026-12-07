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

// TestParseAttributes verifies ParseAttributes reads key=value pairs with
// case-insensitive keys, quoted values, and comma-bearing values.
//
// Why it matters: the Attributes column carries every long-tail field (cable
// color, content types, VLAN IDs), so a lenient, predictable parser is what
// keeps the header fixed at 14 columns.
// Inputs: an empty string, a typical cable attribute set with odd spacing and
// mixed-case keys, a comma-separated content_types value, and a double-quoted
// value containing ';' and an escaped quote. Outputs: the expected maps.
// Data choice: each case isolates one leniency rule; the quoted case proves a
// free-text description survives the ';' separator.
func TestParseAttributes(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  map[string]string
	}{
		{name: "empty is nil", input: "", want: nil},
		{
			name:  "spacing and key case",
			input: "  Color = blue ;length=3;; LENGTH_UNIT=m ",
			want:  map[string]string{"color": "blue", "length": "3", "length_unit": "m"},
		},
		{
			name:  "commas stay inside a value",
			input: "content_types=dcim.device,dcim.rack; description=x=y",
			want:  map[string]string{"content_types": "dcim.device,dcim.rack", "description": "x=y"},
		},
		{
			name:  "quoted value keeps semicolon and quote",
			input: `description="a; ""b"""; vid=10`,
			want:  map[string]string{"description": `a; "b"`, "vid": "10"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseAttributes(tt.input)
			if err != nil {
				t.Fatalf("ParseAttributes(%q) error = %v", tt.input, err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ParseAttributes(%q) = %#v, want %#v", tt.input, got, tt.want)
			}
		})
	}
}

// TestParseAttributes_Errors verifies ParseAttributes rejects pairs without
// '=', empty keys, duplicate keys, and unbalanced quotes.
//
// Why it matters: a silently dropped attribute would lose data on import;
// naming the offending fragment lets a spreadsheet user fix it.
// Inputs: four malformed strings. Outputs: errors whose text names the
// problem fragment.
// Data choice: "color blue" mirrors the bad_rows fixture; the duplicate case
// uses differing key case to prove the check runs after normalization.
func TestParseAttributes_Errors(t *testing.T) {
	tests := []struct {
		input   string
		wantMsg string
	}{
		{input: "color blue", wantMsg: `"color blue" must be key=value`},
		{input: "=blue", wantMsg: `"=blue" must be key=value`},
		{input: "color=blue; Color=red", wantMsg: `"color" given twice`},
		{input: `description="unterminated`, wantMsg: "unclosed quote"},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			_, err := ParseAttributes(tt.input)
			if err == nil || !strings.Contains(err.Error(), tt.wantMsg) {
				t.Errorf("ParseAttributes(%q) error = %v, want containing %q", tt.input, err, tt.wantMsg)
			}
		})
	}
}

// TestFormatAttributes verifies FormatAttributes sorts keys, quotes only
// values that need it, and round-trips through ParseAttributes.
//
// Why it matters: export output must be byte-stable so a re-exported sheet
// diffs cleanly, and every exported value must be readable back.
// Inputs: a nil map and a map whose values include a plain string, a value
// with ';' and '"', and a value with a trailing space. Outputs: "" for nil,
// a sorted quoted string, and an equal map after re-parsing.
// Data choice: keys are given out of order to prove sorting; the trailing
// space would otherwise be trimmed away on parse.
func TestFormatAttributes(t *testing.T) {
	if got := FormatAttributes(nil); got != "" {
		t.Errorf("FormatAttributes(nil) = %q, want empty", got)
	}

	attrs := map[string]string{
		"vid":         "10",
		"description": `a; "b"`,
		"color":       "blue ",
	}
	got := FormatAttributes(attrs)
	want := `color="blue "; description="a; ""b"""; vid=10`
	if got != want {
		t.Errorf("FormatAttributes() = %q, want %q", got, want)
	}

	back, err := ParseAttributes(got)
	if err != nil {
		t.Fatalf("ParseAttributes(FormatAttributes()) error = %v", err)
	}
	if !reflect.DeepEqual(back, attrs) {
		t.Errorf("round trip = %#v, want %#v", back, attrs)
	}
}
