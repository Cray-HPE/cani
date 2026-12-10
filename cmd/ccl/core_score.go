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
	"slices"
	"strings"

	"github.com/Cray-HPE/cani/cmd/ccl/internal/lint"
)

// The score command: how the code stands against every criterion, from 0 to
// 100.

// runScore prints how the code stands against every directive. It never
// fails: a score is a reading, not a gate. What it could not read it lists,
// and then it ends with the status of a tool that could not do its work.
func runScore(w workspace, opts options) (bool, error) {
	state, err := w.survey(opts)
	if err != nil {
		return false, err
	}
	printCensus(w.Stdout, state.Languages)
	printBoyScout(w.Stdout, w.standing(state, opts))
	for _, found := range state.Languages {
		printDirective(w.Stdout, rate(first, reachByCriterion(found.Findings), scoringOf(found)))
	}
	printDebt(w.Stdout, state.Found, opts.Top)
	if opts.Findings {
		printFindings(w.Stdout, selectFindings(state.Findings, opts))
	}
	printUnread(w.Stdout, state.Unread)
	return true, unreadError(state.Unread)
}

// selectFindings picks the findings to list: those under a path, of the
// criteria asked for or, when none is, of the ones the baseline records.
func selectFindings(findings []lint.Finding, opts options) []lint.Finding {
	var chosen []lint.Finding
	for _, f := range findings {
		if strings.HasPrefix(f.Path, opts.Under) && wanted(f.Criterion, opts.Only) {
			chosen = append(chosen, f)
		}
	}
	return chosen
}

func wanted(criterion, only string) bool {
	if only == "" {
		return ratcheted(criterion)
	}
	return strings.HasPrefix(criterion, only)
}

// perfect is the score of a criterion nothing breaks.
const perfect = 100.0

// reach is how far the findings of a criterion spread: how many there are,
// and how many files hold them.
type reach struct {
	Findings int
	Files    int
}

// criterionScore is how the code stands on one criterion.
type criterionScore struct {
	criterion
	reach
	Score float64
	Off   string // why the policy switched the criterion off; empty while it is on
	NA    string // why the language does not read the criterion; empty while it does
}

// counts reports whether the criterion counts in the score: the policy has
// it on, and the language reads it.
func (c criterionScore) counts() bool {
	return c.Off == "" && c.NA == ""
}

// groupScore is how the code stands on one part of a directive.
type groupScore struct {
	Name     string
	Score    float64
	On       bool // a criterion of the group counts
	Criteria []criterionScore
}

// word stands for the score of a group none of whose criteria counts: n/a
// when the language reads none of them, off when the policy switched them off.
func (g groupScore) word() string {
	if slices.ContainsFunc(g.Criteria, func(rule criterionScore) bool { return rule.NA == "" }) {
		return wordOff
	}
	return wordNotMeasured
}

// directiveScore is how the code stands on a directive, in one language.
type directiveScore struct {
	directive
	Language string
	Score    float64
	Groups   []groupScore
}

// scoring is what the findings of one language are scored against: the
// files it holds, the criteria the policy switches off, and the criteria the
// language does not read, each with why.
type scoring struct {
	Language string
	Census   lint.Census
	Off      map[string]string
	NA       map[string]string
}

// scoringOf is what the findings of one language are scored against. A
// language that gives no reason for a criterion it does not read is said not
// to read it.
func scoringOf(found languageAnalysis) scoring {
	name := found.Language.Name()
	detected := found.Language.Detects()
	notRead := map[string]string{}
	for _, rule := range first.Criteria {
		if !slices.Contains(detected, rule.ID) {
			notRead[rule.ID] = cmp.Or(found.Language.Advice(rule.ID), "not read in "+name)
		}
	}
	return scoring{Language: name, Census: found.Census, Off: found.Off, NA: notRead}
}

// reachByCriterion measures the findings of each criterion, whatever its
// enforcement.
func reachByCriterion(findings []lint.Finding) map[string]reach {
	reaches := map[string]reach{}
	seen := map[entry]bool{}
	for _, f := range findings {
		spread := reaches[f.Criterion]
		spread.Findings++
		if key := (entry{Path: f.Path, Criterion: f.Criterion}); !seen[key] {
			seen[key] = true
			spread.Files++
		}
		reaches[f.Criterion] = spread
	}
	return reaches
}

// rate scores a directive from 0 to 100 in one language. A criterion scores
// the share of the files it applies to that hold no finding of it, a group
// the weighted mean of its criteria, and the directive the plain mean of its
// groups, so that no letter of F.I.R.S.T. can hide behind another. A
// criterion the policy switches off, or the language does not read, counts in
// neither, nor does a group none of whose criteria counts.
func rate(listed directive, reaches map[string]reach, against scoring) directiveScore {
	rated := directiveScore{directive: listed, Language: against.Language, Score: perfect}
	for _, rule := range listed.Criteria {
		spread := reaches[rule.ID]
		share := cleanShare(spread.Files, unitsOf(against.Census, rule.Unit))
		rated.add(criterionScore{criterion: rule, reach: spread, Score: share, Off: against.Off[rule.ID], NA: against.NA[rule.ID]})
	}
	sum, counted := 0.0, 0
	for index := range rated.Groups {
		group := &rated.Groups[index]
		group.Score, group.On = weightedMean(group.Criteria)
		if group.On {
			sum += group.Score
			counted++
		}
	}
	if counted > 0 {
		rated.Score = sum / float64(counted)
	}
	return rated
}

// add files a criterion under its group, opening the group when it is new.
// Criteria of one group are listed together in the catalog.
func (d *directiveScore) add(rated criterionScore) {
	last := len(d.Groups) - 1
	if last < 0 || d.Groups[last].Name != rated.Group {
		d.Groups = append(d.Groups, groupScore{Name: rated.Group})
		last++
	}
	d.Groups[last].Criteria = append(d.Groups[last].Criteria, rated)
}

// cleanShare returns the share, out of 100, of units that are not broken.
func cleanShare(broken, units int) float64 {
	if broken == 0 || units == 0 {
		return perfect
	}
	return perfect * (1 - min(1, float64(broken)/float64(units)))
}

// unitsOf returns how many files of a kind a census counts.
func unitsOf(population lint.Census, of unit) int {
	if of == codeFiles {
		return population.CodeFiles
	}
	return population.TestFiles
}

// weightedMean averages the scores of the criteria that count by their
// weight, and reports whether any does.
func weightedMean(criteria []criterionScore) (float64, bool) {
	sum, weight := 0.0, 0
	for _, rated := range criteria {
		if rated.counts() {
			sum += rated.Score * float64(rated.Weight)
			weight += rated.Weight
		}
	}
	if weight == 0 {
		return perfect, false
	}
	return sum / float64(weight), true
}
