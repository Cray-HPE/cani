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

import "testing"

func TestParseLongAndShortForms(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want string
	}{
		{"long space", []string{"--out", "x"}, "x"},
		{"long equals", []string{"--out=y"}, "y"},
		{"short space", []string{"-o", "z"}, "z"},
		{"short attached", []string{"-ow"}, "w"},
		{"short equals", []string{"-o=v"}, "v"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fs := &FlagSet{}
			out := fs.StringP("out", "o", "", "")
			fs.BoolP("a", "a", false, "")
			fs.BoolP("b", "b", false, "")
			if _, _, err := fs.parse(tc.args); err != nil {
				t.Fatalf("parse(%v) error = %v", tc.args, err)
			}
			if *out != tc.want {
				t.Errorf("out = %q, want %q", *out, tc.want)
			}
		})
	}
}

func TestParseCombinedBoolCluster(t *testing.T) {
	fs := &FlagSet{}
	a := fs.BoolP("a", "a", false, "")
	b := fs.BoolP("b", "b", false, "")
	if _, _, err := fs.parse([]string{"-ab"}); err != nil {
		t.Fatalf("parse error = %v", err)
	}
	if !*a || !*b {
		t.Fatalf("a=%v b=%v, want both true", *a, *b)
	}
	if _, _, err := fs.parse([]string{"-az"}); err == nil {
		t.Error("expected error for unknown shorthand z")
	}
}

func TestParseCountFlag(t *testing.T) {
	cases := []struct {
		args []string
		want int
	}{
		{[]string{"-V", "-V"}, 2},
		{[]string{"-VV"}, 2},
		{[]string{"--verbose=5"}, 5},
	}
	for _, tc := range cases {
		fs := &FlagSet{}
		v := fs.CountP("verbose", "V", "")
		if _, _, err := fs.parse(tc.args); err != nil {
			t.Fatalf("parse(%v) error = %v", tc.args, err)
		}
		if *v != tc.want {
			t.Errorf("parse(%v) count = %d, want %d", tc.args, *v, tc.want)
		}
	}
}

func TestParseSliceVsArray(t *testing.T) {
	fs := &FlagSet{}
	slice := fs.StringSlice("slice", []string{"default"}, "")
	array := fs.StringArray("array", []string{"default"}, "")
	args := []string{"--slice", "x,y", "--slice", "z", "--array", "x,y", "--array", "z"}
	if _, _, err := fs.parse(args); err != nil {
		t.Fatalf("parse error = %v", err)
	}
	if got := *slice; len(got) != 3 || got[0] != "x" || got[1] != "y" || got[2] != "z" {
		t.Errorf("slice = %v, want [x y z]", got)
	}
	if got := *array; len(got) != 2 || got[0] != "x,y" || got[1] != "z" {
		t.Errorf("array = %v, want [x,y z]", got)
	}
}

func TestChangedSemantics(t *testing.T) {
	fs := &FlagSet{}
	name := fs.String("name", "def", "")
	if fs.Changed("name") {
		t.Error("Changed should be false before parsing")
	}
	if *name != "def" {
		t.Errorf("default = %q, want def", *name)
	}
	if _, _, err := fs.parse([]string{"--name", "v"}); err != nil {
		t.Fatalf("parse error = %v", err)
	}
	if !fs.Changed("name") {
		t.Error("Changed should be true after parsing")
	}
}

func TestParseErrors(t *testing.T) {
	fs := &FlagSet{}
	fs.String("need", "", "")
	if _, _, err := fs.parse([]string{"--nope"}); err == nil {
		t.Error("expected unknown-flag error")
	}
	if _, _, err := fs.parse([]string{"--need"}); err == nil {
		t.Error("expected needs-argument error")
	}
}

func TestParseDoubleDashTerminator(t *testing.T) {
	fs := &FlagSet{}
	flag := fs.Bool("flag", false, "")
	pos, _, err := fs.parse([]string{"--flag", "--", "--not-a-flag", "x"})
	if err != nil {
		t.Fatalf("parse error = %v", err)
	}
	if !*flag {
		t.Error("--flag should be set")
	}
	if len(pos) != 2 || pos[0] != "--not-a-flag" || pos[1] != "x" {
		t.Errorf("positionals = %v, want [--not-a-flag x]", pos)
	}
}
