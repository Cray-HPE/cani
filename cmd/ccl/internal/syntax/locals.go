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

package syntax

import (
	"go/ast"
	"go/token"
)

// Reading a function: where each name it declares stands for a local. The
// linter and the judge both ask it, so that they agree on whether `uuid.New`
// calls the package or a method of a local.

// binding is where one declaration of a name holds: from the end of the
// statement that declares it to the end of the block it is declared in.
type binding struct {
	From, To token.Pos
}

// Locals records, for each name a function declares, where the name
// stands for a local. It follows the scope rules of the language, so that
// `uuid := uuid.New()` still calls the package, and a package-level variable
// written before a local of the same name is declared is still seen.
type Locals map[string][]binding

// LocalsOf collects the scopes of every name a declaration declares inside
// it: the receiver, parameters and results of a function, and what its body
// and the function literals in it declare. Given the declaration of a
// package-level value, it collects what the function literals in the value
// declare, as a suite of Ginkgo specs does in var _ = Describe(...).
func LocalsOf(decl ast.Node) Locals {
	scopes := Locals{}
	var enclosing []ast.Node
	ast.Inspect(decl, func(node ast.Node) bool {
		if node == nil {
			enclosing = enclosing[:len(enclosing)-1]
			return true
		}
		scopes.declare(node, scopeEnd(enclosing))
		enclosing = append(enclosing, node)
		return true
	})
	return scopes
}

// Holds reports whether name stands for a local of the function at pos.
func (l Locals) Holds(name string, pos token.Pos) bool {
	for _, declared := range l[name] {
		if declared.From <= pos && pos < declared.To {
			return true
		}
	}
	return false
}

// declare records the names node declares; those of a statement hold from
// its end to end, where the block around it closes.
func (l Locals) declare(node ast.Node, end token.Pos) {
	switch found := node.(type) {
	case *ast.FuncDecl:
		l.bindSignature(found.Body, found.Recv, found.Type.Params, found.Type.Results)
	case *ast.FuncLit:
		l.bindSignature(found.Body, found.Type.Params, found.Type.Results)
	case *ast.AssignStmt:
		if found.Tok == token.DEFINE {
			l.bindTargets(found.Lhs, found.End(), end)
		}
	case *ast.RangeStmt:
		if found.Tok == token.DEFINE {
			l.bindTargets([]ast.Expr{found.Key, found.Value}, found.Body.Pos(), found.End())
		}
	case *ast.ValueSpec:
		l.bindNames(found.Names, found.End(), end)
	case *ast.TypeSpec:
		l.bindNames([]*ast.Ident{found.Name}, found.Pos(), end)
	}
}

// bindSignature records the names a function is called with, which hold
// throughout its body.
func (l Locals) bindSignature(body *ast.BlockStmt, lists ...*ast.FieldList) {
	for _, list := range lists {
		for _, field := range fieldsOf(list) {
			l.bindNames(field.Names, body.Pos(), body.End())
		}
	}
}

func fieldsOf(list *ast.FieldList) []*ast.Field {
	if list == nil {
		return nil
	}
	return list.List
}

// bindTargets records the identifiers among the targets of a := statement.
func (l Locals) bindTargets(targets []ast.Expr, from, to token.Pos) {
	for _, target := range targets {
		if name, ok := target.(*ast.Ident); ok {
			l.bindNames([]*ast.Ident{name}, from, to)
		}
	}
}

func (l Locals) bindNames(names []*ast.Ident, from, to token.Pos) {
	for _, name := range names {
		if name.Name != Blank {
			l[name.Name] = append(l[name.Name], binding{From: from, To: to})
		}
	}
}

// scopeEnd returns where the innermost scope around a node closes, given the
// nodes that enclose it, outermost first.
func scopeEnd(enclosing []ast.Node) token.Pos {
	for index := len(enclosing) - 1; index >= 0; index-- {
		if opensScope(enclosing[index]) {
			return enclosing[index].End()
		}
	}
	return token.NoPos
}

// opensScope reports whether what a node declares ends with the node.
func opensScope(node ast.Node) bool {
	switch node.(type) {
	case *ast.BlockStmt, *ast.IfStmt, *ast.ForStmt, *ast.RangeStmt, *ast.SwitchStmt, *ast.TypeSwitchStmt,
		*ast.SelectStmt, *ast.CaseClause, *ast.CommClause, *ast.FuncLit, *ast.FuncDecl:
		return true
	}
	return false
}
