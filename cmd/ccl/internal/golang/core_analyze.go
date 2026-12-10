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
	"maps"
	"slices"

	"github.com/Cray-HPE/cani/cmd/ccl/internal/lint"
	"github.com/Cray-HPE/cani/cmd/ccl/internal/syntax"
)

// Reading the source: every criterion that is read off it is applied here,
// package by package.

// analysis is what reading the Go of a root found, as it is gathered.
type analysis struct {
	lint.Analysis
}

// analyze applies every detector to the source. banned holds the names a
// test should not call.
func analyze(source *tree, banned bannedIndex) lint.Analysis {
	result := analysis{lint.Analysis{Unread: source.Unread}}
	for _, dir := range slices.Sorted(maps.Keys(source.Dirs)) {
		result.addPackage(newPackageView(source.Fset, source.Dirs[dir], banned))
	}
	lint.SortFindings(result.Findings)
	return result.Analysis
}

// addPackage checks the test files of one directory, the tests judged
// together with the helpers beside them, then the directory as a whole.
func (a *analysis) addPackage(dir packageView) {
	a.Census.Packages++
	a.Census.CodeFiles += len(dir.Code)
	shareRestores(dir.Checkers)
	for _, checker := range dir.Checkers {
		a.addTestFile(checker)
	}
	for _, detector := range packageDetectors() {
		a.Findings = append(a.Findings, detector.Detect(dir)...)
	}
}

func (a *analysis) addTestFile(checker *fileChecker) {
	checker.check()
	a.Census.TestFiles++
	a.Census.Tests += checker.tests
	a.Findings = append(a.Findings, checker.findings...)
}

// packageVars collects, per package name, the variables its files declare at
// the top level: the state one test can leave changed for the next.
func packageVars(files []sourceFile) map[string]syntax.NameSet {
	vars := map[string]syntax.NameSet{}
	for _, file := range files {
		name := file.AST.Name.Name
		if vars[name] == nil {
			vars[name] = syntax.NameSet{}
		}
		for _, decl := range file.AST.Decls {
			addVars(vars[name], decl)
		}
	}
	return vars
}

func addVars(vars syntax.NameSet, decl ast.Decl) {
	general, ok := decl.(*ast.GenDecl)
	if !ok || general.Tok != token.VAR {
		return
	}
	for _, spec := range general.Specs {
		if value, ok := spec.(*ast.ValueSpec); ok {
			vars.AddIdents(value.Names)
		}
	}
}
