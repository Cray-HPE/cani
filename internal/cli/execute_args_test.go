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
package cli

import (
	"bytes"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestExecuteUsesSetArgs(t *testing.T) {
	// Arrange.
	var gotArgs []string
	var gotName string
	root := &Command{Use: "root"}
	root.PersistentFlags().String("name", "", "")
	sub := &Command{
		Use: "sub",
		RunE: func(cmd *Command, args []string) error {
			gotArgs = args
			gotName, _ = cmd.Flags().GetString("name")
			return nil
		},
	}
	root.AddCommand(sub)
	saved := os.Args
	os.Args = []string{"root", "--no-such-flag"}
	t.Cleanup(func() { os.Args = saved })

	// Act.
	root.SetArgs([]string{"sub", "--name", "x", "a", "b"})
	err := root.Execute()

	// Assert.
	if err != nil {
		t.Fatalf("Execute: unexpected error: %v", err)
	}
	if !slices.Equal(gotArgs, []string{"a", "b"}) {
		t.Errorf("positionals = %v, want [a b]", gotArgs)
	}
	if gotName != "x" {
		t.Errorf("--name = %q, want %q", gotName, "x")
	}
}

func TestExecuteWithEmptySetArgsRunsRoot(t *testing.T) {
	// Arrange.
	ran := false
	root := &Command{Use: "root", Args: NoArgs, RunE: func(cmd *Command, args []string) error {
		ran = len(args) == 0
		return nil
	}}
	saved := os.Args
	os.Args = []string{"root", "stray"}
	t.Cleanup(func() { os.Args = saved })

	// Act.
	root.SetArgs([]string{})
	err := root.Execute()

	// Assert.
	if err != nil {
		t.Fatalf("Execute: unexpected error: %v", err)
	}
	if !ran {
		t.Error("root RunE did not run with zero positionals")
	}
}

func TestExecuteReportsParseErrorsOnStderr(t *testing.T) {
	// Arrange.
	var stderr bytes.Buffer
	root := &Command{Use: "root", RunE: func(*Command, []string) error { return nil }}
	root.Flags().Int("position", 0, "")
	root.SetErr(&stderr)

	// Act.
	root.SetArgs([]string{"--position", "abc"})
	err := root.Execute()

	// Assert.
	if err == nil || !strings.Contains(err.Error(), `invalid argument "abc" for --position`) {
		t.Fatalf("Execute error = %v, want the named value error", err)
	}
	if !strings.Contains(stderr.String(), `Error: invalid argument "abc" for --position`) {
		t.Errorf("stderr = %q, want the error line", stderr.String())
	}
}
