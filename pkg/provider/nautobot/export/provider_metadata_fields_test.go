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
	"strings"
	"testing"
)

func TestParseProviderMetadataFields_ReadsBothEntryForms(t *testing.T) {
	// Act.
	fields, err := ParseProviderMetadataFields([]string{
		"csm.xname", "csm.nid=node_id", "redfish.bmc.fqdn=bmc_fqdn", " hpcm.hpcm_uuid ",
		"csm.sub_role = subrole", "csm.xname",
	})

	// Assert.
	if err != nil {
		t.Fatalf("ParseProviderMetadataFields: %v", err)
	}
	want := []ProviderMetadataField{
		{Provider: "csm", Key: "xname", CustomField: "xname"},
		{Provider: "csm", Key: "nid", CustomField: "node_id"},
		{Provider: "redfish", Key: "bmc.fqdn", CustomField: "bmc_fqdn"},
		{Provider: "hpcm", Key: "hpcm_uuid", CustomField: "hpcm_uuid"},
		{Provider: "csm", Key: "sub_role", CustomField: "subrole"},
	}
	if !reflect.DeepEqual(fields, want) {
		t.Errorf("fields = %+v\nwant %+v", fields, want)
	}
}

func TestParseProviderMetadataFields_RefusesWhatItCannotSend(t *testing.T) {
	tests := []struct {
		name string
		list []string
		want string
	}{
		{"key with no provider", []string{"xname"}, `"xname"`},
		{"provider with no key", []string{"csm."}, `"csm."`},
		{"no provider before the dot", []string{".xname"}, `".xname"`},
		{"rename to nothing", []string{"csm.nid="}, `"csm.nid="`},
		{"key that is only a space", []string{"csm. =node_id"}, `"csm. =node_id"`},
		{"empty entry", []string{""}, `""`},
		{"two keys sent as one custom field", []string{"csm.xname", "hpcm.geoloc=xname"},
			`csm.xname and hpcm.geoloc are both sent as custom field "xname"`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Act.
			fields, err := ParseProviderMetadataFields(tc.list)

			// Assert.
			if err == nil {
				t.Fatalf("ParseProviderMetadataFields(%v) = %+v, want an error", tc.list, fields)
			}
			if !strings.Contains(err.Error(), "provider metadata field") || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error = %q, want it to say provider metadata field and %s", err, tc.want)
			}
		})
	}
}

func TestParseProviderMetadataFields_NoEntriesSendNothing(t *testing.T) {
	for _, list := range [][]string{nil, {}} {
		// Act.
		fields, err := ParseProviderMetadataFields(list)

		// Assert.
		if err != nil || len(fields) != 0 {
			t.Errorf("ParseProviderMetadataFields(%v) = %+v, %v; want none and no error", list, fields, err)
		}
	}
}
