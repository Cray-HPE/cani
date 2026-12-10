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
	"testing"

	"github.com/google/uuid"
)

func TestCreateLocationFromCani_ErrorsWhenParentNotCreated(t *testing.T) {
	locTypeID, createdLocID := uuid.New(), uuid.New()
	var locPosts int
	e, cleanup := newExporterWithServer(t, locationCreateHandler(locTypeID, createdLocID, http.StatusCreated, emptyListJSON, &locPosts))
	defer cleanup()
	seedActiveStatus(t, e)

	loc := newCaniLocation("DC1", "Section")
	loc.Parent = uuid.New() // references a parent absent from createdMap

	result := &LoadResult{}
	if _, err := e.createLocationFromCani(context.Background(), loc, map[uuid.UUID]uuid.UUID{}, result); err == nil {
		t.Fatal("expected an error when the parent has not yet been created")
	}
	if locPosts != 0 {
		t.Errorf("expected no create POST when the parent FK is unresolved, got %d", locPosts)
	}
}

func TestCreateLocationFromCani_DryRunSkipsCreate(t *testing.T) {
	locTypeID, createdLocID := uuid.New(), uuid.New()
	var locPosts int
	e, cleanup := newExporterWithServer(t, locationCreateHandler(locTypeID, createdLocID, http.StatusCreated, emptyListJSON, &locPosts))
	defer cleanup()
	seedActiveStatus(t, e)
	e.Options.DryRun = true

	loc := newCaniLocation("DC1", "Section")

	result := &LoadResult{}
	got, err := e.createLocationFromCani(context.Background(), loc, map[uuid.UUID]uuid.UUID{}, result)
	if err != nil {
		t.Fatalf("createLocationFromCani() error = %v", err)
	}
	if got != uuid.Nil {
		t.Errorf("dry-run returned ID = %s, want Nil", got)
	}
	if locPosts != 0 {
		t.Errorf("expected no create POST in dry-run, got %d", locPosts)
	}
	// The location is cached by name so downstream phases can resolve it.
	e.Cache.locationsMu.RLock()
	_, ok := e.Cache.locations["DC1"]
	e.Cache.locationsMu.RUnlock()
	if !ok {
		t.Error("expected DC1 to be cached even in dry-run")
	}
}

func TestCreateLocationFromCani_ReturnsErrorOnNon201(t *testing.T) {
	locTypeID, createdLocID := uuid.New(), uuid.New()
	var locPosts int
	e, cleanup := newExporterWithServer(t, locationCreateHandler(locTypeID, createdLocID, http.StatusBadRequest, emptyListJSON, &locPosts))
	defer cleanup()
	seedActiveStatus(t, e)

	loc := newCaniLocation("DC1", "Section")

	result := &LoadResult{}
	if _, err := e.createLocationFromCani(context.Background(), loc, map[uuid.UUID]uuid.UUID{}, result); err == nil {
		t.Fatal("expected an error when the location create responds with 400")
	}
}
