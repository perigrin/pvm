# Round 4 — direction (prefix D)

**Recommendation: accept.** Revision assessed: `0664278b` (revision 4).

I have no blocking findings. The direction is right: psc moves onto the
parser whose arbiter is perl, RD runs until the last milestone, and the six
goal rows can each be judged at a stated point.

Blocking: 0. Residual: 12 (D3 remainder, D5–D14, D15 new).

## The D2 repair

**Settled.** The diff from `8de75f68` is three lines.

- G5 now reads "G3 gates the parse; the rest report". That matches G3's own
  words and the eight benchmarks in `internal/psc/latency_bench_test.go`: two
  time a parse, six time lowering, analysis and damage.
- M6's row now owns "the incremental analysis path (`analyzeEdit`, the tree
  diff, re-lowering by damaged sub) on the chart's tree". The work G5
  requires has a milestone.

**It introduces nothing wrong.** One small thing follows from it, D15 below.

## On the question I was dispatched with

Whether M4 being optional and M6 retiring RD leave psc's editor path no
worse:

- **Parse.** What ships today is a full RD parse per keystroke
  (`parse.IncrementalRepair` is `false`), about 22 ms on `edit5k.pl` by the
  design's figure. A full chart parse is about 42 ms with an empty scope. That
  is slower, inside G3, and inside perigrin's ruling that parity is "a little
  too strict". M4 is rightly conditional on G3 failing.
- **Analysis.** M6 now carries the incremental path, so the editor does not
  fall back to full lowering and analysis by omission. The interval itself is
  reported and not gated, which the design marks as the author's call. It can
  regress without a row turning red; that is a known, stated choice now, and
  whether to put a figure on it is perigrin's (it stays in D2's residual
  remainder).

## Residual, standing

None promoted. Each is for the milestone decision or refinement named.

| Row | What | Where it goes |
|---|---|---|
| D2 remainder | Edit-to-analysis interval has no figure | perigrin, at M6's decision |
| D3 a, b, d, e | §2's typing row reads as if Repair ships; G3's 50/100 ms unmarked as the author's call and replaces spec §6.10.1's 10 ms p99 without naming it; G3 names no machine or command; the pending `IncrementalRepair` flip is not said to be dropped | M3/M4 decision; the spec amended when G3 is first gated |
| D5 | chalk is not a pinned corpus | M2 refinement |
| D6 | M5 retires the RD comparisons before M6 moves the editor path | M5 decision |
| D7 / D11 | M1 bundles six deliverables | M1 refinement, with K14, F5, F6, A12 |
| D8 | No stall rule; two lowerings from M1 to M6 | M1 decision |
| D9 | Per-keystroke scope with nothing cached; G6's reach over the chart's own imports of `internal/parse` | M1 measures; M6 decision |
| D10 | G2 judged on one typing sequence | M3 decision |
| D12 | No row requires the `.tpm` parser to match `readDeclaration`'s facts before RD goes | M1 exit |
| D13 | M1's loader reads declarations from forests that still hold many readings | M1 refinement |
| D14 | Where "RD's last recorded figure" and RD's recorded time live | M5 refinement |

## New

### D15 — RESIDUAL — §5 M6 "Moves" column

M6 now moves the editor path with its analysis, so it moves G5 (editor) and
is where G3 is finally judged on the real path, but its "Moves" column still
says G6 only. A column fix; M6's decision can make it.

## Not checked

- No timing was re-measured in any round; the 22 ms and 42 ms above are the
  design's figures.
- `make test` not run; nothing changed outside this report.
