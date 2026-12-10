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

	"github.com/Cray-HPE/cani/cmd/ccl/internal/syntax"
)

// CC-11.I3, package state is put back: where a restore counts, on the way out
// of a function.

// cleanupMethod registers a function to run when the test ends.
const cleanupMethod = "Cleanup"

// exitRegions returns the parts of decl that run on its way out, or that it
// hands to its caller to run later: the functions it defers, registers with
// Cleanup or returns, written in place or held in a local, and the calls it
// defers directly. A change to package state made there puts the state back.
func exitRegions(decl *ast.FuncDecl) []ast.Node {
	closures := localClosures(decl)
	var regions []ast.Node
	ast.Inspect(decl, func(node ast.Node) bool {
		regions = append(regions, exitRegion(node, closures)...)
		return true
	})
	return regions
}

// exitRegion returns what a defer statement, a Cleanup call or a return
// statement runs or hands on, and nothing for any other node.
func exitRegion(node ast.Node, closures map[string]*ast.FuncLit) []ast.Node {
	switch found := node.(type) {
	case *ast.DeferStmt:
		if literal := closureOf(found.Call.Fun, closures); literal != nil {
			return []ast.Node{literal}
		}
		return []ast.Node{found}
	case *ast.CallExpr:
		if literal := closureOf(cleanupArgument(found), closures); literal != nil {
			return []ast.Node{literal}
		}
	case *ast.ReturnStmt:
		return returnedClosures(found, closures)
	}
	return nil
}

// returnedClosures returns the function literals a return statement hands to
// the caller: `return func() { state = previous }` is a restore the caller
// defers.
func returnedClosures(returned *ast.ReturnStmt, closures map[string]*ast.FuncLit) []ast.Node {
	var regions []ast.Node
	for _, result := range returned.Results {
		if literal := closureOf(result, closures); literal != nil {
			regions = append(regions, literal)
		}
	}
	return regions
}

// closureOf returns the function literal an expression is, or the one the
// local it names holds.
func closureOf(expr ast.Expr, closures map[string]*ast.FuncLit) *ast.FuncLit {
	switch found := expr.(type) {
	case *ast.FuncLit:
		return found
	case *ast.Ident:
		return closures[found.Name]
	}
	return nil
}

// localClosures maps each local of decl that is given a function literal to
// that literal: `restore := func() { ... }`.
func localClosures(decl *ast.FuncDecl) map[string]*ast.FuncLit {
	closures := map[string]*ast.FuncLit{}
	ast.Inspect(decl, func(node ast.Node) bool {
		switch found := node.(type) {
		case *ast.AssignStmt:
			bindClosures(closures, found.Lhs, found.Rhs)
		case *ast.ValueSpec:
			bindClosures(closures, syntax.IdentExprs(found.Names), found.Values)
		}
		return true
	})
	return closures
}

// bindClosures records the names that are paired with a function literal.
func bindClosures(closures map[string]*ast.FuncLit, names, values []ast.Expr) {
	if len(names) != len(values) {
		return
	}
	for index, value := range values {
		name, named := names[index].(*ast.Ident)
		if literal, ok := value.(*ast.FuncLit); ok && named {
			closures[name.Name] = literal
		}
	}
}

func cleanupArgument(call *ast.CallExpr) ast.Expr {
	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || selector.Sel.Name != cleanupMethod || len(call.Args) != 1 {
		return nil
	}
	return call.Args[0]
}

func within(pos token.Pos, regions []ast.Node) bool {
	for _, region := range regions {
		if region.Pos() <= pos && pos < region.End() {
			return true
		}
	}
	return false
}
