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
	"fmt"
	"go/ast"

	"github.com/Cray-HPE/cani/cmd/ccl/internal/syntax"
)

// judgeAll judges every test of the package, file by file.
func (s *pkgSource) judgeAll() []Verdict {
	var all []Verdict
	for _, file := range s.tests {
		for _, fn := range file.tests() {
			all = append(all, s.judge(file, fn))
		}
	}
	return all
}

// judge finds the act of a test, follows each of its scopes and settles the
// verdict: FAIL on a second act-assert cycle in any scope, PASS when a check
// follows the act, and UNJUDGED when no act or no check can be found.
func (s *pkgSource) judge(file *testFile, fn *ast.FuncDecl) Verdict {
	v := Verdict{Path: file.path, Test: fn.Name.Name, Line: file.line(fn.Pos()), Outcome: Unjudged}
	c := s.newCtx(file, fn)
	named := c.runsNamedSubtest()
	if !c.canFail() && !named {
		v.Reason = "it has no check: nothing in it can fail the test"
		return v
	}
	c.chooseActs(fn.Name.Name)
	switch {
	case len(c.acts) > 0:
		return c.settle(v)
	case named:
		v.Reason = "it runs subtests written as named functions, which this reading does not follow"
	default:
		v.Reason = fmt.Sprintf("found no act: it calls nothing package %s declares, directly or through a helper", s.sut.name)
	}
	return v
}

// runsNamedSubtest reports whether the test runs a subtest written as a
// function declared elsewhere: t.Run("case", testCase).
func (c *testCtx) runsNamedSubtest() bool {
	found := false
	ast.Inspect(c.body, func(node ast.Node) bool {
		if call, ok := node.(*ast.CallExpr); ok && c.subtest(call) == nil {
			k := c.calleeOf(call)
			found = k.kind == kindTester && k.name == syntax.RunMethod && len(call.Args) > 1
		}
		return !found
	})
	return found
}

func (c *testCtx) settle(v Verdict) Verdict {
	var act *event
	checked := false
	for _, scope := range c.scopes(c.body) {
		tl := c.follow(scope)
		if tl.found != nil {
			v.Outcome, v.At, v.Reason = Fail, c.file.line(tl.found.again.pos), c.describe(tl.found)
			return v
		}
		checked = checked || tl.checked
		if act == nil {
			act = tl.firstAct
		}
	}
	switch {
	case checked:
		v.Outcome = Pass
	case act == nil:
		v.Reason = "found no act in its body: " + c.actNames() + " is only called where it cannot be followed"
	case act.selfChecked:
		v.Reason = fmt.Sprintf("its act and its checks are both inside %s (line %d), out of sight of the test",
			act.name, c.file.line(act.pos))
	default:
		v.Reason = fmt.Sprintf("no check follows its act (%s at line %d): only guards, or checks that come first",
			act.name, c.file.line(act.pos))
	}
	return v
}

// describe names the lines of a second act-assert cycle.
func (c *testCtx) describe(found *cycle) string {
	line := c.file.line
	return fmt.Sprintf("acts again at line %d (%s) after line %d checked what line %d did (%s), and checks that at line %d",
		line(found.again.pos), found.again.name, line(found.check.pos), line(found.act.pos), found.act.name,
		line(found.recheck.pos))
}

func (c *testCtx) actNames() string {
	names := ""
	for name := range c.acts {
		if names == "" || name < names {
			names = name
		}
	}
	return names
}

// scopes returns the statement lists judged one by one: the body, the body
// of each subtest written in place, the body of each loop, whose passes are
// the cases of a table, and each branch of a choice.
func (c *testCtx) scopes(body *ast.BlockStmt) [][]ast.Stmt {
	all := [][]ast.Stmt{body.List}
	ast.Inspect(body, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.FuncLit:
			return false
		case *ast.CallExpr:
			if lit := c.subtest(n); lit != nil {
				all = append(all, c.scopes(lit.Body)...)
				return false
			}
		case *ast.ForStmt:
			all = append(all, n.Body.List)
		case *ast.RangeStmt:
			all = append(all, n.Body.List)
		default:
			all = append(all, branchBodies(n)...)
		}
		return true
	})
	return all
}

// subtest returns the function literal a t.Run call runs, if it has one.
func (c *testCtx) subtest(call *ast.CallExpr) *ast.FuncLit {
	k := c.calleeOf(call)
	if k.kind != kindTester || k.name != syntax.RunMethod || len(call.Args) == 0 {
		return nil
	}
	lit, _ := call.Args[len(call.Args)-1].(*ast.FuncLit)
	return lit
}

// canFail reports whether anything in the test can fail it: a report to the
// test, or a call it hands the test to.
func (c *testCtx) canFail() bool {
	found := false
	ast.Inspect(c.body, func(node ast.Node) bool {
		if call, ok := node.(*ast.CallExpr); ok {
			k := c.calleeOf(call)
			found = (k.kind == kindTester && reportMethods[k.name]) || (k.kind != kindTester && c.handsTester(call))
		}
		return !found
	})
	return found
}
