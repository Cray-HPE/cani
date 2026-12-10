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

	"github.com/Cray-HPE/cani/cmd/ccl/internal/syntax"
)

// summary is what a closure or a helper does, read once per package.
type summary struct {
	callees syntax.NameSet // the functions of the package under test it calls
	checks  bool           // it can fail the test other than through a guard
	guards  bool           // it stops a test whose step failed
}

func newSummary() *summary {
	return &summary{callees: syntax.NameSet{}}
}

func (s *summary) merge(other *summary) {
	for name := range other.callees {
		s.callees.Add(name)
	}
	s.checks = s.checks || other.checks
	s.guards = s.guards || other.guards
}

// reaches reports whether it calls one of the functions named in acts.
func (s *summary) reaches(acts syntax.NameSet) bool {
	for name := range s.callees {
		if acts[name] {
			return true
		}
	}
	return false
}

// summaryOf reads the closure or helper a call invokes. A function that calls
// itself reads as what is known of it so far.
func (c *testCtx) summaryOf(k callee) *summary {
	node, reader, body := c.helperSource(k)
	if node == nil {
		return newSummary()
	}
	if known, ok := c.src.sums[node]; ok {
		return known
	}
	read := newSummary()
	c.src.sums[node] = read
	ast.Inspect(body, summarizer{ctx: reader, sum: read}.visit)
	return read
}

// helperSource finds the declaration of a closure or helper, the context its
// body is read in, and the body.
func (c *testCtx) helperSource(k callee) (ast.Node, *testCtx, *ast.BlockStmt) {
	if lit := c.closures[k.name]; k.kind == kindClosure && lit != nil {
		return lit, c, lit.Body
	}
	if helper := c.src.helpers[k.name]; k.kind == kindHelper && helper != nil {
		return helper.decl, c.src.newCtx(helper.file, helper.decl), helper.decl.Body
	}
	return nil, nil, nil
}

// summarizer reads the body of a closure or helper into a summary.
type summarizer struct {
	ctx *testCtx
	sum *summary
}

func (z summarizer) visit(node ast.Node) bool {
	switch n := node.(type) {
	case *ast.IfStmt:
		if isGuard(n, z.ctx.testers) {
			z.sum.guards = true
			inspectAll(z.visit, n.Init, n.Cond)
			return false
		}
	case *ast.CallExpr:
		z.call(n)
	}
	return true
}

func (z summarizer) call(n *ast.CallExpr) {
	k := z.ctx.calleeOf(n)
	switch {
	case k.kind == kindTester:
		z.sum.checks = z.sum.checks || reportMethods[k.name]
	case k.kind == kindClosure || k.kind == kindHelper:
		z.sum.merge(z.ctx.summaryOf(k))
	case z.ctx.declaredBySUT(k):
		z.sum.callees.Add(k.name)
	case z.ctx.handsTester(n):
		z.foreignCall(k)
	}
}

// foreignCall reads a helper this tool cannot read by its name, or by the
// name of its package.
func (z summarizer) foreignCall(k callee) {
	switch {
	case hasAnyPrefix(k.name, checkPrefixes) || hasAnyPrefix(k.qualifier, checkPrefixes):
		z.sum.checks = true
	case hasAnyPrefix(k.name, guardPrefixes) || hasAnyPrefix(k.qualifier, guardPrefixes):
		z.sum.guards = true
	}
}

// inspectAll walks each node that is not nil, such as the missing init of an
// if statement.
func inspectAll(visit func(ast.Node) bool, nodes ...ast.Node) {
	for _, node := range nodes {
		if node != nil {
			ast.Inspect(node, visit)
		}
	}
}
