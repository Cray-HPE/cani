/*
 *
 *  MIT License
 *
 *  (C) Copyright 2023-2026 Hewlett Packard Enterprise Development LP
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
	"fmt"
	"strings"

	"github.com/Cray-HPE/cani/pkg/devicetypes"
)

// registration says what registering the entry did, as the line to print;
// nowFor is what the catalog registers the name for afterwards. It is an
// error when the command registered nothing: the name was there already
// for those content types, or it was there and the command gave it a colour
// or a description, which an entry keeps from when it was added.
func registration(kind string, entry devicetypes.MetadataEntry, outcome devicetypes.MetadataOutcome, nowFor []string) (string, error) {
	noun := singularKind(kind)
	switch {
	case outcome == devicetypes.MetadataAdded:
		return fmt.Sprintf("Added %s %q to inventory", noun, entry.Name), nil
	case outcome == devicetypes.MetadataUnchanged && len(entry.ContentTypes) > 0:
		return "", fmt.Errorf("%s %q is already registered for %s", noun, entry.Name, strings.Join(entry.ContentTypes, ", "))
	case outcome == devicetypes.MetadataUnchanged:
		return "", fmt.Errorf("%s %q already exists", noun, entry.Name)
	case entry.Color != "" || entry.Description != "":
		return "", fmt.Errorf("%s %q already exists: it can be registered for more content types, but --color and --description are set when it is first added", noun, entry.Name)
	}
	return fmt.Sprintf("%s%s %q is now registered for %s", strings.ToUpper(noun[:1]), noun[1:], entry.Name, strings.Join(nowFor, ", ")), nil
}

// registeredFor returns the content types the catalog registers the name
// for.
func registeredFor(entries []devicetypes.MetadataEntry, name string) []string {
	for _, entry := range entries {
		if entry.Name == name {
			return entry.ContentTypes
		}
	}
	return nil
}
