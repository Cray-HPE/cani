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

// Package syntax holds what the linter and its judge of arrange, act, assert
// both read off the syntax of a Go file, so that the two cannot disagree on
// it: sets of names, the names the imports of a file go by, where a name
// stands for a local, what the go tool takes for a test, and the files it
// passes over.
package syntax

import "go/ast"

// Blank is the identifier that names nothing.
const Blank = "_"

// NameSet is a set of identifiers. The blank identifier is never in one.
type NameSet map[string]bool

// Add puts a name in the set.
func (s NameSet) Add(name string) {
	if name != Blank {
		s[name] = true
	}
}

// AddIdents puts the name of each identifier in the set.
func (s NameSet) AddIdents(idents []*ast.Ident) {
	for _, ident := range idents {
		s.Add(ident.Name)
	}
}

// Absorb adds every name of other and reports whether any of them was new.
func (s NameSet) Absorb(other NameSet) bool {
	before := len(s)
	for name := range other {
		s.Add(name)
	}
	return len(s) > before
}

// Union returns a new set holding the names of both.
func (s NameSet) Union(other NameSet) NameSet {
	both := NameSet{}
	both.Absorb(s)
	both.Absorb(other)
	return both
}

// IdentExprs returns identifiers as the expressions they are.
func IdentExprs(idents []*ast.Ident) []ast.Expr {
	exprs := make([]ast.Expr, 0, len(idents))
	for _, ident := range idents {
		exprs = append(exprs, ident)
	}
	return exprs
}

// InPlaceBuiltins names the builtins that change the map or slice they are
// given.
func InPlaceBuiltins() []string {
	return []string{"delete", "clear"}
}
