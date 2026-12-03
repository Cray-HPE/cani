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
package transform

import (
	"encoding/json"
	"testing"

	"github.com/Cray-HPE/cani/pkg/devicetypes"
	nautobotapi "github.com/Cray-HPE/cani/pkg/nautobot"
	"github.com/google/uuid"
)

// fromJSON decodes a Nautobot object the way the API returns it.
func fromJSON[T any](t *testing.T, raw map[string]any) T {
	t.Helper()
	data, _ := json.Marshal(raw)
	var out T
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatalf("decode %T: %v", out, err)
	}
	return out
}

// TestApplyDevicePlatforms verifies each imported device takes the name of
// the platform it records in Nautobot, and that a device without one, or on
// a platform the fetch did not return, is left without.
//
// Why it matters: an import that drops the platform makes the next export
// send none, so a round trip loses what Fabric Lifecycle requires of a
// switch.
// Inputs: three Nautobot devices, on Cumulus Linux, on no platform, and on a
// platform missing from the platform list.
// Outputs: one device set, to "Cumulus Linux", and the other two empty.
// Data choice: the missing platform shows a reference is never named by its
// URL.
func TestApplyDevicePlatforms(t *testing.T) {
	cumulusNB, unknownNB := uuid.New(), uuid.New()
	leafNB, serverNB, strayNB := uuid.New(), uuid.New(), uuid.New()
	leaf, server, stray := &devicetypes.CaniDeviceType{ID: uuid.New()}, &devicetypes.CaniDeviceType{ID: uuid.New()}, &devicetypes.CaniDeviceType{ID: uuid.New()}
	devices := map[uuid.UUID]*devicetypes.CaniDeviceType{leaf.ID: leaf, server.ID: server, stray.ID: stray}
	deviceMap := map[uuid.UUID]uuid.UUID{leafNB: leaf.ID, serverNB: server.ID, strayNB: stray.ID}
	raw := []nautobotapi.Device{
		fromJSON[nautobotapi.Device](t, map[string]any{"id": leafNB, "platform": map[string]any{"id": cumulusNB}}),
		fromJSON[nautobotapi.Device](t, map[string]any{"id": serverNB, "platform": nil}),
		fromJSON[nautobotapi.Device](t, map[string]any{"id": strayNB, "platform": map[string]any{"id": unknownNB, "url": "http://nb/api/dcim/platforms/x/"}}),
	}
	platforms := []nautobotapi.Platform{fromJSON[nautobotapi.Platform](t, map[string]any{"id": cumulusNB, "name": "Cumulus Linux"})}

	set := ApplyDevicePlatforms(devices, deviceMap, raw, platforms)

	if set != 1 || leaf.Platform != "Cumulus Linux" || server.Platform != "" || stray.Platform != "" {
		t.Errorf("set = %d, platforms = %q, %q, %q; want 1, Cumulus Linux and two empty",
			set, leaf.Platform, server.Platform, stray.Platform)
	}
}
