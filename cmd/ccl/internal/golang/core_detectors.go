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

	"github.com/Cray-HPE/cani/cmd/ccl/internal/lint"
)

// The detectors: which check finds the findings of which criteria. Every
// check of the source is a row here. A criterion of the catalog that no
// detector, probe check or gate verdict names would never be measured, and
// a test forbids that.

// funcDetector finds the findings of its criteria in one function of a test
// file and, when Outside is set, in the declarations outside functions too.
type funcDetector struct {
	Criteria []string
	Outside  bool
	Detect   func(scope *funcScope, node ast.Node)
}

// packageDetector finds the findings of its criteria in one directory.
type packageDetector struct {
	Criteria []string
	Detect   func(dir packageView) []lint.Finding
}

// packageView is what a package detector reads: the files of a directory,
// the files of code among them, and a checker for each of its test files.
type packageView struct {
	Fset     *token.FileSet
	Files    []sourceFile
	Code     []sourceFile
	Checkers []*fileChecker
}

// funcDetectors lists the checks of a function and the criteria each finds.
func funcDetectors() []funcDetector {
	return []funcDetector{
		{Criteria: []string{lint.CritCannotFail}, Detect: func(s *funcScope, _ ast.Node) { s.checkCanFail() }},
		{Criteria: nameCriteria, Outside: true, Detect: (*funcScope).checkNames},
		{Criteria: []string{lint.CritNetwork}, Outside: true, Detect: (*funcScope).checkNetwork},
		{Criteria: []string{lint.CritSharedTemp}, Outside: true, Detect: (*funcScope).checkTempSpace},
		{Criteria: []string{lint.CritSleep, lint.CritRandom, lint.CritSideChannel}, Detect: func(s *funcScope, _ ast.Node) { s.checkCalls() }},
		{Criteria: []string{lint.CritSkip}, Detect: func(s *funcScope, _ ast.Node) { s.checkSkips() }},
		{Criteria: []string{lint.CritSwallowedPanic}, Detect: func(s *funcScope, _ ast.Node) { s.checkRecovers() }},
		{Criteria: []string{lint.CritPackageState}, Detect: func(s *funcScope, _ ast.Node) { s.checkPackageState() }},
	}
}

// packageDetectors lists the checks of a whole directory.
func packageDetectors() []packageDetector {
	return []packageDetector{
		{Criteria: []string{lint.CritUntested}, Detect: untestedPackage},
		{Criteria: []string{lint.CritArrangeActAssert}, Detect: func(dir packageView) []lint.Finding {
			return checkArrangeActAssert(dir.Fset, dir.Files)
		}},
	}
}

// newPackageView reads the files of one directory: a checker for each test
// file, and the files that hold code.
func newPackageView(fset *token.FileSet, files []sourceFile, banned bannedIndex) packageView {
	view := packageView{Fset: fset, Files: files}
	state := packageVars(files)
	for _, file := range files {
		if file.isTest() {
			view.Checkers = append(view.Checkers, newFileChecker(fset, file, state[file.AST.Name.Name], banned))
		} else if declaresFunc(file.AST) {
			view.Code = append(view.Code, file)
		}
	}
	return view
}
