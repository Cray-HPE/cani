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

	"github.com/Cray-HPE/cani/cmd/ccl/internal/syntax"
)

// testFile is one _test.go file and the names its imports go by.
type testFile struct {
	fset    *token.FileSet
	ast     *ast.File
	path    string
	imports map[string]string // name -> import path
}

func newTestFile(fset *token.FileSet, file File) *testFile {
	return &testFile{fset: fset, ast: file.AST, path: file.Path, imports: syntax.ImportNames(file.AST)}
}

func (f *testFile) line(pos token.Pos) int {
	return f.fset.Position(pos).Line
}

// testers names the parameters of a function that carry the verdict.
func (f *testFile) testers(fn *ast.FuncType) syntax.NameSet {
	names := syntax.NameSet{}
	if fn.Params == nil {
		return names
	}
	for _, field := range fn.Params.List {
		if syntax.TestingType(f.imports, field.Type) != "" {
			names.AddIdents(field.Names)
		}
	}
	return names
}

// tests returns the TestXxx(*testing.T) functions of the file.
func (f *testFile) tests() []*ast.FuncDecl {
	var found []*ast.FuncDecl
	for _, decl := range f.ast.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok && syntax.IsTest(f.imports, fn) {
			found = append(found, fn)
		}
	}
	return found
}
