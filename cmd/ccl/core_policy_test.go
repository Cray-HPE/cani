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
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/Cray-HPE/cani/cmd/ccl/internal/lint"
)

func TestParsePolicyReadsWhatARepositorySays(t *testing.T) {
	text := "# what this repository asks\r\ndisable CC-11.F2 the command under test is a program # it has to run\r\n\n" +
		"ban CC-11.R4 github.com/gofrs/uuid NewV4 NewV7\nban CC-11.F3 example.com/netutil\n"

	read, err := parsePolicy(text, languages())

	wantBans := []lint.Ban{
		{Criterion: lint.CritRandomIDs, Package: "github.com/gofrs/uuid", Names: []string{"NewV4", "NewV7"}},
		{Criterion: lint.CritNetwork, Package: "example.com/netutil"},
	}
	sameBan := func(a, b lint.Ban) bool {
		return a.Criterion == b.Criterion && a.Package == b.Package && slices.Equal(a.Names, b.Names)
	}
	if err != nil || len(read.Readings) != 1 {
		t.Fatalf("readings = %v, error = %v; want Go alone, read under the whole root", read.Readings, err)
	}
	golang := read.Readings[0]
	if golang.Off[lint.CritSubprocess] != "the command under test is a program" || !slices.EqualFunc(golang.Bans, wantBans, sameBan) {
		t.Errorf("off = %v, bans = %v; want F2 off and both bans", golang.Off, golang.Bans)
	}
}

func TestParsePolicyReadsTheLanguagesItNames(t *testing.T) {
	text := "disable fake CC-11.S2 skips are what fake files are for\nlanguage go\nlanguage fake notes ./docs/\n" +
		"disable CC-11.F2 the command under test is a program\nban go CC-11.R4 github.com/gofrs/uuid NewV4\n"

	read, err := parsePolicy(text, knownToTests())

	var got []string
	for _, each := range read.Readings {
		got = append(got, fmt.Sprintf("%s %q off %v, %d ban(s)", each.Language.Name(), each.Paths, slices.Sorted(maps.Keys(each.Off)), len(each.Bans)))
	}
	want := []string{
		`go [] off [CC-11.F2], 1 ban(s)`,
		`fake ["notes" "docs"] off [CC-11.F2 CC-11.S2], 0 ban(s)`,
	}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("readings = %q, error = %v; want %q", got, err, want)
	}
}

func TestParsePolicyRefusesWhatItCannotTake(t *testing.T) {
	cases := []struct {
		name  string
		lines string
		want  string
	}{
		{"an unknown directive", "allow CC-11.F1", `"allow" is not a directive`},
		{"a criterion switched off for no reason", "disable CC-11.F1", "say why CC-11.F1 is off"},
		{"a criterion of the gate", "disable CC-01.1 too strict", "disable takes a criterion of CC-11 read off the source"},
		{"a criterion only a run shows", "disable CC-11.I5 the order is fixed", "disable takes a criterion of CC-11 read off the source"},
		{"a ban under a criterion of shape", "ban CC-11.S1 example.com/assert", "ban takes one of"},
		{"a ban with no package", "ban CC-11.R4", "ban takes one of"},
		{"a language with no name", "language", "language takes the name of a language: go, fake"},
		{"a language ccl does not read", "language cobol", `"cobol" is not a language ccl reads: go, fake`},
		{"a language named twice", "language go\nlanguage go cmd", "policy line 3: language go comes once"},
		{"a path outside the root", "language go ../elsewhere", `"../elsewhere" is not a path under the root`},
		{"a line about a language not read", "disable fake CC-11.S2 why", `"fake" is not a language the policy reads`},
		{"a ban among several languages", "language go\nlanguage fake\nban CC-11.R4 github.com/gofrs/uuid",
			"policy line 4: ban names its language when the policy reads more than one"},
		{"a ban the language cannot take", "language fake\nban fake CC-11.F1 sleep", "policy line 3: ban bans nothing"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			_, err := parsePolicy("# the first line\n"+testCase.lines+"\n", knownToTests())

			want := testCase.want
			if !strings.HasPrefix(want, "policy line") {
				want = "policy line 2: " + want
			}
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("error = %v, want one that says %q", err, want)
			}
		})
	}
}

func TestAPolicySwitchesCriteriaOffAndBansNames(t *testing.T) {
	office := newDesk(map[string]string{
		demoTest:      testFile(inTest("time.Sleep(1)\n\t_ = uuid.NewV4()"), "time", "github.com/gofrs/uuid"),
		defaultPolicy: "disable CC-11.F1 waiting is what this package does\nban CC-11.R4 github.com/gofrs/uuid NewV4\n",
	})

	state, err := office.workspace().survey(options{Policy: defaultPolicy})

	if err != nil {
		t.Fatalf("survey: %v", err)
	}
	if len(state.Findings) != 1 || state.Findings[0].Criterion != lint.CritRandomIDs || state.Findings[0].Detail != "uuid.NewV4" {
		t.Errorf("findings = %v, want only the banned uuid.NewV4: no sleep, its criterion is off", state.Findings)
	}
}

func TestCommandsReadThePolicyFile(t *testing.T) {
	scored := options{Baseline: defaultBaseline, Policy: defaultPolicy}
	named := options{Baseline: defaultBaseline, Policy: "policies/ccl.txt", PolicyNamed: true}
	cases := []struct {
		name     string
		policy   string
		opts     options
		wantErr  string
		wanted   []string
		unwanted []string
	}{
		{"a criterion switched off", "disable CC-11.S2 skipping is what this package shows\n", scored, "",
			[]string{"no skipping", "off    switched off by the policy: skipping is what this package shows"}, nil},
		{"no policy file", "", scored, "", []string{"no skipping"}, []string{"switched off"}},
		{"a policy file named and not there", "", named, "reading the policy", nil, nil},
		{"a policy that cannot be read", "disable CC-11.S2\n", scored, "policy line 1: say why", nil, nil},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			files := skipping(1)
			if testCase.policy != "" {
				files[defaultPolicy] = testCase.policy
			}
			office := deskWithBaseline(files, "")

			_, err := runScore(office.workspace(), testCase.opts)

			if (err == nil) != (testCase.wantErr == "") || (err != nil && !strings.Contains(err.Error(), testCase.wantErr)) {
				t.Errorf("error = %v, want %q", err, testCase.wantErr)
			}
			assertOutput(t, office.out.String(), testCase.wanted, testCase.unwanted)
		})
	}
}
