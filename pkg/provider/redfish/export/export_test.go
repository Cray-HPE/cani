package export

import (
	"encoding/json"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/Cray-HPE/cani/pkg/devicetypes"
	"github.com/google/uuid"
)

func TestExportWritesNodeAsServiceRoot(t *testing.T) {
	deviceID := uuid.MustParse("11111111-2222-3333-4444-555555555555")
	inventory := devicetypes.Inventory{Devices: map[uuid.UUID]*devicetypes.CaniDeviceType{
		deviceID: {
			ID:     deviceID,
			Name:   "node-01",
			Model:  "ProLiant DL325 Gen11",
			Vendor: "HPE",
			Type:   devicetypes.TypeNode,
		},
	}}

	output, err := captureStdout(t, func() error { return Export(inventory, false) })
	if err != nil {
		t.Fatalf("Export() error = %v, want nil", err)
	}
	roots := decodeServiceRoots(t, output)
	if len(roots) != 1 {
		t.Fatalf("decoded roots = %d, want 1", len(roots))
	}
	root := roots[0]
	assertField(t, "OdataID", root.OdataID, "/redfish/v1")
	assertField(t, "OdataType", root.OdataType, "#ServiceRoot.v1_13_0.ServiceRoot")
	assertField(t, "ID", root.ID, "RootService")
	assertField(t, "UUID", root.UUID, deviceID.String())
	assertField(t, "Product", root.Product, "ProLiant DL325 Gen11")
	assertField(t, "Vendor", root.Vendor, "HPE")
	assertField(t, "RedfishVersion", root.RedfishVersion, "1.13.0")
	if root.Oem.Hpe == nil {
		t.Fatal("Oem.Hpe = nil, want manager metadata")
	}
	if len(root.Oem.Hpe.Manager) != 1 {
		t.Fatalf("Manager entries = %d, want 1", len(root.Oem.Hpe.Manager))
	}
	manager := root.Oem.Hpe.Manager[0]
	assertField(t, "Manager.FQDN", manager.FQDN, "node-01-bmc.local")
	assertField(t, "Manager.HostName", manager.HostName, "node-01-bmc")
	assertField(t, "Manager.ManagerType", manager.ManagerType, "iLO 6")
}

func TestExportSkipsNilAndNonNodeDevices(t *testing.T) {
	nodeID := uuid.MustParse("aaaaaaaa-0000-0000-0000-000000000001")
	switchID := uuid.MustParse("bbbbbbbb-0000-0000-0000-000000000002")
	inventory := devicetypes.Inventory{Devices: map[uuid.UUID]*devicetypes.CaniDeviceType{
		nodeID: {
			ID:           nodeID,
			Name:         "node-02",
			Model:        "Node Model",
			Manufacturer: "HPE",
			Type:         devicetypes.TypeNode,
		},
		switchID: {
			ID:     switchID,
			Name:   "switch-01",
			Model:  "Switch Model",
			Vendor: "Aruba",
			Type:   devicetypes.TypeSwitch,
		},
		uuid.Nil: nil,
	}}

	output, err := captureStdout(t, func() error { return Export(inventory, false) })
	if err != nil {
		t.Fatalf("Export() error = %v, want nil", err)
	}
	roots := decodeServiceRoots(t, output)

	if len(roots) != 1 {
		t.Fatalf("decoded roots = %d, want 1", len(roots))
	}
	assertField(t, "UUID", roots[0].UUID, nodeID.String())
	assertField(t, "Product", roots[0].Product, "Node Model")
	assertField(t, "Vendor", roots[0].Vendor, "HPE")
}

func TestExportEmptyInventoryWritesNull(t *testing.T) {
	output, err := captureStdout(t, func() error { return Export(devicetypes.Inventory{}, false) })
	if err != nil {
		t.Fatalf("Export() error = %v, want nil", err)
	}
	if strings.TrimSpace(output) != "null" {
		t.Errorf("Export() output = %q, want null", output)
	}
	if roots := decodeServiceRoots(t, output); roots != nil {
		t.Fatalf("decoded roots = %+v, want nil", roots)
	}
}

func TestExportReturnsEncodeError(t *testing.T) {
	closedStdout, err := os.CreateTemp(t.TempDir(), "closed-stdout")
	if err != nil {
		t.Fatalf("CreateTemp() error = %v", err)
	}
	if err := closedStdout.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	originalStdout := os.Stdout
	os.Stdout = closedStdout
	t.Cleanup(func() { os.Stdout = originalStdout })
	inventory := devicetypes.Inventory{Devices: map[uuid.UUID]*devicetypes.CaniDeviceType{
		uuid.New(): {Name: "node-03", Type: devicetypes.TypeNode},
	}}

	err = Export(inventory, false)

	if err == nil {
		t.Fatal("Export() error = nil, want encoding error")
	}
	if !strings.Contains(err.Error(), "encoding Redfish ServiceRoots") {
		t.Errorf("Export() error = %q, want Redfish encoding context", err.Error())
	}
}

func TestExportDryRunWritesNoPayload(t *testing.T) {
	inventory := devicetypes.Inventory{Devices: map[uuid.UUID]*devicetypes.CaniDeviceType{
		uuid.New(): {Name: "node-dry", Type: devicetypes.TypeNode},
	}}

	output, err := captureStdout(t, func() error { return Export(inventory, true) })
	if err != nil {
		t.Fatalf("Export() dry-run error = %v, want nil", err)
	}
	if strings.TrimSpace(output) != "" {
		t.Errorf("Export() dry-run stdout = %q, want empty", output)
	}
}

func captureStdout(t *testing.T, run func() error) (string, error) {
	t.Helper()
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe() error = %v", err)
	}
	originalStdout := os.Stdout
	os.Stdout = writer
	t.Cleanup(func() {
		os.Stdout = originalStdout
		_ = reader.Close()
	})

	runErr := run()
	if err := writer.Close(); err != nil {
		t.Fatalf("stdout pipe close error = %v", err)
	}
	output, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("stdout pipe read error = %v", err)
	}
	return string(output), runErr
}

func decodeServiceRoots(t *testing.T, output string) []serviceRoot {
	t.Helper()
	var roots []serviceRoot
	if err := json.Unmarshal([]byte(output), &roots); err != nil {
		t.Fatalf("json.Unmarshal() error = %v for output %q", err, output)
	}
	return roots
}

func assertField(t *testing.T, name, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("%s = %q, want %q", name, got, want)
	}
}
