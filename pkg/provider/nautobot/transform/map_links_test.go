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
	"fmt"
	"reflect"
	"testing"

	"github.com/Cray-HPE/cani/pkg/devicetypes"
	nautobotapi "github.com/Cray-HPE/cani/pkg/nautobot"
	"github.com/google/uuid"
)

// setNBTags fills a generated `Tags *[]struct{Id ...}` field from tag UUIDs
// through JSON, so the test never names the anonymous element type.
func setNBTags(t *testing.T, field any, ids ...uuid.UUID) {
	t.Helper()
	refs := make([]map[string]string, len(ids))
	for i, id := range ids {
		refs[i] = map[string]string{"id": id.String()}
	}
	raw, _ := json.Marshal(refs)
	if err := json.Unmarshal(raw, field); err != nil {
		t.Fatalf("setting tags: %v", err)
	}
}

func nbTag(id uuid.UUID, name string) nautobotapi.Tag {
	return nautobotapi.Tag{Id: oaPtr(id), Name: name}
}

func external(nbID uuid.UUID) devicetypes.ObjectMeta {
	return devicetypes.ObjectMeta{ExternalIDs: map[string]uuid.UUID{externalIDKeyNautobot: nbID}}
}

func TestLinkTagsNamesTagsOnRecordsAndInterfaceSpecs(t *testing.T) {
	alpha, beta, unknown := uuid.New(), uuid.New(), uuid.New()
	devNB, ifaceNB, prefixNB, quietNB := uuid.New(), uuid.New(), uuid.New(), uuid.New()

	raw := &RawData{Tags: []nautobotapi.Tag{nbTag(alpha, "alpha"), nbTag(beta, "beta")}}
	raw.Devices = []nautobotapi.Device{{Id: oaPtr(devNB)}, {Id: oaPtr(quietNB)}}
	setNBTags(t, &raw.Devices[0].Tags, beta, unknown, alpha)
	raw.Interfaces = []nautobotapi.Interface{{Id: oaPtr(ifaceNB)}}
	setNBRef(&raw.Interfaces[0].Device, devNB)
	setNBTags(t, &raw.Interfaces[0].Tags, alpha)
	raw.Prefixes = []nautobotapi.Prefix{{Id: oaPtr(prefixNB)}}
	setNBTags(t, &raw.Prefixes[0].Tags, beta)

	devID, quietID, prefixID := uuid.New(), uuid.New(), uuid.New()
	result := &devicetypes.TransformResult{
		Devices: map[uuid.UUID]*devicetypes.CaniDeviceType{
			devID:   {ID: devID, ObjectMeta: external(devNB), Interfaces: []devicetypes.InterfaceSpec{{ID: ifaceNB, Name: "eth0"}}},
			quietID: {ID: quietID, ObjectMeta: external(quietNB)},
		},
		Prefixes: map[uuid.UUID]*devicetypes.CaniPrefix{prefixID: {ID: prefixID, ObjectMeta: external(prefixNB)}},
	}

	LinkTags(result, raw)

	if got := result.Devices[devID].Tags; !reflect.DeepEqual(got, []string{"alpha", "beta"}) {
		t.Fatalf("device tags = %v", got)
	}
	if got := result.Devices[devID].Interfaces[0].Tags; !reflect.DeepEqual(got, []string{"alpha"}) {
		t.Fatalf("interface tags = %v", got)
	}
	if got := result.Prefixes[prefixID].Tags; !reflect.DeepEqual(got, []string{"beta"}) {
		t.Fatalf("prefix tags = %v", got)
	}
	if got := result.Devices[quietID].Tags; got != nil {
		t.Fatalf("untagged device must keep nil tags, got %v", got)
	}
}

func TestLinkPrimaryIPsResolvesThroughImportedAddresses(t *testing.T) {
	devNB, ip4NB, ip6NB := uuid.New(), uuid.New(), uuid.New()
	raw := []nautobotapi.Device{{Id: oaPtr(devNB)}}
	setNBRef(&raw[0].PrimaryIp4, ip4NB)
	setNBRef(&raw[0].PrimaryIp6, ip6NB)

	devID, ip4ID := uuid.New(), uuid.New()
	result := &devicetypes.TransformResult{
		Devices:     map[uuid.UUID]*devicetypes.CaniDeviceType{devID: {ID: devID, ObjectMeta: external(devNB)}},
		IPAddresses: map[uuid.UUID]*devicetypes.CaniIPAddress{ip4ID: {ID: ip4ID, Address: "10.0.0.5/24", ObjectMeta: external(ip4NB)}},
	}

	LinkPrimaryIPs(result, raw)

	device := result.Devices[devID]
	if device.PrimaryIPv4 != ip4ID || device.PrimaryIPv6 != uuid.Nil {
		t.Fatalf("primary IPs = v4 %s, v6 %s; want v4 %s, v6 nil", device.PrimaryIPv4, device.PrimaryIPv6, ip4ID)
	}
}

func TestTagNamesToleratesNonSliceInput(t *testing.T) {
	var none *[]struct{ Id *string }
	for _, in := range []any{none, "not a slice"} {
		if got := tagNames(in, map[uuid.UUID]string{}); got != nil {
			t.Fatalf("tagNames(%s) = %v, want nil", fmt.Sprintf("%T", in), got)
		}
	}
}
