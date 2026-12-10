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
	"reflect"
	"testing"

	"github.com/Cray-HPE/cani/pkg/devicetypes"
	"github.com/google/uuid"
)

func TestCustomFieldProjection_SendsCustomFieldsAndNoProviderMetadata(t *testing.T) {
	// Arrange.
	meta := &devicetypes.ObjectMeta{
		CustomFields: map[string]any{"owner": "ops", "tier": "gold"},
		ProviderMetadata: map[string]any{
			"csm":      map[string]any{"owner": "csm-owner", "xname": "x3000c0s1b0"},
			"nautobot": map[string]any{"location": "dc-9"},
			"cost":     "cc-4411",
		},
	}

	// Act.
	set := customFieldProjection(nil).of(meta)

	// Assert.
	if want := map[string]any{"owner": "ops", "tier": "gold"}; !reflect.DeepEqual(set.values, want) {
		t.Errorf("values = %v, want %v", set.values, want)
	}
	if len(set.overridden) != 0 {
		t.Errorf("overridden = %v, want none", set.overridden)
	}
}

func TestCustomFieldProjection_SendsListedProviderKeys(t *testing.T) {
	tests := []struct {
		name           string
		list           []string
		custom         map[string]any
		want           map[string]any
		wantOverridden []string
	}{
		{
			name: "listed key under its own name",
			list: []string{"csm.xname"},
			want: map[string]any{"tier": "gold", "xname": "x3000c0s1b0"},
		},
		{
			name: "listed key under another name",
			list: []string{"csm.nid=node_id"},
			want: map[string]any{"tier": "gold", "node_id": 1001},
		},
		{
			name: "only the listed provider's copy of a key",
			list: []string{"redfish.owner"},
			want: map[string]any{"tier": "gold", "owner": "bmc-team"},
		},
		{
			name: "key the object's provider metadata does not hold",
			list: []string{"hpcm.hpcm_uuid", "csm.subRole"},
			want: map[string]any{"tier": "gold"},
		},
		{
			name: "key held only by another provider or outside any bucket",
			list: []string{"hpcm.owner", "csm.cost"},
			want: map[string]any{"tier": "gold"},
		},
		{
			name:           "replaces a different custom field and says so",
			list:           []string{"csm.owner"},
			custom:         map[string]any{"owner": "edited-in-nautobot"},
			want:           map[string]any{"tier": "gold", "owner": "csm-team"},
			wantOverridden: []string{"owner"},
		},
		{
			name:   "custom field an import read back agrees",
			list:   []string{"csm.nid=node_id"},
			custom: map[string]any{"node_id": float64(1001)},
			want:   map[string]any{"tier": "gold", "node_id": 1001},
		},
		{
			name:   "custom field an import read back as unset is not a different value",
			list:   []string{"csm.nid=node_id"},
			custom: map[string]any{"node_id": nil},
			want:   map[string]any{"tier": "gold", "node_id": 1001},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange.
			fields, err := ParseProviderMetadataFields(tc.list)
			if err != nil {
				t.Fatalf("ParseProviderMetadataFields(%v): %v", tc.list, err)
			}
			meta := &devicetypes.ObjectMeta{
				CustomFields: map[string]any{"tier": "gold"},
				ProviderMetadata: map[string]any{
					"csm":     map[string]any{"owner": "csm-team", "xname": "x3000c0s1b0", "nid": 1001},
					"redfish": map[string]any{"owner": "bmc-team"},
					"cost":    "cc-4411",
				},
			}
			for key, value := range tc.custom {
				meta.CustomFields[key] = value
			}

			// Act.
			set := customFieldProjection(fields).of(meta)

			// Assert.
			if !reflect.DeepEqual(set.values, tc.want) {
				t.Errorf("values = %#v\nwant %#v", set.values, tc.want)
			}
			var overridden []string
			for _, field := range set.overridden {
				overridden = append(overridden, field.CustomField)
			}
			if !reflect.DeepEqual(overridden, tc.wantOverridden) {
				t.Errorf("overridden = %v, want %v", overridden, tc.wantOverridden)
			}
		})
	}
}

func TestCustomFieldProjection_LeavesTheObjectsOwnFieldsAlone(t *testing.T) {
	// Arrange.
	meta := &devicetypes.ObjectMeta{
		CustomFields:     map[string]any{"tier": "gold"},
		ProviderMetadata: map[string]any{"csm": map[string]any{"xname": "x3000c0s1b0"}},
	}
	projection := customFieldProjection{{Provider: "csm", Key: "xname", CustomField: "xname"}}

	// Act.
	projection.payload(kindDevice, "cn-01", meta)

	// Assert.
	if want := map[string]any{"tier": "gold"}; !reflect.DeepEqual(meta.CustomFields, want) {
		t.Errorf("custom fields = %v, want them untouched: %v", meta.CustomFields, want)
	}
}

func TestCustomFieldProjection_KeepsFalseZeroEmptyAndNullValues(t *testing.T) {
	// Arrange.
	meta := &devicetypes.ObjectMeta{CustomFields: map[string]any{"active": false, "slots": 0, "note": "", "retired": nil}}

	// Act.
	payload := customFieldProjection(nil).of(meta).payload()

	// Assert.
	if payload == nil {
		t.Fatal("payload = nil, want four keys")
	}
	for key, want := range map[string]any{"active": false, "slots": 0, "note": "", "retired": nil} {
		got, ok := (*payload)[key]
		if !ok || got == nil || *got != want {
			t.Errorf("payload[%q] = %v, want a pointer to %v", key, got, want)
		}
	}
}

func TestCustomFieldProjection_SendsTheValueImportReadBack(t *testing.T) {
	// Arrange.
	meta := &devicetypes.ObjectMeta{
		CustomFields:     map[string]any{"vsx_role": "secondary"},
		ProviderMetadata: map[string]any{"csm": map[string]any{"vsx_role": "secondary"}},
	}
	meta.Merge(devicetypes.ObjectMeta{
		CustomFields: map[string]any{"vsx_role": "primary"},
		ExternalIDs:  map[string]uuid.UUID{"nautobot": uuid.New()},
	})

	// Act.
	set := customFieldProjection(nil).of(meta)

	// Assert.
	if set.values["vsx_role"] != "primary" || len(set.overridden) != 0 {
		t.Errorf("values = %v, overridden = %v, want primary and none", set.values, set.overridden)
	}
}

func TestCustomFieldProjection_NothingToSendYieldsNilPayload(t *testing.T) {
	// Arrange.
	projection := customFieldProjection(nil)
	providerOnly := &devicetypes.ObjectMeta{ProviderMetadata: map[string]any{"csm": map[string]any{"xname": "x3000"}}}

	// Act and assert.
	if got := projection.of(nil).payload(); got != nil {
		t.Errorf("payload(nil meta) = %v, want nil", got)
	}
	if got := projection.of(&devicetypes.ObjectMeta{Status: "Active"}).payload(); got != nil {
		t.Errorf("payload(no custom fields) = %v, want nil", got)
	}
	if got := projection.payload(kindDevice, "cn-01", providerOnly); got != nil {
		t.Errorf("payload(provider metadata only) = %v, want nil", got)
	}
}

func TestRecordDroppedCustomFields_CountsKeysMissingFromResponse(t *testing.T) {
	sent := nbCF(map[string]any{"tier": "gold", "owner": "ops", "note": ""})
	body := []byte(`{"id":"a","custom_fields":{"tier":"gold","note":""}}`)
	result := &LoadResult{}

	recordDroppedCustomFields("device", "compute-001", sent, body, result)

	if result.CustomFieldsDropped != 1 {
		t.Errorf("CustomFieldsDropped = %d, want 1", result.CustomFieldsDropped)
	}
	if lossyExportCount(result) != 1 {
		t.Errorf("lossyExportCount = %d, want 1", lossyExportCount(result))
	}
}

func TestRecordDroppedCustomFields_IgnoresBodiesThatSayNothing(t *testing.T) {
	sent := nbCF(map[string]any{"tier": "gold"})
	result := &LoadResult{}

	recordDroppedCustomFields("device", "d1", sent, []byte(`{"id":"a"}`), result)
	recordDroppedCustomFields("device", "d1", sent, nil, result)
	recordDroppedCustomFields("device", "d1", nil, []byte(`{"custom_fields":{}}`), result)

	if result.CustomFieldsDropped != 0 {
		t.Errorf("CustomFieldsDropped = %d, want 0", result.CustomFieldsDropped)
	}
}

func TestRecordDroppedCustomFields_NullValueStillArrived(t *testing.T) {
	result := &LoadResult{}

	recordDroppedCustomFields("device", "d1", nbCF(map[string]any{"note": ""}), []byte(`{"custom_fields":{"note":null}}`), result)

	if result.CustomFieldsDropped != 0 {
		t.Errorf("CustomFieldsDropped = %d, want 0", result.CustomFieldsDropped)
	}
}
