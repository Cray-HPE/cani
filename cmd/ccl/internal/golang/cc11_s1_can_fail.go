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

	"github.com/Cray-HPE/cani/cmd/ccl/internal/lint"
)

// CC-11.S1, every test can fail: a test with no way to fail.

// checkCanFail reports a test with no way to fail: it passes whatever the
// code under test does, short of a panic.
func (s *funcScope) checkCanFail() {
	if !s.isTest() {
		return
	}
	if !s.canFail(s.decl.Body) {
		s.report(s.decl.Name.Pos(), lint.CritCannotFail, s.decl.Name.Name+" has no way to fail")
	}
}

// canFail reports whether body holds a call that can fail the test.
func (s *funcScope) canFail(body ast.Node) bool {
	found := false
	ast.Inspect(body, func(node ast.Node) bool {
		if call, ok := node.(*ast.CallExpr); ok && s.mayFail(call) {
			found = true
		}
		return !found
	})
	return found
}

// mayFail reports whether a call fails the test itself, or hands the test to
// code that can. What that code does with it is taken on trust.
func (s *funcScope) mayFail(call *ast.CallExpr) bool {
	if _, fails := s.testerCall(call, failMethods); fails {
		return true
	}
	return s.handsOverTester(call) || s.runsNamedSubtest(call)
}

// handsOverTester reports whether a call passes the test on as an argument.
func (s *funcScope) handsOverTester(call *ast.CallExpr) bool {
	for _, argument := range call.Args {
		if ident, ok := argument.(*ast.Ident); ok && s.testers[ident.Name] {
			return true
		}
	}
	return false
}

// runsNamedSubtest reports whether a call is t.Run with a function written
// elsewhere, which this check does not look into.
func (s *funcScope) runsNamedSubtest(call *ast.CallExpr) bool {
	if _, runs := s.testerCall(call, runMethods); !runs || len(call.Args) == 0 {
		return false
	}
	_, inline := call.Args[len(call.Args)-1].(*ast.FuncLit)
	return !inline
}
