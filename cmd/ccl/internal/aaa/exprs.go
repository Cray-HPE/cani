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
	"go/token"
	"slices"

	"github.com/Cray-HPE/cani/cmd/ccl/internal/syntax"
)

// rootName names the variable an expression reads or writes through:
// inv for inv.Modules[id].Name, or "" when there is none.
func rootName(expr ast.Expr) string {
	for {
		switch e := expr.(type) {
		case *ast.Ident:
			return e.Name
		case *ast.SelectorExpr:
			expr = e.X
		case *ast.IndexExpr:
			expr = e.X
		case *ast.SliceExpr:
			expr = e.X
		case *ast.StarExpr:
			expr = e.X
		case *ast.ParenExpr:
			expr = e.X
		default:
			return ""
		}
	}
}

// identsIn names the variables a call reads: its receiver and its arguments.
func identsIn(call *ast.CallExpr) syntax.NameSet {
	names := syntax.NameSet{}
	var collect func(ast.Node) bool
	collect = func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.SelectorExpr:
			ast.Inspect(n.X, collect)
			return false
		case *ast.Ident:
			names.Add(n.Name)
		}
		return true
	}
	if sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok {
		ast.Inspect(sel.X, collect)
	}
	for _, arg := range call.Args {
		ast.Inspect(arg, collect)
	}
	return names
}

// mentions reports whether expr reads one of the variables in names. The
// field a selector picks is not a variable.
func mentions(expr ast.Expr, names syntax.NameSet) bool {
	found := false
	ast.Inspect(expr, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.SelectorExpr:
			found = found || mentions(n.X, names)
			return false
		case *ast.Ident:
			found = found || names[n.Name]
		}
		return !found
	})
	return found
}

// callsAny reports whether expr makes one of the calls.
func callsAny(expr ast.Expr, calls map[*ast.CallExpr]bool) bool {
	found := false
	ast.Inspect(expr, func(node ast.Node) bool {
		if call, ok := node.(*ast.CallExpr); ok && calls[call] {
			found = true
		}
		return !found
	})
	return found
}

// writtenBy returns what a call writes: the map or slice delete and clear
// work on, and what it is handed by address.
func writtenBy(call *ast.CallExpr) []ast.Expr {
	if fun, ok := call.Fun.(*ast.Ident); ok && slices.Contains(syntax.InPlaceBuiltins(), fun.Name) && len(call.Args) > 0 {
		return call.Args[:1]
	}
	var written []ast.Expr
	for _, arg := range call.Args {
		if addr, ok := ast.Unparen(arg).(*ast.UnaryExpr); ok && addr.Op == token.AND {
			written = append(written, addr.X)
		}
	}
	return written
}
