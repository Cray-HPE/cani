package devicetypes

import "testing"

func TestInferInterfaceRole(t *testing.T) {
	tests := []struct {
		name     string
		ifName   string
		ifType   InterfacesElemType
		mgmtOnly bool
		want     string
	}{
		{"mgmt_only flag", "eth0", InterfacesElemTypeA1000BaseT, true, InterfaceRoleManagement},
		{"iLO name", "iLO", InterfacesElemTypeA1000BaseT, false, InterfaceRoleManagement},
		{"BMC name", "BMC", InterfacesElemTypeA1000BaseT, false, InterfaceRoleManagement},
		{"mgmt0 name", "mgmt0", InterfacesElemTypeA1000BaseT, false, InterfaceRoleManagement},
		{"oob name", "oob0", InterfacesElemTypeA1000BaseT, false, InterfaceRoleManagement},
		{"HSN name", "HSN 0", InterfacesElemTypeA100GbaseXQsfp28, false, InterfaceRoleHSN},
		{"ib name", "ib0", InterfacesElemTypeA200GbaseXQsfp56, false, InterfaceRoleHSN},
		{"osfp prefix", "osfp1", InterfacesElemTypeA400GbaseXOsfp, false, InterfaceRoleHSN},
		{"400G type", "port0", InterfacesElemTypeA400GbaseXQsfpdd, false, InterfaceRoleHSN},
		{"200G type", "port0", InterfacesElemTypeA200GbaseXQsfp56, false, InterfaceRoleHSN},
		{"plain eth no role", "eth0", InterfacesElemTypeA1000BaseT, false, ""},
		{"10G SFP no role", "sfp1", InterfacesElemTypeA10GbaseXSfpp, false, ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := InferInterfaceRole(tc.ifName, tc.ifType, tc.mgmtOnly)
			if got != tc.want {
				t.Errorf("InferInterfaceRole(%q, %q, %v) = %q, want %q",
					tc.ifName, tc.ifType, tc.mgmtOnly, got, tc.want)
			}
		})
	}
}

func TestResolveInterfaceRole(t *testing.T) {
	// Explicit role takes priority over inference
	got := ResolveInterfaceRole("storage", "iLO", InterfacesElemTypeA1000BaseT, true)
	if got != "storage" {
		t.Errorf("ResolveInterfaceRole with explicit role = %q, want %q", got, "storage")
	}

	// Empty explicit falls through to inference
	got = ResolveInterfaceRole("", "iLO", InterfacesElemTypeA1000BaseT, true)
	if got != InterfaceRoleManagement {
		t.Errorf("ResolveInterfaceRole with empty explicit = %q, want %q", got, InterfaceRoleManagement)
	}
}

func TestInferInterfaceRole100GAmbiguous(t *testing.T) {
	if got := InferInterfaceRole("port0", InterfacesElemTypeA100GbaseXQsfp28, false); got != "" {
		t.Errorf("InferInterfaceRole(100G, neutral name) = %q, want empty", got)
	}
}

func TestValidateInterfaceRole(t *testing.T) {
	cases := []struct {
		name     string
		role     string
		wantWarn bool
	}{
		{"empty", "", false},
		{"canonical known", InterfaceRoleManagement, false},
		{"uppercased legacy", "HSN", false},
		{"unknown", "bogus", true},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			warn := ValidateInterfaceRole(tt.role)
			if tt.wantWarn && warn == "" {
				t.Errorf("ValidateInterfaceRole(%q) = empty, want a warning", tt.role)
			}
			if !tt.wantWarn && warn != "" {
				t.Errorf("ValidateInterfaceRole(%q) = %q, want empty", tt.role, warn)
			}
		})
	}
}

func TestValidateInterfaceRoleWithRegistered(t *testing.T) {
	registered := map[string]bool{"EdgeExternalUplink": true}

	if warn := ValidateInterfaceRoleWithRegistered("EdgeExternalUplink", registered); warn != "" {
		t.Errorf("registered custom role = %q, want empty", warn)
	}
	if warn := ValidateInterfaceRoleWithRegistered("TotallyBogus", registered); warn == "" {
		t.Error("unregistered unknown role = empty, want a warning")
	}
	if warn := ValidateInterfaceRoleWithRegistered(InterfaceRoleManagement, registered); warn != "" {
		t.Errorf("hardcoded known role = %q, want empty", warn)
	}
	if warn := ValidateInterfaceRoleWithRegistered("EdgeExternalUplink", nil); warn == "" {
		t.Error("nil registered set with custom role = empty, want a warning")
	}
}
