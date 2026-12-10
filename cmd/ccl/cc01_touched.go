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
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/Cray-HPE/cani/cmd/ccl/internal/lint"
)

// CC-01.3 and CC-01.4: how the branch found the code, and the packages a
// change touched and left no cleaner.

// gitRunner runs git in the scanned root and returns what it printed.
type gitRunner func(args ...string) (string, error)

// baseView is the branch at the point where it left its base: the baseline
// recorded there, and the files changed since.
type baseView struct {
	Ref      string
	Recorded ledger
	Tracked  bool // the baseline already existed there
	Touched  []string
}

// loadBase asks git how the branch found the code: which baseline was
// recorded where HEAD left ref, and which files differ from that commit now,
// committed or not, tracked or not. A ref that git would read as an option is refused.
func loadBase(git gitRunner, ref, baselinePath string) (*baseView, error) {
	if strings.HasPrefix(ref, "-") {
		return nil, fmt.Errorf("%q is not a branch or a commit", ref)
	}
	answer, err := git("merge-base", "HEAD", ref)
	if err != nil {
		return nil, fmt.Errorf("finding where HEAD left %s: %w", ref, err)
	}
	commit := strings.TrimSpace(answer)
	view := &baseView{Ref: ref, Recorded: ledger{}}
	if text, err := git("show", commit+":./"+baselinePath); err == nil {
		recorded, err := parseLedger(text)
		if err != nil {
			return nil, fmt.Errorf("at %s: %w", ref, err)
		}
		view.Recorded, view.Tracked = recorded, true
	}
	view.Touched, err = touchedFiles(git, commit)
	if err != nil {
		return nil, fmt.Errorf("listing what changed since %s: %w", ref, err)
	}
	return view, nil
}

// touchedFiles lists the files that differ from commit: those git tracks,
// where a file that moved is listed under both of its names, and those it
// does not track yet. Git ends each name with a NUL, so that it quotes none.
func touchedFiles(git gitRunner, commit string) ([]string, error) {
	changed, err := git("diff", "--name-only", "--relative", "--no-renames", "-z", commit)
	if err != nil {
		return nil, err
	}
	untracked, err := git("ls-files", "--others", "--exclude-standard", "-z")
	if err != nil {
		return nil, err
	}
	return append(nulEnded(changed), nulEnded(untracked)...), nil
}

// nulEnded splits what git prints with -z into the names it lists.
func nulEnded(text string) []string {
	var names []string
	for _, name := range strings.Split(text, "\x00") {
		if name != "" {
			names = append(names, name)
		}
	}
	return names
}

// stuck is a package a change touched and left no cleaner.
type stuck struct {
	Path string // the directory of the package
	Then int
	Now  int
}

// scouting compares the code with how the branch found it.
type scouting struct {
	Ref     string
	Tracked bool
	Then    int     // findings recorded where the branch started
	Now     int     // findings in the code today
	Dirty   int     // touched packages that carried findings then
	Stuck   []stuck // the ones among them that carry no fewer now
}

// scout measures a change against the Boy-Scout Rule: whether the debt went
// down, and whether each package the change touched came out cleaner. A
// change to any file of a package that a language claims touches it, so
// changing the code of a package asks for a cleanup of the tests beside it.
func scout(view *baseView, found ledger, claims func(path string) bool) scouting {
	then, now := view.Recorded.byDirectory(), found.byDirectory()
	report := scouting{Ref: view.Ref, Tracked: view.Tracked, Then: view.Recorded.total(), Now: found.total()}
	for _, dir := range touchedPackages(view.Touched, claims) {
		if then[dir] == 0 {
			continue
		}
		report.Dirty++
		if now[dir] >= then[dir] {
			report.Stuck = append(report.Stuck, stuck{Path: dir, Then: then[dir], Now: now[dir]})
		}
	}
	return report
}

// touchedPackages returns the directory of each file among files that a
// language claims, once each and in order.
func touchedPackages(files []string, claims func(path string) bool) []string {
	var dirs []string
	for _, name := range files {
		if claims(name) {
			dirs = append(dirs, path.Dir(name))
		}
	}
	slices.Sort(dirs)
	return slices.Compact(dirs)
}

// shownPerCriterion is how many findings of each criterion the gate lists for
// a package the change touched; -findings lists them all.
const shownPerCriterion = 3

// leftover is what one criterion still holds in a package the change touched
// and left no cleaner: its first findings, and how many more there are.
type leftover struct {
	Dir       string
	Criterion string
	Shown     []lint.Finding
	More      int
}

// leftovers lists, package by package and criterion by criterion, the
// recorded findings a change can still fix where it went.
func leftovers(report scouting, findings []lint.Finding) []leftover {
	var left []leftover
	for _, pkg := range report.Stuck {
		grouped := byCriterion(inDirectory(findings, pkg.Path))
		for _, id := range slices.Sorted(maps.Keys(grouped)) {
			group := grouped[id]
			shown := min(len(group), shownPerCriterion)
			left = append(left, leftover{Dir: pkg.Path, Criterion: id, Shown: group[:shown], More: len(group) - shown})
		}
	}
	return left
}

// shownOf returns the findings the leftovers list.
func shownOf(left []leftover) []lint.Finding {
	var shown []lint.Finding
	for _, group := range left {
		shown = append(shown, group.Shown...)
	}
	return shown
}

// byCriterion groups findings by criterion.
func byCriterion(findings []lint.Finding) map[string][]lint.Finding {
	grouped := map[string][]lint.Finding{}
	for _, f := range findings {
		grouped[f.Criterion] = append(grouped[f.Criterion], f)
	}
	return grouped
}

// inDirectory returns the findings the baseline records in the files of dir.
func inDirectory(findings []lint.Finding, dir string) []lint.Finding {
	var kept []lint.Finding
	for _, f := range findings {
		if path.Dir(f.Path) == dir && ratcheted(f.Criterion) {
			kept = append(kept, f)
		}
	}
	return kept
}
