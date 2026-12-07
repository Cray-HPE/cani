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

import "gopkg.in/yaml.v3"

// StatedFields says which physical fields of a device type its definition
// states. A CaniDeviceType holds 0 for a height its definition leaves out
// and for one it gives as 0, and false for a depth it leaves out and for one
// it denies, so the values alone cannot tell a 0U type from one with no
// height given.
type StatedFields struct {
	UHeight     bool
	IsFullDepth bool
}

// The keys of a definition that say which type it defines and what it states.
const (
	slugKey        = "slug"
	uHeightKey     = "u_height"
	isFullDepthKey = "is_full_depth"
)

// builtinDefinitionFiles holds the embedded file that defines each built-in
// device type, by slug.
var builtinDefinitionFiles = map[string]string{}

// StatedFieldsOf returns which physical fields the definition of the device
// type with the slug states, read from the definition when asked. It answers
// for the built-in library alone: a type from a directory or a repository is
// read back from a cache of parsed values on every run but the first, so it
// answers as if it stated neither.
func StatedFieldsOf(slug string) StatedFields {
	if dt, ok := allDeviceTypes[slug]; !ok || dt.Source != sourceBuiltin {
		return StatedFields{}
	}
	data, err := embeddedDeviceTypes.ReadFile(builtinDefinitionFiles[slug])
	if err != nil {
		return StatedFields{}
	}
	return statedFieldsIn(data, slug)
}

// statedFieldsIn reads which physical fields the definition of the slug
// states in a file of definitions. A key with no value states nothing, and
// neither does a file that does not define the slug.
func statedFieldsIn(data []byte, slug string) StatedFields {
	var stated StatedFields
	forEachYAMLDoc(data, func(doc []byte) {
		var keys map[string]any
		if err := yaml.Unmarshal(doc, &keys); err != nil || keys[slugKey] != slug {
			return
		}
		stated = StatedFields{
			UHeight:     keys[uHeightKey] != nil,
			IsFullDepth: keys[isFullDepthKey] != nil,
		}
	})
	return stated
}
