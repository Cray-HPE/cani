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
	"strings"
	"testing"
)

// fakeEnv returns a getenv that reads from vars, so a test never depends on
// the environment it runs in.
func fakeEnv(vars map[string]string) func(string) string {
	return func(name string) string { return vars[name] }
}

// TestResolveFollowsPrecedence verifies each directory comes from the first
// source that names it: its own CANI_*_HOME, then CANI_HOME, then the XDG base
// directory, then the default under the home directory.
//
// Why it matters: the directories decide which config and inventory a command
// reads, so two runs in one environment must agree, and an override must win
// over everything below it.
// Data choice: every case sets a home directory unless it tests its absence,
// so a wrong precedence shows up as a path under /home/ada.
func TestResolveFollowsPrecedence(t *testing.T) {
	cases := []struct {
		name string
		env  map[string]string
		want Paths
	}{
		{
			name: "home directory only",
			env:  map[string]string{"HOME": "/home/ada"},
			want: Paths{Config: "/home/ada/.config/cani", Data: "/home/ada/.local/share/cani"},
		},
		{
			name: "XDG base directories get the application name appended",
			env:  map[string]string{"HOME": "/home/ada", "XDG_CONFIG_HOME": "/etc/ada", "XDG_DATA_HOME": "/srv/ada"},
			want: Paths{Config: "/etc/ada/cani", Data: "/srv/ada/cani"},
		},
		{
			name: "one XDG variable leaves the other directory at its default",
			env:  map[string]string{"HOME": "/home/ada", "XDG_DATA_HOME": "/srv/ada"},
			want: Paths{Config: "/home/ada/.config/cani", Data: "/srv/ada/cani"},
		},
		{
			name: "relative XDG values are ignored",
			env:  map[string]string{"HOME": "/home/ada", "XDG_CONFIG_HOME": "rel", "XDG_DATA_HOME": "./data"},
			want: Paths{Config: "/home/ada/.config/cani", Data: "/home/ada/.local/share/cani"},
		},
		{
			name: "XDG variables are enough without a home directory",
			env:  map[string]string{"XDG_CONFIG_HOME": "/run/cfg", "XDG_DATA_HOME": "/var/lib"},
			want: Paths{Config: "/run/cfg/cani", Data: "/var/lib/cani"},
		},
		{
			name: "CANI_HOME holds everything and is used as given",
			env:  map[string]string{"HOME": "/home/ada", "XDG_CONFIG_HOME": "/etc/ada", "CANI_HOME": "/srv/cani"},
			want: Paths{Config: "/srv/cani", Data: "/srv/cani"},
		},
		{
			name: "CANI_DATA_HOME outranks CANI_HOME",
			env:  map[string]string{"CANI_HOME": "/srv/cani", "CANI_DATA_HOME": "/scratch/inventory"},
			want: Paths{Config: "/srv/cani", Data: "/scratch/inventory"},
		},
		{
			name: "CANI_CONFIG_HOME outranks CANI_HOME",
			env:  map[string]string{"CANI_HOME": "/srv/cani", "CANI_CONFIG_HOME": "/etc/cani"},
			want: Paths{Config: "/etc/cani", Data: "/srv/cani"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Resolve(fakeEnv(tc.env))

			if err != nil {
				t.Fatalf("Resolve: %v", err)
			}
			if got != tc.want {
				t.Errorf("Resolve = %+v, want %+v", got, tc.want)
			}
		})
	}
}

// TestResolveFailsWhenNothingNamesADirectory verifies Resolve returns an error
// that names the variables to set, instead of a path relative to the working
// directory.
//
// Why it matters: a container or systemd unit often has no HOME. Falling back
// to ./.cani scattered a config and an inventory into whatever directory the
// command happened to run in.
// Data choice: a relative HOME is as unusable as a missing one.
func TestResolveFailsWhenNothingNamesADirectory(t *testing.T) {
	for _, env := range []map[string]string{
		{},
		{"HOME": "home/ada"},
		{"XDG_CONFIG_HOME": "/run/cfg"},
	} {
		got, err := Resolve(fakeEnv(env))

		if err == nil {
			t.Fatalf("Resolve(%v) = %+v, want an error", env, got)
		}
		for _, name := range []string{"CANI_HOME", "HOME"} {
			if !strings.Contains(err.Error(), name) {
				t.Errorf("Resolve(%v) error %q does not name %s", env, err, name)
			}
		}
	}
}

// TestResolveRejectsRelativeCaniValue verifies a relative CANI_* value is an
// error that names the variable, unlike a relative XDG value, which the
// specification says to ignore.
//
// Why it matters: a CANI_* variable is an explicit instruction. Ignoring a
// mistyped one would send the command to the default directories and a
// different inventory.
func TestResolveRejectsRelativeCaniValue(t *testing.T) {
	for _, name := range []string{"CANI_HOME", "CANI_CONFIG_HOME", "CANI_DATA_HOME"} {
		env := map[string]string{"HOME": "/home/ada", name: "work/cani"}

		got, err := Resolve(fakeEnv(env))

		if err == nil {
			t.Fatalf("Resolve with relative %s = %+v, want an error", name, got)
		}
		if !strings.Contains(err.Error(), name) || !strings.Contains(err.Error(), "work/cani") {
			t.Errorf("error %q does not name %s and its value", err, name)
		}
	}
}

// TestPathsNameTheFilesInEachDirectory verifies the config file sits in the
// config directory and the datastore and type repositories in the data
// directory.
func TestPathsNameTheFilesInEachDirectory(t *testing.T) {
	paths := Paths{Config: "/home/ada/.config/cani", Data: "/home/ada/.local/share/cani"}

	if got, want := paths.ConfigFile(), "/home/ada/.config/cani/cani.yml"; got != want {
		t.Errorf("ConfigFile = %q, want %q", got, want)
	}
	if got, want := paths.Datastore(), "/home/ada/.local/share/cani/canidb.json"; got != want {
		t.Errorf("Datastore = %q, want %q", got, want)
	}
	if got, want := paths.TypesDir(), "/home/ada/.local/share/cani/types-cache"; got != want {
		t.Errorf("TypesDir = %q, want %q", got, want)
	}
}
