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
	"path"
	"strings"

	"github.com/Cray-HPE/cani/cmd/ccl/internal/syntax"
)

// xtestTail ends the name of a package of external tests.
const xtestTail = "_test"

// pkgSource is one directory: its test files and what the code under test
// declares.
type pkgSource struct {
	dir     string // the directory of the files
	tests   []*testFile
	sut     sutInfo
	helpers map[string]*helperFunc // functions of the test files, by name
	sums    map[ast.Node]*summary  // what each helper and closure was found to do
}

// sutInfo is the package under test as its tests see it.
type sutInfo struct {
	name  string         // package name
	decls syntax.NameSet // the functions and methods it declares
}

// helperFunc is a function declared in a test file of the package.
type helperFunc struct {
	decl *ast.FuncDecl
	file *testFile
}

// newPackage sorts the files of a directory into its tests and the code
// under test.
func newPackage(fset *token.FileSet, files []File) *pkgSource {
	src := &pkgSource{sut: sutInfo{decls: syntax.NameSet{}}, helpers: map[string]*helperFunc{}, sums: map[ast.Node]*summary{}}
	for _, file := range files {
		if syntax.Hidden(path.Base(file.Path)) {
			continue
		}
		src.dir = path.Dir(file.Path)
		if strings.HasSuffix(file.Path, syntax.TestSuffix) {
			src.addTestFile(newTestFile(fset, file))
		} else {
			src.addCodeFile(file.AST)
		}
	}
	src.settleName()
	return src
}

func (s *pkgSource) addTestFile(tf *testFile) {
	s.tests = append(s.tests, tf)
	for _, decl := range tf.ast.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Body != nil {
			s.helpers[fn.Name.Name] = &helperFunc{decl: fn, file: tf}
		}
	}
}

func (s *pkgSource) addCodeFile(file *ast.File) {
	if s.sut.name == "" {
		s.sut.name = file.Name.Name
	}
	for _, decl := range file.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok {
			s.sut.decls.Add(fn.Name.Name)
		}
	}
}

// settleName names the package under test after its external tests when the
// directory holds no code of its own.
func (s *pkgSource) settleName() {
	if s.sut.name == "" && len(s.tests) > 0 {
		s.sut.name = strings.TrimSuffix(s.tests[0].ast.Name.Name, xtestTail)
	}
}

// isSUTPath reports whether an import path names the package under test: it
// ends in the directory of the files, as the module path of the package does.
// Without a directory to go by, the last element of the path must be the
// name of the package.
func (s *pkgSource) isSUTPath(importPath string) bool {
	if s.dir == "" || s.dir == "." {
		return path.Base(importPath) == s.sut.name
	}
	return importPath == s.dir || strings.HasSuffix(importPath, "/"+s.dir)
}
