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

func TestSwallowedPanicsAreFound(t *testing.T) {
	swallowed := []string{lint.CritSwallowedPanic + " recover() in a function that cannot fail the test"}
	cases := []struct {
		name string
		body string
		want []string
	}{
		{"swallows the panic", inTest("defer func() { recover() }()\n\trun()"), swallowed},
		{"logs the panic", inTest(`defer func() {
		if caught := recover(); caught != nil {
			t.Log(caught)
		}
	}()
	run()`), swallowed},
		{"fails without the panic", inTest(`defer func() {
		if recover() == nil {
			t.Error("no panic")
		}
	}()
	run()`), nil},
		{"a helper that swallows", `func quietly(run func()) {
	defer func() { recover() }()
	run()
}`, swallowed},
		{"a helper that fails the test", `func mustPanic(t *testing.T, run func()) {
	defer func() {
		if recover() == nil {
			t.Fatal("no panic")
		}
	}()
	run()
}`, nil},
		{"a local named recover", inTest("recover := func() {}\n\trecover()"), nil},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			files := map[string]string{demoTest: testFile(testCase.body)}

			assertFindings(t, files, testCase.want)
		})
	}
}
