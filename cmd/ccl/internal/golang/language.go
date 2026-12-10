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

// Package golang is the reader of Go: it reads the source as the go tool
// takes it, applies a detector for each criterion of CC-11 it finds, and
// hands ccl the findings and the census of what it read.
package golang

import (
	"fmt"
	"io/fs"
	"slices"
	"strings"

	"github.com/Cray-HPE/cani/cmd/ccl/internal/lint"
)

// languageName is how a policy names Go.
const languageName = "go"

// language reads Go.
type language struct{}

// New returns the reader of Go.
func New() lint.Language {
	return language{}
}

// Name is how a policy names Go.
func (language) Name() string {
	return languageName
}

// Detects lists the criteria the detectors of Go find.
func (language) Detects() []string {
	var found []string
	for _, detector := range funcDetectors() {
		found = append(found, detector.Criteria...)
	}
	for _, detector := range packageDetectors() {
		found = append(found, detector.Criteria...)
	}
	slices.Sort(found)
	return slices.Compact(found)
}

// advice says how a finding of each criterion is fixed in Go.
var advice = map[string]string{
	lint.CritSleep:          "wait on a channel, a sync primitive or an injected clock, not on time.Sleep",
	lint.CritSubprocess:     "call the Go function behind the command; a test that starts programs belongs with the end-to-end tests",
	lint.CritNetwork:        "serve the fixture from httptest and use the client that server hands out",
	lint.CritSetenv:         "t.Setenv puts the variable back when the test ends",
	lint.CritChdir:          "t.Chdir puts the directory back when the test ends",
	lint.CritPackageState:   "restore the variable in a t.Cleanup or defer function written beside the change",
	lint.CritSharedTemp:     "use t.TempDir(): it is unique to the test and removed after it",
	lint.CritClock:          "pass a fixed time.Date value in, or inject the clock",
	lint.CritRandom:         "use fixed inputs, or rand.New with a constant seed",
	lint.CritAmbient:        "pass the value in, or pin what the code reads with t.Setenv",
	lint.CritRandomIDs:      "parse a literal with uuid.MustParse so a failure reads the same on every run",
	lint.CritCannotFail:     "assert on the result with t.Error or t.Fatal, or through a helper that takes t",
	lint.CritSkip:           "build the fixture the test needs; a check of a live service belongs with the integration tests",
	lint.CritSideChannel:    "report with t.Error or t.Log; printing and exiting bypass the verdict",
	lint.CritSwallowedPanic: "fail the test in the function that calls recover()",
	lint.CritUntested:       "add a _test.go file to the package",
	lint.CritArrangeActAssert: "split the test so that it acts once, then checks what that did; " +
		"give a second behaviour its own test or table case",
}

// Advice says how a finding of a criterion is fixed in Go.
func (language) Advice(criterion string) string {
	return advice[criterion]
}

// Claims reports whether a file is a Go file.
func (language) Claims(path string) bool {
	return strings.HasSuffix(path, goSuffix)
}

// CheckBan says what is wrong with a ban of the policy. Go bans the names a
// package exports, by its import path, under a criterion that is a matter of
// which function a test calls.
func (language) CheckBan(ban lint.Ban) error {
	if !slices.Contains(nameCriteria, ban.Criterion) || ban.Package == "" {
		return fmt.Errorf("takes one of %s and an import path", strings.Join(nameCriteria, ", "))
	}
	return nil
}

// Read reads the Go files under the root, and keeps out of tests what the
// policy bans beside what ccl bans by itself.
func (language) Read(fsys fs.FS, opts lint.Options) (lint.Analysis, error) {
	source, err := scan(fsys, opts)
	if err != nil {
		return lint.Analysis{}, err
	}
	return analyze(source, indexBanned(append(slices.Clone(bannedNames), opts.Bans...))), nil
}

// ModulePath returns the path of the module at the root of fsys, or nothing
// when the root holds no go.mod.
func ModulePath(fsys fs.FS) string {
	text, err := fs.ReadFile(fsys, manifestName)
	if err != nil {
		return ""
	}
	return parseManifest(string(text)).Module
}
