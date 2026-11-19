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

// Package xdg resolves the directories cani keeps its files in. It follows the
// XDG Base Directory Specification for the config and data directories and
// lets CANI_* variables override either or both.
//
// Resolution reads the environment and nothing else. The result never depends
// on which directories already exist, so one environment always gives one
// layout.
package xdg

import (
	"fmt"
	"path/filepath"

	"github.com/Cray-HPE/cani/internal/core"
)

// Environment variables Resolve reads.
const (
	envCaniHome   = "CANI_HOME"        // one directory for everything
	envConfigHome = "CANI_CONFIG_HOME" // the config directory itself
	envDataHome   = "CANI_DATA_HOME"   // the data directory itself
	envXDGConfig  = "XDG_CONFIG_HOME"
	envXDGData    = "XDG_DATA_HOME"
	envUserHome   = "HOME"
)

// typesDirName is the directory, under the data directory, that holds cloned
// type repositories. It keeps the name earlier releases used, so a directory
// chosen with CANI_HOME finds the clones it already has.
const typesDirName = "types-cache"

// Paths are the directories resolved for one run.
type Paths struct {
	// Config holds the config file.
	Config string
	// Data holds the datastore and the cloned type repositories.
	Data string
}

// ConfigFile returns the config file used when --config does not name one.
func (p Paths) ConfigFile() string {
	return filepath.Join(p.Config, core.CfgFile)
}

// Datastore returns the datastore used when neither --datastore-path nor the
// config file names one.
func (p Paths) Datastore() string {
	return filepath.Join(p.Data, core.DsFile)
}

// TypesDir returns the directory type repositories are cloned into.
func (p Paths) TypesDir() string {
	return filepath.Join(p.Data, typesDirName)
}

// location says how one directory is chosen.
type location struct {
	name     string // what the directory holds, for error messages
	override string // CANI_* variable that names the directory itself
	xdg      string // XDG variable that names the base directory
	fallback string // base directory under the home directory
}

var (
	configLocation = location{"config", envConfigHome, envXDGConfig, ".config"}
	dataLocation   = location{"data", envDataHome, envXDGData, filepath.Join(".local", "share")}
)

// Resolve returns the directories the environment selects. getenv is
// os.Getenv outside tests.
//
// Each directory is the first of: its own CANI_*_HOME variable, CANI_HOME, the
// XDG base directory with the application name appended, and the XDG default
// under the home directory. A CANI_* value names the directory itself and must
// be absolute. A relative XDG value is ignored, as the specification requires.
// When nothing names a directory Resolve returns an error rather than a path
// relative to the working directory.
func Resolve(getenv func(string) string) (Paths, error) {
	config, err := configLocation.resolve(getenv)
	if err != nil {
		return Paths{}, err
	}
	data, err := dataLocation.resolve(getenv)
	if err != nil {
		return Paths{}, err
	}
	return Paths{Config: config, Data: data}, nil
}

// resolve applies the precedence Resolve documents to one directory.
func (l location) resolve(getenv func(string) string) (string, error) {
	for _, name := range []string{l.override, envCaniHome} {
		dir := getenv(name)
		if dir == "" {
			continue
		}
		if !filepath.IsAbs(dir) {
			return "", fmt.Errorf("%s must be an absolute path, got %q", name, dir)
		}
		return filepath.Clean(dir), nil
	}
	if base := getenv(l.xdg); filepath.IsAbs(base) {
		return filepath.Join(base, core.App), nil
	}
	if home := getenv(envUserHome); filepath.IsAbs(home) {
		return filepath.Join(home, l.fallback, core.App), nil
	}
	return "", fmt.Errorf("cannot tell where the %s directory is: set %s, %s, %s or %s",
		l.name, l.override, envCaniHome, l.xdg, envUserHome)
}
