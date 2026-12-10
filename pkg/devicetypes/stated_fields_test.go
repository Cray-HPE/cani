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

import "testing"

func TestStatedFieldsOf_TellsAStatedZeroFromAFieldLeftOut(t *testing.T) {
	const pdu, blade = "hpe-metered-3ph-rack-pdu", "hpe-crayex-ex235a-compute-blade"
	for _, slug := range []string{pdu, blade} {
		dt, ok := GetBySlug(slug)
		if !ok {
			t.Fatalf("built-in type %q is not loaded", slug)
		}
		if dt.UHeight != 0 || dt.IsFullDepth {
			t.Fatalf("%s loads with UHeight=%d IsFullDepth=%v; the test needs zero values", slug, dt.UHeight, dt.IsFullDepth)
		}
	}

	if got, want := StatedFieldsOf(pdu), (StatedFields{UHeight: true, IsFullDepth: true}); got != want {
		t.Errorf("StatedFieldsOf(%q) = %+v, want %+v", pdu, got, want)
	}
	if got := StatedFieldsOf(blade); got != (StatedFields{}) {
		t.Errorf("StatedFieldsOf(%q) = %+v, want neither field stated", blade, got)
	}
	if got := StatedFieldsOf("no-library-has-this-slug"); got != (StatedFields{}) {
		t.Errorf("StatedFieldsOf(unknown slug) = %+v, want neither field stated", got)
	}
}

func TestStatedFieldsIn_ReadsWhichKeysADefinitionHas(t *testing.T) {
	const bladeAndPDU = "slug: blade\nmodel: Blade\n---\nslug: pdu\nu_height: 0\nis_full_depth: false\n"
	both := StatedFields{UHeight: true, IsFullDepth: true}
	tests := []struct {
		name string
		file string
		slug string
		want StatedFields
	}{
		{"zero and false", "slug: a\nu_height: 0\nis_full_depth: false\n", "a", both},
		{"two and true", "slug: b\nu_height: 2\nis_full_depth: true\n", "b", both},
		{"both left out", "slug: c\nmodel: Blade\n", "c", StatedFields{}},
		{"key with no value", "slug: d\nu_height:\nis_full_depth: ~\n", "d", StatedFields{}},
		{"not YAML", "slug: e\n\tu_height: [", "e", StatedFields{}},
		{"second definition in a file", bladeAndPDU, "pdu", both},
		{"first definition in a file", bladeAndPDU, "blade", StatedFields{}},
		{"slug the file does not define", bladeAndPDU, "chassis", StatedFields{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := statedFieldsIn([]byte(tc.file), tc.slug)

			if got != tc.want {
				t.Errorf("statedFieldsIn(%q) = %+v, want %+v", tc.slug, got, tc.want)
			}
		})
	}
}

func TestStatedFieldsOf_AnswersForTheBuiltInLibraryAlone(t *testing.T) {
	const slug = "hpe-metered-3ph-rack-pdu"
	builtin, ok := allDeviceTypes[slug]
	if !ok || StatedFieldsOf(slug) != (StatedFields{UHeight: true, IsFullDepth: true}) {
		t.Fatalf("built-in type %q must be loaded and state both fields for this test", slug)
	}
	t.Cleanup(func() { allDeviceTypes[slug] = builtin })
	allDeviceTypes[slug] = CaniDeviceType{Slug: slug, Model: "Local PDU", Source: "local:/tmp/types"}

	got := StatedFieldsOf(slug)

	if got != (StatedFields{}) {
		t.Errorf("StatedFieldsOf(type from a directory) = %+v, want neither field stated", got)
	}
}
