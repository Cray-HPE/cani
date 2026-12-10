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

// Package aaa judges whether each test of a package reads as arrange, act,
// assert: it builds what it needs, does one thing, and checks what that did,
// in that order.
//
// It anchors each test on its act: the function of the package under test
// that the test's name names or, when the name names none, a call into that
// package made for its effect. A test fails when, after checking what its act
// did, it acts again on fresh inputs and checks again: a second act-assert
// cycle. A test whose act or check cannot be found is not judged, so that it
// never counts against anyone. The judge reads syntax only.
package aaa

import (
	"go/ast"
	"go/token"
)

// File is one parsed Go file of the directory being judged.
type File struct {
	// Path is slash separated. An external test package is taken to import
	// the package under test by a path that ends in the directory of Path.
	Path string
	AST  *ast.File
}

// Outcome is what the judge concluded about a test.
type Outcome int

// The outcomes of a test.
const (
	// Pass: a check follows the act, and the test does not act again after it.
	Pass Outcome = iota
	// Fail: the test acts again on fresh inputs after checking its act, and
	// checks again.
	Fail
	// Unjudged: the act, or a check of it, cannot be found.
	Unjudged
)

// outcomeNames are the outcomes as a report spells them.
var outcomeNames = map[Outcome]string{Pass: "PASS", Fail: "FAIL", Unjudged: "UNJUDGED"}

// String spells the outcome as a report does: PASS, FAIL or UNJUDGED.
func (o Outcome) String() string {
	return outcomeNames[o]
}

// Verdict is the judgement of one TestXxx function.
type Verdict struct {
	Path    string // the test file
	Test    string // the name of the test
	Line    int    // the line that declares the test
	Outcome Outcome
	At      int    // on Fail, the line of the second act; zero otherwise
	Reason  string // on Fail and Unjudged, why; the lines it names are those of the file
}

// Judge judges every TestXxx(*testing.T) function in files, which hold the
// Go files of one directory: the package under test and its tests, as
// already parsed, generated files left out. fset is the set they were parsed
// into.
func Judge(fset *token.FileSet, files []File) []Verdict {
	return newPackage(fset, files).judgeAll()
}
