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
	"maps"
	"math"
	"slices"
	"testing"

	"github.com/Cray-HPE/cani/cmd/ccl/internal/lint"
)

// scored is a small repository with one of everything a scorecard shows: a
// test that skips (line 9) and draws a random identifier (line 10), a clean
// test file beside it, and a package of code with no tests.
func scored() map[string]string {
	files := skipping(1)
	files[demoTest] = testFile("func TestDemo(t *testing.T) {\n\tt.Skip()\n\t_ = uuid.New()\n\tt.Fail()\n}", "github.com/google/uuid")
	files["demo/clean_test.go"] = testFile("func TestClean(t *testing.T) {\n\tt.Fail()\n}")
	files["bare/bare.go"] = "package bare\n\nfunc Run() {}\n"
	return files
}

func TestScoreReadsTheCodeAndNeverFails(t *testing.T) {
	git := map[string]string{askMergeBase: mergeBaseSays, askBaseline: skipsLine + "3\n", askChanged: demoTest + "\x00", askUntracked: ""}
	cases := []struct {
		name     string
		baseline bool
		git      map[string]string
		ref      string
		wanted   []string
	}{
		{"a baseline and a base", true, git, baseRef, []string{
			"ccl scorecard\n    go         2 test(s) in 2 test file(s), 2 file(s) of code, 2 package(s)\n",
			"CC-11  F.I.R.S.T. Tests & Determinism (go)",
			"CC-01.1   strict    no new debt                              broken 2 finding(s) above the baseline",
			"CC-01.2   strict    gains are recorded                       broken 1 recorded finding(s) already paid off",
			"CC-01.3   advisory  recorded debt only shrinks               held   3 -> 3 finding(s) since origin/main",
			"CC-01.4   advisory  touched packages get cleaner             held   1 of 1 touched package(s) that carried findings carry fewer",
			"CC-11.S2  ratchet   no skipping                                  1     1  50.0",
			"CC-11.R4  ratchet   fixed identifiers                            1     1  50.0",
			"CC-11.T1  ratchet   code ships with tests                        1     1  50.0",
			"CC-11.F1  ratchet   no sleeping                                  0     0 100.0",
			"debt by package: 3 finding(s) in 2 package(s)", "        2  demo", "        1  bare",
		}},
		{"no baseline and no base", false, nil, "", []string{
			"n/a    no baseline at .ccl-baseline.txt yet",
			"n/a    pass -base <branch> to compare with where the change started",
		}},
		{"a base git does not know", true, map[string]string{}, baseRef, []string{
			"CC-01.3   advisory  recorded debt only shrinks               n/a    finding where HEAD left origin/main",
		}},
		{"a base from before there was a baseline", true, map[string]string{askMergeBase: mergeBaseSays, askChanged: demoTest + "\x00", askUntracked: ""}, baseRef, []string{
			"CC-01.3   advisory  recorded debt only shrinks               n/a    no baseline at origin/main yet",
			"CC-01.4   advisory  touched packages get cleaner             n/a    no package touched since origin/main carried findings",
		}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			office := newDesk(scored())
			if testCase.baseline {
				office = deskWithBaseline(scored(), skipsLine+"2\n")
			}
			office.git = testCase.git

			held, err := runScore(office.workspace(), options{Baseline: defaultBaseline, Base: testCase.ref, Top: defaultTop})

			if err != nil || !held {
				t.Errorf("held = %v, error = %v, want a score that holds", held, err)
			}
			assertOutput(t, office.out.String(), testCase.wanted, []string{"findings:"})
		})
	}
}

func TestScoreTellsAMoveFromNewDebt(t *testing.T) {
	files := skipping(0)
	files["demo/more_test.go"] = testFile("func TestMore(t *testing.T) {\n\tt.Skip()\n\tt.Fail()\n}")
	office := deskWithBaseline(files, "demo/old_test.go CC-11.S2 1\n")

	held, err := runScore(office.workspace(), options{Baseline: defaultBaseline, Top: defaultTop})

	if err != nil || !held {
		t.Errorf("held = %v, error = %v, want a score that never fails", held, err)
	}
	assertOutput(t, office.out.String(), []string{
		"CC-01.1   strict    no new debt                              held   0 finding(s) above the baseline",
		"CC-01.2   strict    gains are recorded                       broken 1 recorded finding(s) already paid off, " +
			"1 moved to another file of their package",
	}, nil)
}

func TestScoreListsTheFindingsAskedFor(t *testing.T) {
	skip := "    demo/demo_test.go:9: CC-11.S2 no skipping: t.Skip"
	random := "    demo/demo_test.go:10: CC-11.R4 fixed identifiers: uuid.New"
	untested := "    bare/bare.go:1: CC-11.T1 code ships with tests: package bare has no tests"
	cases := []struct {
		name     string
		only     string
		under    string
		wanted   []string
		unwanted []string
	}{
		{"what the baseline records", "", "", []string{"findings: 3", skip, random, untested}, nil},
		{"one criterion", lint.CritRandomIDs, "", []string{"findings: 1", random}, []string{skip, untested}},
		{"one group of criteria", "CC-11.S", "", []string{"findings: 1", skip}, []string{random, untested}},
		{"one directory", "", "bare/", []string{"findings: 1", untested}, []string{skip, random}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			office := newDesk(scored())
			opts := options{Baseline: defaultBaseline, Findings: true, Only: testCase.only, Under: testCase.under}

			held, err := runScore(office.workspace(), opts)

			if err != nil || !held {
				t.Errorf("held = %v, error = %v, want a score that holds", held, err)
			}
			assertOutput(t, office.out.String(), testCase.wanted, testCase.unwanted)
		})
	}
}

func TestRateScoresTheShareOfCleanFiles(t *testing.T) {
	listed := directive{Code: "CC-99", Criteria: []criterion{
		{ID: "A1", Group: "A", Weight: 3, Unit: testFiles},
		{ID: "A2", Group: "A", Weight: 1, Unit: testFiles},
		{ID: "B1", Group: "B", Weight: 2, Unit: codeFiles},
	}}
	reaches := map[string]reach{"A1": {Findings: 9, Files: 2}, "B1": {Findings: 1, Files: 1}}

	rated := rate(listed, reaches, scoring{Census: lint.Census{TestFiles: 10, CodeFiles: 4}})

	got := []float64{rated.Score}
	for _, group := range rated.Groups {
		got = append(got, group.Score)
		for _, rule := range group.Criteria {
			got = append(got, rule.Score)
		}
	}
	want := []float64{80, 85, 80, 100, 75, 75}
	if !slices.EqualFunc(got, want, func(a, b float64) bool { return math.Abs(a-b) < 1e-9 }) {
		t.Errorf("directive, then each group and its criteria = %v, want %v", got, want)
	}
	if rated.Groups[0].Criteria[0].Findings != 9 {
		t.Errorf("findings of A1 = %d, want 9", rated.Groups[0].Criteria[0].Findings)
	}
}

func TestRateLeavesOutWhatDoesNotCount(t *testing.T) {
	listed := directive{Code: "CC-99", Criteria: []criterion{
		{ID: "A1", Group: "A", Weight: 3, Unit: testFiles},
		{ID: "A2", Group: "A", Weight: 1, Unit: testFiles},
		{ID: "B1", Group: "B", Weight: 2, Unit: codeFiles},
	}}
	reaches := map[string]reach{"A1": {Findings: 9, Files: 2}, "B1": {Findings: 1, Files: 1}}
	population := lint.Census{TestFiles: 10, CodeFiles: 4}
	cases := []struct {
		name     string
		against  scoring
		wantWord string
	}{
		{"what the policy switches off", scoring{Census: population, Off: map[string]string{"A1": "why", "B1": "why"}}, wordOff},
		{"what the language does not read", scoring{Census: population, NA: map[string]string{"A1": "why", "B1": "why"}}, wordNotMeasured},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			rated := rate(listed, reaches, testCase.against)

			groupA, groupB := rated.Groups[0], rated.Groups[1]
			if rated.Score != 100 || groupA.Score != 100 || !groupA.On || groupB.On || groupB.word() != testCase.wantWord {
				t.Errorf("directive %v, group A %v (on %v), group B on %v and %q; want A2 alone to count, and B %s",
					rated.Score, groupA.Score, groupA.On, groupB.On, groupB.word(), testCase.wantWord)
			}
		})
	}
}

func TestCleanShareStaysWithinBounds(t *testing.T) {
	cases := []struct {
		name          string
		broken, units int
		want          float64
	}{
		{"nothing broken", 0, 10, 100},
		{"nothing to measure", 0, 0, 100},
		{"more broken than units", 12, 10, 0},
		{"a quarter broken", 1, 4, 75},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := cleanShare(testCase.broken, testCase.units); math.Abs(got-testCase.want) > 1e-9 {
				t.Errorf("cleanShare(%d, %d) = %v, want %v", testCase.broken, testCase.units, got, testCase.want)
			}
		})
	}
}

func TestReachCountsFindingsAndTheFilesThatHoldThem(t *testing.T) {
	findings := []lint.Finding{
		{Path: "a/a_test.go", Criterion: lint.CritSkip},
		{Path: "a/a_test.go", Criterion: lint.CritSkip},
		{Path: "b/b_test.go", Criterion: lint.CritSkip},
		{Path: "a/a_test.go", Criterion: lint.CritCannotFail},
	}

	reaches := reachByCriterion(findings)

	want := map[string]reach{lint.CritSkip: {Findings: 3, Files: 2}, lint.CritCannotFail: {Findings: 1, Files: 1}}
	if !maps.Equal(reaches, want) {
		t.Errorf("reach = %v, want %v", reaches, want)
	}
}
