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
package nautobot

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Cray-HPE/cani/internal/config"
)

// -----------------------------------------------------------------------------
// These tests exercise the config-file load path (loadOptionsFromConfig and its
// helpers), which reads from the global config.Cfg singleton rather than Viper.
// -----------------------------------------------------------------------------

// setProviderConfig installs a Nautobot provider config block into the global
// config singleton for the duration of a test, restoring the previous value
// afterward so tests stay independent and order-insensitive.
func setProviderConfig(t *testing.T, block map[string]any) {
	t.Helper()
	prev := config.Cfg
	config.Cfg = &config.Config{
		Providers: map[string]map[string]any{providerSlug: block},
	}
	t.Cleanup(func() { config.Cfg = prev })
}

func TestLoadOptionsFromConfig_PopulatesURLTokenAndDefaults(t *testing.T) {
	setProviderConfig(t, map[string]any{
		"url":              "http://nb.example/api",
		"token":            "abc123",
		"default_location": "Site-A",
		"default_role":     "compute",
		"default_status":   "Active",
		"export": map[string]any{
			"merge":   true,
			"dry_run": true,
		},
	})

	p := New()
	if err := p.loadOptionsFromConfig(); err != nil {
		t.Fatalf("loadOptionsFromConfig() error = %v", err)
	}

	if p.Options.URL != "http://nb.example/api" {
		t.Errorf("URL = %q, want %q", p.Options.URL, "http://nb.example/api")
	}
	if p.Options.Token != "abc123" {
		t.Errorf("Token = %q, want %q", p.Options.Token, "abc123")
	}
	if p.Options.DefaultLocation != "Site-A" {
		t.Errorf("DefaultLocation = %q, want %q", p.Options.DefaultLocation, "Site-A")
	}
	if p.Options.DefaultRole != "compute" {
		t.Errorf("DefaultRole = %q, want %q", p.Options.DefaultRole, "compute")
	}
	if p.Options.DefaultStatus != "Active" {
		t.Errorf("DefaultStatus = %q, want %q", p.Options.DefaultStatus, "Active")
	}
	if !p.Options.Export.Merge {
		t.Error("Export.Merge = false, want true")
	}
	if !p.Options.Export.DryRun {
		t.Error("Export.DryRun = false, want true")
	}
}

func TestLoadOptionsFromConfig_InitializesNilSubStructs(t *testing.T) {
	setProviderConfig(t, map[string]any{})

	p := New()
	p.Options.Import = nil
	p.Options.Export = nil

	if err := p.loadOptionsFromConfig(); err != nil {
		t.Fatalf("loadOptionsFromConfig() error = %v", err)
	}
	if p.Options.Import == nil {
		t.Error("Import sub-struct should be initialized")
	}
	if p.Options.Export == nil {
		t.Error("Export sub-struct should be initialized")
	}
}

func TestLoadOptionsFromConfig_IgnoresNonStringURLAndToken(t *testing.T) {
	setProviderConfig(t, map[string]any{
		"url":   42,
		"token": true,
	})

	p := New()
	if err := p.loadOptionsFromConfig(); err != nil {
		t.Fatalf("loadOptionsFromConfig() error = %v", err)
	}

	// The default URL from New() should be retained when the config value is
	// not a string.
	if p.Options.URL != "http://localhost:8081/api" {
		t.Errorf("URL = %q, want the default to be retained", p.Options.URL)
	}
	if p.Options.Token != "" {
		t.Errorf("Token = %q, want it to remain empty", p.Options.Token)
	}
}

func TestDefaultFromConfig_PrefersTopLevelOverLegacyImport(t *testing.T) {
	setProviderConfig(t, map[string]any{
		"default_role": "top-role",
		"import": map[string]any{
			"default_role": "legacy-role",
		},
	})

	p := New()
	got, ok := p.defaultFromConfig("default_role")
	if !ok {
		t.Fatal("expected default_role to be found")
	}
	if got != "top-role" {
		t.Errorf("default_role = %q, want %q (top-level wins)", got, "top-role")
	}
}

func TestDefaultFromConfig_FallsBackToLegacyImportSection(t *testing.T) {
	setProviderConfig(t, map[string]any{
		"import": map[string]any{
			"default_location": "legacy-loc",
		},
	})

	p := New()
	got, ok := p.defaultFromConfig("default_location")
	if !ok {
		t.Fatal("expected default_location to be found via the legacy import section")
	}
	if got != "legacy-loc" {
		t.Errorf("default_location = %q, want %q", got, "legacy-loc")
	}
}

func TestDefaultFromConfig_ReturnsFalseWhenAbsent(t *testing.T) {
	setProviderConfig(t, map[string]any{})

	p := New()
	if _, ok := p.defaultFromConfig("default_status"); ok {
		t.Error("expected ok=false when the key is absent in both sections")
	}
}

func TestExportBoolFromConfig_ReadsBoolUnderExportSection(t *testing.T) {
	setProviderConfig(t, map[string]any{
		"export": map[string]any{"merge": true},
	})

	p := New()
	got, ok := p.exportBoolFromConfig("merge")
	if !ok || !got {
		t.Errorf("exportBoolFromConfig(merge) = (%v, %v), want (true, true)", got, ok)
	}
}

func TestExportBoolFromConfig_ReturnsFalseForMissingKey(t *testing.T) {
	setProviderConfig(t, map[string]any{
		"export": map[string]any{},
	})

	p := New()
	if _, ok := p.exportBoolFromConfig("dry_run"); ok {
		t.Error("expected ok=false for a key missing from the export section")
	}
}

func TestExportBoolFromConfig_ReturnsFalseForNonBoolValue(t *testing.T) {
	setProviderConfig(t, map[string]any{
		"export": map[string]any{"merge": "not-a-bool"},
	})

	p := New()
	if _, ok := p.exportBoolFromConfig("merge"); ok {
		t.Error("expected ok=false when the value is not a bool")
	}
}

func TestLoadExportOptsFromConfig_AppliesAllFlags(t *testing.T) {
	setProviderConfig(t, map[string]any{
		"export": map[string]any{
			"create_device_types":   true,
			"create_location_types": true,
			"create_module_types":   true,
			"create_locations":      true,
			"create_statuses":       true,
			"create_roles":          true,
			"merge":                 true,
			"dry_run":               true,
		},
	})

	p := New()
	p.loadExportOptsFromConfig()

	e := p.Options.Export
	if !e.CreateDeviceTypes || !e.CreateLocationTypes || !e.CreateModuleTypes ||
		!e.CreateLocations || !e.CreateStatuses || !e.CreateRoles ||
		!e.Merge || !e.DryRun {
		t.Errorf("expected all export flags true, got %+v", e)
	}
}

func TestLoadDefaultsFromConfig_LeavesOptionsUnchangedWhenAbsent(t *testing.T) {
	setProviderConfig(t, map[string]any{})

	p := New()
	p.Options.DefaultLocation = "preset"
	p.loadDefaultsFromConfig()

	if p.Options.DefaultLocation != "preset" {
		t.Errorf("DefaultLocation = %q, want it unchanged when config is empty", p.Options.DefaultLocation)
	}
}

// TestPlatformDefaults_ConfigMapReplacesTheBuiltInOne verifies the export's
// manufacturer platform map is the built-in one until the config file sets
// default_platforms, whose map then replaces it whole: {} turns the fallback
// off, and a platform that is not text is refused by key.
//
// Why it matters: an operator who lists their own vendors must not keep the
// built-in guesses for the rest, and a typo must stop the export before it
// writes anything.
// Inputs: a config without the key; {Arista: EOS}; {}; {NVIDIA: 7}.
// Outputs: the six built-in entries with NVIDIA on Cumulus Linux; Arista
// alone; no entries; an error naming default_platforms.NVIDIA.
// Data choice: NVIDIA is a built-in key, so its absence proves replacement.
func TestPlatformDefaults_ConfigMapReplacesTheBuiltInOne(t *testing.T) {
	setProviderConfig(t, map[string]any{})
	builtin, err := New().platformDefaults()
	if err != nil || len(builtin) != 6 || builtin["nvidia"] != "Cumulus Linux" {
		t.Errorf("built-in defaults = %v, %v; want six entries with nvidia on Cumulus Linux", builtin, err)
	}

	setProviderConfig(t, map[string]any{keyDefaultPlatforms: map[string]any{"Arista": "EOS"}})
	replaced, err := New().platformDefaults()
	if err != nil || len(replaced) != 1 || replaced["arista"] != "EOS" {
		t.Errorf("configured defaults = %v, %v; want arista on EOS alone", replaced, err)
	}

	setProviderConfig(t, map[string]any{keyDefaultPlatforms: map[string]any{}})
	if off, err := New().platformDefaults(); err != nil || len(off) != 0 {
		t.Errorf("defaults for {} = %v, %v; want none", off, err)
	}

	setProviderConfig(t, map[string]any{keyDefaultPlatforms: map[string]any{"NVIDIA": 7}})
	if _, err := New().platformDefaults(); err == nil || !strings.Contains(err.Error(), "default_platforms.NVIDIA") {
		t.Errorf("defaults for a numeric platform: error = %v, want one naming default_platforms.NVIDIA", err)
	}
}

// TestPlatformDefaults_ConfigSaveKeepsTheFilesMap verifies that saving the
// config file, as every cani command does at startup, keeps the
// default_platforms map the file holds and writes the built-in map only into
// a file without one.
//
// Why it matters: the file's map replaces the built-in one, so a save that
// merged the built-in entries back in would undo an operator's deletion and
// turn {} back on.
// Inputs: config files holding default_platforms: {}, holding only NVIDIA,
// and without the key, each loaded, saved and loaded again.
// Outputs: no entries, NVIDIA alone, and the six built-in entries.
// Data choice: NVIDIA is a built-in key, so a trimmed map that keeps only it
// shows the other built-in keys were not merged back.
func TestPlatformDefaults_ConfigSaveKeepsTheFilesMap(t *testing.T) {
	cases := []struct {
		name string
		file string
		want int
	}{
		{"off", "providers:\n  nautobot:\n    default_platforms: {}\n", 0},
		{"trimmed", "providers:\n  nautobot:\n    default_platforms:\n      NVIDIA: Cumulus Linux\n", 1},
		{"absent", "providers:\n  nautobot: {}\n", 6},
	}
	prev := config.Cfg
	t.Cleanup(func() { config.Cfg = prev })
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange.
			path := filepath.Join(t.TempDir(), "cani.yml")
			if err := os.WriteFile(path, []byte(tc.file), 0o600); err != nil {
				t.Fatalf("write config: %v", err)
			}

			// Act.
			for _, step := range []func(string) error{config.Load, config.Save, config.Load} {
				if err := step(path); err != nil {
					t.Fatalf("load or save %s: %v", path, err)
				}
			}
			got, err := New().platformDefaults()

			// Assert.
			if err != nil || len(got) != tc.want {
				t.Errorf("defaults after a save = %v, %v; want %d entries", got, err, tc.want)
			}
		})
	}
}
