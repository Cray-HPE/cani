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
)

// CC-01.1 to CC-01.4 as the scorecard states them: held, broken or not
// measured.

// Words for how a criterion of CC-01 stands.
const (
	wordHeld        = "held"
	wordBroken      = "broken"
	wordNotMeasured = "n/a"
)

// verdict is how a criterion of CC-01 stands, and the numbers behind that.
type verdict struct {
	Word   string
	Detail string
}

func heldOrBroken(held bool, detail string) verdict {
	if held {
		return verdict{Word: wordHeld, Detail: detail}
	}
	return verdict{Word: wordBroken, Detail: detail}
}

func notMeasured(why string) verdict {
	return verdict{Word: wordNotMeasured, Detail: why}
}

// standing is how the code stands against CC-01: against the baseline, and
// against where the branch started when a base was given.
type standing struct {
	Worse        []drift
	Moved        []drift
	Stale        []drift
	BaselineNote string    // why the code was not compared with a baseline
	Scouting     *scouting // nil when the code was not compared with a base
	BaseNote     string    // why it was not
}

// standing compares the code with the baseline and, when opts names one,
// with the base of the branch. What cannot be compared is noted, not fatal:
// a scorecard is still worth printing without it.
func (w workspace) standing(state *survey, opts options) standing {
	result := standing{BaseNote: "pass -base <branch> to compare with where the change started"}
	recorded, err := w.recorded(opts.Baseline)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		result.BaselineNote = "no baseline at " + opts.Baseline + " yet"
	case err != nil:
		result.BaselineNote = err.Error()
	default:
		result.Worse, result.Moved, result.Stale = drifts(state.Found, recorded.outside(state.Unread))
	}
	if opts.Base == "" {
		return result
	}
	view, err := loadBase(w.Git, opts.Base, opts.Baseline)
	if err != nil {
		result.BaseNote = err.Error()
		return result
	}
	report := scout(view, state.Found, state.Rules.claims)
	result.Scouting = &report
	return result
}

// noNewDebt is CC-01.1: no file holds a finding the baseline does not record.
func (s standing) noNewDebt() verdict {
	if s.BaselineNote != "" {
		return notMeasured(s.BaselineNote)
	}
	return heldOrBroken(len(s.Worse) == 0, fmt.Sprintf("%d finding(s) above the baseline", excess(s.Worse)))
}

// gainsRecorded is CC-01.2: the baseline records no finding the code has
// already paid off.
func (s standing) gainsRecorded() verdict {
	if s.BaselineNote != "" {
		return notMeasured(s.BaselineNote)
	}
	detail := fmt.Sprintf("%d recorded finding(s) already paid off", excess(s.Stale))
	if len(s.Moved) > 0 {
		detail += fmt.Sprintf(", %d moved to another file of their package", excess(s.Moved))
	}
	return heldOrBroken(len(s.Stale)+len(s.Moved) == 0, detail)
}

// debtShrinks is CC-01.3: the code holds no more findings than were recorded
// where the branch started.
func (s standing) debtShrinks() verdict {
	if s.Scouting == nil {
		return notMeasured(s.BaseNote)
	}
	if !s.Scouting.Tracked {
		return notMeasured("no baseline at " + s.Scouting.Ref + " yet")
	}
	detail := fmt.Sprintf("%d -> %d finding(s) since %s", s.Scouting.Then, s.Scouting.Now, s.Scouting.Ref)
	return heldOrBroken(s.Scouting.Now <= s.Scouting.Then, detail)
}

// touchedCleaner is CC-01.4: each package the change touched that carried
// findings carries fewer now.
func (s standing) touchedCleaner() verdict {
	if s.Scouting == nil {
		return notMeasured(s.BaseNote)
	}
	if s.Scouting.Dirty == 0 {
		return notMeasured("no package touched since " + s.Scouting.Ref + " carried findings")
	}
	cleaner := s.Scouting.Dirty - len(s.Scouting.Stuck)
	detail := fmt.Sprintf("%d of %d touched package(s) that carried findings carry fewer", cleaner, s.Scouting.Dirty)
	return heldOrBroken(len(s.Scouting.Stuck) == 0, detail)
}

// verdicts returns how each criterion of CC-01 stands, by criterion.
func (s standing) verdicts() map[string]verdict {
	return map[string]verdict{
		critNoNewDebt:      s.noNewDebt(),
		critGainsRecorded:  s.gainsRecorded(),
		critDebtShrinks:    s.debtShrinks(),
		critTouchedCleaner: s.touchedCleaner(),
	}
}
