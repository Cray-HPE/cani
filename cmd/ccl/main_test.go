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

package main

import (
	"bytes"
	"flag"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/Cray-HPE/cani/cmd/ccl/internal/lint"
	"github.com/Cray-HPE/cani/cmd/ccl/internal/syntax"
)

func TestRunReturnsTheExitStatus(t *testing.T) {
	cases := []struct {
		name       string
		args       []string
		wantStatus int
		wantStderr string
	}{
		{"no command", nil, exitFailed, "how to use it:  " + guideDoc},
		{"an unknown command", []string{"lint"}, exitFailed, "usage: ccl <command> [flags]"},
		{"an unknown flag", []string{"check", "-bogus"}, exitFailed, "flag provided but not defined: -bogus"},
		{"a stray argument", []string{"check", "pkg/"}, exitFailed, `unexpected argument "pkg/"`},
		{"help", []string{"check", "-h"}, exitHeld, "-scout"},
		{"a score", []string{"score"}, exitHeld, ""},
		{"a broken gate", []string{"check"}, exitBroken, ""},
		{"a broken gate, only reported", []string{"check", "-advisory"}, exitHeld, ""},
		{"a baseline that is not there", []string{"check", "-baseline", "nowhere.txt"}, exitFailed, "ccl: reading the baseline"},
		{"a baseline named with ./", []string{"score", "-baseline", "./" + defaultBaseline}, exitHeld, ""},
		{"debt the baseline will not record", []string{"baseline"}, exitBroken, ""},
		{"debt accepted into the baseline", []string{"baseline", "-accept"}, exitHeld, ""},
		{"a probe with nothing to read", []string{"probe", "-budget", "2s"}, exitFailed, "ccl: no test events"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			office := deskWithBaseline(skipping(1), "")
			var stderr bytes.Buffer

			status := run(testCase.args, func(string) workspace { return office.workspace() }, &stderr)

			if status != testCase.wantStatus {
				t.Errorf("status = %d, want %d; stderr: %s", status, testCase.wantStatus, stderr.String())
			}
			if !strings.Contains(stderr.String(), testCase.wantStderr) {
				t.Errorf("stderr = %q, want it to hold %q", stderr.String(), testCase.wantStderr)
			}
		})
	}
}

func TestCommandsReportWhatTheyCannotReadAndReadOn(t *testing.T) {
	cases := []struct {
		name     string
		command  func(workspace, options) (bool, error)
		wanted   []string
		unwanted []string
	}{
		{"check", runCheck, []string{"ccl: UNREAD demo/broken_test.go: line 3:"}, []string{"ccl: held", "STALE demo/broken_test.go"}},
		{"score", runScore, []string{"ccl scorecard\n", "ccl: UNREAD demo/broken_test.go: line 3:"}, nil},
		{"baseline", runBaseline, []string{"ccl: UNREAD demo/broken_test.go: line 3:"}, []string{"baseline recorded"}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			files := skipping(1)
			files["demo/broken_test.go"] = "package demo\n\nfunc {"
			office := deskWithBaseline(files, skipsLine+"1\ndemo/broken_test.go "+lint.CritSkip+" 1\n")

			_, err := testCase.command(office.workspace(), options{Baseline: defaultBaseline, Accept: true})

			if err == nil || !strings.Contains(err.Error(), "could not read 1 file(s)") || len(office.written) != 0 {
				t.Errorf("error = %v, wrote %v; want a tool that could not read a file, and nothing written", err, office.written)
			}
			assertOutput(t, office.out.String(), testCase.wanted, testCase.unwanted)
		})
	}
}

// TestTheGuideDocumentsTheFlagsOfEachCommand keeps the guide true for someone
// who runs ccl on a repository of their own: a flag a command takes is
// written down under that command.
func TestTheGuideDocumentsTheFlagsOfEachCommand(t *testing.T) {
	guide := readGuide(t)

	for _, known := range commands() {
		section := guideSection(guide, "### `ccl "+known.Name+"`")
		for _, name := range flagNames(known.Flags) {
			if !documentsFlag(section, name) {
				t.Errorf("%s does not document -%s under `ccl %s`", guidePage, name, known.Name)
			}
		}
	}
}

func TestTheGuideDocumentsTheFlagsEveryCommandTakes(t *testing.T) {
	guide := readGuide(t)
	flags := flag.NewFlagSet("", flag.ContinueOnError)

	sharedFlags(flags, &options{})

	for _, name := range namesOf(flags) {
		if !documentsFlag(guide, name) {
			t.Errorf("%s does not document -%s, which every command takes", guidePage, name)
		}
	}
}

// guideSection returns what the guide says under a heading, up to the next
// heading of that level or above. A heading the guide lacks has no text.
func guideSection(guide, heading string) string {
	_, after, _ := strings.Cut(guide, "\n"+heading+"\n")
	section, _, _ := strings.Cut(after, "\n##")
	return section
}

// flagNames lists the flags a command declares.
func flagNames(declare func(*flag.FlagSet, *options)) []string {
	flags := flag.NewFlagSet("", flag.ContinueOnError)
	declare(flags, &options{})
	return namesOf(flags)
}

// namesOf lists the flags of a flag set.
func namesOf(flags *flag.FlagSet) []string {
	var names []string
	flags.VisitAll(func(declared *flag.Flag) { names = append(names, declared.Name) })
	return names
}

// documentsFlag reports whether text gives a flag a row of its own, the way
// the guide writes one: it starts with `-name` or `-name <value>`. A mention
// in passing is not a row, and the end of the name is part of the match, so
// that the row of -baseline does not pass for one of -base.
func documentsFlag(text, name string) bool {
	return strings.Contains(text, "\n| `-"+name+"` |") || strings.Contains(text, "\n| `-"+name+" <")
}

// ownPackages starts the import path of every package of this program: the
// only ones it may import beside the standard library.
const ownPackages = "github.com/Cray-HPE/cani/cmd/ccl/"

// goFileSuffix ends the name of every Go file of this program.
const goFileSuffix = ".go"

// TestTheLinterImportsOnlyTheStandardLibraryAndItself keeps ccl a program of
// its own: `go install` builds it from this directory alone, for a repository
// that has nothing to do with the one it is kept in.
func TestTheLinterImportsOnlyTheStandardLibraryAndItself(t *testing.T) {
	imports := importsUnder(t, ".")

	for _, imported := range imports {
		if !isStandardLibrary(imported.Path) && !strings.HasPrefix(imported.Path, ownPackages) {
			t.Errorf("%s imports %s; ccl imports the standard library and its own packages only", imported.File, imported.Path)
		}
	}
}

// goSyntax starts the import path of the packages that read Go source.
const goSyntax = "go/"

// TestOnlyTheReadersReadGo keeps the parsing of a language in its reader: no
// code that every language shares imports the packages that read Go source.
func TestOnlyTheReadersReadGo(t *testing.T) {
	imports := importsUnder(t, ".")

	for _, imported := range imports {
		if sharedCode(imported.File) && strings.HasPrefix(imported.Path, goSyntax) {
			t.Errorf("%s imports %s; only the reader of a language parses it", imported.File, imported.Path)
		}
	}
}

// readerPackages starts the import path of the reader of each language, and
// of the packages a reader is built from.
const readerPackages = ownPackages + "internal/"

// contractPackage is what ccl and the reader of a language agree on: the one
// package beside the readers that the code every language shares imports.
const contractPackage = readerPackages + "lint"

// readerImporters are the files of the code every language shares that may
// import a reader: the list of the readers, and the probe, which judges the
// output of `go test -json` and asks the reader of Go for the module path.
var readerImporters = []string{"core_languages.go", "cc11_probe.go"}

// TestOnlyTheListOfReadersAndTheProbeImportAReader keeps the gate, the
// baseline and the scorecard free of any one language: they import what ccl
// and a reader agree on, and never a reader. The probe still reads Go alone.
func TestOnlyTheListOfReadersAndTheProbeImportAReader(t *testing.T) {
	imports := importsUnder(t, ".")

	for _, imported := range imports {
		if sharedCode(imported.File) && isReaderPackage(imported.Path) && !slices.Contains(readerImporters, imported.File) {
			t.Errorf("%s imports %s; only %s may import the reader of a language",
				imported.File, imported.Path, strings.Join(readerImporters, " and "))
		}
	}
}

// sharedCode reports whether a file is code that every language shares: a
// file of package main, outside the tests.
func sharedCode(name string) bool {
	return filepath.Dir(name) == "." && !strings.HasSuffix(name, syntax.TestSuffix)
}

// isReaderPackage reports whether an import path is of the reader of a
// language, or of a package a reader is built from.
func isReaderPackage(importPath string) bool {
	return strings.HasPrefix(importPath, readerPackages) && importPath != contractPackage
}

// fileImport is one import of one Go file.
type fileImport struct {
	File string
	Path string
}

// importsUnder lists what every Go file under root imports, tests included.
// A walk that finds no import would pass for the wrong reason, so it fails.
func importsUnder(t *testing.T, root string) []fileImport {
	t.Helper()
	var imports []fileImport
	err := filepath.WalkDir(root, func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(name, goFileSuffix) {
			return err
		}
		found, err := fileImports(name)
		imports = append(imports, found...)
		return err
	})
	if err != nil || len(imports) == 0 {
		t.Fatalf("found no imports under %s: %v", root, err)
	}
	return imports
}

// fileImports lists what one Go file imports.
func fileImports(name string) ([]fileImport, error) {
	file, err := parser.ParseFile(token.NewFileSet(), name, nil, parser.ImportsOnly)
	if err != nil {
		return nil, err
	}
	var imports []fileImport
	for _, spec := range file.Imports {
		importPath, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			return nil, err
		}
		imports = append(imports, fileImport{File: name, Path: importPath})
	}
	return imports, nil
}

// isStandardLibrary reports whether an import path is of the standard
// library: its first element holds no dot, where that of a module holds one.
func isStandardLibrary(importPath string) bool {
	first, _, _ := strings.Cut(importPath, "/")
	return !strings.Contains(first, ".")
}
