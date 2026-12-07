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
	"strings"
	"testing"

	"github.com/google/uuid"
)

// TestFindMatchingModule_NamesTheModuleTheMergeWouldUse verifies the lookup
// returns the stored module an incoming one would be merged onto, by the
// merge's own order: its identity before its name, and nothing when neither
// matches.
//
// Why it matters: a caller that needs to know before merging whether a
// module is new, the sheet import for one, must reach the answer the merge
// reaches, or it would treat as new a module the merge then folds into
// another.
// Inputs: a stored spare named nic-1 and a stored module with serial SN-2;
// incoming modules matching by name, by serial under another name, and by
// neither. Outputs: nic-1, the SN-2 module, and nil.
// Data choice: the serial match carries the stored spare's name as well, so
// only the identity-first order can explain which module is returned.
func TestFindMatchingModule_NamesTheModuleTheMergeWouldUse(t *testing.T) {
	inv := NewInventory()
	byName := &CaniModuleType{ID: uuid.New(), Name: "nic-1"}
	bySerial := &CaniModuleType{ID: uuid.New(), Name: "nic-2", Serial: "SN-2"}
	inv.Modules[byName.ID], inv.Modules[bySerial.ID] = byName, bySerial

	named, errNamed := inv.FindMatchingModule(&CaniModuleType{ID: uuid.New(), Name: "nic-1"})
	identified, errIdentified := inv.FindMatchingModule(&CaniModuleType{ID: uuid.New(), Name: "nic-1", Serial: "sn-2"})
	missing, errMissing := inv.FindMatchingModule(&CaniModuleType{ID: uuid.New(), Name: "nic-9"})

	if errNamed != nil || errIdentified != nil || errMissing != nil {
		t.Fatalf("errors = %v, %v, %v; want none", errNamed, errIdentified, errMissing)
	}
	if named != byName {
		t.Errorf("by name = %v, want the stored nic-1", named)
	}
	if identified != bySerial {
		t.Errorf("by serial = %v, want the stored module with serial SN-2, which outranks the shared name", identified)
	}
	if missing != nil {
		t.Errorf("no match = %v, want nil", missing)
	}
}

// TestFindMatchingModule_RefusesAnIdentityTwoModulesShare verifies an
// incoming module whose serial names one stored module and whose asset tag
// names another is an error, as it is for the merge.
//
// Why it matters: folding the module into either would leave two records
// claiming one identity; the caller has to hear that before it chooses a
// module to update.
// Inputs: stored modules with serial SN-1 and with asset tag A-1; an
// incoming module carrying both. Outputs: no module and an error that
// counts the two.
// Data choice: a serial and an asset tag are the two identities a module
// records, so one of each is the smallest conflict.
func TestFindMatchingModule_RefusesAnIdentityTwoModulesShare(t *testing.T) {
	inv := NewInventory()
	for _, m := range []*CaniModuleType{{ID: uuid.New(), Serial: "SN-1"}, {ID: uuid.New(), AssetTag: "A-1"}} {
		inv.Modules[m.ID] = m
	}

	got, err := inv.FindMatchingModule(&CaniModuleType{ID: uuid.New(), Serial: "SN-1", AssetTag: "A-1"})

	if got != nil || err == nil || !strings.Contains(err.Error(), "matches 2 existing modules") {
		t.Errorf("FindMatchingModule = %v, %v; want no module and an error counting 2 existing modules", got, err)
	}
}
