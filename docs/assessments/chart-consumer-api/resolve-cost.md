# Why resolve and the chart's allocations grew

Issue `471a4806` of milestone `chart-consumer-api-a`, 2026-12-26. Two of the ratchet's reported keys rose while nothing
failed, since neither is a limit:

| key | baseline | at #874 | the baseline's date |
|---|---|---|---|
| `alloc-per-token-chart` | 6.753 | 9.577 | 2026-12-23, after #827 |
| `speed-stage-resolve-aggregate-longlived` | 0.1779 | 0.9429 | November, before #827 |

**Cause.** Nearly all of it is one loop. For every word it looks up, resolve (`resolver.imported` in
`internal/chart/forest/resolve.go`) walked all the scope's imports and built each one's qualified name to compare it.
The cost is the words looked up times the imports in scope, and four merges raised one or the other.

## How it was measured

A probe outside the repository ran each merge's own code over fixed files, on one core, and counted the heap allocations
of each stage. The counts do not depend on the machine's load. The times do, and the machine was busy, so they are the
least of several passes. Three sets of files: 123 of T1, every eighth; all of T1 that the chart reads, 1,500; and perl
5.42.0's `t/`, 613. The steps between merges were halved until each had its commit.

The oldest commit measured is `3bdc18ff6`, of 15 December. The probe does not build on November's code, so the rise from
the 0.1779 baseline to that commit, if there was one, is not known.

## The steps

Allocations per lexer token in resolve:

| merge | files | before | after | cause |
|---|---|---|---|---|
| #827 (`e65275af2`) | 123 of T1 | 0.62 | 3.49 | The loader records every sub a loaded module defines. Those files' imports went from 3,157 to 21,617. |
| #866 (commit `ef16c3c88`) | 123 of T1 | 3.45 | 6.67 | A named operator is looked up too, for a sub that takes its place (`resolver.override`). |
| #868 (`633e0220b`) | 613 of `t/` | 7.60 | 9.23 | The loader reads more of what modules import. Those files' imports went from 111,000 to 127,147. T1 did not change. |
| #874 (`680c40bf8`) | 123 of T1 | 6.67 | 6.72 | The rule for `x` looks up words as well. |

For `alloc-per-token-chart` #866, #868 and #874 account for the rise: the ratchet gave 8.896, 9.436 and 9.577 after
them. For `speed-stage-resolve` #827 counts as well.

Other merges changed the allocations of lexing, and the 6.753 baseline already has most of them in it. Deciding every
branch point (#843) took the whole pipeline from 8.18 to 19.32 on the 123 files, and #856 brought it back to 10.64.
Recognizing (3.656) and building the forest (0.114) are the same at every merge.

## What of it is needed

The imports and the lookups are: each settles how a word reads. Building the names is not. A name's last part is the
same qualified or not, so an import that ends otherwise than the word cannot match. Commit `2bfe08e76` passes over those.
The old and the new loop, run side by side over T1 and `t/`, gave the same import at each of 403,895 calls.

| | #874 | with `2bfe08e76` |
|---|---|---|
| resolve, allocations per token, 123 files | 6.72 | 0.64 |
| resolve, ns per token, 123 files | 597 | 215 |
| whole pipeline, allocations per token, T1 and `t/` | 9.89 | 3.26 |

The change went to `pu` with the loader's module cache (#882), after which the ratchet gave 4.499. #887 brought that to
4.235.

`noteConstSub` and `noteSubName` in `internal/lexer/proto.go` copied every token's text to compare it. They now make a
string only for a name they keep. That brings the key to 3.603, and its baseline is lowered to that. The figure is the
ratchet's own count, taken alone: with the old `proto.go` the same count gives 4.236.

`speed-stage-resolve-aggregate-longlived` keeps its baseline of 0.1779.

## Open

- Resolve still takes longer than on 15 December (215 ns per token against 128), as the walk over the imports is still
  there. An index of the imports by name was measured and not kept, since the gain is small. Resolve went from 223.5 to
  196.5 ns per token on 401 files and its allocations from 0.670 to 0.652 per token. The whole pipeline took no less time,
  2,508 ns per token against 2,484. Resolve on the 12 files with over 400 imports went from
  301 to 216 ns per token, and on Chalk from 202 to 195.
- The ratchet's recognize stage went from 0.77 to 0.97, with the same allocations at every merge measured. Its cause is
  not known.
