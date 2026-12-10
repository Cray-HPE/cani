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

package lint

import (
	"slices"
	"testing"
)

func TestSortFindingsOrdersByPathLineAndCriterion(t *testing.T) {
	findings := []Finding{
		{Path: "b/b_test.go", Line: 1, Criterion: CritSkip},
		{Path: "a/a_test.go", Line: 9, Criterion: CritSleep},
		{Path: "a/a_test.go", Line: 2, Criterion: CritSkip},
		{Path: "a/a_test.go", Line: 2, Criterion: CritClock},
	}

	SortFindings(findings)

	want := []Finding{
		{Path: "a/a_test.go", Line: 2, Criterion: CritClock},
		{Path: "a/a_test.go", Line: 2, Criterion: CritSkip},
		{Path: "a/a_test.go", Line: 9, Criterion: CritSleep},
		{Path: "b/b_test.go", Line: 1, Criterion: CritSkip},
	}
	if !slices.Equal(findings, want) {
		t.Errorf("sorted = %v, want %v", findings, want)
	}
}
