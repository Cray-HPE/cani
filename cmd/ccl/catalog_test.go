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
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Cray-HPE/cani/cmd/ccl/internal/syntax"
)

// directivesPage is the page of this repository that directivesDoc links to.
const directivesPage = "docs/development/clean_code.md"

func TestCatalogListsEachCriterionOnceAndInFull(t *testing.T) {
	seen := map[string]bool{}
	for _, listed := range catalog() {
		for _, rule := range listed.Criteria {
			if seen[rule.ID] || rule.Title == "" || rule.Fix == "" || rule.Enforce == "" || !strings.HasPrefix(rule.ID, listed.Code+".") {
				t.Errorf("criterion %+v of %s is a duplicate or incomplete", rule, listed.Code)
			}
			seen[rule.ID] = true
		}
	}
}

// titleColumn is how wide the title of a criterion is on the scorecard
// (criterionRow): a longer one pushes its numbers out of their columns.
const titleColumn = 40

func TestEveryTitleFitsItsColumnOnTheScorecard(t *testing.T) {
	for _, listed := range catalog() {
		for _, rule := range listed.Criteria {
			if len(rule.Title) > titleColumn {
				t.Errorf("the title of %s, %q, is %d wide; the scorecard has %d", rule.ID, rule.Title, len(rule.Title), titleColumn)
			}
		}
	}
}

func TestEveryScoredCriterionHasAWeightAndAGroup(t *testing.T) {
	for _, rule := range first.Criteria {
		if rule.Weight < 1 || rule.Group == "" {
			t.Errorf("criterion %s has no weight or no group to be scored in", rule.ID)
		}
	}
}

// TestEveryLanguageDetectsOnlyCriteriaReadOffTheSource keeps each reader to
// the criteria of CC-11 that the source shows: the gate and the probe judge
// the rest.
func TestEveryLanguageDetectsOnlyCriteriaReadOffTheSource(t *testing.T) {
	for _, language := range languages() {
		for _, id := range language.Detects() {
			if !readOffSource(id) {
				t.Errorf("%s detects %s, which %s does not read off the source", language.Name(), id, first.Code)
			}
		}
	}
}

// TestEveryLanguageAdvisesOnEveryCriterion keeps each finding fixable in the
// words of its language, and each criterion a language does not read
// explained on the scorecard.
func TestEveryLanguageAdvisesOnEveryCriterion(t *testing.T) {
	for _, language := range languages() {
		for _, rule := range first.Criteria {
			if language.Advice(rule.ID) == "" {
				t.Errorf("%s gives no advice on %s (%s)", language.Name(), rule.ID, rule.Title)
			}
		}
	}
}

// TestEveryCriterionHasADetector keeps the catalog honest: a criterion that
// nothing finds would score 100 for ever.
func TestEveryCriterionHasADetector(t *testing.T) {
	detected := detectedCriteria()

	for _, listed := range catalog() {
		for _, rule := range listed.Criteria {
			if !detected[rule.ID] {
				t.Errorf("no detector, probe check or gate verdict finds %s (%s)", rule.ID, rule.Title)
			}
		}
	}
	for id := range detected {
		if _, listed := criterionByID(id); !listed {
			t.Errorf("something finds %s, which the catalog does not list", id)
		}
	}
}

// detectedCriteria names every criterion something finds: the reader of a
// language, a check of the probe, or a verdict of the gate.
func detectedCriteria() map[string]bool {
	detected := map[string]bool{}
	for _, language := range languages() {
		for _, id := range language.Detects() {
			detected[id] = true
		}
	}
	for _, check := range probeChecks() {
		detected[check.Criterion] = true
	}
	for id := range (standing{}).verdicts() {
		detected[id] = true
	}
	return detected
}

func TestEveryCriterionIsDocumented(t *testing.T) {
	document, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(directivesPage)))
	if err != nil {
		t.Fatalf("reading the directives: %v", err)
	}
	for _, listed := range catalog() {
		for _, rule := range listed.Criteria {
			if !strings.Contains(string(document), "`"+rule.ID+"`") {
				t.Errorf("%s does not document %s (%s)", directivesPage, rule.ID, rule.Title)
			}
		}
	}
}

// TestTheGuideListsEveryCriterion keeps the guide in step with the catalog:
// each criterion in a row of its own, under the id and the title ccl prints.
func TestTheGuideListsEveryCriterion(t *testing.T) {
	guide := readGuide(t)

	for _, listed := range catalog() {
		for _, rule := range listed.Criteria {
			if !strings.Contains(guide, "| `"+rule.ID+"` | "+rule.Title+" |") {
				t.Errorf("%s has no row for %s (%s)", guidePage, rule.ID, rule.Title)
			}
		}
	}
}

// TestEveryCriterionIsSpeltWhereItLives keeps the files findable by the id of
// a criterion: `grep -rl CC-11.I3 cmd/ccl` names the files to edit.
func TestEveryCriterionIsSpeltWhereItLives(t *testing.T) {
	text := directiveFiles(t)

	for _, listed := range catalog() {
		for _, rule := range listed.Criteria {
			if !strings.Contains(text, rule.ID+" ") && !strings.Contains(text, rule.ID+",") {
				t.Errorf("no cc*.go file says it holds %s (%s)", rule.ID, rule.Title)
			}
		}
	}
}

// directiveHomes are where the files named for a directive are: beside the
// gate, and in the reader of each language.
var directiveHomes = []string{"cc[0-9][0-9]_*.go", "internal/*/cc[0-9][0-9]_*.go"}

// directiveFiles returns the text of the files named for a directive, their
// tests left out.
func directiveFiles(t *testing.T) string {
	t.Helper()
	var homes []string
	for _, pattern := range directiveHomes {
		found, err := filepath.Glob(filepath.FromSlash(pattern))
		if err != nil || len(found) == 0 {
			t.Fatalf("found no file named for a directive at %s: %v", pattern, err)
		}
		homes = append(homes, found...)
	}
	var text strings.Builder
	for _, home := range homes {
		source, err := os.ReadFile(home)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasSuffix(home, syntax.TestSuffix) {
			text.Write(source)
		}
	}
	return text.String()
}
