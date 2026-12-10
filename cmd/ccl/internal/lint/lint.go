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

// Package lint is what ccl and the reader of a language agree on: the
// criteria a reading finds, what it hands back, and what it is told. ccl
// gates, records and scores a finding without knowing the language it was
// read from; a reader knows one language, and nothing of the gate.
package lint

import "io/fs"

// Language reads the source of one language.
type Language interface {
	// Name is how a policy names the language.
	Name() string
	// Detects lists the criteria the language reads off the source. A
	// criterion it does not list is not measured in it.
	Detects() []string
	// Advice says how a finding of a criterion is fixed in the language when
	// it detects the criterion, and why it does not when it does not.
	Advice(criterion string) string
	// Claims reports whether a file is one the language reads, by its path.
	Claims(path string) bool
	// CheckBan says what is wrong with a ban of the policy, or nil when the
	// language can take it.
	CheckBan(ban Ban) error
	// Read reads the files of the language under the root of fsys.
	Read(fsys fs.FS, opts Options) (Analysis, error)
}

// Options is what a reading is told.
type Options struct {
	// Paths are where to read, slash separated and under the root; none is
	// the whole root. A path that is not there ccl notes as unread, and the
	// reading reads nothing there.
	Paths  []string
	Nested bool  // read the modules nested in the root module too, as Go has them
	Bans   []Ban // what the policy keeps out of tests, beside what the language keeps out
}

// Ban is a line of the policy that keeps names out of tests under a
// criterion. What a package is depends on the language: an import path in
// Go. No names means every name of the package.
type Ban struct {
	Criterion string
	Package   string
	Names     []string
}

// Finding is one place where the code breaks one criterion.
type Finding struct {
	Path      string // slash separated, relative to the scanned root
	Line      int
	Criterion string
	Detail    string
}

// Census counts what the findings of a language are measured against.
type Census struct {
	Packages  int
	TestFiles int
	Tests     int
	CodeFiles int
}

// Unreadable is a file or a directory a reading could not read, and why. Its
// findings are unknown: neither paid off nor new.
type Unreadable struct {
	Path   string // slash separated, relative to the scanned root
	Reason string
}

// Analysis is what reading one language found, and what it could not read.
type Analysis struct {
	Findings []Finding
	Census   Census
	Unread   []Unreadable
}
