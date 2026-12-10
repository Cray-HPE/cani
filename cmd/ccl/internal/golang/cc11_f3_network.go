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
	"slices"
	"strings"

	"github.com/Cray-HPE/cani/cmd/ccl/internal/lint"
)

// CC-11.F3, no reaching for the network: a test talks to the servers it
// starts and to nothing else. A call that sends is judged by where it goes,
// as far as the source says. An address a test server or listener hands out
// (srv.URL, ln.Addr()) or one on the loopback is the test's own; a literal
// host off the machine is the network. The default ways out of a process,
// the http client and the dialers and resolver of package net, are findings
// unless the address is the test's own; a client the test builds bare is one
// only when it is given a literal host off the machine.

// Where a call goes, as far as the source tells.
type destination int

const (
	destUnknown  destination = iota // nothing says where
	destOwn                         // a server or listener of the test, or the loopback
	destExternal                    // a literal host off the machine
)

// traceDepth bounds how many assignments an address is followed through.
const traceDepth = 3

// The packages whose functions are the default ways out of a process.
const (
	httpPath     = "net/http"
	netPath      = "net"
	httptestPath = "net/http/httptest"
)

// defaultClient is the client of net/http every process shares.
const defaultClient = "DefaultClient"

// addressForm is how a sender spells where it sends.
type addressForm int

const (
	formURL      addressForm = iota // a URL: http.Get, the Do of a client
	formHostPort                    // a host and a port: the dialers
	formHost                        // a bare name: the resolvers
)

// sendArg is the argument of a sender that says where it sends, and how.
type sendArg struct {
	Index int
	Form  addressForm
}

var (
	// defaultSenders are the functions that send through the default ways
	// out, and the argument that says where to.
	defaultSenders = map[string]map[string]sendArg{
		httpPath: {"Get": {0, formURL}, "Head": {0, formURL}, "Post": {0, formURL}, "PostForm": {0, formURL}},
		netPath: {"Dial": {1, formHostPort}, "DialTimeout": {1, formHostPort}, "DialTCP": {2, formHostPort},
			"DialUDP": {2, formHostPort}, "DialIP": {2, formHostPort}, "LookupAddr": {0, formHost},
			"LookupCNAME": {0, formHost}, "LookupHost": {0, formHost}, "LookupIP": {0, formHost}, "LookupMX": {0, formHost},
			"LookupNS": {0, formHost}, "LookupSRV": {2, formHost}, "LookupTXT": {0, formHost}},
	}
	// clientMethods are the methods that send for a client of any kind, and
	// the argument that says where to: what an http.Client and a net.Dialer do.
	clientMethods = map[string]sendArg{"Get": {0, formURL}, "Head": {0, formURL}, "Post": {0, formURL},
		"PostForm": {0, formURL}, "Do": {0, formURL}, "Dial": {1, formHostPort}, "DialContext": {2, formHostPort}}
	// requestMakers build the request a client sends, and the argument that
	// says where it goes.
	requestMakers = map[string]map[string]int{
		httpPath:     {"NewRequest": 1, "NewRequestWithContext": 2},
		httptestPath: {"NewRequest": 1},
	}
	// ownAddresses are what a test server or listener hands out.
	ownAddresses = []string{"URL", "Addr"}
)

// checkNetwork reports each call under root that sends off the machine, or
// through a default way out to an address nothing ties to the test.
func (s *funcScope) checkNetwork(root ast.Node) {
	ast.Inspect(root, func(node ast.Node) bool {
		if call, ok := node.(*ast.CallExpr); ok {
			s.checkSend(call)
		}
		return true
	})
}

func (s *funcScope) checkSend(call *ast.CallExpr) {
	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return
	}
	arg, byDefault, sends := s.sender(selector)
	if !sends || arg.Index >= len(call.Args) || toUnixSocket(call, arg.Index) {
		return
	}
	how := addressing{depth: traceDepth, form: arg.Form}
	switch where, host := s.destinationOf(call.Args[arg.Index], how); {
	case where == destExternal:
		s.report(call.Pos(), lint.CritNetwork, spelt(selector)+" to "+host)
	case where == destUnknown && byDefault:
		s.report(call.Pos(), lint.CritNetwork, spelt(selector)+" to an address nothing ties to the test")
	}
}

// sender says whether a call sends, which of its arguments says where to,
// and whether it goes through a default way out. A client is judged only
// when it is the default one or one the test builds bare: a client from
// elsewhere, or one given a Transport of its own, may never touch the network.
func (s *funcScope) sender(selector *ast.SelectorExpr) (sendArg, bool, bool) {
	if importPath, imported := s.importOf(selector.X); imported {
		arg, sends := defaultSenders[importPath][selector.Sel.Name]
		return arg, true, sends
	}
	arg, sends := clientMethods[selector.Sel.Name]
	byDefault := s.isDefaultClient(selector.X)
	return arg, byDefault, sends && (byDefault || s.isBareClient(selector.X, traceDepth))
}

// clientTypes are the clients of the standard library a test builds, by
// package, and the field that puts something else in place of the network.
var clientTypes = map[string]map[string]string{httpPath: {"Client": "Transport"}, netPath: {"Dialer": "Resolver"}}

// isBareClient reports whether an expression is a client the test builds
// with nothing in place of the network: an http.Client with no Transport, or
// a net.Dialer, written in place or given to a local.
func (s *funcScope) isBareClient(expr ast.Expr, depth int) bool {
	switch found := ast.Unparen(expr).(type) {
	case *ast.SelectorExpr:
		return s.isDefaultClient(found)
	case *ast.UnaryExpr:
		return s.isBareClient(found.X, depth)
	case *ast.CompositeLit:
		return s.isBareLiteral(found)
	case *ast.Ident:
		values := s.localValues(found, depth)
		return len(values) > 0 && !slices.ContainsFunc(values, func(value ast.Expr) bool { return !s.isBareClient(value, depth-1) })
	}
	return false
}

// isBareLiteral reports whether a composite literal builds a client of the
// standard library and leaves its way out to the network alone.
func (s *funcScope) isBareLiteral(literal *ast.CompositeLit) bool {
	selector, ok := literal.Type.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	importPath, imported := s.importOf(selector.X)
	stand, known := clientTypes[importPath][selector.Sel.Name]
	return imported && known && !setsField(literal, stand)
}

// setsField reports whether a composite literal gives a value to a field.
func setsField(literal *ast.CompositeLit, field string) bool {
	return slices.ContainsFunc(literal.Elts, func(element ast.Expr) bool {
		pair, ok := element.(*ast.KeyValueExpr)
		if !ok {
			return false
		}
		key, named := pair.Key.(*ast.Ident)
		return named && key.Name == field
	})
}

func (s *funcScope) isDefaultClient(expr ast.Expr) bool {
	selector, ok := expr.(*ast.SelectorExpr)
	if !ok || selector.Sel.Name != defaultClient {
		return false
	}
	importPath, imported := s.importOf(selector.X)
	return imported && importPath == httpPath
}

// toUnixSocket reports whether a dial names a Unix socket as its network:
// that never leaves the machine.
func toUnixSocket(call *ast.CallExpr, arg int) bool {
	if arg == 0 {
		return false
	}
	network, ok := call.Args[arg-1].(*ast.BasicLit)
	return ok && strings.HasPrefix(strings.Trim(network.Value, "\"`"), "unix")
}

// spelt renders a called expression the way the source spells it.
func spelt(expr ast.Expr) string {
	switch found := expr.(type) {
	case *ast.Ident:
		return found.Name
	case *ast.SelectorExpr:
		return spelt(found.X) + "." + found.Sel.Name
	case *ast.CallExpr:
		return spelt(found.Fun) + "()"
	case *ast.ParenExpr:
		return "(" + spelt(found.X) + ")"
	case *ast.UnaryExpr:
		return found.Op.String() + spelt(found.X)
	case *ast.CompositeLit:
		return spelt(found.Type) + "{}"
	}
	return "…"
}
