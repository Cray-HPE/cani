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
package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeDatastoreConfig writes a small config that names datastore into dir,
// creating dir when needed, and returns the config's path.
func writeDatastoreConfig(t *testing.T, dir, datastore string) string {
	t.Helper()
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatalf("creating %s: %v", dir, err)
	}
	path := filepath.Join(dir, "cani.yml")
	body := "providers: {}\ndatastore: " + datastore + " # Path to the datastore file\ndebug: false\n"
	if err := os.WriteFile(path, []byte(body), 0600); err != nil {
		t.Fatalf("writing config: %v", err)
	}
	return path
}

// loadAndSave loads the config at path and saves it back, as every command
// does, and returns what was written.
func loadAndSave(t *testing.T, path string) string {
	t.Helper()
	if err := Load(path); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := Save(path); err != nil {
		t.Fatalf("Save: %v", err)
	}
	written, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading config: %v", err)
	}
	return string(written)
}

func TestLoadKeepsAnAbsoluteDatastore(t *testing.T) {
	orig := Cfg
	defer func() { Cfg = orig }()
	path := writeDatastoreConfig(t, t.TempDir(), "/srv/site-a/canidb.json")

	written := loadAndSave(t, path)

	if Cfg.Datastore != "/srv/site-a/canidb.json" {
		t.Errorf("Datastore = %q, want /srv/site-a/canidb.json", Cfg.Datastore)
	}
	if !strings.Contains(written, "datastore: /srv/site-a/canidb.json # Path to the datastore file") {
		t.Errorf("datastore line changed:\n%s", written)
	}
}

func TestLoadRejectsARelativeDatastore(t *testing.T) {
	orig := Cfg
	defer func() { Cfg = orig }()
	path := writeDatastoreConfig(t, t.TempDir(), "inventory/site-a.json")
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading config: %v", err)
	}

	err = Load(path)

	if err == nil {
		t.Fatal("Load accepted a relative datastore path")
	}
	for _, want := range []string{"absolute", "inventory/site-a.json", path} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not mention %q", err, want)
		}
	}
	after, readErr := os.ReadFile(path)
	if readErr != nil || string(after) != string(before) {
		t.Errorf("config changed although it was refused (read error: %v)", readErr)
	}
}

// earlierDatastoreValues are the two relative datastore values a config from a
// release up to 0.6 holds without the user having chosen a path: the one those
// releases wrote into every config, and the one the README showed. Those
// releases read both as canidb.json next to the config file.
var earlierDatastoreValues = []string{".cani/canidb.json", "~/.cani/canidb.json"}

func TestLoadRewritesAnEarlierDatastoreValueToTheFileBesideTheConfig(t *testing.T) {
	for _, value := range earlierDatastoreValues {
		t.Run(value, func(t *testing.T) {
			orig := Cfg
			defer func() { Cfg = orig }()
			dir := t.TempDir()
			path := writeDatastoreConfig(t, dir, value)
			beside := filepath.Join(dir, "canidb.json")
			if err := os.WriteFile(beside, []byte("{}"), 0600); err != nil {
				t.Fatalf("writing datastore: %v", err)
			}

			first := loadAndSave(t, path)
			second := loadAndSave(t, path)

			if Cfg.Datastore != beside {
				t.Errorf("Datastore = %q, want %q", Cfg.Datastore, beside)
			}
			if !strings.Contains(first, "datastore: "+beside+" # Path to the datastore file") {
				t.Errorf("config does not name %s:\n%s", beside, first)
			}
			if second != first {
				t.Errorf("second load rewrote the config again:\n%s", second)
			}
		})
	}
}

func TestLoadDropsAnEarlierDatastoreValueWhenNoFileIsBesideTheConfig(t *testing.T) {
	for _, value := range earlierDatastoreValues {
		t.Run(value, func(t *testing.T) {
			orig := Cfg
			defer func() { Cfg = orig }()
			path := writeDatastoreConfig(t, t.TempDir(), value)

			written := loadAndSave(t, path)

			if Cfg.Datastore != "" {
				t.Errorf("Datastore = %q, want it empty so the default applies", Cfg.Datastore)
			}
			if strings.Contains(written, "datastore") {
				t.Errorf("config still names a datastore:\n%s", written)
			}
		})
	}
}

func TestLoadDoesNotExpandATilde(t *testing.T) {
	orig := Cfg
	defer func() { Cfg = orig }()
	path := writeDatastoreConfig(t, t.TempDir(), "~/inventories/site-a.json")

	err := Load(path)

	if err == nil {
		t.Fatal("Load accepted a datastore path under ~/")
	}
	if !strings.Contains(err.Error(), "absolute") || !strings.Contains(err.Error(), "~/inventories/site-a.json") {
		t.Errorf("error %q does not say the path must be absolute", err)
	}
}

func TestDatastoreNamedInReadsEveryConfigFormat(t *testing.T) {
	dir := t.TempDir()
	cases := []struct {
		name string
		path string
		want string
	}{
		{"current format, full path", writeDatastoreConfig(t, filepath.Join(dir, "a"), "/srv/site-a/canidb.json"), "/srv/site-a/canidb.json"},
		{"current format, the path earlier releases wrote", writeDatastoreConfig(t, filepath.Join(dir, "b"), ".cani/canidb.json"), ".cani/canidb.json"},
		{"0.3.x format", filepath.Join(fixtureDir, "cani_0.3.x.yml"), "/tmp/.cani/canidb.json"},
		{"0.4.x format names none", filepath.Join(fixtureDir, "cani_0.4.x.yml"), ""},
		{"no such file", filepath.Join(dir, "missing.yml"), ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := DatastoreNamedIn(tc.path); got != tc.want {
				t.Errorf("DatastoreNamedIn = %q, want %q", got, tc.want)
			}
		})
	}
}
