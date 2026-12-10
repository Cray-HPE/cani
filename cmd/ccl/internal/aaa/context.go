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

package aaa

import (
	"go/ast"

	"github.com/Cray-HPE/cani/cmd/ccl/internal/syntax"
)

// testCtx is what judging one test, or reading one helper, knows.
type testCtx struct {
	src      *pkgSource
	file     *testFile
	internal bool                    // its bare names are those of the package under test
	body     *ast.BlockStmt          // the body of the function
	locals   syntax.Locals           // where each name the function declares stands for a local
	testers  syntax.NameSet          // every parameter in it that carries the verdict
	closures map[string]*ast.FuncLit // function literals it gives a name
	acts     syntax.NameSet          // the functions of the package under test that are its act
	named    bool                    // whether its name names those functions
}

// newCtx reads a function declared in file: a test or a helper.
func (s *pkgSource) newCtx(file *testFile, fn *ast.FuncDecl) *testCtx {
	return &testCtx{
		src:      s,
		file:     file,
		internal: s.seesSUT(file),
		body:     fn.Body,
		locals:   syntax.LocalsOf(fn),
		testers:  allTesters(file, fn),
		closures: closuresOf(fn.Body),
		acts:     syntax.NameSet{},
	}
}

// allTesters names every parameter in fn that carries the verdict: its own
// and those of the function literals in it.
func allTesters(file *testFile, fn *ast.FuncDecl) syntax.NameSet {
	names := file.testers(fn.Type)
	ast.Inspect(fn.Body, func(node ast.Node) bool {
		if lit, ok := node.(*ast.FuncLit); ok {
			for name := range file.testers(lit.Type) {
				names.Add(name)
			}
		}
		return true
	})
	return names
}

// closuresOf maps each name given a function literal in body to that literal.
func closuresOf(body *ast.BlockStmt) map[string]*ast.FuncLit {
	found := map[string]*ast.FuncLit{}
	ast.Inspect(body, func(node ast.Node) bool {
		switch decl := node.(type) {
		case *ast.AssignStmt:
			pairLiterals(found, decl.Lhs, decl.Rhs)
		case *ast.ValueSpec:
			pairLiterals(found, syntax.IdentExprs(decl.Names), decl.Values)
		}
		return true
	})
	return found
}

func pairLiterals(found map[string]*ast.FuncLit, names, values []ast.Expr) {
	if len(names) != len(values) {
		return
	}
	for i, value := range values {
		lit, isLit := value.(*ast.FuncLit)
		ident, isIdent := names[i].(*ast.Ident)
		if isLit && isIdent {
			found[ident.Name] = lit
		}
	}
}

// reached names the functions of the package under test that the function
// calls, directly or through its closures and helpers. Literals are read too:
// a subtest runs where it is written.
func (c *testCtx) reached() syntax.NameSet {
	names := syntax.NameSet{}
	ast.Inspect(c.body, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}
		k := c.calleeOf(call)
		if c.declaredBySUT(k) {
			names.Add(k.name)
		}
		if k.kind == kindClosure || k.kind == kindHelper {
			names = names.Union(c.summaryOf(k).callees)
		}
		return true
	})
	return names
}
