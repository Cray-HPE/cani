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

// The criteria of CC-11 that a call breaks by the shape it is made in:
// CC-11.F1 a bare receive from a timer, CC-11.R2 testing/quick left to its
// own source, CC-11.S3 the print builtins and fmt.Fprint to a stream of the
// process.

// The packages whose calls are judged by the shape they are made in.
const (
	timePath  = "time"
	fmtPath   = "fmt"
	osPath    = "os"
	quickPath = "testing/quick"
)

// timerChannel is the field of a timer or a ticker that delivers when it fires.
const timerChannel = "C"

// nilName is how a call spells "none" for a pointer it takes.
const nilName = "nil"

var (
	// waitChannels hand out a channel that delivers after a delay.
	waitChannels = []string{"After", "Tick"}
	// timerMakers return a timer or a ticker, whose C does the same.
	timerMakers = []string{"NewTimer", "NewTicker"}
	// streamPrinters write to the stream they are given first.
	streamPrinters = []string{"Fprint", "Fprintf", "Fprintln"}
	// processStreams are the streams a test binary prints to.
	processStreams = []string{"Stdout", "Stderr"}
	// printBuiltins write to standard error.
	printBuiltins = []string{"print", "println"}
	// quickChecks draw their inputs from a source seeded with the clock,
	// unless their configuration brings one.
	quickChecks = []string{"Check", "CheckEqual"}
)

// checkCalls reports the calls that break a criterion by the shape they are
// made in, not by their name alone: a wait written as a receive from a timer,
// output written past the test, and inputs testing/quick draws by itself.
func (s *funcScope) checkCalls() {
	timers := s.timerLocals()
	bounded := map[ast.Stmt]bool{}
	ast.Inspect(s.decl.Body, func(node ast.Node) bool {
		switch found := node.(type) {
		case *ast.CommClause:
			bounded[found.Comm] = true
		case *ast.ExprStmt:
			if !bounded[found] {
				s.checkWait(found, timers)
			}
		case *ast.CallExpr:
			s.checkOutput(found)
			s.checkQuick(found)
		}
		return true
	})
}

// checkWait reports a statement that does nothing but receive from a timer:
// a sleep by another name. As a case of a select the same receive bounds a
// wait, which is what a test should do; checkCalls passes over those.
func (s *funcScope) checkWait(stmt *ast.ExprStmt, timers syntax.NameSet) {
	receive, ok := stmt.X.(*ast.UnaryExpr)
	if !ok || receive.Op != token.ARROW {
		return
	}
	if source := s.waitSource(receive.X, timers); source != "" {
		s.report(stmt.Pos(), lint.CritSleep, "a bare receive from "+source)
	}
}

// waitSource names the timer channel an expression is: time.After(d), or the
// C of a timer or ticker the function made.
func (s *funcScope) waitSource(expr ast.Expr, timers syntax.NameSet) string {
	switch found := expr.(type) {
	case *ast.CallExpr:
		if selector := s.packageCall(found, timePath, waitChannels); selector != nil {
			return qualified(selector)
		}
	case *ast.SelectorExpr:
		if found.Sel.Name == timerChannel && s.isTimer(found.X, timers) {
			return "a timer"
		}
	}
	return ""
}

// isTimer reports whether an expression is a timer or ticker of package
// time: a call that makes one, or a local that was given one.
func (s *funcScope) isTimer(expr ast.Expr, timers syntax.NameSet) bool {
	switch found := expr.(type) {
	case *ast.Ident:
		return timers[found.Name]
	case *ast.CallExpr:
		return s.packageCall(found, timePath, timerMakers) != nil
	}
	return false
}

// timerLocals names the locals the function gives a timer or a ticker.
func (s *funcScope) timerLocals() syntax.NameSet {
	timers := syntax.NameSet{}
	ast.Inspect(s.decl.Body, func(node ast.Node) bool {
		assign, ok := node.(*ast.AssignStmt)
		if !ok || len(assign.Lhs) != 1 || len(assign.Rhs) != 1 {
			return true
		}
		call, called := assign.Rhs[0].(*ast.CallExpr)
		name, named := assign.Lhs[0].(*ast.Ident)
		if called && named && s.packageCall(call, timePath, timerMakers) != nil {
			timers.Add(name.Name)
		}
		return true
	})
	return timers
}

// packageCall returns the selector of a call to one of the names of the
// package at importPath, or nil when the call is to something else.
func (s *funcScope) packageCall(call *ast.CallExpr, importPath string, names []string) *ast.SelectorExpr {
	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || !slices.Contains(names, selector.Sel.Name) {
		return nil
	}
	if called, imported := s.importOf(selector.X); !imported || called != importPath {
		return nil
	}
	return selector
}

// checkOutput reports output written past the test: the print builtins, and
// fmt.Fprint to a stream of the process. An Example is not held to it: what
// it prints is its verdict.
func (s *funcScope) checkOutput(call *ast.CallExpr) {
	if s.isExample() {
		return
	}
	if builtin, ok := call.Fun.(*ast.Ident); ok && s.isBuiltin(call, printBuiltins...) {
		s.report(call.Pos(), lint.CritSideChannel, builtin.Name)
		return
	}
	printer := s.packageCall(call, fmtPath, streamPrinters)
	if printer == nil || len(call.Args) == 0 {
		return
	}
	if stream, ok := call.Args[0].(*ast.SelectorExpr); ok && s.isProcessStream(stream) {
		s.report(call.Pos(), lint.CritSideChannel, qualified(printer)+" to "+qualified(stream))
	}
}

func (s *funcScope) isProcessStream(selector *ast.SelectorExpr) bool {
	importPath, imported := s.importOf(selector.X)
	return imported && importPath == osPath && slices.Contains(processStreams, selector.Sel.Name)
}

// checkQuick reports testing/quick left to draw from its own source: with no
// configuration it seeds one from the clock.
func (s *funcScope) checkQuick(call *ast.CallExpr) {
	check := s.packageCall(call, quickPath, quickChecks)
	if check == nil || len(call.Args) == 0 {
		return
	}
	if config, ok := call.Args[len(call.Args)-1].(*ast.Ident); ok && config.Name == nilName {
		s.report(call.Pos(), lint.CritRandom, qualified(check)+" with no source of its own")
	}
}
