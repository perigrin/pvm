# Round 4 — fresh reader 2 (prefix F)

**Recommendation: accept.** Revision assessed: `0664278b` (revision 4).

The D2 repair settles the row and says nothing false. I hold no blocking finding and promote none. My eight residual rows stand, and the repair adds one small one (F13).

Blocking: 0. Residual: 9 (F5–F12 standing, F13 new).

## The D2 repair

**Settled.** The diff from `8de75f68` touches three places in the design and nothing else under `docs/plans/`.

| Change | Check at `0664278b` |
|---|---|
| G5: "(G3 gates the parse; the rest report)" | True of G3 as written: it gates "the per-edit parse" and says `lower` and `infer` are "timed and reported, not gated". The false "G3 is their gate" is gone. |
| M6: the editor path moves "including the incremental analysis path (`analyzeEdit`, the tree diff, re-lowering by damaged sub) on the chart's tree" | The three things named exist and take `*parse.Node` today: `analyzeEdit` and `damageFromTreeDiff` (`internal/psc/incremental_analyze.go:30`, `:109`), `lower.Relower` (`internal/lower/relower.go:22`). The work now has an owner. |

Whether the edit-to-analysis interval gets a figure is still open, as its raiser left it. I agree it is residual: G3's "(my call)" says plainly that `lower` and `infer` are not gated, so nothing is misstated, and M6's own decision can set the figure.

## What the repair introduces

### F13 — RESIDUAL (new, from the repair; small) — §5, M6's row

M6's "Moves" column still reads G6 alone. With the incremental analysis path in M6, M6 is also where G5's benchmarks first run on the chart for the editor path, and where G3 is first measured on the path users run. List G3 and G5 there, so M6's decision is judged against them.

It also sharpens D6, which is the direction participant's row and stays theirs: M5 retires the RD differentials, and the port of `analyzeEdit` now lands after them, in M6, with no RD-built analysis left to compare against unless §4.1's `lower.File` differential is said to survive M5.

## My residual rows

F5–F12 stand as written in `r2-fresh2.md` and `r3-fresh2.md`; revision 4 does not touch their text. F5 (which lexer, and how a declaration reaches a lexer that runs before the parse) is still the one I ask to be closed with a sentence in §9 before refinement.

## Other participants' rows

Read the round-3 reports' headings and the direction report's D2. No promotion: none shows the direction wrong or a statement false.

## Method and what I did not check

- Read the round-4 repair as a word diff (`git diff 8de75f68 0664278b -- docs/plans/`) and checked the three symbols M6 names with `git grep` at `0664278b`.
- **Not checked:** no test or timing was run this round. I read only the headings of `r3-fresh3.md`, `r3-codebase.md` and `r3-architecture.md`, not their evidence.
