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

func TestCallsAreJudgedByTheirShape(t *testing.T) {
	cases := []struct {
		name    string
		imports []string
		body    string
		want    []string
	}{
		{"a bare receive from time.After", []string{"time"}, inTest("<-time.After(time.Millisecond)"),
			[]string{lint.CritSleep + " a bare receive from time.After"}},
		{"a wait bounded under select", []string{"time"},
			inTest("select {\n\tcase <-done:\n\tcase <-time.After(time.Second):\n\t}"), nil},
		{"a bare receive from a timer", []string{"time"}, inTest("timer := time.NewTimer(time.Millisecond)\n\t<-timer.C"),
			[]string{lint.CritSleep + " a bare receive from a timer"}},
		{"a bare receive from a timer made in place", []string{"time"}, inTest("<-time.NewTimer(time.Millisecond).C"),
			[]string{lint.CritSleep + " a bare receive from a timer"}},
		{"a bare receive from a channel of its own", nil, inTest("<-done"), nil},
		{"a bare receive from another C", nil, inTest("<-clock.C"), nil},
		{"a bare receive from a clock that is not time", nil, inTest("<-fake.After(1)"), nil},
		{"the print builtin", nil, inTest(`println("x")`), []string{lint.CritSideChannel + " println"}},
		{"printing to a stream of the process", []string{"fmt", "os"}, inTest(`fmt.Fprintln(os.Stderr, "x")`),
			[]string{lint.CritSideChannel + " fmt.Fprintln to os.Stderr"}},
		{"printing to a buffer", []string{"fmt"}, inTest(`fmt.Fprintln(buffer, "x")`), nil},
		{"quick left to its own source", []string{"testing/quick"}, inTest("_ = quick.Check(property, nil)"),
			[]string{lint.CritRandom + " quick.Check with no source of its own"}},
		{"quick with a configuration", []string{"testing/quick"}, inTest("_ = quick.Check(property, config)"), nil},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			files := map[string]string{demoTest: testFile(testCase.body, testCase.imports...)}

			assertFindings(t, files, testCase.want)
		})
	}
}
