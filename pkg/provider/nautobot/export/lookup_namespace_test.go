/*
 *
 *  MIT License
 *
 *  (C) Copyright 2023-2024 Hewlett Packard Enterprise Development LP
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
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// -----------------------------------------------------------------------------
// ResolveNamespace — create-on-miss (PASSING scenario)
// -----------------------------------------------------------------------------

func TestResolveNamespace_CreatesWhenMissing(t *testing.T) {
	// Arrange.
	const nsName = "TestNS-Create"
	nsNID := uuid.New()

	var posts int
	handler := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if !strings.Contains(r.URL.Path, "ipam/namespaces") {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(emptyListJSON))
			return
		}
		if r.Method == http.MethodPost {
			posts++
			w.WriteHeader(http.StatusCreated)
			// Display must be present; the loader dereferences it.
			_, _ = w.Write([]byte(`{"id":"` + nsNID.String() + `","name":"` + nsName + `","display":"` + nsName + `"}`))
			return
		}
		// GET lookup -> not found, forcing creation.
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(emptyListJSON))
	}

	e, cleanup := newExporterWithServer(t, handler)
	defer cleanup()

	// Act.
	item, err := e.Cache.ResolveNamespace(nsName)

	// Assert.
	if err != nil {
		t.Fatalf("ResolveNamespace returned error: %v", err)
	}
	if item == nil || item.Planned {
		t.Fatalf("expected an existing namespace item, got %+v", item)
	}
	if item.ID != nsNID {
		t.Errorf("namespace ID = %s, want %s", item.ID, nsNID)
	}
	if item.Name != nsName {
		t.Errorf("namespace Name = %q, want %q", item.Name, nsName)
	}
	if posts != 1 {
		t.Errorf("expected exactly 1 create POST, got %d", posts)
	}

	// A subsequent call must hit the cache and issue no additional POST.
	again, err := e.Cache.ResolveNamespace(nsName)
	if err != nil {
		t.Fatalf("second ResolveNamespace returned error: %v", err)
	}
	if again.ID != nsNID {
		t.Errorf("cached namespace ID = %s, want %s", again.ID, nsNID)
	}
	if posts != 1 {
		t.Errorf("expected no further POST on cache hit, total POSTs = %d", posts)
	}
}

// -----------------------------------------------------------------------------
// ResolveNamespace — cache hit short-circuits any API call
// -----------------------------------------------------------------------------

func TestResolveNamespace_ReturnsCachedWithoutAPICall(t *testing.T) {
	// Arrange.
	const nsName = "TestNS-Cached"
	cachedNID := uuid.New()

	handler := func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected %s %s — cache hit must not call the API", r.Method, r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(emptyListJSON))
	}
	e, cleanup := newExporterWithServer(t, handler)
	defer cleanup()
	e.Cache.namespaces[nsName] = &CachedItem{ID: cachedNID, Name: nsName}

	// Act.
	item, err := e.Cache.ResolveNamespace(nsName)

	// Assert.
	if err != nil {
		t.Fatalf("ResolveNamespace returned error: %v", err)
	}
	if item == nil || item.ID != cachedNID || item.Planned {
		t.Errorf("expected cached namespace %s, got %+v", cachedNID, item)
	}
}

func TestResolveNamespace_DryRunPlansWithoutWriting(t *testing.T) {
	// Arrange.
	var gets, writes int
	handler := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method != http.MethodGet {
			writes++
			w.WriteHeader(http.StatusCreated)
			return
		}
		gets++
		_, _ = w.Write([]byte(emptyListJSON))
	}
	e, cleanup := newExporterWithServer(t, handler)
	defer cleanup()
	e.Cache.SetDryRun(true)

	for call := 1; call <= 2; call++ {
		// Act.
		item, err := e.Cache.ResolveNamespace("TestNS-Planned")

		// Assert.
		if err != nil || item == nil || !item.Planned || item.ID != uuid.Nil {
			t.Fatalf("call %d = (%+v, %v), want a Planned nil-ID placeholder", call, item, err)
		}
	}
	if gets != 1 || writes != 0 {
		t.Errorf("requests = %d GET and %d writes, want 1 GET and no writes", gets, writes)
	}
}
