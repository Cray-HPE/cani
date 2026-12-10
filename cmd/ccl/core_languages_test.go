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
	"bytes"
	"errors"
	"io/fs"
	"path"
	"slices"
	"strings"
	"testing"

	"github.com/Cray-HPE/cani/cmd/ccl/internal/golang"
	"github.com/Cray-HPE/cani/cmd/ccl/internal/lint"
)

// fakeSuffix ends the name of a file of the fake language.
const fakeSuffix = ".fake"

// fakeLanguage reads files of the fake language, where a line that says skip
// skips: enough of a second language to show that ccl gathers, scores and
// advises on what each language finds, whatever the language.
type fakeLanguage struct{}

func (fakeLanguage) Name() string { return "fake" }

func (fakeLanguage) Detects() []string { return []string{lint.CritSkip} }

func (fakeLanguage) Advice(criterion string) string {
	if criterion == lint.CritSkip {
		return "say skip no more"
	}
	return "fake reads skips alone"
}

func (fakeLanguage) Claims(name string) bool { return strings.HasSuffix(name, fakeSuffix) }

func (fakeLanguage) CheckBan(lint.Ban) error { return errors.New("bans nothing") }

func (fakeLanguage) Read(fsys fs.FS, opts lint.Options) (lint.Analysis, error) {
	var read lint.Analysis
	dirs := map[string]bool{}
	err := fs.WalkDir(fsys, ".", func(name string, entry fs.DirEntry, err error) error {
		if err == nil && entry.IsDir() && !lint.Toward(opts.Paths, name) {
			return fs.SkipDir
		}
		if err != nil || entry.IsDir() || !strings.HasSuffix(name, fakeSuffix) || !lint.Within(opts.Paths, name) {
			return err
		}
		text, err := fs.ReadFile(fsys, name)
		dirs[path.Dir(name)] = true
		read.Census.TestFiles++
		read.Findings = append(read.Findings, fakeSkips(name, string(text))...)
		return err
	})
	read.Census.Packages = len(dirs)
	return read, err
}

// fakeSkips finds the lines of a fake file that skip.
func fakeSkips(name, text string) []lint.Finding {
	var found []lint.Finding
	for number, line := range strings.Split(text, "\n") {
		if line == "skip" {
			found = append(found, lint.Finding{Path: name, Line: number + 1, Criterion: lint.CritSkip, Detail: line})
		}
	}
	return found
}

// knownToTests are the languages a policy may name in these tests: Go, and
// the fake language.
func knownToTests() []lint.Language {
	return []lint.Language{golang.New(), fakeLanguage{}}
}

// policyOf reads the text of a policy that may name the fake language.
func policyOf(t *testing.T, text string) policy {
	t.Helper()
	rules, err := parsePolicy(text, knownToTests())
	if err != nil {
		t.Fatalf("parsePolicy: %v", err)
	}
	return rules
}

// twoLanguages is a policy that reads Go and the fake language.
func twoLanguages(t *testing.T) policy {
	t.Helper()
	return policyOf(t, "language go\nlanguage fake\n")
}

// skipsInBoth is a test of Go that skips on line 8 and a fake file that skips
// on line 2.
func skipsInBoth() fs.FS {
	files := skipping(1)
	files["notes/a.fake"] = "keep\nskip\n"
	return sources(files)
}

func TestReadSourceGathersWhatEachLanguageFinds(t *testing.T) {
	read, err := readSource(skipsInBoth(), twoLanguages(t), false)

	var got []string
	for _, f := range read.Findings {
		got = append(got, f.Path+" "+f.Criterion)
	}
	want := []string{demoTest + " " + lint.CritSkip, "notes/a.fake " + lint.CritSkip}
	if err != nil || !slices.Equal(got, want) || len(read.Languages) != 2 || read.Languages[1].Census.TestFiles != 1 {
		t.Errorf("findings = %v, languages = %d, error = %v; want a skip in each language, each counted apart",
			got, len(read.Languages), err)
	}
}

func TestThePolicySwitchesACriterionOffWhereItSays(t *testing.T) {
	cases := []struct {
		name string
		line string
		want []string
	}{
		{"in every language", "disable CC-11.S2 skips are the point here", nil},
		{"in one language", "disable fake CC-11.S2 skips are what fake files are for", []string{demoTest}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			rules := policyOf(t, "language go\nlanguage fake\n"+testCase.line+"\n")

			read, err := readSource(skipsInBoth(), rules, false)

			var got []string
			for _, f := range read.Findings {
				got = append(got, f.Path)
			}
			if err != nil || !slices.Equal(got, testCase.want) {
				t.Errorf("skips in %v, error = %v; want them in %v", got, err, testCase.want)
			}
		})
	}
}

func TestReadSourceKeepsEachLanguageToItsPaths(t *testing.T) {
	files := skipping(1)
	files["notes/a.fake"] = "skip\n"
	files["drafts/b.fake"] = "skip\n"
	rules := policyOf(t, "language go\nlanguage fake notes gone\n")

	read, err := readSource(sources(files), rules, false)

	var got []string
	for _, f := range read.Findings {
		got = append(got, f.Path)
	}
	want := []string{demoTest, "notes/a.fake"}
	if err != nil || !slices.Equal(got, want) || len(read.Unread) != 1 || read.Unread[0].Path != "gone" {
		t.Errorf("skips in %v, unread %v, error = %v; want %v, and the path that is not there unread", got, read.Unread, err, want)
	}
}

func TestAChangeTouchesWhatAReadingReads(t *testing.T) {
	rules := policyOf(t, "language go\nlanguage fake notes\n")
	cases := map[string]bool{"demo/demo.go": true, "notes/a.fake": true, "drafts/b.fake": false, "notes/README.md": false}
	for name, want := range cases {
		if got := rules.claims(name); got != want {
			t.Errorf("claims(%q) = %v, want %v", name, got, want)
		}
	}
}

func TestAdviceIsInTheLanguageOfTheFile(t *testing.T) {
	cases := []struct {
		name string
		path string
		want string
	}{
		{"a file of the fake language", "notes/a.fake", "say skip no more"},
		{"a file of Go", demoTest, golang.New().Advice(lint.CritSkip)},
		{"a file no language reads", "notes/README.md", "build the fixture the test needs"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			said := twoLanguages(t).advice(lint.CritSkip, testCase.path)

			if !strings.HasPrefix(said, testCase.want) {
				t.Errorf("advice = %q, want %q", said, testCase.want)
			}
		})
	}
}

func TestTheScorecardScoresEachLanguageApart(t *testing.T) {
	read, err := readSource(skipsInBoth(), twoLanguages(t), false)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer

	printCensus(&out, read.Languages)
	for _, found := range read.Languages {
		printDirective(&out, rate(first, reachByCriterion(found.Findings), scoringOf(found)))
	}

	assertOutput(t, out.String(), []string{
		"    go         1 test(s) in 1 test file(s), 1 file(s) of code, 1 package(s)",
		"    fake       0 test(s) in 1 test file(s), 0 file(s) of code, 1 package(s)",
		"CC-11  F.I.R.S.T. Tests & Determinism (go)",
		"CC-11  F.I.R.S.T. Tests & Determinism (fake)",
		"  Fast                                                                         n/a",
		"    CC-11.F1  ratchet   no sleeping                              n/a    fake reads skips alone",
		"    CC-11.S2  ratchet   no skipping                                  1     1   0.0",
	}, nil)
}
