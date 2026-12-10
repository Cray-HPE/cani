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
	"slices"

	"github.com/Cray-HPE/cani/cmd/ccl/internal/lint"
)

// The criteria of CC-11 that are a matter of which name a test uses: CC-11.F1
// no sleeping, CC-11.F2 no external programs, CC-11.I1 environment only
// through t.Setenv, CC-11.I2 working directory only through t.Chdir,
// CC-11.I4 private temp space (os.TempDir), CC-11.R1 no wall clock, CC-11.R2
// no unseeded randomness, CC-11.R3 no ambient machine state, CC-11.R4 fixed
// identifiers, CC-11.S3 the verdict comes from testing.T. A new name is a row
// of bannedNames, or a ban in the policy of a repository.

// exitName is the function of package os that ends the process.
const exitName = "Exit"

// nameCriteria are the criteria that are a matter of which function a test
// calls: those of bannedNames, and CC-11.F3, under which a policy may ban a
// way to the network of a repository's own.
var nameCriteria = []string{
	lint.CritSleep, lint.CritSubprocess, lint.CritNetwork, lint.CritSetenv, lint.CritChdir, lint.CritSharedTemp,
	lint.CritClock, lint.CritRandom, lint.CritAmbient, lint.CritRandomIDs, lint.CritSideChannel,
}

// setupCriteria are the criteria TestMain and init are not held to: they set
// up the run of the whole package once, before any test, where t.Setenv,
// t.Chdir, t.Cleanup and t.TempDir do not reach.
var setupCriteria = []string{lint.CritSetenv, lint.CritChdir, lint.CritPackageState, lint.CritSharedTemp}

// sharedSourceDraws are the functions of math/rand and math/rand/v2 that draw
// from the source the whole process shares. rand.New with a constant seed is
// repeatable and is not among them.
var sharedSourceDraws = []string{
	"ExpFloat64", "Float32", "Float64", "Int", "Int31", "Int31n", "Int32", "Int32N", "Int63", "Int63n", "Int64",
	"Int64N", "IntN", "Intn", "N", "NormFloat64", "Perm", "Read", "Seed", "Shuffle", "Uint", "Uint32", "Uint32N",
	"Uint64", "Uint64N", "UintN",
}

// bannedNames is the table behind every criterion that is a matter of which
// function a test calls: each row ties names a package exports to the
// criterion that keeps them out of test code, and a row with no names bans
// every name of its package. A new criterion of that kind needs a row here
// and a line in the catalog, nothing else.
var bannedNames = []lint.Ban{
	banRow(lint.CritSleep, "time", "Sleep"),
	banRow(lint.CritSubprocess, "os/exec", "Command", "CommandContext", "LookPath"),
	banRow(lint.CritSubprocess, "os", "StartProcess"),
	banRow(lint.CritSubprocess, "syscall", "Exec", "ForkExec", "StartProcess"),
	banRow(lint.CritSetenv, "os", "Setenv", "Unsetenv", "Clearenv"),
	banRow(lint.CritSetenv, "syscall", "Setenv", "Unsetenv", "Clearenv"),
	banRow(lint.CritChdir, "os", "Chdir"),
	banRow(lint.CritChdir, "syscall", "Chdir"),
	banRow(lint.CritSharedTemp, "os", "TempDir"),
	banRow(lint.CritClock, "time", "Now", "Since", "Until"),
	banRow(lint.CritRandom, "math/rand", sharedSourceDraws...),
	banRow(lint.CritRandom, "math/rand/v2", sharedSourceDraws...),
	banRow(lint.CritRandom, "crypto/rand"),
	banRow(lint.CritAmbient, "os",
		"Getenv", "LookupEnv", "Environ", "ExpandEnv", "Hostname", "UserHomeDir", "UserCacheDir", "UserConfigDir",
		"Getwd", "Getpid", "Executable"),
	banRow(lint.CritAmbient, "syscall", "Getenv"),
	banRow(lint.CritAmbient, "os/user"),
	banRow(lint.CritRandomIDs, "github.com/google/uuid", "New", "NewString", "NewRandom", "NewUUID", "NewV6", "NewV7"),
	banRow(lint.CritSideChannel, "fmt", "Print", "Printf", "Println"),
	banRow(lint.CritSideChannel, "log",
		"Print", "Printf", "Println", "Fatal", "Fatalf", "Fatalln", "Panic", "Panicf", "Panicln"),
	banRow(lint.CritSideChannel, "os", "Exit"),
}

// banRow is one row of bannedNames: the names of a package a criterion keeps
// out of test code, or none for every name of it.
func banRow(criterion, importPath string, names ...string) lint.Ban {
	return lint.Ban{Criterion: criterion, Package: importPath, Names: names}
}

// anyName stands for every name of a package in a bannedIndex.
const anyName = "*"

// bannedIndex maps an import path and a name it exports to a criterion.
type bannedIndex map[string]map[string]string

// indexBanned indexes the rows of a ban table, the policy's after ccl's own.
func indexBanned(rules []lint.Ban) bannedIndex {
	index := bannedIndex{}
	for _, rule := range rules {
		if index[rule.Package] == nil {
			index[rule.Package] = map[string]string{}
		}
		for _, name := range namesOrAny(rule) {
			index[rule.Package][name] = rule.Criterion
		}
	}
	return index
}

func namesOrAny(rule lint.Ban) []string {
	if len(rule.Names) == 0 {
		return []string{anyName}
	}
	return rule.Names
}

// lookup returns the criterion that bans name of the package at importPath.
func (index bannedIndex) lookup(importPath, name string) (string, bool) {
	names := index[importPath]
	if criterion, ok := names[name]; ok {
		return criterion, true
	}
	criterion, ok := names[anyName]
	return criterion, ok
}

// checkNames reports every use of a name the catalog keeps out of test code:
// the criteria that are a matter of which function a test calls.
func (s *funcScope) checkNames(root ast.Node) {
	ast.Inspect(root, func(node ast.Node) bool {
		if selector, ok := node.(*ast.SelectorExpr); ok {
			s.checkSelector(selector)
		}
		return true
	})
}

func (s *funcScope) checkSelector(selector *ast.SelectorExpr) {
	importPath, ok := s.importOf(selector.X)
	if !ok {
		return
	}
	criterion, found := s.banned.lookup(importPath, selector.Sel.Name)
	if found && !s.entitled(criterion, importPath, selector.Sel.Name) {
		s.report(selector.Pos(), criterion, qualified(selector))
	}
}

// entitled reports whether a banned name is the job of the function that
// uses it. An Example is not held to CC-11.S3: its verdict is what it prints,
// which go test compares with its Output comment, and it fails by ending the
// program, as log.Fatal and os.Exit do. TestMain and init set up the run of
// the whole package (setupCriteria), and TestMain ends it with os.Exit.
func (s *funcScope) entitled(criterion, importPath, name string) bool {
	switch {
	case s.isExample():
		return criterion == lint.CritSideChannel
	case s.isSetup():
		return slices.Contains(setupCriteria, criterion) || (s.isTestMain() && importPath == osPath && name == exitName)
	}
	return false
}
