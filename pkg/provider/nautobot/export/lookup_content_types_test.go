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
	"fmt"
	"net/http"
	"testing"

	"github.com/google/uuid"
)

// patchedRefJSON renders the object Nautobot returns from a PATCH that updates
// content types on a status or role.
func patchedRefJSON(id uuid.UUID, name string) string {
	return fmt.Sprintf(`{"id":%q,"name":%q,"display":%q}`, id.String(), name, name)
}

func TestUpdateStatusContentTypes_ReturnsUpdatedItem(t *testing.T) {
	id := uuid.New()
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusOK, patchedRefJSON(id, "Active")))
	defer cleanup()

	item, err := e.Cache.UpdateStatusContentTypes(id, "Active", []string{"dcim.device"})
	if err != nil {
		t.Fatalf("UpdateStatusContentTypes() error = %v", err)
	}
	if item == nil || item.ID != id || item.Name != "Active" {
		t.Errorf("expected updated status %s, got %+v", id, item)
	}
	if calls != 1 {
		t.Errorf("expected exactly one PATCH call, got %d", calls)
	}
}

func TestUpdateStatusContentTypes_ReturnsErrorOnNon200(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusInternalServerError, `{}`))
	defer cleanup()

	if _, err := e.Cache.UpdateStatusContentTypes(uuid.New(), "Active", []string{"dcim.device"}); err == nil {
		t.Fatal("expected an error when the status PATCH responds with 500")
	}
}

func TestUpdateRoleContentTypes_ReturnsUpdatedItem(t *testing.T) {
	id := uuid.New()
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusOK, patchedRefJSON(id, "leaf")))
	defer cleanup()

	item, err := e.Cache.UpdateRoleContentTypes(id, "leaf", []string{"dcim.device"})
	if err != nil {
		t.Fatalf("UpdateRoleContentTypes() error = %v", err)
	}
	if item == nil || item.ID != id || item.Name != "leaf" {
		t.Errorf("expected updated role %s, got %+v", id, item)
	}
	if calls != 1 {
		t.Errorf("expected exactly one PATCH call, got %d", calls)
	}
}

func TestUpdateRoleContentTypes_ReturnsErrorOnNon200(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusBadRequest, `{}`))
	defer cleanup()

	if _, err := e.Cache.UpdateRoleContentTypes(uuid.New(), "leaf", []string{"dcim.device"}); err == nil {
		t.Fatal("expected an error when the role PATCH responds with 400")
	}
}
