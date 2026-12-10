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

// Package conformance hosts cross-provider conformance tests. It blank-imports
// every real provider so that provider.GetProviders() is fully populated, then
// asserts each registered provider satisfies the required Provider contract and
// reports the optional-interface capability matrix documented in
// internal/provider/CAPABILITIES.md.
package conformance

import (
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/Cray-HPE/cani/internal/cli"
	"github.com/Cray-HPE/cani/internal/provider"
	"github.com/Cray-HPE/cani/pkg/devicetypes"
	"github.com/google/uuid"

	_ "github.com/Cray-HPE/cani/pkg/provider/csm"
	_ "github.com/Cray-HPE/cani/pkg/provider/example"
	_ "github.com/Cray-HPE/cani/pkg/provider/hpcm"
	_ "github.com/Cray-HPE/cani/pkg/provider/nautobot"
	_ "github.com/Cray-HPE/cani/pkg/provider/ochami"
	_ "github.com/Cray-HPE/cani/pkg/provider/redfish"
)

// expectedProviders lists every provider blank-imported by this package. The
// suite asserts each one self-registers via its init() so that a forgotten
// blank import (as already happened in tools/gendocs/main.go, which omits
// hpcm) is caught instead of silently dropping a provider from dispatch.
var expectedProviders = []string{
	"csm", "example", "hpcm", "nautobot", "ochami", "redfish",
}

// capabilityOrder is the stable column order for the optional-interface
// capability matrix; it mirrors the table in internal/provider/CAPABILITIES.md.
var capabilityOrder = []string{
	"Importer", "Exporter", "HasOptions", "Configurer",
	"HasImportOptions", "HasExportOptions", "DeviceStager", "RackStager",
	"RackPostAddHook", "DeviceUpdateFlagProvider",
	"StagedDeviceDescriber", "ExportDryRunner", "IdentityKeyProvider",
}

// optionalCapabilities reports which optional provider interfaces p implements,
// keyed by interface name. A new optional interface added to internal/provider
// should be added here and to capabilityOrder.
func optionalCapabilities(p provider.Provider) map[string]bool {
	caps := make(map[string]bool, len(capabilityOrder))
	_, caps["Importer"] = p.(provider.Importer)
	_, caps["Exporter"] = p.(provider.Exporter)
	_, caps["HasOptions"] = p.(provider.HasOptions)
	_, caps["Configurer"] = p.(provider.Configurer)
	_, caps["HasImportOptions"] = p.(provider.HasImportOptions)
	_, caps["HasExportOptions"] = p.(provider.HasExportOptions)
	_, caps["DeviceStager"] = p.(provider.DeviceStager)
	_, caps["RackStager"] = p.(provider.RackStager)
	_, caps["RackPostAddHook"] = p.(provider.RackPostAddHook)
	_, caps["DeviceUpdateFlagProvider"] = p.(provider.DeviceUpdateFlagProvider)
	_, caps["StagedDeviceDescriber"] = p.(provider.StagedDeviceDescriber)
	_, caps["ExportDryRunner"] = p.(provider.ExportDryRunner)
	_, caps["IdentityKeyProvider"] = p.(provider.IdentityKeyProvider)
	return caps
}

// sortedNames returns the registry's provider names in deterministic order.
func sortedNames(provs map[string]provider.Provider) []string {
	names := make([]string, 0, len(provs))
	for n := range provs {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

func TestProvidersSelfRegister(t *testing.T) {
	provs := provider.GetProviders()
	for _, name := range expectedProviders {
		p, ok := provs[name]
		if !ok {
			t.Errorf("provider %q did not self-register (missing blank import or init()?)", name)
			continue
		}
		if p == nil {
			t.Errorf("provider %q registered a nil instance", name)
			continue
		}
		if got := p.Slug(); got != name {
			t.Errorf("provider %q: Slug() = %q, want %q (registry key must equal Slug)", name, got, name)
		}
	}
}

func TestNewProviderCmdGraceful(t *testing.T) {
	provs := provider.GetProviders()
	baseNames := []string{"import", "export", "definitely-not-a-real-command"}

	for _, name := range sortedNames(provs) {
		p := provs[name]
		for _, bn := range baseNames {
			t.Run(name+"/"+bn, func(t *testing.T) {
				defer func() {
					if r := recover(); r != nil {
						t.Errorf("%s.NewProviderCmd(%q) panicked: %v", name, bn, r)
					}
				}()
				if _, err := p.NewProviderCmd(&cli.Command{Use: bn}); err != nil {
					t.Logf("%s.NewProviderCmd(%q) returned error (acceptable): %v", name, bn, err)
				}
			})
		}
	}
}

func TestCapabilityMatrix(t *testing.T) {
	provs := provider.GetProviders()
	names := sortedNames(provs)
	if len(names) < len(expectedProviders) {
		t.Fatalf("registry has %d providers, want at least %d", len(names), len(expectedProviders))
	}

	t.Log("Provider optional-interface capability matrix (x = implements):")
	header := "provider"
	for _, c := range capabilityOrder {
		header += " | " + c
	}
	t.Log(header)
	for _, name := range names {
		caps := optionalCapabilities(provs[name])
		row := name
		for _, c := range capabilityOrder {
			mark := " "
			if caps[c] {
				mark = "x"
			}
			row += " | " + mark
		}
		t.Log(row)
	}
}

func TestIdentityKeysAreDeclaredByTheProvidersThatRecordThem(t *testing.T) {
	want := map[string][]string{
		"csm":     {"xname"},
		"ochami":  {"xname"},
		"redfish": {"bmc_fqdn", "bmc_hostname"},
	}
	for name, p := range provider.GetProviders() {
		declarer, declares := p.(provider.IdentityKeyProvider)
		if !declares {
			if _, expected := want[name]; expected {
				t.Errorf("provider %q does not implement IdentityKeyProvider, want keys %v", name, want[name])
			}
			continue
		}
		if got := declarer.IdentityKeys(); !reflect.DeepEqual(got, want[name]) {
			t.Errorf("provider %q IdentityKeys() = %v, want %v", name, got, want[name])
		}
	}
	if got, union := provider.IdentityKeys(), []string{"bmc_fqdn", "bmc_hostname", "xname"}; !reflect.DeepEqual(got, union) {
		t.Errorf("provider.IdentityKeys() = %v, want %v", got, union)
	}
}

func TestRegisteredProvidersOwnTheirBuckets(t *testing.T) {
	inv := devicetypes.NewInventory()
	buckets := map[string]any{"acme": map[string]any{}}
	for _, name := range expectedProviders {
		buckets[name] = map[string]any{}
	}
	id := uuid.New()
	inv.Devices[id] = &devicetypes.CaniDeviceType{ID: id, Name: "n1", ObjectMeta: devicetypes.ObjectMeta{ProviderMetadata: buckets}}

	result := inv.RebuildDerivedState()

	var about []string
	for _, line := range result.Unresolved {
		if strings.Contains(line, "provider metadata bucket") {
			about = append(about, line)
		}
	}
	if len(about) != 1 || !strings.Contains(about[0], `bucket "acme"`) {
		t.Errorf("bucket lines = %q, want one about acme alone", about)
	}
}
