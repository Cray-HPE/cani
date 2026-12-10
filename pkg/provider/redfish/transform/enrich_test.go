package transform

import (
	"sort"
	"testing"

	"github.com/Cray-HPE/cani/pkg/devicetypes"
	import_ "github.com/Cray-HPE/cani/pkg/provider/redfish/import"
)

// firstLibraryDeviceWithModel returns a deterministic embedded-library device
// that has both a slug and a model, so an exact-slug lookup yields a meaningful
// enrichment. It fails the test if the library has no such entry.
func firstLibraryDeviceWithModel(t *testing.T) devicetypes.CaniDeviceType {
	t.Helper()
	all := devicetypes.All()
	slugs := make([]string, 0, len(all))
	for s := range all {
		slugs = append(slugs, s)
	}
	sort.Strings(slugs)
	for _, s := range slugs {
		if dt := all[s]; dt.Slug != "" && dt.Model != "" {
			return dt
		}
	}
	t.Fatal("embedded device-type library has no entry with both slug and model")
	return devicetypes.CaniDeviceType{}
}

// containsString reports whether want appears in items.
func containsString(items []string, want string) bool {
	for _, s := range items {
		if s == want {
			return true
		}
	}
	return false
}

func TestEnrichDeviceFromLibrary_MatchAppliesDefaults(t *testing.T) {
	lib := firstLibraryDeviceWithModel(t)
	root := import_.ServiceRoot{Product: lib.Slug}
	dev := devicetypes.CaniDeviceType{Name: "raw", Type: devicetypes.TypeNode}

	slug, query, score := enrichDeviceFromLibrary(&dev, root)

	if slug != lib.Slug {
		t.Errorf("slug = %q, want %q", slug, lib.Slug)
	}
	if query != lib.Slug {
		t.Errorf("query = %q, want %q", query, lib.Slug)
	}
	if score != 100 {
		t.Errorf("score = %d, want 100", score)
	}
	if dev.Slug != lib.Slug {
		t.Errorf("dev.Slug = %q, want %q (defaults not applied)", dev.Slug, lib.Slug)
	}
	if dev.Model != lib.Model {
		t.Errorf("dev.Model = %q, want %q", dev.Model, lib.Model)
	}
}

func TestEnrichDeviceFromLibrary_NoMatch(t *testing.T) {
	root := import_.ServiceRoot{Product: "zzz-nonexistent-hardware-9q8w7e6r5t"}
	dev := devicetypes.CaniDeviceType{Name: "raw", Manufacturer: "ACME", Type: devicetypes.TypeNode}

	slug, query, score := enrichDeviceFromLibrary(&dev, root)

	if slug != "" || query != "" || score != 0 {
		t.Errorf("got (%q, %q, %d), want an empty match", slug, query, score)
	}
	if dev.Slug != "" {
		t.Errorf("dev.Slug = %q, want empty (device must be untouched)", dev.Slug)
	}
	if dev.Manufacturer != "ACME" {
		t.Errorf("dev.Manufacturer = %q, want %q", dev.Manufacturer, "ACME")
	}
}

func TestBuildLookupQueries_IncludesOEMMonikerNames(t *testing.T) {
	root := testRoot()
	root.Oem.Hpe.Moniker.PRODNAM = "Apollo 6500 Gen11"
	root.Oem.Hpe.Moniker.PRODGEN = "Gen11 XL"

	queries := buildLookupQueries(root)

	if !containsString(queries, "Apollo 6500 Gen11") {
		t.Errorf("expected PRODNAM in queries: %v", queries)
	}
	if !containsString(queries, "Gen11 XL") {
		t.Errorf("expected PRODGEN in queries: %v", queries)
	}
}

func TestBuildLookupQueries_NoOEM(t *testing.T) {
	root := import_.ServiceRoot{Product: "Generic Server", Vendor: "ACME"}

	queries := buildLookupQueries(root)

	want := []string{"Generic Server", "ACME Generic Server"}
	if len(queries) != len(want) {
		t.Fatalf("queries = %v, want %v", queries, want)
	}
	for i, q := range want {
		if queries[i] != q {
			t.Errorf("queries[%d] = %q, want %q", i, queries[i], q)
		}
	}
}

func TestApplyDeviceDefaults_KeepsExistingValues(t *testing.T) {
	dev := &devicetypes.CaniDeviceType{
		Slug: "keep-slug", PartNumber: "KEEP-PN", Manufacturer: "KeepMfr",
		Model: "KeepModel", Description: "KeepDesc", UHeight: 2,
		Type: devicetypes.Type("node"),
	}
	lib := devicetypes.CaniDeviceType{
		Slug: "lib-slug", PartNumber: "LIB-PN", Manufacturer: "LibMfr",
		Model: "LibModel", Description: "LibDesc", UHeight: 4,
		Type: devicetypes.Type("server"),
	}

	applyDeviceDefaults(dev, lib)

	if dev.Slug != "keep-slug" || dev.PartNumber != "KEEP-PN" ||
		dev.Manufacturer != "KeepMfr" || dev.Model != "KeepModel" ||
		dev.Description != "KeepDesc" || dev.UHeight != 2 || dev.Type != "node" {
		t.Errorf("library values overwrote existing device: %+v", dev)
	}
}

func TestApplyDeviceDefaults_FillsEmptyFields(t *testing.T) {
	dev := &devicetypes.CaniDeviceType{}
	lib := devicetypes.CaniDeviceType{
		Slug: "lib-slug", PartNumber: "LIB-PN", Manufacturer: "LibMfr",
		Model: "LibModel", Description: "LibDesc", UHeight: 3,
		Type: devicetypes.Type("node"),
	}

	applyDeviceDefaults(dev, lib)

	if dev.Slug != "lib-slug" || dev.PartNumber != "LIB-PN" ||
		dev.Manufacturer != "LibMfr" || dev.Model != "LibModel" ||
		dev.Description != "LibDesc" || dev.UHeight != 3 || dev.Type != "node" {
		t.Errorf("empty fields not filled from library: %+v", dev)
	}
}

func TestApplyDeviceDefaults_ServerTypeKeptWhenLibTypeEmpty(t *testing.T) {
	dev := &devicetypes.CaniDeviceType{Type: devicetypes.Type("server")}
	lib := devicetypes.CaniDeviceType{Slug: "lib-slug"}

	applyDeviceDefaults(dev, lib)

	if dev.Type != "server" {
		t.Errorf("Type = %q, want %q", dev.Type, "server")
	}
}
