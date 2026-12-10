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
	"errors"
	"strconv"
	"strings"
	"testing"
)

func TestCheckHoldsTheCodeToTheBaseline(t *testing.T) {
	cases := []struct {
		name     string
		skips    int
		baseline string
		advisory bool
		wantHeld bool
		wanted   []string
		unwanted []string
	}{
		{"clean code and an empty baseline", 0, "", false, true,
			[]string{"ccl: held: 0 recorded finding(s) in 0 file(s), none new"}, []string{"WORSE", "STALE"}},
		{"debt as recorded", 2, skipsLine + "2\n", false, true,
			[]string{"ccl: held: 2 recorded finding(s) in 1 file(s), none new"}, []string{"WORSE", "STALE"}},
		{"a finding in a file with no line", 1, "", false, false,
			[]string{"ccl: WORSE demo/demo_test.go CC-11.S2 no skipping: 1 finding(s), baseline allows 0",
				"    demo/demo_test.go:8: t.Skip", "    fix: build the fixture the test needs",
				"ccl: CC-01.1 no new debt is broken: 1 line(s) above the baseline"},
			[]string{"held:", "STALE"}},
		{"one finding more than recorded", 3, skipsLine + "2\n", false, false,
			[]string{"3 finding(s), baseline allows 2", "demo/demo_test.go:8: t.Skip", "demo/demo_test.go:10: t.Skip"}, []string{"held:"}},
		{"a finding paid off and still recorded", 1, skipsLine + "2\n", false, false,
			[]string{"ccl: STALE demo/demo_test.go CC-11.S2: 1 finding(s), baseline records 2",
				"ccl: CC-01.2 gains are recorded is broken: 1 line(s) the baseline does not match; run the `baseline` command"},
			[]string{"WORSE", "held:"}},
		{"a file that is gone", 0, "demo/old_test.go CC-11.S2 4\n", false, false,
			[]string{"ccl: STALE demo/old_test.go CC-11.S2: 0 finding(s), baseline records 4"}, []string{"held:"}},
		{"a criterion no longer measured", 0, "demo/demo_test.go CC-11.X9 1\n", false, false,
			[]string{"ccl: STALE demo/demo_test.go CC-11.X9: 0 finding(s), baseline records 1"}, []string{"held:"}},
		{"reported, not enforced", 1, "", true, true,
			[]string{"ccl: WORSE demo/demo_test.go", "ccl: advisory run: reported, not enforced"}, []string{"held:"}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			office := deskWithBaseline(skipping(testCase.skips), testCase.baseline)

			held, err := runCheck(office.workspace(), options{Baseline: defaultBaseline, Advisory: testCase.advisory})

			if err != nil || held != testCase.wantHeld {
				t.Errorf("held = %v, error = %v, want %v and no error", held, err, testCase.wantHeld)
			}
			assertOutput(t, office.out.String(), testCase.wanted, testCase.unwanted)
		})
	}
}

func TestCheckTellsAMoveFromNewDebt(t *testing.T) {
	files := skipping(0)
	files["demo/more_test.go"] = testFile("func TestMore(t *testing.T) {\n\tt.Skip()\n\tt.Fail()\n}")
	office := deskWithBaseline(files, "demo/old_test.go CC-11.S2 1\n")

	held, err := runCheck(office.workspace(), options{Baseline: defaultBaseline})

	if err != nil || held {
		t.Errorf("held = %v, error = %v, want a broken gate and no error", held, err)
	}
	assertOutput(t, office.out.String(), []string{
		"ccl: MOVED demo/more_test.go CC-11.S2: 1 finding(s), baseline records 0; its package holds no more than recorded",
		"ccl: STALE demo/old_test.go CC-11.S2: 0 finding(s), baseline records 1",
		"ccl: CC-01.2 gains are recorded is broken: 2 line(s) the baseline does not match",
	}, []string{"WORSE", "CC-01.1"})
}

func TestCheckNamesTheDebtAChangeAccepted(t *testing.T) {
	office := deskWithBaseline(skipping(3), skipsLine+"3\n")
	office.git = map[string]string{askMergeBase: mergeBaseSays, askBaseline: skipsLine + "2\n", askChanged: "", askUntracked: ""}

	held, err := runCheck(office.workspace(), options{Baseline: defaultBaseline, Base: baseRef})

	if err != nil || !held {
		t.Errorf("held = %v, error = %v, want held: accepted debt only advises", held, err)
	}
	assertOutput(t, office.out.String(), []string{
		"ccl: ACCEPTED demo CC-11.S2 no skipping: baseline records 3, it recorded 2 at origin/main",
		"ccl: CC-01.3 recorded debt only shrinks: 1 count(s) of the baseline rose since origin/main",
	}, []string{"WORSE", "is broken"})
}

func TestCheckNamesNoAcceptedDebtBeforeThereWasABaseline(t *testing.T) {
	office := deskWithBaseline(skipping(1), skipsLine+"1\n")
	office.git = map[string]string{askMergeBase: mergeBaseSays, askChanged: "", askUntracked: ""}

	held, err := runCheck(office.workspace(), options{Baseline: defaultBaseline, Base: baseRef})

	if err != nil || !held {
		t.Errorf("held = %v, error = %v, want held", held, err)
	}
	assertOutput(t, office.out.String(), []string{"ccl: held:"}, []string{"ACCEPTED", "CC-01.3"})
}

func TestCheckNeedsABaselineItCanRead(t *testing.T) {
	missing := newDesk(skipping(1))
	broken := deskWithBaseline(skipping(1), "demo/demo_test.go CC-11.S2\n")
	firstLine := strings.Count(baselineHeader, "\n") + 1
	cases := []struct {
		name   string
		office *desk
		want   string
	}{
		{"no baseline", missing, "(record today's findings with `baseline -accept`)"},
		{"a malformed line", broken, "baseline line " + strconv.Itoa(firstLine) + ": want a path, a criterion and a count, " +
			`got "demo/demo_test.go CC-11.S2" (the baseline command writes it: restore it from git, or fix that line)`},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			held, err := runCheck(testCase.office.workspace(), options{Baseline: defaultBaseline})

			if held || err == nil || !strings.Contains(err.Error(), testCase.want) {
				t.Errorf("held = %v, error = %v, want an error with %q", held, err, testCase.want)
			}
		})
	}
}

func TestCheckListsTheCleanupInTouchedPackages(t *testing.T) {
	base := func(recorded int, touched string) map[string]string {
		return map[string]string{askMergeBase: mergeBaseSays, askBaseline: skipsLine + strconv.Itoa(recorded) + "\n", askChanged: strings.ReplaceAll(touched, "\n", "\x00"), askUntracked: ""}
	}
	listed := func(more ...string) []string {
		return append([]string{"ccl: TOUCHED demo: 2 finding(s), it carried 2 at origin/main",
			"    demo/demo_test.go:8: CC-11.S2 no skipping: t.Skip", "    demo/demo_test.go:9: CC-11.S2 no skipping: t.Skip",
			"    fix CC-11.S2: build the fixture the test needs"}, more...)
	}
	unmet := "ccl: CC-01.4 touched packages get cleaner: 1 touched package(s) no cleaner than at origin/main; " +
		"fix at least one finding in each package the change touches"
	cases := []struct {
		name     string
		skips    int
		git      map[string]string
		scout    bool
		wantHeld bool
		wanted   []string
		unwanted []string
	}{
		{"code touched, tests left as they were", 2, base(2, "demo/demo.go\n"), true, false,
			listed("ccl: CC-01.4 touched packages get cleaner is broken: 1 touched package(s) no cleaner than at origin/main"),
			[]string{"held:"}},
		{"the same, without -scout", 2, base(2, "demo/demo.go\n"), false, true,
			listed(unmet, "ccl: held:"), []string{"is broken"}},
		{"more findings of a criterion than are listed", 5, base(5, "demo/demo.go\n"), false, true,
			[]string{"ccl: TOUCHED demo: 5 finding(s), it carried 5 at origin/main",
				"    demo/demo_test.go:10: CC-11.S2 no skipping: t.Skip",
				"    ... 2 more: `score -findings -under demo/ -only CC-11.S2`",
				"    fix CC-11.S2: build the fixture the test needs"},
			[]string{"demo/demo_test.go:11:"}},
		{"tests touched and left cleaner", 1, base(2, demoTest+"\n"), true, true,
			[]string{"ccl: held:"}, []string{"TOUCHED", "CC-01.4"}},
		{"only another package and a file that is not Go touched", 2, base(2, "other/other.go\ndemo/README.md\n"), true, true,
			[]string{"ccl: held:"}, []string{"TOUCHED", "CC-01.4"}},
		{"a base git does not know, without -scout", 2, map[string]string{}, false, true,
			[]string{"ccl: not comparing with origin/main: finding where HEAD left origin/main", "ccl: held:"},
			[]string{"TOUCHED"}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			office := deskWithBaseline(skipping(testCase.skips), skipsLine+strconv.Itoa(testCase.skips)+"\n")
			office.git = testCase.git

			held, err := runCheck(office.workspace(), options{Baseline: defaultBaseline, Scout: testCase.scout, Base: baseRef})

			if err != nil || held != testCase.wantHeld {
				t.Errorf("held = %v, error = %v, want %v and no error", held, err, testCase.wantHeld)
			}
			assertOutput(t, office.out.String(), testCase.wanted, testCase.unwanted)
		})
	}
}

func TestCheckNeedsABaseGitKnowsToScout(t *testing.T) {
	cases := []struct {
		name string
		git  map[string]string
		ref  string
		want string
	}{
		{"no base named", nil, "", "-scout needs -base"},
		{"a base git does not know", map[string]string{}, baseRef, "finding where HEAD left origin/main"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			office := deskWithBaseline(skipping(2), skipsLine+"2\n")
			office.git = testCase.git

			held, err := runCheck(office.workspace(), options{Baseline: defaultBaseline, Scout: true, Base: testCase.ref})

			if held || err == nil || !strings.Contains(err.Error(), testCase.want) {
				t.Errorf("held = %v, error = %v, want an error with %q", held, err, testCase.want)
			}
		})
	}
}

func TestBaselineRecordsGainsAndRefusesDebt(t *testing.T) {
	split := skipping(1)
	split["demo/more_test.go"] = testFile("func TestMore(t *testing.T) {\n\tt.Skip()\n\tt.Fail()\n}")
	cases := []struct {
		name        string
		office      *desk
		accept      bool
		wantHeld    bool
		wantWritten string
		wanted      []string
	}{
		{"a gain", deskWithBaseline(skipping(1), skipsLine+"3\n"), false, true, baselineHeader + skipsLine + "1\n",
			[]string{"ccl: baseline recorded in .ccl-baseline.txt: 3 -> 1 finding(s)"}},
		{"nothing to record", deskWithBaseline(skipping(1), skipsLine+"1\n"), false, true, "",
			[]string{"ccl: the baseline already matches the code: 1 finding(s)"}},
		{"new debt", deskWithBaseline(skipping(2), skipsLine+"1\n"), false, false, "",
			[]string{"ccl: GREW demo CC-11.S2 no skipping: 2 finding(s) in the package, baseline records 1",
				"ccl: not recording new debt"}},
		{"new debt, accepted", deskWithBaseline(skipping(2), skipsLine+"1\n"), true, true, baselineHeader + skipsLine + "2\n",
			[]string{"1 -> 2 finding(s)"}},
		{"findings that moved within the package", deskWithBaseline(split, skipsLine+"2\n"), false, true,
			baselineHeader + skipsLine + "1\ndemo/more_test.go CC-11.S2 1\n", []string{"2 -> 2 finding(s)"}},
		{"no baseline yet", newDesk(skipping(1)), false, false, "",
			[]string{"ccl: no baseline at .ccl-baseline.txt; record today's findings as the starting point with -accept"}},
		{"the first baseline", newDesk(skipping(1)), true, true, baselineHeader + skipsLine + "1\n", []string{"0 -> 1 finding(s)"}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			held, err := runBaseline(testCase.office.workspace(), options{Baseline: defaultBaseline, Accept: testCase.accept})

			if err != nil || held != testCase.wantHeld {
				t.Errorf("held = %v, error = %v, want %v and no error", held, err, testCase.wantHeld)
			}
			if testCase.office.written[defaultBaseline] != testCase.wantWritten {
				t.Errorf("wrote %q, want %q", testCase.office.written[defaultBaseline], testCase.wantWritten)
			}
			assertOutput(t, testCase.office.out.String(), testCase.wanted, nil)
		})
	}
}

func TestBaselineLeavesABaselineItCannotReadAlone(t *testing.T) {
	broken := deskWithBaseline(skipping(1), "demo/demo_test.go CC-11.S2\n")

	held, err := runBaseline(broken.workspace(), options{Baseline: defaultBaseline, Accept: true})

	if held || err == nil || len(broken.written) != 0 {
		t.Errorf("held = %v, error = %v, wrote %v, want an error and nothing written", held, err, broken.written)
	}
}

func TestBaselineReportsWhyItCannotWrite(t *testing.T) {
	readOnly := deskWithBaseline(skipping(1), skipsLine+"2\n").workspace()
	readOnly.Write = func(string, []byte) error { return errors.New("read-only file system") }

	held, err := runBaseline(readOnly, options{Baseline: defaultBaseline})

	if held || err == nil || !strings.Contains(err.Error(), "writing the baseline: read-only file system") {
		t.Errorf("held = %v, error = %v, want the write error", held, err)
	}
}
