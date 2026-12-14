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
	"path/filepath"

	"github.com/Cray-HPE/cani/internal/config"
	"github.com/Cray-HPE/cani/internal/core"
	"github.com/Cray-HPE/cani/internal/xdg"
)

// defaultConfigHint is how --help names the default config file. The real path
// depends on the environment and is resolved when a command runs, so neither
// the help text nor the generated docs carry one machine's path.
const defaultConfigHint = "$XDG_CONFIG_HOME/" + core.App + "/" + core.CfgFile

// configFile returns the config file a run uses: the --config flag when given,
// else the default in the config directory. Before it settles on the default
// it makes sure a config from an earlier release is not about to be left
// behind.
func configFile(flagValue string, paths xdg.Paths, getenv func(string) string) (string, error) {
	if flagValue != "" {
		return flagValue, nil
	}
	if err := xdg.CheckLegacy(paths, getenv, config.DatastoreNamedIn); err != nil {
		return "", err
	}
	return paths.ConfigFile(), nil
}

// datastorePath returns the datastore a run uses: the --datastore-path flag
// when given, else the path the config file names, else the default in the
// data directory. The result is absolute and is kept in memory only. Writing
// the default to the config file would pin one machine's home directory into
// it.
//
// A relative flag value is taken from the working directory, as for any path
// given on a command line. The config file's value is already absolute.
func datastorePath(flagValue, configured string, paths xdg.Paths) (string, error) {
	if flagValue != "" {
		return filepath.Abs(flagValue)
	}
	if configured != "" {
		return configured, nil
	}
	return paths.Datastore(), nil
}
