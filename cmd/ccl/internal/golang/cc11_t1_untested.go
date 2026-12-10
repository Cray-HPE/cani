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
	"go/ast"
	"go/token"
	"slices"

	"github.com/Cray-HPE/cani/cmd/ccl/internal/lint"
)

// CC-11.T1, code ships with tests: code in a package where no test file
// declares a test.

// declaresFunc reports whether a file holds behaviour, not only declarations.
func declaresFunc(file *ast.File) bool {
	for _, decl := range file.Decls {
		if function, ok := decl.(*ast.FuncDecl); ok && function.Body != nil {
			return true
		}
	}
	return false
}

// untestedPackage reports the code of a directory in which no test file
// declares a function the go tool runs.
func untestedPackage(dir packageView) []lint.Finding {
	if slices.ContainsFunc(dir.Checkers, func(checker *fileChecker) bool { return checker.runs }) {
		return nil
	}
	return untested(dir.Fset, dir.Code)
}

// untested reports each file of code in a package that has no test file.
func untested(fset *token.FileSet, code []sourceFile) []lint.Finding {
	findings := make([]lint.Finding, 0, len(code))
	for _, file := range code {
		findings = append(findings, lint.Finding{
			Path:      file.Path,
			Line:      fset.Position(file.AST.Package).Line,
			Criterion: lint.CritUntested,
			Detail:    "package " + file.AST.Name.Name + " has no tests",
		})
	}
	return findings
}
