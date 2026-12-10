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
	"testing"

	"github.com/Cray-HPE/cani/cmd/ccl/internal/lint"
)

func TestSkipsAreFound(t *testing.T) {
	cases := []struct {
		name string
		body string
		want []string
	}{
		{"skips", inTest(`t.Skip("not today")`), []string{lint.CritSkip + " t.Skip"}},
		{"the other ways to skip", inTest(`t.Skipf("no %s", name)` + "\n\tt.SkipNow()"),
			[]string{lint.CritSkip + " t.Skipf", lint.CritSkip + " t.SkipNow"}},
		{"in a subtest, under another name", inTest(`t.Run("case", func(tt *testing.T) { tt.Skip() })`),
			[]string{lint.CritSkip + " tt.Skip"}},
		{"in a helper", "func needsGit(t *testing.T) {\n\tt.Skip(\"no git\")\n}", []string{lint.CritSkip + " t.Skip"}},
		{"a Skip that is not a test's", inTest("scanner.Skip()"), nil},
		{"a T of another package", "func helper(t *mock.T) {\n\tt.Skip()\n}", nil},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			files := map[string]string{demoTest: testFile(testCase.body)}

			assertFindings(t, files, testCase.want)
		})
	}
}
