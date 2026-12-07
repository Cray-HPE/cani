/*
 *
 *  MIT License
 *
 *  (C) Copyright 2023-2026 Hewlett Packard Enterprise Development LP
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
package update

import (
	"fmt"

	"github.com/Cray-HPE/cani/internal/util/validate"
	"github.com/Cray-HPE/cani/pkg/datastores"
	"github.com/Cray-HPE/cani/pkg/devicetypes"
)

// labelGuard remembers the role and the status an object had before an
// update, so that the ones the update gives it, by --role, --status or
// --set, are checked as `add` checks them, whichever flag set them.
type labelGuard struct {
	role, status string
}

// guardLabels notes the role and status of an object about to be updated.
func guardLabels(meta *devicetypes.ObjectMeta) labelGuard {
	return labelGuard{role: meta.Role, status: meta.Status}
}

// check validates the role and status the update gave the object, when it
// changed them: the status must be a builtin status or one the catalog
// registers and is stored under its canonical name, and the role must not
// be one the catalog rules out. Both are judged against the inventory as it
// was, so the object's own new role does not count as one already in use.
// A value the update cleared is not checked.
func (g labelGuard) check(inv *devicetypes.Inventory, contentType string, meta *devicetypes.ObjectMeta) error {
	given := guardLabels(meta)
	meta.Role, meta.Status = g.role, g.status
	if given.status != g.status && given.status != "" {
		canonical, err := validate.StatusWithInventory(given.status, inv)
		if err != nil {
			return err
		}
		given.status = canonical
	}
	if given.role != g.role {
		if err := validate.Role(inv, contentType, given.role); err != nil {
			return err
		}
	}
	meta.Role, meta.Status = given.role, given.status
	return nil
}

// commitUpdate rebuilds the relationships the inventory derives, so that an
// update which broke one is refused rather than persisted, and saves the
// inventory.
func commitUpdate(inventory *devicetypes.Inventory) error {
	if result := inventory.VerifyParentChildRelationships(); result.HasErrors() {
		return fmt.Errorf("relationship errors: %v", result.Errors)
	}
	if err := datastores.Datastore.Save(inventory); err != nil {
		return fmt.Errorf("failed to save inventory: %w", err)
	}
	return nil
}
