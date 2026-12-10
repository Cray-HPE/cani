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

func TestFindingsSayWhereAndTheCensusCounts(t *testing.T) {
	files := map[string]string{
		"bare/bare.go": "package bare\n\nfunc Run() {}\n",
		"demo/demo.go": "package demo\n\nfunc Run() {}\n",
		demoTest: testFile(`func TestOne(t *testing.T) {
	t.Skip()
}

func TestTwo(t *testing.T) {
	t.Fail()
}

func helper(t *testing.T) {}`),
	}
	source, err := scan(sources(files), lint.Options{})
	if err != nil {
		t.Fatalf("scan: %v", err)
	}

	read := analyze(source, indexBanned(bannedNames))

	wantFindings := []lint.Finding{
		{Path: "bare/bare.go", Line: 1, Criterion: lint.CritUntested, Detail: "package bare has no tests"},
		{Path: demoTest, Line: 7, Criterion: lint.CritCannotFail, Detail: "TestOne has no way to fail"},
		{Path: demoTest, Line: 8, Criterion: lint.CritSkip, Detail: "t.Skip"},
	}
	if !slices.Equal(read.Findings, wantFindings) {
		t.Errorf("findings = %+v, want %+v", read.Findings, wantFindings)
	}
	wantCensus := lint.Census{Packages: 2, TestFiles: 1, Tests: 2, CodeFiles: 2}
	if read.Census != wantCensus {
		t.Errorf("census = %+v, want %+v", read.Census, wantCensus)
	}
}
