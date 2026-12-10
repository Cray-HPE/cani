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
	"strings"
	"testing"
)

// silence redirects a command's output and error streams to buffers so tests
// do not print usage/help noise.
func silence(c *Command) {
	c.SetOut(&bytes.Buffer{})
	c.SetErr(&bytes.Buffer{})
}

func TestFindResolvesNestedSubcommands(t *testing.T) {
	root := &Command{Use: "root"}
	mid := &Command{Use: "mid"}
	leaf := &Command{Use: "leaf"}
	root.AddCommand(mid)
	mid.AddCommand(leaf)

	got, rest := root.find([]string{"mid", "leaf", "pos"})
	if got != leaf {
		t.Fatalf("find resolved %q, want leaf", got.Name())
	}
	if len(rest) != 1 || rest[0] != "pos" {
		t.Errorf("rest = %v, want [pos]", rest)
	}
}

func TestFindSkipsInterspersedFlags(t *testing.T) {
	root := &Command{Use: "root"}
	imp := &Command{Use: "import"}
	imp.PersistentFlags().String("phase", "etl", "")
	csm := &Command{Use: "csm"}
	imp.AddCommand(csm)
	root.AddCommand(imp)

	got, rest := root.find([]string{"import", "--phase", "et", "csm"})
	if got != csm {
		t.Fatalf("find resolved %q, want csm", got.Name())
	}
	if strings.Join(rest, " ") != "--phase et" {
		t.Errorf("rest = %v, want [--phase et]", rest)
	}
}

func TestPersistentFlagInheritance(t *testing.T) {
	root := &Command{Use: "root"}
	parent := &Command{Use: "show"}
	parent.PersistentFlags().StringP("format", "o", "table", "")
	var got string
	child := &Command{
		Use: "rack",
		RunE: func(cmd *Command, args []string) error {
			got, _ = cmd.Flags().GetString("format")
			return nil
		},
	}
	parent.AddCommand(child)
	root.AddCommand(parent)
	silence(root)

	target, rest := root.find([]string{"show", "rack", "--format", "json"})
	if err := target.run(rest); err != nil {
		t.Fatalf("run error = %v", err)
	}
	if got != "json" {
		t.Errorf("inherited format = %q, want json", got)
	}
}

func TestRunPipelineOrder(t *testing.T) {
	var order []string
	root := &Command{
		Use:               "root",
		PersistentPreRunE: func(c *Command, a []string) error { order = append(order, "persistent"); return nil },
	}
	child := &Command{
		Use:     "child",
		Args:    func(c *Command, a []string) error { order = append(order, "args"); return nil },
		PreRunE: func(c *Command, a []string) error { order = append(order, "prerun"); return nil },
		RunE:    func(c *Command, a []string) error { order = append(order, "run"); return nil },
	}
	root.AddCommand(child)
	silence(root)

	target, rest := root.find([]string{"child"})
	if err := target.run(rest); err != nil {
		t.Fatalf("run error = %v", err)
	}
	want := "persistent args prerun run"
	if strings.Join(order, " ") != want {
		t.Errorf("order = %v, want %q", order, want)
	}
}

func TestArgsValidatorRejects(t *testing.T) {
	ran := false
	root := &Command{Use: "root"}
	child := &Command{
		Use:  "rm",
		Args: ExactArgs(1),
		RunE: func(c *Command, a []string) error { ran = true; return nil },
	}
	root.AddCommand(child)
	silence(root)

	target, rest := root.find([]string{"rm"})
	if err := target.run(rest); err == nil {
		t.Error("expected error from ExactArgs(1) with no args")
	}
	if ran {
		t.Error("RunE should not run when Args validation fails")
	}
}

func TestRequiredTogetherValidation(t *testing.T) {
	newCmd := func() *Command {
		root := &Command{Use: "root"}
		c := &Command{Use: "auth", RunE: func(c *Command, a []string) error { return nil }}
		c.Flags().String("user", "", "")
		c.Flags().String("pass", "", "")
		c.Flags().String("host", "", "")
		c.MarkFlagsRequiredTogether("user", "pass", "host")
		root.AddCommand(c)
		silence(root)
		return root
	}

	root := newCmd()
	target, rest := root.find([]string{"auth", "--user", "bob"})
	if err := target.run(rest); err == nil {
		t.Error("expected error when only one of the group is set")
	}

	root = newCmd()
	target, rest = root.find([]string{"auth", "--user", "bob", "--pass", "x", "--host", "h"})
	if err := target.run(rest); err != nil {
		t.Errorf("unexpected error when all set: %v", err)
	}
}

func TestAliasResolution(t *testing.T) {
	root := &Command{Use: "root"}
	vlan := &Command{Use: "vlan", Aliases: []string{"vlans"}}
	root.AddCommand(vlan)

	got := root.findChild("vlans")
	if got != vlan {
		t.Errorf("findChild(vlans) = %v, want vlan", got)
	}
}

func TestVersionFlag(t *testing.T) {
	var out bytes.Buffer
	root := &Command{Use: "cani", Version: "1.2.3", RunE: func(c *Command, a []string) error { return nil }}
	root.SetOut(&out)
	root.SetErr(&bytes.Buffer{})

	target, rest := root.find([]string{"--version"})
	if err := target.run(rest); err != nil {
		t.Fatalf("run error = %v", err)
	}
	if !strings.Contains(out.String(), "1.2.3") {
		t.Errorf("version output = %q, want it to contain 1.2.3", out.String())
	}
}

func TestHelpListsSubcommandsAndFlags(t *testing.T) {
	root := &Command{Use: "root", Short: "root cmd"}
	child := &Command{Use: "child", Short: "a child"}
	root.AddCommand(child)
	root.Flags().String("thing", "", "a thing flag")

	usage := root.UsageString()
	if !strings.Contains(usage, "child") {
		t.Errorf("usage missing subcommand: %q", usage)
	}
	if !strings.Contains(usage, "--thing") {
		t.Errorf("usage missing flag: %q", usage)
	}
}
