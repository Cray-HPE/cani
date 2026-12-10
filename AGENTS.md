# AGENTS.md

## Critical (non-negotiable)

- the `cmd/` layer MUST NOT contain provider-specific logic; it orchestrates generic `devicetypes` operations only
- provider-specific logic (CSM, HPCM, Redfish, etc.) belongs in `pkg/provider/<name>/`
- providers hook into the command layer via interfaces defined in `internal/provider/`

## Do

- use the Standard Go Project Layout
- default to small components
- default to small diffs
- keep cognitive complexity < 10 per function
- file size < 300 lines (`_test.go` files < 800); `make sizecheck` enforces both, and files that already exceeded a budget are frozen at their recorded size in `tools/size-exceptions.txt`
- leave the code cleaner than you found it (CC-01) and write tests that are fast, independent, repeatable, self-validating and timely (CC-11); `docs/development/clean_code.md` lists each criterion and its fix
  - `make cleancode-score CLEANCODE_FLAGS=-findings`: what debt exists, file by file and line by line?
- write modular, maintainble code
- write functions that do one thing and one thing well
- write each unit test as arrange, act, assert: build what it needs, do one thing, then check what that did, so that its name and its body say what it proves; `make cleancode-score` counts it as CC-11.A1: a test that acts again after checking is a finding
- declare AI assistance with an `Assisted-by: <tool>` commit trailer

## Don't

- do not use third-party libraries
- do not hard code variables
- do not import provider packages from `cmd/`
- do not add a `Signed-off-by:` trailer; only a human can certify a contribution

## File Organization

- `cmd/ccl` is `ccl`, the clean-code linter that `make cleancode` runs: a Go module of its own (`cmd/ccl/go.mod`), which `./...` of this module leaves out, so run its tests with `go -C cmd/ccl test ./...` (`make utest` does). It is not part of the command layer: it imports nothing from the rest of this repository and uses the standard library alone, so that it lints any Go repository. Its rules are in `cmd/ccl/AGENTS.md`

## Commands

### Building

```bash
make bin              # build the binary
```
