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
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// seedTag inserts a tag directly into the cache so resolveTagRefs resolves it
// without any HTTP round-trip.
func seedTag(e *Exporter, name string, id uuid.UUID) {
	e.Cache.tagsMu.Lock()
	e.Cache.tags[name] = &CachedItem{ID: id, Name: name}
	e.Cache.tagsMu.Unlock()
}

func TestResolveTagRefs_EmptyReturnsNil(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusOK, `{}`))
	defer cleanup()

	if got := e.Cache.resolveTagRefs(nil); got != nil {
		t.Errorf("resolveTagRefs(nil) = %v, want nil", got)
	}
	if got := e.Cache.resolveTagRefs([]string{}); got != nil {
		t.Errorf("resolveTagRefs([]) = %v, want nil", got)
	}
	if calls != 0 {
		t.Errorf("expected no HTTP calls, got %d", calls)
	}
}

func TestResolveTagRefs_ResolvesCachedTagsWithoutHTTP(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusOK, `{}`))
	defer cleanup()

	id1, id2 := uuid.New(), uuid.New()
	seedTag(e, "multi-chassis", id1)
	seedTag(e, "hosts-edge", id2)

	refs := e.Cache.resolveTagRefs([]string{"multi-chassis", "hosts-edge"})
	if refs == nil || len(refs) != 2 {
		t.Fatalf("expected 2 tag refs, got %v", refs)
	}
	blob, _ := json.Marshal(refs)
	for _, id := range []uuid.UUID{id1, id2} {
		if !strings.Contains(string(blob), id.String()) {
			t.Errorf("tag ref payload missing id %s: %s", id, blob)
		}
	}
	if calls != 0 {
		t.Errorf("expected cache hits with no HTTP, got %d calls", calls)
	}
}

func TestResolveTagRefs_SkipsEmptyNames(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusOK, `{}`))
	defer cleanup()

	id := uuid.New()
	seedTag(e, "real", id)

	refs := e.Cache.resolveTagRefs([]string{"", "real"})
	if refs == nil || len(refs) != 1 {
		t.Fatalf("expected 1 tag ref (empty name skipped), got %v", refs)
	}
}
