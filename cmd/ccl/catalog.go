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

import "github.com/Cray-HPE/cani/cmd/ccl/internal/lint"

// The catalog is the index of the linter: every directive and criterion it
// measures, by id. The files of a directive start with its code: cc01_*.go
// hold CC-01, cc11_*.go hold CC-11, core_*.go is what they share, here and in
// the reader of each language under internal/. Each file says which criteria
// it holds.

// directivesDoc is where every directive and criterion is written down.
const directivesDoc = "https://github.com/Cray-HPE/cani/blob/main/docs/development/clean_code.md"

// listCommand is the command of ccl that lists each finding the baseline
// records, with its line. A hint names the command and not how a project
// runs it: as `ccl score -findings`, or through a make target of its own.
const listCommand = "score -findings"

// listUnderCommand lists the findings of one criterion under one directory.
const listUnderCommand = "score -findings -under %s/ -only %s"

// enforcement says what the findings of a criterion do beyond being counted.
type enforcement string

const (
	// A ratchet criterion is recorded per file in the baseline: its count may
	// fall, never rise.
	ratchet enforcement = "ratchet"
	// A strict criterion has no baseline: any finding fails the command that
	// measures it.
	strict enforcement = "strict"
	// An advisory criterion is scored and listed, never recorded, never fatal.
	advisory enforcement = "advisory"
)

// unit is the kind of file a criterion applies to. Its score is the share of
// those files that hold no finding of it.
type unit int

const (
	testFiles unit = iota // _test.go files
	codeFiles             // production files that declare a function
)

// criterion is one checkable statement of a directive.
type criterion struct {
	ID      string
	Group   string // the part of the directive it measures, such as a letter of F.I.R.S.T.
	Title   string // the rule in a few words
	Fix     string // what to do about a finding
	Weight  int    // how much it counts in the score of its group
	Enforce enforcement
	Unit    unit
}

// directive is one clean-code principle and the criteria that measure it.
type directive struct {
	Code     string
	Title    string
	Criteria []criterion
}

// Criteria of CC-01, measured by comparing the code with the baseline.
const (
	critNoNewDebt      = "CC-01.1"
	critGainsRecorded  = "CC-01.2"
	critDebtShrinks    = "CC-01.3"
	critTouchedCleaner = "CC-01.4"
)

// The criteria of CC-11 that are read off the source are those of
// internal/lint, which the reader of each language reports.

// Criteria of CC-11 that only a run of the tests can show.
const (
	critTimeBudget  = "CC-11.F4"
	critAnyOrder    = "CC-11.I5"
	critSameVerdict = "CC-11.R5"
)

// The letters of F.I.R.S.T., which group the criteria of CC-11, and the
// BUILD-OPERATE-CHECK shape the same chapter asks of a test.
const (
	groupFast           = "Fast"
	groupIndependent    = "Independent"
	groupRepeatable     = "Repeatable"
	groupSelfValidating = "Self-validating"
	groupTimely         = "Timely"
	groupReadable       = "Readable"
)

// boyScout is CC-01. Its criteria judge a change, not a file, so they carry
// no weight or unit: commands report each as held or broken.
var boyScout = directive{
	Code:  "CC-01",
	Title: "Boy-Scout Rule: leave the code cleaner than you found it",
	Criteria: []criterion{
		{ID: critNoNewDebt, Title: "no new debt", Enforce: strict,
			Fix: "fix the findings above, or take them on deliberately with `baseline -accept`"},
		{ID: critGainsRecorded, Title: "gains are recorded", Enforce: strict,
			Fix: "run the `baseline` command and commit the baseline"},
		{ID: critDebtShrinks, Title: "recorded debt only shrinks", Enforce: advisory,
			Fix: "pay off a finding for each one taken on"},
		{ID: critTouchedCleaner, Title: "touched packages get cleaner", Enforce: advisory,
			Fix: "fix at least one finding in each package the change touches"},
	},
}

// first is CC-11 as far as the source shows it. The columns are: criterion,
// group, title, fix, weight, enforcement and unit. A title and a fix say what
// a criterion asks of a test in any language; the reader of each language
// says how a finding is fixed in it (lint.Language.Advice).
var first = directive{
	Code:  "CC-11",
	Title: "F.I.R.S.T. Tests & Determinism",
	Criteria: []criterion{
		{lint.CritSleep, groupFast, "no sleeping",
			"wait on the event itself or on an injected clock, not on time passing", 2, ratchet, testFiles},
		{lint.CritSubprocess, groupFast, "no external programs",
			"call the code behind the command; a test that starts programs belongs with the end-to-end tests", 2, ratchet, testFiles},
		{lint.CritNetwork, groupFast, "no reaching for the network",
			"serve the fixture from a server the test starts, and send only to it", 3, ratchet, testFiles},
		{lint.CritSetenv, groupIndependent, "environment only via the framework",
			"set the variable through the test framework, which puts it back when the test ends", 2, ratchet, testFiles},
		{lint.CritChdir, groupIndependent, "working directory only via the framework",
			"change directory through the test framework, which puts it back when the test ends", 2, ratchet, testFiles},
		{lint.CritPackageState, groupIndependent, "package state is put back",
			"put the state back in a cleanup written beside the change", 3, ratchet, testFiles},
		{lint.CritSharedTemp, groupIndependent, "private temp space",
			"use a directory unique to the test, removed after it", 1, ratchet, testFiles},
		{lint.CritClock, groupRepeatable, "no wall clock",
			"pass a fixed time in, or inject the clock", 3, ratchet, testFiles},
		{lint.CritRandom, groupRepeatable, "no unseeded randomness",
			"use fixed inputs, or a generator with a constant seed", 3, ratchet, testFiles},
		{lint.CritAmbient, groupRepeatable, "no ambient machine state",
			"pass the value in, or pin what the code reads", 2, ratchet, testFiles},
		{lint.CritRandomIDs, groupRepeatable, "fixed identifiers",
			"use a literal identifier, so that a failure reads the same on every run", 1, ratchet, testFiles},
		{lint.CritCannotFail, groupSelfValidating, "every test can fail",
			"assert on the result", 3, ratchet, testFiles},
		{lint.CritSkip, groupSelfValidating, "no skipping",
			"build the fixture the test needs; a check of a live service belongs with the integration tests", 2, ratchet, testFiles},
		{lint.CritSideChannel, groupSelfValidating, "the verdict comes from the framework",
			"report through the test framework; printing and exiting bypass the verdict", 1, ratchet, testFiles},
		{lint.CritSwallowedPanic, groupSelfValidating, "no swallowed panics",
			"fail the test where the panic is recovered", 2, ratchet, testFiles},
		{lint.CritUntested, groupTimely, "code ships with tests",
			"add tests beside the code", 3, ratchet, codeFiles},
		{lint.CritArrangeActAssert, groupReadable, "arrange, act, assert",
			"split the test so that it acts once, then checks what that did; give a second behaviour its own test or table case",
			2, ratchet, testFiles},
	},
}

// firstRun is the part of CC-11 that only a run of the tests can show; the
// probe command judges it.
var firstRun = directive{
	Code:  first.Code,
	Title: first.Title,
	Criteria: []criterion{
		{ID: critTimeBudget, Group: groupFast, Title: "inside the time budget", Enforce: advisory,
			Fix: "replace the slow dependency with one that lives in memory"},
		{ID: critAnyOrder, Group: groupIndependent, Title: "passes in any order", Enforce: strict,
			Fix: "find the state an earlier test leaves behind and put it back there"},
		{ID: critSameVerdict, Group: groupRepeatable, Title: "same verdict every run", Enforce: strict,
			Fix: "remove what differs between runs: order, time, randomness or leftovers"},
	},
}

// catalog lists every directive this tool measures, in the order of the doc.
func catalog() []directive {
	return []directive{boyScout, first, firstRun}
}

// criterionByID finds a criterion anywhere in the catalog.
func criterionByID(id string) (criterion, bool) {
	for _, listed := range catalog() {
		for _, rule := range listed.Criteria {
			if rule.ID == id {
				return rule, true
			}
		}
	}
	return criterion{}, false
}

// ratcheted reports whether the findings of a criterion are recorded in the
// baseline.
func ratcheted(id string) bool {
	rule, ok := criterionByID(id)
	return ok && rule.Enforce == ratchet
}
