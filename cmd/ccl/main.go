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

// Command ccl, the clean-code linter, measures the Go code of a repository
// against the clean-code directives. It reads the source with the standard
// library alone, scores what it finds, and holds every file to a committed
// baseline so that code written before a directive is never made worse.
//
//	go install github.com/Cray-HPE/cani/cmd/ccl@latest
//
// It lints the repository it is run in, this one included: nothing in it is
// particular to a project. README.md is the guide of someone who runs it;
// catalog.go says where each criterion lives.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"time"
)

// Exit statuses: the gate held, the gate is broken, the tool could not run.
const (
	exitHeld = iota
	exitBroken
	exitFailed
)

// guideDoc is where the use of ccl is written down: its commands, its flags
// and what it prints.
const guideDoc = "https://github.com/Cray-HPE/cani/blob/main/cmd/ccl/README.md"

// Defaults of the flags.
const (
	defaultRoot     = "."
	defaultBaseline = ".ccl-baseline.txt"
	defaultTop      = 10
	defaultBudget   = time.Second
)

// command is one thing the tool does.
type command struct {
	Name    string
	Summary string
	Flags   func(flags *flag.FlagSet, opts *options)
	Run     func(w workspace, opts options) (bool, error)
}

// commands lists what the tool does, in the order the usage shows it.
func commands() []command {
	return []command{
		{"check", "hold the code to the baseline: no new findings, and gains recorded", checkFlags, runCheck},
		{"score", "rate the code against the directives; never fails", scoreFlags, runScore},
		{"baseline", "record in the baseline the findings the code has paid off", baselineFlags, runBaseline},
		{"probe", "judge a run of the tests from `go test -json` on standard input", probeFlags, runProbe},
	}
}

func main() {
	os.Exit(run(os.Args[1:], openWorkspace, os.Stderr))
}

// run carries out the command args name and returns the exit status.
func run(args []string, open func(root string) workspace, stderr io.Writer) int {
	chosen, ok := findCommand(args)
	if !ok {
		usage(stderr)
		return exitFailed
	}
	opts, err := chosen.parse(args[1:], stderr)
	if errors.Is(err, flag.ErrHelp) {
		return exitHeld
	}
	if err != nil {
		return exitFailed
	}
	held, err := chosen.Run(open(opts.Root), opts)
	if err != nil {
		fmt.Fprintln(stderr, "ccl:", err)
		return exitFailed
	}
	if !held {
		return exitBroken
	}
	return exitHeld
}

func findCommand(args []string) (command, bool) {
	for _, known := range commands() {
		if len(args) > 0 && args[0] == known.Name {
			return known, true
		}
	}
	return command{}, false
}

func usage(out io.Writer) {
	fmt.Fprintln(out, "ccl measures Go code against the clean-code directives")
	fmt.Fprintln(out)
	fmt.Fprintln(out, "usage: ccl <command> [flags]")
	fmt.Fprintln(out)
	for _, known := range commands() {
		fmt.Fprintf(out, "  %-9s %s\n", known.Name, known.Summary)
	}
	fmt.Fprintln(out, "\nrun a command with -h for its flags")
	fmt.Fprintf(out, "how to use it:  %s\n", guideDoc)
	fmt.Fprintf(out, "the directives: %s\n", directivesDoc)
}

// parse reads the flags of the command. The flag package says what is wrong
// with them on stderr.
func (c command) parse(args []string, stderr io.Writer) (options, error) {
	var opts options
	flags := flag.NewFlagSet("ccl "+c.Name, flag.ContinueOnError)
	flags.SetOutput(stderr)
	sharedFlags(flags, &opts)
	c.Flags(flags, &opts)
	if err := flags.Parse(args); err != nil {
		return opts, err
	}
	if flags.NArg() > 0 {
		fmt.Fprintf(stderr, "ccl %s: unexpected argument %q\n", c.Name, flags.Arg(0))
		return opts, errors.New("unexpected argument")
	}
	opts.Baseline = path.Clean(filepath.ToSlash(opts.Baseline))
	if opts.Policy != "" {
		opts.Policy = path.Clean(filepath.ToSlash(opts.Policy))
	}
	flags.Visit(func(set *flag.Flag) { opts.PolicyNamed = opts.PolicyNamed || set.Name == policyFlag })
	return opts, nil
}

// policyFlag names the policy file. A policy that is not there is no policy,
// unless the flag named it.
const policyFlag = "policy"

// sharedFlags are the flags every command takes. ccl probe reads no
// baseline, no policy and no source.
func sharedFlags(flags *flag.FlagSet, opts *options) {
	flags.StringVar(&opts.Root, "root", defaultRoot, "directory to scan")
	flags.StringVar(&opts.Baseline, "baseline", defaultBaseline, "baseline file, relative to the root")
	flags.StringVar(&opts.Policy, policyFlag, defaultPolicy,
		"policy file, relative to the root: the criteria switched off and the names banned")
	flags.BoolVar(&opts.Nested, "nested", false,
		"also read the modules nested in the root module, which `go test ./...` leaves out")
}

func checkFlags(flags *flag.FlagSet, opts *options) {
	flags.BoolVar(&opts.Advisory, "advisory", false, "report what is broken without failing")
	flags.StringVar(&opts.Base, "base", "",
		"branch or commit the change is measured against; lists the findings left in the packages it touched")
	flags.BoolVar(&opts.Scout, "scout", false,
		"also fail when a package touched since -base carries no fewer findings ("+critTouchedCleaner+")")
	flags.BoolVar(&opts.Annotate, "annotate", false, "also print what is reported as GitHub Actions annotations")
}

func scoreFlags(flags *flag.FlagSet, opts *options) {
	flags.StringVar(&opts.Base, "base", "", "branch or commit the change is measured against")
	flags.BoolVar(&opts.Findings, "findings", false, "list the findings behind the score")
	flags.StringVar(&opts.Only, "only", "", "with -findings: only criteria that start with this, such as CC-11.S")
	flags.StringVar(&opts.Under, "under", "", "with -findings: only files under this path")
	flags.IntVar(&opts.Top, "top", defaultTop, "how many packages to list by debt")
}

func baselineFlags(flags *flag.FlagSet, opts *options) {
	flags.BoolVar(&opts.Accept, "accept", false, "record new debt too: a deliberate act, to be explained in the commit")
}

func probeFlags(flags *flag.FlagSet, opts *options) {
	flags.BoolVar(&opts.Advisory, "advisory", false, "report what is broken without failing")
	flags.DurationVar(&opts.Budget, "budget", defaultBudget, "how long a test may take ("+critTimeBudget+")")
}

// options are the flags of the commands; each command declares the ones it reads.
type options struct {
	Root        string
	Baseline    string
	Policy      string
	PolicyNamed bool // -policy was given, so the file has to be there
	Nested      bool
	Base        string
	Advisory    bool
	Scout       bool
	Annotate    bool
	Accept      bool
	Findings    bool
	Only        string
	Under       string
	Top         int
	Budget      time.Duration
}
