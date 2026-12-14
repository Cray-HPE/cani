/*
 *
 *  MIT License
 *
 *  (C) Copyright 2023-2024, 2026 Hewlett Packard Enterprise Development LP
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

	nautobotapi "github.com/Cray-HPE/cani/pkg/nautobot"
)

// errStatusNotFound is wrapped by GetStatus when Nautobot holds no status of
// the name.
var errStatusNotFound = errors.New("status not found")

// GetStatus looks up a status by name and returns its ID and the content
// types Nautobot lists for it. It neither creates the status nor changes it:
// GetStatusFor does both, for the kind of object that uses the status.
func (c *LookupCache) GetStatus(name string) (*CachedItem, error) {
	c.statusesMu.RLock()
	if item, ok := c.statuses[name]; ok {
		c.statusesMu.RUnlock()
		return item, nil
	}
	c.statusesMu.RUnlock()

	// Fetch from API
	c.statusesMu.Lock()
	defer c.statusesMu.Unlock()

	// Double-check after acquiring write lock
	if item, ok := c.statuses[name]; ok {
		return item, nil
	}

	nameFilter := []string{name}
	resp, err := c.client.ExtrasStatusesListWithResponse(c.ctx, &nautobotapi.ExtrasStatusesListParams{
		Name: &nameFilter,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to lookup status %s: %w", name, err)
	}
	if resp.StatusCode() != http.StatusOK {
		return nil, fmt.Errorf("failed to lookup status %s: status %d", name, resp.StatusCode())
	}
	if resp.JSON200 == nil || len(resp.JSON200.Results) == 0 {
		return nil, fmt.Errorf("%w: %s", errStatusNotFound, name)
	}

	st := resp.JSON200.Results[0]
	item := &CachedItem{
		ID:           toUUID(st.Id),
		Name:         st.Name,
		Display:      *st.Display,
		ContentTypes: st.ContentTypes,
	}
	c.statuses[name] = item
	return item, nil
}

// errRoleNotFound is wrapped by GetRole when Nautobot holds no role of the
// name.
var errRoleNotFound = errors.New("role not found")

// GetRole looks up a role by name and returns its ID and the content types
// Nautobot lists for it. It neither creates the role nor changes it:
// GetRoleFor does both, for the kind of object that uses the role.
func (c *LookupCache) GetRole(name string) (*CachedItem, error) {
	c.rolesMu.RLock()
	if item, ok := c.roles[name]; ok {
		c.rolesMu.RUnlock()
		return item, nil
	}
	c.rolesMu.RUnlock()

	// Fetch from API
	c.rolesMu.Lock()
	defer c.rolesMu.Unlock()

	// Double-check after acquiring write lock
	if item, ok := c.roles[name]; ok {
		return item, nil
	}

	nameFilter := []string{name}
	clog.Detail("[nautobot] Looking up role: '%s'", name)
	resp, err := c.client.ExtrasRolesListWithResponse(c.ctx, &nautobotapi.ExtrasRolesListParams{
		Name: &nameFilter,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to lookup role %s: %w", name, err)
	}
	if resp.StatusCode() != http.StatusOK {
		return nil, fmt.Errorf("failed to lookup role %s: status %d", name, resp.StatusCode())
	}
	if resp.JSON200 == nil || len(resp.JSON200.Results) == 0 {
		return nil, fmt.Errorf("%w: %s", errRoleNotFound, name)
	}

	r := resp.JSON200.Results[0]
	clog.Detail("[nautobot] Found role: name='%s', id=%s, content_types=%v", r.Name, r.Id, r.ContentTypes)
	item := &CachedItem{
		ID:           toUUID(r.Id),
		Name:         r.Name,
		Display:      *r.Display,
		ContentTypes: r.ContentTypes,
	}
	c.roles[name] = item
	return item, nil
}
