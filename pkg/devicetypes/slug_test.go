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
package devicetypes

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestDeriveSlugMatchesNautobotImporter(t *testing.T) {
	cases := []struct{ manufacturer, model, want string }{
		{"HPE", "Aruba 10000-48Y6C Back-to-Front", "hpe-aruba-10000-48y6c-back-to-front"},
		{"Juniper", "EX4100-24T", "juniper-ex4100-24t"},
		{"HPE", "ProLiant DL380 Gen10 (8SFF)", "hpe-proliant-dl380-gen10-8sff-"},
		{"HPE", "HPE InfiniBand NDR/Ethernet 2x400Gb OSFP", "hpe-hpe-infiniband-ndr-ethernet-2x400gb-osfp"},
		{"Acme", "Model_X  v2", "acme-model_x-v2"},
		{"Ünïcode", "Gerät 9", "ünïcode-gerät-9"},
	}
	for _, c := range cases {
		if got := deriveSlug(c.manufacturer, c.model); got != c.want {
			t.Errorf("deriveSlug(%q, %q) = %q, want %q", c.manufacturer, c.model, got, c.want)
		}
	}
}

func TestDeriveSlugRequiresManufacturerAndModel(t *testing.T) {
	for _, in := range [][2]string{{"", "M1"}, {"Acme", ""}, {"", ""}} {
		if got := deriveSlug(in[0], in[1]); got != "" {
			t.Errorf("deriveSlug(%q, %q) = %q, want empty", in[0], in[1], got)
		}
	}
}

func TestResolveSlug(t *testing.T) {
	cases := []struct {
		name, slug, manufacturer, model, want string
		warn                                  bool
	}{
		{"explicit wins", "custom", "Acme", "M1", "custom", false},
		{"derived", "", "Acme", "M1", "acme-m1", false},
		{"partial warns", "", "", "M1", "", true},
		{"empty doc silent", "", "", "", "", false},
	}
	out := captureLog(t)
	for _, c := range cases {
		out.Reset()
		got := resolveSlug(c.slug, c.manufacturer, c.model, "f.yaml")
		if got != c.want {
			t.Errorf("%s: slug = %q, want %q", c.name, got, c.want)
		}
		if warned := strings.Contains(out.String(), "f.yaml"); warned != c.warn {
			t.Errorf("%s: warned = %v, want %v (log %q)", c.name, warned, c.warn, out.String())
		}
	}
}

func TestLoadFromDirDerivesMissingSlugs(t *testing.T) {
	resetRegistries()
	defer func() { _ = loadAllEmbedded() }()

	root := mkTmpDir(t)
	writeYAML(t, filepath.Join(root, "device-types", "HPE", "a.yaml"),
		"---\nmanufacturer: HPE\nmodel: Aruba 10000-48Y6C Back-to-Front\nu_height: 1\n")
	writeYAML(t, filepath.Join(root, "module-types", "HPE", "m.yaml"),
		"manufacturer: HPE\nmodel: J9820A\n")

	if err := LoadFromDir(root, "local:"+root); err != nil {
		t.Fatalf("LoadFromDir: %v", err)
	}
	if _, ok := allDeviceTypes["hpe-aruba-10000-48y6c-back-to-front"]; !ok {
		t.Error("expected derived device slug hpe-aruba-10000-48y6c-back-to-front")
	}
	if _, ok := allModuleTypes["hpe-j9820a"]; !ok {
		t.Error("expected derived module slug hpe-j9820a")
	}
}

func TestLoadFromDirCacheIncludesShadowedTypes(t *testing.T) {
	resetRegistries()
	defer func() { _ = loadAllEmbedded() }()

	first, second := mkTmpDir(t), mkTmpDir(t)
	for _, root := range []string{first, second} {
		writeYAML(t, filepath.Join(root, "device-types", "HPE", "dl325.yaml"),
			"manufacturer: HPE\nmodel: ProLiant DL325 Gen10\n")
	}
	if err := LoadFromDir(first, "first"); err != nil {
		t.Fatalf("LoadFromDir(first): %v", err)
	}
	if err := LoadFromDir(second, "second"); err != nil {
		t.Fatalf("LoadFromDir(second): %v", err)
	}

	resetRegistries()
	if err := LoadFromDir(second, "second"); err != nil {
		t.Fatalf("LoadFromDir(second) from cache: %v", err)
	}
	if dt, ok := allDeviceTypes["hpe-proliant-dl325-gen10"]; !ok || dt.Source != "second" {
		t.Errorf("cached slug = %+v (ok=%v), want hpe-proliant-dl325-gen10 from second", dt, ok)
	}
}
