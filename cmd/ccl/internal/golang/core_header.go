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
	"go/build/constraint"
	"slices"
	"strings"
)

// Reading the source: what the top of a Go file says before its package
// clause, read as text the way the go tool reads it, so that a file the go
// tool passes over is never parsed: a template behind //go:build ignore may
// not be Go at all.

// fileHeader is what the top of a file says.
type fileHeader struct {
	Constraint constraint.Expr // the build constraint; nil when there is none
	Generated  bool            // a program wrote the file and says so
}

// Markers of generated code: a line comment that starts and ends so, above
// the package clause.
const (
	generatedStart = "// Code generated "
	generatedEnd   = " DO NOT EDIT."
)

// Comment markers of Go.
const (
	lineComment  = "//"
	blockOpen    = "/*"
	blockClose   = "*/"
	blockOpenLen = len(blockOpen)
)

// headerReader reads the top of a file one line at a time. A //go:build
// line counts wherever it stands above the package clause. The // +build
// lines of an older file count only when no //go:build line does, when no
// block comment comes before them, and when a blank line follows them.
type headerReader struct {
	top       fileHeader
	goBuild   string   // the //go:build line
	plus      []string // // +build lines no blank line has followed yet
	honored   []string // // +build lines a blank line followed
	slashOnly bool     // only blank lines and line comments so far
	inBlock   bool     // inside a block comment
}

// readHeader reads what the top of a file says.
func readHeader(data []byte) fileHeader {
	reader := headerReader{slashOnly: true}
	for _, line := range strings.Split(string(data), "\n") {
		if !reader.read(strings.TrimSpace(line)) {
			break
		}
	}
	return reader.result()
}

// read takes one line and reports whether the top of the file goes on.
func (r *headerReader) read(line string) bool {
	switch {
	case r.inBlock:
		return r.closeBlock(line)
	case line == "":
		r.blank()
	case strings.HasPrefix(line, lineComment):
		r.comment(line)
	case strings.HasPrefix(line, blockOpen):
		r.slashOnly = false
		return r.closeBlock(line[blockOpenLen:])
	default:
		return false
	}
	return true
}

func (r *headerReader) blank() {
	if r.slashOnly {
		r.honored = append(r.honored, r.plus...)
	}
	r.plus = nil
}

func (r *headerReader) comment(line string) {
	switch {
	case constraint.IsGoBuild(line):
		if r.goBuild == "" {
			r.goBuild = line
		}
	case constraint.IsPlusBuild(line):
		if r.slashOnly {
			r.plus = append(r.plus, line)
		}
	case strings.HasPrefix(line, generatedStart) && strings.HasSuffix(line, generatedEnd):
		r.top.Generated = true
	}
}

// closeBlock reads a line of a block comment. The top goes on while the
// comment does, and after it unless code follows it on the same line.
func (r *headerReader) closeBlock(line string) bool {
	_, after, closed := strings.Cut(line, blockClose)
	r.inBlock = !closed
	after = strings.TrimSpace(after)
	return !closed || after == "" || strings.HasPrefix(after, lineComment)
}

// result is the header the lines added up to: the //go:build line, or else
// every // +build line that counts, each of which must hold.
func (r *headerReader) result() fileHeader {
	top := r.top
	if r.goBuild != "" {
		top.Constraint = parseConstraint(r.goBuild)
		return top
	}
	for _, line := range r.honored {
		if expr := parseConstraint(line); expr != nil && top.Constraint != nil {
			top.Constraint = &constraint.AndExpr{X: top.Constraint, Y: expr}
		} else if expr != nil {
			top.Constraint = expr
		}
	}
	return top
}

// parseConstraint reads a build line, or returns nil when it cannot: a line
// the go tool would reject does not keep the file from being read.
func parseConstraint(line string) constraint.Expr {
	expr, err := constraint.Parse(line)
	if err != nil {
		return nil
	}
	return expr
}

// platformTags are the build tags the go tool sets by itself on one platform
// or another: operating systems, architectures and what comes with them.
var platformTags = []string{
	"aix", "android", "darwin", "dragonfly", "freebsd", "illumos", "ios", "js", "linux", "netbsd", "openbsd",
	"plan9", "solaris", "wasip1", "windows",
	"386", "amd64", "arm", "arm64", "loong64", "mips", "mips64", "mips64le", "mipsle", "ppc64", "ppc64le",
	"riscv64", "s390x", "wasm",
	"unix", "cgo", "gc", "gccgo",
}

// releaseTagPrefix starts the tags of the Go releases, which every newer
// release sets as well.
const releaseTagPrefix = "go1."

// maxPlatformTags bounds the platforms tried for one build line.
const maxPlatformTags = 12

// builtByDefault reports whether a plain `go build` or `go test` compiles a
// file with this build constraint on some platform. One that needs a tag
// somebody has to ask for, such as ignore or integration, is not: the go tool
// passes over the file, and so does the reading.
func builtByDefault(line constraint.Expr) bool {
	if line == nil {
		return true
	}
	tags := platformTagsIn(line, nil)
	if len(tags) > maxPlatformTags {
		return true
	}
	for chosen := range 1 << len(tags) {
		if line.Eval(func(tag string) bool { return setOn(tag, tags, chosen) }) {
			return true
		}
	}
	return false
}

// setOn reports whether a tag is set on the platform that chosen picks: its
// bits switch tags on one by one. A release tag is always set, a tag that is
// not a platform's never.
func setOn(tag string, tags []string, chosen int) bool {
	if strings.HasPrefix(tag, releaseTagPrefix) {
		return true
	}
	index := slices.Index(tags, tag)
	return index >= 0 && chosen&(1<<index) != 0
}

// platformTagsIn adds to tags the platform tags a build line names, each once.
func platformTagsIn(line constraint.Expr, tags []string) []string {
	switch found := line.(type) {
	case *constraint.TagExpr:
		if slices.Contains(platformTags, found.Tag) && !slices.Contains(tags, found.Tag) {
			tags = append(tags, found.Tag)
		}
	case *constraint.NotExpr:
		tags = platformTagsIn(found.X, tags)
	case *constraint.AndExpr:
		tags = platformTagsIn(found.Y, platformTagsIn(found.X, tags))
	case *constraint.OrExpr:
		tags = platformTagsIn(found.Y, platformTagsIn(found.X, tags))
	}
	return tags
}
