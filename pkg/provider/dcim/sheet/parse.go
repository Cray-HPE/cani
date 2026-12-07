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
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Parse converts a Table into Rows. A table that is not a sheet but a bill
// of materials or a multi-section DCIM CSV is refused first (see
// checkFormat). Blank rows are skipped; every malformed row is reported,
// with its line number, in a single joined error.
func Parse(t *Table) ([]Row, error) {
	if err := checkFormat(t); err != nil {
		return nil, err
	}
	cm, err := mapHeader(t.Header)
	if err != nil {
		return nil, err
	}
	rows := make([]Row, 0, len(t.Records))
	var errs []error
	for _, rec := range t.Records {
		if isBlank(rec.Fields) || isComment(rec.Fields) {
			continue
		}
		row, err := cm.parseRecord(rec)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		rows = append(rows, row)
	}
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	return rows, nil
}

func (cm *columnMap) parseRecord(rec Record) (Row, error) {
	if err := cm.checkWidth(rec); err != nil {
		return Row{}, err
	}
	get := func(col string) string { return cm.field(rec.Fields, col) }

	kind, ok := ParseKind(get(ColKind))
	if !ok {
		return Row{}, fmt.Errorf("line %d: unknown kind %q (expected one of %s)", rec.Line, get(ColKind), kindList())
	}
	u, err := parseU(get(ColU))
	if err != nil {
		return Row{}, fmt.Errorf("line %d: %w", rec.Line, err)
	}
	attrs, err := ParseAttributes(get(ColAttributes))
	if err != nil {
		return Row{}, fmt.Errorf("line %d: %w", rec.Line, err)
	}

	return Row{
		Line:       rec.Line,
		Kind:       kind,
		Name:       get(ColName),
		Model:      get(ColModel),
		Parent:     get(ColParent),
		U:          u,
		Face:       strings.ToLower(get(ColFace)),
		Slot:       get(ColSlot),
		ADevice:    get(ColADevice),
		APort:      get(ColAPort),
		BDevice:    get(ColBDevice),
		BPort:      get(ColBPort),
		Serial:     get(ColSerial),
		MAC:        get(ColMAC),
		Namespace:  get(ColNamespace),
		Status:     get(ColStatus),
		Role:       get(ColRole),
		Attributes: attrs,
		Extra:      cm.extras(rec.Fields),
	}, nil
}

// checkWidth rejects values that sit beyond the last named header column,
// which would otherwise be dropped silently.
func (cm *columnMap) checkWidth(rec Record) error {
	for i := cm.width; i < len(rec.Fields); i++ {
		if v := strings.TrimSpace(rec.Fields[i]); v != "" {
			return fmt.Errorf("line %d: value %q in column %d has no header", rec.Line, v, i+1)
		}
	}
	return nil
}

func parseU(s string) (int, error) {
	if s == "" {
		return 0, nil
	}
	u, err := strconv.Atoi(s)
	if err != nil || u < 0 {
		return 0, fmt.Errorf("rack unit %q is not a whole number", s)
	}
	return u, nil
}

func isBlank(fields []string) bool {
	for _, f := range fields {
		if strings.TrimSpace(f) != "" {
			return false
		}
	}
	return true
}

// isComment spots a comment Excel re-saved as a quoted cell (one containing
// a quote or the delimiter), which the CSV reader no longer skips itself.
func isComment(fields []string) bool {
	return len(fields) > 0 && strings.HasPrefix(fields[0], "#")
}

func kindList() string {
	names := make([]string, len(Kinds))
	for i, k := range Kinds {
		names[i] = string(k)
	}
	return strings.Join(names, ", ")
}
