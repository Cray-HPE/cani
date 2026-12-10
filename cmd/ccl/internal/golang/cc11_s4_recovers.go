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

// CC-11.S4, no swallowed panics: a recover() in a function that cannot fail
// the test.

// recoverBuiltin stops a panic where it is called.
const recoverBuiltin = "recover"

// checkRecovers reports a recover() in a function that has no way to fail the
// test: the panic is swallowed and the test passes whatever happened.
func (s *funcScope) checkRecovers() {
	for _, body := range functionBodies(s.decl) {
		if call := s.ownRecover(body); call != nil && !s.canFail(body) {
			s.report(call.Pos(), lint.CritSwallowedPanic, recoverBuiltin+"() in a function that cannot fail the test")
		}
	}
}

// functionBodies returns the body of decl and of every function literal in it.
func functionBodies(decl *ast.FuncDecl) []*ast.BlockStmt {
	bodies := []*ast.BlockStmt{decl.Body}
	ast.Inspect(decl.Body, func(node ast.Node) bool {
		if literal, ok := node.(*ast.FuncLit); ok {
			bodies = append(bodies, literal.Body)
		}
		return true
	})
	return bodies
}

// ownRecover returns the recover() call a body makes itself, not through a
// function literal nested in it.
func (s *funcScope) ownRecover(body *ast.BlockStmt) *ast.CallExpr {
	var found *ast.CallExpr
	ast.Inspect(body, func(node ast.Node) bool {
		if _, nested := node.(*ast.FuncLit); nested {
			return false
		}
		if call, ok := node.(*ast.CallExpr); ok && s.isBuiltin(call, recoverBuiltin) {
			found = call
		}
		return found == nil
	})
	return found
}
