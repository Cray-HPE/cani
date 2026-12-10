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
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// What a command reads and writes: the files, git and the standard streams.

// baselineMode is the permission of the baseline: it is a committed text file.
const baselineMode = 0o644

// workspace is what a command reads and writes. main binds it to the real
// file system, git and the standard streams; tests bind it to fakes.
type workspace struct {
	Files  fs.FS
	Git    gitRunner
	Write  func(name string, data []byte) error
	Stdin  io.Reader
	Stdout io.Writer
}

// openWorkspace binds a workspace to the directory at root.
func openWorkspace(root string) workspace {
	return workspace{
		Files: os.DirFS(root),
		Git:   func(args ...string) (string, error) { return runGit(root, args...) },
		Write: func(name string, data []byte) error {
			return os.WriteFile(filepath.Join(root, filepath.FromSlash(name)), data, baselineMode)
		},
		Stdin:  os.Stdin,
		Stdout: os.Stdout,
	}
}

// runGit runs git in root and returns its output, or what it said went wrong.
func runGit(root string, args ...string) (string, error) {
	output, err := exec.Command("git", append([]string{"-C", root}, args...)...).Output()
	var failed *exec.ExitError
	if errors.As(err, &failed) {
		return "", fmt.Errorf("git %s: %s", args[0], strings.TrimSpace(string(failed.Stderr)))
	}
	return string(output), err
}

// survey is the code as it stands: what reading it found, the findings among
// them that the baseline records, and the policy it was read under.
type survey struct {
	analysis
	Found ledger
	Rules policy
}

func (w workspace) survey(opts options) (*survey, error) {
	rules, err := w.policy(opts)
	if err != nil {
		return nil, err
	}
	read, err := readSource(w.Files, rules, opts.Nested)
	if err != nil {
		return nil, err
	}
	return &survey{analysis: read, Found: tally(read.Findings), Rules: rules}, nil
}

// policy reads the policy file. One that is not there is no policy, unless
// -policy named it; -policy "" asks for none.
func (w workspace) policy(opts options) (policy, error) {
	if opts.Policy == "" {
		return basePolicy(), nil
	}
	text, err := fs.ReadFile(w.Files, opts.Policy)
	switch {
	case errors.Is(err, fs.ErrNotExist) && !opts.PolicyNamed:
		return basePolicy(), nil
	case err != nil:
		return policy{}, fmt.Errorf("reading the policy: %w", err)
	}
	return parsePolicy(string(text), languages())
}

// recorded reads the baseline. A missing one is an fs.ErrNotExist.
func (w workspace) recorded(name string) (ledger, error) {
	text, err := fs.ReadFile(w.Files, name)
	if err != nil {
		return nil, fmt.Errorf("reading the baseline: %w", err)
	}
	return parseLedger(string(text))
}
