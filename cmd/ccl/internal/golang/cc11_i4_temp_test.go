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
	"strconv"
	"strings"
	"testing"

	"github.com/Cray-HPE/cani/cmd/ccl/internal/lint"
)

func TestSharedTempSpaceIsFound(t *testing.T) {
	longPath := sharedTempRoots[0] + "/" + strings.Repeat("a", 60)
	cases := []struct {
		name    string
		imports []string
		body    string
		want    []string
	}{
		{"temp dir by default", []string{"os"}, inTest(`_, _ = os.MkdirTemp("", "demo")`),
			[]string{lint.CritSharedTemp + " os.MkdirTemp in the shared temp directory"}},
		{"temp file by default", []string{"os"}, inTest(`_, _ = os.CreateTemp("", "demo")`),
			[]string{lint.CritSharedTemp + " os.CreateTemp in the shared temp directory"}},
		{"under the test's own directory", []string{"os"}, inTest(`_, _ = os.MkdirTemp(t.TempDir(), "demo")`), nil},
		{"under a directory it names", []string{"os"}, inTest(`_, _ = os.MkdirTemp("scratch", "demo")`), nil},
		{"asks for the shared directory", []string{"os"}, inTest("_ = os.TempDir()"), []string{lint.CritSharedTemp + " os.TempDir"}},
		{"a path under it", nil, inTest(`_ = "/tmp/cani/inventory.json"`), []string{lint.CritSharedTemp + ` "/tmp/cani/inventory.json"`}},
		{"the directory itself", nil, inTest(`_ = "/var/tmp"`), []string{lint.CritSharedTemp + ` "/var/tmp"`}},
		{"only starts like it", nil, inTest(`_ = "/tmpfile"`), nil},
		{"a long path is clipped", nil, inTest("_ = " + strconv.Quote(longPath)),
			[]string{lint.CritSharedTemp + " " + strconv.Quote(longPath[:shownPath-1]+"…")}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			files := map[string]string{demoTest: testFile(testCase.body, testCase.imports...)}

			assertFindings(t, files, testCase.want)
		})
	}
}
