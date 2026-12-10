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
	"slices"
	"strings"
	"testing"

	"github.com/Cray-HPE/cani/cmd/ccl/internal/lint"
)

func TestLedgerSurvivesTheBaselineFile(t *testing.T) {
	found := ledger{
		{Path: "b/b_test.go", Criterion: lint.CritSkip}:       1,
		{Path: "a/a_test.go", Criterion: lint.CritSkip}:       3,
		{Path: "a/a_test.go", Criterion: lint.CritCannotFail}: 2,
		{Path: "a/gone_test.go", Criterion: lint.CritSkip}:    0,
	}

	text := found.format()
	parsed, err := parseLedger(text)

	if err != nil {
		t.Fatalf("parseLedger: %v", err)
	}
	wantLines := "a/a_test.go CC-11.S1 2\na/a_test.go CC-11.S2 3\nb/b_test.go CC-11.S2 1\n"
	if text != baselineHeader+wantLines {
		t.Errorf("text ends %q, want %q", strings.TrimPrefix(text, baselineHeader), wantLines)
	}
	delete(found, entry{Path: "a/gone_test.go", Criterion: lint.CritSkip})
	if !maps.Equal(parsed, found) {
		t.Errorf("parsed = %v, want %v", parsed, found)
	}
}

func TestParseLedgerRejectsWhatItCannotTrust(t *testing.T) {
	cases := []struct {
		name string
		line string
		want string
	}{
		{"too few fields", "a/a_test.go 2", "want a path, a criterion and a count"},
		{"something after the count", "a/a_test.go CC-11.S2 2 extra", `count "extra" is not a positive number`},
		{"count is not a number", "a/a_test.go CC-11.S2 many", `count "many" is not a positive number`},
		{"count of zero", "a/a_test.go CC-11.S2 0", `count "0" is not a positive number`},
		{"recorded twice", "a/a_test.go CC-11.S2 1\na/a_test.go CC-11.S2 1", "is recorded twice"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			_, err := parseLedger("# a comment\n\n" + testCase.line + "\n")

			if err == nil || !strings.Contains(err.Error(), testCase.want) || !strings.Contains(err.Error(), "baseline line ") {
				t.Errorf("error = %v, want a baseline line error with %q", err, testCase.want)
			}
		})
	}
}

func TestParseLedgerReadsAroundComments(t *testing.T) {
	parsed, err := parseLedger("# header\n\n  a/a_test.go CC-11.S2 2 # a live-service gate\n")

	want := ledger{{Path: "a/a_test.go", Criterion: lint.CritSkip}: 2}
	if err != nil || !maps.Equal(parsed, want) {
		t.Errorf("parsed = %v, error = %v, want %v", parsed, err, want)
	}
}

func TestParseLedgerReadsTheLineEndingsOfWindows(t *testing.T) {
	text := strings.ReplaceAll(baselineHeader, "\n", "\r\n") + "a/a_test.go CC-11.S2 2\r\n"

	parsed, err := parseLedger(text)

	want := ledger{{Path: "a/a_test.go", Criterion: lint.CritSkip}: 2}
	if err != nil || !maps.Equal(parsed, want) {
		t.Errorf("parsed = %v, error = %v, want %v", parsed, err, want)
	}
}

func TestLedgerKeepsPathsWithSpacesAndHashes(t *testing.T) {
	found := ledger{
		{Path: "a/price list_test.go", Criterion: lint.CritSkip}: 1,
		{Path: "a/b#c_test.go", Criterion: lint.CritSleep}:       2,
	}

	parsed, err := parseLedger(found.format())

	if err != nil || !maps.Equal(parsed, found) {
		t.Errorf("parsed = %v, error = %v, want %v", parsed, err, found)
	}
}

func TestDriftsTellAMoveFromNewDebt(t *testing.T) {
	recorded := ledger{{Path: "a/old_test.go", Criterion: lint.CritSkip}: 2, {Path: "b/b_test.go", Criterion: lint.CritSkip}: 1}
	found := ledger{{Path: "a/new_test.go", Criterion: lint.CritSkip}: 2, {Path: "b/b_test.go", Criterion: lint.CritSkip}: 3}

	worse, moved, stale := drifts(found, recorded)

	got := []string{driftPaths(worse), driftPaths(moved), driftPaths(stale)}
	want := []string{"b/b_test.go", "a/new_test.go", "a/old_test.go"}
	if !slices.Equal(got, want) {
		t.Errorf("worse, moved, stale = %q, want %q", got, want)
	}
}

// driftPaths joins the paths of the lines of a drift.
func driftPaths(lines []drift) string {
	paths := make([]string, 0, len(lines))
	for _, line := range lines {
		paths = append(paths, line.Path)
	}
	return strings.Join(paths, " ")
}

func TestTallyRecordsOnlyRatchetedCriteria(t *testing.T) {
	findings := []lint.Finding{
		{Path: "a/a_test.go", Criterion: lint.CritSkip},
		{Path: "a/a_test.go", Criterion: lint.CritSkip},
		{Path: "b/b_test.go", Criterion: lint.CritSkip},
		{Path: "a/a_test.go", Criterion: critTimeBudget},
	}

	found := tally(findings)

	want := ledger{{Path: "a/a_test.go", Criterion: lint.CritSkip}: 2, {Path: "b/b_test.go", Criterion: lint.CritSkip}: 1}
	if !maps.Equal(found, want) {
		t.Errorf("tally = %v, want %v", found, want)
	}
}

func TestCompareSplitsWorseFromStale(t *testing.T) {
	line := func(name string) entry { return entry{Path: name, Criterion: lint.CritSkip} }
	found := ledger{line("equal"): 2, line("above"): 3, line("below"): 1, line("new"): 1}
	recorded := ledger{line("equal"): 2, line("above"): 2, line("below"): 4, line("gone"): 5}

	worse, stale := compare(found, recorded)

	wantWorse := []drift{{entry: line("above"), Found: 3, Recorded: 2}, {entry: line("new"), Found: 1, Recorded: 0}}
	wantStale := []drift{{entry: line("below"), Found: 1, Recorded: 4}, {entry: line("gone"), Found: 0, Recorded: 5}}
	if !slices.Equal(worse, wantWorse) {
		t.Errorf("worse = %+v, want %+v", worse, wantWorse)
	}
	if !slices.Equal(stale, wantStale) {
		t.Errorf("stale = %+v, want %+v", stale, wantStale)
	}
	if excess(worse) != 2 || excess(stale) != 8 {
		t.Errorf("excess = %d and %d, want 2 and 8", excess(worse), excess(stale))
	}
}

func TestByPackageLetsFindingsMoveWithinAPackage(t *testing.T) {
	before := ledger{{Path: "a/big_test.go", Criterion: lint.CritSkip}: 3}
	after := ledger{
		{Path: "a/big_test.go", Criterion: lint.CritSkip}:  1,
		{Path: "a/part_test.go", Criterion: lint.CritSkip}: 2,
		{Path: "b/b_test.go", Criterion: lint.CritSkip}:    1,
	}

	grown, shrunk := compare(after.byPackage(), before.byPackage())

	wantGrown := []drift{{entry: entry{Path: "b", Criterion: lint.CritSkip}, Found: 1, Recorded: 0}}
	if !slices.Equal(grown, wantGrown) || len(shrunk) != 0 {
		t.Errorf("grown = %+v, shrunk = %+v, want %+v and none", grown, shrunk, wantGrown)
	}
}
