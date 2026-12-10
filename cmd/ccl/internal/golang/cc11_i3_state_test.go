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

// demoState is the production file of package demo: the package-level state
// its tests can change.
const demoState = "package demo\n\nvar registry = map[string]int{}\n\nvar counter int\n\nvar limit = new(int)\n\nfunc Run() {}\n"

func TestPackageStateMustBePutBack(t *testing.T) {
	notPutBack := func(names ...string) []string {
		var findings []string
		for _, name := range names {
			findings = append(findings, lint.CritPackageState+" "+name+" changed and not put back")
		}
		return findings
	}
	cases := []struct {
		name    string
		imports []string
		body    string
		want    []string
	}{
		{"swaps a variable of another package", []string{"os"},
			inTest("os.Stdout = pipe\n\trun()\n\tos.Stdout = original"), notPutBack("os.Stdout")},
		{"restores in a defer", []string{"os"},
			inTest("original := os.Stdout\n\tdefer func() { os.Stdout = original }()\n\tos.Stdout = pipe"), nil},
		{"restores in a Cleanup", []string{"os"},
			inTest("original := os.Stdout\n\tt.Cleanup(func() { os.Stdout = original })\n\tos.Stdout = pipe"), nil},
		{"writes into a map of its package", nil, inTest(`registry["a"] = 1`), notPutBack("registry")},
		{"deletes from a map of its package", nil, inTest(`delete(registry, "a")`), notPutBack("registry")},
		{"counts in a variable of its package", nil, inTest("counter++"), notPutBack("counter")},
		{"writes a field of another package's variable", []string{"example.com/config"},
			inTest("config.Current.Verbose = true"), notPutBack("config.Current")},
		{"writes through a pointer of its package", nil, inTest("*limit = 3"), notPutBack("limit")},
		{"writes to what a call returns", nil, inTest("lookup().count = 1"), nil},
		{"a local of the same name", nil, inTest("registry := map[string]int{}\n\tregistry[\"a\"] = 1"), nil},
		{"a local declared with var", nil, inTest("var counter int\n\tcounter = 2"), nil},
		{"a loop variable of the same name", nil, inTest("for _, counter := range []int{1} {\n\t\tcounter++\n\t}"), nil},
		{"only reads", nil, inTest(`_ = registry["a"]`), nil},
		{"the blank identifier", nil, "var _ = registry\n\n" + inTest("_ = len(registry)"), nil},
		{"several at once", []string{"os"},
			inTest("counter = 1\n\tregistry = nil\n\tos.Stdout = nil\n\tos.Stderr = nil\n\tos.Args = nil"),
			notPutBack("counter", "registry", "os.Stdout", "os.Stderr", "os.Args")},
		{"a local type of the same name", nil, inTest("type counter int\n\tvar total counter\n\t_ = total"), nil},
		{"a variable it changes twice", nil, inTest("counter = 1\n\tcounter = 2"), notPutBack("counter")},
		{"changed before a local of the same name", nil,
			inTest("counter = 1\n\tfor _, counter := range []int{1} {\n\t\t_ = counter\n\t}"), notPutBack("counter")},
		{"restores with a closure it defers by name", []string{"os"},
			inTest("original := os.Stdout\n\trestore := func() { os.Stdout = original }\n\tdefer restore()\n\tos.Stdout = pipe"), nil},
		{"restores with a closure it hands to Cleanup", []string{"os"},
			inTest("original := os.Stdout\n\tvar restore = func() { os.Stdout = original }\n\tt.Cleanup(restore)\n\tos.Stdout = pipe"), nil},
		{"calls a setter of another package", []string{"log"}, inTest("log.SetOutput(pipe)"),
			notPutBack("what log.SetOutput sets")},
		{"undoes a setter in a defer", []string{"log"},
			inTest("log.SetFlags(0)\n\tdefer log.SetFlags(log.LstdFlags)"), nil},
		{"sets the package up in init", nil, "func init() {\n\tregistry = map[string]int{\"a\": 1}\n}" + "\n\n" + inTest("_ = 0"), nil},
		{"sets the package up in TestMain", []string{"os"},
			"func TestMain(m *testing.M) {\n\tcounter = 1\n\tos.Exit(m.Run())\n}" + "\n\n" + inTest("_ = 0"), nil},
		{"a helper TestMain calls is judged as any other", []string{"os"},
			"func TestMain(m *testing.M) {\n\tsetup()\n\tos.Exit(m.Run())\n}\n\nfunc setup() {\n\tcounter = 1\n}" + "\n\n" + inTest("_ = 0"), notPutBack("counter")},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			files := map[string]string{"demo/demo.go": demoState, demoTest: testFile(testCase.body, testCase.imports...)}

			assertFindings(t, files, testCase.want)
		})
	}
}

func TestHelpersRestoreForTheirCallers(t *testing.T) {
	const swap = `func swap(t *testing.T) {
	old := registry
	registry = map[string]int{}
	t.Cleanup(func() { registry = old })
}`
	const writes = `func TestDemo(t *testing.T) {
	swap(t)
	registry["a"] = 1
	t.Fail()
}`
	registryLeft := []string{lint.CritPackageState + " registry changed and not put back"}
	cases := []struct {
		name    string
		body    string
		helpers string
		want    []string
	}{
		{"one call away", swap + "\n\n" + writes, "", nil},
		{"two calls away", swap + "\n\nfunc setup(t *testing.T) {\n\tswap(t)\n}\n\n" + `func TestDemo(t *testing.T) {
	setup(t)
	registry["a"] = 1
	t.Fail()
}`, "", nil},
		{"two calls away, helpers written after the test", `func TestDemo(t *testing.T) {
	setup(t)
	registry["a"] = 1
	t.Fail()
}

func setup(t *testing.T) {
	swap(t)
}` + "\n\n" + swap, "", nil},
		{"in another file of the package", writes, swap, nil},
		{"a helper that restores something else", `func swap(t *testing.T) {
	old := counter
	counter = 0
	t.Cleanup(func() { counter = old })
}` + "\n\n" + writes, "", registryLeft},
		{"a helper that returns its restore", `func swapRegistry() func() {
	old := registry
	registry = map[string]int{}
	return func() { registry = old }
}

func TestDemo(t *testing.T) {
	defer swapRegistry()()
	registry["a"] = 1
	t.Fail()
}`, "", nil},
		{"a helper that only changes", `func reset() {
	clear(registry)
}

func TestDemo(t *testing.T) {
	reset()
	t.Fail()
}`, "", registryLeft},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			files := map[string]string{"demo/demo.go": demoState, demoTest: testFile(testCase.body)}
			if testCase.helpers != "" {
				files["demo/helpers_test.go"] = testFile(testCase.helpers)
			}

			assertFindings(t, files, testCase.want)
		})
	}
}
