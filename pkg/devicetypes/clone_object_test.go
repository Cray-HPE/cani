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
	"fmt"
	"reflect"
	"testing"

	"github.com/google/uuid"
)

// populateDepth stops populate on a type that contains itself.
const populateDepth = 12

// populate fills every settable field under v with a non-zero value: one
// element in every slice, one entry in every map, a target behind every
// pointer and a nested container in every untyped field. A value built this
// way has no nil or empty container for a shallow copy to hide behind.
func populate(v reflect.Value, depth int) {
	if depth > populateDepth || !v.CanSet() {
		return
	}
	switch v.Kind() {
	case reflect.String:
		v.SetString("x")
	case reflect.Bool:
		v.SetBool(true)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		v.SetInt(7)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		v.SetUint(7)
	case reflect.Float32, reflect.Float64:
		v.SetFloat(1.5)
	case reflect.Pointer:
		v.Set(reflect.New(v.Type().Elem()))
		populate(v.Elem(), depth+1)
	case reflect.Slice:
		v.Set(reflect.MakeSlice(v.Type(), 1, 1))
		populate(v.Index(0), depth+1)
	case reflect.Map:
		key := reflect.New(v.Type().Key()).Elem()
		populate(key, depth+1)
		value := reflect.New(v.Type().Elem()).Elem()
		populate(value, depth+1)
		v.Set(reflect.MakeMap(v.Type()))
		v.SetMapIndex(key, value)
	case reflect.Interface:
		if v.NumMethod() == 0 {
			v.Set(reflect.ValueOf(map[string]any{"k": []any{"v"}}))
		}
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			populate(v.Field(i), depth+1)
		}
	case reflect.Array:
		for i := 0; i < v.Len(); i++ {
			populate(v.Index(i), depth+1)
		}
	}
}

// sharedMemory walks two values of one type and returns the path of every
// map, slice or pointer they both hold, with the number of containers it
// compared so a caller can tell an empty walk from a clean one.
func sharedMemory(path string, a, b reflect.Value) (shared []string, compared int) {
	visit := func(childPath string, x, y reflect.Value) {
		s, n := sharedMemory(childPath, x, y)
		shared, compared = append(shared, s...), compared+n
	}
	switch a.Kind() {
	case reflect.Pointer, reflect.Map, reflect.Slice:
		if a.IsNil() || b.IsNil() {
			return nil, 0
		}
		compared++
		if a.Pointer() == b.Pointer() && (a.Kind() != reflect.Slice || a.Cap() > 0) {
			shared = append(shared, path)
		}
	}
	switch a.Kind() {
	case reflect.Pointer, reflect.Interface:
		if !a.IsNil() && !b.IsNil() {
			visit(path, a.Elem(), b.Elem())
		}
	case reflect.Map:
		for _, key := range a.MapKeys() {
			if other := b.MapIndex(key); other.IsValid() {
				visit(fmt.Sprintf("%s[%v]", path, key), a.MapIndex(key), other)
			}
		}
	case reflect.Slice, reflect.Array:
		for i := 0; i < min(a.Len(), b.Len()); i++ {
			visit(fmt.Sprintf("%s[%d]", path, i), a.Index(i), b.Index(i))
		}
	case reflect.Struct:
		for i := 0; i < a.NumField(); i++ {
			visit(path+"."+a.Type().Field(i).Name, a.Field(i), b.Field(i))
		}
	}
	return shared, compared
}

// assertIndependentCopy fails unless clone equals source field for field and
// shares no container with it.
func assertIndependentCopy[T any](t *testing.T, source, clone *T) {
	t.Helper()
	if clone == source {
		t.Fatal("the clone is the source itself")
	}
	if !reflect.DeepEqual(source, clone) {
		t.Errorf("the clone differs from the source:\nsource %+v\nclone  %+v", *source, *clone)
	}
	shared, compared := sharedMemory("", reflect.ValueOf(source).Elem(), reflect.ValueOf(clone).Elem())
	if compared == 0 {
		t.Fatal("no map, slice or pointer was compared, so the fixture proves nothing")
	}
	for _, path := range shared {
		t.Errorf("the clone shares %s with the source", path)
	}
}

// TestCloneDeviceCopiesEveryFieldAndSharesNothing verifies CloneDevice
// returns an equal device that holds none of the source's maps, slices or
// pointers.
//
// Why it matters: the DCIM sheet copies a stored device into its result so a
// row can change it. A copy that shared the interface list or a metadata map
// with the stored device would write through to the inventory the provider
// was only lent, and a refused import would no longer leave it untouched.
// Inputs: a device with every field set by reflection, so a field added to
// the type later is covered without touching this test. Outputs: a clone that
// is deeply equal (which includes Rack, ParentDevice, Children and Source,
// the fields a JSON round trip drops) and shares no container at any depth.
// Data choice: a plain struct copy is checked first as a control; it shares
// its containers, which proves the walker reports sharing when there is some.
func TestCloneDeviceCopiesEveryFieldAndSharesNothing(t *testing.T) {
	source := &CaniDeviceType{}
	populate(reflect.ValueOf(source).Elem(), 0)

	shallow := *source
	if shared, _ := sharedMemory("", reflect.ValueOf(source).Elem(), reflect.ValueOf(&shallow).Elem()); len(shared) == 0 {
		t.Fatal("control: a plain struct copy was reported as sharing nothing")
	}

	assertIndependentCopy(t, source, CloneDevice(source))
}

// TestCloneModuleCopiesEveryFieldAndSharesNothing verifies CloneModule
// returns an equal module that holds none of the source's maps, slices or
// pointers.
//
// Why it matters: an interface row may annotate a port a stored module owns,
// and the sheet changes a copy of that module for the same reason it changes
// a copy of a device.
// Inputs: a module with every field set by reflection. Outputs: a deeply
// equal clone that shares no container at any depth.
// Data choice: reflection fills the interface specs' custom fields and
// provider metadata, the nested maps a row writes into.
func TestCloneModuleCopiesEveryFieldAndSharesNothing(t *testing.T) {
	source := &CaniModuleType{}
	populate(reflect.ValueOf(source).Elem(), 0)

	assertIndependentCopy(t, source, CloneModule(source))
}

// TestCloneLeavesTheSourceUnchangedWhenTheCopyChanges verifies a write
// through the clone's nested containers does not reach the source.
//
// Why it matters: it is the behaviour the sharing walk stands for, stated
// with the two writes the sheet actually makes: a custom field on an
// interface and a port added to the list.
// Inputs: a device with one interface carrying a custom field, cloned, then
// changed only through the clone. Outputs: the source still has one
// interface with the original value.
// Data choice: the interface slice has spare capacity, so an append to the
// clone would land in the source's backing array if the two shared it.
func TestCloneLeavesTheSourceUnchangedWhenTheCopyChanges(t *testing.T) {
	interfaces := make([]InterfaceSpec, 1, 4)
	interfaces[0] = InterfaceSpec{Name: "eth0", CustomFields: map[string]any{"speed": 25}}
	source := &CaniDeviceType{Name: "cn-01", Interfaces: interfaces}

	clone := CloneDevice(source)
	clone.Interfaces[0].CustomFields["speed"] = 100
	clone.Interfaces = append(clone.Interfaces, InterfaceSpec{Name: "lag1"})

	if got := source.Interfaces[0].CustomFields["speed"]; got != 25 {
		t.Errorf("source custom field = %v, want 25", got)
	}
	if got := source.Interfaces[:cap(source.Interfaces)][1].Name; got != "" {
		t.Errorf("source backing array gained %q", got)
	}
}

// TestCloneCopiesAnObjectThatIsNotHardware verifies Clone copies a prefix
// with every value and shares no list or map with it, and passes nil
// through.
//
// Why it matters: a sheet row for a stored prefix, address or VLAN starts
// from a copy of the stored object and writes its cells onto it. A copy
// that shared the VRF list or the custom fields would write them into the
// inventory the import was lent, before the merge had accepted the sheet.
// Inputs: a prefix with a VRF list that has spare capacity, a tag and a
// custom field, cloned, then changed only through the clone; and a nil
// prefix. Outputs: the clone equals the source before the changes; the
// source is as it was after them; the nil stays nil.
// Data choice: a list with spare capacity, so an append to the clone would
// land in the source's backing array if the two shared it.
func TestCloneCopiesAnObjectThatIsNotHardware(t *testing.T) {
	vrfs := make([]uuid.UUID, 1, 4)
	vrfs[0] = uuid.New()
	source := &CaniPrefix{ID: uuid.New(), Prefix: "10.0.0.0/24", VRFs: vrfs}
	source.Tags, source.CustomFields = []string{"core"}, map[string]any{"owner": "net"}

	clone := Clone(source)
	if !reflect.DeepEqual(clone, source) {
		t.Fatalf("clone = %+v, want a copy of %+v", clone, source)
	}
	clone.VRFs = append(clone.VRFs, uuid.New())
	clone.Tags[0], clone.CustomFields["owner"] = "edge", "ops"

	if len(source.VRFs) != 1 || source.VRFs[:cap(source.VRFs)][1] != uuid.Nil {
		t.Errorf("source VRFs = %v, want the one it had and an untouched backing array", source.VRFs[:cap(source.VRFs)])
	}
	if source.Tags[0] != "core" || source.CustomFields["owner"] != "net" {
		t.Errorf("source tag = %q and owner = %v, want core and net", source.Tags[0], source.CustomFields["owner"])
	}
	if got := Clone[CaniPrefix](nil); got != nil {
		t.Errorf("Clone(nil) = %+v, want nil", got)
	}
}

// TestCloneOfNilIsNil verifies both clone functions pass nil through.
//
// Why it matters: callers look a stored object up by ID and clone what they
// find; a miss must stay a miss instead of becoming an empty object that the
// merge would add to the inventory.
// Inputs: nil pointers. Outputs: nil pointers.
// Data choice: typed nils, which is what a failed map lookup yields.
func TestCloneOfNilIsNil(t *testing.T) {
	if got := CloneDevice(nil); got != nil {
		t.Errorf("CloneDevice(nil) = %+v, want nil", got)
	}
	if got := CloneModule(nil); got != nil {
		t.Errorf("CloneModule(nil) = %+v, want nil", got)
	}
}
