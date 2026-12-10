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
	"io/fs"
	"slices"
	"strings"

	"github.com/Cray-HPE/cani/cmd/ccl/internal/golang"
	"github.com/Cray-HPE/cani/cmd/ccl/internal/lint"
)

// Reading the source: each language through a reader of its own, which hands
// back findings, and what the readings found together. The gate, the
// baseline and the scorecard work on findings alone, whatever their language.

// languages lists the reader of every language ccl reads.
func languages() []lint.Language {
	return []lint.Language{golang.New()}
}

// defaultLanguage is the language a policy reads when it names none.
func defaultLanguage() lint.Language {
	return golang.New()
}

// languageNamed finds a language among known by the name a policy gives it.
func languageNamed(known []lint.Language, name string) (lint.Language, bool) {
	index := slices.IndexFunc(known, func(language lint.Language) bool { return language.Name() == name })
	if index < 0 {
		return nil, false
	}
	return known[index], true
}

// languageNames lists the names of languages, as a hint names them.
func languageNames(known []lint.Language) string {
	names := make([]string, 0, len(known))
	for _, language := range known {
		names = append(names, language.Name())
	}
	return strings.Join(names, ", ")
}

// reading is a language the policy reads: where, the criteria it switches
// off in it, and the names it bans in it.
type reading struct {
	Language lint.Language
	Paths    []string          // where to read it, under the root; none is the whole root
	Off      map[string]string // the criteria switched off in it, and why
	Bans     []lint.Ban        // the names banned in it, beside those the language bans
}

func newReading(language lint.Language, paths []string) reading {
	return reading{Language: language, Paths: paths, Off: map[string]string{}}
}

// claims reports whether the reading reads a file: one of its language,
// under its paths.
func (r reading) claims(name string) bool {
	return r.Language.Claims(name) && lint.Within(r.Paths, name)
}

// languageAnalysis is what reading one language found.
type languageAnalysis struct {
	reading
	lint.Analysis
}

// analysis is what reading the source found in every language, and what it
// could not read.
type analysis struct {
	Languages []languageAnalysis
	Findings  []lint.Finding // of every language, by path, line and criterion
	Unread    []lint.Unreadable
}

// readSource reads the source in each language the policy reads, under its
// paths, and leaves out the findings of the criteria the policy switches off
// in it. A path that is not there is noted as unread.
func readSource(fsys fs.FS, rules policy, nested bool) (analysis, error) {
	var read analysis
	for _, each := range rules.Readings {
		found, err := each.Language.Read(fsys, lint.Options{Paths: each.Paths, Nested: nested, Bans: each.Bans})
		if err != nil {
			return analysis{}, err
		}
		found.Findings = slices.DeleteFunc(found.Findings, func(f lint.Finding) bool { return each.Off[f.Criterion] != "" })
		found.Unread = append(missing(fsys, each.Paths), found.Unread...)
		read.add(languageAnalysis{reading: each, Analysis: found})
	}
	lint.SortFindings(read.Findings)
	return read, nil
}

// add files what one language found beside what the others found. What two
// readings could not read is listed once.
func (a *analysis) add(found languageAnalysis) {
	a.Languages = append(a.Languages, found)
	a.Findings = append(a.Findings, found.Findings...)
	for _, item := range found.Unread {
		if !slices.Contains(a.Unread, item) {
			a.Unread = append(a.Unread, item)
		}
	}
}

// missing notes the paths that are not there, or cannot be looked at.
func missing(fsys fs.FS, paths []string) []lint.Unreadable {
	var gone []lint.Unreadable
	for _, name := range paths {
		if _, err := fs.Stat(fsys, name); err != nil {
			gone = append(gone, lint.Unreadable{Path: name, Reason: withoutPath(err).Error()})
		}
	}
	return gone
}

// withoutPath returns the error under a path error, which says the path the
// note says already.
func withoutPath(err error) error {
	var pathErr *fs.PathError
	if errors.As(err, &pathErr) {
		return pathErr.Err
	}
	return err
}

// claims reports whether a file is one a reading of the policy reads.
func (p policy) claims(name string) bool {
	return slices.ContainsFunc(p.Readings, func(each reading) bool { return each.claims(name) })
}

// advice says how a finding of a criterion in a file is fixed: as the
// language that reads the file says, or else as the catalog says.
func (p policy) advice(criterion, name string) string {
	for _, each := range p.Readings {
		if said := each.Language.Advice(criterion); each.claims(name) && said != "" {
			return said
		}
	}
	rule, _ := criterionByID(criterion)
	return rule.Fix
}
