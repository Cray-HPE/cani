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

func TestLoadBaseReadsHowTheBranchFoundTheCode(t *testing.T) {
	everything := map[string]string{
		askMergeBase: mergeBaseSays, askBaseline: twoSkipsInA, askChanged: changedAAndB, askUntracked: untrackedC,
	}
	cases := []struct {
		name string
		git  map[string]string
		want baseView
	}{
		{"a baseline at the base", everything,
			baseView{Ref: baseRef, Tracked: true, Recorded: ledger{{Path: "a/a_test.go", Criterion: lint.CritSkip}: 2},
				Touched: []string{"a/a_test.go", "b/b.go", "c/new.go"}}},
		{"no baseline at the base yet",
			map[string]string{askMergeBase: mergeBaseSays, askChanged: changedAAndB, askUntracked: ""},
			baseView{Ref: baseRef, Recorded: ledger{}, Touched: []string{"a/a_test.go", "b/b.go"}}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			office := newDesk(nil)
			office.git = testCase.git

			view, err := loadBase(office.runGit, baseRef, defaultBaseline)

			if err != nil {
				t.Fatalf("loadBase: %v", err)
			}
			if !sameView(*view, testCase.want) {
				t.Errorf("view = %+v, want %+v", *view, testCase.want)
			}
		})
	}
}

// sameView reports whether two views of a base hold the same things.
func sameView(got, want baseView) bool {
	return got.Ref == want.Ref && got.Tracked == want.Tracked &&
		maps.Equal(got.Recorded, want.Recorded) && slices.Equal(got.Touched, want.Touched)
}

func TestLoadBaseSaysWhatItCouldNotRead(t *testing.T) {
	cases := []struct {
		name string
		ref  string
		git  map[string]string
		want string
	}{
		{"an unknown base", baseRef, map[string]string{}, "finding where HEAD left origin/main"},
		{"a base git would read as an option", "--all", map[string]string{"merge-base HEAD --all": mergeBaseSays},
			`"--all" is not a branch or a commit`},
		{"a broken baseline at the base", baseRef, map[string]string{askMergeBase: mergeBaseSays, askBaseline: "a/a_test.go CC-11.S2\n"},
			"at origin/main: baseline line 1"},
		{"no list of changes", baseRef, map[string]string{askMergeBase: mergeBaseSays, askBaseline: twoSkipsInA},
			"listing what changed since origin/main"},
		{"no list of what git does not track", baseRef,
			map[string]string{askMergeBase: mergeBaseSays, askBaseline: twoSkipsInA, askChanged: changedAAndB},
			"listing what changed since origin/main"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			office := newDesk(nil)
			office.git = testCase.git

			_, err := loadBase(office.runGit, testCase.ref, defaultBaseline)

			if err == nil || !strings.Contains(err.Error(), testCase.want) {
				t.Errorf("error = %v, want one with %q", err, testCase.want)
			}
		})
	}
}

func TestScoutFindsTouchedPackagesLeftNoCleaner(t *testing.T) {
	skips := func(name string) entry { return entry{Path: name, Criterion: lint.CritSkip} }
	view := &baseView{
		Ref:      baseRef,
		Tracked:  true,
		Recorded: ledger{skips("cleaner/a_test.go"): 3, skips("same/a_test.go"): 2, skips("worse/a_test.go"): 1, skips("far/a_test.go"): 4},
		Touched:  []string{"cleaner/a_test.go", "same/code.go", "worse/a_test.go", "worse/b_test.go", "clean/code.go", "far/README.md"},
	}
	found := ledger{skips("cleaner/a_test.go"): 1, skips("same/a_test.go"): 2, skips("worse/b_test.go"): 2, skips("far/a_test.go"): 4}

	report := scout(view, found, basePolicy().claims)

	wantStuck := []stuck{{Path: "same", Then: 2, Now: 2}, {Path: "worse", Then: 1, Now: 2}}
	if !slices.Equal(report.Stuck, wantStuck) {
		t.Errorf("stuck = %+v, want %+v", report.Stuck, wantStuck)
	}
	if report.Then != 10 || report.Now != 9 || report.Dirty != 3 || !report.Tracked || report.Ref != baseRef {
		t.Errorf("report = %+v, want 10 findings then, 9 now, 3 dirty packages touched", report)
	}
}
