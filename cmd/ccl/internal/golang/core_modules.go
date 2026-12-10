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
	"go/version"
	"path"
	"runtime"
	"strconv"
	"strings"
)

// Reading the source: the modules under the root, as their go.mod files say.
// The reading takes the packages `go test ./...` takes: those of the module
// at the root, less the directories its ignore directives name.

// manifestName is the file that makes a directory the root of a module.
const manifestName = "go.mod"

// rootDir is how the walk names the directory it starts in.
const rootDir = "."

// manifest is what a go.mod says that the reading needs.
type manifest struct {
	Module string   // the path of the module
	Go     string   // the release of Go it is written for, as the go line spells it
	Ignore []string // the directories its ignore directives keep out of ./...
}

// parseManifest reads the module, go and ignore directives of a go.mod, in
// their one-line and block forms. Anything else is passed over: the go tool
// says what is wrong with a go.mod, and the reading only needs these three.
func parseManifest(text string) manifest {
	var read manifest
	block := ""
	for _, line := range strings.Split(text, "\n") {
		fields := manifestFields(line)
		switch {
		case len(fields) == 0:
		case block != "" && fields[0] == ")":
			block = ""
		case block != "":
			read.add(block, fields)
		case len(fields) == 2 && fields[1] == "(":
			block = fields[0]
		default:
			read.add(fields[0], fields[1:])
		}
	}
	return read
}

// manifestFields splits a line of a go.mod into its fields, its comment
// left out and a quoted field unquoted.
func manifestFields(line string) []string {
	code, _, _ := strings.Cut(line, "//")
	fields := strings.Fields(code)
	for index, field := range fields {
		if unquoted, err := strconv.Unquote(field); err == nil {
			fields[index] = unquoted
		}
	}
	return fields
}

// add records one directive the reading needs.
func (m *manifest) add(directive string, args []string) {
	if len(args) == 0 {
		return
	}
	switch directive {
	case "module":
		m.Module = args[0]
	case "go":
		m.Go = args[0]
	case "ignore":
		m.Ignore = append(m.Ignore, args[0])
	}
}

// ignores reports whether an ignore directive of the module keeps a directory
// out of ./... . dir is relative to the root of the module. A directive that
// starts with ./ names one directory under that root; any other names every
// directory with that path, at any depth.
func (m manifest) ignores(dir string) bool {
	for _, directive := range m.Ignore {
		if rooted, found := strings.CutPrefix(directive, "./"); found {
			if dir == path.Clean(rooted) {
				return true
			}
		} else if named := path.Clean(directive); dir == named || strings.HasSuffix(dir, "/"+named) {
			return true
		}
	}
	return false
}

// needsNewerGo reports whether the module is written for a newer Go than
// the one ccl was built with, whose parser may not read it.
func (m manifest) needsNewerGo() bool {
	built := runtime.Version()
	return m.Go != "" && version.IsValid(built) && version.Compare("go"+m.Go, built) > 0
}

// modules records the module of each directory the walk has entered that
// holds a go.mod, by that directory.
type modules map[string]manifest

// rootIsModule reports whether the root holds a go.mod.
func (known modules) rootIsModule() bool {
	_, found := known[rootDir]
	return found
}

// of returns the module a directory belongs to: the nearest directory at or
// above it that holds a go.mod, and what that go.mod says.
func (known modules) of(dir string) (string, manifest, bool) {
	for {
		if module, found := known[dir]; found {
			return dir, module, true
		}
		if dir == rootDir {
			return "", manifest{}, false
		}
		dir = path.Dir(dir)
	}
}

// ignore reports whether the module a directory belongs to ignores it.
func (known modules) ignore(dir string) bool {
	root, module, found := known.of(path.Dir(dir))
	if !found {
		return false
	}
	if root != rootDir {
		dir = strings.TrimPrefix(dir, root+"/")
	}
	return module.ignores(dir)
}
