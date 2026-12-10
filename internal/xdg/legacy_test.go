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

package xdg

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// legacyHome builds a home directory holding the named files under ~/.cani, as
// an earlier release would have left them. It returns the home directory, a
// getenv that sees only that home, and the directories it resolves to.
func legacyHome(t *testing.T, files ...string) (string, func(string) string, Paths) {
	t.Helper()
	home := t.TempDir()
	for _, name := range files {
		touch(t, filepath.Join(home, ".cani", name))
	}
	getenv := fakeEnv(map[string]string{"HOME": home})
	paths, err := Resolve(getenv)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	return home, getenv, paths
}

// namesNoDatastore stands for an old config with no datastore path of its own,
// or with the relative one earlier releases wrote.
func namesNoDatastore(string) string { return "" }

// touch creates path and the directories above it.
func touch(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatalf("creating %s: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte("{}"), 0600); err != nil {
		t.Fatalf("writing %s: %v", path, err)
	}
}

func TestCheckLegacyStopsWhenOnlyTheOldConfigExists(t *testing.T) {
	home, getenv, paths := legacyHome(t, "cani.yml", "canidb.json", "types-cache/library/.git/HEAD")

	err := CheckLegacy(paths, getenv, namesNoDatastore)

	if err == nil {
		t.Fatal("CheckLegacy passed although only the old config exists")
	}
	for _, want := range []string{
		"mkdir -p '" + home + "/.config/cani' '" + home + "/.local/share/cani'",
		"mv '" + home + "/.cani/cani.yml' '" + home + "/.config/cani/cani.yml'",
		"mv '" + home + "/.cani/canidb.json' '" + home + "/.local/share/cani/canidb.json'",
		"mv '" + home + "/.cani/types-cache' '" + home + "/.local/share/cani/types-cache'",
		"CANI_HOME='" + home + "/.cani'",
		"--config",
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error does not contain %q:\n%s", want, err)
		}
	}
	if exists(paths.Config) || exists(paths.Data) {
		t.Error("CheckLegacy created a directory")
	}
}

func TestCheckLegacyPrintsNoCommandThatWouldOverwrite(t *testing.T) {
	home, getenv, paths := legacyHome(t, "cani.yml", "canidb.json")
	touch(t, paths.Datastore())

	err := CheckLegacy(paths, getenv, namesNoDatastore)

	if err == nil {
		t.Fatal("CheckLegacy passed although only the old config exists")
	}
	msg := err.Error()
	if !strings.Contains(msg, "mv '"+home+"/.cani/cani.yml'") {
		t.Errorf("error has no command for the config:\n%s", msg)
	}
	if strings.Contains(msg, "mv '"+home+"/.cani/canidb.json'") || !strings.Contains(msg, paths.Datastore()+" already exists") {
		t.Errorf("error should name the existing datastore instead of moving over it:\n%s", msg)
	}
	if strings.Contains(msg, "types-cache") {
		t.Errorf("error mentions type repositories that are not there:\n%s", msg)
	}
}

func TestCheckLegacyLeavesADatastoreTheConfigNamesInFull(t *testing.T) {
	home, getenv, paths := legacyHome(t, "cani.yml", "canidb.json", "types-cache/library/.git/HEAD")
	named := filepath.Join(home, ".cani", "canidb.json")
	var asked string
	reader := func(configFile string) string {
		asked = configFile
		return named
	}

	err := CheckLegacy(paths, getenv, reader)

	if err == nil {
		t.Fatal("CheckLegacy passed although only the old config exists")
	}
	msg := err.Error()
	if want := filepath.Join(home, ".cani", "cani.yml"); asked != want {
		t.Errorf("read the datastore from %q, want %q", asked, want)
	}
	if strings.Contains(msg, "mv '"+named+"'") {
		t.Errorf("error moves a datastore the config names in full:\n%s", msg)
	}
	for _, want := range []string{
		"the datastore stays at " + named,
		"mv '" + home + "/.cani/cani.yml'",
		"mv '" + home + "/.cani/types-cache'",
	} {
		if !strings.Contains(msg, want) {
			t.Errorf("error does not contain %q:\n%s", want, msg)
		}
	}
}

func TestCheckLegacyPassesWhenNothingWouldBeLeftBehind(t *testing.T) {
	t.Run("no config in ~/.cani", func(t *testing.T) {
		_, getenv, paths := legacyHome(t, "canidb.json")

		if err := CheckLegacy(paths, getenv, namesNoDatastore); err != nil {
			t.Errorf("CheckLegacy: %v", err)
		}
	})
	t.Run("a config already exists at the new location", func(t *testing.T) {
		_, getenv, paths := legacyHome(t, "cani.yml")
		touch(t, paths.ConfigFile())

		if err := CheckLegacy(paths, getenv, namesNoDatastore); err != nil {
			t.Errorf("CheckLegacy: %v", err)
		}
	})
	for _, name := range []string{"CANI_HOME", "CANI_CONFIG_HOME"} {
		t.Run(name+" chose the config directory", func(t *testing.T) {
			home, _, _ := legacyHome(t, "cani.yml")
			getenv := fakeEnv(map[string]string{"HOME": home, name: filepath.Join(home, "site-a")})
			paths, err := Resolve(getenv)
			if err != nil {
				t.Fatalf("Resolve: %v", err)
			}

			if err := CheckLegacy(paths, getenv, namesNoDatastore); err != nil {
				t.Errorf("CheckLegacy: %v", err)
			}
		})
	}
}
