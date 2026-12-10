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

package main

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// testEnd renders the line `go test -json` prints when a test, or a package
// when test is empty, ends.
func testEnd(action, pkg, test string, elapsed float64) string {
	return fmt.Sprintf(`{"Action":%q,"Package":%q,"Test":%q,"Elapsed":%g}`, action, pkg, test, elapsed)
}

func TestProbeJudgesARunOfTheTests(t *testing.T) {
	const pkg = "example.com/app/pkg/demo"
	steady := []string{testEnd("pass", pkg, "TestA", 0.01), testEnd("pass", pkg, "TestA", 0.01), testEnd("pass", pkg, "", 0.1)}
	flaky := []string{testEnd("pass", pkg, "TestB", 0), testEnd("fail", pkg, "TestB", 0), testEnd("fail", pkg, "", 0)}
	cases := []struct {
		name     string
		events   []string
		advisory bool
		wantHeld bool
		wantRed  bool
		wanted   []string
		unwanted []string
	}{
		{"steady", steady, false, true, false,
			[]string{"1 test(s) in 1 package(s), 2 run(s) each", "CC-11.I5  strict    passes in any order",
				"    0 100.0  passed in one run and failed in another"},
			[]string{"is broken", "BROKEN", "FAILING"}},
		{"passes in one run and fails in another", flaky, false, false, false,
			[]string{"pkg/demo TestB: failed 1 of 2 run(s)", "pkg/demo TestB: passed 1, failed 1, skipped 0",
				"CC-11.I5 passes in any order is broken: 1 test(s) passed in one run and failed in another",
				"CC-11.R5 same verdict every run is broken: 1 test(s) ended in more than one way"},
			[]string{"BROKEN", "FAILING", "advisory run"}},
		{"reported, not enforced", flaky, true, true, false,
			[]string{"CC-11.I5 passes in any order is broken", "advisory run: reported, not enforced"}, nil},
		{"fails in every run, whatever the order", []string{testEnd("fail", pkg, "TestB", 0), testEnd("fail", pkg, "TestB", 0)},
			false, false, true, []string{"ccl: FAILING pkg/demo TestB: failed 2 of 2 run(s) and passed in none"},
			[]string{"CC-11.I5 passes in any order is broken", "CC-11.R5 same verdict every run is broken"}},
		{"a package breaks outside any test", []string{testEnd("pass", pkg, "TestA", 0), testEnd("fail", pkg, "", 0)},
			false, false, true, []string{"BROKEN pkg/demo failed outside any test"}, []string{"is broken"}},
		{"slow", []string{testEnd("pass", pkg, "TestSlow", 1.5), testEnd("pass", pkg, "TestQuick", 1)}, false, true, false,
			[]string{"pkg/demo TestSlow: 1.50s", "    1  50.0  slower than 1s"}, []string{"TestQuick:", "is broken"}},
		{"skipped", []string{testEnd("skip", pkg, "TestLive", 0)}, false, true, false,
			[]string{"1 test(s) skipped while running", "pkg/demo TestLive: skipped 1 of 1 run(s)"}, []string{"is broken"}},
		{"runs that end early", []string{testEnd("pass", pkg, "TestA", 0), testEnd("pass", pkg, "TestA", 0), testEnd("pass", pkg, "TestB", 0)},
			false, true, false, []string{"2 test(s) in 1 package(s), 1 to 2 run(s) each"}, nil},
		{"subtests and noise", append([]string{"FAIL", "", testEnd("fail", pkg, "TestA/case", 0), testEnd("output", pkg, "TestA", 0)}, steady...),
			false, true, false, []string{"1 test(s) in 1 package(s), 2 run(s) each"}, []string{"TestA/case", "is broken"}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			office := newDesk(map[string]string{"go.mod": "module example.com/app\n\ngo 1.25\n"})
			office.stdin = strings.Join(testCase.events, "\n") + "\n"

			held, err := runProbe(office.workspace(), options{Budget: time.Second, Advisory: testCase.advisory})

			if (err != nil) != testCase.wantRed || held != testCase.wantHeld {
				t.Errorf("held = %v, error = %v; want held %v, an error %v", held, err, testCase.wantHeld, testCase.wantRed)
			}
			assertOutput(t, office.out.String(), testCase.wanted, testCase.unwanted)
		})
	}
}

func TestProbeNeedsARunToJudge(t *testing.T) {
	for _, stdin := range []string{"", "go: cannot find main module\n"} {
		office := newDesk(nil)
		office.stdin = stdin

		held, err := runProbe(office.workspace(), options{Budget: time.Second})

		if held || err == nil || !strings.Contains(err.Error(), "no test events") {
			t.Errorf("stdin %q: held = %v, error = %v, want an error about no test events", stdin, held, err)
		}
	}
}

func TestProbeListsTheWorstAndCountsTheRest(t *testing.T) {
	office := newDesk(nil)
	var events []string
	for index := range 20 {
		events = append(events, testEnd("pass", "demo", fmt.Sprintf("TestSlow%02d", index), float64(2+index)))
	}
	office.stdin = strings.Join(events, "\n")

	held, err := runProbe(office.workspace(), options{Budget: time.Second})

	if err != nil || !held {
		t.Errorf("held = %v, error = %v, want a run that held", held, err)
	}
	output := office.out.String()
	assertOutput(t, output, []string{"demo TestSlow19: 21.00s", "demo TestSlow05: 7.00s", "and 5 more"}, []string{"TestSlow04:"})
	if strings.Index(output, "TestSlow19") > strings.Index(output, "TestSlow05") {
		t.Errorf("slowest test is not listed first:\n%s", output)
	}
}

func TestProbeCountsASlowSubtestTowardItsTest(t *testing.T) {
	const pkg = "example.com/demo"
	office := newDesk(nil)
	office.stdin = strings.Join([]string{
		testEnd("pass", pkg, "TestTable/slow", 1.5),
		testEnd("pass", pkg, "TestTable", 0.01),
		testEnd("pass", pkg, "", 1.6),
	}, "\n")

	held, err := runProbe(office.workspace(), options{Budget: time.Second})

	if err != nil || !held {
		t.Errorf("held = %v, error = %v, want held: a slow test only advises", held, err)
	}
	assertOutput(t, office.out.String(), []string{"1 test(s) in 1 package(s)", "TestTable: 1.50s"}, []string{"TestTable/slow"})
}
