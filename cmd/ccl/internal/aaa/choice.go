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

import "go/ast"

// choice records a switch or select: what its header calls, then its cases
// as alternatives.
func (x *extractor) choice(n ast.Node) {
	header, clauses := choiceParts(n)
	inspectAll(x.visit, header...)
	x.alternatives(clauses...)
}

// choiceParts splits a switch or select into the parts that always run and
// its clauses.
func choiceParts(n ast.Node) ([]ast.Node, []ast.Node) {
	switch s := n.(type) {
	case *ast.SwitchStmt:
		return []ast.Node{s.Init, s.Tag}, nodes(s.Body.List)
	case *ast.TypeSwitchStmt:
		return []ast.Node{s.Init, s.Assign}, nodes(s.Body.List)
	case *ast.SelectStmt:
		return nil, nodes(s.Body.List)
	}
	return nil, nil
}

func nodes(stmts []ast.Stmt) []ast.Node {
	all := make([]ast.Node, 0, len(stmts))
	for _, stmt := range stmts {
		all = append(all, stmt)
	}
	return all
}

// alternatives records branches of which only one runs: at most one act, then
// at most one check and one guard. Each branch is also judged as a scope of
// its own, so a second cycle inside one branch is still found.
func (x *extractor) alternatives(branches ...ast.Node) {
	var firsts [eventKinds]*event
	for _, branch := range branches {
		inner := &extractor{ctx: x.ctx, commands: x.commands}
		ast.Inspect(branch, inner.visit)
		for _, e := range inner.out {
			if firsts[e.kind] == nil {
				found := e
				firsts[e.kind] = &found
			}
		}
	}
	x.appendInOrder(firsts)
}

// appendInOrder adds the act first, then the check and the guard, none of
// them earlier than the act.
func (x *extractor) appendInOrder(firsts [eventKinds]*event) {
	act := firsts[evAct]
	for _, e := range firsts {
		if e == nil {
			continue
		}
		if act != nil && e.pos < act.pos {
			e.pos = act.pos
		}
		x.out = append(x.out, *e)
	}
}

// branchBodies returns the statement lists of the branches of a choice: the
// two sides of an if with an else, and the clauses of a switch or select.
func branchBodies(n ast.Node) [][]ast.Stmt {
	switch s := n.(type) {
	case *ast.IfStmt:
		return ifBranches(s)
	case *ast.CaseClause:
		return [][]ast.Stmt{s.Body}
	case *ast.CommClause:
		return [][]ast.Stmt{s.Body}
	}
	return nil
}

func ifBranches(s *ast.IfStmt) [][]ast.Stmt {
	if s.Else == nil {
		return nil
	}
	bodies := [][]ast.Stmt{s.Body.List}
	if block, ok := s.Else.(*ast.BlockStmt); ok {
		bodies = append(bodies, block.List)
	}
	return bodies
}
