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
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/Cray-HPE/cani/pkg/devicetypes"
	nautobotapi "github.com/Cray-HPE/cani/pkg/nautobot"
	"github.com/google/uuid"
)

// enrichInterfaces performs a second pass over device and module interfaces
// to apply settings that depend on other objects existing first: LAG
// membership (needs the parent LAG interface) and switchport mode plus
// untagged/tagged VLAN assignment (needs the VLANs created in the VLAN phase).
// Each interface that carries any of these settings is PATCHed.
func (e *Exporter) enrichInterfaces(
	ctx context.Context,
	inventory *devicetypes.Inventory,
	createdDeviceIDs map[string]uuid.UUID,
	createdVLANIDs map[uuid.UUID]uuid.UUID,
	result *LoadResult,
) error {
	for deviceName, deviceID := range createdDeviceIDs {
		device := findDeviceByName(inventory, deviceName)
		if device == nil {
			continue
		}
		specs := getDeviceInterfaceSpecs(device)
		if !anyInterfaceNeedsEnrichment(specs) {
			continue
		}
		vidToVLAN := buildVIDMap(inventory, createdVLANIDs, device.Location)
		if err := e.Cache.PrefetchInterfacesForDevice(deviceID); err != nil {
			clog.Warn("failed to prefetch interfaces for %s: %v", deviceName, err)
		}
		e.enrichPorts(ctx, portOwner{deviceID: deviceID}, specs, vidToVLAN, result)
	}
	e.enrichModuleInterfaces(ctx, inventory, createdDeviceIDs, createdVLANIDs, result)
	if result.IfacesUnresolvedRefs > 0 {
		clog.Warn("%d interface reference(s) could not be resolved and were skipped during enrichment", result.IfacesUnresolvedRefs)
	}
	return nil
}

// buildVIDMap resolves VIDs in the device's location, falling back to unscoped
// VLANs only when no local candidate exists. Ambiguous or unexported candidates
// are omitted so the reference helpers report them as unresolved.
func buildVIDMap(inventory *devicetypes.Inventory, createdVLANIDs map[uuid.UUID]uuid.UUID, locationID uuid.UUID) map[int]uuid.UUID {
	candidates := vlanIDsAtLocation(inventory, uuid.Nil)
	for vid, vlanID := range vlanIDsAtLocation(inventory, locationID) {
		candidates[vid] = vlanID
	}
	vidToVLAN := make(map[int]uuid.UUID, len(candidates))
	for vid, vlanID := range candidates {
		if nautobotID := createdVLANIDs[vlanID]; vlanID != uuid.Nil && nautobotID != uuid.Nil {
			vidToVLAN[vid] = nautobotID
		}
	}
	return vidToVLAN
}

func vlanIDsAtLocation(inventory *devicetypes.Inventory, locationID uuid.UUID) map[int]uuid.UUID {
	candidates := make(map[int]uuid.UUID)
	for vlanID, vlan := range inventory.VLANs {
		if vlan == nil || vlan.Location != locationID {
			continue
		}
		if _, exists := candidates[vlan.VID]; exists {
			candidates[vlan.VID] = uuid.Nil
		} else {
			candidates[vlan.VID] = vlanID
		}
	}
	return candidates
}

// findDeviceByName returns the device with the given name, or nil.
func findDeviceByName(inventory *devicetypes.Inventory, name string) *devicetypes.CaniDeviceType {
	for _, d := range inventory.Devices {
		if d != nil && d.Name == name {
			return d
		}
	}
	return nil
}

// interfaceNeedsEnrichment reports whether a spec carries any setting that must
// be applied in the enrichment pass.
func interfaceNeedsEnrichment(spec interfaceSpec) bool {
	return spec.Lag != "" || spec.Mode != "" || spec.UntaggedVLAN != 0 ||
		len(spec.TaggedVLANs) > 0 || spec.VRF != ""
}

// anyInterfaceNeedsEnrichment reports whether any spec in the slice needs enrichment.
func anyInterfaceNeedsEnrichment(specs []interfaceSpec) bool {
	for _, s := range specs {
		if interfaceNeedsEnrichment(s) {
			return true
		}
	}
	return false
}

// enrichPorts enriches every port of one owner whose spec carries a setting
// the enrichment pass applies.
func (e *Exporter) enrichPorts(
	ctx context.Context,
	owner portOwner,
	specs []interfaceSpec,
	vidToVLAN map[int]uuid.UUID,
	result *LoadResult,
) {
	for _, spec := range specs {
		if interfaceNeedsEnrichment(spec) {
			e.enrichOneInterface(ctx, owner, spec, vidToVLAN, result)
		}
	}
}

// enrichOneInterface resolves the interface and PATCHes it with the LAG, mode,
// and VLAN settings from its spec. A module port is enriched the same way as
// a device port, with its references resolved against the parent device, as
// Nautobot resolves them (Interface.clean walks module → device for LAG, VRF
// and VLAN checks).
func (e *Exporter) enrichOneInterface(
	ctx context.Context,
	owner portOwner,
	spec interfaceSpec,
	vidToVLAN map[int]uuid.UUID,
	result *LoadResult,
) {
	deviceID := owner.deviceID
	iface, err := owner.lookup(e.Cache, spec.Name)
	if err != nil || iface == nil {
		result.Errors = append(result.Errors, fmt.Sprintf("enrich %s: interface not found: %v", spec.Name, err))
		return
	}

	// A VRF referenced by an interface must first be assigned to the interface's
	// device, or Nautobot rejects the PATCH with "VRF must be assigned to same
	// Device." On failure, drop the VRF so mode/VLAN settings still apply.
	if spec.VRF != "" {
		if aerr := e.ensureVRFDeviceAssignment(ctx, deviceID, spec.VRF); aerr != nil {
			result.Errors = append(result.Errors,
				fmt.Sprintf("enrich %s: vrf-device assignment: %v", spec.Name, aerr))
			spec.VRF = ""
		}
	}

	req, changed, unresolved, err := e.buildInterfaceEnrichment(deviceID, spec, vidToVLAN)
	result.IfacesUnresolvedRefs += unresolved
	if err != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("enrich %s: %v", spec.Name, err))
		return
	}
	if !changed {
		return
	}

	if e.Options.DryRun {
		clog.DryRun("Would enrich interface: %s", spec.Name)
		return
	}

	body, err := json.Marshal(req)
	if err != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("enrich %s: marshal: %v", spec.Name, err))
		return
	}
	resp, err := e.Client.DcimInterfacesPartialUpdateWithBodyWithResponse(
		ctx, iface.ID, &nautobotapi.DcimInterfacesPartialUpdateParams{}, "application/json", bytes.NewReader(body))
	if err != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("enrich %s: API error: %v", spec.Name, err))
		return
	}
	if resp.StatusCode() != http.StatusOK {
		result.Errors = append(result.Errors,
			fmt.Sprintf("enrich %s: unexpected status %d: %s", spec.Name, resp.StatusCode(), string(resp.Body)))
		return
	}
	clog.Changed("  ~ enriched interface: %s", spec.Name)
}

// buildInterfaceEnrichment assembles the PATCH request for LAG, mode, and VLAN
// settings, returning the request, whether any field was set, and the number of
// references that could not be resolved (and were warned about + skipped).
func (e *Exporter) buildInterfaceEnrichment(
	deviceID uuid.UUID,
	spec interfaceSpec,
	vidToVLAN map[int]uuid.UUID,
) (interfacePatch, bool, int, error) {
	req := interfacePatch{}
	changed := false
	unresolved := 0

	if id := e.lagRef(deviceID, spec.Lag); id != uuid.Nil {
		if err := setRefID(&req.Lag, id); err != nil {
			return req, false, unresolved, fmt.Errorf("set interface LAG reference: %w", err)
		}
		changed = true
	} else if spec.Lag != "" {
		unresolved++
	}
	if spec.Mode != "" {
		setPatchedInterfaceMode(&req.PatchedWritableInterfaceRequest, spec.Mode)
		if req.Mode != nil {
			changed = true
		}
	}
	if id := untaggedVLANRef(spec.UntaggedVLAN, vidToVLAN); id != uuid.Nil {
		if err := setRefID(&req.UntaggedVlan, id); err != nil {
			return req, false, unresolved, fmt.Errorf("set interface untagged VLAN reference: %w", err)
		}
		changed = true
	} else if spec.UntaggedVLAN != 0 {
		unresolved++
	}
	tagged := resolveTaggedVLANRefs(spec.TaggedVLANs, vidToVLAN)
	if len(tagged) > 0 {
		if err := setRefSlice(&req.TaggedVlans, tagged); err != nil {
			return req, false, unresolved, fmt.Errorf("set interface tagged VLAN references: %w", err)
		}
		changed = true
	}
	unresolved += len(spec.TaggedVLANs) - len(tagged)
	if id := e.vrfRef(spec.VRF); id != uuid.Nil {
		if err := setRefID(&req.Vrf, id); err != nil {
			return req, false, unresolved, fmt.Errorf("set interface VRF reference: %w", err)
		}
		changed = true
	} else if spec.VRF != "" {
		unresolved++
	}

	if spec.Description != "" {
		desc := spec.Description
		req.Description = &desc
	}

	// Re-send the role on every enrichment PATCH so adding LAG/VLAN settings
	// never drops a role set at creation (FORGE-305). An empty role serializes
	// as an explicit `"role":null` via interfacePatch to clear it, since
	// Nautobot 3.2 marks the Role FK omitempty.
	roleID, err := e.roleRef(spec.Role)
	if err != nil {
		return req, false, unresolved + 1, err
	}
	if roleID != uuid.Nil {
		if err := setRefID(&req.Role, roleID); err != nil {
			return req, false, unresolved, fmt.Errorf("set interface role reference: %w", err)
		}
	}

	// Nautobot's interface serializer validates that a device (or module) is
	// set even on a partial update; omitting it fails with "Either device or
	// module must be set". Include the device reference whenever we PATCH.
	if changed {
		if err := setRefID(&req.Device, deviceID); err != nil {
			return req, false, unresolved, fmt.Errorf("set interface device reference: %w", err)
		}
	}
	return req, changed, unresolved, nil
}
