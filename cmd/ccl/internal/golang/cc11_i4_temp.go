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
	"strconv"
	"strings"

	"github.com/Cray-HPE/cani/cmd/ccl/internal/lint"
)

// CC-11.I4, private temp space: files made in, or named under, the temp
// directory every process shares.

// sharedTempRoots are the directories every process on the machine can write.
var sharedTempRoots = []string{"/tmp", "/var/tmp"}

// sharedTempCalls make a file or directory in the shared temp directory when
// their first argument is the empty string.
var sharedTempCalls = map[string][]string{
	"os":        {"MkdirTemp", "CreateTemp"},
	"io/ioutil": {"TempDir", "TempFile"},
}

// shownPath is how much of a path a finding quotes.
const shownPath = 48

// checkTempSpace reports files made in, or named under, the temp directory
// every process shares: what one run leaves there, the next run finds.
func (s *funcScope) checkTempSpace(root ast.Node) {
	if s.isSetup() {
		return
	}
	ast.Inspect(root, func(node ast.Node) bool {
		switch found := node.(type) {
		case *ast.CallExpr:
			s.checkTempCall(found)
		case *ast.BasicLit:
			s.checkTempLiteral(found)
		}
		return true
	})
}

// checkTempCall reports os.MkdirTemp("", ...) and its like: an empty first
// argument means the shared temp directory.
func (s *funcScope) checkTempCall(call *ast.CallExpr) {
	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || len(call.Args) == 0 {
		return
	}
	importPath, ok := s.importOf(selector.X)
	if !ok || !slices.Contains(sharedTempCalls[importPath], selector.Sel.Name) {
		return
	}
	if dir, ok := call.Args[0].(*ast.BasicLit); ok && dir.Value == `""` {
		s.report(call.Pos(), lint.CritSharedTemp, qualified(selector)+` in the shared temp directory`)
	}
}

func (s *funcScope) checkTempLiteral(literal *ast.BasicLit) {
	if literal.Kind != token.STRING {
		return
	}
	value, err := strconv.Unquote(literal.Value)
	if err == nil && underSharedTemp(value) {
		s.report(literal.Pos(), lint.CritSharedTemp, strconv.Quote(clip(value, shownPath)))
	}
}

// underSharedTemp reports whether name is a shared temp directory or lies in one.
func underSharedTemp(name string) bool {
	for _, root := range sharedTempRoots {
		if name == root || strings.HasPrefix(name, root+"/") {
			return true
		}
	}
	return false
}

// clip shortens text to at most limit runes.
func clip(text string, limit int) string {
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	return string(runes[:limit-1]) + "…"
}
