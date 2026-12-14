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
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Cray-HPE/cani/internal/core"
)

// LegacyDir returns the one directory releases up to 0.6 kept every file in,
// or "" when the home directory is unknown.
func LegacyDir(getenv func(string) string) string {
	home := getenv(envUserHome)
	if !filepath.IsAbs(home) {
		return ""
	}
	return filepath.Join(home, core.CfgDir)
}

// CheckLegacy returns an error when a run would start from a new, empty config
// although an earlier release left one in LegacyDir. The error says where each
// of the old files belongs now. The old config is read, through
// datastoreNamedIn, to see which datastore it names. Nothing in the legacy
// directory is changed.
//
// The check is for the default config location only. CANI_CONFIG_HOME and
// CANI_HOME are explicit choices of a config directory, as --config is of a
// config file, so none of them is second-guessed; the caller skips the check
// for --config. Once a config exists at the new location the legacy directory
// is ignored.
func CheckLegacy(paths Paths, getenv func(string) string, datastoreNamedIn func(configFile string) string) error {
	if getenv(envConfigHome) != "" || getenv(envCaniHome) != "" {
		return nil
	}
	legacy := LegacyDir(getenv)
	oldConfig := filepath.Join(legacy, core.CfgFile)
	if legacy == "" || !exists(oldConfig) || exists(paths.ConfigFile()) {
		return nil
	}
	return errors.New(legacyMessage(legacy, paths, datastoreNamedIn(oldConfig)))
}

// legacyMessage tells the user where the files in legacy belong now. It prints
// a command only for a file that exists and has nothing in its new place, so
// no printed command can overwrite anything.
//
// named is the datastore the old config names. When that is a full path the
// datastore has to stay where it is: the config goes on naming that path after
// it has moved, so moving the file would leave the config pointing at nothing.
func legacyMessage(legacy string, paths Paths, named string) string {
	oldConfig := filepath.Join(legacy, core.CfgFile)

	var b strings.Builder
	fmt.Fprintf(&b, "found a config from an earlier release at %s and none at %s\n\n", oldConfig, paths.ConfigFile())
	b.WriteString("cani now keeps its config and its data in separate directories. To move your files:\n\n")
	fmt.Fprintf(&b, "  mkdir -p %s %s\n", shellQuote(paths.Config), shellQuote(paths.Data))
	b.WriteString(moveLine(oldConfig, paths.ConfigFile()))
	if filepath.IsAbs(named) {
		fmt.Fprintf(&b, "  # the datastore stays at %s, where the config says it is\n", named)
	} else {
		b.WriteString(moveLine(filepath.Join(legacy, core.DsFile), paths.Datastore()))
	}
	b.WriteString(moveLine(filepath.Join(legacy, typesDirName), paths.TypesDir()))
	fmt.Fprintf(&b, "\nTo keep everything in one directory instead, set %s=%s.\n", envCaniHome, shellQuote(legacy))
	b.WriteString("To use another config file, name it with --config.")
	return b.String()
}

// moveLine returns the command that moves from to to. It returns a note
// instead when something is already at to, and nothing when from does not
// exist.
func moveLine(from, to string) string {
	switch {
	case !exists(from):
		return ""
	case exists(to):
		return fmt.Sprintf("  # %s already exists; compare it with %s\n", to, from)
	default:
		return fmt.Sprintf("  mv %s %s\n", shellQuote(from), shellQuote(to))
	}
}

// shellQuote quotes s for a POSIX shell, so a printed command can be pasted as
// it is even when a path holds a space.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// exists reports whether path names an existing file or directory.
func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
