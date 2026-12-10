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
	"cmp"
	"slices"
	"strings"
)

// The criteria of CC-11 that a reading finds in the source. The catalog of
// ccl says what each one asks, and the reader of a language how it reads it.
const (
	CritSleep            = "CC-11.F1"
	CritSubprocess       = "CC-11.F2"
	CritNetwork          = "CC-11.F3"
	CritSetenv           = "CC-11.I1"
	CritChdir            = "CC-11.I2"
	CritPackageState     = "CC-11.I3"
	CritSharedTemp       = "CC-11.I4"
	CritClock            = "CC-11.R1"
	CritRandom           = "CC-11.R2"
	CritAmbient          = "CC-11.R3"
	CritRandomIDs        = "CC-11.R4"
	CritCannotFail       = "CC-11.S1"
	CritSkip             = "CC-11.S2"
	CritSideChannel      = "CC-11.S3"
	CritSwallowedPanic   = "CC-11.S4"
	CritUntested         = "CC-11.T1"
	CritArrangeActAssert = "CC-11.A1"
)

// SortFindings puts findings in the order they are listed in: by path, then
// line, then criterion.
func SortFindings(findings []Finding) {
	slices.SortFunc(findings, func(a, b Finding) int {
		return cmp.Or(strings.Compare(a.Path, b.Path), cmp.Compare(a.Line, b.Line), strings.Compare(a.Criterion, b.Criterion))
	})
}
