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

package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Cray-HPE/cani/internal/xdg"
)

// TestConfigFilePrefersTheFlagOverTheDefault verifies the config file a run
// uses is the --config flag when given, else cani.yml in the config directory.
//
// Why it matters: the default is resolved when a command runs rather than when
// the flag is defined, so --help and the generated docs no longer carry the
// home directory of whoever built them.
func TestConfigFilePrefersTheFlagOverTheDefault(t *testing.T) {
	paths := xdg.Paths{Config: "/home/ada/.config/cani", Data: "/home/ada/.local/share/cani"}

	if got, want := configFile("/srv/site-a/cani.yml", paths), "/srv/site-a/cani.yml"; got != want {
		t.Errorf("configFile with a flag = %q, want %q", got, want)
	}
	if got, want := configFile("", paths), "/home/ada/.config/cani/cani.yml"; got != want {
		t.Errorf("configFile without a flag = %q, want %q", got, want)
	}
}

// TestDatastorePathPrefersFlagThenConfigThenDefault verifies the datastore a
// run uses is the --datastore-path flag, else the config file's value, else
// the default in the data directory.
//
// Why it matters: the default is no longer written to the config file, so this
// is the one place that decides which inventory a command reads and writes.
// Data choice: three distinct paths, so a wrong precedence returns a path that
// belongs to another source.
func TestDatastorePathPrefersFlagThenConfigThenDefault(t *testing.T) {
	paths := xdg.Paths{Config: "/home/ada/.config/cani", Data: "/home/ada/.local/share/cani"}
	cases := []struct {
		name       string
		flag       string
		configured string
		want       string
	}{
		{"flag wins over the config file", "/tmp/override.json", "/srv/site-a/canidb.json", "/tmp/override.json"},
		{"config file wins over the default", "", "/srv/site-a/canidb.json", "/srv/site-a/canidb.json"},
		{"default is in the data directory", "", "", "/home/ada/.local/share/cani/canidb.json"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := datastorePath(tc.flag, tc.configured, paths)

			if err != nil {
				t.Fatalf("datastorePath: %v", err)
			}
			if got != tc.want {
				t.Errorf("datastorePath(%q, %q) = %q, want %q", tc.flag, tc.configured, got, tc.want)
			}
		})
	}
}

// TestDatastorePathTakesARelativeFlagFromTheWorkingDirectory verifies a
// relative --datastore-path names a file under the directory the command runs
// in.
//
// Why it matters: the datastore layer no longer resolves paths. A relative
// flag used to land next to the config file under its base name, whichever
// directory it named.
// Data choice: a config value is passed as well, to show the flag still wins.
func TestDatastorePathTakesARelativeFlagFromTheWorkingDirectory(t *testing.T) {
	t.Chdir(t.TempDir())
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd: %v", err)
	}

	got, err := datastorePath("site-a/canidb.json", "/srv/site-b/canidb.json", xdg.Paths{})

	if err != nil {
		t.Fatalf("datastorePath: %v", err)
	}
	if want := filepath.Join(cwd, "site-a", "canidb.json"); got != want {
		t.Errorf("datastorePath = %q, want %q", got, want)
	}
}
