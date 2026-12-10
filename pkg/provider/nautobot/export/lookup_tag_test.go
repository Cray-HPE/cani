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
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// tagJSON renders a single tag object as returned by Nautobot, including the
// full set of taggable content types so find-or-create treats it as complete
// (no reconciliation PATCH needed).
func tagJSON(id uuid.UUID, name string) string {
	return fmt.Sprintf(`{"id":%q,"name":%q,"display":%q,"content_types":["dcim.device","dcim.rack","dcim.interface","dcim.inventoryitem"]}`,
		id.String(), name, name)
}

// tagJSONNoContentTypes renders a tag with an empty content_types list, mimicking
// a tag created by an older cani version (the empty-content-types bug) or an
// external tool.
func tagJSONNoContentTypes(id uuid.UUID, name string) string {
	return fmt.Sprintf(`{"id":%q,"name":%q,"display":%q,"content_types":[]}`, id.String(), name, name)
}

func TestGetOrCreateTag_ReturnsCachedWithoutHTTP(t *testing.T) {
	id := uuid.New()
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusOK, `{}`))
	defer cleanup()

	e.Cache.tagsMu.Lock()
	e.Cache.tags["cached-tag"] = &CachedItem{ID: id, Name: "cached-tag"}
	e.Cache.tagsMu.Unlock()

	item, err := e.Cache.GetOrCreateTag("cached-tag")
	if err != nil {
		t.Fatalf("GetOrCreateTag() error = %v", err)
	}
	if item == nil || item.ID != id {
		t.Errorf("expected cached tag %s, got %+v", id, item)
	}
	if calls != 0 {
		t.Errorf("expected no HTTP calls for a cache hit, got %d", calls)
	}
}

func TestGetOrCreateTag_ReturnsExistingFromList(t *testing.T) {
	id := uuid.New()
	posted := false
	handler := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodPost {
			posted = true
			t.Error("unexpected POST: tag already exists and must not be re-created")
		}
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, fmt.Sprintf(`{"count":1,"results":[%s]}`, tagJSON(id, "net")))
	}
	e, cleanup := newExporterWithServer(t, handler)
	defer cleanup()

	item, err := e.Cache.GetOrCreateTag("net")
	if err != nil {
		t.Fatalf("GetOrCreateTag() error = %v", err)
	}
	if item == nil || item.ID != id {
		t.Errorf("expected existing tag %s, got %+v", id, item)
	}
	if posted {
		t.Error("GetOrCreateTag must not POST when the tag already exists")
	}
}

func TestGetOrCreateTag_ReconcilesMissingContentTypes(t *testing.T) {
	id := uuid.New()
	var patches int
	handler := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Method {
		case http.MethodPost:
			t.Error("unexpected POST: tag already exists and must be reconciled, not re-created")
		case http.MethodPatch:
			patches++
			w.WriteHeader(http.StatusOK)
			_, _ = io.WriteString(w, tagJSON(id, "legacy"))
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, fmt.Sprintf(`{"count":1,"results":[%s]}`, tagJSONNoContentTypes(id, "legacy")))
	}
	e, cleanup := newExporterWithServer(t, handler)
	defer cleanup()

	item, err := e.Cache.GetOrCreateTag("legacy")
	if err != nil {
		t.Fatalf("GetOrCreateTag() error = %v", err)
	}
	if item == nil || item.ID != id {
		t.Errorf("expected reconciled tag %s, got %+v", id, item)
	}
	if patches != 1 {
		t.Errorf("expected exactly one PATCH to add content types, got %d", patches)
	}
}

func TestGetOrCreateTag_CreatesOnMiss(t *testing.T) {
	created := uuid.New()
	posted := false
	handler := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodPost && strings.Contains(r.URL.Path, "extras/tags") {
			posted = true
			w.WriteHeader(http.StatusCreated)
			_, _ = io.WriteString(w, tagJSON(created, "fresh"))
			return
		}
		// GET list: report no existing tag so the create branch is taken.
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, `{"count":0,"results":[]}`)
	}
	e, cleanup := newExporterWithServer(t, handler)
	defer cleanup()

	item, err := e.Cache.GetOrCreateTag("fresh")
	if err != nil {
		t.Fatalf("GetOrCreateTag() error = %v", err)
	}
	if !posted {
		t.Error("expected a POST to create the missing tag")
	}
	if item == nil || item.ID != created || item.Name != "fresh" {
		t.Errorf("expected created tag %s, got %+v", created, item)
	}
}

func TestGetOrCreateTag_ReturnsErrorOnListFailure(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusInternalServerError, `{}`))
	defer cleanup()

	if _, err := e.Cache.GetOrCreateTag("net"); err == nil {
		t.Fatal("expected an error when the tag list responds with 500")
	}
}

func TestGetOrCreateTag_ReturnsErrorWhenCreateFails(t *testing.T) {
	handler := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodPost {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = io.WriteString(w, `{"detail":"bad"}`)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, `{"count":0,"results":[]}`)
	}
	e, cleanup := newExporterWithServer(t, handler)
	defer cleanup()

	if _, err := e.Cache.GetOrCreateTag("fresh"); err == nil {
		t.Fatal("expected an error when tag creation responds with 400")
	}
}
