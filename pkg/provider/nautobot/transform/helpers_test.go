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
	"reflect"
	"testing"

	openapi_types "github.com/Cray-HPE/cani/internal/openapi/types"
	nautobotapi "github.com/Cray-HPE/cani/pkg/nautobot"
	"github.com/google/uuid"
)

// setNBRef sets the Id union of a Nautobot per-field reference struct to a UUID.
// field is a pointer to the (possibly anonymous) reference field, matching how
// the export layer builds request references; it lets tests populate a real
// Device/Cable/VLAN ref field without naming its anonymous struct type.
func setNBRef(field any, id uuid.UUID) {
	rv := reflect.ValueOf(field)
	if rv.Kind() != reflect.Pointer || rv.IsNil() {
		return
	}
	target := rv.Elem()
	if target.Kind() == reflect.Pointer {
		if target.IsNil() {
			if !target.CanSet() {
				return
			}
			target.Set(reflect.New(target.Type().Elem()))
		}
		target = target.Elem()
	}
	if target.Kind() != reflect.Struct {
		return
	}
	idField := target.FieldByName("Id")
	if !idField.IsValid() || !idField.CanSet() || idField.Kind() != reflect.Pointer {
		return
	}
	nv := reflect.New(idField.Type().Elem())
	if u, ok := nv.Interface().(json.Unmarshaler); ok {
		b, _ := json.Marshal(id)
		_ = u.UnmarshalJSON(b)
		idField.Set(nv)
	}
}

// oaPtr returns a pointer to an openapi_types.UUID copy of id.
func oaPtr(id uuid.UUID) *openapi_types.UUID {
	u := openapi_types.UUID(id)
	return &u
}

// nbCF wraps a flat custom-fields map in the Nautobot 3.2 pointer-value shape.
func nbCF(cf map[string]interface{}) *map[string]*interface{} {
	out := make(map[string]*interface{}, len(cf))
	for k, v := range cf {
		v := v
		out[k] = &v
	}
	return &out
}

// setNBValue sets the string ".Value" of a Nautobot label/value inline struct
// (e.g. Cable.Type, Cable.LengthUnit), allocating the pointer field as needed.
// field is a pointer to the (possibly anonymous) inline-struct field.
func setNBValue(field any, value string) {
	rv := reflect.ValueOf(field)
	if rv.Kind() != reflect.Pointer || rv.IsNil() {
		return
	}
	slot := rv.Elem()
	if slot.Kind() == reflect.Pointer {
		if slot.IsNil() {
			if !slot.CanSet() {
				return
			}
			slot.Set(reflect.New(slot.Type().Elem()))
		}
		slot = slot.Elem()
	}
	vf := slot.FieldByName("Value")
	if !vf.IsValid() || !vf.CanSet() || vf.Kind() != reflect.Pointer {
		return
	}
	ev := reflect.New(vf.Type().Elem())
	ev.Elem().SetString(value)
	vf.Set(ev)
}

// testRef mimics a Nautobot 3.2 per-field reference object (an Id union plus a
// Url) so the reflection-based ref helpers can be exercised without naming an
// anonymous per-field struct. Any generated *_Id union has the same shape, so
// Device_Status_Id stands in for all of them.
type testRef struct {
	Id  *nautobotapi.Device_Status_Id
	Url *string
}

type malformedReferenceID struct{}

func (malformedReferenceID) MarshalJSON() ([]byte, error) {
	return []byte(`{"unexpected":true}`), nil
}

type malformedReference struct {
	Id  malformedReferenceID
	Url *string
}

// makeStatusRefFromUUID creates a testRef whose Id union wraps the given UUID.
func makeStatusRefFromUUID(id uuid.UUID) testRef {
	var idUnion nautobotapi.Device_Status_Id
	_ = nautobotapi.SetRefUUID(&idUnion, id)
	return testRef{Id: &idUnion}
}

// makeObjectRefFromUUID builds an id-only Nautobot object reference from a UUID.
// The value-returning counterpart of the export package's makeObjectRef.
func makeObjectRefFromUUID(id uuid.UUID) testRef {
	return makeStatusRefFromUUID(id)
}

// makeInvalidIDUnion builds an Id union holding the integer variant. RefUUID
// then fails to decode it as a UUID, exercising the error path in refID.
func makeInvalidIDUnion() *nautobotapi.Device_Status_Id {
	var idUnion nautobotapi.Device_Status_Id
	_ = idUnion.FromDeviceStatusId1(123)
	return &idUnion
}

func strPtr(s string) *string { return &s }
func intPtr(v int) *int       { return &v }

// onlyValue returns the single value in a one-element map, failing the test
// otherwise. It lets a test fetch a mapper's lone result without indexing by a
// randomly generated CANI UUID.
func onlyValue[T any](t *testing.T, m map[uuid.UUID]*T) *T {
	t.Helper()
	if len(m) != 1 {
		t.Fatalf("expected exactly 1 element, got %d", len(m))
	}
	for _, v := range m {
		return v
	}
	return nil
}

func TestRefID(t *testing.T) {
	id := uuid.MustParse("11111111-1111-1111-1111-111111111111")

	tests := []struct {
		name     string
		ref      *testRef
		expected uuid.UUID
	}{
		{
			name:     "nil ref returns nil UUID",
			ref:      nil,
			expected: uuid.Nil,
		},
		{
			name:     "ref with nil Id returns nil UUID",
			ref:      &testRef{Id: nil},
			expected: uuid.Nil,
		},
		{
			name: "ref with valid UUID returns it",
			ref: func() *testRef {
				r := makeStatusRefFromUUID(id)
				return &r
			}(),
			expected: id,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := refID(tt.ref)
			if got != tt.expected {
				t.Errorf("refID() = %s, want %s", got, tt.expected)
			}
		})
	}
}

func TestRefIDVal(t *testing.T) {
	id := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	ref := makeStatusRefFromUUID(id)

	got := refIDVal(ref)
	if got != id {
		t.Errorf("refIDVal() = %s, want %s", got, id)
	}
}

func TestTenantRefID(t *testing.T) {
	id := uuid.MustParse("33333333-3333-3333-3333-333333333333")

	tests := []struct {
		name     string
		ref      *testRef
		expected uuid.UUID
	}{
		{
			name:     "nil ref returns nil UUID",
			ref:      nil,
			expected: uuid.Nil,
		},
		{
			name:     "ref with nil Id returns nil UUID",
			ref:      &testRef{Id: nil},
			expected: uuid.Nil,
		},
		{
			name: "ref with valid UUID returns it",
			ref: func() *testRef {
				r := makeObjectRefFromUUID(id)
				return &r
			}(),
			expected: id,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tenantRefID(tt.ref)
			if got != tt.expected {
				t.Errorf("tenantRefID() = %s, want %s", got, tt.expected)
			}
		})
	}
}

func TestDirectUUID(t *testing.T) {
	id := uuid.MustParse("44444444-4444-4444-4444-444444444444")

	tests := []struct {
		name     string
		input    *openapi_types.UUID
		expected uuid.UUID
	}{
		{
			name:     "nil returns nil UUID",
			input:    nil,
			expected: uuid.Nil,
		},
		{
			name: "valid pointer returns UUID",
			input: func() *openapi_types.UUID {
				u := openapi_types.UUID(id)
				return &u
			}(),
			expected: id,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := directUUID(tt.input)
			if got != tt.expected {
				t.Errorf("directUUID() = %s, want %s", got, tt.expected)
			}
		})
	}
}

func TestStrVal(t *testing.T) {
	tests := []struct {
		name     string
		input    *string
		expected string
	}{
		{name: "nil returns empty", input: nil, expected: ""},
		{name: "non-nil returns value", input: strPtr("hello"), expected: "hello"},
		{name: "empty string ptr returns empty", input: strPtr(""), expected: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := strVal(tt.input)
			if got != tt.expected {
				t.Errorf("strVal() = %q, want %q", got, tt.expected)
			}
		})
	}
}

func TestIntVal(t *testing.T) {
	tests := []struct {
		name     string
		input    *int
		expected int
	}{
		{name: "nil returns 0", input: nil, expected: 0},
		{name: "non-nil returns value", input: intPtr(42), expected: 42},
		{name: "zero pointer returns 0", input: intPtr(0), expected: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := intVal(tt.input)
			if got != tt.expected {
				t.Errorf("intVal() = %d, want %d", got, tt.expected)
			}
		})
	}
}

func TestRefDisplay(t *testing.T) {
	tests := []struct {
		name     string
		ref      *testRef
		expected string
	}{
		{
			name:     "nil ref returns empty",
			ref:      nil,
			expected: "",
		},
		{
			name:     "ref with nil Url returns empty",
			ref:      &testRef{},
			expected: "",
		},
		{
			name:     "ref with Url returns it",
			ref:      &testRef{Url: strPtr("http://example.com/api/status/1/")},
			expected: "http://example.com/api/status/1/",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := refDisplay(tt.ref)
			if got != tt.expected {
				t.Errorf("refDisplay() = %q, want %q", got, tt.expected)
			}
		})
	}
}

func TestBuildStatusNameMap(t *testing.T) {
	id1 := uuid.MustParse("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
	id2 := uuid.MustParse("bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb")
	oaID1 := openapi_types.UUID(id1)
	oaID2 := openapi_types.UUID(id2)

	tests := []struct {
		name     string
		statuses []nautobotapi.Status
		expected map[uuid.UUID]string
	}{
		{
			name:     "empty input returns empty map",
			statuses: nil,
			expected: map[uuid.UUID]string{},
		},
		{
			name: "statuses with IDs are mapped",
			statuses: []nautobotapi.Status{
				{Id: &oaID1, Name: "Active"},
				{Id: &oaID2, Name: "Planned"},
			},
			expected: map[uuid.UUID]string{
				id1: "Active",
				id2: "Planned",
			},
		},
		{
			name: "status with nil ID is skipped",
			statuses: []nautobotapi.Status{
				{Id: nil, Name: "Orphan"},
				{Id: &oaID1, Name: "Active"},
			},
			expected: map[uuid.UUID]string{
				id1: "Active",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := BuildStatusNameMap(tt.statuses)
			if len(got) != len(tt.expected) {
				t.Fatalf("BuildStatusNameMap() len = %d, want %d", len(got), len(tt.expected))
			}
			for k, v := range tt.expected {
				if got[k] != v {
					t.Errorf("BuildStatusNameMap()[%s] = %q, want %q", k, got[k], v)
				}
			}
		})
	}
}

func TestBuildRoleNameMap(t *testing.T) {
	id1 := uuid.MustParse("cccccccc-cccc-cccc-cccc-cccccccccccc")
	oaID1 := openapi_types.UUID(id1)

	tests := []struct {
		name     string
		roles    []nautobotapi.Role
		expected map[uuid.UUID]string
	}{
		{
			name:     "empty input returns empty map",
			roles:    nil,
			expected: map[uuid.UUID]string{},
		},
		{
			name: "role with ID is mapped",
			roles: []nautobotapi.Role{
				{Id: &oaID1, Name: "Compute"},
			},
			expected: map[uuid.UUID]string{
				id1: "Compute",
			},
		},
		{
			name: "role with nil ID is skipped",
			roles: []nautobotapi.Role{
				{Id: nil, Name: "Orphan"},
			},
			expected: map[uuid.UUID]string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := BuildRoleNameMap(tt.roles)
			if len(got) != len(tt.expected) {
				t.Fatalf("BuildRoleNameMap() len = %d, want %d", len(got), len(tt.expected))
			}
			for k, v := range tt.expected {
				if got[k] != v {
					t.Errorf("BuildRoleNameMap()[%s] = %q, want %q", k, got[k], v)
				}
			}
		})
	}
}

func TestResolveRefName(t *testing.T) {
	id := uuid.MustParse("dddddddd-dddd-dddd-dddd-dddddddddddd")
	nameMap := map[uuid.UUID]string{id: "Active"}

	tests := []struct {
		name     string
		ref      testRef
		nameMap  map[uuid.UUID]string
		expected string
	}{
		{
			name:     "found in map returns name",
			ref:      makeStatusRefFromUUID(id),
			nameMap:  nameMap,
			expected: "Active",
		},
		{
			name:     "not in map falls back to URL",
			ref:      makeStatusRefFromUUID(uuid.MustParse("eeeeeeee-eeee-eeee-eeee-eeeeeeeeeeee")),
			nameMap:  nameMap,
			expected: "",
		},
		{
			name: "not in map with URL returns URL",
			ref: func() testRef {
				r := makeStatusRefFromUUID(uuid.MustParse("eeeeeeee-eeee-eeee-eeee-eeeeeeeeeeee"))
				r.Url = strPtr("http://example.com/status/unknown/")
				return r
			}(),
			nameMap:  nameMap,
			expected: "http://example.com/status/unknown/",
		},
		{
			name:     "nil ID ref returns URL",
			ref:      testRef{Url: strPtr("http://fallback/")},
			nameMap:  nameMap,
			expected: "http://fallback/",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := resolveRefName(tt.ref, tt.nameMap)
			if got != tt.expected {
				t.Errorf("resolveRefName() = %q, want %q", got, tt.expected)
			}
		})
	}
}

func TestResolveTenantRefName(t *testing.T) {
	id := uuid.MustParse("12121212-1212-1212-1212-121212121212")
	nameMap := map[uuid.UUID]string{id: "Network"}

	tests := []struct {
		name     string
		ref      *testRef
		nameMap  map[uuid.UUID]string
		expected string
	}{
		{
			name: "found in map returns name",
			ref: func() *testRef {
				r := makeObjectRefFromUUID(id)
				return &r
			}(),
			nameMap:  nameMap,
			expected: "Network",
		},
		{
			name: "not in map with URL returns URL",
			ref: func() *testRef {
				r := makeObjectRefFromUUID(uuid.MustParse("34343434-3434-3434-3434-343434343434"))
				r.Url = strPtr("http://example.com/roles/unknown/")
				return &r
			}(),
			nameMap:  nameMap,
			expected: "http://example.com/roles/unknown/",
		},
		{
			name: "not in map without URL returns empty",
			ref: func() *testRef {
				r := makeObjectRefFromUUID(uuid.MustParse("56565656-5656-5656-5656-565656565656"))
				return &r
			}(),
			nameMap:  nameMap,
			expected: "",
		},
		{
			name:     "nil ref returns empty",
			ref:      nil,
			nameMap:  nameMap,
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := resolveTenantRefName(tt.ref, tt.nameMap)
			if got != tt.expected {
				t.Errorf("resolveTenantRefName() = %q, want %q", got, tt.expected)
			}
		})
	}
}

func TestRefID_UnionDecodeError(t *testing.T) {
	idUnion := makeInvalidIDUnion()
	ref := &testRef{Id: idUnion}

	if got := refID(ref); got != uuid.Nil {
		t.Errorf("refID() = %s, want %s for undecodable union", got, uuid.Nil)
	}
}

func TestTenantRefID_UnionDecodeError(t *testing.T) {
	idUnion := makeInvalidIDUnion()
	ref := &testRef{Id: idUnion}

	if got := tenantRefID(ref); got != uuid.Nil {
		t.Errorf("tenantRefID() = %s, want %s for undecodable union", got, uuid.Nil)
	}
}

func TestReferenceUUIDRejectsGeneratedShapeDrift(t *testing.T) {
	tests := []struct {
		name string
		ref  any
	}{
		{name: "non-struct reference", ref: "not-a-reference"},
		{name: "missing Id field", ref: struct{ Url *string }{}},
		{name: "wrong Id field type", ref: struct {
			Id  string
			Url *string
		}{}},
		{name: "missing Url field", ref: struct {
			Id *nautobotapi.Device_Status_Id
		}{}},
		{name: "malformed union JSON", ref: malformedReference{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, err := ReferenceUUID(tt.ref); err == nil {
				t.Fatalf("ReferenceUUID(%T) = %s, want shape error", tt.ref, got)
			}
		})
	}
}

func TestReferenceUUIDAllowsAbsentReference(t *testing.T) {
	var ref *testRef
	got, err := ReferenceUUID(ref)
	if err != nil {
		t.Fatalf("ReferenceUUID(nil) error = %v", err)
	}
	if got != uuid.Nil {
		t.Fatalf("ReferenceUUID(nil) = %s, want %s", got, uuid.Nil)
	}
}
