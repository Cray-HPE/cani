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

func TestBannedNamesAreFoundByImport(t *testing.T) {
	cases := []struct {
		name    string
		imports []string
		body    string
		want    []string
	}{
		{"sleep", []string{"time"}, inTest("time.Sleep(time.Millisecond)"), []string{lint.CritSleep + " time.Sleep"}},
		{"renamed import", []string{`clock "time"`}, inTest("clock.Sleep(1)"), []string{lint.CritSleep + " clock.Sleep"}},
		{"local of the same name", []string{"time"}, inTest("time := newTimer()\n\ttime.Sleep(1)"), nil},
		{"same name, other package", []string{"example.com/fake/time"}, inTest("time.Sleep(1)"), nil},
		{"external program", []string{"os/exec"}, inTest(`_ = exec.Command("git")`), []string{lint.CritSubprocess + " exec.Command"}},
		{"own server", []string{"net/http/httptest"}, inTest("httptest.NewServer(handler)"), nil},
		{"environment", []string{"os"}, inTest(`os.Setenv("A", "b")`), []string{lint.CritSetenv + " os.Setenv"}},
		{"environment through t", nil, inTest(`t.Setenv("A", "b")`), nil},
		{"working directory", []string{"os"}, inTest("os.Chdir(dir)"), []string{lint.CritChdir + " os.Chdir"}},
		{"wall clock", []string{"time"}, inTest("_ = time.Now()"), []string{lint.CritClock + " time.Now"}},
		{"fixed time", []string{"time"}, inTest("_ = time.Date(2024, time.May, 1, 0, 0, 0, 0, time.UTC)"), nil},
		{"shared random source", []string{"math/rand"}, inTest("_ = rand.Intn(3)"), []string{lint.CritRandom + " rand.Intn"}},
		{"seeded random source", []string{"math/rand"}, inTest("_ = rand.New(rand.NewSource(1)).Intn(3)"), nil},
		{"random v2", []string{"math/rand/v2"}, inTest("_ = rand.IntN(3)"), []string{lint.CritRandom + " rand.IntN"}},
		{"crypto random", []string{"crypto/rand"}, inTest("rand.Read(buffer)"), []string{lint.CritRandom + " rand.Read"}},
		{"machine state", []string{"os", "os/user"}, inTest(`_ = os.Getenv("HOME")` + "\n\t_, _ = user.Current()"),
			[]string{lint.CritAmbient + " os.Getenv", lint.CritAmbient + " user.Current"}},
		{"random identifier", []string{"github.com/google/uuid"}, inTest("_ = uuid.New()"), []string{lint.CritRandomIDs + " uuid.New"}},
		{"fixed identifier", []string{"github.com/google/uuid"},
			inTest(`_ = uuid.MustParse("00000000-0000-0000-0000-000000000001")`), nil},
		{"side channels", []string{"fmt", "log", "os"}, inTest(`fmt.Println("x")` + "\n\t" + `log.Fatal("x")` + "\n\tos.Exit(1)"),
			[]string{lint.CritSideChannel + " fmt.Println", lint.CritSideChannel + " log.Fatal", lint.CritSideChannel + " os.Exit"}},
		{"formatting is no side channel", []string{"fmt"}, inTest(`_ = fmt.Sprintf("%d", 1)`), nil},
		{"outside a function", []string{"time"}, "var started = time.Now()", []string{lint.CritClock + " time.Now"}},
		{"a variable named like the package it comes from", []string{"github.com/google/uuid"},
			inTest("uuid := uuid.New()\n\t_ = uuid.String()"), []string{lint.CritRandomIDs + " uuid.New"}},
		{"a result named like its package", []string{"os/user"}, inTest("user, err := user.Current()\n\t_, _ = user, err"),
			[]string{lint.CritAmbient + " user.Current"}},
		{"looking for a program", []string{"os/exec"}, inTest(`_, _ = exec.LookPath("git")`), []string{lint.CritSubprocess + " exec.LookPath"}},
		{"through syscall", []string{"syscall"},
			inTest(`syscall.Setenv("A", "b")` + "\n\t" + `syscall.Chdir("/")` + "\n\t" + `_, _ = syscall.Getenv("A")`),
			[]string{lint.CritSetenv + " syscall.Setenv", lint.CritChdir + " syscall.Chdir", lint.CritAmbient + " syscall.Getenv"}},
		{"where and which the process is", []string{"os"}, inTest("_, _ = os.Getwd()\n\t_ = os.Getpid()"),
			[]string{lint.CritAmbient + " os.Getwd", lint.CritAmbient + " os.Getpid"}},
		{"TestMain ends the run", []string{"os"}, "func TestMain(m *testing.M) {\n\tos.Exit(m.Run())\n}", nil},
		{"an example prints what it shows", []string{"fmt"}, "func ExampleRun() {\n\tfmt.Println(1)\n\t// Output: 1\n}", nil},
		{"an example fails by ending the program", []string{"fmt", "log", "os"},
			"func ExampleRun() {\n\tif err := run(); err != nil {\n\t\tlog.Fatal(err)\n\t}\n\tfmt.Fprintln(os.Stderr, 1)\n\tos.Exit(1)\n}", nil},
		{"an example is held to the rest", []string{"fmt", "time"}, "func ExampleRun() {\n\tfmt.Println(time.Now())\n}",
			[]string{lint.CritClock + " time.Now"}},
		{"TestMain sets the package up", []string{"os"},
			"func TestMain(m *testing.M) {\n\tos.Setenv(\"A\", \"b\")\n\tos.Chdir(\"testdata\")\n\t_ = os.TempDir()\n\tos.Exit(m.Run())\n}", nil},
		{"init sets the package up", []string{"os"}, "func init() {\n\tos.Setenv(\"A\", \"b\")\n}", nil},
		{"init does not end the run", []string{"os"}, "func init() {\n\tos.Exit(1)\n}", []string{lint.CritSideChannel + " os.Exit"}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			files := map[string]string{demoTest: testFile(testCase.body, testCase.imports...)}

			assertFindings(t, files, testCase.want)
		})
	}
}
