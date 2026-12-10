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
	"testing"

	"github.com/Cray-HPE/cani/cmd/ccl/internal/lint"
)

// counterCode is a package with behaviour for the tests below to act on.
const counterCode = `package demo

// Counter counts.
type Counter struct{ n int }

// Add adds to the count.
func (c *Counter) Add(by int) { c.n += by }

// Value is the count.
func (c *Counter) Value() int { return c.n }
`

func TestASecondActAfterACheckIsFoundAtTheSecondAct(t *testing.T) {
	files := map[string]string{"demo/demo.go": counterCode, demoTest: testFile(`func TestCounterAdd(t *testing.T) {
	c := &Counter{}
	c.Add(1)
	if c.Value() != 1 {
		t.Error("not 1")
	}
	c.Add(2)
	if c.Value() != 3 {
		t.Error("not 3")
	}
}`)}
	source, err := scan(sources(files), lint.Options{})
	if err != nil {
		t.Fatalf("scan: %v", err)
	}

	got := analyze(source, indexBanned(bannedNames)).Findings

	want := []lint.Finding{{Path: demoTest, Line: 13, Criterion: lint.CritArrangeActAssert,
		Detail: "TestCounterAdd acts again at line 13 (Add) after line 11 checked what line 9 did (Add), and checks that at line 15"}}
	if !slices.Equal(got, want) {
		t.Errorf("findings = %+v, want %+v", got, want)
	}
}

func TestATestThatActsOnceThenChecksIsNotReported(t *testing.T) {
	files := map[string]string{"demo/demo.go": counterCode, demoTest: testFile(`func TestCounterAdd(t *testing.T) {
	c := &Counter{}

	c.Add(2)

	if c.Value() != 2 {
		t.Error("not 2")
	}
}`)}

	assertFindings(t, files, nil)
}
