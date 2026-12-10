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
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"
	"io/fs"
	"path"
	"runtime"
	"strings"

	"github.com/Cray-HPE/cani/cmd/ccl/internal/lint"
	"github.com/Cray-HPE/cani/cmd/ccl/internal/syntax"
)

// Reading the source: which Go files of a tree the linter reads, and what it
// could not read.

// goSuffix ends the name of every Go file.
const goSuffix = ".go"

// skippedDirs are directory names the go tool does not build from. It also
// passes over every directory and every file that syntax.Hidden names.
var skippedDirs = map[string]bool{"vendor": true, "testdata": true}

// sourceFile is one hand-written Go file.
type sourceFile struct {
	Path string // slash separated, relative to the scanned root
	AST  *ast.File
}

func (f sourceFile) isTest() bool {
	return strings.HasSuffix(f.Path, syntax.TestSuffix)
}

// tree is every hand-written Go file under a root, grouped by directory, and
// what could not be read.
type tree struct {
	Fset   *token.FileSet
	Dirs   map[string][]sourceFile
	Unread []lint.Unreadable
}

// reading is one walk over the files of a root.
type reading struct {
	fsys    fs.FS
	nested  bool     // read the modules nested in the root module too
	paths   []string // where to read; none is the whole root
	modules modules
	source  *tree
}

// scan parses the Go files of fsys that people write and `go test ./...`
// builds: it passes over the directories and file names the go tool passes
// over, the directories an ignore directive of a go.mod names, the modules
// nested in the root module unless nested asks for them, files whose build
// line asks for a tag nobody sets by default, and files that say they are
// generated. It reads under the paths it is given alone. A file or directory
// it cannot read is noted and the reading goes on, so that one file does not
// hide the rest; only a root it cannot read at all is an error.
func scan(fsys fs.FS, opts lint.Options) (*tree, error) {
	walk := &reading{
		fsys:    fsys,
		nested:  opts.Nested,
		paths:   opts.Paths,
		modules: modules{},
		source:  &tree{Fset: token.NewFileSet(), Dirs: map[string][]sourceFile{}},
	}
	if err := fs.WalkDir(fsys, rootDir, walk.visit); err != nil {
		return nil, err
	}
	return walk.source, nil
}

func (r *reading) visit(name string, entry fs.DirEntry, err error) error {
	switch {
	case err != nil && name == rootDir:
		return err
	case err != nil:
		r.note(name, err)
	case entry.IsDir():
		return r.enter(name)
	default:
		r.add(name)
	}
	return nil
}

// enter tells the walk whether to go into a directory: not into one the go
// tool passes over, one an ignore directive names, one that leads to none of
// the paths, or a module nested in the root module unless the reading asks
// for those. The go.mod of a module it goes into is read for its ignore
// directives.
func (r *reading) enter(name string) error {
	if name != rootDir && (r.passedOver(name) || !lint.Toward(r.paths, name)) {
		return fs.SkipDir
	}
	text, err := fs.ReadFile(r.fsys, path.Join(name, manifestName))
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil
	case err != nil:
		r.note(path.Join(name, manifestName), err)
		return nil
	case name != rootDir && r.modules.rootIsModule() && !r.nested:
		return fs.SkipDir
	}
	r.modules[name] = parseManifest(string(text))
	return nil
}

func (r *reading) passedOver(name string) bool {
	base := path.Base(name)
	return skippedDirs[base] || syntax.Hidden(base) || r.modules.ignore(name)
}

// add reads one file into the tree, unless it is not Go, lies under none of
// the paths, the go tool would not build it, or a program generated it. The
// top of the file decides that before the rest is parsed.
func (r *reading) add(name string) {
	if !strings.HasSuffix(name, goSuffix) || syntax.Hidden(path.Base(name)) || !lint.Within(r.paths, name) {
		return
	}
	data, err := fs.ReadFile(r.fsys, name)
	if err != nil {
		r.note(name, err)
		return
	}
	if top := readHeader(data); top.Generated || !builtByDefault(top.Constraint) {
		return
	}
	file, err := parser.ParseFile(r.source.Fset, name, data, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		r.noteParse(name, err)
		return
	}
	dir := path.Dir(name)
	r.source.Dirs[dir] = append(r.source.Dirs[dir], sourceFile{Path: name, AST: file})
}

// note records what could not be read, in the words of the error without
// the path it repeats.
func (r *reading) note(name string, err error) {
	var pathErr *fs.PathError
	if errors.As(err, &pathErr) {
		err = pathErr.Err
	}
	r.source.Unread = append(r.source.Unread, lint.Unreadable{Path: name, Reason: err.Error()})
}

// noteParse records a file the parser could not read. When its module is
// written for a newer Go than the one ccl was built with, the note says so:
// the parser of the older Go is the likely reason.
func (r *reading) noteParse(name string, err error) {
	reason := err.Error()
	var list scanner.ErrorList
	if errors.As(err, &list) && len(list) > 0 {
		reason = fmt.Sprintf("line %d: %s", list[0].Pos.Line, list[0].Msg)
	}
	if _, module, found := r.modules.of(path.Dir(name)); found && module.needsNewerGo() {
		reason += fmt.Sprintf("; its module is written for go %s, and ccl was built with %s: build ccl with that Go or newer",
			module.Go, runtime.Version())
	}
	r.source.Unread = append(r.source.Unread, lint.Unreadable{Path: name, Reason: reason})
}
