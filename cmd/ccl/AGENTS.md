# AGENTS.md

`ccl` is the clean-code linter: a program of its own, kept in this repository as a Go module of its own (`go.mod` beside this file, with no requirements). It is not part of the command layer of `cani`, so `cmd/AGENTS.md` does not apply to it. Anyone can install it and lint a Go repository that has nothing to do with `cani`:

```bash
go install github.com/Cray-HPE/cani/cmd/ccl@latest
```

`./...` of the `cani` module leaves this one out. Build and test it here: `go -C cmd/ccl test ./...` from the root of the repository; `make ccl`, `make vet` and `make utest` do. A release is a tag `cmd/ccl/vX.Y.Z`.

## Critical (non-negotiable)

- import the standard library and the packages under `cmd/ccl` only: no other package of this repository and no third-party module, and no `require` in `go.mod`. `go install` then builds the linter from this directory alone; `TestTheLinterImportsOnlyTheStandardLibraryAndItself` fails otherwise
- nothing in it is particular to a project: what a repository has to tell it (where its baseline is, which branch a change is measured against, which criteria it switches off) arrives as a flag or in its policy file, and a hint it prints names a command of `ccl`, not a make target of this repository

## Do

- parse flags with the standard `flag` package, in `main.go`
- reach files, git and the standard streams through `workspace` (`core_workspace.go`); tests bind it to fakes and start no program
- keep the tool clean by its own criteria: `make cleancode-score CLEANCODE_FLAGS="-findings -under cmd/ccl"` lists nothing
- follow "Switching a directive on" in `docs/development/clean_code.md` to add a criterion; a test fails until the page documents it, another until `README.md` lists it, a third until a `ccNN_*.go` file says that it holds it, and a fourth until the reader of a language detects it (in Go, a detector in `internal/golang/core_detectors.go`)
- keep `README.md` true: it is the guide of someone who installs `ccl` for a repository of their own, so it names commands of `ccl` and no make target of this repository. A test fails until every flag has a row under its command
- write what the linter and the judge both read off a Go file once, in `internal/syntax`, never as a copy in each: two copies drift, and the two then disagree on what a test is

## Don't

- do not use `internal/cli` or export `NewCommand()`: those are the patterns of the command layer

## File Organization

- a file is named for the directive it holds (`cc01_*.go`, `cc11_*.go`; `core_*.go` is shared) and says which criteria it holds; `grep -rl CC-11.I3 cmd/ccl` finds the code of a criterion
- `catalog.go` lists every directive and criterion; `core_languages.go` reads the source through the reader of each language and gathers what they found; `internal/lint` is what ccl and a reader agree on: the criteria a reader finds, what it hands back, and what it is told
- `internal/golang` is the reader of Go: `core_detectors.go` there says which check finds which criteria; `internal/aaa` is the judge of `CC-11.A1`; `internal/syntax` is what the reader and the judge both read: sets of names, the names imports go by, where a name stands for a local, what the go tool takes for a test
- the gate, the baseline and the scorecard know findings, not languages: nothing outside a reader imports `go/ast`, and outside the tests only `core_languages.go`, which lists the readers, imports one. The probe still knows Go: it judges the output of `go test -json`, and `cc11_probe.go` asks the reader of Go for the module path. A test fails when any other file imports a reader
- `README.md` is the guide: the commands, the flags and what `ccl` prints
- a test file has the name of the file it tests
