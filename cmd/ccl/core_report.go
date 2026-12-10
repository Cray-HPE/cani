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

	"github.com/Cray-HPE/cani/cmd/ccl/internal/lint"
)

// What the commands print: the scorecard, a finding, a criterion that is
// broken.

// Layouts of the scorecard. A criterion row is 82 columns wide; the rows
// above it put their score in the same last column.
const (
	directiveRow = "\n%-76s %5.1f\n"
	columnsRow   = "%64s %5s %5s %5s\n"
	groupRow     = "  %-74s %5.1f\n"
	offGroupRow  = "  %-74s %5s\n"
	criterionRow = "    %-9s %-9s %-40s %5d %5d %5.1f\n"
	verdictRow   = "    %-9s %-9s %-40s %-6s %s\n"
	censusRow    = "    %-10s %d test(s) in %d test file(s), %d file(s) of code, %d package(s)\n"
)

// advise reports an advisory criterion that is not met, and what to do.
func advise(out io.Writer, id string, unmet int, what string) {
	if unmet == 0 {
		return
	}
	rule, _ := criterionByID(id)
	fmt.Fprintf(out, "ccl: %s %s: %d %s; %s\n", id, rule.Title, unmet, what, rule.Fix)
}

// judge reports whether a criterion held, and says so when it did not.
func judge(out io.Writer, id string, broken int, what string) bool {
	if broken == 0 {
		return true
	}
	rule, _ := criterionByID(id)
	fmt.Fprintf(out, "ccl: %s %s is broken: %d %s; %s\n", id, rule.Title, broken, what, rule.Fix)
	return false
}

// settle turns a broken gate into a pass when the run is advisory.
func settle(out io.Writer, held bool, opts options) bool {
	if held || !opts.Advisory {
		return held
	}
	fmt.Fprintln(out, "ccl: advisory run: reported, not enforced")
	return true
}

// printCensus says what each language holds: what its findings are scored
// against.
func printCensus(out io.Writer, read []languageAnalysis) {
	fmt.Fprintln(out, "ccl scorecard")
	for _, found := range read {
		population := found.Census
		fmt.Fprintf(out, censusRow, found.Language.Name(),
			population.Tests, population.TestFiles, population.CodeFiles, population.Packages)
	}
	fmt.Fprintf(out, "the directives and what each criterion asks for: %s\n", directivesDoc)
}

// printDirective prints the score of a directive in one language, of each of
// its groups and of each criterion: how many findings it has, how many files
// hold them, and the share of files that hold none.
func printDirective(out io.Writer, rated directiveScore) {
	fmt.Fprintf(out, directiveRow, rated.Code+"  "+rated.Title+" ("+rated.Language+")", rated.Score)
	fmt.Fprintf(out, columnsRow, "", "found", "files", "score")
	for _, group := range rated.Groups {
		printGroup(out, group)
	}
}

// printGroup prints a group and its criteria.
func printGroup(out io.Writer, group groupScore) {
	if group.On {
		fmt.Fprintf(out, groupRow, group.Name, group.Score)
	} else {
		fmt.Fprintf(out, offGroupRow, group.Name, group.word())
	}
	for _, rule := range group.Criteria {
		printCriterion(out, rule)
	}
}

// printCriterion prints the score of a criterion. One the language does not
// read says why, and one the policy switched off says so, and why.
func printCriterion(out io.Writer, rule criterionScore) {
	switch {
	case rule.NA != "":
		fmt.Fprintf(out, verdictRow, rule.ID, rule.Enforce, rule.Title, wordNotMeasured, rule.NA)
	case rule.Off != "":
		fmt.Fprintf(out, verdictRow, rule.ID, rule.Enforce, rule.Title, wordOff, "switched off by the policy: "+rule.Off)
	default:
		fmt.Fprintf(out, criterionRow, rule.ID, rule.Enforce, rule.Title, rule.Findings, rule.Files, rule.Score)
	}
}

// wordOff stands for the score of a criterion the policy switched off.
const wordOff = "off"

// printUnread lists what the reading could not read. Its findings are
// unknown, and what the command printed above leaves them out.
func printUnread(out io.Writer, unread []lint.Unreadable) {
	for _, item := range unread {
		fmt.Fprintf(out, "ccl: UNREAD %s: %s\n", item.Path, item.Reason)
	}
}

// unreadError is the error of a command that could not read every file it
// was to read, or nil when it could.
func unreadError(unread []lint.Unreadable) error {
	if len(unread) == 0 {
		return nil
	}
	return fmt.Errorf("could not read %d file(s) or director(ies); what is above leaves them out", len(unread))
}

// printDebt lists the packages that hold the most recorded findings: where
// cleaning up pays most.
func printDebt(out io.Writer, found ledger, top int) {
	packages := found.byDirectory()
	names := slices.SortedFunc(maps.Keys(packages), func(a, b string) int {
		return cmp.Or(cmp.Compare(packages[b], packages[a]), strings.Compare(a, b))
	})
	fmt.Fprintf(out, "\ndebt by package: %d finding(s) in %d package(s)\n", found.total(), len(names))
	for _, name := range names[:min(max(top, 0), len(names))] {
		fmt.Fprintf(out, "    %5d  %s\n", packages[name], name)
	}
}

func printFindings(out io.Writer, findings []lint.Finding) {
	fmt.Fprintf(out, "\nfindings: %d\n", len(findings))
	for _, f := range findings {
		printFinding(out, f)
	}
}

func printFinding(out io.Writer, f lint.Finding) {
	rule, _ := criterionByID(f.Criterion)
	fmt.Fprintf(out, "    %s:%d: %s %s: %s\n", f.Path, f.Line, f.Criterion, rule.Title, f.Detail)
}
