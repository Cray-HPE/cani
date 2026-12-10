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

func TestParseRefusesFlagTokenAsValue(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want string
	}{
		{"long then long", []string{"--name", "--status"}, "flag needs an argument: --name"},
		{"long then long equals", []string{"--name", "--status=true"}, "flag needs an argument: --name"},
		{"long then short", []string{"--name", "-s"}, "flag needs an argument: --name"},
		{"long then help", []string{"--name", "--help"}, "flag needs an argument: --name"},
		{"short then long", []string{"-n", "--status"}, "flag needs an argument: -n"},
		{"short then short help", []string{"-n", "-h"}, "flag needs an argument: -n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange.
			fs := &FlagSet{}
			fs.StringP("name", "n", "", "")
			fs.BoolP("status", "s", false, "")

			// Act.
			_, _, err := fs.parse(tc.args)

			// Assert.
			if err == nil || err.Error() != tc.want {
				t.Fatalf("parse(%v) error = %v, want %q", tc.args, err, tc.want)
			}
			if fs.Changed("name") {
				t.Error("Changed(name) = true, want false")
			}
		})
	}
}

func TestParseAcceptsDashValuesThatAreNotFlags(t *testing.T) {
	cases := []struct {
		name  string
		args  []string
		check func(name string, offset int) bool
	}{
		{"negative int", []string{"--offset", "-1"}, func(_ string, o int) bool { return o == -1 }},
		{"unregistered short", []string{"--name", "-x"}, func(n string, _ int) bool { return n == "-x" }},
		{"unregistered long", []string{"--name", "--not-a-flag"}, func(n string, _ int) bool { return n == "--not-a-flag" }},
		{"bare double dash", []string{"--name", "--"}, func(n string, _ int) bool { return n == "--" }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange.
			fs := &FlagSet{}
			name := fs.String("name", "", "")
			offset := fs.Int("offset", 0, "")

			// Act.
			_, _, err := fs.parse(tc.args)

			// Assert.
			if err != nil {
				t.Fatalf("parse(%v) error = %v", tc.args, err)
			}
			if !tc.check(*name, *offset) {
				t.Errorf("parse(%v) stored name=%q offset=%d", tc.args, *name, *offset)
			}
		})
	}
}
