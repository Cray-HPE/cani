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
	"strings"
	"testing"

	"github.com/Cray-HPE/cani/cmd/ccl/internal/lint"
)

func TestCheckAnnotatesWhatItReports(t *testing.T) {
	files := skipping(1)
	files["demo/more_test.go"] = testFile("func TestMore(t *testing.T) {\n\tt.Skip()\n\tt.Fail()\n}")
	office := deskWithBaseline(files, skipsLine+"1\n")
	office.git = map[string]string{askMergeBase: mergeBaseSays, askBaseline: skipsLine + "1\n", askChanged: "demo/demo.go\x00", askUntracked: ""}
	fix := "%0Afix: build the fixture the test needs; a check of a live service belongs with the integration tests"

	held, err := runCheck(office.workspace(), options{Baseline: defaultBaseline, Base: baseRef, Annotate: true})

	if held || err != nil {
		t.Errorf("held = %v, error = %v, want the gate broken by the new skip", held, err)
	}
	assertOutput(t, office.out.String(),
		[]string{"::error file=demo/more_test.go,line=8,title=CC-11.S2 no skipping::t.Skip" + fix,
			"::warning file=demo/demo_test.go,line=8,title=CC-11.S2 no skipping::t.Skip" + fix},
		[]string{"::warning file=demo/more_test.go", "::error file=demo/demo_test.go"})
}

func TestAnnotationsEscapeWhatGitHubWouldMisread(t *testing.T) {
	var out strings.Builder
	odd := lint.Finding{Path: "a,b:c/x_test.go", Line: 3, Criterion: lint.CritSkip, Detail: "100% sure\nreally"}

	annotate(&out, levelWarning, []lint.Finding{odd}, basePolicy().advice)

	want := "::warning file=a%2Cb%3Ac/x_test.go,line=3,title=CC-11.S2 no skipping::100%25 sure%0Areally%0Afix: build the fixture"
	if !strings.HasPrefix(out.String(), want) {
		t.Errorf("annotation = %q, want it to start with %q", out.String(), want)
	}
}
