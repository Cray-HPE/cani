package import_

import (
	"os"
	"path/filepath"
	"testing"
)

const (
	fixtureFile      = "redfish-root.json"
	arrayFixtureFile = "redfish-root-array.json"
	parseErrFmt      = "ParseServiceRoots() error: %v"
	wantProduct      = "ProLiant DL325 Gen11"
	wantServerA      = "Server A"
)

func TestParseServiceRootsSingleObject(t *testing.T) {
	data := loadFixture(t, fixtureFile)
	roots, err := ParseServiceRoots(data)
	if err != nil {
		t.Fatalf("ParseServiceRoots() error: %v", err)
	}
	if len(roots) != 1 {
		t.Fatalf("expected 1 root, got %d", len(roots))
	}
	root := roots[0]
	assertField(t, "Product", root.Product, wantProduct)
	assertField(t, "Vendor", root.Vendor, "HPE")
	assertField(t, "UUID", root.UUID, "946a7d44-9967-4940-9490-f2d581950512")
	assertField(t, "RedfishVersion", root.RedfishVersion, "1.20.0")
	assertField(t, "Name", root.Name, "HPE RESTful Root Service")
}

func TestParseServiceRootsArray(t *testing.T) {
	roots, err := ParseServiceRoots(loadFixture(t, arrayFixtureFile))
	if err != nil {
		t.Fatalf(parseErrFmt, err)
	}
	if len(roots) != 2 {
		t.Fatalf("expected 2 roots, got %d", len(roots))
	}
	checks := []struct {
		index int
		uuid  string
		fqdn  string
	}{
		{index: 0, uuid: "946a7d44-9967-4940-9490-f2d581950512", fqdn: "bin.example.com"},
		{index: 1, uuid: "4f76fa4b-132e-59b2-bb1f-fcbec645cb17", fqdn: "baz.example.com"},
	}
	for _, check := range checks {
		root := roots[check.index]
		assertField(t, "Product", root.Product, wantProduct)
		assertField(t, "UUID", root.UUID, check.uuid)
		assertField(t, "ManagerFQDN", root.ManagerFQDN(), check.fqdn)
	}
}

func TestParseServiceRootsInvalid(t *testing.T) {
	_, err := ParseServiceRoots([]byte(`{"not": "a service root"}`))
	if err == nil {
		t.Error("expected error for non-ServiceRoot JSON, got nil")
	}
}

func TestParseServiceRootsBadJSON(t *testing.T) {
	_, err := ParseServiceRoots([]byte(`{bad json`))
	if err == nil {
		t.Error("expected error for bad JSON, got nil")
	}
}

func TestServiceRootOemAccessors(t *testing.T) {
	data := loadFixture(t, fixtureFile)
	roots, err := ParseServiceRoots(data)
	if err != nil {
		t.Fatalf(parseErrFmt, err)
	}
	root := roots[0]
	assertField(t, "ManagerType", root.ManagerType(), "iLO 6")
	assertField(t, "ManagerFirmwareVersion", root.ManagerFirmwareVersion(), "1.61")
	assertField(t, "ManagerHealth", root.ManagerHealth(), "OK")
	assertField(t, "ProductTag", root.ProductTag(), "HPE iLO 6")
	assertField(t, "SystemFamily", root.SystemFamily(), "ProLiant")
	assertField(t, "ManagerFQDN", root.ManagerFQDN(), "foo.example.com")
	assertField(t, "ManagerHostName", root.ManagerHostName(), "foo")
}

func TestServiceRootOemAccessorsNoOEM(t *testing.T) {
	cases := []struct {
		name string
		root ServiceRoot
	}{
		{name: "nil HPE OEM", root: ServiceRoot{}},
		{name: "empty manager list", root: ServiceRoot{Oem: OemData{Hpe: &HpeOem{}}}},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			root := tt.root
			for name, got := range map[string]string{
				"ManagerType":            root.ManagerType(),
				"ManagerFirmwareVersion": root.ManagerFirmwareVersion(),
				"ManagerFQDN":            root.ManagerFQDN(),
				"ManagerHostName":        root.ManagerHostName(),
				"ManagerHealth":          root.ManagerHealth(),
				"ProductTag":             root.ProductTag(),
				"SystemFamily":           root.SystemFamily(),
			} {
				if got != "" {
					t.Errorf("%s = %q, want empty", name, got)
				}
			}
		})
	}
}

func TestDeduplicateRoots(t *testing.T) {
	roots := []ServiceRoot{
		{UUID: "aaa", Product: wantServerA},
		{UUID: "bbb", Product: "Server B"},
		{UUID: "aaa", Product: "Server A duplicate"},
	}
	deduped := deduplicateRoots(roots)
	if len(deduped) != 2 {
		t.Fatalf("expected 2 roots after dedup, got %d", len(deduped))
	}
	if deduped[0].Product != wantServerA {
		t.Errorf("expected first occurrence kept, got %q", deduped[0].Product)
	}
	if deduped[1].Product != "Server B" {
		t.Errorf("deduped[1].Product = %q, want %q", deduped[1].Product, "Server B")
	}
}

func TestDeduplicateRootsEmptyUUID(t *testing.T) {
	a := HpeManager{FQDN: "a.local"}
	b := HpeManager{FQDN: "b.local"}
	roots := []ServiceRoot{
		{Product: wantServerA, Oem: OemData{Hpe: &HpeOem{Manager: []HpeManager{a}}}},
		{Product: wantServerA, Oem: OemData{Hpe: &HpeOem{Manager: []HpeManager{a}}}},
		{Product: "Server B", Oem: OemData{Hpe: &HpeOem{Manager: []HpeManager{b}}}},
	}
	deduped := deduplicateRoots(roots)
	if len(deduped) != 2 {
		t.Fatalf("expected 2 roots after dedup, got %d", len(deduped))
	}
	assertField(t, "deduped[0].Product", deduped[0].Product, wantServerA)
	assertField(t, "deduped[0].ManagerFQDN", deduped[0].ManagerFQDN(), "a.local")
	assertField(t, "deduped[1].Product", deduped[1].Product, "Server B")
	assertField(t, "deduped[1].ManagerFQDN", deduped[1].ManagerFQDN(), "b.local")
}

func TestDeduplicateRootsPreservesSharedUUIDDifferentBMC(t *testing.T) {
	roots := []ServiceRoot{
		{UUID: "aaa", Product: "Server A", Oem: OemData{Hpe: &HpeOem{Manager: []HpeManager{{FQDN: "a.local"}}}}},
		{UUID: "aaa", Product: "Server B", Oem: OemData{Hpe: &HpeOem{Manager: []HpeManager{{FQDN: "b.local"}}}}},
	}

	deduped := deduplicateRoots(roots)

	if len(deduped) != 2 {
		t.Fatalf("deduplicated roots = %d, want 2", len(deduped))
	}
	assertField(t, "deduped[0].ManagerFQDN", deduped[0].ManagerFQDN(), "a.local")
	assertField(t, "deduped[1].ManagerFQDN", deduped[1].ManagerFQDN(), "b.local")
}

func loadFixture(t *testing.T, name string) []byte {
	t.Helper()
	path := filepath.Join("..", "..", "..", "..", "testdata", "fixtures", "redfish", "v1", name)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read fixture %s: %v", name, err)
	}
	return data
}

func assertField(t *testing.T, name, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("%s = %q, want %q", name, got, want)
	}
}
