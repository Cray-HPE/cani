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
	"cmp"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/Cray-HPE/cani/cmd/ccl/internal/lint"
)

// The criteria of CC-11 that only a run of the tests shows, as the probe
// judges them: CC-11.I5 passes in any order, CC-11.R5 same verdict every run,
// CC-11.F4 inside the time budget. A test that never passes, and a package
// that breaks outside any test, are red: they fail whatever the order, so
// they say nothing about it, and the probe reports them apart.

// shownTests is how many tests a heading lists before it counts the rest.
const shownTests = 15

// Layouts of the probe report, in the columns of the scorecard.
const (
	probeRow = "    %-9s %-9s %-40s %5d %5.1f  %s\n"
	testRow  = "        %s %s: %s\n"
)

// probeCheck is one criterion the probe judges: which tests break it, what a
// test that does so did, and what is said of each one listed.
type probeCheck struct {
	Criterion string
	What      func(budget time.Duration) string
	Breaks    func(runs testRuns, budget time.Duration) bool
	Note      func(runs testRuns) string
}

// probeChecks lists the criteria the probe judges, in the order it prints
// them. A test whose verdict changes between runs breaks both CC-11.I5 and
// CC-11.R5: the stream does not say whether the order or chance changed it.
func probeChecks() []probeCheck {
	return []probeCheck{
		{critAnyOrder, func(time.Duration) string { return "passed in one run and failed in another" },
			func(r testRuns, _ time.Duration) bool { return r.Passed > 0 && r.Failed > 0 },
			func(r testRuns) string { return fmt.Sprintf("failed %d of %d run(s)", r.Failed, r.runs()) }},
		{critSameVerdict, func(time.Duration) string { return "ended in more than one way" },
			func(r testRuns, _ time.Duration) bool { return r.endings() > 1 },
			func(r testRuns) string {
				return fmt.Sprintf("passed %d, failed %d, skipped %d", r.Passed, r.Failed, r.Skipped)
			}},
		{critTimeBudget, func(budget time.Duration) string { return "slower than " + budget.String() },
			func(r testRuns, budget time.Duration) bool { return r.Slowest > budget.Seconds() },
			func(r testRuns) string { return fmt.Sprintf("%.2fs", r.Slowest) }},
	}
}

// probeReport is what a run of the tests says about CC-11.
type probeReport struct {
	Tests      int
	Packages   int
	FewestRuns int
	MostRuns   int
	Breaking   map[string][]testRuns // the tests that break each criterion
	Failing    []testRuns            // red: failed and never passed
	Skipped    []testRuns            // skipped in at least one run
	Broken     []string              // red: packages that failed with no failing test to show for it
}

// report sorts the tests of a run under the criteria they break.
func (r *testRun) report(budget time.Duration) probeReport {
	report := probeReport{Tests: len(r.tests), Packages: len(r.packages), Breaking: map[string][]testRuns{}}
	failedIn := map[string]bool{}
	for _, key := range slices.Sorted(maps.Keys(r.tests)) {
		runs := *r.tests[key]
		report.file(runs, budget)
		failedIn[runs.Package] = failedIn[runs.Package] || runs.Failed > 0
	}
	for _, name := range slices.Sorted(maps.Keys(r.packages)) {
		if r.packages[name] && !failedIn[name] {
			report.Broken = append(report.Broken, name)
		}
	}
	slices.SortStableFunc(report.Breaking[critTimeBudget], func(a, b testRuns) int { return cmp.Compare(b.Slowest, a.Slowest) })
	return report
}

// file puts a test under every heading it belongs to.
func (p *probeReport) file(runs testRuns, budget time.Duration) {
	if count := runs.runs(); count > 0 {
		p.FewestRuns = min(cmp.Or(p.FewestRuns, count), count)
		p.MostRuns = max(p.MostRuns, count)
	}
	for _, check := range probeChecks() {
		if check.Breaks(runs, budget) {
			p.Breaking[check.Criterion] = append(p.Breaking[check.Criterion], runs)
		}
	}
	if runs.Failed > 0 && runs.Passed == 0 {
		p.Failing = append(p.Failing, runs)
	}
	if runs.Skipped > 0 {
		p.Skipped = append(p.Skipped, runs)
	}
}

// print writes the report, with package paths shortened by the module prefix.
func (p probeReport) print(out io.Writer, module string, budget time.Duration) {
	fmt.Fprintf(out, "ccl probe: %d test(s) in %d package(s), %s each\n", p.Tests, p.Packages, p.runsEach())
	lister := testLister{out: out, module: module}
	for _, check := range probeChecks() {
		p.printRow(out, check.Criterion, len(p.Breaking[check.Criterion]), check.What(budget))
		lister.list(p.Breaking[check.Criterion], check.Note)
	}
	fmt.Fprintf(out, "    %d test(s) skipped while running; %s lists where the source skips\n", len(p.Skipped), lint.CritSkip)
	lister.list(p.Skipped, func(t testRuns) string { return fmt.Sprintf("skipped %d of %d run(s)", t.Skipped, t.runs()) })
	for _, test := range p.Failing {
		fmt.Fprintf(out, "ccl: FAILING %s %s: failed %d of %d run(s) and passed in none\n",
			strings.TrimPrefix(test.Package, module), test.Name, test.Failed, test.runs())
	}
	for _, name := range p.Broken {
		fmt.Fprintf(out, "ccl: BROKEN %s failed outside any test: a build error, a panic or a timeout\n",
			strings.TrimPrefix(name, module))
	}
}

// runsEach says how many runs the stream holds of each test.
func (p probeReport) runsEach() string {
	if p.FewestRuns == p.MostRuns {
		return fmt.Sprintf("%d run(s)", p.MostRuns)
	}
	return fmt.Sprintf("%d to %d run(s)", p.FewestRuns, p.MostRuns)
}

func (p probeReport) printRow(out io.Writer, id string, broken int, what string) {
	rule, _ := criterionByID(id)
	fmt.Fprintf(out, probeRow, id, rule.Enforce, rule.Title, broken, cleanShare(broken, p.Tests), what)
}

// verdict judges each strict criterion of the run, and reports whether all
// of them held.
func (p probeReport) verdict(out io.Writer, budget time.Duration) bool {
	held := true
	for _, check := range probeChecks() {
		if rule, _ := criterionByID(check.Criterion); rule.Enforce == strict {
			held = judge(out, check.Criterion, len(p.Breaking[check.Criterion]), "test(s) "+check.What(budget)) && held
		}
	}
	return held
}

// red is the error of a run with red in it, or nil when it has none.
func (p probeReport) red() error {
	if len(p.Failing)+len(p.Broken) == 0 {
		return nil
	}
	return fmt.Errorf("%d test(s) never passed and %d package(s) failed outside any test: "+
		"the probe judges tests that pass, so fix those and probe again", len(p.Failing), len(p.Broken))
}

// testLister prints the tests under a heading of the report.
type testLister struct {
	out    io.Writer
	module string
}

func (l testLister) list(tests []testRuns, note func(testRuns) string) {
	for _, test := range tests[:min(shownTests, len(tests))] {
		fmt.Fprintf(l.out, testRow, strings.TrimPrefix(test.Package, l.module), test.Name, note(test))
	}
	if len(tests) > shownTests {
		fmt.Fprintf(l.out, "        and %d more\n", len(tests)-shownTests)
	}
}
