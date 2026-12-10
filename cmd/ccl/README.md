# ccl

`ccl` is a clean-code linter for Go. It measures the code of a repository against two principles of Robert C.
Martin's *Clean Code* (2008):

- **`CC-01`, the Boy-Scout Rule**: leave the code cleaner than you found it.
- **`CC-11`, F.I.R.S.T. tests**: fast, independent, repeatable, self-validating and timely, and written as
  arrange, act, assert.

It is made for code that is older than the rules. A baseline records the findings a repository starts with:
those may stay, new ones may not, and the baseline can only shrink. Nothing has to be rewritten on the day
the linter arrives, and nothing gets worse after it.

`ccl` is kept in the repository of [cani](https://github.com/Cray-HPE/cani), as a Go module of its own. It
imports the standard library alone and knows nothing about the repository it is kept in: it lints any Go
repository. What a repository has to tell it arrives as a flag, or in a [policy](#the-policy) the repository
commits beside its baseline.

## Install

```shell
go install github.com/Cray-HPE/cani/cmd/ccl@latest
```

`github.com/Cray-HPE/cani/cmd/ccl` is a module of its own, with no requirements: `go install` fetches this
directory alone. `@latest` is its newest release, tagged `cmd/ccl/vX.Y.Z`, or the newest commit of the main
branch while it has none.

`go install` puts `ccl` in `$(go env GOPATH)/bin`, or in `GOBIN` when that is set: a directory the user owns,
so it needs no root. That directory has to be on `PATH`.

It needs Go 1.23 or newer, and `git` for the flag `-base`. It reads Go with the parser of the Go it was built
with, so build it with a Go at least as new as the newest `go` line of the modules it lints. A file written
for a newer Go is listed as unread, with the `go` line that asks for it:

```shell
GOTOOLCHAIN=go1.27.0 go install github.com/Cray-HPE/cani/cmd/ccl@latest
```

## Quick start

Run `ccl` at the root of the repository it is to lint.

```shell
ccl score -findings          # how the code stands, and each finding with its file and line
ccl baseline -accept         # record those findings: the debt the repository starts with
git add .ccl-baseline.txt    # the baseline is a text file: commit it, review it
ccl check                    # the gate
```

The gate holds while the code matches the baseline:

```text
ccl: held: 4 recorded finding(s) in 2 file(s), none new; `score -findings` lists them
```

A change that adds a finding breaks it, and is told where the finding is and what to do about it:

```text
ccl: WORSE greet/greet_test.go CC-11.F1 no sleeping: 2 finding(s), baseline allows 1
    greet/greet_test.go:18: time.Sleep
    greet/greet_test.go:23: time.Sleep
    fix: wait on a channel, a sync primitive or an injected clock, not on time.Sleep
ccl: CC-01.1 no new debt is broken: 1 line(s) above the baseline; fix the findings above, or take them on deliberately with `baseline -accept`
```

A change that pays findings off breaks it too, until the gain is recorded. What was cleaned up cannot then
come back unnoticed:

```text
ccl: STALE greet/greet_test.go CC-11.F1: 0 finding(s), baseline records 1
ccl: STALE greet/greet_test.go CC-11.R3: 0 finding(s), baseline records 1
ccl: STALE greet/greet_test.go CC-11.S1: 0 finding(s), baseline records 1
ccl: CC-01.2 gains are recorded is broken: 3 line(s) the baseline does not match; run the `baseline` command and commit the baseline
```

```shell
ccl baseline                 # rewrite the baseline to match the code; commit it with the change
```

In continuous integration, hold a change to the branch it leaves, and run the tests shuffled:

```shell
ccl check -base origin/main -scout -annotate
go test -json -shuffle=on -count=2 ./... | ccl probe
```

`-base` asks git where the change left that branch, so the branch and the history back to that commit have
to be there: a shallow clone does not have them (`fetch-depth: 0` for `actions/checkout`).

## Commands

`ccl <command> -h` lists the flags of a command. Every command takes these four, though `ccl probe` reads no
baseline, no policy and no source:

| Flag | Meaning |
| --- | --- |
| `-root <dir>` | The directory to scan; the one `ccl` is run in unless set |
| `-baseline <file>` | The baseline file, relative to the root; `.ccl-baseline.txt` unless set |
| `-policy <file>` | The [policy](#the-policy) file, relative to the root; `.ccl-policy.txt` unless set. A policy file that is not there is no policy, unless this flag names it |
| `-nested` | In Go, also read the modules nested in the root module: directories with a `go.mod` of their own, which `go test ./...` leaves out |

A command reads what it can. A file or directory it cannot read, or a file it cannot parse, it lists as
`UNREAD`, with why, after everything else it has to say; it then ends with status 2, and `ccl baseline` writes
nothing. The findings of an unread file are unknown: the gate counts them neither as paid off nor as new.

### `ccl check`

The gate. It fails when the code holds a finding the baseline does not record (`CC-01.1`), or the baseline
a finding the code no longer holds (`CC-01.2`).

| Flag | Meaning |
| --- | --- |
| `-base <ref>` | The branch or commit the change is measured against. Lists the findings left in each package the change touched and left no cleaner (`CC-01.4`), and names the counts of the baseline that rose (`CC-01.3`) |
| `-scout` | With `-base`: also fail when a package the change touched carried findings and carries no fewer |
| `-annotate` | Also print what is reported as GitHub Actions annotations, which GitHub shows on the lines of a pull request |
| `-advisory` | Report what is broken without failing |

A change touches a package when it changes, adds, moves or removes a Go file of it, committed or not. With
`-scout`, a change to a package that carries findings has to fix one of them, in the code or in its tests:

```text
ccl: TOUCHED greet: 4 finding(s), it carried 3 at main
    greet/greet_test.go:18: CC-11.F1 no sleeping: time.Sleep
    greet/greet_test.go:23: CC-11.F1 no sleeping: time.Sleep
    fix CC-11.F1: wait on a channel, a sync primitive or an injected clock, not on time.Sleep
    greet/greet_test.go:19: CC-11.R3 no ambient machine state: os.Getenv
    fix CC-11.R3: pass the value in, or pin what the code reads with t.Setenv
    greet/greet_test.go:17: CC-11.S1 every test can fail: TestHelloWaits has no way to fail
    fix CC-11.S1: assert on the result with t.Error or t.Fatal, or through a helper that takes t
ccl: CC-01.4 touched packages get cleaner is broken: 1 touched package(s) no cleaner than at main; fix at least one finding in each package the change touches
```

### `ccl score`

The scorecard: how the code stands against every criterion, and the packages that hold the most findings,
which is where cleaning up pays most. It judges nothing: its exit status is 0 unless it could not read the
code.

| Flag | Meaning |
| --- | --- |
| `-findings` | List the findings behind the score, each with its file and line |
| `-only <prefix>` | With `-findings`: only the criteria that start with this, such as `CC-11.S` |
| `-under <path>` | With `-findings`: only the files whose path starts with this |
| `-top <n>` | How many packages to list by debt; 10 unless set |
| `-base <ref>` | The branch or commit the change is measured against: says whether `CC-01.3` and `CC-01.4` hold |

```text
ccl scorecard
    go         4 test(s) in 2 test file(s), 2 file(s) of code, 2 package(s)
...
CC-11  F.I.R.S.T. Tests & Determinism (go)                                    77.0
                                                                 found files score
  Fast                                                                        71.4
    CC-11.F1  ratchet   no sleeping                                  1     1   0.0
    CC-11.F2  ratchet   no external programs                         0     0 100.0
```

`CC-11` is scored once for each [language](#languages) the code is read in, out of the files of that
language. A criterion scores the share of the files it applies to that hold no finding of it, a group such
as `Fast` the weighted mean of its criteria, and the directive the plain mean of its groups. A criterion the
policy switches off reads `off`, with the reason the policy gives, and a criterion the language does not
read reads `n/a`, with why; neither counts in any mean.

### `ccl baseline`

Rewrites the baseline to match the code. It records what a change paid off, and findings that only moved
between the files of a package. It refuses new debt, and names the package that holds it (`GREW`).

| Flag | Meaning |
| --- | --- |
| `-accept` | Record new debt too, and write the first baseline. A deliberate act: say why in the commit |

### `ccl probe`

Judges a run of the tests, which shows what the source cannot: a test that passes in one run and fails in
another once the order changes (`CC-11.I5`), a test that ends in more than one way (`CC-11.R5`), and a test
slower than the budget (`CC-11.F4`). It reads the output of `go test -json` on standard input.

| Flag | Meaning |
| --- | --- |
| `-budget <duration>` | How long a test may take, its subtests included; `1s` unless set |
| `-advisory` | Report what is broken without failing |

```text
ccl probe: 4 test(s) in 3 package(s), 2 run(s) each
    CC-11.I5  strict    passes in any order                          1  75.0  passed in one run and failed in another
        order TestVisitCountsFromOne: failed 1 of 2 run(s)
    CC-11.R5  strict    same verdict every run                       1  75.0  ended in more than one way
        order TestVisitCountsFromOne: passed 1, failed 1, skipped 0
    CC-11.F4  advisory  inside the time budget                       0 100.0  slower than 1s
    0 test(s) skipped while running; CC-11.S2 lists where the source skips
```

A test whose verdict changes between runs breaks both `CC-11.I5` and `CC-11.R5`: the stream does not say
whether the order or chance changed it. A test that fails in every run, and a package that fails outside any
test (a build error, a panic, a timeout), fail whatever the order, so they say nothing about it. The probe
lists them apart, as `FAILING` and `BROKEN`, and ends with status 2, even with `-advisory`: fix them, and probe
again.

Each run draws an order of its own, and one order can hide what another shows. `ccl probe` reads as many
runs as it is given:

```shell
for run in 1 2 3; do go test -json -shuffle=on -count=2 ./...; done | ccl probe
```

## The baseline

The baseline is a text file with one line for each file and criterion that has findings:

```text
greet/greet_test.go CC-11.F1 1
```

`ccl` holds every file to its line: a count may fall, never rise, and a file with no line must have no
findings. It records counts and not line numbers, so editing a file does not move them. It reads the file
with either line ending, as git may check it out on Windows. Three things follow:

- **A cleanup shows in the diff.** The baseline loses lines or counts in the commit that cleans up.
- **Splitting or renaming a file is free.** Findings that only moved between the files of one package are
  not new debt: the gate says `MOVED`, not `WORSE`, and `ccl baseline` records the move.
- **Debt is only taken on deliberately.** There are no suppression comments. `ccl baseline -accept` is the
  one way to take a finding on, in a file that is reviewed; the [policy](#the-policy) switches a whole
  criterion off, in a file that is reviewed too.

| `ccl` says | It means | Do this |
| --- | --- | --- |
| `WORSE <file> <criterion>` | The file holds more findings than its line allows. Each is listed with its line number and a fix | Fix them |
| `MOVED <file> <criterion>` | The file holds more findings than its line allows, and its package no more than recorded: they moved between its files | `ccl baseline`, and commit the baseline with the change |
| `STALE <file> <criterion>` | The file holds fewer findings than recorded: something was paid off, moved or deleted | `ccl baseline`, and commit the baseline with the change |
| `GREW <package> <criterion>` | Said by `ccl baseline`: the package holds more findings than recorded, which is new debt it will not write down | Fix them, or take them on with `ccl baseline -accept` |
| `ACCEPTED <package> <criterion>` | With `-base`: the baseline records more findings of the criterion in the package than it did where the change started | Say why in the commit, or pay a finding off for each one taken on |
| `TOUCHED <package>` | With `-base`: the change touched a package that carries findings and left it no cleaner | Fix one of them; with `-scout` the gate fails until you do |
| `UNREAD <path>` | The file or directory could not be read, or the file parsed; the reason follows. Its findings are unknown | Fix the file, or the permission; for a file written for a newer Go, build `ccl` with that Go |
| `FAILING <package> <test>` | Said by `ccl probe`: the test failed in every run, so the run says nothing about its order | Fix the test, then probe again |
| `BROKEN <package>` | Said by `ccl probe`: the package failed outside any test: a build error, a panic or a timeout | Fix the package, then probe again |

## The policy

A repository that has something to say about the languages and the criteria says it in a policy file,
`.ccl-policy.txt` unless `-policy` names another, committed beside the baseline. Every command that reads the
source reads it, so the gate, the baseline and the scorecard agree on it. A repository needs none: with no
policy, `ccl` reads Go, under the whole root.

```text
# Our tests start the command they test; it is a program.
disable CC-11.F2 the package under test is a command-line wrapper

# We draw identifiers from gofrs/uuid, not google/uuid.
ban CC-11.R4 github.com/gofrs/uuid NewV4 NewV6 NewV7
```

| Line | Means |
| --- | --- |
| `language <name> [<path> ...]` | Read a [language](#languages), under the paths named, files or directories under the root, or else under the whole root. A policy with no `language` line reads Go; one with any reads the languages it names and no others. A language comes once, with all its paths on its line |
| `disable [<language>] <criterion> <why>` | Switch a criterion of `CC-11` that `ccl` reads off the source off, in the language named, or else in every language the policy reads. Its findings are no longer reported or recorded, the scorecard shows it `off` with the reason, and the baseline lines it had turn `STALE` until `ccl baseline` drops them. The reason is required |
| `ban [<language>] <criterion> <package> [<name> ...]` | Ban names under a criterion that is a matter of which call a test makes, in the language named, or else in the one language the policy reads. In Go, the names of a package, by its import path, under `CC-11.F1` to `F3`, `I1`, `I2`, `I4`, `R1` to `R4` or `S3`. With no names, every name of the package is banned |

A line may name a language only after a `language` line turns it on; the `language` lines are read first,
wherever they stand. A `#` starts a comment, as in the baseline. The criteria of `CC-01` and those only the
probe judges cannot be switched off, and a finding still cannot be waved through where it stands. A line
`ccl` cannot read stops the command with status 2, and names the line. A path a `language` line names that is
not there is listed as `UNREAD`.

A language is switched on with a policy and a baseline committed together: add its `language` line, read
what it finds with `ccl score -findings`, record that as its starting debt with `ccl baseline -accept`, and
commit both.

## Exit status

| Status | Meaning |
| --- | --- |
| 0 | The gate held, or the command only reports: `score`, and `check` or `probe` with `-advisory` |
| 1 | A gate is broken, or `ccl baseline` met new debt that it will not record without `-accept` |
| 2 | `ccl` could not do its work: a flag it does not know, a baseline or a policy it cannot read, no baseline for `ccl check` to hold the code to, a file or directory it cannot read or parse (every command still reports what it could read), a `-base` git cannot find when `-scout` asks for it, a run of the tests in which a test never passed or a package broke outside any test |

A typo in a flag is therefore never mistaken for a clean result or for new debt, and neither is a file `ccl`
could not read. `go run` turns every failure of the program it runs into 1, so run the installed `ccl` where
the difference matters.

## The criteria

Every criterion has one of three enforcements:

| Enforcement | Meaning |
| --- | --- |
| **ratchet** | Recorded per file in the baseline. A count may fall, never rise |
| **strict** | No baseline. Any finding fails the command that measures it |
| **advisory** | Scored and listed. Never recorded, never fatal |

The tables list each criterion under the name `ccl` prints, and how a finding of it is fixed in any
language; [each language](#languages) says how in its own words, and `ccl` prints those.
[The directives](../../docs/development/clean_code.md) say what each one asks for and exactly what `ccl`
takes for a finding.

`CC-01` judges a change, not a file. `ccl check` and `ccl score` say of each criterion whether it held:

| Criterion | Rule | Enforcement | A finding is fixed by |
| --- | --- | --- | --- |
| `CC-01.1` | no new debt | strict | fix the findings above, or take them on deliberately with `baseline -accept` |
| `CC-01.2` | gains are recorded | strict | run the `baseline` command and commit the baseline |
| `CC-01.3` | recorded debt only shrinks | advisory | pay off a finding for each one taken on |
| `CC-01.4` | touched packages get cleaner | advisory; strict with `-scout` | fix at least one finding in each package the change touches |

`CC-11`, as far as the source shows it. `ccl check`, `ccl score` and `ccl baseline` read these off the test
files of each [language](#languages), and `CC-11.T1` off the code:

| Criterion | Rule | Enforcement | A finding is fixed by |
| --- | --- | --- | --- |
| **Fast** | | | |
| `CC-11.F1` | no sleeping | ratchet | wait on the event itself or on an injected clock, not on time passing |
| `CC-11.F2` | no external programs | ratchet | call the code behind the command; a test that starts programs belongs with the end-to-end tests |
| `CC-11.F3` | no reaching for the network | ratchet | serve the fixture from a server the test starts, and send only to it |
| **Independent** | | | |
| `CC-11.I1` | environment only via the framework | ratchet | set the variable through the test framework, which puts it back when the test ends |
| `CC-11.I2` | working directory only via the framework | ratchet | change directory through the test framework, which puts it back when the test ends |
| `CC-11.I3` | package state is put back | ratchet | put the state back in a cleanup written beside the change |
| `CC-11.I4` | private temp space | ratchet | use a directory unique to the test, removed after it |
| **Repeatable** | | | |
| `CC-11.R1` | no wall clock | ratchet | pass a fixed time in, or inject the clock |
| `CC-11.R2` | no unseeded randomness | ratchet | use fixed inputs, or a generator with a constant seed |
| `CC-11.R3` | no ambient machine state | ratchet | pass the value in, or pin what the code reads |
| `CC-11.R4` | fixed identifiers | ratchet | use a literal identifier, so that a failure reads the same on every run |
| **Self-validating** | | | |
| `CC-11.S1` | every test can fail | ratchet | assert on the result |
| `CC-11.S2` | no skipping | ratchet | build the fixture the test needs; a check of a live service belongs with the integration tests |
| `CC-11.S3` | the verdict comes from the framework | ratchet | report through the test framework; printing and exiting bypass the verdict |
| `CC-11.S4` | no swallowed panics | ratchet | fail the test where the panic is recovered |
| **Timely** | | | |
| `CC-11.T1` | code ships with tests | ratchet | add tests beside the code |
| **Readable** | | | |
| `CC-11.A1` | arrange, act, assert | ratchet | split the test so that it acts once, then checks what that did; give a second behaviour its own test or table case |

`CC-11`, as far as only a run shows it. `ccl probe` judges these:

| Criterion | Rule | Enforcement | A finding is fixed by |
| --- | --- | --- | --- |
| `CC-11.F4` | inside the time budget | advisory | replace the slow dependency with one that lives in memory |
| `CC-11.I5` | passes in any order | strict | find the state an earlier test leaves behind and put it back there |
| `CC-11.R5` | same verdict every run | strict | remove what differs between runs: order, time, randomness or leftovers |

## Languages

`ccl` reads each language through a reader of its own. The reader finds the criteria of `CC-11` it can see in
the source of that language and hands back findings; the gate, the baseline and the scorecard work on
findings alone, whatever their language. A finding is fixed as its language says. The
[policy](#the-policy) says which languages `ccl` reads, and where: Go under the whole root, unless it says
otherwise.

### Go

The reader of Go reads every criterion of `CC-11` that the source shows. A finding is fixed in Go by:

| Criterion | In Go |
| --- | --- |
| `CC-11.F1` | wait on a channel, a sync primitive or an injected clock, not on time.Sleep |
| `CC-11.F2` | call the Go function behind the command; a test that starts programs belongs with the end-to-end tests |
| `CC-11.F3` | serve the fixture from httptest and use the client that server hands out |
| `CC-11.I1` | t.Setenv puts the variable back when the test ends |
| `CC-11.I2` | t.Chdir puts the directory back when the test ends |
| `CC-11.I3` | restore the variable in a t.Cleanup or defer function written beside the change |
| `CC-11.I4` | use t.TempDir(): it is unique to the test and removed after it |
| `CC-11.R1` | pass a fixed time.Date value in, or inject the clock |
| `CC-11.R2` | use fixed inputs, or rand.New with a constant seed |
| `CC-11.R3` | pass the value in, or pin what the code reads with t.Setenv |
| `CC-11.R4` | parse a literal with uuid.MustParse so a failure reads the same on every run |
| `CC-11.S1` | assert on the result with t.Error or t.Fatal, or through a helper that takes t |
| `CC-11.S2` | build the fixture the test needs; a check of a live service belongs with the integration tests |
| `CC-11.S3` | report with t.Error or t.Log; printing and exiting bypass the verdict |
| `CC-11.S4` | fail the test in the function that calls recover() |
| `CC-11.T1` | add a _test.go file to the package |
| `CC-11.A1` | split the test so that it acts once, then checks what that did; give a second behaviour its own test or table case |

#### What it reads in Go

`ccl` reads the Go files under the root that people write and that `go test ./...` builds on some platform,
and takes each directory for a package. It reads the top of a file before the rest, as the go tool does, so
that a file the go tool passes over is never parsed. It passes over:

- directories named `vendor` or `testdata`, and every directory and file whose name starts with `.` or `_`
- the directories an `ignore` directive of a `go.mod` names (Go 1.25)
- a module nested in the root module: a directory below the root with a `go.mod` of its own, unless
  `-nested` asks for it. Where the root holds no `go.mod`, as at the top of a repository of several modules,
  every module under it is read
- generated files: those that carry the `// Code generated ... DO NOT EDIT.` line above the package clause
- files whose build line needs a tag that has to be asked for, such as `integration` or `ignore`: a
  `//go:build` line, or the `// +build` lines of an older file. Tests behind such a tag are not judged, and do
  not count as the tests of their package (`CC-11.T1`)

What it cannot read, it lists as `UNREAD` and reads on.

#### What it takes on trust in Go

`ccl` reads syntax. It does not resolve types, build the code or run it, which keeps it fast and free of
dependencies, and sets its limits:

- It follows imports, renamed ones included, and tells a local from a package of the same name by the scope
  rules of the language. It does not see a method value (`fail := t.Fatal`) or a dot import.
- The calls a test should not make are a table of names (`bannedNames` in `internal/golang/cc11_names.go`). All but one of
  its packages are of the standard library: `CC-11.R4` knows the generators of `github.com/google/uuid`, and
  a policy bans those of another package, such as `github.com/gofrs/uuid`.
- `CC-11.F3` judges a call by where it goes. An address is the test's own when it comes from a server or a
  listener of the test (a field or method named `URL` or `Addr`) or names the loopback, and a local is
  followed a few assignments back. The default client, dialers and resolver are findings unless the address
  is the test's own; a client the test builds bare, an `http.Client` with no `Transport` or a `net.Dialer`,
  only when it is given a literal host off the machine. A client from elsewhere, or with a transport of its
  own, may never touch the network and is not judged, and an address handed to a helper is not followed.
- An `Example` is not held to `CC-11.S3`: what it prints is its verdict, and `log.Fatal` ends it as a
  failure. `TestMain` and `init` set up the run of the whole package, where nothing that takes `t` reaches:
  they are not held to `CC-11.I1` to `I4`, though a helper they call is.
- A criterion is switched off in the policy alone, for the whole repository and with a reason, and a
  finding cannot be waved through where it stands: the baseline is the one place a finding is accepted.
- A helper that is handed `t` is trusted to assert (`CC-11.S1`), and a restore is credited only in the
  function or in a helper of the same package (`CC-11.I3`).
- `CC-11.A1` reports only what it can judge. A test whose act or check it does not find is not judged, and
  never counts.
- A criterion is scored by file, so one finding makes a file count as not clean.
- `ccl probe` sees what the runs it is given show. A dependence on order that none of them drew stays
  hidden, and a test that never passes shows none.

[What the reading takes on trust](../../docs/development/clean_code.md#what-the-reading-takes-on-trust)
has the fine print of each criterion.
