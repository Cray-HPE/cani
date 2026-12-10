package import_

import "testing"

func TestDeduplicationKeyUsesHostnameWhenFQDNMissing(t *testing.T) {
	root := ServiceRoot{
		UUID: "aaa",
		Oem:  OemData{Hpe: &HpeOem{Manager: []HpeManager{{HostName: "host-a"}}}},
	}

	got := deduplicationKey(root)

	if got != "aaa|host-a" {
		t.Errorf("deduplicationKey() = %q, want %q", got, "aaa|host-a")
	}
}

func TestFormatParsedRootWithoutManager(t *testing.T) {
	got := formatParsedRoot(ServiceRoot{Product: "Generic"})

	if got != "server: Generic" {
		t.Errorf("formatParsedRoot() = %q, want %q", got, "server: Generic")
	}
}

func TestFormatIdentifierFallbackOrder(t *testing.T) {
	cases := []struct {
		name string
		root ServiceRoot
		want string
	}{
		{
			name: "fqdn preferred",
			root: ServiceRoot{UUID: "uuid-a", Oem: OemData{Hpe: &HpeOem{Manager: []HpeManager{{
				FQDN: "fqdn.example.com", HostName: "host-a",
			}}}}},
			want: "fqdn.example.com",
		},
		{
			name: "hostname fallback",
			root: ServiceRoot{UUID: "uuid-b", Oem: OemData{Hpe: &HpeOem{Manager: []HpeManager{{
				HostName: "host-b",
			}}}}},
			want: "host-b",
		},
		{name: "uuid fallback", root: ServiceRoot{UUID: "uuid-c"}, want: "uuid-c"},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			if got := formatIdentifier(tt.root); got != tt.want {
				t.Errorf("formatIdentifier() = %q, want %q", got, tt.want)
			}
		})
	}
}
