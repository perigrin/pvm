# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Build/Test Commands

All test files MUST pass 100% before a branch is pushed, even tests that
appear unrelated to the current work.

**When each gate runs** (perigrin, 2026-12-21):
- **Every commit:** `go test` passes for every package the commit changes.
  `make test` is not required for an intermediate commit.
- **Before every push:** `make test` passes on the exact tree being pushed.
  A pull request merges only from a head that passed it.
- **Unfinished work** (perigrin, 2026-12-25) is the exception: a branch named
  `wip/<branch>` is pushed at every commit, without `make test`, so that a lost
  machine loses nothing. A `wip/` branch is never merged and never has a pull
  request; the finished branch is pushed under its own name after `make test`.
- **The chart ratchet** (`make chart-ratchet`) runs on the pushed head only
  when the branch's diff against `pu` touches `internal/chart/` or
  `internal/lexer/`. Otherwise it is not run.
- **Merging `pu` into a branch:** when the merge brings in only
  documentation-only files (defined below), the branch's last passing
  `make test` and ratchet stand and are not re-run. A merge that brings in
  anything else is gated again before the push.

A commit that changes only documentation — files under `docs/`, or the
top-level `README.md`, `CONTRIBUTING.md` and `CLAUDE.md` — does not need
`make test`; the pre-commit hooks still run. Markdown anywhere else is test
data (the conformance corpus's `README.md` and `mdtest/*.md`, the embedded
help templates under `internal/data/`) and needs the tests.

### Basic Commands
- Build all: `make`
- Build individual components:
  - PVM: `make pvm`
  - PVX: `make pvx`
  - PM: `make pm`
  - PSC: `make psc`
- Test all: `make test`
- Clean: `make clean`

### Understanding Test Results

**Always use `make test` for comprehensive test status.**

Individual package testing:
- `go test ./internal/chart/...` - Parser functionality
- `go test ./internal/psc` - PSC command functionality
- `go test ./test/e2e` - End-to-end integration tests

### Cross-Platform Build
- Cross-compile all platforms: `make cross-compile`

Supported platforms:
- Linux (AMD64, ARM64)
- macOS (AMD64, ARM64)

### Pure-Go Build

Perl is parsed by internal/chart, a pure-Go chart parser over perl's own grammar.
No CGO, no C compiler, no tree-sitter, no Node.js required. Cross-compilation works
with standard `GOOS`/`GOARCH` environment variables.

## Compatibility With Caravan

pvm is as compatible with [Caravan](https://github.com/miyagawa/caravan) as it can
be (perigrin, 2026-12-29). A project can be used with either, in turn, with no
file changed.

- `cpanfile`, `cpanfile.snapshot`, `cpanfile.snapshot.sha256` and `.perl-version`
  are read and written as Caravan does. It is the judge for these files: run
  `PVM_CARAVAN=/path/to/caravan go test ./internal/pm -run Caravan` when a change
  touches them.
- Where pvm has a feature that Caravan has, prefer its names for commands and
  options.
- `~/.caravan` and `.caravan/` are its own business. Do not read or write them.
- Where the two differ, ask Carton before deciding which is wrong.

## Problem-Solving Philosophy
- **NEVER create workarounds** - If you find yourself needing a workaround, STOP
- Think deeply about the root cause of the problem
- If you can't find a proper solution, ask perigrin for advice
- Workarounds create technical debt and mask the real issues that should be fixed

## Code Style Guidelines

## Test Data Format Preference
- **When encountering JSON-based test files, consider migrating them to Markdown format**
- Markdown test files are more readable, easier to maintain, and support better documentation

## Repository Configuration Protection

**Critical**: The PVM update system must point to the correct GitHub repository (`perigrin/pvm`), not `perigrin/pvm-dev`.

### Files Protected
- `internal/config/types.go` - Default update repository and binary mirrors
- `internal/version/types.go` - Version check defaults
- `internal/pvm/config.go` - PVM config defaults

**If repository configuration tests fail, DO NOT bypass them - fix the underlying configuration issue.**

## Pre-commit Hook Compliance

**CRITICAL**: Never bypass pre-commit hooks using `--no-verify` or `SKIP=` environment variables.

### Why Pre-commit Hooks Are Non-Negotiable

1. **Technical Debt Prevention**: Hooks catch issues early before they accumulate
2. **Code Quality Maintenance**: Enforces consistent formatting, linting, and style
3. **Regression Prevention**: Catches breaking changes and test failures immediately
4. **Team Standards**: Ensures all contributors follow the same quality standards

### When Hooks Fail on Unrelated Files

**DO**: Fix the underlying issues in those files (formatting, linting, etc.)
**DON'T**: Skip the hooks to avoid dealing with unrelated technical debt

## PVM Project Patterns

### Test Failure Protocol
- ALWAYS run `make test` before pushing, except for documentation-only
  changes; intermediate commits run `go test` on the packages they change
  (see Build/Test Commands)
- NO compromises on 100% test pass rate - this is non-negotiable

### Build Dependencies Management
- Use the Makefile for ALL builds - do not create workarounds
- Cross-platform builds require consistent dependency resolution

### Performance Philosophy
- Measure before optimizing - use concrete benchmarks
- Avoid premature optimization in favor of correct implementation
- Correctness > Performance always
