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
	"testing"

	"github.com/Cray-HPE/cani/cmd/ccl/internal/syntax"
)

func TestNameMatcherFindsTheFunctionTheNameNames(t *testing.T) {
	cases := []struct {
		test, callee string
		want         bool
	}{
		{"TestFindDeviceByProviderKeys", "FindDeviceByProviderKeys", true},
		{"TestPrintProviderMetadata", "printProviderMetadata", true},
		{"TestLoadVLANs_SendsCorrectPayload", "loadVLANs", true},
		{"TestParseURLRejectsSpaces", "parseURL", true},
		{"TestFetch_CancelledContext", "FetchDevices", true},
		{"TestLoaderReadsFiles", "Load", false},
		{"TestDeviceString", "Str", false},
		{"TestFetch_CancelledContext", "Fetcher", false},
	}
	for _, tc := range cases {
		t.Run(tc.test+"/"+tc.callee, func(t *testing.T) {
			matcher := newNameMatcher(tc.test)

			got := len(matcher.spans(tc.callee)) > 0 || matcher.inFamily(tc.callee)

			if got != tc.want {
				t.Errorf("%s names %s = %v, want %v", tc.test, tc.callee, got, tc.want)
			}
		})
	}
}

func TestLongestMatchesDropsANameInsideALongerOne(t *testing.T) {
	matcher := newNameMatcher("TestStringToStringCollectsPairs")
	reached := syntax.NameSet{"String": true, "StringToString": true, "parse": true}

	got := longestMatches(matcher, reached)

	if len(got) != 1 || got[0].name != "StringToString" {
		t.Errorf("longestMatches = %v, want only StringToString", got)
	}
}
