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
	"sort"

	"github.com/Cray-HPE/cani/cmd/ccl/internal/syntax"
)

// eventKind is what a moment of a test does.
type eventKind int

const (
	evAct   eventKind = iota // it calls the act
	evCheck                  // it can fail the test: an assertion
	evGuard                  // it stops a test whose step failed
	eventKinds
)

// event is one act, check or guard, at the moment it happens: the end of its
// call, after its arguments have been worked out.
type event struct {
	kind        eventKind
	pos         token.Pos
	call        *ast.CallExpr
	name        string // the function acted through
	command     bool   // the act is made for its effect: its result is dropped, or only its error kept
	selfChecked bool   // the act is made by a helper that checks it itself
}

// events lists, in the order they happen, the acts, checks and guards of a
// statement. Function literals, deferred and go calls run elsewhere or later,
// so they are left out; a subtest is judged on its own.
func (c *testCtx) events(stmt ast.Stmt) []event {
	x := &extractor{ctx: c, commands: commandCalls(stmt)}
	ast.Inspect(stmt, x.visit)
	sort.SliceStable(x.out, func(i, j int) bool { return x.out[i].pos < x.out[j].pos })
	return x.out
}

type extractor struct {
	ctx      *testCtx
	commands map[*ast.CallExpr]bool
	out      []event
}

func (x *extractor) visit(node ast.Node) bool {
	switch n := node.(type) {
	case *ast.FuncLit, *ast.DeferStmt, *ast.GoStmt:
		return false
	case *ast.IfStmt:
		return x.ifStmt(n)
	case *ast.SwitchStmt, *ast.TypeSwitchStmt, *ast.SelectStmt:
		x.choice(n)
		return false
	case *ast.CallExpr:
		x.call(n)
	}
	return true
}

// ifStmt records a guard as one event, after whatever its init and
// condition call. An if with an else is a choice between its branches.
func (x *extractor) ifStmt(n *ast.IfStmt) bool {
	switch {
	case isGuard(n, x.ctx.testers):
		inspectAll(x.visit, n.Init, n.Cond)
		x.out = append(x.out, event{kind: evGuard, pos: n.End()})
	case n.Else != nil:
		inspectAll(x.visit, n.Init, n.Cond)
		x.alternatives(n.Body, n.Else)
	default:
		return true
	}
	return false
}

func (x *extractor) call(n *ast.CallExpr) {
	k := x.ctx.calleeOf(n)
	switch {
	case k.kind == kindTester:
		x.testerCall(n, k)
	case k.kind == kindClosure || k.kind == kindHelper:
		x.helperCall(n, k)
	case x.ctx.isAct(k):
		x.add(evAct, n, k.name)
	case x.ctx.handsTester(n):
		x.foreignCall(n, k)
	}
}

func (x *extractor) testerCall(n *ast.CallExpr, k callee) {
	if reportMethods[k.name] {
		x.add(evCheck, n, k.name)
	}
}

// helperCall records what a closure or helper does, in the order it does it:
// act first, then check or guard. The checks of a helper that also acts are
// out of sight of the test, so they count as guards: such a helper is a whole
// cycle of its own, or a setup that checks itself.
func (x *extractor) helperCall(n *ast.CallExpr, k callee) {
	s := x.ctx.summaryOf(k)
	acts := s.reaches(x.ctx.acts)
	if acts {
		x.add(evAct, n, k.name)
		x.out[len(x.out)-1].selfChecked = s.checks
	}
	switch {
	case s.checks && !acts:
		x.add(evCheck, n, k.name)
	case s.checks || s.guards:
		x.add(evGuard, n, k.name)
	}
}

// foreignCall judges a helper this tool cannot read by its name, or by the
// name of its package: assertEqual(t, ...), assert.Equal(t, ...).
func (x *extractor) foreignCall(n *ast.CallExpr, k callee) {
	switch {
	case hasAnyPrefix(k.name, checkPrefixes) || hasAnyPrefix(k.qualifier, checkPrefixes):
		x.add(evCheck, n, k.name)
	case hasAnyPrefix(k.name, guardPrefixes) || hasAnyPrefix(k.qualifier, guardPrefixes):
		x.add(evGuard, n, k.name)
	}
}

func (x *extractor) add(kind eventKind, n *ast.CallExpr, name string) {
	x.out = append(x.out, event{kind: kind, pos: n.End(), call: n, name: name, command: x.commands[n]})
}

// commandCalls finds the calls of a statement that are made for their effect:
// a call that is a statement of its own, or whose results are all dropped
// but an error.
func commandCalls(stmt ast.Stmt) map[*ast.CallExpr]bool {
	marked := map[*ast.CallExpr]bool{}
	ast.Inspect(stmt, func(node ast.Node) bool {
		switch s := node.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ExprStmt:
			markCall(marked, s.X)
		case *ast.AssignStmt:
			if len(s.Rhs) == 1 && keepsOnlyErrors(s.Lhs) {
				markCall(marked, s.Rhs[0])
			}
		}
		return true
	})
	return marked
}

func markCall(marked map[*ast.CallExpr]bool, expr ast.Expr) {
	if call, ok := ast.Unparen(expr).(*ast.CallExpr); ok {
		marked[call] = true
	}
}

func keepsOnlyErrors(targets []ast.Expr) bool {
	for _, target := range targets {
		name := identName(target)
		if name != syntax.Blank && !errName(name) {
			return false
		}
	}
	return true
}
