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

package aaa

import (
	"go/parser"
	"go/token"
	"maps"
	"slices"
	"strings"
	"testing"
)

// counterCode is the package under test of the cases below.
const counterCode = `package counter

type Counter struct{ n int }

func (c *Counter) Add(by int) error { c.n += by; return nil }
func (c *Counter) Value() int      { return c.n }
func (c *Counter) Reset()          { c.n = 0 }
func Parse(text string) (int, error) { return len(text), nil }
`

// judgeTests judges the tests of the counter package.
func judgeTests(t *testing.T, tests string) []Verdict {
	t.Helper()
	return judgeFiles(t, map[string]string{"counter/counter.go": counterCode, "counter/counter_test.go": tests})
}

// judgeFiles parses the files of one directory, path by path, and judges
// their tests.
func judgeFiles(t *testing.T, sources map[string]string) []Verdict {
	t.Helper()
	fset := token.NewFileSet()
	var files []File
	for _, name := range slices.Sorted(maps.Keys(sources)) {
		parsed, err := parser.ParseFile(fset, name, sources[name], parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			t.Fatalf("parsing %s: %v", name, err)
		}
		files = append(files, File{Path: name, AST: parsed})
	}
	return Judge(fset, files)
}

// withImports wraps test functions in the package clause and imports they need.
func withImports(body string) string {
	return "package counter\n\nimport (\n\t\"strings\"\n\t\"testing\"\n)\n\nvar _ = strings.Contains\n\n" + body
}

func TestJudgeTellsASecondActAssertCycleFromOneCycle(t *testing.T) {
	cases := []struct {
		name, body string
		want       Outcome
	}{
		{"acts again after checking", `func TestCounterAdd(t *testing.T) {
	c := &Counter{}
	c.Add(1)
	if c.Value() != 1 {
		t.Errorf("got %d", c.Value())
	}
	c.Add(2)
	if c.Value() != 3 {
		t.Errorf("got %d", c.Value())
	}
}`, Fail},
		{"checks the result through a query", `func TestCounterAdd(t *testing.T) {
	c := &Counter{}

	err := c.Add(2)

	if err != nil {
		t.Fatal(err)
	}
	if got := c.Value(); got != 2 {
		t.Errorf("Value() = %d, want 2", got)
	}
}`, Pass},
		{"guards a step, then acts", `func TestCounterAdd(t *testing.T) {
	c := &Counter{}
	if err := c.Add(1); err != nil {
		t.Fatalf("setup: %v", err)
	}
	c.Add(2)
	if c.Value() != 3 {
		t.Error("wrong sum")
	}
}`, Pass},
		{"a table with subtests", `func TestParse(t *testing.T) {
	for _, tc := range []struct{ in string; want int }{{"a", 1}, {"ab", 2}} {
		t.Run(tc.in, func(t *testing.T) {
			got, err := Parse(tc.in)
			if err != nil || got != tc.want {
				t.Errorf("Parse(%q) = %d, %v", tc.in, got, err)
			}
		})
	}
}`, Pass},
		{"a table, then one more case", `func TestParse(t *testing.T) {
	for _, in := range []string{"a", "b"} {
		if got, _ := Parse(in); got != 1 {
			t.Errorf("Parse(%q) = %d", in, got)
		}
	}
	if got, _ := Parse(""); got != 0 {
		t.Errorf("Parse(empty) = %d", got)
	}
}`, Fail},
		{"reads the error the act returned", `func TestParse(t *testing.T) {
	_, err := Parse("x")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(err.Error(), "x") {
		t.Error("unexpected text")
	}
}`, Pass},
		{"the same call repeated with nothing written in between", `func TestCounterValue(t *testing.T) {
	c := &Counter{n: 4}
	if c.Value() != 4 {
		t.Error("not 4")
	}
	if c.Value() < 0 {
		t.Error("negative")
	}
}`, Pass},
		{"the same call repeated after the arrangement is rewritten", `func TestCounterValue(t *testing.T) {
	c := &Counter{n: 4}
	if c.Value() != 4 {
		t.Error("not 4")
	}
	c.n = 5
	if c.Value() != 5 {
		t.Error("not 5")
	}
}`, Fail},
		{"a closure that asserts", `func TestCounterAdd(t *testing.T) {
	c := &Counter{}
	holds := func(want int) {
		t.Helper()
		if c.Value() != want {
			t.Errorf("Value() = %d, want %d", c.Value(), want)
		}
	}
	c.Add(3)
	holds(3)
	holds(3)
}`, Pass},
		{"branches of which one runs", `func TestCounterAdd(t *testing.T) {
	c := &Counter{}
	if len("x") > 0 {
		c.Add(1)
		if c.Value() != 1 {
			t.Error("not 1")
		}
	} else {
		c.Add(2)
		if c.Value() != 2 {
			t.Error("not 2")
		}
	}
}`, Pass},
		{"a name that names nothing, with two commands checked in turn", `func TestCounterBehaviour(t *testing.T) {
	c := &Counter{}
	c.Add(5)
	if c.Value() != 5 {
		t.Error("not 5")
	}
	c.Reset()
	if c.Value() != 0 {
		t.Error("not reset")
	}
}`, Fail},
		{"a name that names nothing, with a query after the check", `func TestCounterBehaviour(t *testing.T) {
	c := &Counter{}
	c.Add(5)
	if c.Value() != 5 {
		t.Error("not 5")
	}
	if got := c.Value(); got < 0 {
		t.Error("negative")
	}
}`, Pass},
		{"no check", `func TestCounterAdd(t *testing.T) {
	c := &Counter{}
	c.Add(1)
}`, Unjudged},
		{"no act", `func TestStrings(t *testing.T) {
	if !strings.HasPrefix("ab", "a") {
		t.Error("no prefix")
	}
}`, Unjudged},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tests := withImports(tc.body)

			got := judgeTests(t, tests)

			if len(got) != 1 || got[0].Outcome != tc.want {
				t.Errorf("verdicts = %v, want one %s", got, tc.want)
			}
		})
	}
}

func TestJudgeNamesTheLinesOfBothCycles(t *testing.T) {
	tests := withImports(`func TestCounterAdd(t *testing.T) {
	c := &Counter{}
	c.Add(1)
	if c.Value() != 1 {
		t.Errorf("got %d", c.Value())
	}
	c.Add(2)
	if c.Value() != 3 {
		t.Errorf("got %d", c.Value())
	}
}`)

	got := judgeTests(t, tests)

	want := "acts again at line 16 (Add) after line 14 checked what line 12 did (Add), and checks that at line 18"
	if len(got) != 1 || got[0].At != 16 || got[0].Reason != want {
		t.Errorf("verdicts = %v, want a failure at line 16 for %q", got, want)
	}
}

func TestJudgeFindsTheActOfAnExternalTestPackage(t *testing.T) {
	sources := map[string]string{
		"counter/counter.go": counterCode,
		"counter/counter_x_test.go": `package counter_test

import (
	"testing"

	"example.com/counter"
)

func TestParse(t *testing.T) {
	if got, _ := counter.Parse("a"); got != 1 {
		t.Error("not 1")
	}
	if got, _ := counter.Parse("ab"); got != 2 {
		t.Error("not 2")
	}
}`,
	}

	got := judgeFiles(t, sources)

	if len(got) != 1 || got[0].Outcome != Fail || !strings.Contains(got[0].Reason, "(Parse)") {
		t.Errorf("verdicts = %v, want Parse to fail for acting twice", got)
	}
}

func TestJudgeTellsCallsOnOtherLiteralsFromARepeat(t *testing.T) {
	tests := withImports(`func TestParse(t *testing.T) {
	if got, _ := Parse(string([]byte{'a'})); got != 1 {
		t.Error("not 1")
	}
	if got, _ := Parse(string([]byte{'a', 'b'})); got != 2 {
		t.Error("not 2")
	}
}`)

	got := judgeTests(t, tests)

	if len(got) != 1 || got[0].At != 14 || !strings.HasPrefix(got[0].Reason, "acts again at line 14 (Parse)") {
		t.Errorf("verdicts = %v, want Parse to act again at line 14", got)
	}
}
