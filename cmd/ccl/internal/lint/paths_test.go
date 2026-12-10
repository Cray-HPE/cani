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

package lint

import "testing"

func TestWithinKeepsAReadingToItsPaths(t *testing.T) {
	cases := []struct {
		name  string
		paths []string
		path  string
		want  bool
	}{
		{"no paths is the whole root", nil, "spec/a_spec.sh", true},
		{"the root by name", []string{"."}, "spec/a_spec.sh", true},
		{"a file under a path", []string{"spec"}, "spec/functional/a_spec.sh", true},
		{"a path that is a file", []string{"spec/spec_helper.sh"}, "spec/spec_helper.sh", true},
		{"a sibling whose name starts the same", []string{"spec"}, "specs/a_spec.sh", false},
		{"under none of the paths", []string{"spec/functional", "spec/edge"}, "spec/integration/a_spec.sh", false},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := Within(testCase.paths, testCase.path); got != testCase.want {
				t.Errorf("Within(%q, %q) = %v, want %v", testCase.paths, testCase.path, got, testCase.want)
			}
		})
	}
}

func TestTowardEntersWhatLeadsToAPath(t *testing.T) {
	paths := []string{"spec/functional"}
	cases := []struct {
		name string
		dir  string
		want bool
	}{
		{"the root", ".", true},
		{"a directory that holds the path", "spec", true},
		{"the path", "spec/functional", true},
		{"a directory under the path", "spec/functional/support", true},
		{"a directory elsewhere", "pkg", false},
		{"a sibling whose name starts the same", "spec/func", false},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := Toward(paths, testCase.dir); got != testCase.want {
				t.Errorf("Toward(%q, %q) = %v, want %v", paths, testCase.dir, got, testCase.want)
			}
		})
	}
}
