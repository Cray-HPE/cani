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
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/Cray-HPE/cani/cmd/ccl/internal/syntax"
)

// minSubject is the shortest subject a family of functions is matched on.
const minSubject = 3

// nameMatcher tells whether a function is the one a test's name names.
// TestFindDeviceByKeys names FindDeviceByKeys; TestLoadVLANs_SendsPayload
// names loadVLANs; TestFetch_CancelledContext names the Fetch family:
// FetchLocations and FetchDevices.
type nameMatcher struct {
	norm    string // the name after Test, lower case, without underscores
	starts  []bool // whether a word starts at each rune of norm; one more for the end
	subject string // norm up to the first underscore of the name
}

func newNameMatcher(testName string) nameMatcher {
	name := strings.TrimPrefix(testName, syntax.TestPrefix)
	norm, starts := words(name)
	subject := norm
	if head, _, found := strings.Cut(name, "_"); found {
		subject, _ = words(head)
	}
	return nameMatcher{norm: norm, starts: starts, subject: subject}
}

// words lower-cases name, drops its underscores and marks, byte by byte, where
// each of its camel-case words starts. The mark past the end is always set.
func words(name string) (string, []bool) {
	runes := []rune(name)
	var norm strings.Builder
	var starts []bool
	afterUnderscore := true
	for i, r := range runes {
		if r == '_' {
			afterUnderscore = true
			continue
		}
		lower := unicode.ToLower(r)
		norm.WriteRune(lower)
		starts = append(starts, afterUnderscore || startsWord(runes, i))
		starts = append(starts, make([]bool, utf8.RuneLen(lower)-1)...)
		afterUnderscore = false
	}
	return norm.String(), append(starts, true)
}

// startsWord reports whether a camel-case word starts at runes[i]: an upper
// case letter after a lower case one, the last capital of an acronym that a
// lower case word follows (the N of VLANs), or a change between letters and
// digits.
func startsWord(runes []rune, i int) bool {
	if i == 0 {
		return true
	}
	prev, cur := runes[i-1], runes[i]
	switch {
	case unicode.IsDigit(prev) != unicode.IsDigit(cur):
		return true
	case !unicode.IsUpper(cur):
		return false
	case !unicode.IsUpper(prev):
		return true
	}
	return i+1 < len(runes) && unicode.IsLower(runes[i+1])
}

// span is where a function's name sits in the test's name, as byte offsets
// into the lower-cased name.
type span struct{ from, to int }

func (a span) within(b span) bool {
	return b.from <= a.from && a.to <= b.to && b.to-b.from > a.to-a.from
}

// spans returns each place where the function called name is a run of whole
// words of the test's name.
func (m nameMatcher) spans(name string) []span {
	callee, _ := words(name)
	if len(callee) < 2 {
		return nil
	}
	var found []span
	for from := 0; ; {
		at := strings.Index(m.norm[from:], callee)
		if at < 0 {
			return found
		}
		start := from + at
		if m.starts[start] && m.starts[start+len(callee)] {
			found = append(found, span{start, start + len(callee)})
		}
		from = start + 1
	}
}

// inFamily reports whether the function called name is the subject of the
// test's name followed by more words.
func (m nameMatcher) inFamily(name string) bool {
	callee, starts := words(name)
	return m.family(callee, starts)
}

// family reports whether callee is the subject of the name followed by more
// words: FetchDevices for TestFetch_CancelledContext.
func (m nameMatcher) family(callee string, calleeStarts []bool) bool {
	n := len(m.subject)
	return n >= minSubject && len(callee) > n && strings.HasPrefix(callee, m.subject) && calleeStarts[n]
}
