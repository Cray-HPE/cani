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
package devicetypes

import (
	"reflect"
	"testing"

	"github.com/google/uuid"
)

// TestMergeTransformResult_ReturnsWhatItChanged verifies that the summary
// of a merge lists what the merge did to the inventory: the objects it
// added and the stored values it changed, and nothing when it is given the
// same result again.
//
// Why it matters: the command that imports prints this list as its report,
// and a run that saves nothing prints it as the preview. It has to be what
// the merge did. A list made from what the result asked for would show a
// device the merge left out as added, and a blank the merge ignored as a
// cleared value.
// Inputs: the inventory of every kind, and a result that restates the
// server srv1 with a new serial number and no model, adds a server srv2
// with one port to the same rack, and adds a server srv3 of a type the
// hardware library does not have. The result is merged twice. Outputs: the
// first summary lists srv2 and its port as added and srv1's serial as the
// one changed value; the second summary has no changes.
// Data choice: the merge leaves a device of an unknown type out and keeps
// a stored model when the incoming one is blank, so srv3 and srv1's model
// are where a list made from the result would differ from what was done.
func TestMergeTransformResult_ReturnsWhatItChanged(t *testing.T) {
	inv := changeInventory(t)
	restated, added, port, unknown := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	result := &TransformResult{Devices: map[uuid.UUID]*CaniDeviceType{
		restated: {ID: restated, Name: "srv1", Serial: "S-2", Parent: chRack, RackPosition: 10, Face: "front"},
		added: {
			ID: added, Name: "srv2", Model: "DL380", UHeight: 2, Parent: chRack, RackPosition: 20, Face: "front",
			Interfaces: []InterfaceSpec{{ID: port, Name: "eth0", Type: "1000base-t"}},
		},
		unknown: {ID: unknown, Name: "srv3", Slug: "not-in-the-library", Parent: chRack, RackPosition: 30, Face: "front"},
	}}

	first, err := inv.MergeTransformResult(result)
	if err != nil {
		t.Fatalf("first merge: %v", err)
	}
	second, err := inv.MergeTransformResult(result)
	if err != nil {
		t.Fatalf("second merge: %v", err)
	}

	if got, want := named(first.Changes.Added), []string{"device srv2", "interface srv2:eth0"}; !reflect.DeepEqual(got, want) {
		t.Errorf("added = %q, want %q", got, want)
	}
	wantChanged := []ObjectChange{{Kind: KindDevice, ID: chServer, Name: "srv1", Fields: []FieldChange{{"serial", "S-1", "S-2"}}}}
	if !reflect.DeepEqual(first.Changes.Changed, wantChanged) || len(first.Changes.Removed) != 0 {
		t.Errorf("changed = %+v and removed = %+v, want %+v and nothing", first.Changes.Changed, first.Changes.Removed, wantChanged)
	}
	if !second.Changes.Empty() {
		t.Errorf("changes of the same result merged again = %+v, want none", second.Changes)
	}
}
