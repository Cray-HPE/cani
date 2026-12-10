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

// deviceObjectJSON renders a single Nautobot device object (as returned by the
// retrieve endpoint).
func deviceObjectJSON(id uuid.UUID, name string) string {
	return fmt.Sprintf(`{"id":%q,"name":%q,"display":%q}`, id.String(), name, name)
}

// -----------------------------------------------------------------------------
// fetchFullDeviceByID — GET /dcim/devices/{id}/
// -----------------------------------------------------------------------------

func TestFetchFullDeviceByID_ReturnsDevice(t *testing.T) {
	id := uuid.New()
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusOK, deviceObjectJSON(id, "compute-001")))
	defer cleanup()

	dev, err := e.fetchFullDeviceByID(context.Background(), id)
	if err != nil {
		t.Fatalf("fetchFullDeviceByID() error = %v", err)
	}
	if dev == nil || ptrStr(dev.Name) != "compute-001" {
		t.Errorf("expected device compute-001, got %+v", dev)
	}
}

func TestFetchFullDeviceByID_ReturnsErrorOnNon200(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusNotFound, `{}`))
	defer cleanup()

	if _, err := e.fetchFullDeviceByID(context.Background(), uuid.New()); err == nil {
		t.Fatal("expected an error when device retrieve responds with 404")
	}
}

func TestFetchFullDeviceByID_ReturnsErrorOnServerError(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusInternalServerError, `{}`))
	defer cleanup()

	if _, err := e.fetchFullDeviceByID(context.Background(), uuid.New()); err == nil {
		t.Fatal("expected an error when device retrieve responds with 500")
	}
}

// -----------------------------------------------------------------------------
// fetchFullDevice — GET /dcim/devices/?name=
// -----------------------------------------------------------------------------

func TestFetchFullDevice_ReturnsFirstMatch(t *testing.T) {
	id := uuid.New()
	body := fmt.Sprintf(`{"count":1,"results":[%s]}`, deviceObjectJSON(id, "spine-01"))
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusOK, body))
	defer cleanup()

	dev, err := e.fetchFullDevice(context.Background(), "spine-01")
	if err != nil {
		t.Fatalf("fetchFullDevice() error = %v", err)
	}
	if dev == nil || ptrStr(dev.Name) != "spine-01" {
		t.Errorf("expected device spine-01, got %+v", dev)
	}
}

func TestFetchFullDevice_ReturnsErrorWhenAbsent(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusOK, `{"count":0,"results":[]}`))
	defer cleanup()

	if _, err := e.fetchFullDevice(context.Background(), "ghost"); err == nil {
		t.Fatal("expected an error when no device matches the name")
	}
}

func TestFetchFullDevice_ReturnsErrorOnNon200(t *testing.T) {
	handler := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.Contains(r.URL.Path, "dcim/devices") {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = io.WriteString(w, `{}`)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, `{}`)
	}
	e, cleanup := newExporterWithServer(t, handler)
	defer cleanup()

	if _, err := e.fetchFullDevice(context.Background(), "spine-01"); err == nil {
		t.Fatal("expected an error when the device list responds with 500")
	}
}
