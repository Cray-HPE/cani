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
	"errors"
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Cray-HPE/cani/cmd/ccl/internal/lint"
)

// demoTest is where the fixtures put their test file.
const demoTest = "demo/demo_test.go"

// guidePage is the page guideDoc links to: the README beside this file, which
// someone who installs ccl for a repository of their own reads.
const guidePage = "README.md"

// readGuide returns the text of the guide.
func readGuide(t *testing.T) string {
	t.Helper()
	text, err := os.ReadFile(guidePage)
	if err != nil {
		t.Fatalf("reading the guide: %v", err)
	}
	return string(text)
}

// sources builds a file system that holds the given text at each path.
func sources(files map[string]string) fstest.MapFS {
	fsys := fstest.MapFS{}
	for name, text := range files {
		fsys[name] = &fstest.MapFile{Data: []byte(text)}
	}
	return fsys
}

// testFile is the source of a test file of package demo that imports testing
// and the named packages. An import may bring its own name: `clock "time"`.
func testFile(body string, imports ...string) string {
	var source strings.Builder
	source.WriteString("package demo\n\nimport (\n\t\"testing\"\n")
	for _, spec := range imports {
		if !strings.Contains(spec, `"`) {
			spec = `"` + spec + `"`
		}
		source.WriteString("\t" + spec + "\n")
	}
	source.WriteString(")\n\n" + body + "\n")
	return source.String()
}

// inTest wraps statements in a test that can fail, so that the only findings
// are the ones the statements cause.
func inTest(statements string) string {
	return "func TestDemo(t *testing.T) {\n\t" + statements + "\n\tt.Fail()\n}"
}

// desk is a workspace that lives in memory: files, canned answers from git,
// and what the command printed and wrote.
type desk struct {
	files   fstest.MapFS
	git     map[string]string // the arguments of a git command -> what it prints
	stdin   string
	out     bytes.Buffer
	written map[string]string
}

func newDesk(files map[string]string) *desk {
	return &desk{files: sources(files), git: map[string]string{}, written: map[string]string{}}
}

func (d *desk) workspace() workspace {
	return workspace{
		Files:  d.files,
		Git:    d.runGit,
		Stdin:  strings.NewReader(d.stdin),
		Stdout: &d.out,
		Write: func(name string, data []byte) error {
			d.written[name] = string(data)
			return nil
		},
	}
}

func (d *desk) runGit(args ...string) (string, error) {
	answer, known := d.git[strings.Join(args, " ")]
	if !known {
		return "", errors.New("git " + args[0] + ": fatal: no such thing")
	}
	return answer, nil
}

// assertOutput checks that a command printed every wanted fragment and none
// of the unwanted ones.
func assertOutput(t *testing.T, output string, wanted, unwanted []string) {
	t.Helper()
	for _, fragment := range wanted {
		if !strings.Contains(output, fragment) {
			t.Errorf("output lacks %q:\n%s", fragment, output)
		}
	}
	for _, fragment := range unwanted {
		if strings.Contains(output, fragment) {
			t.Errorf("output holds %q:\n%s", fragment, output)
		}
	}
}

// skipsLine is the line of the baseline for the test file of the fixtures.
const skipsLine = demoTest + " " + lint.CritSkip + " "

// skipping is package demo with code and one test that skips the given
// number of times and can fail, so that skips are its only findings. The
// first skip is on line 8 of the test file.
func skipping(times int) map[string]string {
	body := "func TestDemo(t *testing.T) {\n" + strings.Repeat("\tt.Skip()\n", times) + "\tt.Fail()\n}"
	return map[string]string{"demo/demo.go": "package demo\n\nfunc Run() {}\n", demoTest: testFile(body)}
}

// deskWithBaseline is a desk whose baseline holds the given lines.
func deskWithBaseline(files map[string]string, lines string) *desk {
	office := newDesk(files)
	office.files[defaultBaseline] = &fstest.MapFile{Data: []byte(baselineHeader + lines)}
	return office
}

// Answers git gives in these tests: where the branch left its base, and the
// commands that ask about that commit.
const (
	baseCommit    = "abc123"
	askMergeBase  = "merge-base HEAD origin/main"
	askBaseline   = "show " + baseCommit + ":./" + defaultBaseline
	askChanged    = "diff --name-only --relative --no-renames -z " + baseCommit
	askUntracked  = "ls-files --others --exclude-standard -z"
	baseRef       = "origin/main"
	twoSkipsInA   = "a/a_test.go CC-11.S2 2\n"
	changedAAndB  = "a/a_test.go\x00b/b.go\x00"
	untrackedC    = "c/new.go\x00"
	mergeBaseSays = baseCommit + "\n"
)
