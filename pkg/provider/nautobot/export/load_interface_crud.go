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

	nautobotapi "github.com/Cray-HPE/cani/pkg/nautobot"
	"github.com/google/uuid"
)

// statusRef resolves the named Nautobot status to its UUID, for an object of
// contentType.
func (e *Exporter) statusRef(name, contentType string) (uuid.UUID, error) {
	statusItem, err := e.Cache.GetStatusFor(name, contentType)
	if err != nil {
		return uuid.Nil, fmt.Errorf("failed to get %s status: %w", name, err)
	}
	return statusItem.ID, nil
}

// interfaceOwnerRef names the Nautobot object an interface is created on:
// exactly one of a device or a module.
type interfaceOwnerRef struct {
	DeviceID uuid.UUID
	ModuleID uuid.UUID
}

// id returns the owner's Nautobot ID, which also keys the interface cache.
func (o interfaceOwnerRef) id() uuid.UUID {
	if o.ModuleID != uuid.Nil {
		return o.ModuleID
	}
	return o.DeviceID
}

// setOn writes the owner onto the request as a device or a module reference.
func (o interfaceOwnerRef) setOn(req *nautobotapi.WritableInterfaceRequest) error {
	if o.ModuleID != uuid.Nil {
		return setRefID(&req.Module, o.ModuleID)
	}
	return setRefID(&req.Device, o.DeviceID)
}

// createInterface creates a single interface on a device.
func (e *Exporter) createInterface(ctx context.Context, deviceID uuid.UUID, iface interfaceSpec, result *LoadResult) error {
	return e.createInterfaceOn(ctx, interfaceOwnerRef{DeviceID: deviceID}, iface, result)
}

// createInterfaceOn creates a single interface owned by a device or a module.
func (e *Exporter) createInterfaceOn(ctx context.Context, owner interfaceOwnerRef, iface interfaceSpec, result *LoadResult) error {
	if e.Options.DryRun {
		clog.DryRun("Would create interface: %s", iface.Name)
		result.IfacesCreated++
		return nil
	}

	// Build status reference - get "Active" status
	statusID, err := e.statusRef("Active", contentTypeInterface)
	if err != nil {
		return err
	}

	// Build interface request
	ifaceType := nautobotapi.InterfaceTypeChoices(iface.Type)
	mgmtOnly := iface.MgmtOnly
	req := nautobotapi.WritableInterfaceRequest{
		Name:     iface.Name,
		Type:     ifaceType,
		MgmtOnly: &mgmtOnly,
	}
	if err := owner.setOn(&req); err != nil {
		return fmt.Errorf("set interface owner reference: %w", err)
	}
	if err := setRefID(&req.Status, statusID); err != nil {
		return fmt.Errorf("set interface status reference: %w", err)
	}
	if err := setRefSlice(&req.Tags, e.Cache.resolveTagRefs(iface.Tags)); err != nil {
		return fmt.Errorf("set interface tag references: %w", err)
	}

	req.MacAddress = optionalString(iface.Mac)
	req.Label = optionalString(iface.Label)
	req.Description = optionalString(iface.Description)

	roleID, err := e.roleRef(iface.Role)
	if err != nil {
		return err
	}
	if roleID != uuid.Nil {
		if err := setRefID(&req.Role, roleID); err != nil {
			return fmt.Errorf("set interface role reference: %w", err)
		}
	}

	resp, err := e.Client.DcimInterfacesCreateWithResponse(ctx, &nautobotapi.DcimInterfacesCreateParams{}, req)
	if err != nil {
		return fmt.Errorf(errFmtAPIError, err)
	}

	if resp.StatusCode() != http.StatusCreated && resp.StatusCode() != http.StatusOK {
		return fmt.Errorf(errFmtUnexpectedStatus, resp.StatusCode(), string(resp.Body))
	}

	// Cache the newly created interface under its owner for cable creation
	if resp.JSON201 != nil && resp.JSON201.Id != nil {
		cachedItem := &CachedItem{
			ID:      uuid.UUID(*resp.JSON201.Id),
			Name:    iface.Name,
			Display: iface.Name,
		}
		e.Cache.CacheInterface(owner.id(), iface.Name, cachedItem)
	}

	result.IfacesCreated++
	return nil
}

// updateInterface updates an existing interface in Nautobot
func (e *Exporter) updateInterface(ctx context.Context, interfaceID uuid.UUID, deviceID uuid.UUID, iface interfaceSpec, result *LoadResult) error {
	if e.Options.DryRun {
		clog.DryRun("Would update interface: %s", iface.Name)
		return nil
	}

	// Build status reference - get "Active" status
	statusID, err := e.statusRef("Active", contentTypeInterface)
	if err != nil {
		return err
	}

	// Build patch request - update type, status, and device
	ifaceType := nautobotapi.InterfaceTypeChoices(iface.Type)
	mgmtOnly := iface.MgmtOnly
	req := interfacePatch{}
	req.Type = &ifaceType
	req.MgmtOnly = &mgmtOnly
	if err := setRefID(&req.Device, deviceID); err != nil {
		return fmt.Errorf("set interface device reference: %w", err)
	}
	if err := setRefID(&req.Status, statusID); err != nil {
		return fmt.Errorf("set interface status reference: %w", err)
	}
	if err := setRefSlice(&req.Tags, e.Cache.resolveTagRefs(iface.Tags)); err != nil {
		return fmt.Errorf("set interface tag references: %w", err)
	}

	req.MacAddress = optionalString(iface.Mac)

	// Send description and label unconditionally so an emptied local value
	// clears it in Nautobot; the inventory is authoritative on reconcile.
	desc := iface.Description
	req.Description = &desc
	label := iface.Label
	req.Label = &label

	roleID, err := e.roleRef(iface.Role)
	if err != nil {
		return err
	}
	if roleID != uuid.Nil {
		if err := setRefID(&req.Role, roleID); err != nil {
			return fmt.Errorf("set interface role reference: %w", err)
		}
	}

	body, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf(errFmtAPIError, err)
	}
	resp, err := e.Client.DcimInterfacesPartialUpdateWithBodyWithResponse(ctx, interfaceID, &nautobotapi.DcimInterfacesPartialUpdateParams{}, "application/json", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf(errFmtAPIError, err)
	}

	if resp.StatusCode() != http.StatusOK {
		return fmt.Errorf(errFmtUnexpectedStatus, resp.StatusCode(), string(resp.Body))
	}

	return nil
}
