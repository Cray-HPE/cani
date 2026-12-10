package import_

import (
	"os"
	"testing"
)

func TestIsDcimCSV(t *testing.T) {
	tests := []struct {
		name   string
		header []string
		want   bool
	}{
		{"has Section column", []string{"Section", "PartNumber", "Name"}, true},
		{"lowercase section", []string{"section", "partnumber", "name"}, true},
		{"no Section column", []string{"PartNumber", "Description", "Quantity"}, false},
		{"empty header", []string{}, false},
		{"section with spaces", []string{" Section ", "PartNumber"}, true},
		{"RecordType alias", []string{"RecordType", "PartNumber"}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := IsDcimCSV(tt.header)
			if got != tt.want {
				t.Errorf("IsDcimCSV(%v) = %v, want %v", tt.header, got, tt.want)
			}
		})
	}
}

func TestParseDcimCSV(t *testing.T) {
	tests := []struct {
		name      string
		path      string
		expectErr bool
		errorMsg  string
		validate  func(t *testing.T, data *DcimCSV)
	}{
		{
			name: "valid dcim.csv fixture",
			path: "../../../../testdata/fixtures/example/dcim.csv",
			validate: func(t *testing.T, data *DcimCSV) {
				if len(data.Roles) != 3 {
					t.Errorf("expected 3 roles, got %d", len(data.Roles))
				}
				if len(data.Racks) != 2 {
					t.Errorf("expected 2 racks, got %d", len(data.Racks))
				}
				if len(data.Devices) != 6 {
					t.Errorf("expected 6 devices, got %d", len(data.Devices))
				}
				if len(data.Modules) != 3 {
					t.Errorf("expected 3 modules, got %d", len(data.Modules))
				}
				if len(data.Interfaces) != 2 {
					t.Errorf("expected 2 interfaces, got %d", len(data.Interfaces))
				}
				if len(data.Connections) != 3 {
					t.Errorf("expected 3 connections, got %d", len(data.Connections))
				}
			},
		},
		{
			name:      "bad path",
			path:      "nonexistent.csv",
			expectErr: true,
			errorMsg:  "failed to open DCIM CSV file",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := ParseDcimCSV(tt.path)
			if tt.expectErr {
				if err == nil {
					t.Fatalf("expected error containing %q, got nil", tt.errorMsg)
				}
				if tt.errorMsg != "" && !contains(err.Error(), tt.errorMsg) {
					t.Errorf("error %q does not contain %q", err.Error(), tt.errorMsg)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tt.validate != nil {
				tt.validate(t, data)
			}
		})
	}
}

func TestParseDcimCSV_Defaults(t *testing.T) {
	data, err := ParseDcimCSV("../../../../testdata/fixtures/example/dcim.csv")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Global _defaults row sets Status=Active
	if data.Defaults.Status != "Active" {
		t.Errorf("global defaults Status = %q, want %q", data.Defaults.Status, "Active")
	}

	// Verify defaults are applied
	rec := data.ApplyDefaults(DcimRecord{Section: "device", Name: "test"})
	if rec.Status != "Active" {
		t.Errorf("applied defaults Status = %q, want %q", rec.Status, "Active")
	}

	// Explicit value takes precedence
	rec = data.ApplyDefaults(DcimRecord{Section: "device", Name: "test", Status: "Planned"})
	if rec.Status != "Planned" {
		t.Errorf("explicit Status should be preserved, got %q", rec.Status)
	}
}

func TestParseDcimCSV_RoleFields(t *testing.T) {
	data, err := ParseDcimCSV("../../../../testdata/fixtures/example/dcim.csv")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(data.Roles) < 1 {
		t.Fatal("expected at least 1 role")
	}

	role := data.Roles[0]
	if role.Name != "ComputeNode" {
		t.Errorf("first role Name = %q, want %q", role.Name, "ComputeNode")
	}
	if role.ContentTypes != "dcim.device" {
		t.Errorf("first role ContentTypes = %q, want %q", role.ContentTypes, "dcim.device")
	}
}

func TestParseDcimCSV_StatusSection(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/status.csv"
	content := "Section,Name,ContentTypes\n" +
		"status,Planned,\"dcim.device,dcim.rack\"\n"
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	data, err := ParseDcimCSV(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(data.Statuses) != 1 {
		t.Fatalf("Statuses = %d, want 1", len(data.Statuses))
	}
	if data.Statuses[0].Name != "Planned" {
		t.Errorf("status Name = %q, want %q", data.Statuses[0].Name, "Planned")
	}
	if data.Statuses[0].ContentTypes != "dcim.device,dcim.rack" {
		t.Errorf("status ContentTypes = %q, want %q", data.Statuses[0].ContentTypes, "dcim.device,dcim.rack")
	}
}

func TestParseDcimCSV_RoleColorDescription(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/role.csv"
	content := "Section,Name,Color,Description\n" +
		"role,ComputeNode,blue,GPU compute nodes\n"
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	data, err := ParseDcimCSV(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(data.Roles) != 1 {
		t.Fatalf("Roles = %d, want 1", len(data.Roles))
	}
	if data.Roles[0].Color != "blue" {
		t.Errorf("role Color = %q, want %q", data.Roles[0].Color, "blue")
	}
	if data.Roles[0].Description != "GPU compute nodes" {
		t.Errorf("role Description = %q, want %q", data.Roles[0].Description, "GPU compute nodes")
	}
}

func TestParseDcimCSV_LocationTypeColumn(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/loc.csv"
	content := "Section,Name,LocationType\n" +
		"location,DC01,dc\n"
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	data, err := ParseDcimCSV(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(data.Locations) != 1 {
		t.Fatalf("Locations = %d, want 1", len(data.Locations))
	}
	if data.Locations[0].LocationType != "dc" {
		t.Errorf("LocationType = %q, want %q", data.Locations[0].LocationType, "dc")
	}
}

func TestParseDcimCSV_DeviceFields(t *testing.T) {
	data, err := ParseDcimCSV("../../../../testdata/fixtures/example/dcim.csv")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Find the GH-x3701u34 device
	var found *DcimRecord
	for _, d := range data.Devices {
		if d.Name == "GH-x3701u34" {
			found = &d
			break
		}
	}
	if found == nil {
		t.Fatal("device GH-x3701u34 not found")
	}

	if found.PartNumber != "hpe-xd670" {
		t.Errorf("PartNumber = %q, want %q", found.PartNumber, "hpe-xd670")
	}
	if found.Rack != "x3701" {
		t.Errorf("Rack = %q, want %q", found.Rack, "x3701")
	}
	if found.Position != 34 {
		t.Errorf("Position = %d, want %d", found.Position, 34)
	}
	if found.Face != "front" {
		t.Errorf("Face = %q, want %q", found.Face, "front")
	}
	if found.Role != "ComputeNode" {
		t.Errorf("Role = %q, want %q", found.Role, "ComputeNode")
	}
	if found.Serial != "5UF435KF42" {
		t.Errorf("Serial = %q, want %q", found.Serial, "5UF435KF42")
	}
}

func TestParseDcimCSV_ConnectionFields(t *testing.T) {
	data, err := ParseDcimCSV("../../../../testdata/fixtures/example/dcim.csv")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(data.Connections) < 1 {
		t.Fatal("expected at least 1 connection")
	}

	conn := data.Connections[0]
	if conn.ADevice != "GH-x3701u34" {
		t.Errorf("ADevice = %q, want %q", conn.ADevice, "GH-x3701u34")
	}
	if conn.APort != "iLO" {
		t.Errorf("APort = %q, want %q", conn.APort, "iLO")
	}
	if conn.BDevice != "MAN-x3701u48" {
		t.Errorf("BDevice = %q, want %q", conn.BDevice, "MAN-x3701u48")
	}
	if conn.BPort != "1" {
		t.Errorf("BPort = %q, want %q", conn.BPort, "1")
	}
	if conn.PartNumber != "hpe-3m-cat6-stp" {
		t.Errorf("PartNumber = %q, want %q", conn.PartNumber, "hpe-3m-cat6-stp")
	}
	if conn.Color != "blue" {
		t.Errorf("Color = %q, want %q", conn.Color, "blue")
	}
}

func TestParseDcimCSV_InterfaceFields(t *testing.T) {
	data, err := ParseDcimCSV("../../../../testdata/fixtures/example/dcim.csv")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(data.Interfaces) < 1 {
		t.Fatal("expected at least 1 interface")
	}

	iface := data.Interfaces[0]
	if iface.Device != "GH-x3701u34" {
		t.Errorf("Device = %q, want %q", iface.Device, "GH-x3701u34")
	}
	if iface.Name != "iLO" {
		t.Errorf("Name = %q, want %q", iface.Name, "iLO")
	}
	if iface.MacAddress != "aa:bb:cc:dd:ee:01" {
		t.Errorf("MacAddress = %q, want %q", iface.MacAddress, "aa:bb:cc:dd:ee:01")
	}
}

func TestNormalizeDcimHeader(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"Section", "section"},
		{"Part Number", "partnumber"},
		{"part_number", "partnumber"},
		{"Rack Face", "face"},
		{"Serial Number", "serial"},
		{"A Device", "adevice"},
		{"Content Types", "contenttypes"},
		{"Module Bay", "bay"},
		{"U Position", "position"},
		{"Cable Color", "color"},
		{"Description", "description"},
		{"Location Type", "locationtype"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := normalizeDcimHeader(tt.input)
			if got != tt.want {
				t.Errorf("normalizeDcimHeader(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestParseDcimRow_EmptySection(t *testing.T) {
	idx := dcimColumnIndex{section: 0}
	_, err := parseDcimRow([]string{""}, idx, 2)
	if err == nil {
		t.Fatal("expected error for empty section")
	}
	if !contains(err.Error(), "empty Section") {
		t.Errorf("expected 'empty Section' error, got %q", err.Error())
	}
}

func TestParseDcimRow_InvalidQty(t *testing.T) {
	idx := dcimColumnIndex{section: 0, qty: 1, partNumber: -1, name: -1, rack: -1,
		position: -1, face: -1, role: -1, status: -1, serial: -1,
		device: -1, bay: -1, aDevice: -1, aPort: -1, bDevice: -1, bPort: -1,
		color: -1, length: -1, lengthUnit: -1, location: -1, contentTypes: -1}
	_, err := parseDcimRow([]string{"device", "abc"}, idx, 2)
	if err == nil {
		t.Fatal("expected error for invalid qty")
	}
}

func TestParseDcimRow_DefaultQty(t *testing.T) {
	idx := dcimColumnIndex{section: 0, qty: -1, partNumber: -1, name: -1, rack: -1,
		position: -1, face: -1, role: -1, status: -1, serial: -1,
		device: -1, bay: -1, aDevice: -1, aPort: -1, bDevice: -1, bPort: -1,
		color: -1, length: -1, lengthUnit: -1, location: -1, contentTypes: -1}
	rec, err := parseDcimRow([]string{"device"}, idx, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rec.Qty != 1 {
		t.Errorf("default Qty = %d, want 1", rec.Qty)
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsHelper(s, substr))
}

func TestParseDcimRow_ZeroQty(t *testing.T) {
	idx := dcimColumnIndex{section: 0, qty: 1, partNumber: -1, name: -1, rack: -1,
		position: -1, face: -1, role: -1, status: -1, serial: -1,
		device: -1, bay: -1, aDevice: -1, aPort: -1, bDevice: -1, bPort: -1,
		color: -1, length: -1, lengthUnit: -1, location: -1, contentTypes: -1, macAddress: -1}
	_, err := parseDcimRow([]string{"device", "0"}, idx, 2)
	if err == nil {
		t.Fatal("expected error for zero qty")
	}
	if !contains(err.Error(), "qty must be >= 1") {
		t.Errorf("error = %q, want containing 'qty must be >= 1'", err.Error())
	}
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func TestParseDcimHeader_MissingSection(t *testing.T) {
	_, err := parseDcimHeader([]string{"PartNumber", "Name"})
	if err == nil {
		t.Fatal("expected error for missing Section column")
	}
	if !contains(err.Error(), "missing required column: Section") {
		t.Errorf("error = %q, want containing 'missing required column: Section'", err.Error())
	}
}

func TestParseDcimRow_InvalidPosition(t *testing.T) {
	idx := dcimColumnIndex{section: 0, position: 1, partNumber: -1, name: -1, qty: -1,
		rack: -1, face: -1, role: -1, status: -1, serial: -1, device: -1, bay: -1,
		aDevice: -1, aPort: -1, bDevice: -1, bPort: -1, color: -1, length: -1,
		lengthUnit: -1, location: -1, contentTypes: -1, macAddress: -1}
	_, err := parseDcimRow([]string{"device", "notanumber"}, idx, 2)
	if err == nil {
		t.Fatal("expected error for invalid position")
	}
	if !contains(err.Error(), "invalid Position") {
		t.Errorf("error = %q, want containing 'invalid Position'", err.Error())
	}
}

func TestMergeDcimDefaults(t *testing.T) {
	defaults := DcimRecord{
		Status: "Active", Role: "ComputeNode", Face: "front",
		Location: "DC1", Color: "blue", LengthUnit: "m",
	}
	tests := []struct {
		name string
		rec  DcimRecord
		want DcimRecord
	}{
		{
			name: "fills all empty fields from defaults",
			rec:  DcimRecord{},
			want: DcimRecord{Status: "Active", Role: "ComputeNode", Face: "front",
				Location: "DC1", Color: "blue", LengthUnit: "m"},
		},
		{
			name: "preserves all set fields",
			rec: DcimRecord{Status: "Planned", Role: "HSNSwitch", Face: "rear",
				Location: "DC2", Color: "green", LengthUnit: "ft"},
			want: DcimRecord{Status: "Planned", Role: "HSNSwitch", Face: "rear",
				Location: "DC2", Color: "green", LengthUnit: "ft"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := mergeDcimDefaults(tt.rec, defaults); got != tt.want {
				t.Errorf("mergeDcimDefaults() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestApplyDefaults_SectionDefaults(t *testing.T) {
	data := &DcimCSV{
		Defaults: DcimRecord{Status: "Active"},
		SectionDefaults: map[string]DcimRecord{
			"device": {Role: "ComputeNode", Face: "rear"},
		},
	}
	t.Run("section defaults fill fields global left empty", func(t *testing.T) {
		got := data.ApplyDefaults(DcimRecord{Section: "device", Name: "d1"})
		if got.Status != "Active" {
			t.Errorf("Status = %q, want Active (global)", got.Status)
		}
		if got.Role != "ComputeNode" {
			t.Errorf("Role = %q, want ComputeNode (section)", got.Role)
		}
		if got.Face != "rear" {
			t.Errorf("Face = %q, want rear (section)", got.Face)
		}
	})
	t.Run("explicit value beats all defaults", func(t *testing.T) {
		got := data.ApplyDefaults(DcimRecord{Section: "device", Face: "side"})
		if got.Face != "side" {
			t.Errorf("Face = %q, want side (explicit)", got.Face)
		}
	})
}

func TestParseDcimCSV_SectionsAndSkips(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/mixed.csv"
	content := "Section,PartNumber,Name,Qty,Position,Location\n" +
		"_defaults,,,,,DC1\n" +
		"device_defaults,,,,,\n" +
		"location,,DC1,,,\n" +
		"role,,ComputeNode,,,\n" +
		"rack,rack-pn,r1,1,,\n" +
		"device,dev-pn,d1,1,10,\n" +
		"module,mod-pn,,1,,\n" +
		"interface,,iLO,,,\n" +
		"connection,cable-pn,,,,\n" +
		"mystery,,x,,,\n" +
		"device,bad,d2,notanumber,,\n"
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	data, err := ParseDcimCSV(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(data.Locations) != 1 {
		t.Errorf("Locations = %d, want 1", len(data.Locations))
	}
	if len(data.Devices) != 1 {
		t.Errorf("Devices = %d, want 1 (bad-qty row skipped)", len(data.Devices))
	}
	if _, ok := data.SectionDefaults["device"]; !ok {
		t.Error("expected device section defaults to be recorded")
	}
	if data.Defaults.Location != "DC1" {
		t.Errorf("global Defaults.Location = %q, want DC1", data.Defaults.Location)
	}
}

func TestParseDcimCSV_TooFewRows(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/headeronly.csv"
	if err := os.WriteFile(path, []byte("Section,Name\n"), 0644); err != nil {
		t.Fatal(err)
	}
	_, err := ParseDcimCSV(path)
	if err == nil {
		t.Fatal("expected error for header-only DCIM CSV")
	}
	if !contains(err.Error(), "header row and at least one data row") {
		t.Errorf("error = %q, want containing 'header row and at least one data row'", err.Error())
	}
}

func TestParseDcimCSV_MissingSectionColumn(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/nosection.csv"
	if err := os.WriteFile(path, []byte("PartNumber,Name\nx,y\n"), 0644); err != nil {
		t.Fatal(err)
	}
	_, err := ParseDcimCSV(path)
	if err == nil {
		t.Fatal("expected error when Section column is missing")
	}
	if !contains(err.Error(), "missing required column: Section") {
		t.Errorf("error = %q, want containing 'missing required column: Section'", err.Error())
	}
}

func TestParseDcimCSV_ReadError(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/malformed.csv"
	if err := os.WriteFile(path, []byte("Section,Name\nrole,a\"b\n"), 0644); err != nil {
		t.Fatal(err)
	}
	_, err := ParseDcimCSV(path)
	if err == nil {
		t.Fatal("expected error for malformed DCIM CSV quoting")
	}
	if !contains(err.Error(), "failed to read DCIM CSV") {
		t.Errorf("error = %q, want containing 'failed to read DCIM CSV'", err.Error())
	}
}
