/*
 *
 *  MIT License
 *
 *  (C) Copyright 2024-2026 Hewlett Packard Enterprise Development LP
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
package provider

import (
	"context"
	"slices"
	"testing"

	"github.com/Cray-HPE/cani/internal/cli"
	"github.com/Cray-HPE/cani/pkg/devicetypes"
)

// fakeProvider is a minimal Provider implementation used to exercise the
// registry without importing any real provider package (which would create an
// import cycle). It records only its slug; the other methods are no-ops.
type fakeProvider struct {
	slug string
}

func (f fakeProvider) Transform(ctx context.Context, existing devicetypes.Inventory) (*devicetypes.TransformResult, error) {
	return nil, nil
}

func (f fakeProvider) NewProviderCmd(base *cli.Command) (*cli.Command, error) {
	return nil, nil
}

func (f fakeProvider) Slug() string { return f.slug }

func TestRegisterAndGetProvider(t *testing.T) {
	const name = "fake-registry-test"
	Register(name, fakeProvider{slug: name})
	t.Cleanup(func() { delete(providers, name) })

	got := GetProvider(name)
	if got == nil {
		t.Fatalf("GetProvider(%q) = nil, want registered provider", name)
	}
	if got.Slug() != name {
		t.Errorf("Slug() = %q, want %q", got.Slug(), name)
	}

	if GetProvider("no-such-provider-xyz") != nil {
		t.Error("GetProvider(unregistered) should return nil")
	}
}

func TestGetProviders(t *testing.T) {
	const name = "fake-getproviders-test"
	Register(name, fakeProvider{slug: name})
	t.Cleanup(func() { delete(providers, name) })

	all := GetProviders()
	p, ok := all[name]
	if !ok {
		t.Fatalf("GetProviders() missing %q", name)
	}
	if p.Slug() != name {
		t.Errorf("GetProviders()[%q].Slug() = %q, want %q", name, p.Slug(), name)
	}
}

func TestRegisterPanicsOnDuplicate(t *testing.T) {
	const name = "fake-dup-test"
	Register(name, fakeProvider{slug: name})
	t.Cleanup(func() { delete(providers, name) })

	defer func() {
		if recover() == nil {
			t.Error("Register did not panic on duplicate registration")
		}
	}()
	Register(name, fakeProvider{slug: name})
}

func TestRegisterPanicsOnNil(t *testing.T) {
	t.Cleanup(func() { delete(providers, "fake-nil-test") })
	defer func() {
		if recover() == nil {
			t.Error("Register did not panic on nil provider")
		}
	}()
	Register("fake-nil-test", nil)
}

// declaringProvider is a fakeProvider that also declares identity keys.
type declaringProvider struct {
	fakeProvider
	keys []string
}

func (d declaringProvider) IdentityKeys() []string { return d.keys }

func TestIdentityKeysUnitesWhatRegisteredProvidersDeclare(t *testing.T) {
	names := []string{"fake-identity-a", "fake-identity-b", "fake-identity-none"}
	Register(names[0], declaringProvider{fakeProvider{slug: names[0]}, []string{"xname", "bmc_fqdn"}})
	Register(names[1], declaringProvider{fakeProvider{slug: names[1]}, []string{"bmc_hostname", "xname"}})
	Register(names[2], fakeProvider{slug: names[2]})
	t.Cleanup(func() {
		for _, name := range names {
			delete(providers, name)
		}
	})

	got := IdentityKeys()

	for _, want := range []string{"bmc_fqdn", "bmc_hostname", "xname"} {
		if !slices.Contains(got, want) {
			t.Errorf("IdentityKeys() = %v, want it to hold %q", got, want)
		}
	}
	if !slices.IsSorted(got) || len(slices.Compact(slices.Clone(got))) != len(got) {
		t.Errorf("IdentityKeys() = %v, want sorted with no repeats", got)
	}
}
