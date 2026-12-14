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

	nautobotapi "github.com/Cray-HPE/cani/pkg/nautobot"
)

// GetStatusFor returns the status named name once objects of contentType may
// use it. With create_statuses set, a status Nautobot lacks is created for
// that content type alone, and a status that does not list it gains it, so a
// status is never given a content type no exported object needs. Without
// that option a missing status, or one that does not list the content type,
// is an error, so the caller reports it instead of sending a reference
// Nautobot refuses together with the whole object. A status a dry run only
// planned is returned as planned.
func (c *LookupCache) GetStatusFor(name, contentType string) (*CachedItem, error) {
	status, err := c.GetStatus(name)
	if errors.Is(err, errStatusNotFound) && c.createStatuses {
		return c.CreateStatus(name, contentType)
	}
	if err != nil || status.Planned || slices.Contains(status.ContentTypes, contentType) {
		return status, err
	}
	return c.addStatusContentType(name, status, contentType)
}

// addStatusContentType reads the content types Nautobot lists for the status
// and, when they lack contentType and create_statuses allows changing
// statuses, adds it. The update is built from that read rather than from the
// cache, so it never drops a content type the status has.
func (c *LookupCache) addStatusContentType(name string, status *CachedItem, contentType string) (*CachedItem, error) {
	types, err := c.statusContentTypes(status)
	if err != nil {
		return nil, err
	}
	if !slices.Contains(types, contentType) {
		if !c.createStatuses {
			return nil, fmt.Errorf("status %q does not list content type %s in Nautobot", name, contentType)
		}
		types = append(types, contentType)
		if _, err := c.UpdateStatusContentTypes(status.ID, name, types); err != nil {
			return nil, err
		}
	}
	return c.cacheStatusContentTypes(name, status, types), nil
}

// statusContentTypes reads the content types Nautobot lists for a status.
func (c *LookupCache) statusContentTypes(status *CachedItem) ([]string, error) {
	resp, err := c.client.ExtrasStatusesRetrieveWithResponse(c.ctx, status.ID, &nautobotapi.ExtrasStatusesRetrieveParams{})
	if err != nil {
		return nil, fmt.Errorf("failed to read status %s: %w", status.Name, err)
	}
	if resp.StatusCode() != http.StatusOK || resp.JSON200 == nil {
		return nil, fmt.Errorf("failed to read status %s: status %d", status.Name, resp.StatusCode())
	}
	return resp.JSON200.ContentTypes, nil
}

// cacheStatusContentTypes caches the status with the content types it now
// lists, so the next object of a kind the status holds costs no request.
func (c *LookupCache) cacheStatusContentTypes(name string, status *CachedItem, types []string) *CachedItem {
	updated := *status
	updated.ContentTypes = types
	c.statusesMu.Lock()
	defer c.statusesMu.Unlock()
	c.statuses[name] = &updated
	return &updated
}
