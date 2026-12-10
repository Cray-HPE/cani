package export

import (
	"bytes"
	"errors"
	"reflect"
	"testing"

	"github.com/Cray-HPE/cani/pkg/devicetypes"
	"github.com/google/uuid"
	"gopkg.in/yaml.v3"
)

type failingWriter struct{}

func (f failingWriter) Write([]byte) (int, error) {
	return 0, errors.New("write failed")
}

func TestExportMatchesOpenCHAMIFileFormat(t *testing.T) {
	inv := devicetypes.NewInventory()
	nodeID := uuid.New()
	bmcID := uuid.New()
	inv.Devices[nodeID] = deviceWithMeta(nodeID, "node", "node-fallback", map[string]any{
		"xname": "x3000c0s1b0n0",
		"mac":   "aa:bb:cc:dd:ee:01",
		"ip":    "10.1.0.1",
	})
	inv.Devices[bmcID] = deviceWithMeta(bmcID, "bmc", "bmc-fallback", map[string]any{
		"xname": "x3000c0s1b0",
		"mac":   "aa:bb:cc:dd:ee:ff",
		"ip":    "10.1.0.100",
	})

	output := exportToString(t, *inv)
	payload := decodePayload(t, output)

	assertEntries(t, "bmcs", payload.BMCs, []openChamiEntry{{
		Xname: "x3000c0s1b0",
		MAC:   "aa:bb:cc:dd:ee:ff",
		IP:    "10.1.0.100",
	}})
	assertEntries(t, "nodes", payload.Nodes, []openChamiEntry{{
		Xname: "x3000c0s1b0n0",
		MAC:   "aa:bb:cc:dd:ee:01",
		IP:    "10.1.0.1",
	}})
	assertOnlyOpenCHAMIEntryKeys(t, output)
}

func TestExportReadsTheXnameFromCSMAndBootMACAsMAC(t *testing.T) {
	inv := devicetypes.NewInventory()
	nodeID := uuid.New()
	inv.Devices[nodeID] = &devicetypes.CaniDeviceType{
		ID:   nodeID,
		Name: "node-fallback",
		Type: devicetypes.Type("node"),
		ObjectMeta: devicetypes.ObjectMeta{ProviderMetadata: map[string]any{
			"csm": map[string]any{
				"xname":   "x9000c1s0b0n0",
				"nid":     1000,
				"aliases": []string{"nid001000"},
			},
			"ochami": map[string]any{
				"ip":       "10.9.0.1",
				"boot_mac": "aa:bb:cc:dd:ee:09",
			},
		}},
	}

	output := exportToString(t, *inv)
	payload := decodePayload(t, output)

	assertEntries(t, "nodes", payload.Nodes, []openChamiEntry{{
		Xname: "x9000c1s0b0n0",
		MAC:   "aa:bb:cc:dd:ee:09",
		IP:    "10.9.0.1",
	}})
	assertOnlyOpenCHAMIEntryKeys(t, output)
}

func TestExportDoesNotReadNetworkFieldsFromCSM(t *testing.T) {
	inv := devicetypes.NewInventory()
	nodeID := uuid.New()
	inv.Devices[nodeID] = &devicetypes.CaniDeviceType{
		ID:   nodeID,
		Name: "node-stray",
		Type: devicetypes.Type("node"),
		ObjectMeta: devicetypes.ObjectMeta{ProviderMetadata: map[string]any{
			"csm": map[string]any{
				"xname":    "x9000c1s0b0n0",
				"ip":       "10.9.0.1",
				"mac":      "aa:bb:cc:dd:ee:08",
				"boot_mac": "aa:bb:cc:dd:ee:09",
			},
		}},
	}

	payload := decodePayload(t, exportToString(t, *inv))

	assertEntries(t, "nodes", payload.Nodes, []openChamiEntry{{Xname: "x9000c1s0b0n0"}})
}

func TestExportOchamiOverridesCsm(t *testing.T) {
	inv := devicetypes.NewInventory()
	nodeID := uuid.New()
	inv.Devices[nodeID] = &devicetypes.CaniDeviceType{
		ID:   nodeID,
		Name: "fallback",
		Type: devicetypes.Type("node"),
		ObjectMeta: devicetypes.ObjectMeta{ProviderMetadata: map[string]any{
			"csm": map[string]any{
				"xname":    "x9000c1s0b0n0",
				"ip":       "10.9.0.1",
				"boot_mac": "aa:bb:cc:dd:ee:09",
			},
			"ochami": map[string]any{
				"xname": "x9000c1s0b0n0-override",
				"ip":    "10.9.0.2",
				"mac":   "aa:bb:cc:dd:ee:10",
			},
		}},
	}

	payload := decodePayload(t, exportToString(t, *inv))

	assertEntries(t, "nodes", payload.Nodes, []openChamiEntry{{
		Xname: "x9000c1s0b0n0-override",
		MAC:   "aa:bb:cc:dd:ee:10",
		IP:    "10.9.0.2",
	}})
}

func TestExportFallbackToNameAndEmptyInventory(t *testing.T) {
	inv := devicetypes.NewInventory()
	nodeID := uuid.New()
	inv.Devices[nodeID] = deviceWithMeta(nodeID, "node", "my-node-name", map[string]any{
		"ip":  "10.0.0.1",
		"mac": "aa:bb:cc:dd:ee:11",
	})

	payload := decodePayload(t, exportToString(t, *inv))
	assertEntries(t, "nodes", payload.Nodes, []openChamiEntry{{
		Xname: "my-node-name",
		MAC:   "aa:bb:cc:dd:ee:11",
		IP:    "10.0.0.1",
	}})

	emptyPayload := decodePayload(t, exportToString(t, *devicetypes.NewInventory()))
	if len(emptyPayload.BMCs) != 0 || len(emptyPayload.Nodes) != 0 {
		t.Fatalf("empty payload = %+v, want no bmcs or nodes", emptyPayload)
	}
}

func TestExportSortingAndFiltering(t *testing.T) {
	inv := devicetypes.NewInventory()
	inv.Devices[uuid.Nil] = nil
	for _, xname := range []string{"x3000c0s3b0n0", "x3000c0s1b0n0", "x3000c0s2b0n0"} {
		id := uuid.New()
		inv.Devices[id] = deviceWithMeta(id, "node", "", map[string]any{"xname": xname})
	}
	for _, xname := range []string{"x3000c0s3b0", "x3000c0s1b0", "x3000c0s2b0"} {
		id := uuid.New()
		inv.Devices[id] = deviceWithMeta(id, "bmc", "", map[string]any{"xname": xname})
	}
	chassisID := uuid.New()
	inv.Devices[chassisID] = deviceWithMeta(chassisID, "chassis", "chassis-1", map[string]any{"xname": "x3000c0"})

	payload := decodePayload(t, exportToString(t, *inv))

	wantNodes := []openChamiEntry{{Xname: "x3000c0s1b0n0"}, {Xname: "x3000c0s2b0n0"}, {Xname: "x3000c0s3b0n0"}}
	wantBMCs := []openChamiEntry{{Xname: "x3000c0s1b0"}, {Xname: "x3000c0s2b0"}, {Xname: "x3000c0s3b0"}}
	assertEntries(t, "nodes", payload.Nodes, wantNodes)
	assertEntries(t, "bmcs", payload.BMCs, wantBMCs)
}

func TestExportReturnsWriteError(t *testing.T) {
	if err := Export(*devicetypes.NewInventory(), failingWriter{}); err == nil {
		t.Fatal("Export() error = nil, want write error")
	}
}

func deviceWithMeta(id uuid.UUID, deviceType, name string, meta map[string]any) *devicetypes.CaniDeviceType {
	return &devicetypes.CaniDeviceType{
		ID:   id,
		Name: name,
		Type: devicetypes.Type(deviceType),
		ObjectMeta: devicetypes.ObjectMeta{ProviderMetadata: map[string]any{
			"ochami": meta,
		}},
	}
}

func exportToString(t *testing.T, inv devicetypes.Inventory) string {
	t.Helper()
	var buf bytes.Buffer
	if err := Export(inv, &buf); err != nil {
		t.Fatalf("Export() error = %v", err)
	}
	return buf.String()
}

func decodePayload(t *testing.T, output string) openChamiPayload {
	t.Helper()
	var payload openChamiPayload
	if err := yaml.Unmarshal([]byte(output), &payload); err != nil {
		t.Fatalf("yaml.Unmarshal() error = %v for output:\n%s", err, output)
	}
	return payload
}

func assertEntries(t *testing.T, label string, got, want []openChamiEntry) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%s = %+v, want %+v", label, got, want)
	}
}

func assertOnlyOpenCHAMIEntryKeys(t *testing.T, output string) {
	t.Helper()
	var raw map[string][]map[string]any
	if err := yaml.Unmarshal([]byte(output), &raw); err != nil {
		t.Fatalf("yaml.Unmarshal(raw) error = %v for output:\n%s", err, output)
	}
	wantKeys := map[string]bool{"xname": true, "mac": true, "ip": true}
	for bucket, entries := range raw {
		for index, entry := range entries {
			for key := range entry {
				if !wantKeys[key] {
					t.Fatalf("%s[%d] has unexpected key %q in output:\n%s", bucket, index, key, output)
				}
			}
		}
	}
}
