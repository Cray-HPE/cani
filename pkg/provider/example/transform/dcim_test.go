package transform

import (
	"reflect"
	"testing"

	"github.com/Cray-HPE/cani/internal/config"
	"github.com/Cray-HPE/cani/pkg/devicetypes"
	import_ "github.com/Cray-HPE/cani/pkg/provider/example/import"
	"github.com/google/uuid"
)

func TestTransformDcim_Roles(t *testing.T) {
	data := &import_.DcimCSV{
		SectionDefaults: make(map[string]import_.DcimRecord),
		Roles: []import_.DcimRecord{
			{Section: "role", Name: "ComputeNode", ContentTypes: "dcim.device"},
			{Section: "role", Name: "Gateway", ContentTypes: "dcim.device,dcim.rack"},
		},
	}

	result, err := TransformDcim(devicetypes.Inventory{}, data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.Metadata == nil {
		t.Fatal("expected Metadata to be set")
	}
	if len(result.Metadata.Roles) != 2 {
		t.Errorf("expected 2 roles, got %d", len(result.Metadata.Roles))
	}
	if result.Metadata.Roles[0].Name != "ComputeNode" {
		t.Errorf("first role = %q, want %q", result.Metadata.Roles[0].Name, "ComputeNode")
	}
	if len(result.Metadata.Roles[1].ContentTypes) != 2 {
		t.Errorf("Gateway should have 2 content types, got %d", len(result.Metadata.Roles[1].ContentTypes))
	}
}

func TestTransformDcim_Statuses(t *testing.T) {
	data := &import_.DcimCSV{
		SectionDefaults: make(map[string]import_.DcimRecord),
		Statuses: []import_.DcimRecord{
			{Section: "status", Name: "Active", ContentTypes: "dcim.device"},
			{Section: "status", Name: "Planned", ContentTypes: "dcim.device,dcim.rack"},
		},
	}

	result, err := TransformDcim(devicetypes.Inventory{}, data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.Metadata == nil {
		t.Fatal("expected Metadata to be set from statuses alone")
	}
	if len(result.Metadata.Roles) != 0 {
		t.Errorf("expected 0 roles, got %d", len(result.Metadata.Roles))
	}
	if len(result.Metadata.Statuses) != 2 {
		t.Fatalf("expected 2 statuses, got %d", len(result.Metadata.Statuses))
	}
	if result.Metadata.Statuses[0].Name != "Active" {
		t.Errorf("first status = %q, want %q", result.Metadata.Statuses[0].Name, "Active")
	}
	if len(result.Metadata.Statuses[1].ContentTypes) != 2 {
		t.Errorf("Planned should have 2 content types, got %d", len(result.Metadata.Statuses[1].ContentTypes))
	}
}

func TestTransformDcim_RoleColorDescription(t *testing.T) {
	data := &import_.DcimCSV{
		SectionDefaults: make(map[string]import_.DcimRecord),
		Roles: []import_.DcimRecord{
			{Section: "role", Name: "ComputeNode", Color: "blue", Description: "GPU compute nodes"},
		},
	}
	result, err := TransformDcim(devicetypes.Inventory{}, data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Metadata.Roles) != 1 {
		t.Fatalf("expected 1 role, got %d", len(result.Metadata.Roles))
	}
	role := result.Metadata.Roles[0]
	if role.Color != "blue" {
		t.Errorf("role Color = %q, want %q", role.Color, "blue")
	}
	if role.Description != "GPU compute nodes" {
		t.Errorf("role Description = %q, want %q", role.Description, "GPU compute nodes")
	}
}

func TestTransformDcim_MetadataMissingName(t *testing.T) {
	data := &import_.DcimCSV{
		SectionDefaults: make(map[string]import_.DcimRecord),
		Statuses: []import_.DcimRecord{
			{Section: "status", ContentTypes: "dcim.device"},
		},
	}
	_, err := TransformDcim(devicetypes.Inventory{}, data)
	if err == nil || err.Error() != "transformMetadata: status record missing Name" {
		t.Fatalf("error = %v, want 'transformMetadata: status record missing Name'", err)
	}
}

func TestNormalizeContentType(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"rack", "dcim.rack"},
		{"device", "dcim.device"},
		{"interface", "dcim.interface"},
		{"prefix", "ipam.prefix"},
		{"vlan", "ipam.vlan"},
		{"dcim.device", "dcim.device"},
		{" Rack ", "dcim.rack"},
		{"", ""},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			if got := normalizeContentType(tt.in); got != tt.want {
				t.Errorf("normalizeContentType(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestValidateReferences(t *testing.T) {
	oldCfg := config.Cfg
	t.Cleanup(func() { config.Cfg = oldCfg })

	build := func() *devicetypes.TransformResult {
		return &devicetypes.TransformResult{
			Metadata: &devicetypes.InventoryMetadata{
				Roles:    []devicetypes.MetadataEntry{{Name: "ComputeNode"}},
				Statuses: []devicetypes.MetadataEntry{{Name: "Active"}},
			},
			Devices: map[uuid.UUID]*devicetypes.CaniDeviceType{
				uuid.New(): {Name: "good", ObjectMeta: devicetypes.ObjectMeta{Role: "ComputeNode", Status: "Active"}},
				uuid.New(): {Name: "bad", ObjectMeta: devicetypes.ObjectMeta{Role: "Nope", Status: "Active"}},
			},
		}
	}

	t.Run("warn only when not strict", func(t *testing.T) {
		config.Cfg = &config.Config{Strict: false}
		if err := validateReferences(build()); err != nil {
			t.Errorf("non-strict should not error, got %v", err)
		}
	})
	t.Run("error under strict", func(t *testing.T) {
		config.Cfg = &config.Config{Strict: true}
		if err := validateReferences(build()); err == nil {
			t.Error("strict should error on unknown reference")
		}
	})
	t.Run("nil metadata skips", func(t *testing.T) {
		config.Cfg = &config.Config{Strict: true}
		if err := validateReferences(&devicetypes.TransformResult{}); err != nil {
			t.Errorf("nil metadata should skip, got %v", err)
		}
	})
	t.Run("empty catalog allows any reference", func(t *testing.T) {
		config.Cfg = &config.Config{Strict: true}
		result := &devicetypes.TransformResult{
			Metadata: &devicetypes.InventoryMetadata{},
			Devices: map[uuid.UUID]*devicetypes.CaniDeviceType{
				uuid.New(): {Name: "x", ObjectMeta: devicetypes.ObjectMeta{Role: "Anything", Status: "Whatever"}},
			},
		}
		if err := validateReferences(result); err != nil {
			t.Errorf("empty catalog should allow any reference, got %v", err)
		}
	})
}

func TestTransformDcim_Racks(t *testing.T) {
	data := &import_.DcimCSV{
		SectionDefaults: make(map[string]import_.DcimRecord),
		Racks: []import_.DcimRecord{
			{Section: "rack", PartNumber: "hpe-48u-800mmx1200mm-g2-enterprise-shock-rack", Name: "x3701", Qty: 1, Status: "Available"},
			{Section: "rack", PartNumber: "hpe-48u-800mmx1200mm-g2-enterprise-shock-rack", Name: "x3702", Qty: 1, Status: "Available"},
		},
	}

	result, err := TransformDcim(devicetypes.Inventory{}, data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(result.Racks) != 2 {
		t.Fatalf("expected 2 racks, got %d", len(result.Racks))
	}

	names := make(map[string]bool)
	for _, rack := range result.Racks {
		names[rack.Name] = true
		if rack.Status != "Available" {
			t.Errorf("rack %q Status = %q, want %q", rack.Name, rack.Status, "Available")
		}
		if rack.UHeight < 1 {
			t.Errorf("rack %q UHeight = %d, want > 0", rack.Name, rack.UHeight)
		}
	}
	if !names["x3701"] || !names["x3702"] {
		t.Errorf("expected racks x3701 and x3702, got %v", names)
	}
}

func TestTransformDcim_Devices(t *testing.T) {
	data := &import_.DcimCSV{
		SectionDefaults: make(map[string]import_.DcimRecord),
		Racks: []import_.DcimRecord{
			{Section: "rack", PartNumber: "hpe-48u-800mmx1200mm-g2-enterprise-shock-rack", Name: "x3701", Qty: 1, Status: "Available"},
		},
		Devices: []import_.DcimRecord{
			{Section: "device", PartNumber: "hpe-xd670", Name: "GH-x3701u34", Qty: 1, Rack: "x3701", Position: 34, Face: "front", Role: "ComputeNode", Status: "Active", Serial: "ABC123"},
		},
	}

	result, err := TransformDcim(devicetypes.Inventory{}, data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(result.Devices) != 1 {
		t.Fatalf("expected 1 device, got %d", len(result.Devices))
	}

	for _, dev := range result.Devices {
		if dev.Name != "GH-x3701u34" {
			t.Errorf("Name = %q, want %q", dev.Name, "GH-x3701u34")
		}
		if dev.Role != "ComputeNode" {
			t.Errorf("Role = %q, want %q", dev.Role, "ComputeNode")
		}
		if dev.Status != "Active" {
			t.Errorf("Status = %q, want %q", dev.Status, "Active")
		}
		if dev.Serial != "ABC123" {
			t.Errorf("Serial = %q, want %q", dev.Serial, "ABC123")
		}
		if dev.RackPosition != 34 {
			t.Errorf("RackPosition = %d, want %d", dev.RackPosition, 34)
		}
		if dev.Face != "front" {
			t.Errorf("Face = %q, want %q", dev.Face, "front")
		}
		if dev.Parent == uuid.Nil {
			t.Error("expected Parent to be set to rack UUID")
		}
	}
}

func TestTransformDcim_DeviceUnknownRack(t *testing.T) {
	data := &import_.DcimCSV{
		SectionDefaults: make(map[string]import_.DcimRecord),
		Devices: []import_.DcimRecord{
			{Section: "device", PartNumber: "hpe-xd670", Name: "node1", Qty: 1, Rack: "nonexistent"},
		},
	}

	_, err := TransformDcim(devicetypes.Inventory{}, data)
	if err == nil {
		t.Fatal("expected error for unknown rack reference")
	}
}

func TestTransformDcim_InterfaceMAC(t *testing.T) {
	data := &import_.DcimCSV{
		SectionDefaults: make(map[string]import_.DcimRecord),
		Racks: []import_.DcimRecord{
			{Section: "rack", PartNumber: "hpe-48u-800mmx1200mm-g2-enterprise-shock-rack", Name: "x3701", Qty: 1, Status: "Available"},
		},
		Devices: []import_.DcimRecord{
			{Section: "device", PartNumber: "hpe-xd670", Name: "GH-x3701u34", Qty: 1, Rack: "x3701", Position: 34, Face: "front", Role: "ComputeNode", Status: "Active"},
			{Section: "device", PartNumber: "hpe-xd670", Name: "GH-x3701u26", Qty: 1, Rack: "x3701", Position: 26, Face: "front", Role: "ComputeNode", Status: "Active"},
		},
		Interfaces: []import_.DcimRecord{
			// Hyphen form must be normalized to lowercase colon form.
			{Section: "interface", Device: "GH-x3701u34", Name: "iLO", MacAddress: "AA-BB-CC-DD-EE-01"},
		},
	}

	result, err := TransformDcim(devicetypes.Inventory{}, data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	macFor := func(devName string) string {
		for _, d := range result.Devices {
			if d.Name != devName {
				continue
			}
			for _, ifc := range d.Interfaces {
				if ifc.Name == "iLO" {
					return ifc.MacAddress
				}
			}
		}
		return "<not found>"
	}

	if got := macFor("GH-x3701u34"); got != "aa:bb:cc:dd:ee:01" {
		t.Errorf("GH-x3701u34 iLO MAC = %q, want %q", got, "aa:bb:cc:dd:ee:01")
	}

	// Slice-clone isolation: setting MAC on one device of a type must not
	// leak into another device sharing the same device-type template.
	if got := macFor("GH-x3701u26"); got != "" {
		t.Errorf("GH-x3701u26 iLO MAC = %q, want empty (per-device isolation)", got)
	}
}

func TestTransformDcim_InterfaceMACUnknownTarget(t *testing.T) {
	data := &import_.DcimCSV{
		SectionDefaults: make(map[string]import_.DcimRecord),
		Racks: []import_.DcimRecord{
			{Section: "rack", PartNumber: "hpe-48u-800mmx1200mm-g2-enterprise-shock-rack", Name: "x3701", Qty: 1, Status: "Available"},
		},
		Devices: []import_.DcimRecord{
			{Section: "device", PartNumber: "hpe-xd670", Name: "GH-x3701u34", Qty: 1, Rack: "x3701", Position: 34, Face: "front", Role: "ComputeNode", Status: "Active"},
		},
		Interfaces: []import_.DcimRecord{
			// Unknown interface name -> warn + skip, not a hard error.
			{Section: "interface", Device: "GH-x3701u34", Name: "does-not-exist", MacAddress: "aa:bb:cc:dd:ee:ff"},
		},
	}

	if _, err := TransformDcim(devicetypes.Inventory{}, data); err != nil {
		t.Fatalf("unknown interface target should be skipped, got error: %v", err)
	}
}

func TestTransformDcim_InterfaceMACExistingDevice(t *testing.T) {
	inv := *devicetypes.NewInventory()
	devID := uuid.New()
	inv.Devices[devID] = &devicetypes.CaniDeviceType{
		ID:         devID,
		Name:       "node-existing",
		Interfaces: []devicetypes.InterfaceSpec{{Name: "iLO"}},
	}

	data := &import_.DcimCSV{
		SectionDefaults: make(map[string]import_.DcimRecord),
		Interfaces: []import_.DcimRecord{
			{Section: "interface", Device: "node-existing", Name: "iLO", MacAddress: "AA-BB-CC-DD-EE-09"},
		},
	}

	if _, err := TransformDcim(inv, data); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := inv.Devices[devID].Interfaces[0].MacAddress; got != "aa:bb:cc:dd:ee:09" {
		t.Errorf("existing device iLO MAC = %q, want %q", got, "aa:bb:cc:dd:ee:09")
	}
}

func TestTransformDcim_Modules(t *testing.T) {
	data := &import_.DcimCSV{
		SectionDefaults: make(map[string]import_.DcimRecord),
		Racks: []import_.DcimRecord{
			{Section: "rack", PartNumber: "hpe-48u-800mmx1200mm-g2-enterprise-shock-rack", Name: "x3701", Qty: 1, Status: "Available"},
			{Section: "rack", PartNumber: "hpe-48u-800mmx1200mm-g2-enterprise-shock-rack", Name: "x3507", Qty: 1, Status: "Available"},
		},
		Devices: []import_.DcimRecord{
			{Section: "device", PartNumber: "hpe-xd670", Name: "GH-x3701u34", Qty: 1, Rack: "x3701", Position: 34, Face: "front"},
			{Section: "device", PartNumber: "hpe-proliant-dl380-gen11-8sff", Name: "SERV-x3507u21", Qty: 1, Rack: "x3507", Position: 21, Face: "front"},
		},
		Modules: []import_.DcimRecord{
			{Section: "module", PartNumber: "nvidia-h100-sxm-gpu", Qty: 1, Device: "GH-x3701u34", Bay: "GPU0"},
			{Section: "module", PartNumber: "nvidia-connectx-6-dx-100gbe-2p-qsfp28", Qty: 1, Device: "SERV-x3507u21", Bay: "PCIe5"},
		},
	}

	result, err := TransformDcim(devicetypes.Inventory{}, data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(result.Modules) != 2 {
		t.Fatalf("expected 2 modules, got %d", len(result.Modules))
	}

	modsByDevice := make(map[uuid.UUID]*devicetypes.CaniModuleType)
	for _, mod := range result.Modules {
		if mod.ParentDevice == uuid.Nil {
			t.Error("expected ParentDevice to be set")
		}
		modsByDevice[mod.ParentDevice] = mod
	}

	deviceIDs := make(map[string]uuid.UUID)
	for id, dev := range result.Devices {
		deviceIDs[dev.Name] = id
	}

	gpuMod := modsByDevice[deviceIDs["GH-x3701u34"]]
	if gpuMod == nil {
		t.Fatal("expected GPU module for GH-x3701u34")
	}
	if gpuMod.ModuleBayName != "GPU 0" {
		t.Errorf("GPU ModuleBayName = %q, want %q", gpuMod.ModuleBayName, "GPU 0")
	}
	if gpuMod.Name != "gpu-GH-x3701u34-GPU 0" {
		t.Errorf("GPU Name = %q, want %q", gpuMod.Name, "gpu-GH-x3701u34-GPU 0")
	}

	nicMod := modsByDevice[deviceIDs["SERV-x3507u21"]]
	if nicMod == nil {
		t.Fatal("expected ConnectX-6 module for SERV-x3507u21")
	}
	if nicMod.ModuleBayName != "PCIe5" {
		t.Errorf("NIC ModuleBayName = %q, want %q", nicMod.ModuleBayName, "PCIe5")
	}
	if nicMod.Name != "CX6-SERV-x3507u21" {
		t.Errorf("NIC Name = %q, want %q", nicMod.Name, "CX6-SERV-x3507u21")
	}
}

func TestTransformDcim_ManualParity(t *testing.T) {
	data := &import_.DcimCSV{
		Defaults:        import_.DcimRecord{Section: "_defaults", Status: "Active"},
		SectionDefaults: make(map[string]import_.DcimRecord),
		Racks: []import_.DcimRecord{
			{Section: "rack", PartNumber: "hpe-48u-800mmx1200mm-g2-enterprise-shock-rack", Name: "x3701", Qty: 1, Status: "Available"},
			{Section: "rack", PartNumber: "hpe-48u-800mmx1200mm-g2-enterprise-shock-rack", Name: "x3507", Qty: 1, Status: "Available"},
		},
		Devices: []import_.DcimRecord{
			{Section: "device", PartNumber: "hpe-xd670", Name: "GH-x3701u34", Qty: 1, Rack: "x3701", Position: 34, Face: "front", Role: "ComputeNode"},
			{Section: "device", PartNumber: "hpe-proliant-dl380-gen11-8sff", Name: "SERV-x3507u21", Qty: 1, Rack: "x3507", Position: 21, Face: "front", Role: "ServiceNode"},
		},
		Modules: []import_.DcimRecord{
			{Section: "module", PartNumber: "nvidia-h100-sxm-gpu", Qty: 1, Device: "GH-x3701u34", Bay: "GPU0"},
			{Section: "module", PartNumber: "nvidia-connectx-6-dx-100gbe-2p-qsfp28", Qty: 1, Device: "SERV-x3507u21", Bay: "PCIe5"},
		},
	}

	imported, err := TransformDcim(devicetypes.Inventory{}, data)
	if err != nil {
		t.Fatalf("unexpected import error: %v", err)
	}

	manual := buildManualParityResult(t)

	importedSnapshot := normalizeDcimParity(imported)
	manualSnapshot := normalizeDcimParity(manual)
	if !reflect.DeepEqual(importedSnapshot, manualSnapshot) {
		t.Fatalf("import/manual parity mismatch\nimported: %#v\nmanual: %#v", importedSnapshot, manualSnapshot)
	}
}

type dcimParitySnapshot struct {
	Racks   map[string]rackParitySnapshot
	Devices map[string]deviceParitySnapshot
	Modules map[string]moduleParitySnapshot
}

type rackParitySnapshot struct {
	Slug    string
	Status  string
	UHeight int
}

type deviceParitySnapshot struct {
	Slug        string
	Rack        string
	RackPos     int
	Face        string
	Role        string
	Status      string
	UHeight     int
	IsFullDepth bool
}

type moduleParitySnapshot struct {
	Slug         string
	ParentDevice string
	ModuleBay    string
	Status       string
}

func buildManualParityResult(t *testing.T) *devicetypes.TransformResult {
	t.Helper()

	rack3701, err := devicetypes.NewRackFromSlug("hpe-48u-800mmx1200mm-g2-enterprise-shock-rack")
	if err != nil {
		t.Fatalf("NewRackFromSlug x3701: %v", err)
	}
	rack3701.Name = "x3701"
	rack3701.Status = "Available"

	rack3507, err := devicetypes.NewRackFromSlug("hpe-48u-800mmx1200mm-g2-enterprise-shock-rack")
	if err != nil {
		t.Fatalf("NewRackFromSlug x3507: %v", err)
	}
	rack3507.Name = "x3507"
	rack3507.Status = "Available"

	deviceGPU, err := devicetypes.NewDeviceFromSlug("hpe-xd670")
	if err != nil {
		t.Fatalf("NewDeviceFromSlug hpe-xd670: %v", err)
	}
	deviceGPU.Name = "GH-x3701u34"
	deviceGPU.Status = "Active"
	deviceGPU.Role = "ComputeNode"
	deviceGPU.Rack = rack3701.ID
	deviceGPU.Parent = rack3701.ID
	deviceGPU.RackPosition = 34
	deviceGPU.Face = devicetypes.FaceFront
	rack3701.Devices = append(rack3701.Devices, deviceGPU.ID)
	rack3701.PlaceDevice(deviceGPU.ID, deviceGPU.RackPosition, deviceGPU.UHeight, deviceGPU.Face, deviceGPU.IsFullDepth)

	deviceService, err := devicetypes.NewDeviceFromSlug("hpe-proliant-dl380-gen11-8sff")
	if err != nil {
		t.Fatalf("NewDeviceFromSlug hpe-proliant-dl380-gen11-8sff: %v", err)
	}
	deviceService.Name = "SERV-x3507u21"
	deviceService.Status = "Active"
	deviceService.Role = "ServiceNode"
	deviceService.Rack = rack3507.ID
	deviceService.Parent = rack3507.ID
	deviceService.RackPosition = 21
	deviceService.Face = devicetypes.FaceFront
	rack3507.Devices = append(rack3507.Devices, deviceService.ID)
	rack3507.PlaceDevice(deviceService.ID, deviceService.RackPosition, deviceService.UHeight, deviceService.Face, deviceService.IsFullDepth)

	gpuModule, err := devicetypes.NewModuleFromSlug("nvidia-h100-sxm-gpu")
	if err != nil {
		t.Fatalf("NewModuleFromSlug nvidia-h100-sxm-gpu: %v", err)
	}
	gpuModule.Name = "gpu-GH-x3701u34-GPU 0"
	gpuModule.ParentDevice = deviceGPU.ID
	gpuModule.ModuleBayName = "GPU 0"
	gpuModule.Status = "Active"

	nicModule, err := devicetypes.NewModuleFromSlug("nvidia-connectx-6-dx-100gbe-2p-qsfp28")
	if err != nil {
		t.Fatalf("NewModuleFromSlug nvidia-connectx-6-dx-100gbe-2p-qsfp28: %v", err)
	}
	nicModule.Name = "CX6-SERV-x3507u21"
	nicModule.ParentDevice = deviceService.ID
	nicModule.ModuleBayName = "PCIe5"
	nicModule.Status = "Active"

	return &devicetypes.TransformResult{
		Racks: map[uuid.UUID]*devicetypes.CaniRackType{
			rack3701.ID: rack3701,
			rack3507.ID: rack3507,
		},
		Devices: map[uuid.UUID]*devicetypes.CaniDeviceType{
			deviceGPU.ID:     deviceGPU,
			deviceService.ID: deviceService,
		},
		Modules: map[uuid.UUID]*devicetypes.CaniModuleType{
			gpuModule.ID: gpuModule,
			nicModule.ID: nicModule,
		},
	}
}

func normalizeDcimParity(result *devicetypes.TransformResult) dcimParitySnapshot {
	snapshot := dcimParitySnapshot{
		Racks:   make(map[string]rackParitySnapshot),
		Devices: make(map[string]deviceParitySnapshot),
		Modules: make(map[string]moduleParitySnapshot),
	}

	rackNames := make(map[uuid.UUID]string, len(result.Racks))
	for id, rack := range result.Racks {
		if rack == nil {
			continue
		}
		rackNames[id] = rack.Name
		snapshot.Racks[rack.Name] = rackParitySnapshot{
			Slug:    rack.Slug,
			Status:  rack.Status,
			UHeight: rack.UHeight,
		}
	}

	deviceNames := make(map[uuid.UUID]string, len(result.Devices))
	for id, dev := range result.Devices {
		if dev == nil {
			continue
		}
		deviceNames[id] = dev.Name
		snapshot.Devices[dev.Name] = deviceParitySnapshot{
			Slug:        dev.Slug,
			Rack:        rackNames[dev.Rack],
			RackPos:     dev.RackPosition,
			Face:        dev.Face,
			Role:        dev.Role,
			Status:      dev.Status,
			UHeight:     dev.UHeight,
			IsFullDepth: dev.IsFullDepth,
		}
	}

	for _, mod := range result.Modules {
		if mod == nil {
			continue
		}
		snapshot.Modules[mod.Name] = moduleParitySnapshot{
			Slug:         mod.Slug,
			ParentDevice: deviceNames[mod.ParentDevice],
			ModuleBay:    mod.ModuleBayName,
			Status:       mod.Status,
		}
	}

	return snapshot
}

func TestTransformDcim_Defaults(t *testing.T) {
	data := &import_.DcimCSV{
		Defaults:        import_.DcimRecord{Section: "_defaults", Status: "Active"},
		SectionDefaults: make(map[string]import_.DcimRecord),
		Racks: []import_.DcimRecord{
			{Section: "rack", PartNumber: "hpe-48u-800mmx1200mm-g2-enterprise-shock-rack", Name: "x3701", Qty: 1},
		},
		Devices: []import_.DcimRecord{
			{Section: "device", PartNumber: "hpe-xd670", Name: "node1", Qty: 1, Rack: "x3701", Position: 10, Face: "front"},
		},
	}

	result, err := TransformDcim(devicetypes.Inventory{}, data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Rack should inherit Active status from defaults
	for _, rack := range result.Racks {
		if rack.Status != "Active" {
			t.Errorf("rack Status = %q, want %q (from defaults)", rack.Status, "Active")
		}
	}

	// Device should inherit Active status from defaults
	for _, dev := range result.Devices {
		if dev.Status != "Active" {
			t.Errorf("device Status = %q, want %q (from defaults)", dev.Status, "Active")
		}
	}
}

func TestTransformDcim_RackQtyMultiple(t *testing.T) {
	data := &import_.DcimCSV{
		SectionDefaults: make(map[string]import_.DcimRecord),
		Racks: []import_.DcimRecord{
			{Section: "rack", PartNumber: "hpe-48u-800mmx1200mm-g2-enterprise-shock-rack", Name: "rack", Qty: 3, Status: "Available"},
		},
	}

	result, err := TransformDcim(devicetypes.Inventory{}, data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(result.Racks) != 3 {
		t.Fatalf("expected 3 racks, got %d", len(result.Racks))
	}

	names := make(map[string]bool)
	for _, rack := range result.Racks {
		names[rack.Name] = true
	}
	for _, expected := range []string{"rack-1", "rack-2", "rack-3"} {
		if !names[expected] {
			t.Errorf("expected rack %q, not found in %v", expected, names)
		}
	}
}

func TestTransformDcim_EmptyData(t *testing.T) {
	data := &import_.DcimCSV{
		SectionDefaults: make(map[string]import_.DcimRecord),
	}

	result, err := TransformDcim(devicetypes.Inventory{}, data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(result.Racks) != 0 {
		t.Errorf("expected 0 racks, got %d", len(result.Racks))
	}
	if len(result.Devices) != 0 {
		t.Errorf("expected 0 devices, got %d", len(result.Devices))
	}
}

// --- Location tests ---

func TestTransformDcim_Locations(t *testing.T) {
	data := &import_.DcimCSV{
		SectionDefaults: make(map[string]import_.DcimRecord),
		Locations: []import_.DcimRecord{
			{Section: "location", Name: "dc1", Role: "dc", ContentTypes: "dcim.rack, dcim.device"},
			{Section: "location", Name: "row-a", Role: "section", Location: "dc1"},
		},
	}

	result, err := TransformDcim(devicetypes.Inventory{}, data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(result.Locations) != 2 {
		t.Fatalf("expected 2 locations, got %d", len(result.Locations))
	}

	byName := make(map[string]*devicetypes.CaniLocationType)
	for _, loc := range result.Locations {
		byName[loc.Name] = loc
	}

	dc := byName["dc1"]
	if dc == nil {
		t.Fatal("expected location dc1 to be created")
	}
	if dc.LocationType != "dc" {
		t.Errorf("dc1 LocationType = %q, want %q", dc.LocationType, "dc")
	}
	if len(dc.ContentTypes) != 2 {
		t.Errorf("dc1 ContentTypes = %d, want 2", len(dc.ContentTypes))
	}
	if dc.Parent != uuid.Nil {
		t.Errorf("dc1 Parent = %v, want Nil (top-level)", dc.Parent)
	}

	row := byName["row-a"]
	if row == nil {
		t.Fatal("expected location row-a to be created")
	}
	if row.Parent != dc.ID {
		t.Errorf("row-a Parent = %v, want %v (dc1)", row.Parent, dc.ID)
	}
}

func TestTransformDcim_LocationParentFromInventory(t *testing.T) {
	inv := devicetypes.NewInventory()
	existingID := uuid.New()
	inv.Locations[existingID] = &devicetypes.CaniLocationType{ID: existingID, Name: "dc-existing", LocationType: "dc"}

	data := &import_.DcimCSV{
		SectionDefaults: make(map[string]import_.DcimRecord),
		Locations: []import_.DcimRecord{
			{Section: "location", Name: "row-b", Role: "section", Location: "dc-existing"},
		},
	}

	result, err := TransformDcim(*inv, data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var row *devicetypes.CaniLocationType
	for _, loc := range result.Locations {
		if loc.Name == "row-b" {
			row = loc
		}
	}
	if row == nil {
		t.Fatal("expected location row-b to be created")
	}
	if row.Parent != existingID {
		t.Errorf("row-b Parent = %v, want %v (resolved from existing inventory)", row.Parent, existingID)
	}
}

func TestTransformDcim_LocationErrors(t *testing.T) {
	tests := []struct {
		name string
		loc  import_.DcimRecord
	}{
		{"missing name", import_.DcimRecord{Section: "location", Role: "dc"}},
		{"missing location type", import_.DcimRecord{Section: "location", Name: "dc1"}},
		{"unknown parent", import_.DcimRecord{Section: "location", Name: "row-a", Role: "section", Location: "ghost-dc"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := &import_.DcimCSV{
				SectionDefaults: make(map[string]import_.DcimRecord),
				Locations:       []import_.DcimRecord{tt.loc},
			}
			if _, err := TransformDcim(*devicetypes.NewInventory(), data); err == nil {
				t.Fatalf("expected error for %s location row", tt.name)
			}
		})
	}
}

func TestTransformDcim_LocationTypeColumn(t *testing.T) {
	data := &import_.DcimCSV{
		SectionDefaults: make(map[string]import_.DcimRecord),
		Locations: []import_.DcimRecord{
			{Section: "location", Name: "dc1", LocationType: "dc"},
			{Section: "location", Name: "row-a", LocationType: "section", Role: "ComputeNode", Location: "dc1"},
		},
	}
	result, err := TransformDcim(*devicetypes.NewInventory(), data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	byName := map[string]string{}
	for _, loc := range result.Locations {
		byName[loc.Name] = loc.LocationType
	}
	if byName["dc1"] != "dc" {
		t.Errorf("dc1 LocationType = %q, want %q", byName["dc1"], "dc")
	}
	if byName["row-a"] != "section" {
		t.Errorf("row-a LocationType = %q, want %q (explicit column wins over Role)", byName["row-a"], "section")
	}
}

func TestTransformDcim_DoesNotPolluteInventory(t *testing.T) {
	inv := *devicetypes.NewInventory()
	data := &import_.DcimCSV{
		SectionDefaults: make(map[string]import_.DcimRecord),
		Racks: []import_.DcimRecord{
			{Section: "rack", PartNumber: "hpe-48u-800mmx1200mm-g2-enterprise-shock-rack", Name: "x3701", Qty: 1, Status: "Available"},
		},
		Devices: []import_.DcimRecord{
			{Section: "device", PartNumber: "hpe-xd670", Name: "GH-x3701u34", Qty: 1, Rack: "x3701", Position: 34},
		},
	}
	result, err := TransformDcim(inv, data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Racks) != 1 || len(result.Devices) != 1 {
		t.Fatalf("expected 1 rack and 1 device in result, got %d racks %d devices", len(result.Racks), len(result.Devices))
	}
	if len(inv.Racks) != 0 {
		t.Errorf("caller inventory Racks polluted: %d, want 0", len(inv.Racks))
	}
	if len(inv.Devices) != 0 {
		t.Errorf("caller inventory Devices polluted: %d, want 0", len(inv.Devices))
	}
}

func TestTransformDcim_RackWithLocation(t *testing.T) {
	data := &import_.DcimCSV{
		SectionDefaults: make(map[string]import_.DcimRecord),
		Locations: []import_.DcimRecord{
			{Section: "location", Name: "dc1", Role: "dc"},
		},
		Racks: []import_.DcimRecord{
			{Section: "rack", PartNumber: "hpe-48u-800mmx1200mm-g2-enterprise-shock-rack", Name: "x3701", Qty: 1, Location: "dc1", Status: "Available"},
		},
	}

	result, err := TransformDcim(*devicetypes.NewInventory(), data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var locID uuid.UUID
	for id, loc := range result.Locations {
		if loc.Name == "dc1" {
			locID = id
		}
	}
	if locID == uuid.Nil {
		t.Fatal("expected location dc1 to be created")
	}

	var rack *devicetypes.CaniRackType
	for _, r := range result.Racks {
		rack = r
	}
	if rack == nil {
		t.Fatal("expected rack to be created")
	}
	if rack.Location != locID {
		t.Errorf("rack Location = %v, want %v (dc1)", rack.Location, locID)
	}
}

// --- Connection tests ---

func TestTransformDcim_Connections(t *testing.T) {
	data := &import_.DcimCSV{
		SectionDefaults: make(map[string]import_.DcimRecord),
		Devices: []import_.DcimRecord{
			{Section: "device", PartNumber: "hpe-xd670", Name: "node-a", Qty: 1},
			{Section: "device", PartNumber: "hpe-xd670", Name: "node-b", Qty: 1},
		},
		Connections: []import_.DcimRecord{
			{Section: "connection", ADevice: "node-a", APort: "eth0", BDevice: "node-b", BPort: "eth0",
				PartNumber: "cat6", Color: "blue", Length: "5", LengthUnit: "m", Status: "Connected"},
		},
	}

	result, err := TransformDcim(*devicetypes.NewInventory(), data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(result.Cables) != 1 {
		t.Fatalf("expected 1 cable, got %d", len(result.Cables))
	}

	deviceIDs := make(map[string]uuid.UUID)
	for id, dev := range result.Devices {
		deviceIDs[dev.Name] = id
	}

	var cable *devicetypes.CaniCableType
	for _, c := range result.Cables {
		cable = c
	}
	if cable.TerminationADevice != deviceIDs["node-a"] {
		t.Errorf("TerminationADevice = %v, want %v (node-a)", cable.TerminationADevice, deviceIDs["node-a"])
	}
	if cable.TerminationBDevice != deviceIDs["node-b"] {
		t.Errorf("TerminationBDevice = %v, want %v (node-b)", cable.TerminationBDevice, deviceIDs["node-b"])
	}
	if cable.TerminationAPort != "eth0" {
		t.Errorf("TerminationAPort = %q, want %q", cable.TerminationAPort, "eth0")
	}
	if cable.Slug != "cat6" {
		t.Errorf("cable Slug = %q, want %q", cable.Slug, "cat6")
	}
	if cable.Color != "blue" {
		t.Errorf("cable Color = %q, want %q", cable.Color, "blue")
	}
	if cable.Length == nil || *cable.Length != 5 {
		t.Errorf("cable Length = %v, want 5", cable.Length)
	}
	if cable.LengthUnit != "m" {
		t.Errorf("cable LengthUnit = %q, want %q", cable.LengthUnit, "m")
	}
}

func TestTransformDcim_ConnectionDefaults(t *testing.T) {
	data := &import_.DcimCSV{
		SectionDefaults: map[string]import_.DcimRecord{
			"connection": {Section: "connection", Color: "green", LengthUnit: "ft", Status: "Planned"},
		},
		Devices: []import_.DcimRecord{
			{Section: "device", PartNumber: "hpe-xd670", Name: "node-a", Qty: 1},
			{Section: "device", PartNumber: "hpe-xd670", Name: "node-b", Qty: 1},
		},
		Connections: []import_.DcimRecord{
			{Section: "connection", ADevice: "node-a", APort: "eth0", BDevice: "node-b", BPort: "eth0", PartNumber: "cat6"},
		},
	}

	result, err := TransformDcim(*devicetypes.NewInventory(), data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(result.Cables) != 1 {
		t.Fatalf("expected 1 cable, got %d", len(result.Cables))
	}

	var cable *devicetypes.CaniCableType
	for _, c := range result.Cables {
		cable = c
	}
	if cable.Color != "green" {
		t.Errorf("cable Color = %q, want %q (from section defaults)", cable.Color, "green")
	}
	if cable.LengthUnit != "ft" {
		t.Errorf("cable LengthUnit = %q, want %q (from section defaults)", cable.LengthUnit, "ft")
	}
	if cable.Status != "Planned" {
		t.Errorf("cable Status = %q, want %q (from section defaults)", cable.Status, "Planned")
	}
}

func TestTransformDcim_ConnectionUnknownDevice(t *testing.T) {
	data := &import_.DcimCSV{
		SectionDefaults: make(map[string]import_.DcimRecord),
		Devices: []import_.DcimRecord{
			{Section: "device", PartNumber: "hpe-xd670", Name: "node-a", Qty: 1},
		},
		Connections: []import_.DcimRecord{
			{Section: "connection", ADevice: "node-a", APort: "eth0", BDevice: "ghost", BPort: "eth0"},
		},
	}
	if _, err := TransformDcim(*devicetypes.NewInventory(), data); err == nil {
		t.Fatal("expected error when all connections fail to resolve")
	}
}

func TestTransformDcim_RoleMissingName(t *testing.T) {
	data := &import_.DcimCSV{
		SectionDefaults: make(map[string]import_.DcimRecord),
		Roles: []import_.DcimRecord{
			{Section: "role", ContentTypes: "dcim.device"},
		},
	}
	if _, err := TransformDcim(*devicetypes.NewInventory(), data); err == nil {
		t.Fatal("expected error for role missing Name")
	}
}

func TestTransformDcim_RackByPartNumber(t *testing.T) {
	data := &import_.DcimCSV{
		SectionDefaults: make(map[string]import_.DcimRecord),
		Racks: []import_.DcimRecord{
			{Section: "rack", PartNumber: "P9K58A", Name: "x4000", Qty: 1, Status: "Available"},
		},
	}
	result, err := TransformDcim(*devicetypes.NewInventory(), data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Racks) != 1 {
		t.Fatalf("expected 1 rack, got %d", len(result.Racks))
	}
	for _, rack := range result.Racks {
		if rack.UHeight < 1 {
			t.Errorf("rack UHeight = %d, want > 0 (resolved by part number)", rack.UHeight)
		}
	}
}

func TestTransformDcim_RackMissingPartNumber(t *testing.T) {
	data := &import_.DcimCSV{
		SectionDefaults: make(map[string]import_.DcimRecord),
		Racks: []import_.DcimRecord{
			{Section: "rack", Name: "x4000", Qty: 1},
		},
	}
	if _, err := TransformDcim(*devicetypes.NewInventory(), data); err == nil {
		t.Fatal("expected error for rack missing PartNumber")
	}
}

func TestTransformDcim_RackLocationFromInventory(t *testing.T) {
	inv := *devicetypes.NewInventory()
	locID := uuid.New()
	inv.Locations[locID] = &devicetypes.CaniLocationType{ID: locID, Name: "dc1"}

	data := &import_.DcimCSV{
		SectionDefaults: make(map[string]import_.DcimRecord),
		Racks: []import_.DcimRecord{
			{Section: "rack", PartNumber: "hpe-48u-800mmx1200mm-g2-enterprise-shock-rack", Name: "x4000", Qty: 1, Location: "dc1"},
		},
	}
	result, err := TransformDcim(inv, data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var found bool
	for _, rack := range result.Racks {
		if rack.Name == "x4000" {
			found = true
			if rack.Location != locID {
				t.Errorf("rack Location = %v, want %v (from inventory)", rack.Location, locID)
			}
		}
	}
	if !found {
		t.Fatal("expected rack x4000 in result")
	}
}

func TestTransformDcim_DeviceMissingPartNumber(t *testing.T) {
	data := &import_.DcimCSV{
		SectionDefaults: make(map[string]import_.DcimRecord),
		Racks: []import_.DcimRecord{
			{Section: "rack", PartNumber: "hpe-48u-800mmx1200mm-g2-enterprise-shock-rack", Name: "x4000", Qty: 1},
		},
		Devices: []import_.DcimRecord{
			{Section: "device", Name: "node1", Qty: 1, Rack: "x4000"},
		},
	}
	if _, err := TransformDcim(*devicetypes.NewInventory(), data); err == nil {
		t.Fatal("expected error for device missing PartNumber")
	}
}

func TestTransformDcim_DeviceByPartNumberAndQty(t *testing.T) {
	data := &import_.DcimCSV{
		SectionDefaults: make(map[string]import_.DcimRecord),
		Racks: []import_.DcimRecord{
			{Section: "rack", PartNumber: "hpe-48u-800mmx1200mm-g2-enterprise-shock-rack", Name: "x4000", Qty: 1},
		},
		Devices: []import_.DcimRecord{
			{Section: "device", PartNumber: "P67287-B21", Name: "node", Qty: 2, Rack: "x4000"},
		},
	}
	result, err := TransformDcim(*devicetypes.NewInventory(), data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Devices) != 2 {
		t.Fatalf("expected 2 devices, got %d", len(result.Devices))
	}
	names := make(map[string]bool)
	for _, dev := range result.Devices {
		if names[dev.Name] {
			t.Errorf("duplicate device name %q; expected unique names for Qty>1", dev.Name)
		}
		names[dev.Name] = true
		if dev.Slug != "hpe-xd670" {
			t.Errorf("Slug = %q, want hpe-xd670 (resolved by part number)", dev.Slug)
		}
	}
}

func TestTransformDcim_DevicePlacementEdges(t *testing.T) {
	data := &import_.DcimCSV{
		SectionDefaults: make(map[string]import_.DcimRecord),
		Racks: []import_.DcimRecord{
			{Section: "rack", PartNumber: "hpe-48u-800mmx1200mm-g2-enterprise-shock-rack", Name: "x4000", Qty: 1},
		},
		Devices: []import_.DcimRecord{
			{Section: "device", PartNumber: "UNKNOWN-PN", Name: "noface", Qty: 1, Rack: "x4000", Position: 10},
			{Section: "device", PartNumber: "UNKNOWN-PN", Name: "overflow", Qty: 1, Rack: "x4000", Position: 100, Face: "front"},
		},
	}
	result, err := TransformDcim(*devicetypes.NewInventory(), data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Devices) != 2 {
		t.Fatalf("expected 2 devices, got %d", len(result.Devices))
	}
	for _, dev := range result.Devices {
		if dev.Name == "noface" && dev.Face != devicetypes.FaceFront {
			t.Errorf("noface Face = %q, want default %q", dev.Face, devicetypes.FaceFront)
		}
	}
}

func TestTransformDcim_ModuleByPartNumber(t *testing.T) {
	data := &import_.DcimCSV{
		SectionDefaults: make(map[string]import_.DcimRecord),
		Racks: []import_.DcimRecord{
			{Section: "rack", PartNumber: "hpe-48u-800mmx1200mm-g2-enterprise-shock-rack", Name: "x4000", Qty: 1},
		},
		Devices: []import_.DcimRecord{
			{Section: "device", PartNumber: "hpe-xd670", Name: "node1", Qty: 1, Rack: "x4000", Position: 1},
		},
		Modules: []import_.DcimRecord{
			{Section: "module", PartNumber: "P42351-B21", Qty: 1, Device: "node1", Bay: "PCIe1"},
		},
	}
	result, err := TransformDcim(*devicetypes.NewInventory(), data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Modules) != 1 {
		t.Fatalf("expected 1 module, got %d", len(result.Modules))
	}
}

func TestTransformDcim_ModuleUnknownDevice(t *testing.T) {
	data := &import_.DcimCSV{
		SectionDefaults: make(map[string]import_.DcimRecord),
		Modules: []import_.DcimRecord{
			{Section: "module", PartNumber: "P42351-B21", Qty: 1, Device: "ghost", Bay: "PCIe1"},
		},
	}
	if _, err := TransformDcim(*devicetypes.NewInventory(), data); err == nil {
		t.Fatal("expected error for module referencing unknown device")
	}
}

func TestTransformDcim_InterfaceSkips(t *testing.T) {
	data := &import_.DcimCSV{
		SectionDefaults: make(map[string]import_.DcimRecord),
		Racks: []import_.DcimRecord{
			{Section: "rack", PartNumber: "hpe-48u-800mmx1200mm-g2-enterprise-shock-rack", Name: "x4000", Qty: 1},
		},
		Devices: []import_.DcimRecord{
			{Section: "device", PartNumber: "hpe-xd670", Name: "node1", Qty: 1, Rack: "x4000", Position: 1},
		},
		Interfaces: []import_.DcimRecord{
			{Section: "interface", Name: "orphan", MacAddress: "aa:bb:cc:dd:ee:ff"},
			{Section: "interface", Device: "node1", MacAddress: "aa:bb:cc:dd:ee:ff"},
			{Section: "interface", Device: "node1", Name: "iLO", MacAddress: "ZZ-NOT-A-MAC"},
		},
	}
	if _, err := TransformDcim(*devicetypes.NewInventory(), data); err != nil {
		t.Fatalf("malformed interface rows should be skipped, got error: %v", err)
	}
}

func TestTransformDcim_ConnectionGlobalStatusDefault(t *testing.T) {
	data := &import_.DcimCSV{
		Defaults:        import_.DcimRecord{Status: "Planned"},
		SectionDefaults: make(map[string]import_.DcimRecord),
		Devices: []import_.DcimRecord{
			{Section: "device", PartNumber: "hpe-xd670", Name: "node-a", Qty: 1},
			{Section: "device", PartNumber: "hpe-xd670", Name: "node-b", Qty: 1},
		},
		Connections: []import_.DcimRecord{
			{Section: "connection", ADevice: "node-a", APort: "eth0", BDevice: "node-b", BPort: "eth0", PartNumber: "cat6"},
		},
	}
	result, err := TransformDcim(*devicetypes.NewInventory(), data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Cables) != 1 {
		t.Fatalf("expected 1 cable, got %d", len(result.Cables))
	}
	for _, cable := range result.Cables {
		if cable.Status != "Planned" {
			t.Errorf("cable Status = %q, want %q (from global defaults)", cable.Status, "Planned")
		}
	}
}

func TestTransformDcim_DeviceRackFromInventory(t *testing.T) {
	inv := *devicetypes.NewInventory()
	rackID := uuid.New()
	inv.Racks[rackID] = &devicetypes.CaniRackType{ID: rackID, Name: "existing-rack", UHeight: 48}

	data := &import_.DcimCSV{
		SectionDefaults: make(map[string]import_.DcimRecord),
		Devices: []import_.DcimRecord{
			{Section: "device", PartNumber: "hpe-xd670", Name: "node1", Qty: 1, Rack: "existing-rack", Position: 1},
		},
	}
	result, err := TransformDcim(inv, data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var found bool
	for _, dev := range result.Devices {
		if dev.Name == "node1" {
			found = true
			if dev.Parent != rackID {
				t.Errorf("device Parent = %v, want %v (from inventory rack)", dev.Parent, rackID)
			}
		}
	}
	if !found {
		t.Fatal("expected device node1 in result")
	}
}

func TestResolveDcimModuleBayName(t *testing.T) {
	dev := &devicetypes.CaniDeviceType{
		ModuleBays: []devicetypes.ModuleBaySpec{{Name: "GPU 0", Position: "GPU0"}},
	}
	tests := []struct {
		name      string
		device    *devicetypes.CaniDeviceType
		requested string
		want      string
	}{
		{"nil device echoes requested", nil, "GPU0", "GPU0"},
		{"empty bay echoes empty", dev, "", ""},
		{"position match returns canonical name", dev, "GPU0", "GPU 0"},
		{"name match returns canonical name", dev, "GPU 0", "GPU 0"},
		{"unmatched bay echoes requested", dev, "ZZZ", "ZZZ"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := resolveDcimModuleBayName(tt.device, tt.requested); got != tt.want {
				t.Errorf("resolveDcimModuleBayName(%v, %q) = %q, want %q", tt.device, tt.requested, got, tt.want)
			}
		})
	}
}

func TestSynthesizeDcimModuleName(t *testing.T) {
	dev := &devicetypes.CaniDeviceType{Name: "node-a"}
	tests := []struct {
		name   string
		module *devicetypes.CaniModuleType
		device *devicetypes.CaniDeviceType
		want   string
	}{
		{"nil module", nil, dev, ""},
		{"already named", &devicetypes.CaniModuleType{Name: "preset"}, dev, ""},
		{"nil device falls back to slug and bay", &devicetypes.CaniModuleType{Type: devicetypes.TypeGPU, ModuleBayName: "GPU 0"}, nil, "module-GPU 0"},
		{"gpu without bay falls back to device", &devicetypes.CaniModuleType{Type: devicetypes.TypeGPU}, dev, "module-node-a"},
		{"gpu with bay", &devicetypes.CaniModuleType{Type: devicetypes.TypeGPU, ModuleBayName: "GPU 0"}, dev, "gpu-node-a-GPU 0"},
		{"connectx six", &devicetypes.CaniModuleType{Slug: "nvidia-connectx-6-dx-100gbe"}, dev, "CX6-node-a"},
		{"other module falls back to slug and device", &devicetypes.CaniModuleType{Slug: "some-other-nic"}, dev, "some-other-nic-node-a"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := synthesizeDcimModuleName(tt.module, tt.device); got != tt.want {
				t.Errorf("synthesizeDcimModuleName = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestFindResultInterfaceSpec(t *testing.T) {
	result := &devicetypes.TransformResult{
		Devices: map[uuid.UUID]*devicetypes.CaniDeviceType{
			uuid.New(): {Name: "dev1", Interfaces: []devicetypes.InterfaceSpec{{Name: "eth0"}}},
		},
		Modules: map[uuid.UUID]*devicetypes.CaniModuleType{
			uuid.New(): {Name: "mod1", Interfaces: []devicetypes.InterfaceSpec{{Name: "port0"}}},
		},
	}
	t.Run("device interface", func(t *testing.T) {
		if spec := findResultInterfaceSpec(result, "dev1", "eth0"); spec == nil {
			t.Error("expected to find device interface eth0")
		}
	})
	t.Run("module interface after device mismatch", func(t *testing.T) {
		if spec := findResultInterfaceSpec(result, "mod1", "port0"); spec == nil {
			t.Error("expected to find module interface port0")
		}
	})
	t.Run("not found", func(t *testing.T) {
		if spec := findResultInterfaceSpec(result, "nope", "eth0"); spec != nil {
			t.Error("expected nil for unknown owner")
		}
	})
}

func TestFindInventoryInterfaceSpec(t *testing.T) {
	if spec := findInventoryInterfaceSpec(nil, "dev1", "eth0"); spec != nil {
		t.Error("expected nil for a nil inventory")
	}
	inv := devicetypes.NewInventory()
	inv.Devices[uuid.New()] = &devicetypes.CaniDeviceType{Name: "dev1", Interfaces: []devicetypes.InterfaceSpec{{Name: "eth0"}}}
	inv.Modules[uuid.New()] = &devicetypes.CaniModuleType{Name: "mod1", Interfaces: []devicetypes.InterfaceSpec{{Name: "port0"}}}
	t.Run("device interface", func(t *testing.T) {
		if spec := findInventoryInterfaceSpec(inv, "dev1", "eth0"); spec == nil {
			t.Error("expected to find device interface eth0")
		}
	})
	t.Run("module interface", func(t *testing.T) {
		if spec := findInventoryInterfaceSpec(inv, "mod1", "port0"); spec == nil {
			t.Error("expected to find module interface port0")
		}
	})
	t.Run("not found", func(t *testing.T) {
		if spec := findInventoryInterfaceSpec(inv, "nope", "eth0"); spec != nil {
			t.Error("expected nil for unknown owner")
		}
	})
}
