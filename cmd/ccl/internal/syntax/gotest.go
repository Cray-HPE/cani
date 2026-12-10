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
	"strings"
	"unicode"
	"unicode/utf8"
)

// TestPrefix starts the name of every function the go tool runs as a test.
const TestPrefix = "Test"

// TestingPath is the package whose T, B, F and TB carry the verdict of a test.
const TestingPath = "testing"

// TestType is the type of package testing the go tool hands to a test.
const TestType = "T"

// RunMethod is the method of a testing.T that runs a subtest.
const RunMethod = "Run"

// testerTypes are the types of package testing that carry a verdict.
var testerTypes = map[string]bool{TestType: true, "B": true, "F": true, "TB": true}

// FailMethods names the methods of a testing.T, B, F or TB that fail the test
// they are called on.
func FailMethods() NameSet {
	return NameSet{"Error": true, "Errorf": true, "Fatal": true, "Fatalf": true, "Fail": true, "FailNow": true}
}

// TestingType returns T, B, F or TB when expr is that type of package
// testing, or a pointer to it. imports holds the names the imports of the
// file go by.
func TestingType(imports map[string]string, expr ast.Expr) string {
	if pointer, ok := expr.(*ast.StarExpr); ok {
		expr = pointer.X
	}
	selector, ok := expr.(*ast.SelectorExpr)
	if !ok || !testerTypes[selector.Sel.Name] {
		return ""
	}
	qualifier, ok := selector.X.(*ast.Ident)
	if !ok || imports[qualifier.Name] != TestingPath {
		return ""
	}
	return selector.Sel.Name
}

// IsTest reports whether decl is a test the go tool runs: a function with a
// body and no receiver, named as a test, that takes a *testing.T and nothing
// else.
func IsTest(imports map[string]string, decl *ast.FuncDecl) bool {
	if decl.Recv != nil || decl.Body == nil || !RunsAs(decl.Name.Name, TestPrefix) {
		return false
	}
	params := decl.Type.Params.List
	return len(params) == 1 && len(params[0].Names) <= 1 && TestingType(imports, params[0].Type) == TestType
}

// RunsAs applies the rule of the go tool to a name and the prefix of a kind
// of function it runs: the prefix, then nothing or a rune that is not lower
// case.
func RunsAs(name, prefix string) bool {
	rest, found := strings.CutPrefix(name, prefix)
	if !found {
		return false
	}
	next, _ := utf8.DecodeRuneInString(rest)
	return rest == "" || !unicode.IsLower(next)
}
