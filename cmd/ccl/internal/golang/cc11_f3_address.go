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
	"net"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/Cray-HPE/cani/cmd/ccl/internal/syntax"
)

// CC-11.F3, no reaching for the network: where an address points, as far as
// the source says. What a test server or listener hands out is the test's
// own, and so is the loopback; a literal host off the machine is the network.

// addressing is how an address is read: how many assignments deep a local is
// followed, and the form the sender gives it.
type addressing struct {
	depth int
	form  addressForm
}

// destinationOf says where an expression points, and names the host when it
// is off the machine. What a test server or listener hands out wins over a
// literal, which wins over nothing said. A local is followed to what the
// function gives it, and a request to where it was made for.
func (s *funcScope) destinationOf(expr ast.Expr, how addressing) (destination, string) {
	own, external := false, ""
	ast.Inspect(expr, func(node ast.Node) bool {
		where, host, deeper := s.destinationOfNode(node, how)
		own = own || where == destOwn
		if where == destExternal && external == "" {
			external = host
		}
		return deeper
	})
	switch {
	case own:
		return destOwn, ""
	case external != "":
		return destExternal, external
	}
	return destUnknown, ""
}

// destinationOfNode reads one node of an address, and reports whether the
// nodes under it are worth reading.
func (s *funcScope) destinationOfNode(node ast.Node, how addressing) (destination, string, bool) {
	switch found := node.(type) {
	case *ast.SelectorExpr:
		if slices.Contains(ownAddresses, found.Sel.Name) {
			return destOwn, "", false
		}
	case *ast.FuncLit:
		return destUnknown, "", false
	case *ast.BasicLit:
		return literalDestination(found, how.form)
	case *ast.CallExpr:
		if target := s.requestTarget(found); target != nil {
			where, host := s.destinationOf(target, addressing{depth: how.depth, form: formURL})
			return where, host, false
		}
	case *ast.Ident:
		return s.destinationOfLocal(found, how)
	}
	return destUnknown, "", true
}

// literalDestination says where a string literal points: the loopback is the
// test's own, any other host the network, and text that names no host says
// nothing.
func literalDestination(literal *ast.BasicLit, form addressForm) (destination, string, bool) {
	host, named := literalHost(literal, form)
	switch {
	case !named:
		return destUnknown, "", true
	case isLoopback(host):
		return destOwn, "", false
	}
	return destExternal, host, false
}

// destinationOfLocal follows a local to every value the function gives it.
func (s *funcScope) destinationOfLocal(ident *ast.Ident, how addressing) (destination, string, bool) {
	where, external := destUnknown, ""
	for _, value := range s.localValues(ident, how.depth) {
		found, host := s.destinationOf(value, addressing{depth: how.depth - 1, form: how.form})
		if found == destOwn {
			return destOwn, "", false
		}
		if found == destExternal {
			where, external = destExternal, host
		}
	}
	return where, external, false
}

// localValues returns the values the function gives a local, while the trace
// may go deeper.
func (s *funcScope) localValues(ident *ast.Ident, depth int) []ast.Expr {
	if depth <= 0 || s.body == nil || !s.locals.Holds(ident.Name, ident.Pos()) {
		return nil
	}
	return s.valuesOf(ident.Name)
}

// requestTarget returns the argument that says where a request goes, when
// call builds one.
func (s *funcScope) requestTarget(call *ast.CallExpr) ast.Expr {
	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return nil
	}
	importPath, imported := s.importOf(selector.X)
	arg, builds := requestMakers[importPath][selector.Sel.Name]
	if !imported || !builds || arg >= len(call.Args) {
		return nil
	}
	return call.Args[arg]
}

// valuesOf returns every value the function gives a name: by :=, by = and
// by var, and the one call that gives several names at once.
func (s *funcScope) valuesOf(name string) []ast.Expr {
	var values []ast.Expr
	ast.Inspect(s.body, func(node ast.Node) bool {
		switch found := node.(type) {
		case *ast.AssignStmt:
			values = append(values, givenTo(name, found.Lhs, found.Rhs)...)
		case *ast.ValueSpec:
			values = append(values, givenTo(name, syntax.IdentExprs(found.Names), found.Values)...)
		}
		return true
	})
	return values
}

func givenTo(name string, targets, values []ast.Expr) []ast.Expr {
	for index, target := range targets {
		ident, ok := target.(*ast.Ident)
		switch {
		case !ok || ident.Name != name:
		case len(values) == len(targets):
			return values[index : index+1]
		case len(values) == 1:
			return values
		}
	}
	return nil
}

// literalHost returns the host a string literal names in the form its sender
// takes: a URL with a host, a host and a port, or, to a resolver, a bare
// name. Text with spaces or verbs in it is a message, not an address.
func literalHost(literal *ast.BasicLit, form addressForm) (string, bool) {
	text, err := strconv.Unquote(literal.Value)
	if literal.Kind != token.STRING || err != nil || text == "" || strings.ContainsAny(text, " \t\n%") {
		return "", false
	}
	if strings.Contains(text, "://") {
		parsed, err := url.Parse(text)
		return parsedHost(parsed, err)
	}
	if form == formURL {
		return "", false
	}
	if host, port, err := net.SplitHostPort(text); err == nil && port != "" {
		return host, true
	}
	if form == formHost {
		return text, true
	}
	return "", false
}

func parsedHost(parsed *url.URL, err error) (string, bool) {
	if err != nil || parsed.Host == "" {
		return "", false
	}
	return parsed.Hostname(), true
}

// isLoopback reports whether a host is the machine the test runs on.
func isLoopback(host string) bool {
	if host == "" || strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && (ip.IsLoopback() || ip.IsUnspecified())
}
