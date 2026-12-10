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

import "github.com/Cray-HPE/cani/cmd/ccl/internal/syntax"

// nameMatch is a function of the package under test that the test's name
// names, and where.
type nameMatch struct {
	name  string
	spans []span // none when it is only of the subject's family
}

// chooseActs settles what the test's act is: the functions of the package
// under test that its name names or, when it names none, every function of
// that package it calls, directly or through its closures and helpers.
func (c *testCtx) chooseActs(testName string) {
	reached := c.reached()
	for _, match := range longestMatches(newNameMatcher(testName), reached) {
		c.acts.Add(match.name)
	}
	c.named = len(c.acts) > 0
	if !c.named {
		c.acts = reached
	}
}

// longestMatches returns the functions the name names, less those named only
// inside the name of another: StringToString, not String, for
// TestStringToStringCollectsPairs.
func longestMatches(matcher nameMatcher, names syntax.NameSet) []nameMatch {
	var all []nameMatch
	for name := range names {
		spans := matcher.spans(name)
		if len(spans) > 0 || matcher.inFamily(name) {
			all = append(all, nameMatch{name: name, spans: spans})
		}
	}
	var kept []nameMatch
	for _, match := range all {
		if !match.shadowed(all) {
			kept = append(kept, match)
		}
	}
	return kept
}

// shadowed reports whether every place the match sits lies inside a longer
// match.
func (m nameMatch) shadowed(all []nameMatch) bool {
	if len(m.spans) == 0 {
		return false
	}
	for _, own := range m.spans {
		if !insideAny(own, all) {
			return false
		}
	}
	return true
}

func insideAny(own span, all []nameMatch) bool {
	for _, other := range all {
		for _, theirs := range other.spans {
			if own.within(theirs) {
				return true
			}
		}
	}
	return false
}
