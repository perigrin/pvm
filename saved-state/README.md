# Saved state of the internal/flow work, 2026-12-31

Not for `pu`: this branch only keeps what was on one machine and in no other branch. Never merge it.

The work is paused until Monday, 2027-01-04. `pu` was f6bde1f1f. The tickets are on `wip/issues`.

| Branch | Holds |
|---|---|
| `wip/fix/flow-defined-glob` 3cd86bd69 | `defined *{"name"}` may be false. To do: the tests against both perls, the comparison over the 87 files with `defined *`, a review |
| `wip/docs/flow-final-count` 60809b9b2 | the list of differences; section 20 is the last count, sections 12, 16, 17, 18.2 and 19 are to be brought in line |
| `wip/docs/flow-cpan-run` 649104b42 | the state of the CPAN run; begin with `cpan-run/NOTES.md` |

## Here

- `cpan-core/files.tsv.gz`: one line for each file that a run against perl judged, with its numbers and why it gave none. The
  lines of `cp8` parts are the CPAN run of commit 1ed8e65f5; with `part done` = yes they add up to the numbers in `NOTES.md`.
  The other parts are a core run of 1,032 files on each perl, not the whole of core. From this the README's tables of silent
  files can be made without running the finished parts again.
- `cpan-core/narrow.tsv`: each value that was outside its type in those runs.
- `cpan-core/`, `compare/`: the scripts of the CPAN and core runs, and of the comparisons with `internal/infer`. Paths are those
  of the old machine; `S`, `F` or `N` at the top of a script is the folder to change. Many were used once.
- `lists/`: the files compared (`all8` is the list of 8,183), and the CPAN files by part.
- `harness/`: test files laid over the tree with `go test -overlay`.
- `gates/`: the scripts for a branch's full tests, pull request and merge, and the rules given to the workers.

## Not here, and how to get it back

- The perls 5.42.0 and 5.44.0, the built distributions and their sources: build again, `cpan-run/build.sh` and `fetch.py`.
- The corpora under `/opt/corpora`: perl's sources and PerlOnJava, from their public repositories.
- psc builds: `go build -o DIR/psc ./cmd/psc`, with `-tags flow` for the one on `internal/flow`.
