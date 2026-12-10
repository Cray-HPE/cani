/*
 *
 *  MIT License
 *
 *  (C) Copyright 2026 Hewlett Packard Enterprise Development LP
 *
 *  Permission is hereby granted, free of charge, to any person obtaining a
 *  copy of this software and associated documentation files (the "Software"),
 *  to deal in the Software without restriction, including without limitation
 *  the rights to use, copy, modify, merge, publish, distribute, sublicense,
 *  and/or sell copies of the Software, and to permit persons to whom the
 *  Software is furnished to do so, subject to the following conditions:
 *
 *  The above copyright notice and this permission notice shall be included
 *  in all copies or substantial portions of the Software.
 *
 *  THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
 *  IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
 *  FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL
 *  THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR
 *  OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE,
 *  ARISING FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR
 *  OTHER DEALINGS IN THE SOFTWARE.
 *
 */
package export

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/Cray-HPE/cani/pkg/devicetypes"
	"github.com/google/uuid"
)

// patchRecorder is a fake Nautobot that answers every GET with an empty
// listing and records the body of every PATCH by path.
type patchRecorder struct {
	mu      sync.Mutex
	patches map[string]map[string]any
}

func (s *patchRecorder) handler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method == http.MethodPatch {
		body, _ := io.ReadAll(r.Body)
		var payload map[string]any
		_ = json.Unmarshal(body, &payload)
		s.mu.Lock()
		if s.patches == nil {
			s.patches = map[string]map[string]any{}
		}
		s.patches[r.URL.Path] = payload
		s.mu.Unlock()
		_, _ = io.WriteString(w, `{}`)
		return
	}
	_, _ = io.WriteString(w, emptyListJSON)
}

func TestEnrichInterfaces_PatchesAModulePortAgainstItsParentDevice(t *testing.T) {
	server := &patchRecorder{}
	e, cleanup := newExporterWithServer(t, server.handler)
	defer cleanup()
	inv := devicetypes.NewInventory()
	locID, devID, modID, otherID, vlanID := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	inv.VLANs[vlanID] = &devicetypes.CaniVLAN{ID: vlanID, VID: 100, Location: locID}
	inv.Devices[devID] = &devicetypes.CaniDeviceType{ID: devID, Name: "sw1", Type: devicetypes.Node, Location: locID,
		Interfaces: []devicetypes.InterfaceSpec{{Name: "bond0", Type: "lag"}}}
	inv.Modules[modID] = &devicetypes.CaniModuleType{ID: modID, Name: "card", ParentDevice: devID,
		Interfaces: []devicetypes.InterfaceSpec{{Name: "p1", Type: "1000base-t", Lag: "bond0", Mode: "access", UntaggedVLAN: 100}}}
	inv.Modules[otherID] = &devicetypes.CaniModuleType{ID: otherID, Name: "unexported", ParentDevice: devID,
		Interfaces: []devicetypes.InterfaceSpec{{Name: "p1", Type: "1000base-t", Mode: "access"}}}
	nbDevice, nbModule, nbLag, nbPort, nbVLAN := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	e.Cache.RecordModule(modID, nbModule)
	e.Cache.CacheInterface(nbDevice, "bond0", &CachedItem{ID: nbLag, Name: "bond0"})
	e.Cache.CacheInterface(nbModule, "p1", &CachedItem{ID: nbPort, Name: "p1"})
	result := &LoadResult{}

	err := e.enrichInterfaces(context.Background(), inv, map[string]uuid.UUID{"sw1": nbDevice},
		map[uuid.UUID]uuid.UUID{vlanID: nbVLAN}, result)

	if err != nil || len(result.Errors) != 0 || result.IfacesUnresolvedRefs != 0 {
		t.Fatalf("err = %v, errors = %v, unresolved = %d; want none", err, result.Errors, result.IfacesUnresolvedRefs)
	}
	if len(server.patches) != 1 {
		t.Fatalf("patches = %v, want exactly one, to the module port", server.patches)
	}
	payload, ok := server.patches["/dcim/interfaces/"+nbPort.String()+"/"]
	if !ok {
		t.Fatalf("patches = %v, want one at the module port's path", server.patches)
	}
	if got := refIDOf(payload["lag"]); got != nbLag.String() {
		t.Errorf("lag = %v, want the device's LAG %s", payload["lag"], nbLag)
	}
	if got := refIDOf(payload["untagged_vlan"]); got != nbVLAN.String() {
		t.Errorf("untagged_vlan = %v, want %s", payload["untagged_vlan"], nbVLAN)
	}
	if mode, _ := json.Marshal(payload["mode"]); !strings.Contains(string(mode), "access") {
		t.Errorf("mode = %s, want access", mode)
	}
	if got := refIDOf(payload["device"]); got != nbDevice.String() {
		t.Errorf("device = %v, want the parent device %s", payload["device"], nbDevice)
	}
}

func TestEnrichInterfaces_DryRunReportsAPlannedModulesPortsWithoutWriting(t *testing.T) {
	server := &patchRecorder{}
	e, cleanup := newExporterWithServer(t, server.handler)
	defer cleanup()
	e.Options.DryRun = true
	logged := captureClog(t)
	inv := devicetypes.NewInventory()
	devID, modID := uuid.New(), uuid.New()
	inv.Devices[devID] = &devicetypes.CaniDeviceType{ID: devID, Name: "sw1", Type: devicetypes.Node}
	inv.Modules[modID] = &devicetypes.CaniModuleType{ID: modID, Name: "card", ParentDevice: devID,
		Interfaces: []devicetypes.InterfaceSpec{{Name: "p1", Type: "1000base-t", Lag: "bond0"}}}
	e.Cache.PlanModule(modID)
	result := &LoadResult{}

	err := e.enrichInterfaces(context.Background(), inv, map[string]uuid.UUID{"sw1": uuid.New()},
		map[uuid.UUID]uuid.UUID{}, result)

	if err != nil || len(result.Errors) != 0 || len(server.patches) != 0 {
		t.Fatalf("err = %v, errors = %v, patches = %v; want none in a dry run", err, result.Errors, server.patches)
	}
	if !strings.Contains(logged.String(), "Would enrich module interface: card:p1") {
		t.Errorf("log = %q, want the planned module port's enrichment named", logged.String())
	}
}

// refIDOf reads the id of a Nautobot reference object in a decoded payload.
func refIDOf(ref any) string {
	m, ok := ref.(map[string]any)
	if !ok {
		return ""
	}
	id, _ := m["id"].(string)
	return id
}
