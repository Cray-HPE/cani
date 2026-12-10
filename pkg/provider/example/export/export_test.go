package export

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/Cray-HPE/cani/pkg/devicetypes"
	"github.com/google/uuid"
)

func TestExport(t *testing.T) {
	deviceID := uuid.New()

	tests := []struct {
		testName string
		inv      devicetypes.Inventory
		contains string
	}{
		{
			testName: "standalone device inventory",
			inv: devicetypes.Inventory{
				Devices: map[uuid.UUID]*devicetypes.CaniDeviceType{
					deviceID: {Name: "server-01", Type: devicetypes.Type("server")},
				},
			},
			contains: "Summary: 0 locations, 0 racks, 1 devices, 0 modules, 0 cables",
		},
		{
			testName: "empty inventory",
			inv:      devicetypes.Inventory{},
			contains: "Summary: 0 locations, 0 racks, 0 devices, 0 modules, 0 cables",
		},
	}

	for _, tt := range tests {
		t.Run(tt.testName, func(t *testing.T) {
			got := captureStdout(t, func() {
				if err := Export(tt.inv); err != nil {
					t.Errorf("Export() unexpected error: %v", err)
				}
			})

			if !strings.Contains(got, tt.contains) {
				t.Errorf("Export() = %q expecting: \n%q\n", tt.contains, got)
			}
		})
	}
}

func TestPrintLocation(t *testing.T) {
	tests := []struct {
		testName string
		location *devicetypes.CaniLocationType
		inv      *devicetypes.Inventory
		expected string
	}{
		{
			testName: "location line",
			location: &devicetypes.CaniLocationType{
				Name:         "location-01",
				LocationType: "site",
			},
			inv:      &devicetypes.Inventory{},
			expected: "📍 location-01 (site)",
		},
		{
			testName: "nil location prints nothing",
			location: nil,
			inv:      &devicetypes.Inventory{},
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.testName, func(t *testing.T) {
			got := strings.TrimSpace(captureStdout(t, func() { printLocation(tt.location, tt.inv, 0) }))

			if got != tt.expected {
				t.Errorf("printLocation() output = %q, want %q", got, tt.expected)
			}
		})
	}

}

func TestPrintRack(t *testing.T) {
	tests := []struct {
		testName string
		rack     *devicetypes.CaniRackType
		inv      *devicetypes.Inventory
		expected string
	}{
		{
			testName: "empty rack frame",
			rack: &devicetypes.CaniRackType{
				Name:    "rack-01",
				UHeight: 42,
			},
			inv:      &devicetypes.Inventory{},
			expected: "🗄️  rack-01 [42U]\n  ┌─────────────────────────────────────────────────────────┐\n  └─────────────────────────────────────────────────────────┘",
		},
		{
			testName: "nil rack prints nothing",
			rack:     nil,
			inv:      &devicetypes.Inventory{},
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.testName, func(t *testing.T) {
			got := strings.TrimSpace(captureStdout(t, func() { printRack(tt.rack, tt.inv, 0) }))

			if got != tt.expected {
				t.Errorf("printRack() output = %q, want %q", got, tt.expected)
			}
		})
	}
}

func TestPrintRackCables(t *testing.T) {
	deviceID := uuid.New()
	ifaceID := uuid.New()
	cableID := uuid.New()

	tests := []struct {
		testName string
		rack     *devicetypes.CaniRackType
		inv      *devicetypes.Inventory
		expected string
	}{
		{
			testName: "one known endpoint",
			rack: &devicetypes.CaniRackType{
				Devices: []uuid.UUID{deviceID},
			},
			inv: &devicetypes.Inventory{
				Devices: map[uuid.UUID]*devicetypes.CaniDeviceType{
					deviceID: {
						ID:   deviceID,
						Name: "server-01",
						Interfaces: []devicetypes.InterfaceSpec{
							{ID: ifaceID, Name: "eth0"},
						},
					},
				},
				Cables: map[uuid.UUID]*devicetypes.CaniCableType{
					cableID: {Slug: "cat6", TerminationA: ifaceID},
				},
				Interfaces: map[uuid.UUID]*devicetypes.CaniInterface{
					ifaceID: {ID: ifaceID, Name: "eth0", DeviceID: deviceID},
				},
			},
			expected: "Cables:\n  ⚡ [cat6] server-01:eth0 ══ unknown:?",
		},
		{
			testName: "no cables prints nothing",
			rack:     &devicetypes.CaniRackType{},
			inv:      &devicetypes.Inventory{},
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.testName, func(t *testing.T) {
			got := strings.TrimSpace(captureStdout(t, func() { printRackCables(tt.rack, tt.inv, 0) }))

			if got != tt.expected {
				t.Errorf("printRackCables() output = %q, want %q", got, tt.expected)
			}
		})
	}
}

func TestPrintDevice(t *testing.T) {
	tests := []struct {
		testName string
		device   *devicetypes.CaniDeviceType
		inv      *devicetypes.Inventory
		expected string
	}{
		{
			testName: "device line",
			device: &devicetypes.CaniDeviceType{
				Name:  "server-01",
				Type:  devicetypes.Type("server"),
				Model: "ProLiant DL360",
			},
			inv:      &devicetypes.Inventory{},
			expected: "🖥️  server-01 (server) - ProLiant DL360",
		},
		{
			testName: "nil device prints nothing",
			device:   nil,
			inv:      &devicetypes.Inventory{},
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.testName, func(t *testing.T) {
			got := strings.TrimSpace(captureStdout(t, func() { printDevice(tt.device, tt.inv, 0) }))

			if got != tt.expected {
				t.Errorf("printDevice() output = %q, expected %q", got, tt.expected)
			}
		})
	}
}

func TestPrintModule(t *testing.T) {
	tests := []struct {
		testName string
		module   *devicetypes.CaniModuleType
		inv      *devicetypes.Inventory
		expected string
	}{
		{
			testName: "module line",
			module: &devicetypes.CaniModuleType{
				Name:          "gpu-a100",
				ModuleBayName: "bay-0",
				Slug:          "nvidia-a100",
			},
			inv:      &devicetypes.Inventory{},
			expected: "📦 gpu-a100 [bay-0] - nvidia-a100",
		},
		{
			testName: "nil module prints nothing",
			module:   nil,
			inv:      &devicetypes.Inventory{},
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.testName, func(t *testing.T) {
			got := strings.TrimSpace(captureStdout(t, func() { printModule(tt.module, tt.inv, 0) }))

			if got != tt.expected {
				t.Errorf("printModule() output = %q, expected %q", got, tt.expected)
			}
		})
	}
}

func TestGetDeviceName(t *testing.T) {
	deviceID := uuid.New()
	inv := &devicetypes.Inventory{
		Devices: map[uuid.UUID]*devicetypes.CaniDeviceType{
			deviceID: {Name: "test-device"},
		},
	}

	got := getDeviceName(inv, deviceID)

	if got != "test-device" {
		t.Errorf("getDeviceName() = %q, expected %q", got, "test-device")
	}
}

// captureStdout redirects os.Stdout while fn runs and returns everything it
// printed. It centralizes the pipe-swap boilerplate so each new test stays flat.
func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe() error = %v", err)
	}
	os.Stdout = w
	defer func() { os.Stdout = old }()

	fn()

	w.Close()
	var buf bytes.Buffer
	if _, err := buf.ReadFrom(r); err != nil {
		t.Fatalf("reading captured stdout: %v", err)
	}
	return buf.String()
}

func TestExport_LocationsPath(t *testing.T) {
	inv := devicetypes.Inventory{
		Locations: map[uuid.UUID]*devicetypes.CaniLocationType{
			uuid.New(): {Name: "hall-A", LocationType: "site"},
		},
	}

	out := captureStdout(t, func() {
		if err := Export(inv); err != nil {
			t.Errorf("Export() error = %v, want nil", err)
		}
	})

	if !strings.Contains(out, "hall-A (site)") {
		t.Errorf("Export() output missing location line; got:\n%s", out)
	}
	if !strings.Contains(out, "1 locations, 0 racks, 0 devices, 0 modules, 0 cables") {
		t.Errorf("Export() output missing expected summary; got:\n%s", out)
	}
}

func TestExport_RacksOnlyPath(t *testing.T) {
	inv := devicetypes.Inventory{
		Racks: map[uuid.UUID]*devicetypes.CaniRackType{
			uuid.New(): {Name: "rack-9", UHeight: 42},
		},
	}

	out := captureStdout(t, func() {
		if err := Export(inv); err != nil {
			t.Errorf("Export() error = %v, want nil", err)
		}
	})

	if !strings.Contains(out, "rack-9 [42U]") {
		t.Errorf("Export() output missing rack line; got:\n%s", out)
	}
	if !strings.Contains(out, "0 locations, 1 racks, 0 devices, 0 modules, 0 cables") {
		t.Errorf("Export() output missing expected summary; got:\n%s", out)
	}
}

func TestPrintLocation_ChildrenAndRacks(t *testing.T) {
	childLocID := uuid.New()
	rackID := uuid.New()
	inv := &devicetypes.Inventory{
		Locations: map[uuid.UUID]*devicetypes.CaniLocationType{
			childLocID: {Name: "row-1", LocationType: "row"},
		},
		Racks: map[uuid.UUID]*devicetypes.CaniRackType{
			rackID: {Name: "rack-7", UHeight: 42},
		},
	}
	parent := &devicetypes.CaniLocationType{
		Name:         "datacenter",
		LocationType: "site",
		Children:     []uuid.UUID{childLocID},
		Racks:        []uuid.UUID{rackID},
	}

	out := captureStdout(t, func() { printLocation(parent, inv, 0) })

	for _, want := range []string{"datacenter (site)", "row-1 (row)", "rack-7 [42U]"} {
		if !strings.Contains(out, want) {
			t.Errorf("printLocation() output missing %q; got:\n%s", want, out)
		}
	}
	if strings.Index(out, "datacenter") > strings.Index(out, "row-1") {
		t.Errorf("expected parent before child location; got:\n%s", out)
	}
}

func TestPrintRack_DevicesSorted(t *testing.T) {
	topID := uuid.New()
	botID := uuid.New()
	rack := &devicetypes.CaniRackType{
		Name:    "rack-A",
		UHeight: 42,
		Devices: []uuid.UUID{botID, topID}, // bottom-first to prove sorting
		OccupiedSlots: map[int]map[string]uuid.UUID{
			20: {"front": topID},
		},
	}
	inv := &devicetypes.Inventory{
		Devices: map[uuid.UUID]*devicetypes.CaniDeviceType{
			topID: {ID: topID, Name: "top-node", Type: devicetypes.Type("server"), UHeight: 2},
			botID: {ID: botID, Name: "bot-node", Type: devicetypes.Type(""), RackPosition: 10, UHeight: 1},
		},
	}

	out := captureStdout(t, func() { printRack(rack, inv, 0) })

	for _, want := range []string{"U20-U21", "U10", "top-node", "bot-node", "server", "device"} {
		if !strings.Contains(out, want) {
			t.Errorf("printRack() output missing %q; got:\n%s", want, out)
		}
	}
	if strings.Index(out, "top-node") > strings.Index(out, "bot-node") {
		t.Errorf("expected U20 device before U10 device; got:\n%s", out)
	}
}

func TestPrintDevice_ChildrenAndModules(t *testing.T) {
	parentID := uuid.New()
	childID := uuid.New()
	inv := &devicetypes.Inventory{
		Devices: map[uuid.UUID]*devicetypes.CaniDeviceType{
			parentID: {ID: parentID, Name: "chassis", Type: devicetypes.Type(""), Model: "DL", Children: []uuid.UUID{childID}},
			childID:  {ID: childID, Name: "blade-1", Type: devicetypes.Type("blade"), Model: "X"},
		},
		Modules: map[uuid.UUID]*devicetypes.CaniModuleType{
			uuid.New(): {Name: "nic-0", ModuleBayName: "bay-0", Slug: "mlx", ParentDevice: parentID},
		},
	}

	out := captureStdout(t, func() { printDevice(inv.Devices[parentID], inv, 0) })

	for _, want := range []string{"chassis (device) - DL", "blade-1 (blade)", "nic-0 [bay-0] - mlx"} {
		if !strings.Contains(out, want) {
			t.Errorf("printDevice() output missing %q; got:\n%s", want, out)
		}
	}
	if strings.Index(out, "chassis") > strings.Index(out, "blade-1") {
		t.Errorf("expected parent before child device; got:\n%s", out)
	}
}

func TestPrintRackCables_EdgeCases(t *testing.T) {
	t.Run("both endpoints resolve", func(t *testing.T) {
		devAID, devBID := uuid.New(), uuid.New()
		ifAID, ifBID := uuid.New(), uuid.New()
		rack := &devicetypes.CaniRackType{Devices: []uuid.UUID{devAID, devBID}}
		inv := &devicetypes.Inventory{
			Devices: map[uuid.UUID]*devicetypes.CaniDeviceType{
				devAID: {ID: devAID, Name: "leaf-1", Interfaces: []devicetypes.InterfaceSpec{{ID: ifAID, Name: "eth0"}}},
				devBID: {ID: devBID, Name: "spine-1", Interfaces: []devicetypes.InterfaceSpec{{ID: ifBID, Name: "eth1"}}},
			},
			Cables: map[uuid.UUID]*devicetypes.CaniCableType{
				uuid.New(): {Slug: "qsfp", TerminationA: ifAID, TerminationB: ifBID},
			},
			Interfaces: map[uuid.UUID]*devicetypes.CaniInterface{
				ifAID: {ID: ifAID, Name: "eth0", DeviceID: devAID},
				ifBID: {ID: ifBID, Name: "eth1", DeviceID: devBID},
			},
		}

		out := captureStdout(t, func() { printRackCables(rack, inv, 0) })

		if !strings.Contains(out, "[qsfp] leaf-1:eth0 ══ spine-1:eth1") {
			t.Errorf("printRackCables() missing fully resolved cable; got:\n%s", out)
		}
	})

	t.Run("cables exist but none in this rack", func(t *testing.T) {
		inRackID := uuid.New()
		otherAID, otherBID := uuid.New(), uuid.New()
		ifAID, ifBID := uuid.New(), uuid.New()
		rack := &devicetypes.CaniRackType{Devices: []uuid.UUID{inRackID}}
		inv := &devicetypes.Inventory{
			Devices: map[uuid.UUID]*devicetypes.CaniDeviceType{
				inRackID: {ID: inRackID, Name: "in-rack"},
				otherAID: {ID: otherAID, Name: "other-a", Interfaces: []devicetypes.InterfaceSpec{{ID: ifAID, Name: "eth0"}}},
				otherBID: {ID: otherBID, Name: "other-b", Interfaces: []devicetypes.InterfaceSpec{{ID: ifBID, Name: "eth1"}}},
			},
			Cables: map[uuid.UUID]*devicetypes.CaniCableType{
				uuid.New(): {Slug: "qsfp", TerminationA: ifAID, TerminationB: ifBID},
			},
			Interfaces: map[uuid.UUID]*devicetypes.CaniInterface{
				ifAID: {ID: ifAID, Name: "eth0", DeviceID: otherAID},
				ifBID: {ID: ifBID, Name: "eth1", DeviceID: otherBID},
			},
		}

		out := captureStdout(t, func() { printRackCables(rack, inv, 0) })

		if strings.TrimSpace(out) != "" {
			t.Errorf("printRackCables() should print nothing when no cable is in rack; got:\n%s", out)
		}
	})
}

func TestGetDeviceName_NotFound(t *testing.T) {
	id := uuid.New()
	inv := &devicetypes.Inventory{Devices: map[uuid.UUID]*devicetypes.CaniDeviceType{}}

	got := getDeviceName(inv, id)

	if want := id.String()[:8]; got != want {
		t.Errorf("getDeviceName() = %q, want %q", got, want)
	}
}
