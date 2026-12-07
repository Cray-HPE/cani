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

import "reflect"

// CloneDevice returns a copy of device that shares no map, slice or pointer
// with it, so a provider can change the copy of a stored device and hand it
// to the merge without touching the inventory it was given. Nil stays nil.
//
// The copy is field for field, where cloneInventory goes through JSON: one
// device has no inventory to rebuild its derived fields from (Rack,
// ParentDevice, Children), so they are copied, not dropped.
func CloneDevice(device *CaniDeviceType) *CaniDeviceType {
	return cloneObject(device)
}

// CloneModule returns a copy of module that shares no map, slice or pointer
// with it, for the same use as CloneDevice. Nil stays nil.
func CloneModule(module *CaniModuleType) *CaniModuleType {
	return cloneObject(module)
}

// Clone returns a copy of any model object, a rack, a prefix or an address
// for instance, that shares no map, slice or pointer with it, for the same
// use as CloneDevice. Nil stays nil.
func Clone[T any](source *T) *T {
	return cloneObject(source)
}

func cloneObject[T any](source *T) *T {
	if source == nil {
		return nil
	}
	return cloneDynamicValue(reflect.ValueOf(source)).Interface().(*T)
}
