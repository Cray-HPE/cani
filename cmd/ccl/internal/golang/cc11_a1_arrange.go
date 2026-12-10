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

package golang

import (
	"go/token"

	"github.com/Cray-HPE/cani/cmd/ccl/internal/aaa"
	"github.com/Cray-HPE/cani/cmd/ccl/internal/lint"
)

// CC-11.A1, arrange, act, assert: a test that acts again after checking. The
// judge is internal/aaa.

// checkArrangeActAssert reports each test of a directory that acts again
// after checking what its act did: a second act-assert cycle (CC-11.A1). The
// finding sits on the second act. A test whose act or check the reading
// cannot find is not judged, and is never reported.
func checkArrangeActAssert(fset *token.FileSet, files []sourceFile) []lint.Finding {
	var findings []lint.Finding
	for _, verdict := range aaa.Judge(fset, judgedFiles(files)) {
		if verdict.Outcome == aaa.Fail {
			findings = append(findings, lint.Finding{
				Path:      verdict.Path,
				Line:      verdict.At,
				Criterion: lint.CritArrangeActAssert,
				Detail:    verdict.Test + " " + verdict.Reason,
			})
		}
	}
	return findings
}

// judgedFiles hands the parsed files of a directory to the judge.
func judgedFiles(files []sourceFile) []aaa.File {
	judged := make([]aaa.File, 0, len(files))
	for _, file := range files {
		judged = append(judged, aaa.File{Path: file.Path, AST: file.AST})
	}
	return judged
}
