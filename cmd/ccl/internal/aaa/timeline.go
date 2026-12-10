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
	"go/printer"
	"go/token"
	"strings"

	"github.com/Cray-HPE/cani/cmd/ccl/internal/syntax"
)

// cycle is the evidence of a second act-assert cycle: the act, the check of
// what it did, the act made again on fresh inputs, and the check of that.
type cycle struct {
	act, check, again, recheck event
}

// callRecord is the last call of one function of the act.
type callRecord struct {
	text  string
	index int // the statement that made it
}

// timeline follows one scope of a test, statement by statement: the body of
// the test, of a subtest, or of a loop.
type timeline struct {
	ctx        *testCtx
	results    syntax.NameSet // what the act returned, and what was worked out from it
	firstAct   *event
	checked    bool   // a check followed an act
	anchor     *event // the last act before the first check that can open a cycle
	firstCheck *event // the first check after an anchor
	again      *event // an act on fresh inputs after that check
	found      *cycle
	lastCall   map[string]callRecord
	mutated    map[string]int // a variable, and the last statement that wrote it
	index      int
}

func (c *testCtx) follow(stmts []ast.Stmt) *timeline {
	tl := &timeline{ctx: c, results: syntax.NameSet{}, lastCall: map[string]callRecord{}, mutated: map[string]int{}}
	for i, stmt := range stmts {
		tl.index = i
		tl.step(stmt)
	}
	return tl
}

func (tl *timeline) step(stmt ast.Stmt) {
	evs := tl.ctx.events(stmt)
	for _, e := range evs {
		tl.on(e)
	}
	tl.trackResults(stmt, evs)
	tl.trackWrites(stmt)
}

func (tl *timeline) on(e event) {
	switch e.kind {
	case evAct:
		tl.onAct(e)
	case evCheck:
		tl.onCheck(e)
	}
}

func (tl *timeline) onAct(e event) {
	if tl.firstCheck != nil && tl.again == nil && tl.actsAgain(e) {
		tl.again = &e
	}
	if tl.firstAct == nil {
		tl.firstAct = &e
	}
	if tl.firstCheck == nil && tl.opens(e) {
		tl.anchor = &e
	}
	tl.lastCall[e.name] = callRecord{text: tl.text(e.call), index: tl.index}
}

func (tl *timeline) onCheck(e event) {
	tl.checked = tl.checked || tl.firstAct != nil
	switch {
	case tl.anchor == nil || tl.found != nil:
	case tl.firstCheck == nil:
		tl.firstCheck = &e
	case tl.again != nil:
		tl.found = &cycle{act: *tl.anchor, check: *tl.firstCheck, again: *tl.again, recheck: e}
	}
}

// opens reports whether an act can open an act-assert cycle. When the name of
// the test does not name the act, only a call made for its effect can: a call
// whose result is checked may just read what was arranged or done.
func (tl *timeline) opens(e event) bool {
	return tl.ctx.named || e.command
}

// actsAgain reports whether an act after a check is a second act: on inputs
// that are not what the first act returned, and not the same call repeated
// with nothing written in between.
func (tl *timeline) actsAgain(e event) bool {
	return tl.opens(e) && tl.fresh(e.call) && !tl.repeats(e)
}

// fresh reports whether a call works on new inputs rather than on what an act
// returned: err.Error() and decode(got) read a result.
func (tl *timeline) fresh(call *ast.CallExpr) bool {
	if sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok && tl.results[rootName(sel.X)] {
		return false
	}
	for _, arg := range call.Args {
		if mentions(arg, tl.results) {
			return false
		}
	}
	return true
}

func (tl *timeline) repeats(e event) bool {
	last, ok := tl.lastCall[e.name]
	if !ok || last.text != tl.text(e.call) {
		return false
	}
	for name := range identsIn(e.call) {
		if changed, ok := tl.mutated[name]; ok && changed > last.index {
			return false
		}
	}
	return true
}

// text renders a call in full, literals included, to tell a repeat from a
// call on other inputs.
func (tl *timeline) text(call *ast.CallExpr) string {
	var out strings.Builder
	if err := printer.Fprint(&out, tl.ctx.file.fset, call); err != nil {
		return ""
	}
	return out.String()
}

// trackResults adds to the results what the statement assigns from an act
// that can open a cycle, what it assigns from earlier results, and what it
// hands such an act to fill.
func (tl *timeline) trackResults(stmt ast.Stmt, evs []event) {
	acts := map[*ast.CallExpr]bool{}
	for _, e := range evs {
		if e.kind == evAct && tl.opens(e) {
			acts[e.call] = true
			tl.addFilled(e.call)
		}
	}
	ast.Inspect(stmt, func(node ast.Node) bool {
		switch s := node.(type) {
		case *ast.FuncLit:
			return false
		case *ast.AssignStmt:
			tl.assign(s.Lhs, s.Rhs, acts)
		case *ast.ValueSpec:
			tl.assign(syntax.IdentExprs(s.Names), s.Values, acts)
		case *ast.RangeStmt:
			tl.assign([]ast.Expr{s.Key, s.Value}, []ast.Expr{s.X}, acts)
		}
		return true
	})
}

func (tl *timeline) assign(targets, values []ast.Expr, acts map[*ast.CallExpr]bool) {
	for _, value := range values {
		if callsAny(value, acts) || mentions(value, tl.results) {
			for _, target := range targets {
				tl.results.Add(rootName(target))
			}
			return
		}
	}
}

// addFilled adds the variables an act is handed by address: it fills them.
func (tl *timeline) addFilled(call *ast.CallExpr) {
	for _, arg := range call.Args {
		if addr, ok := ast.Unparen(arg).(*ast.UnaryExpr); ok && addr.Op == token.AND {
			tl.results.Add(rootName(addr.X))
		}
	}
}

// trackWrites notes the variables a statement writes: what it assigns,
// increments, deletes from, clears or hands over by address. A method call is
// not taken to change its receiver: it may only read it.
func (tl *timeline) trackWrites(stmt ast.Stmt) {
	ast.Inspect(stmt, func(node ast.Node) bool {
		switch s := node.(type) {
		case *ast.FuncLit:
			return false
		case *ast.AssignStmt:
			tl.change(s.Lhs...)
		case *ast.IncDecStmt:
			tl.change(s.X)
		case *ast.CallExpr:
			tl.change(writtenBy(s)...)
		}
		return true
	})
}

func (tl *timeline) change(targets ...ast.Expr) {
	for _, target := range targets {
		if name := rootName(target); name != "" {
			tl.mutated[name] = tl.index
		}
	}
}
