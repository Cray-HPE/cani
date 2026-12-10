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
	"go/ast"
	"go/token"
	"strconv"
	"testing"
)

func TestLiteralHostNamesTheHostOfAnAddress(t *testing.T) {
	cases := []struct {
		text      string
		form      addressForm
		wantHost  string
		wantNamed bool
		wantOwn   bool
	}{
		{"https://example.com/x", formURL, "example.com", true, false},
		{"http://127.0.0.1:8080", formURL, "127.0.0.1", true, true},
		{"[::1]:443", formHostPort, "::1", true, true},
		{":0", formHostPort, "", true, true},
		{"0.0.0.0:80", formHostPort, "0.0.0.0", true, true},
		{"example.com", formHost, "example.com", true, false},
		{"example.com:443", formURL, "", false, false},
		{"user:42", formURL, "", false, false},
		{"example.com", formHostPort, "", false, false},
		{"http://%s/x", formURL, "", false, false},
		{"load the library: %v", formHostPort, "", false, false},
		{"/path/only", formURL, "", false, false},
	}
	for _, testCase := range cases {
		t.Run(testCase.text, func(t *testing.T) {
			literal := &ast.BasicLit{Kind: token.STRING, Value: strconv.Quote(testCase.text)}

			host, named := literalHost(literal, testCase.form)

			if host != testCase.wantHost || named != testCase.wantNamed || (named && isLoopback(host) != testCase.wantOwn) {
				t.Errorf("host = %q, named = %v, own = %v; want %q, %v, %v",
					host, named, isLoopback(host), testCase.wantHost, testCase.wantNamed, testCase.wantOwn)
			}
		})
	}
}
