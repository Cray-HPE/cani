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
package sheet

import (
	"fmt"
	"strings"
)

// aliases maps normalized header names onto canonical columns so sheets from
// Excel or hand edits, and ones that kept the column titles of the legacy
// dcim.csv, all load. The cable end columns
// also accept the connections CSV (a_device/a_port), Nautobot
// (termination_a_*), NetBox (side_a_*) and the earlier sheet (Peer/PeerSlot).
var aliases = map[string]string{
	"kind": ColKind, "section": ColKind, "recordtype": ColKind, "rowtype": ColKind, "objecttype": ColKind,
	"name": ColName, "label": ColName,
	"model": ColModel, "slug": ColModel, "partnumber": ColModel, "productnumber": ColModel, "sku": ColModel,
	"parent": ColParent, "parentname": ColParent,
	"u": ColU, "position": ColU, "rackposition": ColU, "uposition": ColU,
	"face": ColFace, "side": ColFace,
	"slot": ColSlot, "bay": ColSlot,
	"adevice": ColADevice, "terminationadevice": ColADevice, "sideadevice": ColADevice,
	"aport": ColAPort, "ainterface": ColAPort, "terminationaport": ColAPort, "terminationainterface": ColAPort, "sideaname": ColAPort,
	"bdevice": ColBDevice, "terminationbdevice": ColBDevice, "sidebdevice": ColBDevice, "peer": ColBDevice, "peerdevice": ColBDevice,
	"bport": ColBPort, "binterface": ColBPort, "terminationbport": ColBPort, "terminationbinterface": ColBPort, "sidebname": ColBPort,
	"peerslot": ColBPort, "peerport": ColBPort,
	"serial": ColSerial, "serialnumber": ColSerial, "sn": ColSerial,
	"mac": ColMAC, "macaddress": ColMAC,
	"namespace":  ColNamespace,
	"status":     ColStatus,
	"role":       ColRole,
	"attributes": ColAttributes, "attrs": ColAttributes, "properties": ColAttributes,
}

// CanonicalColumn returns the canonical column a header name means, under
// any of the names a sheet may give it, and whether it means one.
func CanonicalColumn(name string) (string, bool) {
	column, ok := aliases[normalize(name)]
	return column, ok
}

// MissingColumns returns the canonical columns a header does not have,
// under any name, in the order of a full sheet. A sheet with all of them
// can state every cell of every row; one without is a slice.
func MissingColumns(header []string) []string {
	present := map[string]bool{}
	for _, name := range header {
		if column, ok := CanonicalColumn(name); ok {
			present[column] = true
		}
	}
	var missing []string
	for _, column := range Columns {
		if !present[column] {
			missing = append(missing, column)
		}
	}
	return missing
}

// columnMap resolves field positions for canonical and extra columns.
type columnMap struct {
	canonical map[string]int
	extra     map[string]int
	width     int
}

// mapHeader validates the header and resolves aliases. Trailing unnamed
// columns (an Excel artefact) are dropped; interior ones are an error.
func mapHeader(header []string) (*columnMap, error) {
	header = trimTrailingEmpty(header)
	cm := &columnMap{canonical: map[string]int{}, extra: map[string]int{}, width: len(header)}
	for i, name := range header {
		if name == "" {
			return nil, fmt.Errorf("header column %d is unnamed", i+1)
		}
		if err := cm.add(i, name, header); err != nil {
			return nil, err
		}
	}
	if _, ok := cm.canonical[ColKind]; !ok {
		return nil, fmt.Errorf("header has no %s column (got: %s)", ColKind, strings.Join(header, ", "))
	}
	return cm, nil
}

func (cm *columnMap) add(i int, name string, header []string) error {
	canon, ok := aliases[normalize(name)]
	if !ok {
		if _, dup := cm.extra[name]; dup {
			return fmt.Errorf("duplicate column %q", name)
		}
		cm.extra[name] = i
		return nil
	}
	if prev, dup := cm.canonical[canon]; dup {
		return fmt.Errorf("columns %q and %q both mean %s", header[prev], name, canon)
	}
	cm.canonical[canon] = i
	return nil
}

// field returns the trimmed value of a canonical column, or "" when the
// column is absent or the record is short.
func (cm *columnMap) field(fields []string, col string) string {
	idx, ok := cm.canonical[col]
	if !ok || idx >= len(fields) {
		return ""
	}
	return strings.TrimSpace(fields[idx])
}

// extras collects the non-empty values of unrecognized columns.
func (cm *columnMap) extras(fields []string) map[string]string {
	var out map[string]string
	for name, idx := range cm.extra {
		if idx >= len(fields) || strings.TrimSpace(fields[idx]) == "" {
			continue
		}
		if out == nil {
			out = map[string]string{}
		}
		out[name] = strings.TrimSpace(fields[idx])
	}
	return out
}

func trimTrailingEmpty(fields []string) []string {
	end := len(fields)
	for end > 0 && strings.TrimSpace(fields[end-1]) == "" {
		end--
	}
	return fields[:end]
}
