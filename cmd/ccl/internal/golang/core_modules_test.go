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

package golang

import (
	"slices"
	"testing"
)

func TestParseManifestReadsWhatTheReadingNeeds(t *testing.T) {
	text := "module example.com/app // the app\r\n\ngo 1.27.0\ntoolchain go1.27.1\n\nignore ./web\nignore (\n\t\"node_modules\"\n\tdocs/site // built\n)\n" +
		"require (\n\texample.com/dep v1.0.0\n)\n"

	read := parseManifest(text)

	if read.Module != "example.com/app" || read.Go != "1.27.0" || !slices.Equal(read.Ignore, []string{"./web", "node_modules", "docs/site"}) {
		t.Errorf("read = %+v, want the module, its go line and its three ignore directives", read)
	}
}

func TestManifestIgnoresWhatItsDirectivesName(t *testing.T) {
	module := manifest{Ignore: []string{"./web", "node_modules", "docs/site"}}
	cases := []struct {
		dir  string
		want bool
	}{
		{"web", true},
		{"app/web", false},
		{"node_modules", true},
		{"ui/node_modules", true},
		{"ui/node_modules_old", false},
		{"docs/site", true},
		{"src/docs/site", true},
		{"site", false},
	}
	for _, testCase := range cases {
		t.Run(testCase.dir, func(t *testing.T) {
			ignored := module.ignores(testCase.dir)

			if ignored != testCase.want {
				t.Errorf("ignores(%q) = %v, want %v", testCase.dir, ignored, testCase.want)
			}
		})
	}
}
