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

// CC-11.I3, package state is put back: what a function changes at package
// level and does not restore.

// stateSetters are the functions of a package that change its state for the
// whole process, just as an assignment to one of its variables would.
var stateSetters = map[string][]string{
	"log": {"SetFlags", "SetOutput", "SetPrefix"},
}

// stateWrite is one place where a function changes package-level state.
type stateWrite struct {
	Name string // the variable, qualified by its package when that is another one
	Pos  token.Pos
}

// checkPackageState reports each package-level variable a function changes
// which nothing puts back when it returns: neither an exit function of its
// own nor one of a helper it calls. What such a function leaves behind
// decides how the tests after it turn out. A variable is reported once, where
// the function first changes it. TestMain and init set the package up once,
// before any test, and are not held to it.
func (s *funcScope) checkPackageState() {
	if s.isSetup() {
		return
	}
	settled := syntax.NameSet{}
	settled.Absorb(s.restores)
	for _, write := range s.writes {
		if !settled[write.Name] {
			settled.Add(write.Name)
			s.report(write.Pos, lint.CritPackageState, write.Name+" changed and not put back")
		}
	}
}

// ownRestores names the variables the function writes on its way out, which
// is where a restore belongs.
func (s *funcScope) ownRestores() syntax.NameSet {
	exits := exitRegions(s.decl)
	restored := syntax.NameSet{}
	for _, write := range s.writes {
		if within(write.Pos, exits) {
			restored.Add(write.Name)
		}
	}
	return restored
}

// callees names the functions of its own package that the function calls.
func (s *funcScope) callees() []string {
	var names []string
	ast.Inspect(s.decl, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}
		if callee, ok := call.Fun.(*ast.Ident); ok && !s.locals.Holds(callee.Name, callee.Pos()) {
			names = append(names, callee.Name)
		}
		return true
	})
	return names
}

// helperKey identifies a function among the tests of one directory, where a
// package and its external test package live side by side.
func (s *funcScope) helperKey(name string) string {
	return s.pkg + "." + name
}

// shareRestores hands every function in the tests of a directory what the
// helpers it calls put back, through any number of calls: a test that sets
// state up with a helper is isolated by the Cleanup that helper registers.
func shareRestores(checkers []*fileChecker) {
	helpers := map[string]*funcScope{}
	var all []*funcScope
	for _, checker := range checkers {
		for _, function := range checker.functions {
			all = append(all, function)
			if function.decl.Recv == nil {
				helpers[function.helperKey(function.decl.Name.Name)] = function
			}
		}
	}
	for changed := true; changed; {
		changed = spreadRestores(all, helpers)
	}
}

// spreadRestores passes what each helper puts back to its callers, one call
// deep, and reports whether that told any of them something new.
func spreadRestores(all []*funcScope, helpers map[string]*funcScope) bool {
	changed := false
	for _, function := range all {
		for _, name := range function.calls {
			helper, ok := helpers[function.helperKey(name)]
			if ok && function.restores.Absorb(helper.restores) {
				changed = true
			}
		}
	}
	return changed
}

// stateWrites lists every change the function makes to package-level state,
// in the order of the source.
func (s *funcScope) stateWrites() []stateWrite {
	var writes []stateWrite
	ast.Inspect(s.decl, func(node ast.Node) bool {
		for _, target := range s.writeTargets(node) {
			if name := s.stateName(target); name != "" {
				writes = append(writes, stateWrite{Name: name, Pos: target.Pos()})
			}
		}
		if setter := s.setterCall(node); setter != nil {
			writes = append(writes, stateWrite{Name: "what " + qualified(setter) + " sets", Pos: setter.Pos()})
		}
		return true
	})
	return writes
}

// writeTargets returns the expressions a node changes: what an assignment or
// an increment writes to, and the map or slice delete and clear work on.
func (s *funcScope) writeTargets(node ast.Node) []ast.Expr {
	switch found := node.(type) {
	case *ast.AssignStmt:
		if found.Tok != token.DEFINE {
			return found.Lhs
		}
	case *ast.IncDecStmt:
		return []ast.Expr{found.X}
	case *ast.CallExpr:
		if len(found.Args) > 0 && s.isBuiltin(found, syntax.InPlaceBuiltins()...) {
			return found.Args[:1]
		}
	}
	return nil
}

// setterCall returns the function a node calls when it is one of
// stateSetters: log.SetOutput changes what every later test logs to.
func (s *funcScope) setterCall(node ast.Node) *ast.SelectorExpr {
	call, ok := node.(*ast.CallExpr)
	if !ok {
		return nil
	}
	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return nil
	}
	importPath, imported := s.importOf(selector.X)
	if !imported || !slices.Contains(stateSetters[importPath], selector.Sel.Name) {
		return nil
	}
	return selector
}

// stateName names the package-level variable an expression writes to or into,
// or returns "" when the expression belongs to the function.
func (s *funcScope) stateName(target ast.Expr) string {
	for {
		switch found := target.(type) {
		case *ast.Ident:
			return s.ownVariable(found)
		case *ast.SelectorExpr:
			if _, imported := s.importOf(found.X); imported {
				return qualified(found)
			}
			target = found.X
		case *ast.IndexExpr:
			target = found.X
		case *ast.StarExpr:
			target = found.X
		case *ast.ParenExpr:
			target = found.X
		default:
			return ""
		}
	}
}

// ownVariable returns the name of ident when it is a package-level variable
// of the package under test and not a local of the same name.
func (s *funcScope) ownVariable(ident *ast.Ident) string {
	if s.locals.Holds(ident.Name, ident.Pos()) || !s.globals[ident.Name] {
		return ""
	}
	return ident.Name
}
