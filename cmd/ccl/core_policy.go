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
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"

	"github.com/Cray-HPE/cani/cmd/ccl/internal/lint"
)

// What a repository tells ccl, in a policy file it commits beside its
// baseline: the languages it reads and where, the criteria it switches off,
// each with the reason, and the names it bans beside those ccl bans by
// itself. Every command that reads the source reads the policy, so that the
// baseline, the gate and the scorecard agree on it. A finding is still never
// waved through where it stands: a criterion is off in a whole language or
// not at all.

// defaultPolicy is the policy file, relative to the root, unless -policy
// names another. A repository need not have one.
const defaultPolicy = ".ccl-policy.txt"

// The directives of a policy file.
const (
	directiveLanguage = "language"
	directiveDisable  = "disable"
	directiveBan      = "ban"
)

// criterionPrefix starts the id of every criterion. A line whose first field
// after its directive does not start with it names a language there.
const criterionPrefix = "CC-"

// policy is what the reading is told: each language it reads, and where.
type policy struct {
	Readings []reading
}

// basePolicy is the policy of a repository that says nothing: the default
// language read under the whole root, every criterion on, and nothing banned
// beside what the language bans by itself.
func basePolicy() policy {
	return policy{Readings: []reading{newReading(defaultLanguage(), nil)}}
}

// policyLine is a line of a policy file that says something.
type policyLine struct {
	Number int
	Fields []string
}

// parsePolicy reads the text of a policy file, one directive to a line:
//
//	language <name> [<path> ...]
//	disable [<language>] <criterion> <why>
//	ban [<language>] <criterion> <package> [<name> ...]
//
// known are the languages a policy may name. The language lines are read
// first, so that any line may name a language that another turns on; a
// policy with none reads the default language under the whole root. A #
// starts a comment, as in the baseline.
func parsePolicy(text string, known []lint.Language) (policy, error) {
	lines := policyLines(text)
	read, err := readLanguages(lines, known)
	if err != nil {
		return policy{}, err
	}
	for _, line := range lines {
		if line.Fields[0] == directiveLanguage {
			continue
		}
		if err := read.add(line.Fields[0], line.Fields[1:]); err != nil {
			return policy{}, line.wrap(err)
		}
	}
	return read, nil
}

// policyLines returns the lines of a policy file that say something.
func policyLines(text string) []policyLine {
	var lines []policyLine
	for index, line := range strings.Split(text, "\n") {
		if fields := strings.Fields(withoutComment(line)); len(fields) > 0 {
			lines = append(lines, policyLine{Number: index + 1, Fields: fields})
		}
	}
	return lines
}

// wrap says which line of the policy an error is about.
func (l policyLine) wrap(err error) error {
	return fmt.Errorf("policy line %d: %w", l.Number, err)
}

// readLanguages reads the language lines of a policy.
func readLanguages(lines []policyLine, known []lint.Language) (policy, error) {
	var read policy
	for _, line := range lines {
		if line.Fields[0] != directiveLanguage {
			continue
		}
		if err := read.language(line.Fields[1:], known); err != nil {
			return policy{}, line.wrap(err)
		}
	}
	if len(read.Readings) == 0 {
		return basePolicy(), nil
	}
	return read, nil
}

// language turns a language on, under the paths the line names.
func (p *policy) language(args []string, known []lint.Language) error {
	if len(args) == 0 {
		return fmt.Errorf("%s takes the name of a language: %s", directiveLanguage, languageNames(known))
	}
	language, found := languageNamed(known, args[0])
	if !found {
		return fmt.Errorf("%q is not a language ccl reads: %s", args[0], languageNames(known))
	}
	if _, err := p.named(args[0]); err == nil {
		return fmt.Errorf("%s %s comes once: name all its paths on one line", directiveLanguage, args[0])
	}
	paths, err := pathsOf(args[1:])
	if err != nil {
		return err
	}
	p.Readings = append(p.Readings, newReading(language, paths))
	return nil
}

// pathsOf cleans the paths of a language line, each of which lies under the
// root.
func pathsOf(args []string) ([]string, error) {
	paths := make([]string, 0, len(args))
	for _, arg := range args {
		cleaned := path.Clean(arg)
		if !fs.ValidPath(cleaned) {
			return nil, fmt.Errorf("%q is not a path under the root", arg)
		}
		paths = append(paths, cleaned)
	}
	return paths, nil
}

func (p *policy) add(directive string, args []string) error {
	switch directive {
	case directiveDisable:
		return p.disable(args)
	case directiveBan:
		return p.ban(args)
	}
	return fmt.Errorf("%q is not a directive; a line says %s, %s or %s",
		directive, directiveLanguage, directiveDisable, directiveBan)
}

// disable switches off a criterion read off the source, in the language the
// line names or else in every language the policy reads, for a reason that
// the line has to give.
func (p *policy) disable(args []string) error {
	targets, args, err := p.targets(args)
	if err != nil {
		return err
	}
	if len(args) == 0 || !readOffSource(args[0]) {
		return fmt.Errorf("%s takes a criterion of %s read off the source, got %q",
			directiveDisable, first.Code, strings.Join(args, " "))
	}
	if len(args) == 1 {
		return fmt.Errorf("say why %s is off: %s %s <why>", args[0], directiveDisable, args[0])
	}
	for _, target := range targets {
		target.Off[args[0]] = strings.Join(args[1:], " ")
	}
	return nil
}

// ban adds names a test should not call, in the language the line names or
// else in the one language the policy reads. The language says what it can
// take: in Go, names of a package under a criterion that is a matter of
// which function a test calls.
func (p *policy) ban(args []string) error {
	targets, rest, err := p.targets(args)
	if err != nil {
		return err
	}
	if len(targets) != 1 {
		return fmt.Errorf("%s names its language when the policy reads more than one: %s <language> %s",
			directiveBan, directiveBan, strings.Join(args, " "))
	}
	ban := banOf(rest)
	if err := targets[0].Language.CheckBan(ban); err != nil {
		return fmt.Errorf("%s %w, got %q", directiveBan, err, strings.Join(rest, " "))
	}
	targets[0].Bans = append(targets[0].Bans, ban)
	return nil
}

// banOf reads the fields of a ban line: a criterion, a package and the names
// of it that are banned.
func banOf(args []string) lint.Ban {
	var ban lint.Ban
	if len(args) > 0 {
		ban.Criterion = args[0]
	}
	if len(args) > 1 {
		ban.Package, ban.Names = args[1], args[2:]
	}
	return ban
}

// targets reads the language a line may name before its criterion, and
// returns the readings the line is about: that language alone, or else every
// language the policy reads.
func (p *policy) targets(args []string) ([]*reading, []string, error) {
	if len(args) == 0 || strings.HasPrefix(args[0], criterionPrefix) {
		all := make([]*reading, 0, len(p.Readings))
		for index := range p.Readings {
			all = append(all, &p.Readings[index])
		}
		return all, args, nil
	}
	target, err := p.named(args[0])
	if err != nil {
		return nil, nil, err
	}
	return []*reading{target}, args[1:], nil
}

// named finds the reading of a language by its name.
func (p *policy) named(name string) (*reading, error) {
	for index := range p.Readings {
		if p.Readings[index].Language.Name() == name {
			return &p.Readings[index], nil
		}
	}
	return nil, fmt.Errorf("%q is not a language the policy reads; `%s %s` reads it", name, directiveLanguage, name)
}

// readOffSource reports whether a criterion is one of CC-11 that ccl reads
// off the source: the ones a policy can switch off.
func readOffSource(id string) bool {
	return slices.ContainsFunc(first.Criteria, func(rule criterion) bool { return rule.ID == id })
}
