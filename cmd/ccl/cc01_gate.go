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
	"fmt"
	"io/fs"

	"github.com/Cray-HPE/cani/cmd/ccl/internal/lint"
)

// CC-01, the Boy-Scout Rule, as a gate: the check and baseline commands.
// CC-01.1 no new debt, CC-01.2 gains are recorded, CC-01.3 recorded debt only
// shrinks (advice), CC-01.4 touched packages get cleaner.

// runCheck is the gate of CC-01: the code may hold no finding the baseline
// does not record, and the baseline no finding the code no longer holds. With
// a base it also lists what is left to clean up in the packages the change
// touched, which -scout makes part of the gate.
func runCheck(w workspace, opts options) (bool, error) {
	state, err := w.survey(opts)
	if err != nil {
		return false, err
	}
	recorded, err := w.recorded(opts.Baseline)
	if err != nil {
		return false, baselineError(err)
	}
	recorded = recorded.outside(state.Unread)
	worse, moved, stale := drifts(state.Found, recorded)
	printWorse(w.Stdout, worse, state.Findings, state.Rules.advice)
	printMoved(w.Stdout, moved)
	printStale(w.Stdout, stale)
	held := judge(w.Stdout, critNoNewDebt, len(worse), "line(s) above the baseline")
	held = judge(w.Stdout, critGainsRecorded, len(stale)+len(moved), "line(s) the baseline does not match") && held
	left, cleaner, err := w.checkTouched(state, recorded, opts)
	if err != nil {
		return false, err
	}
	if opts.Annotate {
		annotateChange(w.Stdout, behind(worse, state.Findings), left, state.Rules.advice)
	}
	held = cleaner && held
	if held && len(state.Unread) == 0 {
		fmt.Fprintf(w.Stdout, "ccl: held: %d recorded finding(s) in %d file(s), none new; `%s` lists them\n",
			recorded.total(), len(recorded.byFile()), listCommand)
	}
	printUnread(w.Stdout, state.Unread)
	return settle(w.Stdout, held, opts), unreadError(state.Unread)
}

// baselineError says what to do about a baseline that cannot be read: record
// one when there is none, and restore one that is malformed, which -accept
// would rewrite with whatever debt the change holds.
func baselineError(err error) error {
	if errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("%w (record today's findings with `baseline -accept`)", err)
	}
	return fmt.Errorf("%w (the baseline command writes it: restore it from git, or fix that line)", err)
}

// checkTouched applies CC-01.4 to the packages the change touched since
// -base: it lists what is left to fix in each one that carried findings and
// carries no fewer, and returns the findings it listed. Only -scout makes it
// part of the gate.
func (w workspace) checkTouched(state *survey, recorded ledger, opts options) ([]lint.Finding, bool, error) {
	view, err := w.branchBase(opts)
	if err != nil || view == nil {
		return nil, err == nil, err
	}
	w.noteAccepted(view, recorded)
	report := scout(view, state.Found, state.Rules.claims)
	left := leftovers(report, state.Findings)
	printTouched(w.Stdout, report, left, state.Rules.advice)
	what := "touched package(s) no cleaner than at " + report.Ref
	if !opts.Scout {
		advise(w.Stdout, critTouchedCleaner, len(report.Stuck), what)
		return shownOf(left), true, nil
	}
	return shownOf(left), judge(w.Stdout, critTouchedCleaner, len(report.Stuck), what), nil
}

// noteAccepted names the counts the baseline holds above what it held where
// the branch started: debt the change took on, with -accept or by hand. That
// is CC-01.3, which advises and does not gate.
func (w workspace) noteAccepted(view *baseView, recorded ledger) {
	if !view.Tracked {
		return
	}
	rose, _ := compare(recorded.byPackage(), view.Recorded.byPackage())
	printAccepted(w.Stdout, rose, view.Ref)
	advise(w.Stdout, critDebtShrinks, len(rose), "count(s) of the baseline rose since "+view.Ref)
}

// branchBase reads where the branch left -base. It is nil, with no error,
// when there is nothing to compare: no base was named, or git could not
// answer and -scout does not ask for the comparison, which is then noted.
func (w workspace) branchBase(opts options) (*baseView, error) {
	if opts.Base == "" && opts.Scout {
		return nil, errors.New("-scout needs -base, the branch the change is measured against")
	}
	if opts.Base == "" {
		return nil, nil
	}
	view, err := loadBase(w.Git, opts.Base, opts.Baseline)
	if err != nil && !opts.Scout {
		fmt.Fprintf(w.Stdout, "ccl: not comparing with %s: %v\n", opts.Base, err)
		return nil, nil
	}
	return view, err
}

// runBaseline rewrites the baseline to match the code. It records gains
// freely, and new debt only when told to accept it. It writes nothing while
// a file cannot be read: the lines of that file would be lost.
func runBaseline(w workspace, opts options) (bool, error) {
	state, err := w.survey(opts)
	if err != nil {
		return false, err
	}
	if len(state.Unread) > 0 {
		printUnread(w.Stdout, state.Unread)
		return false, fmt.Errorf("not writing the baseline: %w", unreadError(state.Unread))
	}
	recorded, err := w.recorded(opts.Baseline)
	missing := errors.Is(err, fs.ErrNotExist)
	if err != nil && !missing {
		return false, err
	}
	if !opts.Accept && !w.mayRecord(state.Found, recorded, missing, opts) {
		return false, nil
	}
	text := state.Found.format()
	if !missing && text == recorded.format() {
		fmt.Fprintf(w.Stdout, "ccl: the baseline already matches the code: %d finding(s)\n", recorded.total())
		return true, nil
	}
	if err := w.Write(opts.Baseline, []byte(text)); err != nil {
		return false, fmt.Errorf("writing the baseline: %w", err)
	}
	fmt.Fprintf(w.Stdout, "ccl: baseline recorded in %s: %d -> %d finding(s)\n",
		opts.Baseline, recorded.total(), state.Found.total())
	return true, nil
}

// mayRecord reports whether the code can be recorded without accepting new
// debt: there is a baseline, and no package holds more findings of a
// criterion than it records. Findings that only moved between the files of a
// package, as they do when a file is split or renamed, are no new debt.
func (w workspace) mayRecord(found, recorded ledger, missing bool, opts options) bool {
	if missing {
		fmt.Fprintf(w.Stdout, "ccl: no baseline at %s; record today's findings as the starting point with -accept\n",
			opts.Baseline)
		return false
	}
	grown, _ := compare(found.byPackage(), recorded.byPackage())
	for _, line := range grown {
		rule, _ := criterionByID(line.Criterion)
		fmt.Fprintf(w.Stdout, "ccl: GREW %s %s %s: %d finding(s) in the package, baseline records %d\n",
			line.Path, line.Criterion, rule.Title, line.Found, line.Recorded)
	}
	if len(grown) > 0 {
		fmt.Fprintln(w.Stdout, "ccl: not recording new debt; fix it (`check` lists it), or take it on deliberately with -accept")
	}
	return len(grown) == 0
}
