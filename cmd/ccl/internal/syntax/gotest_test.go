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

import "testing"

func TestTestingTypeNamesTheTypesThatCarryAVerdict(t *testing.T) {
	cases := []struct {
		name    string
		imports string
		param   string
		want    string
	}{
		{"a pointer to T", `"testing"`, "*testing.T", "T"},
		{"the interface TB", `"testing"`, "testing.TB", "TB"},
		{"a benchmark", `"testing"`, "*testing.B", "B"},
		{"a fuzz target", `"testing"`, "*testing.F", "F"},
		{"package testing under another name", `tt "testing"`, "*tt.T", "T"},
		{"a type of package testing that carries no verdict", `"testing"`, "*testing.M", ""},
		{"a T of another package", `testing "example.com/fake"`, "*testing.T", ""},
		{"a type of no package", `"testing"`, "int", ""},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			file := parseFile(t, "package demo\n\nimport "+testCase.imports+"\n\nfunc run(x "+testCase.param+") {}\n")
			imports := ImportNames(file)
			param := firstFunc(t, file).Type.Params.List[0].Type

			got := TestingType(imports, param)

			if got != testCase.want {
				t.Errorf("TestingType = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestIsTestTellsATestFromWhatOnlyLooksLikeOne(t *testing.T) {
	cases := []struct {
		name string
		decl string
		want bool
	}{
		{"a test", "func TestRun(t *testing.T) {}", true},
		{"a test with nothing after Test", "func Test(t *testing.T) {}", true},
		{"a test that does not name its parameter", "func TestRun(*testing.T) {}", true},
		{"a lower-case letter after Test", "func Testing(t *testing.T) {}", false},
		{"a benchmark named as a test", "func TestRun(b *testing.B) {}", false},
		{"a second parameter", "func TestRun(t *testing.T, n int) {}", false},
		{"two names for the parameter", "func TestRun(a, b *testing.T) {}", false},
		{"a method", "func (s suite) TestRun(t *testing.T) {}", false},
		{"no body", "func TestRun(t *testing.T)", false},
		{"a helper", "func assertRun(t *testing.T) {}", false},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			file := parseFile(t, "package demo\n\nimport \"testing\"\n\n"+testCase.decl+"\n")
			imports := ImportNames(file)
			decl := firstFunc(t, file)

			got := IsTest(imports, decl)

			if got != testCase.want {
				t.Errorf("IsTest = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestRunsAsAppliesTheRuleOfTheGoTool(t *testing.T) {
	cases := []struct {
		name   string
		prefix string
		want   bool
	}{
		{"TestRun", "Test", true},
		{"Test", "Test", true},
		{"Test_run", "Test", true},
		{"Testing", "Test", false},
		{"BenchmarkRun", "Benchmark", true},
		{"ExampleRun_twice", "Example", true},
		{"Examples", "Example", false},
		{"FuzzRun", "Test", false},
	}
	for _, testCase := range cases {
		t.Run(testCase.name+" as "+testCase.prefix, func(t *testing.T) {
			got := RunsAs(testCase.name, testCase.prefix)

			if got != testCase.want {
				t.Errorf("RunsAs = %v, want %v", got, testCase.want)
			}
		})
	}
}
