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
	"fmt"
	"io"
	"strings"

	"github.com/Cray-HPE/cani/cmd/ccl/internal/lint"
)

// What the check command prints for GitHub Actions: findings as annotations.

// Levels of a GitHub Actions annotation. GitHub shows ten of each level per
// step; the log and the job summary hold the rest.
const (
	levelError   = "error"
	levelWarning = "warning"
)

// What GitHub would read as the end of a message or of a property, written
// so that it does not.
var (
	dataEscapes     = strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A")
	propertyEscapes = strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A", ":", "%3A", ",", "%2C")
)

// annotateChange prints what the gate reports about a change as GitHub
// Actions annotations: the findings behind new debt as errors, and the other
// findings left in a touched package as warnings, so no line gets both.
func annotateChange(out io.Writer, newDebt, left []lint.Finding, advise adviser) {
	annotate(out, levelError, newDebt, advise)
	reported := map[lint.Finding]bool{}
	for _, f := range newDebt {
		reported[f] = true
	}
	var rest []lint.Finding
	for _, f := range left {
		if !reported[f] {
			rest = append(rest, f)
		}
	}
	annotate(out, levelWarning, rest, advise)
}

// annotate prints each finding as a workflow command, which a run in CI
// shows on the line of the finding.
func annotate(out io.Writer, level string, findings []lint.Finding, advise adviser) {
	for _, f := range findings {
		rule, _ := criterionByID(f.Criterion)
		fmt.Fprintf(out, "::%s file=%s,line=%d,title=%s::%s\n", level, propertyEscapes.Replace(f.Path), f.Line,
			propertyEscapes.Replace(f.Criterion+" "+rule.Title), dataEscapes.Replace(f.Detail+"\nfix: "+advise(f.Criterion, f.Path)))
	}
}
