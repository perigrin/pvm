# Round 3 — direction (prefix D)

**Recommendation: modify.** Revision assessed: `8de75f68` (revision 3).

Round 2's blocking rows are settled from this lens. One row is left, and it
is small: the repair to D3c wrote "G3 is their gate" over a benchmark set G3
mostly does not gate, and that sentence now makes D2's unowned work a goal
requirement without saying so. I promote D2 in that narrow form. One sentence
in G5 and a clause in M6's row close it, and then I recommend accept.

Blocking: 1 (D2, narrowed). Residual: 11 (D3 remainder, D5–D13, D14 new).

## Round 2's blocking rows

| Row | Settled? | Grounds |
|---|---|---|
| D3c | Yes, but see D2 below | G5 no longer says anything "passes"; the benchmarks "report and do not gate". The clause added after it is the new problem. |
| D4 | Yes | §3: every row holds at the end of M6, each judged where its row says. G1 is dated to the start of M6 against RD's last recorded figure and may not fall after; G4's 5× is against RD's time recorded when M5 retires `speed-ratio-*`. The rows can now all be evaluated after RD is gone. "The switch" is gone from G1. |
| K13 = A11 = F1 | Yes, on its face | The sentence now names the two files and their entry counts instead of a README count. Counts not re-counted here; K's and A's to confirm. |
| F2 | Yes | §2 says what the chart reads from `use` (features, package names) and what it does not; M1 says "resolves … to imports". Consistent with `forest/resolve.go`'s `Scope` comment ("the forest never loads a module"). |
| F3 | Yes | "5× is my call", with the 3× ceiling and the 2026-11-15 ruling cited rather than quoted. This also answers the part of my D3 that said the 5× figure was unmarked. |
| F4 | Yes, from this lens | §1 now says hand ports checked against perl's sources, and re-porting on a release. That is a weaker maintainability claim than revision 1 made and it is the true one; the direction survives it, since the claim is now "the port has a check RD lacks". Whether `ledger-gaps`, the bison referee and the `-DT` alignment are as described is F's to confirm. |

## Promoted

### D2 (narrowed) — BLOCKING (factual, small; introduced by the repair) — §3 G5, §5 M6

**Evidence.** G5 at `8de75f68`: "the `psc` latency benchmarks run on it (they
report and do not gate; G3 is their gate)". G3 gates "the per-edit parse"
only, and says "`lower` and `infer` are timed and reported, not gated".
`internal/psc/latency_bench_test.go` holds eight benchmarks. Two time a parse
(`BenchmarkLatencyParse`, `BenchmarkLatencyEdit`). The other six time
`lower.Lower` with `lower.NewPositions`, `infer.Analyze`, open, `analyze`,
`analyzeEdit`, and `damageFromTreeDiff` / `damageFromRepair`
(`BenchmarkLatencyLower`, `…Analyze`, `…Open`, `…AnalyzeFull`,
`…AnalyzeEdit`, `…Damage`). All take `*parse.Node`.

**Grounds.** Two things are wrong as written.

1. "G3 is their gate" is false for six of the eight: by G3's own words they
   have no gate.
2. "The benchmarks run on [the chart]" requires `analyzeEdit`,
   `damageFromTreeDiff`, `lower.Relower`, `lower.NewPositions` and
   `infer.Reanalyze` to exist on the chart's tree. So G5 now makes that port a
   condition of the goal, while §5 gives it to no milestone and M6's row says
   only "`psc`'s editor path moves to the chart". A goal row that requires
   work the route does not contain is the subject contradicting itself, not a
   sizing worry.

All four participants said in round 2 that D2 belongs in the decision
(`r2-codebase.md`, `r2-architecture.md`, `r2-fresh2.md`).

**Remedy.** In G5: "G3 gates the parse; the rest report." In M6's row (or a
milestone before it): "including the incremental analysis path
(`analyzeEdit`, tree diff, re-lowering by damaged sub) on the chart's tree".
Whether the edit-to-analysis interval gets a figure is perigrin's call and
can stay residual; what blocks is only that the sentence is wrong and the
work has no owner.

## Residual, standing

- **D3 a, b, d, e** — the shipped baseline is a full RD parse, not Repair
  (§2's typing row still reads as if Repair ships); G3's 50/100 ms is
  unmarked as the author's call and replaces spec §6.10.1's 10 ms p99 target
  without naming it; G3 names no machine or command; the pending
  `IncrementalRepair` flip is not said to be dropped.
- **D5** chalk is not a pinned corpus. **D6** M5 retires the RD comparisons
  before M6 moves the editor path; the D4 repair makes this sharper, because
  G1 is now judged "at the start of M6" against a figure that M5 has already
  stopped producing. **D8** no stall rule; two lowerings from M1 to M6.
  **D9** per-keystroke scope with nothing cached; G6's reach over the chart's
  own imports of `internal/parse`. **D10** G2 on one sequence.
- **D7 / D11** M1 bundles six deliverables (K14 and F6 agree). **D12** no row
  requires the `.tpm` parser to match `readDeclaration`'s facts before RD goes
  (F7 is the same gap from the other side). **D13** M1's loader reads
  declarations from forests that still hold many readings.

I do not promote these. None says something false; each can be carried by
the milestone decision it names, and D7/D11, D13, F5, F6 and A12 are best
answered together when M1 is refined, since they are all about M1's internal
order.

## New

### D14 — RESIDUAL — §3 G1: "RD's last recorded figure"

G1 now depends on a recorded figure, and G4 on a recorded time. Neither says
where the record lives. The ratchet's baseline file is the obvious place, and
M5's decision should say the keys are frozen there, not deleted, so M6 has
something to read. Refinement of M5.

## Other participants' rows

No promotions. F5 and A12 (how a declaration reaches a lexer that runs before
the parse) are the real open design question in M1; I agree they should be
closed before M1's refinement, and they do not change the direction: the
answer is an ordering inside M1 and M2, and RD keeps supplying scope until it
is found.

## Not checked

- The 122 and 48 entry counts, the `ledger-gaps` / bison / `-DT` claims, and
  every timing: not re-measured.
- `make test` not run; nothing changed outside this report.
