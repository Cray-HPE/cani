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
	"maps"
	"slices"
	"strconv"
	"strings"
)

// Kind identifies which inventory object a row describes.
type Kind string

const (
	KindLocation    Kind = "location"
	KindRack        Kind = "rack"
	KindDevice      Kind = "device"
	KindModule      Kind = "module"
	KindInterface   Kind = "interface"
	KindCable       Kind = "cable"
	KindRole        Kind = "role"
	KindStatus      Kind = "status"
	KindTag         Kind = "tag"
	KindCustomField Kind = "customfield"
	KindVRF         Kind = "vrf"
	KindVLAN        Kind = "vlan"
	KindPrefix      Kind = "prefix"
	KindIP          Kind = "ip"
)

// Kinds lists every kind in dependency order: catalog entries first, then
// the physical hierarchy, then IPAM. Exports group rows in this order.
var Kinds = []Kind{
	KindRole, KindStatus, KindTag, KindCustomField,
	KindLocation, KindRack, KindDevice, KindModule, KindInterface, KindCable,
	KindVRF, KindVLAN, KindPrefix, KindIP,
}

// kindAliases accepts the legacy dcim.csv section name and a spelled-out IP.
// "custom-field" and "custom_field" need no alias because normalize drops
// the punctuation.
var kindAliases = map[string]Kind{
	"connection": KindCable,
	"ipaddress":  KindIP,
}

// ParseKind normalizes s and reports whether it names a known kind.
func ParseKind(s string) (Kind, bool) {
	key := normalize(s)
	if k, ok := kindAliases[key]; ok {
		return k, true
	}
	if slices.Contains(Kinds, Kind(key)) {
		return Kind(key), true
	}
	return "", false
}

// Canonical column names, in header order. The A/B columns are Nautobot's
// cable termination vocabulary: each end is a device and a port on it.
// Namespace is the IPAM namespace a VRF, a prefix or an address is in.
const (
	ColKind       = "Kind"
	ColName       = "Name"
	ColModel      = "Model"
	ColParent     = "Parent"
	ColU          = "U"
	ColFace       = "Face"
	ColSlot       = "Slot"
	ColADevice    = "A Device"
	ColAPort      = "A Port"
	ColBDevice    = "B Device"
	ColBPort      = "B Port"
	ColSerial     = "Serial"
	ColMAC        = "MAC"
	ColNamespace  = "Namespace"
	ColStatus     = "Status"
	ColRole       = "Role"
	ColAttributes = "Attributes"
)

// Columns is the canonical header.
var Columns = []string{
	ColKind, ColName, ColModel, ColParent, ColU, ColFace, ColSlot,
	ColADevice, ColAPort, ColBDevice, ColBPort,
	ColSerial, ColMAC, ColNamespace, ColStatus, ColRole, ColAttributes,
}

// Row is one object in a sheet. Zero values mean "not given".
type Row struct {
	// Line is the source line for diagnostics; 0 when synthesized.
	Line       int
	Kind       Kind
	Name       string
	Model      string
	Parent     string
	U          int
	Face       string
	Slot       string
	ADevice    string
	APort      string
	BDevice    string
	BPort      string
	Serial     string
	MAC        string
	Namespace  string
	Status     string
	Role       string
	Attributes map[string]string
	// Extra holds columns cani does not define, keyed by header name as
	// written, so they survive an import/export round trip.
	Extra map[string]string
}

// Fields returns the canonical column values in Columns order.
func (r Row) Fields() []string {
	u := ""
	if r.U > 0 {
		u = strconv.Itoa(r.U)
	}
	return []string{
		string(r.Kind), r.Name, r.Model, r.Parent, u, r.Face, r.Slot,
		r.ADevice, r.APort, r.BDevice, r.BPort,
		r.Serial, r.MAC, r.Namespace, r.Status, r.Role, FormatAttributes(r.Attributes),
	}
}

// cells copies one canonical cell of a row to another row, by column.
var cells = map[string]func(dst *Row, src Row){
	ColName:       func(dst *Row, src Row) { dst.Name = src.Name },
	ColModel:      func(dst *Row, src Row) { dst.Model = src.Model },
	ColParent:     func(dst *Row, src Row) { dst.Parent = src.Parent },
	ColU:          func(dst *Row, src Row) { dst.U = src.U },
	ColFace:       func(dst *Row, src Row) { dst.Face = src.Face },
	ColSlot:       func(dst *Row, src Row) { dst.Slot = src.Slot },
	ColADevice:    func(dst *Row, src Row) { dst.ADevice = src.ADevice },
	ColAPort:      func(dst *Row, src Row) { dst.APort = src.APort },
	ColBDevice:    func(dst *Row, src Row) { dst.BDevice = src.BDevice },
	ColBPort:      func(dst *Row, src Row) { dst.BPort = src.BPort },
	ColSerial:     func(dst *Row, src Row) { dst.Serial = src.Serial },
	ColMAC:        func(dst *Row, src Row) { dst.MAC = src.MAC },
	ColNamespace:  func(dst *Row, src Row) { dst.Namespace = src.Namespace },
	ColStatus:     func(dst *Row, src Row) { dst.Status = src.Status },
	ColRole:       func(dst *Row, src Row) { dst.Role = src.Role },
	ColAttributes: func(dst *Row, src Row) { dst.Attributes = src.Attributes },
}

// Keep returns the row with the cells under the columns given and no
// others: a canonical column by its name, an extra one as written. The row
// keeps its kind and its line.
func (r Row) Keep(columns []string) Row {
	kept := Row{Line: r.Line, Kind: r.Kind}
	for _, column := range columns {
		if cell, canonical := cells[column]; canonical {
			cell(&kept, r)
			continue
		}
		if value, ok := r.Extra[column]; ok {
			if kept.Extra == nil {
				kept.Extra = map[string]string{}
			}
			kept.Extra[column] = value
		}
	}
	return kept
}

// ToTable lays rows out under the canonical header followed by every extra
// column seen, sorted by name, so equal inputs always produce equal output.
func ToTable(rows []Row) *Table {
	return Layout(rows, slices.Concat(Columns, ExtraColumns(rows)))
}

// Layout lays rows out under the header given: canonical columns and extra
// ones, by name, in that order. A header with some of the columns writes a
// slice, which an import reads as it reads any sheet.
func Layout(rows []Row, header []string) *Table {
	canonical := make([]int, len(header))
	for i, column := range header {
		canonical[i] = slices.Index(Columns, column)
	}
	t := &Table{Header: header}
	for i, row := range rows {
		cells := row.Fields()
		fields := make([]string, len(header))
		for j, column := range header {
			if canonical[j] < 0 {
				fields[j] = row.Extra[column]
				continue
			}
			fields[j] = cells[canonical[j]]
		}
		t.Records = append(t.Records, Record{Line: i + 2, Fields: fields})
	}
	return t
}

// ExtraColumns returns the columns the rows carry that the sheet format
// does not define, sorted by name.
func ExtraColumns(rows []Row) []string {
	seen := map[string]bool{}
	for _, row := range rows {
		for k := range row.Extra {
			seen[k] = true
		}
	}
	return slices.Sorted(maps.Keys(seen))
}

// normalize lowercases s and drops the spaces and punctuation people put in
// headers, so "Part Number", "part_number" and "PartNumber" agree.
func normalize(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if strings.ContainsRune(" _-./#", r) {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}
