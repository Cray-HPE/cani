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
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Cray-HPE/cani/cmd/ccl/internal/lint"
)

// demoTest is where the fixtures put their test file.
const demoTest = "demo/demo_test.go"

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

// findingsOf reads the files and renders each finding as "criterion detail".
func findingsOf(t *testing.T, files map[string]string) []string {
	t.Helper()
	source, err := scan(sources(files), lint.Options{})
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	var rendered []string
	for _, f := range analyze(source, indexBanned(bannedNames)).Findings {
		rendered = append(rendered, f.Criterion+" "+f.Detail)
	}
	return rendered
}

func assertFindings(t *testing.T, files map[string]string, want []string) {
	t.Helper()
	if got := findingsOf(t, files); !slices.Equal(got, want) {
		t.Errorf("findings = %q, want %q", got, want)
	}
}
