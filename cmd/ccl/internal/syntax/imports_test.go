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

package syntax

import (
	"maps"
	"testing"
)

func TestImportNamesGoesByTheNameAnImportIsUsedUnder(t *testing.T) {
	cases := []struct {
		name string
		spec string
		want map[string]string
	}{
		{"the last element of the path", `"path/filepath"`, map[string]string{"filepath": "path/filepath"}},
		{"the element before a major version", `"math/rand/v2"`, map[string]string{"rand": "math/rand/v2"}},
		{"the name the import is given", `clock "time"`, map[string]string{"clock": "time"}},
		{"a last element that only looks like a version", `"example.com/v2beta"`, map[string]string{"v2beta": "example.com/v2beta"}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			file := parseFile(t, "package demo\n\nimport "+testCase.spec+"\n")

			names := ImportNames(file)

			if !maps.Equal(names, testCase.want) {
				t.Errorf("names = %v, want %v", names, testCase.want)
			}
		})
	}
}
