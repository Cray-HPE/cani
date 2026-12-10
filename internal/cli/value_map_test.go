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
package cli

import (
	"maps"
	"strings"
	"testing"
)

func TestStringToStringCollectsPairs(t *testing.T) {
	// Arrange.
	fs := &FlagSet{}
	fs.StringToString("metadata", nil, "")

	// Act.
	_, _, err := fs.parse([]string{"--metadata", "owner=ops", "--metadata", "note=a=b", "--metadata", "owner=net"})

	// Assert.
	if err != nil {
		t.Fatalf("parse: unexpected error: %v", err)
	}
	got, err := fs.GetStringToString("metadata")
	if err != nil {
		t.Fatalf("GetStringToString: unexpected error: %v", err)
	}
	want := map[string]string{"owner": "net", "note": "a=b"}
	if !maps.Equal(got, want) {
		t.Errorf("pairs = %v, want %v", got, want)
	}
	flag := fs.Lookup("metadata")
	if s := flag.Value.String(); s != "[note=a=b,owner=net]" {
		t.Errorf("String() = %q, want %q", s, "[note=a=b,owner=net]")
	}
	if typ := flag.Value.Type(); typ != "stringToString" {
		t.Errorf("Type() = %q, want %q", typ, "stringToString")
	}
}

func TestStringToStringDefaultAndUnset(t *testing.T) {
	// Arrange.
	fs := &FlagSet{}
	fs.StringToString("metadata", nil, "")
	fs.StringToString("labels", map[string]string{"tier": "gold"}, "")

	// Act.
	unset, _ := fs.GetStringToString("metadata")
	before, _ := fs.GetStringToString("labels")
	_, _, err := fs.parse([]string{"--labels", "env=prod"})
	after, _ := fs.GetStringToString("labels")

	// Assert.
	if unset != nil {
		t.Errorf("unset flag = %v, want nil", unset)
	}
	if !maps.Equal(before, map[string]string{"tier": "gold"}) {
		t.Errorf("default = %v, want tier=gold", before)
	}
	if err != nil {
		t.Fatalf("parse: unexpected error: %v", err)
	}
	if !maps.Equal(after, map[string]string{"env": "prod"}) {
		t.Errorf("after parse = %v, want the default replaced by env=prod", after)
	}
}

func TestStringToStringRejectsMalformedPairs(t *testing.T) {
	cases := []struct {
		pair string
		want string
	}{
		{"bogus", "expected key=value"},
		{"=orphan", "expected key=value"},
		{"=", "expected key=value"},
		{"--status=Active", `key "--status" looks like a flag`},
	}
	for _, tc := range cases {
		t.Run(tc.pair, func(t *testing.T) { checkRejectedPair(t, tc.pair, tc.want) })
	}
}

// checkRejectedPair parses one malformed --metadata pair and checks the error
// shape and that nothing was recorded.
func checkRejectedPair(t *testing.T, pair, want string) {
	t.Helper()
	// Arrange.
	fs := &FlagSet{}
	fs.StringToString("metadata", nil, "")

	// Act.
	_, _, err := fs.parse([]string{"--metadata=" + pair})

	// Assert.
	if err == nil {
		t.Fatalf("parse(%q): expected an error, got nil", pair)
	}
	prefix := `invalid argument "` + pair + `" for --metadata: `
	if !strings.HasPrefix(err.Error(), prefix) || !strings.Contains(err.Error(), want) {
		t.Errorf("error = %q, want prefix %q and %q", err, prefix, want)
	}
	if got, _ := fs.GetStringToString("metadata"); len(got) != 0 {
		t.Errorf("rejected value was recorded: %v", got)
	}
}

func TestGetStringToStringRejectsOtherTypes(t *testing.T) {
	// Arrange.
	fs := &FlagSet{}
	fs.StringArray("tag", nil, "")

	// Act.
	_, typeErr := fs.GetStringToString("tag")
	_, missingErr := fs.GetStringToString("nope")

	// Assert.
	if typeErr == nil || !strings.Contains(typeErr.Error(), "of type stringArray") {
		t.Errorf("type error = %v, want one naming stringArray", typeErr)
	}
	if missingErr == nil || !strings.Contains(missingErr.Error(), "not defined") {
		t.Errorf("missing error = %v, want the undefined-flag error", missingErr)
	}
}
