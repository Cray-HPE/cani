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
	"strings"

	"github.com/Cray-HPE/cani/cmd/ccl/internal/syntax"
)

// Methods of a testing.T-like value, by what they do to the verdict.
var (
	reportMethods = syntax.FailMethods()
	stopMethods   = syntax.NameSet{"Fatal": true, "Fatalf": true, "FailNow": true, "Skip": true, "Skipf": true, "SkipNow": true}
	quietMethods  = syntax.NameSet{"Log": true, "Logf": true, "Helper": true}
)

// Prefixes of the names of helpers this tool cannot read, by what they do
// when they are handed the test: check a result, or stop a test whose step
// failed.
var (
	checkPrefixes = []string{"assert", "check", "expect", "verify"}
	guardPrefixes = []string{"require", "must"}
)

// okNames are the flags a comma-ok form or a lookup sets.
var okNames = syntax.NameSet{"ok": true, "found": true, "exists": true, "present": true}

// isGuard reports whether an if statement only stops a test whose step
// failed: if err != nil { t.Fatal(err) }, if x == nil { t.Fatal() } or
// if !ok { t.Fatal() }. A guard checks that a step worked, not what it did,
// so it never counts as an assertion. err != nil may also just be reported
// and counted; the others must stop the test.
func isGuard(n *ast.IfStmt, testers syntax.NameSet) bool {
	if n.Else != nil {
		return false
	}
	errorsOnly, ok := guardCondition(n.Cond)
	if !ok {
		return false
	}
	stops, reports := reportsOnly(n.Body, testers)
	return reports && (stops || errorsOnly)
}

// guardCondition reports whether cond is a disjunction of err != nil,
// x == nil and !ok, and whether every part of it is err != nil.
func guardCondition(cond ast.Expr) (errorsOnly, ok bool) {
	cond = ast.Unparen(cond)
	if either, isOr := cond.(*ast.BinaryExpr); isOr && either.Op == token.LOR {
		leftErrors, leftOK := guardCondition(either.X)
		rightErrors, rightOK := guardCondition(either.Y)
		return leftErrors && rightErrors, leftOK && rightOK
	}
	switch atom := cond.(type) {
	case *ast.BinaryExpr:
		return nilComparison(atom)
	case *ast.UnaryExpr:
		return false, atom.Op == token.NOT && okFlag(identName(atom.X))
	}
	return false, false
}

// nilComparison accepts err != nil and x == nil. err == nil, with a report,
// is the assertion that an error was wanted.
func nilComparison(cmp *ast.BinaryExpr) (errorsOnly, ok bool) {
	if identName(cmp.Y) != "nil" {
		return false, false
	}
	isErr := errName(identName(cmp.X))
	switch {
	case cmp.Op == token.NEQ && isErr:
		return true, true
	case cmp.Op == token.EQL && !isErr:
		return false, true
	}
	return false, false
}

// okFlag reports whether name is a flag that says a lookup found something.
func okFlag(name string) bool {
	lower := strings.ToLower(name)
	return okNames[lower] || strings.HasPrefix(lower, "ok") || strings.HasSuffix(lower, "ok")
}

func errName(name string) bool {
	lower := strings.ToLower(name)
	return strings.HasSuffix(lower, "err") || strings.HasSuffix(lower, "error")
}

// identName returns the name of an identifier or of the field a selector
// picks, or "" for any other expression.
func identName(expr ast.Expr) string {
	switch e := ast.Unparen(expr).(type) {
	case *ast.Ident:
		return e.Name
	case *ast.SelectorExpr:
		return e.Sel.Name
	}
	return ""
}

// reportsOnly reads a block that reports to the test and otherwise only
// keeps books: whether it stops the test, and whether it reports at all.
func reportsOnly(body *ast.BlockStmt, testers syntax.NameSet) (stops, reports bool) {
	for _, stmt := range body.List {
		method, ok := reportStmt(stmt, testers)
		if !ok && !isBookkeeping(stmt) {
			return false, false
		}
		if ok {
			reports = reports || reportsOrStops(method)
			stops = stops || stopsTest(method)
		}
	}
	return stops, reports
}

// reportsOrStops reports whether a testing method, or a return or branch
// (""), tells the test something.
func reportsOrStops(method string) bool {
	return reportMethods[method] || stopsTest(method)
}

// stopsTest reports whether a testing method, or a return or branch (""),
// ends the test or the case.
func stopsTest(method string) bool {
	return method == "" || stopMethods[method]
}

// isBookkeeping reports whether a statement only cleans up or keeps count:
// a call made for its effect, an assignment or an increment.
func isBookkeeping(stmt ast.Stmt) bool {
	switch s := stmt.(type) {
	case *ast.ExprStmt:
		_, isCall := s.X.(*ast.CallExpr)
		return isCall
	case *ast.AssignStmt, *ast.IncDecStmt:
		return true
	}
	return false
}

// reportStmt returns the testing method a statement calls, or "" for a
// return, break or continue, which stop the test or the case. It is false for
// anything else.
func reportStmt(stmt ast.Stmt, testers syntax.NameSet) (string, bool) {
	switch s := stmt.(type) {
	case *ast.ReturnStmt, *ast.BranchStmt:
		return "", true
	case *ast.ExprStmt:
		method := testerMethod(s.X, testers)
		return method, reportMethods[method] || stopMethods[method] || quietMethods[method]
	}
	return "", false
}

// testerMethod returns the method of a testing value that expr calls.
func testerMethod(expr ast.Expr, testers syntax.NameSet) string {
	call, ok := expr.(*ast.CallExpr)
	if !ok {
		return ""
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return ""
	}
	if receiver, ok := sel.X.(*ast.Ident); ok && testers[receiver.Name] {
		return sel.Sel.Name
	}
	return ""
}

func hasAnyPrefix(name string, prefixes []string) bool {
	lower := strings.ToLower(name)
	for _, prefix := range prefixes {
		if strings.HasPrefix(lower, prefix) {
			return true
		}
	}
	return false
}
