---
stability: 1
covers: []
---

## Setup

Install Go 1.24+, git, and clone the repository. Run `go build -o git-zhi ./cmd/git-zhi/`
to verify the build.

## Branching

Create feature branches from `pu`. Merge back to `pu` via pull request.

## The chart's generated tables

A change to `internal/parse/declarations/CORE.tpm` or to the chart's grammar
(`internal/chart/grammar/perly.go`, or the `.tpm` grammar's rules in
`internal/chart/tpm/grammar.go`) needs `make chart-tables`, with what it writes
committed beside the change. It regenerates the text tables and the committed
derivation under `internal/chart/grammar/testdata/tables/`, and the files
start-up loads in their place: perly's tables and what `recognize.New` derives
from them, and the same two for the `.tpm` grammar. Without it
`TestEmbeddedTablesMatchBuild`, `TestEmbeddedDerivationMatchBuild` and
`TestEmbeddedTPMGrammarMatchBuild` fail in `make test`, `-short` included.
`internal/chart/README.md` ("The generated tables: `make chart-tables`")
describes the files.

## Fuzzing

`-fuzz` takes one target and runs until its budget is spent, so the fuzzers
are make targets of their own, not part of `make test`:

- `make fuzz-lexer` runs `FuzzLexer` (internal/lexer) to 1,000,000 execs.
- `make fuzz-parser` runs `FuzzParser` (internal/parse) to 1,000,000 execs.
- `make fuzz-incremental` runs `FuzzIncremental` and then
  `FuzzIncrementalSequence` (internal/parse) to 10,000,000 execs each. They
  check spec §7.7's property: an incremental re-parse after one edit, or after
  each edit of a burst, equals a fresh Session parse of the edited bytes.
  `FuzzIncremental` also checks the plain form, `ReparseIncremental` against
  `Parse`.
- `make fuzz-chart-recognize` runs `FuzzRecognize` (internal/chart/recognize)
  to 1,000,000 execs, or `FUZZTIME` (`make fuzz-chart-recognize
  FUZZTIME=10000x`). It checks that the chart's recognizer never panics and
  accepts the same inputs with and without its transition cache and lookahead.

`make test` replays every committed seed under each package's
`testdata/fuzz/`, the eight §7.7.3 edits among them, but never runs a
campaign. A find is a seed to commit with its fix.

## Review

All changes require a pull request. Tests must pass. No `--no-verify`.

## Deploy

Build the binaries with `go build` and place them on `$PATH`.
