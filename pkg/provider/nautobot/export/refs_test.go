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
	"testing"

	nautobotapi "github.com/Cray-HPE/cani/pkg/nautobot"
	"github.com/Cray-HPE/cani/pkg/provider/nautobot/transform"
	"github.com/google/uuid"
)

// ---------- refID / tenantRefID ----------

func TestRefID(t *testing.T) {
	// nil returns Nil
	if got := refID(nil); got != uuid.Nil {
		t.Errorf("refID(nil) = %s, want Nil", got)
	}

	// valid union
	id := uuid.MustParse("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
	var req nautobotapi.WritablePrefixRequest
	mustSetRefID(t, &req.Status, id)
	if got := refID(req.Status.Id); got != id {
		t.Errorf("refID() = %s, want %s", got, id)
	}

	// tenantRefID delegates to refID
	if got := tenantRefID(req.Status.Id); got != id {
		t.Errorf("tenantRefID() = %s, want %s", got, id)
	}
	if got := tenantRefID(nil); got != uuid.Nil {
		t.Errorf("tenantRefID(nil) = %s, want Nil", got)
	}
}

func TestRefIDNilInput(t *testing.T) {
	result := refID(nil)
	if result != uuid.Nil {
		t.Errorf("expected uuid.Nil for nil input, got %s", result)
	}
}

func TestTenantRefIDNilInput(t *testing.T) {
	result := tenantRefID(nil)
	if result != uuid.Nil {
		t.Errorf("expected uuid.Nil for nil input, got %s", result)
	}
}

// ---------- setRefID ----------

func TestSetRefIDStatus(t *testing.T) {
	id := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	var req nautobotapi.WritablePrefixRequest
	mustSetRefID(t, &req.Status, id)
	if req.Status.Id == nil {
		t.Fatal("expected non-nil Id")
	}
	if got := transform.RefUUID(req.Status.Id); got != id {
		t.Errorf("expected %s, got %s", id, got)
	}
}

func TestSetRefIDLocation(t *testing.T) {
	id := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	var req nautobotapi.WritablePrefixRequest
	mustSetRefID(t, &req.Location, id)
	if req.Location == nil || req.Location.Id == nil {
		t.Fatal("expected non-nil Id")
	}
	if got := transform.RefUUID(req.Location.Id); got != id {
		t.Errorf("expected %s, got %s", id, got)
	}
}

func TestSetRefIDPrefixParent(t *testing.T) {
	id := uuid.MustParse("33333333-3333-3333-3333-333333333333")
	var req nautobotapi.WritablePrefixRequest
	mustSetRefID(t, &req.Parent, id)
	if req.Parent == nil || req.Parent.Id == nil {
		t.Fatal("expected non-nil Id")
	}
	if got := transform.RefUUID(req.Parent.Id); got != id {
		t.Errorf("expected %s, got %s", id, got)
	}
}

func TestSetRefIDIPParent(t *testing.T) {
	id := uuid.MustParse("44444444-4444-4444-4444-444444444444")
	var req nautobotapi.IPAddressRequest
	mustSetRefID(t, &req.Parent, id)
	if req.Parent == nil || req.Parent.Id == nil {
		t.Fatal("expected non-nil Id")
	}
	if got := transform.RefUUID(req.Parent.Id); got != id {
		t.Errorf("expected %s, got %s", id, got)
	}
}

func TestSetRefIDIPNamespace(t *testing.T) {
	id := uuid.MustParse("55555555-5555-5555-5555-555555555555")
	var req nautobotapi.IPAddressRequest
	mustSetRefID(t, &req.Namespace, id)
	if req.Namespace == nil || req.Namespace.Id == nil {
		t.Fatal("expected non-nil Id")
	}
	if got := transform.RefUUID(req.Namespace.Id); got != id {
		t.Errorf("expected %s, got %s", id, got)
	}
}

// ---------- refID with valid union ----------

func TestRefIDValidUnion(t *testing.T) {
	expected := uuid.New()
	var req nautobotapi.WritablePrefixRequest
	mustSetRefID(t, &req.Status, expected)

	got := refID(req.Status.Id)
	if got != expected {
		t.Errorf("got %s, want %s", got, expected)
	}
}
