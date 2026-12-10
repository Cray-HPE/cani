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
	"slices"
	"testing"
)

func TestLocalsHoldANameOnlyWhereItsDeclarationReaches(t *testing.T) {
	cases := []struct {
		name string
		body string // a function that uses x as the qualifier of selectors
		want []bool // for each such use, in source order: is x a local there?
	}{
		{"the package before a local of its name", "func f() { x := x.New(); x.Use() }", []bool{false, true}},
		{"a local inside its block only", "func f() { if true { x := 1; x.Use() }; x.Use() }", []bool{true, false}},
		{"a parameter", "func f(x T) { x.Use() }", []bool{true}},
		{"a parameter of a function literal", "func f() { g := func(x T) { x.Use() }; x.Use(); _ = g }", []bool{true, false}},
		{"a range variable", "func f(xs []T) { for _, x := range xs { x.Use() }; x.Use() }", []bool{true, false}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			fn := firstFunc(t, parseFile(t, "package demo\n\n"+testCase.body+"\n"))

			locals := LocalsOf(fn)

			if got := qualifiersHeld(fn, locals); !slices.Equal(got, testCase.want) {
				t.Errorf("held = %v, want %v", got, testCase.want)
			}
		})
	}
}

// qualifiersHeld reports, for each selector of fn qualified by x, whether x
// stands for a local where it is used.
func qualifiersHeld(fn *ast.FuncDecl, locals Locals) []bool {
	var held []bool
	ast.Inspect(fn.Body, func(node ast.Node) bool {
		selector, ok := node.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		if ident, ok := selector.X.(*ast.Ident); ok && ident.Name == "x" {
			held = append(held, locals.Holds(ident.Name, ident.Pos()))
		}
		return true
	})
	return held
}
