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
package devicetypes

import (
	"slices"
	"strings"
)

// typoMinLength is the shortest name the one-edit rule applies to. One edit
// to a shorter word changes too much of it to tell a mistake from another
// word: "Done" is one letter from the builtin status "Down".
const typoMinLength = 5

// didYouMean returns " (did you mean X?)" for the first of the known names,
// in sorted order, that the value is one edit from, and "" when there is
// none.
func didYouMean(value string, known []string) string {
	known = slices.Clone(known)
	slices.Sort(known)
	for _, name := range slices.Compact(known) {
		if oneEditApart(value, name) {
			return " (did you mean " + name + "?)"
		}
	}
	return ""
}

// oneEditApart reports whether two names of typoMinLength or more differ,
// whatever their case, by one character added, dropped or replaced, or by
// two neighbouring characters having changed places.
func oneEditApart(a, b string) bool {
	short, long := []rune(strings.ToLower(a)), []rune(strings.ToLower(b))
	if len(short) > len(long) {
		short, long = long, short
	}
	if len(short) < typoMinLength {
		return false
	}
	switch len(long) - len(short) {
	case 0:
		return oneReplacedOrSwapped(short, long)
	case 1:
		return oneAdded(short, long)
	}
	return false
}

// oneReplacedOrSwapped reports whether two words of one length differ in
// one place, or in two neighbouring places whose characters are exchanged.
func oneReplacedOrSwapped(a, b []rune) bool {
	var differ []int
	for i := range a {
		if a[i] != b[i] {
			differ = append(differ, i)
		}
	}
	switch len(differ) {
	case 1:
		return true
	case 2:
		i, j := differ[0], differ[1]
		return j == i+1 && a[i] == b[j] && a[j] == b[i]
	}
	return false
}

// oneAdded reports whether long is short with one character added.
func oneAdded(short, long []rune) bool {
	i := 0
	for i < len(short) && short[i] == long[i] {
		i++
	}
	return slices.Equal(short[i:], long[i+1:])
}
