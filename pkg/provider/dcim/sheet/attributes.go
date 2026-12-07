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
	"maps"
	"slices"
	"strings"
)

// ParseAttributes reads `key=value; key=value`. Keys are lowercased; values
// keep their case and may be double-quoted to contain ';'. Returns nil for
// an empty string.
func ParseAttributes(s string) (map[string]string, error) {
	parts, err := splitAttributes(s)
	if err != nil {
		return nil, err
	}
	attrs := map[string]string{}
	for _, part := range parts {
		if strings.TrimSpace(part) == "" {
			continue
		}
		key, value, err := parseAttribute(part)
		if err != nil {
			return nil, err
		}
		if _, dup := attrs[key]; dup {
			return nil, fmt.Errorf("attribute %q given twice", key)
		}
		attrs[key] = value
	}
	if len(attrs) == 0 {
		return nil, nil
	}
	return attrs, nil
}

// parseAttribute splits one `key=value` fragment, lowercasing the key and
// unquoting the value.
func parseAttribute(part string) (string, string, error) {
	part = strings.TrimSpace(part)
	key, value, found := strings.Cut(part, "=")
	key = strings.ToLower(strings.TrimSpace(key))
	if !found || key == "" {
		return "", "", fmt.Errorf("attribute %q must be key=value", part)
	}
	return key, unquote(strings.TrimSpace(value)), nil
}

// FormatAttributes writes attrs as `key=value; key=value` with keys sorted,
// quoting any value ParseAttributes could not otherwise read back.
func FormatAttributes(attrs map[string]string) string {
	parts := make([]string, 0, len(attrs))
	for _, k := range slices.Sorted(maps.Keys(attrs)) {
		parts = append(parts, k+"="+quote(attrs[k]))
	}
	return strings.Join(parts, "; ")
}

// splitAttributes splits on ';' outside double quotes.
func splitAttributes(s string) ([]string, error) {
	var parts []string
	var cur strings.Builder
	inQuote := false
	for _, r := range s {
		switch {
		case r == '"':
			inQuote = !inQuote
			cur.WriteRune(r)
		case r == ';' && !inQuote:
			parts = append(parts, cur.String())
			cur.Reset()
		default:
			cur.WriteRune(r)
		}
	}
	if inQuote {
		return nil, fmt.Errorf("attributes %q have an unclosed quote", s)
	}
	return append(parts, cur.String()), nil
}

func quote(v string) string {
	if !strings.ContainsAny(v, ";\"") && strings.TrimSpace(v) == v {
		return v
	}
	return `"` + strings.ReplaceAll(v, `"`, `""`) + `"`
}

func unquote(v string) string {
	if len(v) < 2 || v[0] != '"' || v[len(v)-1] != '"' {
		return v
	}
	return strings.ReplaceAll(v[1:len(v)-1], `""`, `"`)
}
