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
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// bulkArrayServer answers the bulk interface POST (a JSON array body) with the
// supplied response. Any other request receives an empty result set.
func bulkArrayServer(postCalls *int, status int, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodPost && strings.Contains(r.URL.Path, "dcim/interfaces") {
			*postCalls++
			w.WriteHeader(status)
			_, _ = w.Write([]byte(body))
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"count":0,"results":[]}`))
	}
}

// bulkFallbackServer fails the bulk array POST but succeeds for the per-item
// object POSTs the exporter falls back to. It distinguishes the two by the
// shape of the request body: a JSON array starts with '['.
func bulkFallbackServer(individualBody string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodPost && strings.Contains(r.URL.Path, "dcim/interfaces") {
			raw, _ := io.ReadAll(r.Body)
			if strings.HasPrefix(strings.TrimSpace(string(raw)), "[") {
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"detail":"bulk create unsupported"}`))
				return
			}
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(individualBody))
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"count":0,"results":[]}`))
	}
}

// bulkItems builds n interface items, each on its own device, named eth0..ethN.
func bulkItems(n int) []bulkInterfaceItem {
	items := make([]bulkInterfaceItem, 0, n)
	for i := 0; i < n; i++ {
		name := fmt.Sprintf("eth%d", i)
		items = append(items, bulkInterfaceItem{
			DeviceID:   uuid.New(),
			DeviceName: fmt.Sprintf("device-%d", i),
			Spec:       interfaceSpec{Name: name, Type: "1000base-t"},
		})
	}
	return items
}

// -----------------------------------------------------------------------------
// createInterfacesBulk
// -----------------------------------------------------------------------------

func TestCreateInterfacesBulk_CreatesWholeBatchAndCaches(t *testing.T) {
	items := bulkItems(2)
	created := fmt.Sprintf(`[{"id":%q,"name":"eth0","display":"eth0"},{"id":%q,"name":"eth1","display":"eth1"}]`,
		uuid.NewString(), uuid.NewString())
	var postCalls int
	e, cleanup := newExporterWithServer(t, bulkArrayServer(&postCalls, http.StatusCreated, created))
	defer cleanup()
	seedActiveStatus(t, e, contentTypeInterface)

	result := &LoadResult{}
	if err := e.createInterfacesBulk(context.Background(), items, result); err != nil {
		t.Fatalf("createInterfacesBulk() error = %v", err)
	}
	if result.IfacesCreated != 2 {
		t.Errorf("IfacesCreated = %d, want 2", result.IfacesCreated)
	}
	if postCalls != 1 {
		t.Errorf("expected a single bulk POST, got %d", postCalls)
	}

	// Both created interfaces should be cached by device/name for cable creation.
	for _, item := range items {
		e.Cache.interfacesMu.RLock()
		_, ok := e.Cache.interfaces[interfaceCacheKey(item.DeviceID, item.Spec.Name)]
		e.Cache.interfacesMu.RUnlock()
		if !ok {
			t.Errorf("expected interface %s on %s to be cached", item.Spec.Name, item.DeviceID)
		}
	}
}

func TestCreateInterfacesBulk_EmptyItemsNoOp(t *testing.T) {
	var postCalls int
	e, cleanup := newExporterWithServer(t, bulkArrayServer(&postCalls, http.StatusCreated, `[]`))
	defer cleanup()
	seedActiveStatus(t, e)

	result := &LoadResult{}
	if err := e.createInterfacesBulk(context.Background(), nil, result); err != nil {
		t.Fatalf("createInterfacesBulk() error = %v", err)
	}
	if result.IfacesCreated != 0 || postCalls != 0 {
		t.Errorf("expected no work for an empty batch, got created=%d posts=%d", result.IfacesCreated, postCalls)
	}
}

func TestCreateInterfacesBulk_ErrorsWhenActiveStatusUnresolvable(t *testing.T) {
	// No "Active" status is seeded and the lookup returns an empty list, so the
	// bulk path fails before any interface is sent.
	var postCalls int
	e, cleanup := newExporterWithServer(t, bulkArrayServer(&postCalls, http.StatusCreated, `[]`))
	defer cleanup()

	result := &LoadResult{}
	if err := e.createInterfacesBulk(context.Background(), bulkItems(1), result); err == nil {
		t.Fatal("expected an error when the Active status cannot be resolved")
	}
}

func TestCreateInterfacesBulk_FallsBackToIndividualOnBatchError(t *testing.T) {
	individual := fmt.Sprintf(`{"id":%q,"name":"eth0","display":"eth0"}`, uuid.NewString())
	e, cleanup := newExporterWithServer(t, bulkFallbackServer(individual))
	defer cleanup()
	seedActiveStatus(t, e)

	result := &LoadResult{}
	if err := e.createInterfacesBulk(context.Background(), bulkItems(2), result); err != nil {
		t.Fatalf("createInterfacesBulk() error = %v", err)
	}
	if result.IfacesCreated != 2 {
		t.Errorf("IfacesCreated = %d, want 2 (created individually after bulk failure)", result.IfacesCreated)
	}
}

func TestCreateInterfacesBulk_ReturnsErrorWhenIndividualAlsoFails(t *testing.T) {
	// Every POST fails, so the bulk send and the per-item fallback both error,
	// and the collected errors are returned.
	var postCalls int
	e, cleanup := newExporterWithServer(t, bulkArrayServer(&postCalls, http.StatusInternalServerError, `{"detail":"boom"}`))
	defer cleanup()
	seedActiveStatus(t, e)

	result := &LoadResult{}
	if err := e.createInterfacesBulk(context.Background(), bulkItems(2), result); err == nil {
		t.Fatal("expected an error when both bulk and individual creates fail")
	}
}
