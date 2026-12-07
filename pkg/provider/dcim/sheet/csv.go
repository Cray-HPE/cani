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
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strings"
)

const utf8BOM = "\xef\xbb\xbf"

// ReadCSV parses CSV into a Table, tolerating what Excel produces: a UTF-8
// byte-order mark, CRLF line endings, `;` or tab delimiters from non-US
// locales, lazy quoting, stray whitespace, and ragged trailing columns. Lines
// starting with '#' are skipped, including comments above the header that a
// spreadsheet has quoted for containing a quote or the delimiter.
func ReadCSV(r io.Reader) (*Table, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("reading sheet: %w", err)
	}
	data = bytes.TrimPrefix(data, []byte(utf8BOM))

	reader := csv.NewReader(bytes.NewReader(data))
	reader.Comma = sniffDelimiter(data)
	reader.Comment = '#'
	reader.FieldsPerRecord = -1
	reader.LazyQuotes = true
	// A tab is white space as well as a delimiter, so trimming leading space
	// would take the tabs of an empty cell for it and move every later value
	// one column to the left. trimAll trims each cell either way.
	reader.TrimLeadingSpace = reader.Comma != '\t'

	header, err := readHeader(reader)
	if err != nil {
		return nil, err
	}

	t := &Table{Header: trimAll(header)}
	for {
		fields, err := reader.Read()
		if errors.Is(err, io.EOF) {
			return t, nil
		}
		if err != nil {
			return nil, fmt.Errorf("reading sheet: %w", err)
		}
		line, _ := reader.FieldPos(0)
		t.Records = append(t.Records, Record{Line: line, Fields: trimAll(fields)})
	}
}

// readHeader returns the first record that is neither blank nor a comment.
// The reader drops unquoted comment lines itself; a quoted one arrives as a
// record whose first cell starts with '#'.
func readHeader(reader *csv.Reader) ([]string, error) {
	for {
		fields, err := reader.Read()
		if errors.Is(err, io.EOF) {
			return nil, errors.New("sheet is empty: expected a header row")
		}
		if err != nil {
			return nil, fmt.Errorf("reading sheet header: %w", err)
		}
		if !isBlank(fields) && !isComment(fields) {
			return fields, nil
		}
	}
}

// WriteCSV writes t as comma-delimited CSV with LF line endings.
func WriteCSV(w io.Writer, t *Table) error {
	writer := csv.NewWriter(w)
	if err := writer.Write(t.Header); err != nil {
		return fmt.Errorf("writing sheet header: %w", err)
	}
	for _, rec := range t.Records {
		if err := writer.Write(rec.Fields); err != nil {
			return fmt.Errorf("writing sheet line %d: %w", rec.Line, err)
		}
	}
	writer.Flush()
	return writer.Error()
}

// sniffDelimiter picks the delimiter from the first non-comment line; header
// names never contain delimiters, so the most frequent candidate wins. A
// comment a spreadsheet has quoted starts with `"#` and is skipped too, so
// the prose of a comment never chooses the delimiter.
func sniffDelimiter(data []byte) rune {
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, `"#`) {
			continue
		}
		best, count := ',', strings.Count(line, ",")
		for _, cand := range []rune{';', '\t'} {
			if n := strings.Count(line, string(cand)); n > count {
				best, count = cand, n
			}
		}
		return best
	}
	return ','
}

func trimAll(fields []string) []string {
	out := make([]string, len(fields))
	for i, f := range fields {
		out[i] = strings.TrimSpace(f)
	}
	return out
}
