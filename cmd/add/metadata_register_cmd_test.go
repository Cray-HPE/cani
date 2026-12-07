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
package add

import (
	"bytes"
	"log"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/Cray-HPE/cani/internal/testutil/cmdtest"
	"github.com/Cray-HPE/cani/pkg/devicetypes"
)

// addRole runs `add metadata role` with the flags on the inventory and
// returns the inventory the store then holds, what was logged, and the
// command's error.
func addRole(t *testing.T, inventory *devicetypes.Inventory, name string, flags map[string][]string) (*devicetypes.Inventory, string, error) {
	t.Helper()
	var logged bytes.Buffer
	log.SetOutput(&logged)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	harness := cmdtest.New(t, newMetadataCommand(), newMetadataRoleCommand(), inventory)
	err := harness.Run(t, flags, name)
	return harness.Inventory(), logged.String(), err
}

// TestAddMetadataRegistersAStoredNameForMoreContentTypes verifies `add
// metadata role` on a role the catalog holds adds the content types it
// names, and is refused when it would register nothing new or was given a
// colour.
//
// Why it matters: a role is refused on a kind of object it is not
// registered for, and the refusal names this command as the way to register
// it. The command answered "already exists" for any name the catalog held,
// so a role imported from Nautobot for devices could not be given to a
// rack.
// Inputs: the role Compute, added for devices with a colour; then the same
// command for racks; for racks again; and for modules with another colour.
// Outputs: Compute registered for devices and racks, in its first colour,
// and a line that says so; an error for the repeat; and an error for the
// colour that leaves the role as it was.
// Data choice: the last command would register a new content type, so only
// its colour is the reason it is refused.
func TestAddMetadataRegistersAStoredNameForMoreContentTypes(t *testing.T) {
	// Arrange.
	added, _, err := addRole(t, nil, "Compute", map[string][]string{"content-types": {"dcim.device"}, "color": {"9e9e9e"}})
	if err != nil {
		t.Fatalf("add metadata role: unexpected error: %v", err)
	}
	want := []devicetypes.MetadataEntry{{Name: "Compute", Color: "9e9e9e", Weight: 1000, ContentTypes: []string{"dcim.device", "dcim.rack"}}}

	// Act.
	widened, line, widenErr := addRole(t, added, "Compute", map[string][]string{"content-types": {"dcim.rack"}})
	repeated, _, repeatErr := addRole(t, widened, "Compute", map[string][]string{"content-types": {"dcim.rack"}})
	recoloured, _, colourErr := addRole(t, repeated, "Compute", map[string][]string{"content-types": {"dcim.module"}, "color": {"ff0000"}})

	// Assert.
	if widenErr != nil || !strings.Contains(line, `Role "Compute" is now registered for dcim.device, dcim.rack`) {
		t.Errorf("registering for racks: error %v, logged %q", widenErr, line)
	}
	if repeatErr == nil || !strings.Contains(repeatErr.Error(), `role "Compute" is already registered for dcim.rack`) {
		t.Errorf("registering for racks again: error = %v, want it refused as already registered", repeatErr)
	}
	if colourErr == nil || !strings.Contains(colourErr.Error(), "--color") {
		t.Errorf("registering with another colour: error = %v, want it to name --color", colourErr)
	}
	if got := recoloured.ListMetadata("roles"); !reflect.DeepEqual(got, want) {
		t.Errorf("roles = %+v, want %+v", got, want)
	}
}
