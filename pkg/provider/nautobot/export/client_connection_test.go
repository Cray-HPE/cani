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
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTestConnection_SucceedsOn200(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusOK, `{"count":0,"results":[]}`))
	defer cleanup()

	if err := e.Client.TestConnection(context.Background()); err != nil {
		t.Fatalf("TestConnection() error = %v, want nil", err)
	}
	if calls != 1 {
		t.Errorf("expected exactly one connectivity request, got %d", calls)
	}
}

func TestTestConnection_ReturnsErrorOnNon200(t *testing.T) {
	var calls int
	e, cleanup := newExporterWithServer(t, jsonHandler(&calls, http.StatusForbidden, `{"detail":"denied"}`))
	defer cleanup()

	if err := e.Client.TestConnection(context.Background()); err == nil {
		t.Fatal("expected an error when Nautobot responds with 403")
	}
}

func TestTestConnection_ReturnsErrorOnTransportFailure(t *testing.T) {
	// Build a client against a server that is immediately shut down so the
	// connection attempt fails at the transport layer.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	client, err := NewNautobotClient(srv.URL, "test-token")
	if err != nil {
		srv.Close()
		t.Fatalf("NewNautobotClient: %v", err)
	}
	srv.Close() // close before the request so the dial fails

	if err := client.TestConnection(context.Background()); err == nil {
		t.Fatal("expected a transport error when the server is unreachable")
	}
}
