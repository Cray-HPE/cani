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
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestOpenWorkspaceWorksUnderItsRoot(t *testing.T) {
	root := tempTree(t, skipping(1))
	office := openWorkspace(root)
	office.Stdout = &bytes.Buffer{}

	held, err := runBaseline(office, options{Baseline: defaultBaseline, Accept: true})

	if err != nil || !held {
		t.Fatalf("held = %v, error = %v, want the first baseline recorded", held, err)
	}
	onDisk, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(defaultBaseline)))
	if err != nil || string(onDisk) != baselineHeader+skipsLine+"1\n" {
		t.Errorf("baseline on disk = %q, error = %v", onDisk, err)
	}
	recorded, err := office.recorded(defaultBaseline)
	if err != nil || recorded.total() != 1 {
		t.Errorf("recorded = %v, error = %v, want the one finding read back", recorded, err)
	}
}

// tempTree writes the files under a directory of the test's own and returns
// the directory.
func tempTree(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for name, text := range files {
		target := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return root
}
