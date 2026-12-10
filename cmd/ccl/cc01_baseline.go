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

package main

import (
	"cmp"
	"fmt"
	"maps"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/Cray-HPE/cani/cmd/ccl/internal/lint"
)

// CC-01.1 and CC-01.2: the baseline, a count of findings for each file and
// criterion, and how the code compares with it.

// baselineHeader opens the baseline file. A # starts a comment.
const baselineHeader = `# Clean-code baseline: the findings each file carried when a criterion of the
# clean-code directives was switched on, as "path criterion count". ccl
# holds every file to its line: a count may fall, never rise, and a file with
# no line must have no findings. To see each finding with its line, run the
# score command of ccl with -findings.
#
# Written by the baseline command of ccl. Do not edit it by hand, and do not
# let a count rise without saying why in the commit that raises it.
`

// commentStart starts a comment in the baseline, at the start of a line or
// after white space. Anywhere else it is part of a path.
const commentStart = '#'

// fieldGaps are the characters that separate the fields of a line.
const fieldGaps = " \t"

// entry identifies one line of the baseline: a file and a criterion.
type entry struct {
	Path      string
	Criterion string
}

// ledger holds a count of findings per file and criterion.
type ledger map[entry]int

// tally counts the findings that the baseline records: those of the criteria
// that are ratcheted.
func tally(findings []lint.Finding) ledger {
	found := ledger{}
	for _, f := range findings {
		if ratcheted(f.Criterion) {
			found[entry{Path: f.Path, Criterion: f.Criterion}]++
		}
	}
	return found
}

// parseLedger reads the text of a baseline, with either line ending: git may
// check it out with CRLF on Windows.
func parseLedger(text string) (ledger, error) {
	recorded := ledger{}
	for number, line := range strings.Split(text, "\n") {
		content := strings.Trim(withoutComment(strings.TrimSuffix(line, "\r")), fieldGaps)
		if content == "" {
			continue
		}
		key, count, err := parseEntry(content)
		if err == nil && recorded[key] != 0 {
			err = fmt.Errorf("%s %s is recorded twice", key.Path, key.Criterion)
		}
		if err != nil {
			return nil, fmt.Errorf("baseline line %d: %w", number+1, err)
		}
		recorded[key] = count
	}
	return recorded, nil
}

// withoutComment cuts a line where its comment starts.
func withoutComment(line string) string {
	for index := range len(line) {
		if line[index] == commentStart && (index == 0 || strings.ContainsRune(fieldGaps, rune(line[index-1]))) {
			return line[:index]
		}
	}
	return line
}

// parseEntry reads "path criterion count" from the right, so that a path may
// hold spaces.
func parseEntry(content string) (entry, int, error) {
	rest, number, counted := cutLastField(content)
	name, criterion, named := cutLastField(rest)
	if !counted || !named {
		return entry{}, 0, fmt.Errorf("want a path, a criterion and a count, got %q", content)
	}
	count, err := strconv.Atoi(number)
	if err != nil || count < 1 {
		return entry{}, 0, fmt.Errorf("count %q is not a positive number", number)
	}
	return entry{Path: name, Criterion: criterion}, count, nil
}

// cutLastField splits text at its last gap between fields.
func cutLastField(text string) (before, last string, found bool) {
	index := strings.LastIndexAny(text, fieldGaps)
	if index < 0 {
		return text, "", false
	}
	return strings.TrimRight(text[:index], fieldGaps), text[index+1:], true
}

// format renders the ledger as the text of a baseline, in a fixed order so
// that a change to the code shows as a change to its own lines only.
func (l ledger) format() string {
	var text strings.Builder
	text.WriteString(baselineHeader)
	for _, key := range l.entries() {
		fmt.Fprintf(&text, "%s %s %d\n", key.Path, key.Criterion, l[key])
	}
	return text.String()
}

// entries returns the lines of the ledger by path, then by criterion.
func (l ledger) entries() []entry {
	keys := make([]entry, 0, len(l))
	for key, count := range l {
		if count > 0 {
			keys = append(keys, key)
		}
	}
	slices.SortFunc(keys, func(a, b entry) int {
		return cmp.Or(strings.Compare(a.Path, b.Path), strings.Compare(a.Criterion, b.Criterion))
	})
	return keys
}

// total returns how many findings the ledger holds.
func (l ledger) total() int {
	sum := 0
	for _, count := range l {
		sum += count
	}
	return sum
}

// outside returns the ledger without the lines of what could not be read:
// their findings are unknown, neither paid off nor new.
func (l ledger) outside(unread []lint.Unreadable) ledger {
	kept := ledger{}
	for key, count := range l {
		if !slices.ContainsFunc(unread, func(item lint.Unreadable) bool { return under(key.Path, item.Path) }) {
			kept[key] = count
		}
	}
	return kept
}

// under reports whether a path is dir or lies under it.
func under(name, dir string) bool {
	return name == dir || strings.HasPrefix(name, dir+"/")
}

// byFile sums the ledger per file, whatever the criterion.
func (l ledger) byFile() map[string]int {
	files := map[string]int{}
	for key, count := range l {
		files[key.Path] += count
	}
	return files
}

// byDirectory sums the ledger per directory, whatever the criterion: the debt
// each package carries.
func (l ledger) byDirectory() map[string]int {
	dirs := map[string]int{}
	for key, count := range l {
		dirs[path.Dir(key.Path)] += count
	}
	return dirs
}

// byPackage sums the ledger per directory and criterion. Findings may move
// between the files of a package without the package getting any worse,
// which is what splitting or renaming a file does.
func (l ledger) byPackage() ledger {
	packages := ledger{}
	for key, count := range l {
		packages[entry{Path: path.Dir(key.Path), Criterion: key.Criterion}] += count
	}
	return packages
}

// drift is a line on which the code and the baseline disagree.
type drift struct {
	entry
	Found    int
	Recorded int
}

// compare returns the lines where the code holds more findings than the
// baseline records, and the lines where it holds fewer.
func compare(found, recorded ledger) (worse, stale []drift) {
	union := ledger{}
	maps.Copy(union, recorded)
	maps.Copy(union, found)
	for _, key := range union.entries() {
		line := drift{entry: key, Found: found[key], Recorded: recorded[key]}
		switch {
		case line.Found > line.Recorded:
			worse = append(worse, line)
		case line.Found < line.Recorded:
			stale = append(stale, line)
		}
	}
	return worse, stale
}

// drifts sorts the lines on which the code and the baseline disagree three
// ways: more findings than recorded in a package that holds more (worse),
// more in a file of a package that holds no more (moved: what splitting or
// renaming a file does, and no new debt), and fewer (stale).
func drifts(found, recorded ledger) (worse, moved, stale []drift) {
	above, stale := compare(found, recorded)
	grown, _ := compare(found.byPackage(), recorded.byPackage())
	grew := map[entry]bool{}
	for _, line := range grown {
		grew[line.entry] = true
	}
	for _, line := range above {
		if grew[entry{Path: path.Dir(line.Path), Criterion: line.Criterion}] {
			worse = append(worse, line)
		} else {
			moved = append(moved, line)
		}
	}
	return worse, moved, stale
}

// excess sums how far each line of a drift is from the baseline.
func excess(lines []drift) int {
	sum := 0
	for _, line := range lines {
		sum += max(line.Found-line.Recorded, line.Recorded-line.Found)
	}
	return sum
}
