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
	"testing"

	"github.com/Cray-HPE/cani/cmd/ccl/internal/lint"
)

func TestNetworkIsJudgedByWhereACallGoes(t *testing.T) {
	web := []string{"net/http", "net/http/httptest"}
	cases := []struct {
		name    string
		imports []string
		body    string
		want    []string
	}{
		{"a server of its own", web,
			inTest("srv := httptest.NewServer(handler)\n\tdefer srv.Close()\n\t_, _ = http.Get(srv.URL + \"/x\")"), nil},
		{"a listener of its own", []string{"net"},
			inTest("ln, _ := net.Listen(\"tcp\", \"127.0.0.1:0\")\n\t_, _ = net.Dial(\"tcp\", ln.Addr().String())"), nil},
		{"an address followed to its server", web, inTest("u := srv.URL + \"/x\"\n\t_, _ = http.Get(u)"), nil},
		{"a request made for its server", web,
			inTest("req, _ := http.NewRequest(http.MethodGet, srv.URL, nil)\n\t_, _ = http.DefaultClient.Do(req)"), nil},
		{"the loopback", web, inTest(`_, _ = http.Get("http://localhost:8080/x")`), nil},
		{"a Unix socket", []string{"net"}, inTest(`_, _ = net.Dial("unix", "/run/demo.sock")`), nil},
		{"methods that only share a name", web, inTest("_ = header.Get(\"Content-Type\")\n\t_ = values.Get(\"q\")"), nil},
		{"a Do that is not a client's", []string{"fmt"}, inTest("once.Do(func() { _ = fmt.Sprintf(\"load: %v\", 1) })"), nil},
		{"a key that only looks like an address", nil, inTest(`_ = cache.Get("user:42")`), nil},
		{"a host off the machine", web, inTest(`_, _ = http.Get("https://example.com/x")`),
			[]string{lint.CritNetwork + " http.Get to example.com"}},
		{"a client of its own, to a host off the machine", web,
			inTest("client := &http.Client{}\n\t_, _ = client.Get(\"https://api.example.com/v1\")"),
			[]string{lint.CritNetwork + " client.Get to api.example.com"}},
		{"a request made for a host off the machine", web,
			inTest("client := &http.Client{}\n\treq, _ := http.NewRequest(\"GET\", \"https://example.com\", nil)\n\t_, _ = client.Do(req)"),
			[]string{lint.CritNetwork + " client.Do to example.com"}},
		{"a dialer of its own, to a host off the machine", []string{"net"},
			inTest("dialer := net.Dialer{}\n\t_, _ = dialer.Dial(\"tcp\", \"example.com:80\")"),
			[]string{lint.CritNetwork + " dialer.Dial to example.com"}},
		{"the default client under another name", web,
			inTest("client := http.DefaultClient\n\t_, _ = client.Get(\"https://example.com\")"),
			[]string{lint.CritNetwork + " client.Get to example.com"}},
		{"a client with a transport of its own", web,
			inTest("client := &http.Client{Transport: stub}\n\t_, _ = client.Get(\"https://example.com\")"), nil},
		{"a client from elsewhere", web, inTest(`_, _ = client.Get("https://example.com")`), nil},
		{"a closure of a package-level value", web,
			"var _ = describe(func() {\n\tu := srv.URL + \"/x\"\n\t_, _ = http.Get(u)\n})", nil},
		{"a default way out, to an address nothing ties to the test", web, inTest("_, _ = http.Get(address)"),
			[]string{lint.CritNetwork + " http.Get to an address nothing ties to the test"}},
		{"a lookup of a name", []string{"net"}, inTest("_, _ = net.LookupHost(\"example.com\")\n\t_, _ = net.LookupHost(\"localhost\")"),
			[]string{lint.CritNetwork + " net.LookupHost to example.com"}},
		{"outside a function", web, "var reply, _ = http.Get(\"https://example.com\")", []string{lint.CritNetwork + " http.Get to example.com"}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			files := map[string]string{demoTest: testFile(testCase.body, testCase.imports...)}

			assertFindings(t, files, testCase.want)
		})
	}
}
