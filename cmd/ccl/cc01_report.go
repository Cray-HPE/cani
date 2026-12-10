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
	"io"

	"github.com/Cray-HPE/cani/cmd/ccl/internal/lint"
)

// What the gate of CC-01 prints: WORSE, MOVED, STALE, ACCEPTED and TOUCHED,
// and CC-01 on the scorecard.

// adviser says how a finding of a criterion in a file is fixed, in the
// language of the file.
type adviser func(criterion, path string) string

// printWorse lists each line that is above the baseline with the findings
// behind it. A count cannot tell an old finding from a new one, so every
// finding of the line is shown.
func printWorse(out io.Writer, worse []drift, findings []lint.Finding, advise adviser) {
	grouped := byEntry(findings)
	for _, line := range worse {
		rule, _ := criterionByID(line.Criterion)
		fmt.Fprintf(out, "ccl: WORSE %s %s %s: %d finding(s), baseline allows %d\n",
			line.Path, line.Criterion, rule.Title, line.Found, line.Recorded)
		for _, f := range grouped[line.entry] {
			fmt.Fprintf(out, "    %s:%d: %s\n", f.Path, f.Line, f.Detail)
		}
		fmt.Fprintf(out, "    fix: %s\n", advise(line.Criterion, line.Path))
	}
}

// printMoved lists each line that is above the baseline in a package that
// holds no more than the baseline records: findings that moved between its
// files, as they do when a file is split or renamed. That is no new debt.
func printMoved(out io.Writer, moved []drift) {
	for _, line := range moved {
		fmt.Fprintf(out, "ccl: MOVED %s %s: %d finding(s), baseline records %d; its package holds no more than recorded\n",
			line.Path, line.Criterion, line.Found, line.Recorded)
	}
}

// printAccepted lists each count of the baseline that rose since ref, by
// package and criterion.
func printAccepted(out io.Writer, rose []drift, ref string) {
	for _, line := range rose {
		rule, _ := criterionByID(line.Criterion)
		fmt.Fprintf(out, "ccl: ACCEPTED %s %s %s: baseline records %d, it recorded %d at %s\n",
			line.Path, line.Criterion, rule.Title, line.Found, line.Recorded, ref)
	}
}

// byEntry groups findings by the line of the baseline they count toward.
func byEntry(findings []lint.Finding) map[entry][]lint.Finding {
	grouped := map[entry][]lint.Finding{}
	for _, f := range findings {
		key := entry{Path: f.Path, Criterion: f.Criterion}
		grouped[key] = append(grouped[key], f)
	}
	return grouped
}

// behind returns the findings that count toward the given lines.
func behind(lines []drift, findings []lint.Finding) []lint.Finding {
	grouped := byEntry(findings)
	var listed []lint.Finding
	for _, line := range lines {
		listed = append(listed, grouped[line.entry]...)
	}
	return listed
}

// printTouched lists each package the change touched and left no cleaner,
// with the first findings of each criterion it still holds and how to fix
// them.
func printTouched(out io.Writer, report scouting, left []leftover, advise adviser) {
	for _, pkg := range report.Stuck {
		fmt.Fprintf(out, "ccl: TOUCHED %s: %d finding(s), it carried %d at %s\n", pkg.Path, pkg.Now, pkg.Then, report.Ref)
		for _, group := range left {
			if group.Dir == pkg.Path {
				printLeftover(out, group, advise)
			}
		}
	}
}

// printLeftover lists the first findings of one criterion in a package, how
// to list the rest, and how to fix them.
func printLeftover(out io.Writer, group leftover, advise adviser) {
	for _, f := range group.Shown {
		printFinding(out, f)
	}
	if group.More > 0 {
		fmt.Fprintf(out, "    ... %d more: `"+listUnderCommand+"`\n", group.More, group.Dir, group.Criterion)
	}
	fmt.Fprintf(out, "    fix %s: %s\n", group.Criterion, advise(group.Criterion, group.Shown[0].Path))
}

// printStale lists each line of the baseline the code has got ahead of.
func printStale(out io.Writer, stale []drift) {
	for _, line := range stale {
		fmt.Fprintf(out, "ccl: STALE %s %s: %d finding(s), baseline records %d\n",
			line.Path, line.Criterion, line.Found, line.Recorded)
	}
}

// printBoyScout prints how the code stands against CC-01, criterion by
// criterion. CC-01 is a direction, not a level, so it has no score.
func printBoyScout(out io.Writer, state standing) {
	fmt.Fprintf(out, "\n%s  %s\n", boyScout.Code, boyScout.Title)
	verdicts := state.verdicts()
	for _, rule := range boyScout.Criteria {
		fmt.Fprintf(out, verdictRow, rule.ID, rule.Enforce, rule.Title, verdicts[rule.ID].Word, verdicts[rule.ID].Detail)
	}
}
