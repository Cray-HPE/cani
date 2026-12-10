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
	"slices"

	"github.com/Cray-HPE/cani/cmd/ccl/internal/lint"
	"github.com/Cray-HPE/cani/cmd/ccl/internal/syntax"
)

// Reading a test file: what the file and each of its functions declare,
// import and are handed.

// examplePrefix starts the name of a function the go tool runs as an example.
const examplePrefix = "Example"

// runPrefixes start the names of the functions the go tool runs: tests,
// benchmarks, fuzz targets and examples.
var runPrefixes = []string{syntax.TestPrefix, "Benchmark", "Fuzz", examplePrefix}

// fileChecker gathers the findings of one test file.
type fileChecker struct {
	fset      *token.FileSet
	path      string
	pkg       string            // the package clause; helpers are shared within it
	imports   map[string]string // the name an import goes by -> its path
	globals   syntax.NameSet    // the package-level variables of the file's package
	banned    bannedIndex       // the names a test should not call, the policy's included
	values    []*ast.GenDecl    // the declarations outside functions
	functions []*funcScope
	findings  []lint.Finding
	tests     int
	runs      bool // the file declares a function the go tool runs
}

func newFileChecker(fset *token.FileSet, file sourceFile, globals syntax.NameSet, banned bannedIndex) *fileChecker {
	checker := &fileChecker{
		fset:    fset,
		path:    file.Path,
		pkg:     file.AST.Name.Name,
		imports: syntax.ImportNames(file.AST),
		globals: globals,
		banned:  banned,
	}
	for _, decl := range file.AST.Decls {
		checker.addDecl(decl)
	}
	return checker
}

func (c *fileChecker) addDecl(decl ast.Decl) {
	switch node := decl.(type) {
	case *ast.FuncDecl:
		if node.Body != nil {
			c.functions = append(c.functions, newFuncScope(c, node))
			c.runs = c.runs || runsUnderGoTest(node)
		}
	case *ast.GenDecl:
		if node.Tok != token.IMPORT {
			c.values = append(c.values, node)
		}
	}
}

func (c *fileChecker) report(pos token.Pos, criterion, detail string) {
	c.findings = append(c.findings, lint.Finding{
		Path:      c.path,
		Line:      c.fset.Position(pos).Line,
		Criterion: criterion,
		Detail:    detail,
	})
}

// check applies every detector to the file: those that hold outside
// functions too, then each function in turn.
func (c *fileChecker) check() {
	for _, decl := range c.values {
		outside := &funcScope{fileChecker: c, locals: syntax.LocalsOf(decl), body: decl}
		for _, detector := range funcDetectors() {
			if detector.Outside {
				detector.Detect(outside, decl)
			}
		}
	}
	for _, function := range c.functions {
		function.check()
	}
}

// testerNames collects the parameters of decl, and of the function literals
// in it, that carry the verdict of a test.
func (c *fileChecker) testerNames(decl *ast.FuncDecl) syntax.NameSet {
	testers := syntax.NameSet{}
	ast.Inspect(decl, func(node ast.Node) bool {
		if field, ok := node.(*ast.Field); ok && syntax.TestingType(c.imports, field.Type) != "" {
			testers.AddIdents(field.Names)
		}
		return true
	})
	return testers
}

// funcScope is a fileChecker looking at one function: what the function
// declares itself, which of its parameters carry the verdict of a test, and
// what it does to the state of its package.
type funcScope struct {
	*fileChecker
	decl     *ast.FuncDecl
	locals   syntax.Locals
	body     ast.Node // where the values given to its locals are written
	testers  syntax.NameSet
	writes   []stateWrite   // every change to package-level state, in source order
	calls    []string       // the functions of its own package that it calls
	restores syntax.NameSet // the package-level variables put back when it returns
}

func newFuncScope(checker *fileChecker, decl *ast.FuncDecl) *funcScope {
	scope := &funcScope{fileChecker: checker, decl: decl, locals: syntax.LocalsOf(decl), body: decl.Body,
		testers: checker.testerNames(decl)}
	scope.writes = scope.stateWrites()
	scope.calls = scope.callees()
	scope.restores = scope.ownRestores()
	return scope
}

// check counts the function if it is a test, and applies every detector to
// it.
func (s *funcScope) check() {
	if s.isTest() {
		s.tests++
	}
	for _, detector := range funcDetectors() {
		detector.Detect(s, s.decl)
	}
}

// isTest reports whether the function is a test the go tool runs:
// TestXxx(*testing.T).
func (s *funcScope) isTest() bool {
	return s.decl != nil && syntax.IsTest(s.imports, s.decl)
}

// isTestMain reports whether the function is the TestMain of its package.
func (s *funcScope) isTestMain() bool {
	return s.decl != nil && s.decl.Recv == nil && s.decl.Name.Name == testMainName
}

// isSetup reports whether the function sets up the run of the whole package:
// TestMain, or an init function. Either runs once, before any test, where
// nothing that takes t reaches.
func (s *funcScope) isSetup() bool {
	return s.isTestMain() || (s.decl != nil && s.decl.Recv == nil && s.decl.Name.Name == initName)
}

// isExample reports whether the function is an example the go tool runs:
// ExampleXxx().
func (s *funcScope) isExample() bool {
	return s.decl != nil && s.decl.Recv == nil && syntax.RunsAs(s.decl.Name.Name, examplePrefix) &&
		s.decl.Type.Params.NumFields() == 0
}

// runsUnderGoTest reports whether the go tool runs the function by its name:
// a test, a benchmark, a fuzz target or an example. TestMain runs the others
// and is not one of them.
func runsUnderGoTest(decl *ast.FuncDecl) bool {
	if decl.Recv != nil || decl.Name.Name == testMainName {
		return false
	}
	return slices.ContainsFunc(runPrefixes, func(prefix string) bool { return syntax.RunsAs(decl.Name.Name, prefix) })
}

// importOf returns the import path an expression names, when the expression
// is a package and not a local of the same name.
func (s *funcScope) importOf(expr ast.Expr) (string, bool) {
	ident, ok := expr.(*ast.Ident)
	if !ok || s.locals.Holds(ident.Name, ident.Pos()) {
		return "", false
	}
	importPath, ok := s.imports[ident.Name]
	return importPath, ok
}

// isBuiltin reports whether call invokes one of the named builtins, and not
// something the code declared under that name.
func (s *funcScope) isBuiltin(call *ast.CallExpr, names ...string) bool {
	ident, ok := call.Fun.(*ast.Ident)
	return ok && !s.locals.Holds(ident.Name, ident.Pos()) && !s.globals[ident.Name] && slices.Contains(names, ident.Name)
}

// testerCall returns the selector of a call to one of methods on a value that
// carries the verdict of a test.
func (s *funcScope) testerCall(call *ast.CallExpr, methods map[string]bool) (*ast.SelectorExpr, bool) {
	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || !methods[selector.Sel.Name] {
		return nil, false
	}
	receiver, ok := selector.X.(*ast.Ident)
	return selector, ok && s.testers[receiver.Name]
}

// qualified renders a selector the way the source spells it.
func qualified(selector *ast.SelectorExpr) string {
	if qualifier, ok := selector.X.(*ast.Ident); ok {
		return qualifier.Name + "." + selector.Sel.Name
	}
	return selector.Sel.Name
}

// testMainName is the function the go tool hands the whole run of a package.
const testMainName = "TestMain"

// initName is the function a package runs when it is loaded.
const initName = "init"

// Methods of a testing.T-like value, by what they do to the verdict.
var (
	failMethods = syntax.FailMethods()
	skipMethods = map[string]bool{"Skip": true, "Skipf": true, "SkipNow": true}
	runMethods  = map[string]bool{syntax.RunMethod: true}
)
