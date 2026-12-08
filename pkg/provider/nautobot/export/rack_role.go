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
	"errors"
	"fmt"
	"net/http"
	"slices"

	"github.com/Cray-HPE/cani/pkg/devicetypes"
	nautobotapi "github.com/Cray-HPE/cani/pkg/nautobot"
)

// GetRoleFor returns the role named name once objects of contentType may use
// it. With create_roles set, a role Nautobot lacks is created for that
// content type alone, and a role that does not list it gains it, so a role
// is never given a content type no exported object needs. Without that
// option a missing role, or one that does not list the content type, is an
// error, so the caller can leave the role off instead of sending a reference
// Nautobot refuses together with the whole object. A role a dry run only
// planned is returned as planned.
func (c *LookupCache) GetRoleFor(name, contentType string) (*CachedItem, error) {
	role, err := c.GetRole(name)
	if errors.Is(err, errRoleNotFound) && c.createRoles {
		return c.CreateRole(name, contentType)
	}
	if err != nil || role.Planned || slices.Contains(role.ContentTypes, contentType) {
		return role, err
	}
	return c.addRoleContentType(name, role, contentType)
}

// addRoleContentType reads the content types Nautobot lists for the role and,
// when they lack contentType and create_roles allows changing roles, adds it.
// The update is built from that read rather than from the cache, so it never
// drops a content type the role has.
func (c *LookupCache) addRoleContentType(name string, role *CachedItem, contentType string) (*CachedItem, error) {
	types, err := c.roleContentTypes(role)
	if err != nil {
		return nil, err
	}
	if !slices.Contains(types, contentType) {
		if !c.createRoles {
			return nil, fmt.Errorf("role %q does not list content type %s in Nautobot", name, contentType)
		}
		types = append(types, contentType)
		if _, err := c.UpdateRoleContentTypes(role.ID, name, types); err != nil {
			return nil, err
		}
	}
	return c.cacheRoleContentTypes(name, role, types), nil
}

// roleContentTypes reads the content types Nautobot lists for a role.
func (c *LookupCache) roleContentTypes(role *CachedItem) ([]string, error) {
	resp, err := c.client.ExtrasRolesRetrieveWithResponse(c.ctx, role.ID, &nautobotapi.ExtrasRolesRetrieveParams{})
	if err != nil {
		return nil, fmt.Errorf("failed to read role %s: %w", role.Name, err)
	}
	if resp.StatusCode() != http.StatusOK || resp.JSON200 == nil {
		return nil, fmt.Errorf("failed to read role %s: status %d", role.Name, resp.StatusCode())
	}
	return resp.JSON200.ContentTypes, nil
}

// cacheRoleContentTypes caches the role with the content types it now lists,
// so the next object of a kind the role holds costs no request.
func (c *LookupCache) cacheRoleContentTypes(name string, role *CachedItem, types []string) *CachedItem {
	updated := *role
	updated.ContentTypes = types
	c.rolesMu.Lock()
	defer c.rolesMu.Unlock()
	c.roles[name] = &updated
	return &updated
}

// optionalRole returns the role an object of contentType names, or nil when
// it names none or Nautobot holds none it may use. A role that cannot be
// resolved is named in a warning and left off, so the object is still
// created, as a rack is by setRackRole.
func (e *Exporter) optionalRole(object, name, contentType string) *CachedItem {
	if name == "" {
		return nil
	}
	role, err := e.Cache.GetRoleFor(name, contentType)
	if err != nil {
		clog.Warn("%s: role %q not sent: %v", object, name, err)
		return nil
	}
	return role
}

// setRackRole sends the rack's role when Nautobot holds one racks may use.
// A role that cannot be resolved is named in a warning, left off the request
// and counted with the objects not exported as authored, so the rack and the
// devices in it are still created.
func (e *Exporter) setRackRole(req *nautobotapi.WritableRackRequest, rack *devicetypes.CaniRackType, result *LoadResult) {
	if rack.Role == "" {
		return
	}
	role, err := e.Cache.GetRoleFor(rack.Role, contentTypeRack)
	if err == nil && !role.Planned {
		err = setRefID(&req.Role, role.ID)
	}
	if err != nil {
		result.RackRolesSkipped++
		clog.Warn("rack %s: role %q not sent: %v", rack.Name, rack.Role, err)
	}
}
