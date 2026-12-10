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

	"github.com/google/uuid"
)

// ---------- LoadResult / ConflictInfo structs ----------

func TestLoadResultZeroValue(t *testing.T) {
	result := &LoadResult{}
	if result.CablesCreated != 0 {
		t.Error("expected zero value for CablesCreated")
	}
	if result.IfacesCreated != 0 {
		t.Error("expected zero value for IfacesCreated")
	}
}

func TestConflictInfoDiffs(t *testing.T) {
	ci := ConflictInfo{
		DeviceName: "test-device",
		ExistingID: uuid.New(),
		LocalID:    uuid.New(),
		Reason:     "already exists",
		Diffs: []FieldDiff{
			{Field: "status", LocalVal: "Active", RemoteVal: "Planned"},
		},
	}
	if len(ci.Diffs) != 1 {
		t.Fatalf("expected 1 diff, got %d", len(ci.Diffs))
	}
	if ci.Diffs[0].Field != "status" {
		t.Errorf("field = %q, want 'status'", ci.Diffs[0].Field)
	}
}

// ---------- printLoadSummary ----------

func TestPrintLoadSummaryAllBranches(t *testing.T) {
	e := &Exporter{Options: &ExporterOpts{}}

	// Test with all fields populated — exercises every branch
	result := &LoadResult{
		Created:            []string{"dev-1", "dev-2"},
		Updated:            []string{"dev-3"},
		Skipped:            []string{"dev-4"},
		Errors:             []string{"something failed"},
		Conflicts:          []ConflictInfo{{DeviceName: "dev-4", Diffs: []FieldDiff{{Field: "status", LocalVal: "Active", RemoteVal: "Planned"}}}},
		LocationsCreated:   []string{"DC1"},
		LocationsSkipped:   []string{"DC2"},
		RacksCreated:       []string{"Rack-A"},
		RacksSkipped:       1,
		IfacesCreated:      5,
		IfacesSkipped:      2,
		IfacesUnsupported:  1,
		ModulesCreated:     3,
		ModulesMoved:       2,
		ModulesSkipped:     1,
		ModulesMisplaced:   1,
		FrusCreated:        4,
		FrusSkipped:        2,
		CablesCreated:      10,
		CablesSkipped:      3,
		CablesConflicted:   2,
		VLANsCreated:       2,
		VLANsSkipped:       1,
		PrefixesCreated:    6,
		PrefixesSkipped:    2,
		IPAddressesCreated: 8,
		IPAddressesSkipped: 4,
	}

	// Should not panic — just prints to clog
	e.printLoadSummary(result)
}

func TestPrintLoadSummaryEmpty(t *testing.T) {
	e := &Exporter{Options: &ExporterOpts{}}
	result := &LoadResult{}

	// Empty result — most branches are skipped
	e.printLoadSummary(result)
}

// ---------- printConflictDiffs ----------

func TestPrintConflictDiffsNoDiffs(t *testing.T) {
	e := &Exporter{Options: &ExporterOpts{}}
	result := &LoadResult{
		Conflicts: []ConflictInfo{
			{DeviceName: "dev-1", Diffs: nil},
		},
	}
	// Should return early since no conflict has diffs
	e.printConflictDiffs(result)
}

func TestPrintConflictDiffsWithDiffs(t *testing.T) {
	e := &Exporter{Options: &ExporterOpts{}}
	result := &LoadResult{
		Conflicts: []ConflictInfo{
			{
				DeviceName: "dev-conflict",
				Diffs: []FieldDiff{
					{Field: "status", LocalVal: "Active", RemoteVal: "Planned"},
					{Field: "role", LocalVal: "Server", RemoteVal: "Switch"},
				},
			},
		},
	}
	// Should print the diffs without panicking
	e.printConflictDiffs(result)
}

func TestPrintConflictDiffsEmptyConflicts(t *testing.T) {
	e := &Exporter{Options: &ExporterOpts{}}
	result := &LoadResult{
		Conflicts: []ConflictInfo{},
	}
	e.printConflictDiffs(result)
}

// ---------- printDeviceDiffs ----------

func TestPrintDeviceDiffsNoDiffs(t *testing.T) {
	// Should not panic or output when diffs is empty
	printDeviceDiffs("test-device", nil)
	printDeviceDiffs("test-device", []FieldDiff{})
}

func TestPrintDeviceDiffsWithDiffs(t *testing.T) {
	diffs := []FieldDiff{
		{Field: "status", LocalVal: "Active", RemoteVal: "Planned"},
		{Field: "role", LocalVal: "Server", RemoteVal: "Switch"},
		{Field: "location", LocalVal: "DC1", RemoteVal: "DC2"},
	}
	// Should not panic — just prints to clog
	printDeviceDiffs("diff-device", diffs)
}

// ---------- printLoadSummary conflict without diffs ----------

func TestPrintLoadSummaryConflictNoDiffs(t *testing.T) {
	e := &Exporter{}
	result := &LoadResult{
		Skipped: []string{"dev-5"},
		Conflicts: []ConflictInfo{
			{DeviceName: "dev-5", Diffs: nil},
		},
	}
	e.printLoadSummary(result)
}
