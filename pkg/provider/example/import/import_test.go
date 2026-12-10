package import_

import (
	"io"
	"os"
	"strings"
	"testing"

	"github.com/Cray-HPE/cani/internal/config"
	"github.com/Cray-HPE/cani/pkg/devicetypes"
	"github.com/Cray-HPE/cani/pkg/provider/example/commands"
	"github.com/google/uuid"
)

func TestImport(t *testing.T) {
	t.Cleanup(func() {
		commands.FileFlag = ""
		commands.CsvFlag = ""
	})

	tests := []struct {
		name      string
		fileFlag  string
		expectErr bool
	}{
		{
			name:      "no file specified returns nil",
			fileFlag:  "",
			expectErr: false,
		},
		{
			name:      "nonexistent file returns error",
			fileFlag:  "nonexistent.json",
			expectErr: true,
		},
		{
			name:      "valid YAML file",
			fileFlag:  "../../../../testdata/fixtures/example/inventory.yaml",
			expectErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			commands.CsvFlag = ""
			commands.FileFlag = tt.fileFlag
			inv := &devicetypes.Inventory{}
			err := Import(nil, nil, inv)
			if tt.expectErr && err == nil {
				t.Error("expected error but got none")
			}
			if !tt.expectErr && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestImportYAMLInvalidContent(t *testing.T) {
	t.Cleanup(func() {
		commands.FileFlag = ""
		commands.CsvFlag = ""
	})

	// Create a temp file with invalid YAML
	tmpDir := t.TempDir()
	badFile := tmpDir + "/bad.yaml"
	if err := os.WriteFile(badFile, []byte("{{invalid yaml"), 0644); err != nil {
		t.Fatal(err)
	}

	commands.CsvFlag = ""
	commands.FileFlag = badFile
	inv := &devicetypes.Inventory{}
	err := Import(nil, nil, inv)
	if err == nil {
		t.Error("expected error for invalid YAML but got none")
	}
	if !strings.Contains(err.Error(), "failed to parse YAML") {
		t.Errorf("error = %q, want containing 'failed to parse YAML'", err.Error())
	}
}

func TestImportCSVRouting(t *testing.T) {
	fake := &fakeProvider{}
	SetProviderGetter(func() interface {
		ClearRecords()
		SetRecords(records []CsvRecord)
	} {
		return fake
	})
	config.Cfg = &config.Config{}
	t.Cleanup(func() {
		providerGetter = nil
		config.Cfg = nil
		commands.CsvFlag = ""
		commands.FileFlag = ""
	})

	// CSV flag takes precedence over FileFlag
	commands.CsvFlag = "../../../../testdata/fixtures/example/cables.csv"
	commands.FileFlag = "should-not-be-used.yaml"
	inv := &devicetypes.Inventory{}
	err := Import(nil, nil, inv)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(fake.records) == 0 {
		t.Error("expected records to be set via CSV import")
	}
}

func TestImportCSVEmptyFile(t *testing.T) {
	fake := &fakeProvider{}
	SetProviderGetter(func() interface {
		ClearRecords()
		SetRecords(records []CsvRecord)
	} {
		return fake
	})
	config.Cfg = &config.Config{}
	t.Cleanup(func() {
		providerGetter = nil
		config.Cfg = nil
		commands.CsvFlag = ""
	})

	// empty.csv has header only → ParseCSV returns an error
	commands.CsvFlag = "../../../../testdata/fixtures/example/empty.csv"
	err := ImportCSV(nil, nil, nil)
	if err == nil {
		t.Error("expected error for header-only CSV but got none")
	}
	if !strings.Contains(err.Error(), "failed to parse CSV") {
		t.Errorf("error = %q, want containing 'failed to parse CSV'", err.Error())
	}
}

func TestMergeYAMLInventory(t *testing.T) {
	locID := uuid.New()
	rackID := uuid.New()
	deviceID := uuid.New()
	cableID := uuid.New()
	slotDeviceID := uuid.New()

	tests := []struct {
		name      string
		dst       *devicetypes.Inventory
		src       *yamlInventory
		expectErr bool
		errMsg    string
	}{
		{
			name: "merges all sections including legacy rack slots",
			dst:  &devicetypes.Inventory{},
			src: &yamlInventory{
				Locations: map[string]*devicetypes.CaniLocationType{
					locID.String(): {Name: "DC1"},
				},
				Racks: map[string]*yamlRackType{
					rackID.String(): {
						ID:            rackID,
						Name:          "Rack-01",
						UHeight:       42,
						OccupiedSlots: map[int]uuid.UUID{1: slotDeviceID},
					},
				},
				Devices: map[string]*devicetypes.CaniDeviceType{
					deviceID.String(): {Name: "server01"},
				},
				Cables: map[string]*devicetypes.CaniCableType{
					cableID.String(): {CableType: "cat6"},
				},
			},
			expectErr: false,
		},
		{
			name: "invalid location UUID returns error",
			dst:  &devicetypes.Inventory{},
			src: &yamlInventory{
				Locations: map[string]*devicetypes.CaniLocationType{
					"not-a-uuid": {Name: "Bad"},
				},
			},
			expectErr: true,
			errMsg:    "invalid location UUID",
		},
		{
			name: "invalid rack UUID returns error",
			dst:  &devicetypes.Inventory{},
			src: &yamlInventory{
				Racks: map[string]*yamlRackType{
					"not-a-uuid": {Name: "Bad"},
				},
			},
			expectErr: true,
			errMsg:    "invalid rack UUID",
		},
		{
			name: "invalid device UUID returns error",
			dst:  &devicetypes.Inventory{},
			src: &yamlInventory{
				Devices: map[string]*devicetypes.CaniDeviceType{
					"not-a-uuid": {Name: "Bad"},
				},
			},
			expectErr: true,
			errMsg:    "invalid device UUID",
		},
		{
			name: "invalid cable UUID returns error",
			dst:  &devicetypes.Inventory{},
			src: &yamlInventory{
				Cables: map[string]*devicetypes.CaniCableType{
					"not-a-uuid": {CableType: "cat6"},
				},
			},
			expectErr: true,
			errMsg:    "invalid cable UUID",
		},
		{
			name: "nil sections are skipped",
			dst:  &devicetypes.Inventory{},
			src:  &yamlInventory{},
		},
		{
			name: "rack without legacy slots",
			dst:  &devicetypes.Inventory{},
			src: &yamlInventory{
				Racks: map[string]*yamlRackType{
					rackID.String(): {
						ID:      rackID,
						Name:    "Rack-02",
						UHeight: 48,
						Status:  "active",
					},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := mergeYAMLInventory(tt.dst, tt.src)
			if tt.expectErr && err == nil {
				t.Error("expected error but got none")
			}
			if tt.expectErr && err != nil && tt.errMsg != "" {
				if got := err.Error(); !strings.Contains(got, tt.errMsg) {
					t.Errorf("error = %q, want containing %q", got, tt.errMsg)
				}
				return
			}
			if !tt.expectErr && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
			if !tt.expectErr {
				if _, ok := tt.dst.Locations[locID]; tt.src.Locations != nil && !ok {
					t.Errorf("expected location %s to be merged", locID)
				}
				if _, ok := tt.dst.Racks[rackID]; tt.src.Racks != nil && !ok {
					t.Errorf("expected rack %s to be merged", rackID)
				}
				if _, ok := tt.dst.Devices[deviceID]; tt.src.Devices != nil && !ok {
					t.Errorf("expected device %s to be merged", deviceID)
				}
				if d, ok := tt.dst.Devices[deviceID]; ok && d.ID != deviceID {
					t.Errorf("expected device ID to be set to %s", deviceID)
				}
				if _, ok := tt.dst.Cables[cableID]; tt.src.Cables != nil && !ok {
					t.Errorf("expected cable %s to be merged", cableID)
				}
			}
		})
	}
}

type fakeProvider struct{ records []CsvRecord }

func (f *fakeProvider) ClearRecords()            { f.records = nil }
func (f *fakeProvider) SetRecords(r []CsvRecord) { f.records = r }

func TestImportCSV(t *testing.T) {
	fake := &fakeProvider{}
	SetProviderGetter(func() interface {
		ClearRecords()
		SetRecords(records []CsvRecord)
	} {
		return fake
	})
	config.Cfg = &config.Config{}
	t.Cleanup(func() {
		providerGetter = nil
		config.Cfg = nil
	})

	tests := []struct {
		name      string
		csvPath   string
		expectErr bool
	}{
		{
			name:      "valid CSV",
			csvPath:   "../../../../testdata/fixtures/example/cables.csv",
			expectErr: false,
		},
		{
			name:      "invalid CSV path",
			csvPath:   "nonexistent.csv",
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			commands.CsvFlag = tt.csvPath
			err := ImportCSV(nil, nil, nil)
			if tt.expectErr && err == nil {
				t.Error("expected error but got none")
			}
			if !tt.expectErr && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestFormatRawCSVRecord(t *testing.T) {

	tests := []struct {
		name     string
		record   CsvRecord
		expected string
	}{
		{
			name: "device record single quantity",
			record: CsvRecord{
				Description: "Network Card",
				Quantity:    1,
			},
			expected: "[ Network Card]",
		},
		{
			name: "device record greater than one",
			record: CsvRecord{
				Description: "Network Card",
				Quantity:    5,
			},
			expected: "[ Network Card qty=5]",
		},
		{
			name: "ConfigGroup has value",
			record: CsvRecord{
				ConfigGroup: "sample_config_group_name",
			},
			expected: "[  grp=sample_config_group_name]",
		},
		{
			name: "SourceDevice has value",
			record: CsvRecord{
				SourceDevice: "switch01",
				SourcePort:   "eth0",
				DestDevice:   "server01",
				DestPort:     "eth1",
			},
			expected: "[  switch01:eth0→server01:eth1]",
		},
	}
	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {
			got := formatRawCSVRecord(tt.record)
			if got != tt.expected {
				t.Errorf("formatRawCSVRecord() = %q, want %q", got, tt.expected)
			}
		})
	}
}

func TestFormatParsedRecord(t *testing.T) {

	tests := []struct {
		name     string
		record   CsvRecord
		expected string
	}{
		{
			name: "cable record",
			record: CsvRecord{
				SourceDevice: "switch01",
				SourcePort:   "eth0",
				DestDevice:   "server01",
				DestPort:     "eth1",
			},
			expected: "cable: switch01:eth0 ↔ server01:eth1",
		},
		{
			name: "device record quantity of one",
			record: CsvRecord{
				Description: "HPE Server",
				Quantity:    1,
			},
			expected: "device: HPE Server",
		},
		{
			name: "device record quantity greater than one",
			record: CsvRecord{
				Description: "Network Card",
				Quantity:    5,
			},
			expected: "device × 5: Network Card",
		},
	}
	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {
			got := formatParsedRecord(tt.record)
			if got != tt.expected {
				t.Errorf("formatParsedRecord() = %q, want %q", got, tt.expected)
			}
		})
	}
}

// withStdin redirects os.Stdin to a pipe preloaded with input for the duration
// of the test, then restores the original during cleanup.
func withStdin(t *testing.T, input string) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	old := os.Stdin
	os.Stdin = r
	t.Cleanup(func() {
		os.Stdin = old
		_ = r.Close()
	})
	go func() {
		_, _ = io.WriteString(w, input)
		_ = w.Close()
	}()
}

// fakeDcimProvider records the DCIM CSV data handed to it so tests can assert
// the import wired ClearDcimRecords/SetDcimRecords correctly.
type fakeDcimProvider struct {
	data    *DcimCSV
	isDcim  bool
	cleared bool
}

func (f *fakeDcimProvider) SetDcimRecords(d *DcimCSV) { f.data = d }
func (f *fakeDcimProvider) ClearDcimRecords()         { f.cleared = true }
func (f *fakeDcimProvider) IsDcimImport() bool        { return f.isDcim }

// newDcimProvider registers fake as the DCIM provider and clears the getter
// during cleanup, sparing each test the verbose interface literal.
func newDcimProvider(t *testing.T, fake *fakeDcimProvider) {
	t.Helper()
	SetDcimProviderGetter(func() interface {
		SetDcimRecords(data *DcimCSV)
		ClearDcimRecords()
		IsDcimImport() bool
	} {
		return fake
	})
	t.Cleanup(func() { dcimProviderGetter = nil })
}

// setBOMProvider registers fake as the BOM record provider and clears the getter
// during cleanup.
func setBOMProvider(t *testing.T, fake *fakeProvider) {
	t.Helper()
	SetProviderGetter(func() interface {
		ClearRecords()
		SetRecords(records []CsvRecord)
	} {
		return fake
	})
	t.Cleanup(func() { providerGetter = nil })
}

func TestGetProvider_ErrorsWhenUnset(t *testing.T) {
	old := providerGetter
	t.Cleanup(func() { providerGetter = old })
	providerGetter = nil
	if _, err := GetProvider(); err == nil {
		t.Error("expected error when providerGetter is unset")
	} else if !strings.Contains(err.Error(), "providerGetter not set") {
		t.Errorf("error = %q, want providerGetter not set", err)
	}
}

func TestDcimProviderGetter(t *testing.T) {
	t.Run("set and get round-trips the provider", func(t *testing.T) {
		fake := &fakeDcimProvider{isDcim: true}
		newDcimProvider(t, fake)
		got, err := GetDcimProvider()
		if err != nil {
			t.Fatalf("GetDcimProvider returned unexpected error: %v", err)
		}
		if got != fake {
			t.Error("GetDcimProvider did not return the registered provider")
		}
	})
	t.Run("errors when unset", func(t *testing.T) {
		old := dcimProviderGetter
		t.Cleanup(func() { dcimProviderGetter = old })
		dcimProviderGetter = nil
		if _, err := GetDcimProvider(); err == nil {
			t.Error("expected error when dcimProviderGetter is unset")
		} else if !strings.Contains(err.Error(), "dcimProviderGetter not set") {
			t.Errorf("error = %q, want dcimProviderGetter not set", err)
		}
	})
}

func TestImportCSV_DcimRouting(t *testing.T) {
	fake := &fakeDcimProvider{}
	newDcimProvider(t, fake)
	t.Cleanup(func() { commands.CsvFlag = "" })
	commands.CsvFlag = "../../../../testdata/fixtures/example/dcim.csv"
	if err := ImportCSV(nil, nil, &devicetypes.Inventory{}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if fake.data == nil {
		t.Fatal("expected DCIM records to be set on the provider")
	}
	if !fake.cleared {
		t.Error("expected ClearDcimRecords before SetDcimRecords")
	}
	if len(fake.data.Devices) != 6 {
		t.Errorf("Devices = %d, want 6", len(fake.data.Devices))
	}
}

func TestImportDcimCSV_NoRecords(t *testing.T) {
	fake := &fakeDcimProvider{}
	newDcimProvider(t, fake)
	t.Cleanup(func() { commands.CsvFlag = "" })
	dir := t.TempDir()
	path := dir + "/defaults-only.csv"
	if err := os.WriteFile(path, []byte("Section,Status\n_defaults,Active\n"), 0644); err != nil {
		t.Fatal(err)
	}
	commands.CsvFlag = path
	if err := ImportCSV(nil, nil, &devicetypes.Inventory{}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if fake.data != nil {
		t.Error("expected no records to be set for a defaults-only CSV")
	}
}

func TestImportDcimCSV_LocationsOnly(t *testing.T) {
	fake := &fakeDcimProvider{}
	newDcimProvider(t, fake)
	t.Cleanup(func() { commands.CsvFlag = "" })
	dir := t.TempDir()
	path := dir + "/locations-only.csv"
	content := "Section,Name,Role\nlocation,DC01,dc\nlocation,L3,level\n"
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	commands.CsvFlag = path
	if err := ImportCSV(nil, nil, &devicetypes.Inventory{}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if fake.data == nil {
		t.Fatal("expected locations-only CSV to persist records")
	}
	if len(fake.data.Locations) != 2 {
		t.Errorf("Locations = %d, want 2", len(fake.data.Locations))
	}
}

func TestImportBOMCSV_StepMode(t *testing.T) {
	fake := &fakeProvider{}
	setBOMProvider(t, fake)
	config.Cfg = &config.Config{StepMode: true, NoColor: true}
	t.Cleanup(func() {
		config.Cfg = nil
		commands.CsvFlag = ""
	})
	dir := t.TempDir()
	path := dir + "/one.csv"
	if err := os.WriteFile(path, []byte("PartNumber,Description,Quantity\nP1,Widget,1\n"), 0644); err != nil {
		t.Fatal(err)
	}
	commands.CsvFlag = path
	withStdin(t, "\n")
	if err := ImportCSV(nil, nil, nil); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(fake.records) != 1 {
		t.Errorf("records = %d, want 1", len(fake.records))
	}
}

func TestImportBOMCSV_StepModeInterrupted(t *testing.T) {
	fake := &fakeProvider{}
	setBOMProvider(t, fake)
	config.Cfg = &config.Config{StepMode: true, NoColor: true}
	t.Cleanup(func() {
		config.Cfg = nil
		commands.CsvFlag = ""
	})
	dir := t.TempDir()
	path := dir + "/one.csv"
	if err := os.WriteFile(path, []byte("PartNumber,Description,Quantity\nP1,Widget,1\n"), 0644); err != nil {
		t.Fatal(err)
	}
	commands.CsvFlag = path
	withStdin(t, "")
	err := ImportCSV(nil, nil, nil)
	if err == nil {
		t.Fatal("expected error when step prompt is interrupted")
	}
	if !strings.Contains(err.Error(), "step interrupted") {
		t.Errorf("error = %q, want containing 'step interrupted'", err.Error())
	}
}

func TestImportDcimCSV_StepMode(t *testing.T) {
	fake := &fakeDcimProvider{}
	newDcimProvider(t, fake)
	config.Cfg = &config.Config{StepMode: true, NoColor: true}
	t.Cleanup(func() {
		config.Cfg = nil
		commands.CsvFlag = ""
	})
	dir := t.TempDir()
	path := dir + "/one.csv"
	if err := os.WriteFile(path, []byte("Section,Name\nrole,ComputeNode\n"), 0644); err != nil {
		t.Fatal(err)
	}
	commands.CsvFlag = path
	withStdin(t, "\n")
	if err := ImportCSV(nil, nil, &devicetypes.Inventory{}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if fake.data == nil {
		t.Fatal("expected DCIM records to be set after stepping")
	}
}

func TestImportDcimCSV_StepModeInterrupted(t *testing.T) {
	fake := &fakeDcimProvider{}
	newDcimProvider(t, fake)
	config.Cfg = &config.Config{StepMode: true, NoColor: true}
	t.Cleanup(func() {
		config.Cfg = nil
		commands.CsvFlag = ""
	})
	dir := t.TempDir()
	path := dir + "/one.csv"
	if err := os.WriteFile(path, []byte("Section,Name\nrole,ComputeNode\n"), 0644); err != nil {
		t.Fatal(err)
	}
	commands.CsvFlag = path
	withStdin(t, "")
	err := ImportCSV(nil, nil, &devicetypes.Inventory{})
	if err == nil {
		t.Fatal("expected error when step prompt is interrupted")
	}
	if !strings.Contains(err.Error(), "step interrupted") {
		t.Errorf("error = %q, want containing 'step interrupted'", err.Error())
	}
}

func TestFormatDcimRecordParsed(t *testing.T) {
	tests := []struct {
		name string
		rec  DcimRecord
		want string
	}{
		{"connection", DcimRecord{Section: "connection", PartNumber: "cat6", ADevice: "a", APort: "1", BDevice: "b", BPort: "2"}, "cable cat6: a:1 ↔ b:2"},
		{"device", DcimRecord{Section: "device", Name: "n1", PartNumber: "xd670", Rack: "r1", Position: 34, Face: "front"}, "device n1 (xd670) @ r1 U34 front"},
		{"module", DcimRecord{Section: "module", PartNumber: "h100", Device: "n1", Bay: "GPU0"}, "module h100 in n1 bay GPU0"},
		{"interface", DcimRecord{Section: "interface", Name: "iLO", Device: "n1", MacAddress: "aa:bb"}, "interface iLO on n1 mac=aa:bb"},
		{"rack", DcimRecord{Section: "rack", Name: "r1", PartNumber: "shock-rack"}, "rack r1 (shock-rack)"},
		{"location", DcimRecord{Section: "location", Name: "dc1", Role: "dc", Location: "site"}, "location dc1 type=dc parent=site"},
		{"role default", DcimRecord{Section: "role", Name: "ComputeNode"}, "role ComputeNode"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := formatDcimRecordParsed(tt.rec); got != tt.want {
				t.Errorf("formatDcimRecordParsed(%s) = %q, want %q", tt.name, got, tt.want)
			}
		})
	}
}

func TestFormatDcimRecordRaw(t *testing.T) {
	tests := []struct {
		name string
		rec  DcimRecord
		want string
	}{
		{"name and part", DcimRecord{Section: "device", Name: "n1", PartNumber: "xd670"}, "[device n1 xd670]"},
		{"name only", DcimRecord{Section: "role", Name: "ComputeNode"}, "[role ComputeNode]"},
		{"part only", DcimRecord{Section: "module", PartNumber: "h100"}, "[module h100]"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := formatDcimRecordRaw(tt.rec); got != tt.want {
				t.Errorf("formatDcimRecordRaw(%s) = %q, want %q", tt.name, got, tt.want)
			}
		})
	}
}

func TestCollectDcimStepRecords(t *testing.T) {
	data := &DcimCSV{
		Roles:   []DcimRecord{{Section: "role", Name: "ComputeNode"}},
		Devices: []DcimRecord{{Section: "device", Name: "n1"}},
	}
	got := collectDcimStepRecords(data)
	if len(got) != 2 {
		t.Fatalf("len = %d, want 2", len(got))
	}
	if got[0].Section != "role" || got[1].Section != "device" {
		t.Errorf("order = [%s, %s], want [role, device]", got[0].Section, got[1].Section)
	}
}

func TestImport_MergeError(t *testing.T) {
	t.Cleanup(func() {
		commands.FileFlag = ""
		commands.CsvFlag = ""
	})
	dir := t.TempDir()
	path := dir + "/bad-uuid.yaml"
	if err := os.WriteFile(path, []byte("locations:\n  not-a-uuid:\n    Name: DC1\n"), 0644); err != nil {
		t.Fatal(err)
	}
	commands.CsvFlag = ""
	commands.FileFlag = path
	err := Import(nil, nil, &devicetypes.Inventory{})
	if err == nil {
		t.Fatal("expected error for invalid location UUID")
	}
	if !strings.Contains(err.Error(), "invalid location UUID") {
		t.Errorf("error = %q, want containing 'invalid location UUID'", err.Error())
	}
}

func TestPeekCSVHeader(t *testing.T) {
	t.Run("returns header fields", func(t *testing.T) {
		got, err := peekCSVHeader("../../../../testdata/fixtures/example/dcim.csv")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(got) == 0 || got[0] != "Section" {
			t.Errorf("header = %v, want first column 'Section'", got)
		}
	})
	t.Run("errors on missing file", func(t *testing.T) {
		if _, err := peekCSVHeader("nonexistent.csv"); err == nil {
			t.Error("expected error for missing file")
		}
	})
	t.Run("errors on empty file", func(t *testing.T) {
		dir := t.TempDir()
		path := dir + "/empty.csv"
		if err := os.WriteFile(path, []byte(""), 0644); err != nil {
			t.Fatal(err)
		}
		if _, err := peekCSVHeader(path); err == nil {
			t.Error("expected error for empty file")
		}
	})
}

func TestImportCSV_DcimParseError(t *testing.T) {
	fake := &fakeDcimProvider{}
	newDcimProvider(t, fake)
	t.Cleanup(func() { commands.CsvFlag = "" })
	dir := t.TempDir()
	path := dir + "/headeronly.csv"
	if err := os.WriteFile(path, []byte("Section,Name\n"), 0644); err != nil {
		t.Fatal(err)
	}
	commands.CsvFlag = path
	err := ImportCSV(nil, nil, &devicetypes.Inventory{})
	if err == nil {
		t.Fatal("expected error for unparseable DCIM CSV")
	}
	if !strings.Contains(err.Error(), "failed to parse DCIM CSV") {
		t.Errorf("error = %q, want containing 'failed to parse DCIM CSV'", err.Error())
	}
}

func TestImportBOMCSV_NoValidRecords(t *testing.T) {
	fake := &fakeProvider{}
	setBOMProvider(t, fake)
	config.Cfg = &config.Config{}
	t.Cleanup(func() {
		config.Cfg = nil
		commands.CsvFlag = ""
	})
	dir := t.TempDir()
	path := dir + "/allbad.csv"
	if err := os.WriteFile(path, []byte("PartNumber,Description,Quantity\nP1,Widget,0\n"), 0644); err != nil {
		t.Fatal(err)
	}
	commands.CsvFlag = path
	if err := ImportCSV(nil, nil, nil); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if fake.records != nil {
		t.Errorf("expected no records stored, got %d", len(fake.records))
	}
}
