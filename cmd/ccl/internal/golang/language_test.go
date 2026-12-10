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
	"slices"
	"strings"
	"testing"

	"github.com/Cray-HPE/cani/cmd/ccl/internal/lint"
)

func TestBannedNamesPointAtCriteriaOfWhichCallATestMakes(t *testing.T) {
	for _, rule := range bannedNames {
		if !slices.Contains(nameCriteria, rule.Criterion) {
			t.Errorf("banned names of %s point at %s, which is not one of nameCriteria", rule.Package, rule.Criterion)
		}
	}
}

func TestGoDetectsWhatItsDetectorsFind(t *testing.T) {
	want := []string{
		lint.CritSleep, lint.CritSubprocess, lint.CritNetwork, lint.CritSetenv, lint.CritChdir, lint.CritPackageState,
		lint.CritSharedTemp, lint.CritClock, lint.CritRandom, lint.CritAmbient, lint.CritRandomIDs, lint.CritCannotFail,
		lint.CritSkip, lint.CritSideChannel, lint.CritSwallowedPanic, lint.CritUntested, lint.CritArrangeActAssert,
	}
	slices.Sort(want)

	detected := New().Detects()

	if !slices.Equal(detected, want) {
		t.Errorf("Detects() = %v, want every criterion of CC-11 read off the source: %v", detected, want)
	}
}

func TestGoClaimsGoFiles(t *testing.T) {
	cases := map[string]bool{"demo/demo.go": true, demoTest: true, "spec/demo_spec.sh": false, "go.mod": false}
	for name, want := range cases {
		if got := New().Claims(name); got != want {
			t.Errorf("Claims(%q) = %v, want %v", name, got, want)
		}
	}
}

func TestCheckBanTakesNamesOfAPackageUnderACriterionOfCalls(t *testing.T) {
	cases := []struct {
		name string
		ban  lint.Ban
		want string
	}{
		{"names of a package", lint.Ban{Criterion: lint.CritRandomIDs, Package: "github.com/gofrs/uuid", Names: []string{"NewV4"}}, ""},
		{"a whole package", lint.Ban{Criterion: lint.CritNetwork, Package: "example.com/netutil"}, ""},
		{"a criterion of shape", lint.Ban{Criterion: lint.CritCannotFail, Package: "example.com/assert"}, "takes one of"},
		{"no package", lint.Ban{Criterion: lint.CritRandomIDs}, "and an import path"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			err := New().CheckBan(testCase.ban)

			if (err == nil) != (testCase.want == "") || (err != nil && !strings.Contains(err.Error(), testCase.want)) {
				t.Errorf("error = %v, want %q", err, testCase.want)
			}
		})
	}
}

func TestReadKeepsOutWhatThePolicyBansBesideWhatGoBans(t *testing.T) {
	files := sources(map[string]string{demoTest: testFile(inTest("time.Sleep(1)\n\t_ = uuid.NewV4()"), "time", "github.com/gofrs/uuid")})
	bans := []lint.Ban{{Criterion: lint.CritRandomIDs, Package: "github.com/gofrs/uuid", Names: []string{"NewV4"}}}

	read, err := New().Read(files, lint.Options{Bans: bans})

	var got []string
	for _, f := range read.Findings {
		got = append(got, f.Criterion+" "+f.Detail)
	}
	want := []string{lint.CritSleep + " time.Sleep", lint.CritRandomIDs + " uuid.NewV4"}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("findings = %q, error = %v; want %q", got, err, want)
	}
}

func TestModulePathNamesTheModuleAtTheRoot(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"a module at the root", map[string]string{manifestName: "module example.com/app\n\ngo 1.25\n"}, "example.com/app"},
		{"no go.mod", map[string]string{}, ""},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			got := ModulePath(sources(testCase.files))

			if got != testCase.want {
				t.Errorf("ModulePath = %q, want %q", got, testCase.want)
			}
		})
	}
}
