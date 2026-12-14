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
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/Cray-HPE/cani/internal/core"
	"gopkg.in/yaml.v3"
)

// datastoreKey is the top-level config key that names the datastore file.
const datastoreKey = "datastore"

// legacyDatastore is the value releases up to 0.6 wrote into every config file
// they created. It was relative and meant the datastore next to the config
// file.
const legacyDatastore = core.CfgDir + "/" + core.DsFile

// documentedDatastore is the value the README showed for those releases. They
// did not expand the ~. Like any relative path, it meant the datastore next to
// the config file.
const documentedDatastore = "~/" + legacyDatastore

// settleDatastore checks the datastore path a config names. The key is
// optional. A path that is present must be absolute, so that it names the same
// file from any working directory.
//
// Two relative values are still accepted: legacyDatastore, which cani wrote
// rather than the user, and documentedDatastore, which the README told the
// user to write. Either is replaced: by the absolute path of the datastore
// next to the config file when there is one, and by nothing when there is
// none, so that the default applies. The next Save writes the change.
func settleDatastore(configPath string) error {
	configured := Cfg.Datastore
	if configured == "" || filepath.IsAbs(configured) {
		return nil
	}
	if configured != legacyDatastore && configured != documentedDatastore {
		return fmt.Errorf("datastore in %s must be an absolute path, got %q", configPath, configured)
	}

	beside, err := filepath.Abs(filepath.Join(filepath.Dir(configPath), core.DsFile))
	if err != nil {
		return fmt.Errorf("resolving the datastore next to %s: %w", configPath, err)
	}
	if isFile(beside) {
		log.Printf("Rewrote the datastore path %q in %s as %s", configured, configPath, beside)
	} else {
		beside = ""
		log.Printf("Removed the datastore path %q from %s: no datastore is next to that file, so the default location applies", configured, configPath)
	}
	replaceDatastoreKey(beside)
	Cfg.Datastore = beside
	return nil
}

// DatastoreNamedIn returns the datastore path the config file at path names,
// or "" when it names none or cannot be read. It reads the current format and
// the legacy ones, and changes nothing. It is for telling a user what a config
// they have not moved yet points at.
func DatastoreNamedIn(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	doc := &yaml.Node{}
	if err := yaml.Unmarshal(data, doc); err != nil {
		return ""
	}
	if isLegacyFormat(doc) {
		if doc, err = migrateConfig(doc); err != nil {
			return ""
		}
	}
	if len(doc.Content) == 0 {
		return ""
	}
	node, _ := findNodeByKey(doc.Content[0], datastoreKey)
	if node == nil {
		return ""
	}
	return node.Value
}

// replaceDatastoreKey sets the datastore key in the node tree to path, or
// removes the key when path is empty.
func replaceDatastoreKey(path string) {
	if Cfg.RootNode == nil || len(Cfg.RootNode.Content) == 0 {
		return
	}
	mapping := Cfg.RootNode.Content[0]
	if path == "" {
		removeKey(mapping, datastoreKey)
		return
	}
	if node, _ := findNodeByKey(mapping, datastoreKey); node != nil {
		node.Value = path
	}
}

// isFile reports whether path is an existing regular file.
func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}
