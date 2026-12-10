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
	"strconv"

	"github.com/Cray-HPE/cani/cmd/ccl/internal/syntax"
)

// callKind is what a call invokes, as far as syntax tells.
type callKind int

const (
	kindOther    callKind = iota // a function value, a conversion or a literal
	kindBuiltin                  // len, append and the like
	kindTester                   // a method of testing.T and its like
	kindClosure                  // a function literal the test names
	kindHelper                   // a function declared in a test file
	kindFunc                     // a function called by its bare name
	kindMethod                   // a method of a value
	kindSUT                      // a function of the package under test, through its import
	kindImported                 // a function of another package
)

// builtins are the predeclared functions and conversions.
var builtins = syntax.NameSet{
	"append": true, "cap": true, "clear": true, "close": true, "complex": true, "copy": true, "delete": true,
	"imag": true, "len": true, "make": true, "max": true, "min": true, "new": true, "panic": true,
	"print": true, "println": true, "real": true, "recover": true, "any": true, "bool": true, "byte": true,
	"complex64": true, "complex128": true, "error": true, "float32": true, "float64": true, "int": true,
	"int8": true, "int16": true, "int32": true, "int64": true, "rune": true, "string": true, "uint": true,
	"uint8": true, "uint16": true, "uint32": true, "uint64": true, "uintptr": true,
}

// callee is the function a call invokes.
type callee struct {
	name      string
	kind      callKind
	qualifier string // the name of the package it is imported from, if any
}

// calleeOf works out what a call invokes.
func (c *testCtx) calleeOf(call *ast.CallExpr) callee {
	fun := ast.Unparen(call.Fun)
	switch generic := fun.(type) {
	case *ast.IndexExpr:
		fun = generic.X
	case *ast.IndexListExpr:
		fun = generic.X
	}
	switch f := fun.(type) {
	case *ast.Ident:
		return c.identCallee(f)
	case *ast.SelectorExpr:
		return c.selectorCallee(f)
	}
	return callee{kind: kindOther}
}

func (c *testCtx) identCallee(ident *ast.Ident) callee {
	name := ident.Name
	switch {
	case c.closures[name] != nil:
		return callee{name: name, kind: kindClosure}
	case c.locals.Holds(name, ident.Pos()):
		return callee{name: name, kind: kindOther}
	case c.src.helpers[name] != nil:
		return callee{name: name, kind: kindHelper}
	case builtins[name] && !c.src.sut.decls[name]:
		return callee{name: name, kind: kindBuiltin}
	}
	return callee{name: name, kind: kindFunc}
}

func (c *testCtx) selectorCallee(sel *ast.SelectorExpr) callee {
	name := sel.Sel.Name
	qualifier, ok := sel.X.(*ast.Ident)
	switch {
	case !ok:
		return callee{name: name, kind: kindMethod}
	case c.testers[qualifier.Name]:
		return callee{name: name, kind: kindTester}
	case c.locals.Holds(qualifier.Name, qualifier.Pos()) || c.file.imports[qualifier.Name] == "":
		return callee{name: name, kind: kindMethod}
	case c.isSUTImport(c.file.imports[qualifier.Name]):
		return callee{name: name, kind: kindSUT}
	}
	return callee{name: name, kind: kindImported, qualifier: qualifier.Name}
}

// isSUTImport reports whether an import is the package under test, as it is
// in an external test package.
func (c *testCtx) isSUTImport(importPath string) bool {
	return c.src.isSUTPath(importPath)
}

// seesSUT reports whether the bare names of a file are those of the package
// under test: the file belongs to it, or dot-imports it.
func (s *pkgSource) seesSUT(file *testFile) bool {
	if file.ast.Name.Name == s.sut.name {
		return true
	}
	for _, spec := range file.ast.Imports {
		if spec.Name != nil && spec.Name.Name == "." && s.isSUTPath(unquoted(spec.Path.Value)) {
			return true
		}
	}
	return false
}

// declaredBySUT reports whether a callee is declared by the package under test.
func (c *testCtx) declaredBySUT(k callee) bool {
	switch k.kind {
	case kindFunc:
		return c.internal && c.src.sut.decls[k.name]
	case kindSUT, kindMethod:
		return c.src.sut.decls[k.name]
	}
	return false
}

// isAct reports whether a call invokes the act of the test itself.
func (c *testCtx) isAct(k callee) bool {
	return c.acts[k.name] && c.declaredBySUT(k)
}

// handsTester reports whether a call passes the verdict on to what it calls.
func (c *testCtx) handsTester(call *ast.CallExpr) bool {
	for _, arg := range call.Args {
		if ident, ok := arg.(*ast.Ident); ok && c.testers[ident.Name] {
			return true
		}
	}
	return false
}

// unquoted returns the text of a string literal, or the literal itself when
// it cannot be read.
func unquoted(literal string) string {
	if text, err := strconv.Unquote(literal); err == nil {
		return text
	}
	return literal
}
