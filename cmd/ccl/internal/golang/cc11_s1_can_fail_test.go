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

func TestTestsThatCannotFailAreFound(t *testing.T) {
	cases := []struct {
		name string
		body string
		want []string
	}{
		{"calls the code and checks nothing", `func TestQuiet(t *testing.T) {
	run()
}`, []string{lint.CritCannotFail + " TestQuiet has no way to fail"}},
		{"only logs", `func TestLogs(t *testing.T) {
	t.Log(run())
}`, []string{lint.CritCannotFail + " TestLogs has no way to fail"}},
		{"fails directly", `func TestDirect(t *testing.T) {
	if run() != 1 {
		t.Errorf("run() = %d, want 1", run())
	}
}`, nil},
		{"hands t to a helper", `func TestHelper(t *testing.T) {
	check(t, run())
}`, nil},
		{"fails in a subtest", `func TestSub(t *testing.T) {
	t.Run("case", func(t *testing.T) {
		t.Fatal("no")
	})
}`, nil},
		{"a subtest that checks nothing", `func TestSubQuiet(t *testing.T) {
	t.Run("case", func(t *testing.T) {
		run()
	})
}`, []string{lint.CritCannotFail + " TestSubQuiet has no way to fail"}},
		{"a subtest written elsewhere", `func TestNamed(t *testing.T) {
	t.Run("case", runCase)
}`, nil},
		{"the shortest name of a test", "func Test(t *testing.T) {}", []string{lint.CritCannotFail + " Test has no way to fail"}},
		{"lower case after Test", "func Testing(t *testing.T) {}", nil},
		{"TestMain", "func TestMain(m *testing.M) {}", nil},
		{"a method", "func (s *suite) TestRun(t *testing.T) {}", nil},
		{"a helper", "func helper(t *testing.T) {}", nil},
		{"a benchmark", "func BenchmarkRun(b *testing.B) {\n\trun()\n}", nil},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			files := map[string]string{demoTest: testFile(testCase.body)}

			assertFindings(t, files, testCase.want)
		})
	}
}
