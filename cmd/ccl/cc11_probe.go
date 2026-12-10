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
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"slices"
	"strings"

	"github.com/Cray-HPE/cani/cmd/ccl/internal/golang"
)

// The criteria of CC-11 that only a run of the tests shows, judged by the
// probe command from `go test -json`: CC-11.F4 inside the time budget,
// CC-11.I5 passes in any order, CC-11.R5 same verdict every run. This file
// reads the stream; cc11_probe_report.go judges it.

// Actions of `go test -json` that end a test or a package.
const (
	actionPass = "pass"
	actionFail = "fail"
	actionSkip = "skip"
)

// subtestSeparator divides a subtest from its parent in the name of a test.
// A subtest rides on its parent: the probe counts top-level tests only, and
// a subtest passes its time on to the test it belongs to.
const subtestSeparator = "/"

// testEvent is the part of a line of `go test -json` the probe reads.
type testEvent struct {
	Action  string
	Package string
	Test    string
	Elapsed float64
}

// testRuns is how one test fared over every run in the stream.
type testRuns struct {
	Package string
	Name    string
	Passed  int
	Failed  int
	Skipped int
	Slowest float64 // seconds
}

func (r testRuns) runs() int {
	return r.Passed + r.Failed + r.Skipped
}

// endings counts the different ways the test ended.
func (r testRuns) endings() int {
	different := 0
	for _, times := range []int{r.Passed, r.Failed, r.Skipped} {
		if times > 0 {
			different++
		}
	}
	return different
}

// end records one run of the test.
func (r *testRuns) end(event testEvent) {
	switch event.Action {
	case actionPass:
		r.Passed++
	case actionFail:
		r.Failed++
	case actionSkip:
		r.Skipped++
	}
	r.Slowest = max(r.Slowest, event.Elapsed)
}

// testRun is everything a stream of test events says.
type testRun struct {
	tests    map[string]*testRuns // by package and name
	packages map[string]bool      // every package seen, and whether it failed
}

// readRun reads a `go test -json` stream. Lines that are not test events,
// such as what a failed build prints, are passed over.
func readRun(input io.Reader) (*testRun, error) {
	run := &testRun{tests: map[string]*testRuns{}, packages: map[string]bool{}}
	reader := bufio.NewReader(input)
	for {
		line, err := reader.ReadBytes('\n')
		run.addLine(line)
		if errors.Is(err, io.EOF) {
			return run, nil
		}
		if err != nil {
			return nil, err
		}
	}
}

func (r *testRun) addLine(line []byte) {
	var event testEvent
	if json.Unmarshal(line, &event) != nil || event.Package == "" {
		return
	}
	failed := event.Test == "" && event.Action == actionFail
	r.packages[event.Package] = r.packages[event.Package] || failed
	if event.Test != "" {
		r.addTest(event)
	}
}

// addTest records how a test ended. The end of a subtest only passes its
// time on: go test leaves a subtest that runs in parallel out of the time of
// its parent, so a slow one would otherwise go unseen.
func (r *testRun) addTest(event testEvent) {
	if !slices.Contains([]string{actionPass, actionFail, actionSkip}, event.Action) {
		return
	}
	name, _, subtest := strings.Cut(event.Test, subtestSeparator)
	key := event.Package + " " + name
	if r.tests[key] == nil {
		r.tests[key] = &testRuns{Package: event.Package, Name: name}
	}
	if subtest {
		r.tests[key].Slowest = max(r.tests[key].Slowest, event.Elapsed)
		return
	}
	r.tests[key].end(event)
}

// modulePrefix returns the module path of the scanned root with a trailing
// slash, which every package path of the module starts with.
func modulePrefix(files fs.FS) string {
	if module := golang.ModulePath(files); module != "" {
		return module + "/"
	}
	return ""
}

// runProbe judges a run of the tests read from standard input: the criteria
// of CC-11 that only running the tests can show. A run in which a test never
// passes, or a package breaks outside any test, cannot be judged in full: it
// is reported, and the command ends as one that could not do its work.
func runProbe(w workspace, opts options) (bool, error) {
	run, err := readRun(w.Stdin)
	if err != nil {
		return false, fmt.Errorf("reading test events: %w", err)
	}
	if len(run.packages) == 0 {
		return false, errors.New("no test events on standard input; pipe `go test -json ./...` into probe")
	}
	report := run.report(opts.Budget)
	report.print(w.Stdout, modulePrefix(w.Files), opts.Budget)
	held := report.verdict(w.Stdout, opts.Budget)
	if err := report.red(); err != nil {
		return false, err
	}
	return settle(w.Stdout, held, opts), nil
}
