# Clean Code Directives

The directives are the core principles of Robert C. Martin's *Clean Code* (2008), written down as rules this
repository can check. Each has a code (`CC-01` to `CC-14`), a handful of criteria to score against, and a way
to check every criterion with standard Go tooling or with `ccl`, the clean-code linter kept in this repository
as a Go module of its own, at `cmd/ccl`. It uses the standard library alone and lints any Go repository, this
one included.

This page is informational: it says what each directive asks and how it can be checked. Two directives have
a check in `ccl` today, `CC-01` and `CC-11`; what it finds is reported and held to nothing. The others are
written down with their checks so that each can be switched on when the team is ready for it.

Most of the code is older than the directives, so none of them asks for a rewrite. `ccl` is made for such
code: a baseline records the findings that were already there, so that those may stay, new ones may not, and
the baseline can only shrink. This repository records no baseline yet. Until it does, `CC-01`, which compares
a change with the baseline, is not measured, and what `ccl` finds of `CC-11` is counted, not held to a count.

```shell
make cleancode-score      # how the code stands against every criterion; never fails
make cleancode-score CLEANCODE_FLAGS=-findings   # every finding, with its file and line
make cleancode-probe      # run the unit tests shuffled and repeated
```

`make cleancode` and `make cleancode-baseline` work on a baseline, so today each only says that there is
none: see [What the make targets do](#what-the-make-targets-do).

## The directives at a glance

| Code | Directive | *Clean Code* | Today | Checked by |
| --- | --- | --- | --- | --- |
| [CC-01](#cc-01-boy-scout-rule) | Boy-Scout Rule: leave the code cleaner than you found it | ch. 1 | needs a baseline | `make cleancode` |
| [CC-02](#cc-02-meaningful-names) | Meaningful names | ch. 2, N1-N7 | planned | golangci-lint |
| [CC-03](#cc-03-small-functions-that-do-one-thing) | Small functions that do one thing | ch. 3, G30, G34 | planned | golangci-lint |
| [CC-04](#cc-04-few-arguments-no-flags-no-side-effects) | Few arguments, no flags, no side effects | ch. 3, F1-F3 | planned | golangci-lint |
| [CC-05](#cc-05-dont-repeat-yourself-name-your-values) | Don't repeat yourself; name your values | ch. 3 and 12, G5, G25 | planned | golangci-lint |
| [CC-06](#cc-06-formatting) | Formatting | ch. 5 | partly on | `make fmt` |
| [CC-07](#cc-07-comments-and-dead-code) | Comments and dead code | ch. 4, C1-C5, F4, G9 | partly on | `make lint` |
| [CC-08](#cc-08-error-handling) | Error handling | ch. 7 | partly on | `make lint` |
| [CC-09](#cc-09-objects-data-structures-and-the-law-of-demeter) | Objects, data structures and the Law of Demeter | ch. 6, G36 | planned | golangci-lint, `ccl` |
| [CC-10](#cc-10-boundaries-and-the-direction-of-dependencies) | Boundaries and the direction of dependencies | ch. 8 and 11 | partly on | `make deps-guard` |
| [CC-11](#cc-11-first-tests-and-determinism) | F.I.R.S.T. tests and determinism | ch. 9, T1-T9 | measured | `make cleancode-score`, `make cleancode-probe`, `make utest` |
| [CC-12](#cc-12-single-responsibility-and-cohesion) | Single responsibility and cohesion | ch. 10 | partly on | `make sizecheck` |
| [CC-13](#cc-13-systems-construction-apart-from-use) | Systems: construction apart from use | ch. 11 | planned | golangci-lint |
| [CC-14](#cc-14-concurrency) | Concurrency | ch. 13 | planned | `go test -race`, golangci-lint |

The letter codes (N1, F3, G36, T4, ...) are the heuristics of chapter 17, "Smells and Heuristics".

"Today" says what the repository does about a directive now. `ccl` counts the findings of a measured one. A
make target the repository already had covers some criteria of one that is partly on. A planned one is
written down only.

Every criterion has one of four enforcements:

| Enforcement | Meaning |
| --- | --- |
| **ratchet** | Recorded per file in a baseline. A count may fall, never rise; a file with no line must be clean. Until `ccl` has a baseline, it only counts its ratchets |
| **strict** | No baseline. Any finding fails the command that measures it |
| **advisory** | Scored and listed. Never recorded, never fatal |
| **planned** | Written down here, with its check, and not measured yet |

## Three ways to lint, score and enforce

There are three ways to hold code to a directive. They see different things, so the directives name checks of
all three kinds, each for what it sees.

| | Way 1: linters on the diff | Way 2: an analyzer with a baseline | Way 3: probe the behaviour |
| --- | --- | --- | --- |
| Lint with | golangci-lint and `go vet` | `ccl`, which reads the source with `go/ast` | `go test -shuffle=on -count=2 -json` |
| Score | Issues per criterion; new issues per change | Share of files a criterion leaves clean, rolled up to 0-100 | Share of tests that pass in any order, every run, in time |
| Enforce | `--new-from-merge-base`: only what a branch adds is judged | A committed baseline that can only shrink | The exit status of the run |
| Code that predates it | Not looked at | Recorded, line by line | Has to be fixed, or the run fails |
| Sees of CC-01 | "Add nothing new" | All of it: the baseline is how the code was found | Nothing |
| Sees of CC-11 | The calls a test should not make | Those calls, and structure: a test that cannot fail, state not put back, code with no tests, a test that acts again after checking | Order dependence, changing verdicts, slow tests |
| Costs | Configuration | About 6,200 lines of Go and one text file to keep | `PROBE_RUNS` full runs of the tests, each twice |
| Carries today | None yet | CC-11 (`make cleancode-score`); CC-01 needs a baseline | CC-11 (`make cleancode-probe`) |

**Way 1** is the cheapest: most criteria of CC-02 to CC-10 and CC-12 to CC-14 already exist as linters. It
judges added lines only, so it cannot see an assertion that was deleted or state that an old helper leaves
behind, and it has no memory of how the code was found. Tried on CC-11 with `forbidigo`, `reassign`,
`usetesting` and `thelper`, it reported the same 32 banned calls as `ccl`, and 141 reassigned
package variables with no way to tell the restored from the forgotten; it had nothing to say about tests that
cannot fail or code that has no tests.

**Way 2** is the system of record: every finding carries a criterion, the scores come from it, and its
baseline is what makes CC-01 checkable at all. It reads syntax, not types and not behaviour.

**Way 3** is the only proof of determinism. On its first run it found what neither reading of the source
could: three tests in `pkg/devicetypes` that pass in the order they are written and fail once shuffled, and
seven more that skip instead of running. It only knows about tests, and what it finds depends on the order it
drew, so `make cleancode-probe` runs them `PROBE_RUNS` times, three unless set, each in an order of its own.

To switch a planned directive on, start with Way 1 where a linter exists. Move a criterion to
Way 2 when it needs structure a linter does not look at, or a baseline rather than a diff. Use Way 3 for
anything that is only true while the code runs.

## What the make targets do

Four make targets run `ccl` on this repository. Two of them report and need no baseline. The other two work
on a baseline, which this repository does not record yet.

| Target | Runs | What it does here |
| --- | --- | --- |
| `make cleancode-score` | `ccl score` | Prints the scorecard: each criterion `ccl` reads off the source with its findings and its score, and the packages that hold the most findings. It judges nothing |
| `make cleancode-probe` | `go test -json`, read by `ccl probe` | Runs the unit tests shuffled and twice, `PROBE_RUNS` times, and reports what only a run shows: a test that passes in one run and fails in another, a test that ends in more than one way, a test slower than a second |
| `make cleancode` | `ccl check` | The gate of `ccl`: it compares the code with a baseline. With none, it says that the baseline is not there and ends with status 2 |
| `make cleancode-baseline` | `ccl baseline` | Rewrites the baseline to match the code. With none, it says so and writes nothing; `-accept` records a first one |

`cmd/ccl/README.md`, the guide of the tool, describes the gate and the baseline: what `ccl check` reports and
what to do about it, what a line of the baseline means, how debt is taken on, and the flags of both.

`CLEANCODE_FLAGS` passes flags through to the tool:

| Flag | For | Effect |
| --- | --- | --- |
| `-advisory` | `cleancode-probe` | Report what is broken without failing |
| `-findings` | `cleancode-score` | List the findings behind the score, each with its file and line: those of the ratchet criteria, unless `-only` says otherwise |
| `-only CC-11.S` | `cleancode-score` | With `-findings`: only criteria that start with this |
| `-under pkg/visual` | `cleancode-score` | With `-findings`: only files under this path |

The targets that read the source also pass `-nested`, so that `ccl` reads `cmd/ccl`, a module nested in this
one, which `go test ./...` leaves out. `bin/ccl <command> -h` lists every flag of a command, once `make ccl`
has built the tool. `ccl` exits with 0
when it held, 1 when a gate is broken, and 2 when it could not do its work, so that a typo in a flag is never
mistaken for a clean result or for new debt. The targets build `bin/ccl` and run it, rather than `go run`,
which turns 2 into 1: make then reports the status as `Error 1` or `Error 2`. Make itself exits with 2 for
either, so a script that has to tell them apart runs `bin/ccl`.

## CC-01: Boy-Scout Rule

> Leave the campground cleaner than you found it. (*Clean Code*, ch. 1)

`ccl` reads the rule against a baseline. The baseline is how the code was found: a change may not add to it,
and what a change pays off is taken out of it for good. A change is measured from where its branch left
`LINT_BASE`, `origin/main` unless the environment names another branch. This repository records no baseline
yet, so none of the four criteria is measured, and the scorecard shows each as `n/a`.

| Criterion | Asks | Measured by | Enforcement |
| --- | --- | --- | --- |
| `CC-01.1` no new debt | No file holds a finding the baseline does not record | `make cleancode`: findings above the baseline | strict |
| `CC-01.2` gains are recorded | The baseline records no finding the code has paid off, so a cleanup cannot be undone unnoticed | `make cleancode`: recorded findings already paid off | strict |
| `CC-01.3` recorded debt only shrinks | A change ends with no more recorded findings than it started with | `make cleancode-score`: findings where the branch left `LINT_BASE`, and now | advisory |
| `CC-01.4` touched packages get cleaner | Every package a change touches that carried findings carries fewer afterwards | `make cleancode`: the findings left in each touched package that is no cleaner; `make cleancode-score`: packages touched and left cleaner, out of those that carried findings | strict in `make cleancode`, which passes `-scout`; advisory in `ccl` without it |

CC-01 is a direction, not a level, so it has no score out of 100: each criterion is held or broken, with the
numbers behind it. The diff of a baseline shows the same thing with standard tooling: a change that follows
the rule only removes lines or lowers counts.

`CC-01.4` is how legacy code gets migrated without a campaign. A change touches a package when it changes,
adds, moves or removes any Go file in it, tracked by git yet or not, so a change to code asks for a cleanup of the tests beside it: an untested package needs
a first test, and a package whose tests carry findings has to lose one. The gate lists what there is to fix
in each package a branch touched and, with `-scout`, which `make cleancode` passes, fails until one of them
is fixed.

The same rule already guards two other measures: `tools/size-exceptions.txt` (CC-12) and
`tools/coverage-floors.txt` (`CC-11.T2`).

## CC-11: F.I.R.S.T. Tests and Determinism

Chapter 9 of *Clean Code* gives clean tests five rules, which spell F.I.R.S.T.: fast, independent,
repeatable, self-validating and timely. Determinism is what the middle three add up to: the verdict of a test
depends on the code under test and on nothing else. Not on the order of the tests, the clock, the machine,
the network, or what the last run left behind. The same chapter asks that a test read as BUILD-OPERATE-CHECK,
which the tests here write as arrange, act, assert (`CC-11.A1`).

"First reading" is what each criterion found when it was first measured; `make cleancode-score`
has today's numbers. With no baseline recorded yet, the ratchets that `ccl` reads are counted and nothing is
held to them. `CC-11.T2` is held already, by `make utest`.

| Criterion | Asks | Found by | Enforcement | First reading |
| --- | --- | --- | --- | --- |
| **Fast** (T9) | | | | |
| `CC-11.F1` no sleeping | A test waits on a channel, a sync primitive or an injected clock | `time.Sleep`; a statement that only receives from `time.After`, `time.Tick` or the `C` of a timer | ratchet | 0 |
| `CC-11.F2` no external programs | A test calls the Go function behind a command; programs belong in `spec/` | `exec.Command`, `exec.CommandContext`, `exec.LookPath`, `os.StartProcess`, `syscall.Exec`, `ForkExec`, `StartProcess` | ratchet | 6 in 5 files |
| `CC-11.F3` no reaching for the network | A test talks only to a server it started, through that server's client | `http.Get`, `Head`, `Post`, `PostForm`, a method of `http.DefaultClient`, `net.Dial*` and `net.Lookup*`, unless the address comes from a server or listener of the test (`srv.URL`, `ln.Addr()`) or names the loopback; the `Get`, `Head`, `Post`, `PostForm` or `Do` of an `http.Client` the test builds with no `Transport`, or the `Dial` of a `net.Dialer`, given a literal host off the machine | ratchet | 1 |
| `CC-11.F4` inside the time budget | No test takes longer than a second, its subtests included | `make cleancode-probe` (`-budget`) | advisory | 9 tests |
| **Independent** | | | | |
| `CC-11.I1` environment only via the framework | The variable is put back when the test ends: in Go, `t.Setenv` | `os.Setenv`, `os.Unsetenv`, `os.Clearenv`, and the same three of `syscall`. Not in `TestMain` or `init`, which set up the whole run where `t` does not reach | ratchet | 0 |
| `CC-11.I2` working directory only via the framework | The directory is put back when the test ends: in Go, `t.Chdir` | `os.Chdir`, `syscall.Chdir`, outside `TestMain` and `init` | ratchet | 0 |
| `CC-11.I3` package state is put back | A function that changes a package-level variable restores it in a `defer` or `t.Cleanup` | An assignment, index write, `delete`, `clear` or `++` on a variable of its own package or of another (`os.Stdout`, `config.Cfg`), or a call to `log.SetOutput`, `SetFlags` or `SetPrefix`, with no restore in the function or in a helper of its package that it calls. One finding for each variable. `TestMain` and `init` set the package up and are not held to it; a helper they call is | ratchet | 16 in 7 files |
| `CC-11.I4` private temp space | Files go under `t.TempDir()` | `os.MkdirTemp("", ...)`, `os.CreateTemp("", ...)` and their `io/ioutil` forerunners, `os.TempDir()`, a literal path under `/tmp` or `/var/tmp`, outside `TestMain` and `init` | ratchet | 13 in 5 files |
| `CC-11.I5` passes in any order | Shuffling the tests changes nothing | `make cleancode-probe`: a test that passes in one run and fails in another. A test that fails in every run, or a package that breaks outside any test, fails whatever the order: the probe lists it apart, as `FAILING` or `BROKEN`, and ends with status 2 | strict | 3 tests |
| **Repeatable** | | | | |
| `CC-11.R1` no wall clock | Time is a fixed `time.Date` value or an injected clock | `time.Now`, `time.Since`, `time.Until` | ratchet | 0 |
| `CC-11.R2` no unseeded randomness | Inputs are fixed, or drawn from `rand.New` with a constant seed | The top-level draws of `math/rand` and `math/rand/v2`, and `rand.Seed`; anything from `crypto/rand`; `quick.Check` with no configuration | ratchet | 0 |
| `CC-11.R3` no ambient machine state | What the code reads is passed in or pinned with `t.Setenv` | `os.Getenv`, `os.LookupEnv`, `os.Environ`, `os.ExpandEnv`, `os.Hostname`, `os.User*Dir`, `os.Getwd`, `os.Getpid`, `os.Executable`, `syscall.Getenv`, `os/user` | ratchet | 10 in 6 files |
| `CC-11.R4` fixed identifiers | A failure reads the same on every run: `uuid.MustParse` of a literal | `uuid.New`, `uuid.NewString` and the other generators | ratchet | 2,857 in 270 files |
| `CC-11.R5` same verdict every run | A test ends the same way each time it runs | `make cleancode-probe`: a test that ends in more than one way, in one order or from one order to the next | strict | 9 tests |
| **Self-validating** | | | | |
| `CC-11.S1` every test can fail | A test asserts: it can fail without panicking | A `TestXxx` with no `t.Error`, `t.Fatal` or `t.Fail`, that hands `t` to nothing and runs no named subtest | ratchet | 22 in 11 files |
| `CC-11.S2` no skipping (T4) | A test builds the fixture it needs; a live-service check belongs in `spec/integration` | `t.Skip`, `t.Skipf`, `t.SkipNow`; the probe lists what skips while running | ratchet | 18 in 7 files |
| `CC-11.S3` the verdict comes from the framework | Nobody has to read output to know whether a test passed: in Go, `testing.T` says | `fmt.Print*`, `log.Print*`, `log.Fatal*`, `log.Panic*`, `os.Exit`, `print`, `println`, `fmt.Fprint*` to `os.Stdout` or `os.Stderr`. Not `os.Exit` in `TestMain`, nor anything in an `Example`, whose verdict is what it prints and which `log.Fatal` ends as a failure | ratchet | 0 |
| `CC-11.S4` no swallowed panics | A recovered panic fails the test or is the thing asserted | `recover()` in a function with no way to fail the test | ratchet | 0 |
| **Timely** (T1, T2) | | | | |
| `CC-11.T1` code ships with tests | Every package with behaviour has a test | A file that declares a function, in a package where no `_test.go` file declares a test | ratchet | 46 files |
| `CC-11.T2` coverage does not fall | A package keeps the statement coverage it reached | `make utest`: `tools/covercheck.sh` against `tools/coverage-floors.txt` | ratchet | see the floors file |
| **Readable** (BUILD-OPERATE-CHECK) | | | | |
| `CC-11.A1` arrange, act, assert | A test builds what it needs, does one thing, and checks what that did, in that order; its name says what it proves | The act is the function of the package under test that the test's name names, or else a call into that package made for its effect. A second act on fresh inputs after a check, checked in turn, is a finding at the second act; a test whose act or check is not found is not judged | ratchet | 161 in 92 files |

### What the source cannot show

Reading the source finds the cause when it is written in one place; only a run finds the effect.
`pkg/devicetypes` is the worked example. `CC-11.I3` points at one helper, `resetRegistries` in `all_test.go`,
which empties ten package-level registries and puts none of them back. It is called about a hundred times,
and each call leaves the device-type library changed for whatever runs next. `make cleancode-probe` shows
what that costs: once the order is shuffled, three tests fail and seven more skip instead of running. One call
to the helper accounts for all ten: nine pass on their own and fail or skip after it, and
`TestSuggestTypesMgmtSwitchFallback` passes only after it, because it relies on the library an earlier test
emptied. So the fix belongs in the helper: take `t`, save the registries and restore them in `t.Cleanup`;
`TestSuggestTypesMgmtSwitchFallback` then calls it for the empty library it needs.

When the probe is clean, make it permanent with standard tooling by adding `-shuffle=on` to the `go test`
line in `tools/covercheck.sh`.

### What the reading takes on trust

`ccl` reads syntax, which keeps it fast (about two seconds for the repository) and free of
dependencies, and sets its limits:

- It follows imports, renamed ones included, and tells a local from a package of the same name by the scope
  rules of the language: `uuid := uuid.New()` still calls the package. The linter and the judge of
  `CC-11.A1` ask the same reading, in `internal/syntax`. It does not resolve types, so it does not see a
  method value (`fail := t.Fatal`) or a dot import.
- It reads the files `go test ./...` builds on some platform, and reads the top of a file before the rest, as
  the go tool does, so that a file it passes over is never parsed. A file whose name starts with `_` or `.`,
  or whose `//go:build` line, or `// +build` lines in an older file, need a tag that has to be asked for
  (`ignore`, `integration`), is passed over: tests behind such a tag are not judged, and do not count as the
  tests of their package (`CC-11.T1`). So are the directories an `ignore` directive of a `go.mod` names, and
  a module nested in the root module unless `-nested` asks for it.
- What it cannot read, a directory without permission, a dangling link, a file the parser rejects, it lists
  as `UNREAD` and reads on; the command then ends with status 2. Its parser is that of the Go `ccl` was built
  with, so a file written for a newer Go is unread until `ccl` is built with that Go, and the note says so.
- `CC-11.F3` judges a call by where it goes. An address is the test's own when it comes from a server or a
  listener of the test (a field or method named `URL` or `Addr`) or names the loopback; a local is followed a
  few assignments back, and a request to where it was made for. The default client, dialers and resolver are
  findings unless the address is the test's own; a client the test builds bare (an `http.Client` with no
  `Transport`, a `net.Dialer`) only when it is given a literal host off the machine. A client from elsewhere,
  or with a transport of its own, is not judged, and an address handed to a helper is not followed.
- An `Example` is not held to `CC-11.S3`, and `TestMain` and `init` are not held to `CC-11.I1` to `I4`: they
  set up the run of the whole package, where nothing that takes `t` reaches. A helper they call is held to
  them like any other function.
- A receive from `time.After` that is a case of a `select` bounds a wait and is no finding (`CC-11.F1`).
- A helper that is handed `t` is trusted to assert (`CC-11.S1`). So is a subtest written as a named function.
- A restore is credited when it is in the function or in a helper of the same package, however many calls
  away (`CC-11.I3`). It is a write in a function the code defers, hands to `t.Cleanup` or returns to its
  caller, written in place or held in a local, or a setter it defers directly. A named function registered
  that way, a restore function a caller throws away, and a helper from another package are not looked into.
- `CC-11.A1` only reports what it can judge. A test whose name names no function of the package and that
  makes no call into it for its effect, whose act is followed by guards (`if err != nil { t.Fatal(err) }`)
  alone, whose act and checks are both inside one helper, or whose subtests are named functions is not
  judged, and never counts.
- `CC-11.A1` reads "does one thing" as one act-assert cycle: a test that acts several times before it
  checks passes, and so does a first cycle checked only by a guard. Only a repeat of the act is a second
  cycle: a test that checks the function its name names and goes on to check another one passes. A precondition asserted with the act
  itself, and an idempotence test that checks after each run, read as two cycles.
- `CC-11.A1` tells reading a result from acting again by data flow, not by meaning: a call on what the act
  returned reads it (`err.Error()`, `decode(got)`), even a command such as `Remove(got.ID)`, and so does the
  same call repeated with only a method call in between. Names are matched as camel-case words
  (`TestLoadVLANs_SendsPayload` names `loadVLANs`, `TestFetch_CancelledContext` names `FetchDevices`), so a
  method of the package that shares its name with another type's (`String`, `Error`) can be taken for the
  act. Acts through function values, checks in a deferred function, and helpers of other packages other
  than by their names (`assert*`, `check*`, `expect*`, `verify*`; `require*`, `must*` as guards) are not
  followed, and each pass of a loop is judged as a case of its own.
- A criterion is scored by file, so one finding makes a file count as not clean.
- A repository switches a criterion off, or bans a name ccl does not know, in a policy file it commits
  (`.ccl-policy.txt`); `cmd/ccl/README.md` has its form. A finding is still never waved through where it
  stands.

`CC-11.R4` is counted like the rest, and is most of what `ccl` finds: random identifiers are in 270 test
files. One cannot change a verdict unless an order depends on it, which `CC-11.I5` and `CC-11.R5` would
catch; what it costs is a failure message that differs on every run.

## The linter: `ccl`

`cmd/ccl` is a Go module of its own, `github.com/Cray-HPE/cani/cmd/ccl`, with no requirements. It imports
nothing from the rest of the repository, so it lints any Go module, and it is built, tested and released on
its own: `go -C cmd/ccl test ./...`, and tags `cmd/ccl/vX.Y.Z`.

```shell
go install github.com/Cray-HPE/cani/cmd/ccl@latest
ccl baseline -accept                                   # record the findings a repository starts from
ccl check -base origin/main -scout                     # the gate
ccl score -findings                                    # the scorecard, and each recorded finding
go test -json -shuffle=on -count=2 ./... | ccl probe   # what only a run shows
```

`cmd/ccl/README.md` is its guide, written for a repository that has nothing to do with this one: every
command and flag, and what the tool prints.

Its baseline is `.ccl-baseline.txt` unless `-baseline` names another file, its policy `.ccl-policy.txt`
unless `-policy` does, and it reads the directory it is run in unless `-root` names another. The make
targets here build it into `bin/ccl` and pass `-baseline tools/cleancode-baseline.txt` and `-nested`; the
repository has neither a baseline at that path nor a policy yet. `make
fmt`, `make vet`, `make lint` and `make utest` reach into `cmd/ccl` with `go -C`. What it prints names its own commands, not those targets:
`score -findings` is `make cleancode-score CLEANCODE_FLAGS=-findings` here, and `baseline` is
`make cleancode-baseline`.

Its files are named for the directive they hold, so that the id of a criterion leads to the code to edit:
`grep -rl CC-11.I3 cmd/ccl`. A test file has the name of the file it tests. The gate, the baseline and the
scorecard work on findings, whatever their language; the reader of each language, under `internal/`, is the
only code that parses it. A test fails when any other code imports `go/ast`, and another when a file imports
a reader, unless it is `core_languages.go`, which lists the readers, or the probe. The probe still reads Go
alone: it judges the output of `go test -json`, and asks the reader of Go for the module path.

| Files of `cmd/ccl` | Hold |
| --- | --- |
| `catalog.go` | Every directive and criterion: id, title, fix, weight and enforcement |
| `core_languages.go` | The languages ccl reads, and what their readers found together |
| `internal/lint` | What ccl and a reader agree on: the criteria a reader finds, the findings and census it hands back, what the policy tells it |
| `cc01_*.go` | CC-01: the gate, the baseline, the packages a change touched, the standing on the scorecard |
| `cc11_probe*.go` | `CC-11.F4`, `CC-11.I5` and `CC-11.R5`: what only a run shows |
| `core_policy.go` | The policy file of a repository: the criteria it switches off and the names it bans |
| `core_*.go`, `main.go` | What the directives share: the scorecard, the commands |
| `internal/golang` | The reader of Go, below |
| `README.md` | The guide: the commands, the flags and what `ccl` prints |

| Files of `cmd/ccl/internal/golang` | Hold |
| --- | --- |
| `language.go` | What ccl asks of a language, answered for Go |
| `core_detectors.go` | Which check finds which criteria; a test fails while a criterion of the catalog has none |
| `cc11_names.go`, `cc11_shapes.go` | The criteria of CC-11 that are a matter of which call a test makes, by its name or by its shape |
| `cc11_f3_*.go` | `CC-11.F3`: where a call that sends goes |
| `cc11_i3_*.go`, `cc11_i4_temp.go`, `cc11_s1_can_fail.go`, `cc11_s2_skips.go`, `cc11_s4_recovers.go`, `cc11_t1_untested.go` | One criterion each |
| `cc11_a1_arrange.go`, `../aaa` | `CC-11.A1` and its judge |
| `core_scan.go`, `core_header.go`, `core_modules.go` | Which files the reading takes: the top of each file, the modules and their `ignore` directives, and what it could not read |
| `core_scope.go`, `core_analyze.go` | What a test file and each of its functions declare, import and are handed; every detector applied, package by package |
| `../syntax` | What the reader and the judge both read off a Go file, written once: sets of names, the names imports go by, where a name stands for a local, what the go tool takes for a test |

## How the score is computed

- A **criterion** scores the share of the files it applies to that hold no finding of it, out of 100. Test
  files for most; files of code for `CC-11.T1`.
- A **group**, such as a letter of F.I.R.S.T., scores the mean of its criteria weighted from 1 to 3. The
  weights are in `cmd/ccl/catalog.go`.
- A **directive** scores the plain mean of its groups, so no letter can hide behind another.
- Advisory criteria count in the score. They do not gate.
- A criterion a policy switches off reads `off` and counts in no mean.
- `CC-11` is scored once for each language the code is read in, out of the files of that language. A
  criterion the language does not read reads `n/a`, with why, and counts in no mean.
- The probe scores the share of tests, not of files.

`make cleancode-score` also lists the packages that hold the most findings, which is where cleaning up pays
most.

## Switching a directive on

1. Give each criterion a check in the reader of each language that can see it. In Go, a call a test should not
   make is a row in `bannedNames` (`cmd/ccl/internal/golang/cc11_names.go`). Anything that needs the shape of
   the code is a function in a file named for its criterion, beside the other
   `cmd/ccl/internal/golang/cc11_*.go`, and a row in the table of detectors
   (`cmd/ccl/internal/golang/core_detectors.go`); a new directive gets files of its own, `ccNN_*.go`. A
   criterion a linter already covers goes into `make lint` with `--new-from-merge-base`.
2. Add the criterion to `cmd/ccl/catalog.go` as `advisory`, to this document and to `cmd/ccl/README.md`. One
   test fails until it is documented here, another until the guide lists it, a third until a `ccNN_*.go`
   file says that it holds it, and a fourth until a detector finds it. `make cleancode-score` now shows how
   much of it there is.
3. When the number is understood, change it to `ratchet`. Where the repository keeps a baseline,
   `make cleancode-baseline CLEANCODE_FLAGS=-accept` then records the debt the directive starts with, to be
   committed with the change: from then on it only goes down.

## Switching a language on

1. Give the language a reader of its own, a package under `cmd/ccl/internal/` that implements `lint.Language`
   (`cmd/ccl/internal/lint`) and reads under the paths it is given alone. It detects what it can see of
   `CC-11` in files named for their criteria, `cc11_*.go`, says how a finding is fixed in its words, and
   says why it does not read each criterion it leaves out: the scorecard shows that beside `n/a`. Add it to
   `languages()` in `cmd/ccl/core_languages.go` and give it a section in `cmd/ccl/README.md`. The tests that
   hold a directive to its documents and detectors hold the language to them too.
2. Turn it on in the policy of the repository, `language <name> [<path> ...]`, and read what it finds with
   `make cleancode-score CLEANCODE_FLAGS=-findings`.
3. Where the repository keeps a baseline, record that as the debt the language starts with,
   `make cleancode-baseline CLEANCODE_FLAGS=-accept`, and commit the policy and the baseline together.

## The other directives

Each criterion below names its check. Linter names are those of the golangci-lint version pinned in the
`Makefile`; "review" marks what no tool decides.

### CC-02: Meaningful names

| Criterion | Asks | Check |
| --- | --- | --- |
| CC-02.1 | A name says what the thing is for; short names only in short scopes (N1, N5) | `varnamelen` |
| CC-02.2 | No encodings and no stutter; initialisms spelt the Go way (N3, N6) | `revive`: `var-naming`, `exported`; `staticcheck`: `ST1003` |
| CC-02.3 | A name means one thing: no shadowed builtin, import or outer variable (N4) | `predeclared`; `revive`: `import-shadowing`; `govet`: `shadow` |
| CC-02.4 | One word per concept: receivers and errors are named alike everywhere | `revive`: `receiver-naming`, `confusing-naming`; `errname` |
| CC-02.5 | A name owns up to its side effects (N7) | review |

### CC-03: Small functions that do one thing

| Criterion | Asks | Check |
| --- | --- | --- |
| CC-03.1 | Cognitive complexity under 10 (G30) | `gocognit` |
| CC-03.2 | A function fits on a screen | `funlen`, or `revive`: `function-length` |
| CC-03.3 | No more than two levels of nesting | `nestif`; `revive`: `max-control-nesting` |
| CC-03.4 | One level of abstraction per function; callers above callees (G34) | `funcorder`; review |
| CC-03.5 | No function is hard to maintain | `maintidx` |

### CC-04: Few arguments, no flags, no side effects

| Criterion | Asks | Check |
| --- | --- | --- |
| CC-04.1 | At most three parameters (F1) | `revive`: `argument-limit` |
| CC-04.2 | No boolean that selects a behaviour (F3) | `revive`: `flag-parameter` |
| CC-04.3 | Results are returned, not written into arguments (F2) | `revive`: `modifies-parameter`, `function-result-limit` |
| CC-04.4 | No parameter goes unused | `unparam`; `revive`: `unused-parameter` |
| CC-04.5 | A function answers a question or changes something, not both | review |

### CC-05: Don't repeat yourself; name your values

| Criterion | Asks | Check |
| --- | --- | --- |
| CC-05.1 | No block of code is written twice (G5) | `dupl` |
| CC-05.2 | No string literal is repeated | `goconst` |
| CC-05.3 | No magic number (G25); `AGENTS.md`: "do not hard code variables" | `mnd`; `revive`: `add-constant` |
| CC-05.4 | The standard library's constant is used where it has one | `usestdlibvars` |

### CC-06: Formatting

| Criterion | Asks | Check |
| --- | --- | --- |
| CC-06.1 | gofmt decides | `make fmt`: **on** as a formatter; `gofmt -l .` prints nothing |
| CC-06.2 | Imports are grouped and sorted | The golangci-lint formatter `goimports` |
| CC-06.3 | Lines fit the page | `lll` |
| CC-06.4 | Blank lines separate thoughts, and only thoughts | `whitespace`, `nlreturn`, `wsl_v5` |
| CC-06.5 | A file reads from the top down: declarations in a fixed order | `decorder`, `funcorder` |

### CC-07: Comments and dead code

| Criterion | Asks | Check |
| --- | --- | --- |
| CC-07.1 | No commented-out code (C5) | `gocritic`: `commentedOutCode`; a candidate for `ccl` |
| CC-07.2 | No dead code: nothing unused, unreachable, or assigned and never read (F4, G9) | `unused`, `ineffassign`: **on** in `make lint`; `unparam`, `wastedassign`; `govet`: `unreachable` |
| CC-07.3 | A TODO names an issue, or is not there (C1, C2) | `godox` |
| CC-07.4 | What is exported is documented, starting with its name | `revive`: `exported`; `godoclint`; review |
| CC-07.5 | A comment says why, not what; none is redundant or misspelt (C3, C4) | `misspell`, `dupword`; review |
| CC-07.6 | A `//nolint` names the linter and the reason | `nolintlint` |

A first target for CC-07.1 is `pkg/devicetypes/gitloader_test.go`, which carries thirteen commented-out
tests, about 250 lines.

### CC-08: Error handling

| Criterion | Asks | Check |
| --- | --- | --- |
| CC-08.1 | No error is dropped | `errcheck`: **on** in `make lint` |
| CC-08.2 | An error says what was being done: it is wrapped with `%w` on the way up | `wrapcheck`, `errorlint` |
| CC-08.3 | Errors are compared with `errors.Is` and `errors.As` | `errorlint` |
| CC-08.4 | Never nothing and no error; never an error checked and then lost | `nilnil`, `nilerr`, `nilnesserr` |
| CC-08.5 | Only `main` exits; a library returns | `revive`: `deep-exit` |

### CC-09: Objects, data structures and the Law of Demeter

| Criterion | Asks | Check |
| --- | --- | --- |
| CC-09.1 | No train wrecks: talk to friends, not to their friends (G36) | A candidate for `ccl`: selector chains through calls |
| CC-09.2 | Interfaces are small and belong to the code that uses them | `interfacebloat`, `iface` |
| CC-09.3 | Accept interfaces, return concrete types | `ireturn` |
| CC-09.4 | The methods of a type agree on value or pointer receivers | `recvcheck` |
| CC-09.5 | A struct is a record or an object, not half of each | review |

### CC-10: Boundaries and the direction of dependencies

| Criterion | Asks | Check |
| --- | --- | --- |
| CC-10.1 | Third-party modules are a short, reviewed list | `make deps-guard`: **on** |
| CC-10.2 | `cmd/` imports no provider; providers plug in through `internal/provider` (`AGENTS.md`, Critical) | `depguard` |
| CC-10.3 | A third-party API is wrapped in one package | `depguard`, per package |
| CC-10.4 | A boundary has tests that pin down what the code relies on | The tests in `internal/provider/conformance` |

### CC-12: Single responsibility and cohesion

| Criterion | Asks | Check |
| --- | --- | --- |
| CC-12.1 | Files stay small: under 300 lines, tests under 800 | `make sizecheck`: **on**, with its own ratchet in `tools/size-exceptions.txt` |
| CC-12.2 | A package exports few types; an interface has few methods | `revive`: `max-public-structs`; `interfacebloat` |
| CC-12.3 | A package is named for what it provides, not `utils`, `common` or `helpers` | A candidate for `ccl` |
| CC-12.4 | A type has one reason to change | review |

### CC-13: Systems: construction apart from use

| Criterion | Asks | Check |
| --- | --- | --- |
| CC-13.1 | No mutable package-level state | `gochecknoglobals` |
| CC-13.2 | No work in `init()` | `gochecknoinits` |
| CC-13.3 | No package reassigns the variables of another | `reassign` |
| CC-13.4 | Dependencies are passed in; `main` and `cmd/` wire them together | review |

This is the production side of `CC-11.I3`: a test can only leave package state behind where the code keeps
package state.

### CC-14: Concurrency

| Criterion | Asks | Check |
| --- | --- | --- |
| CC-14.1 | No data race | `go test -race`, or `make cleancode-probe PROBE_TEST_FLAGS="-shuffle=on -count=2 -race"` |
| CC-14.2 | A context is passed down, never stored | `containedctx`, `contextcheck`, `noctx`, `fatcontext` |
| CC-14.3 | No lock is copied; no loop variable escapes | `govet`: `copylocks`; `copyloopvar` |
| CC-14.4 | Every goroutine has an owner and an end | review |
