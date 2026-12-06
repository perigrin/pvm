# Round 1 — direction (prefix D)

**Recommendation: modify.** Revision assessed: `3395df69`
(`docs/plans/2026-12-06-chart-replaces-rd-design.md`, revision 1).

The move is right and the order is mostly right: RD keeps running until the
end, accuracy is the stated purchase, and one goal with "no row gets worse" is
a workable guard across six milestones. One finding blocks: the decision
retires RD's parser without saying what parses `.tpm`, and `.tpm` is not
perly.y's language. The rest are residual, but three of them (D2, D3, D4) are
holes in the goal rows themselves and should be closed in the decision text
rather than left to refinement.

Blocking: 1 (D1). Residual: 9 (D2–D10).

## The three axes

### 1. Codebase

- **`.tpm` is read by RD in a typed mode, not by a separable reader.**
  `internal/parse/parse.go` `parseSource(src, res, typed)` / `newParser(...,
  typed)`; `p.typed` branches in `decl.go` (`multi`, `parseTypedSignature`,
  typed `our`, `:unary`/`:listop` checks) and `arity.go`. `CORE.tpm` is 1,139
  lines of `multi sub each (Hash \%h) Str|Undef;` and
  `sub + :infix(ADD) …`; 40 entries under `internal/parse/declarations/`. None
  of that derives from perly.y. See D1.
- **What ships on the editor path today is a full RD parse per keystroke.**
  `internal/parse/incremental.go`: `var IncrementalRepair = false`; no
  production assignment anywhere (`grep -rn 'IncrementalRepair = '` finds only
  that line and tests). `internal/psc/owner.go` makes a `ModuleCache` only
  when the flag is set. So §2's "Repair p50 9.3 ms" row is a flag-off path;
  the shipped baseline is the ~22 ms full parse. See D3.
- **psc's incremental analysis is built on `parse.Node`.**
  `internal/psc/incremental_analyze.go` `analyzeEdit` → `damageFromTreeDiff` /
  `damageFromRepair` → `lower.Relower` → `infer.Reanalyze`; psc uses
  `parse.TreeDiff` (9), `TreeDiffShifted` (6), `Damage`, `Edit`, `Session`,
  `ModuleCache` (13). With the flag off, `damageFromTreeDiff` is the path that
  ships. No milestone names its port. See D2.
- **Production importers of `internal/parse`** (non-test files): lower 13,
  psc 8, infer 6, conformance 5, chart/cmd/ratchet 4, chart/forest 2,
  chart/grammar 2. The chart itself depends on RD: `forest.Scope` is
  `parse.Imports` over `parse.ParseWithLoader` (`forest/resolve.go`), plus
  `parse.CoreShapes`, `InterpolatesCode`, `IsReadlineTerm`, `PerlLines`,
  `LevelsAccountedFor`. The design's "real scope" is today produced by RD.
- **The "psc latency suite" does not pass or fail.**
  `internal/psc/latency_bench_test.go` is benchmarks that report `ms/p50` and
  `ms/p99`; its tests check the fixture. `TestLatencyEditBudget` and
  `TestLatencyEditAnalysisBudget`, which spec §6.10.1 says hold the gates, do
  not exist (`git grep EditBudget 3395df69 -- '*.go'` is empty).
- **chalk is not a pinned corpus.** `/opt/corpora` holds `PerlOnJava` and
  `perl5`; the ratchet has no chalk input.

### 2. Architecture

- Rulings: the route follows every entry of "2026-12-06: the chart replaces
  recursive descent". The G3 figures (p50 ≤ 50 ms, p99 ≤ 100 ms) and the 5×
  alarm are not in perigrin's words and are not marked "(my call)"; perigrin's
  ruling is only that parity is "a little too strict". See D3.
- `docs/specs/perl-parser/06-incremental-lsp.md` §6.10.1 sets the target "a
  keystroke in a 5,000-line Perl file yields a PSC-consumable tree in under
  10 ms at p99", and §6.11 step 7 is the pending `IncrementalRepair` flip. The
  design lists neither under **Follows** and does not say it supersedes the
  target or abandons the flip. See D3.
- §4.3's reason for deferring interleaved lexing (governing-design rule 2) I
  did not re-derive; left to the architecture participant.

### 3. Direction

- **Right problem, right move.** RD refuses a file perl accepts and has 4
  WRONG sites; the chart has 0 and its upkeep is regeneration. Moving psc onto
  it, with RD alive until the last step, is the conservative order.
- **One goal across six milestones is sound**, with a defect: the rows are not
  evaluable "all at once" as §3 says (D4), and "nothing that matters gets
  worse" is not secured for the editor's analysis path (D2).
- **M4 optional is defensible on the parse alone**: the shipped baseline is a
  ~22 ms full parse, so a ~42 ms chart parse is 2× what users have now, inside
  G3 and inside perigrin's trade. It is not defensible for the whole
  keystroke until D2 is answered.
- **M6 does two things** — moves the editor path and deletes RD — after M5
  has retired the comparisons against RD. See D6.

## Findings

### D1 — BLOCKING — §1, §3 G6, §5 M1/M6, §9: nothing parses `.tpm` once RD is gone

**Evidence.** `.tpm` files are parsed by RD's own parser with `typed` set
(`parse.go` `parseSource`, `newParser`; `p.typed` in `decl.go`, `arity.go`,
`parsestate.go`). The dialect has `multi sub`, typed parameters and return
types (`(Hash \%h) Str|Undef`), subs named by operator spelling
(`sub + :infix(ADD) …`), typed `our`. perly.y has none of these.

**Grounds.** The design treats "the `.tpm` reader" as a component that "leaves
`internal/parse`" in M1 and leaves only its destination to the builder (§9).
In the code there is no such component: the reader is RD's parser. G6 ("no
production code imports RD's parser"; "`.tpm` declarations live outside
`internal/parse`") and M6 ("RD's parser is deleted") therefore require one of:

1. the chart's grammar grows a `.tpm` dialect that perly.y does not have and
   perl cannot arbitrate — against §1's "the chart's correctness comes from
   perly.y and toke.c's rules";
2. a hand-written `.tpm` parser survives (RD cut down, or new) — against the
   maintainability reason for the move, and against G6 unless G6 is reworded;
3. `.tpm` changes to something plain Perl parses.

Each is a direction choice, not a builder's choice: it decides whether
"retire RD" is true, and whether §4.2's rule that declarations are the single
source of name facts rests on a parser the decision keeps. The ruling "if we
are parsing a .tpm file we should be able to have all of its facts as
declared (including types!)" makes the reader load-bearing for M2, so it
cannot be deferred to M6 either.

**Remedy.** Add a §4 approach table for the `.tpm` reader with one option
chosen (perigrin's ruling if it is 1 or 3), state which milestone builds it,
and reword G6 to match. If option 2, say plainly that a hand-written parser
for the declaration dialect remains and how big it is.

### D2 — RESIDUAL (close in the decision) — §3 G3/G5, §5 M4/M6: the editor's incremental analysis has no milestone and no gate

**Evidence.** `analyzeEdit`, `damageFromTreeDiff`, `lower.Relower`,
`lower.NewPositions`, `infer.Reanalyze` all take `*parse.Node`. Spec §6.10.5
records why they exist: lowering 35 ms and `Analyze` 21 ms p50 on `edit5k.pl`,
cut to 2.5 ms by damage (`BenchmarkLatencyDamage`; figures quoted from the
spec, not re-measured). G3 gates the parse only: "`lower` and `infer` are
timed and reported, not gated (my call)".

**Grounds.** Under B, `lower` is rewritten against the chart's tree, so tree
diff, re-lowering by damaged sub and positions must be rebuilt on that tree.
If they are not, every keystroke pays ~42 ms parse + ~56 ms full lower and
analyse, and G1–G6 are all green. That is "something that matters gets
worse" with no row to catch it. M4 being optional is judged on the parse
alone.

**Remedy.** Name the port of `analyzeEdit`'s path in M6 (or its own milestone
before M6), and gate the edit-to-analysis interval on `edit5k.pl` at a stated
figure, or say in perigrin's words that it may regress.

### D3 — RESIDUAL (close in the decision) — §2, §3 G3/G5: the baseline and the budget are misdescribed

**Evidence.** `IncrementalRepair` is `false` and never set in production; spec
§6.11 step 7 has the flip pending on 10M fuzz execs. Spec §6.10.1's target is
10 ms p99. The latency suite reports and does not gate; the two gate tests
the spec names do not exist.

**Grounds.** (a) §2's typing row compares the chart with a path psc does not
run; the shipped comparison is full parse against full parse, which helps the
design's case and should be stated. (b) G3 replaces an in-force 10 ms p99
target with 100 ms without naming it; the figures are the author's and are
unmarked. (c) "the `psc` latency suite pass on the chart" (G5) has nothing to
pass. (d) G3 is absolute milliseconds with no machine, run count or command,
so it is not checkable; the design itself calls its timings single quiet
runs. (e) The decision does not say whether the pending `IncrementalRepair`
flip is abandoned.

**Remedy.** Add the shipped baseline to §2; mark 50/100 ms "(my call)" and
state that it supersedes spec §6.10.1's target, with the spec amended in the
same change; define G3 as a named test with machine-independent form (for
example a ratio to a calibration run, or a named host) and drop "latency
suite pass" from G5 or build the gate; say the RD flip is dropped.

### D4 — RESIDUAL (close in the decision) — §3: the rows cannot "hold at once"

**Evidence.** G4's alarm is "5× RD" and its key `speed-ratio-*` is retired in
M5; G1 is "at the switch, chart ≥ RD's"; G6 and M6 delete RD.

**Grounds.** After M6 there is no RD to form G4's ratio or G1's comparison.
"The switch" is also undefined: M1 has a batch switch, M6 the editor's.

**Remedy.** Date each row: G1 "at M6's start, and `oracle-exact-chart` may not
fall after"; G4 against a recorded RD time frozen at M5, or against the
chart's own previous figure.

### D5 — RESIDUAL — §3 G1: chalk acceptance is not checkable from the repository

chalk at `b425f55` is a scratch clone, not under `/opt/corpora` and not a
ratchet input. Pin it as a corpus with a key, or the criterion is a manual
step. Refinement.

### D6 — RESIDUAL — §5: M5 before M6 removes the reference while the editor path still has to move

M5 retires "the RD differentials"; M6 then moves the editor path. §4.1 says
B's differential is `lower.File` and analysis compared "while both parsers
exist". The editor move is the riskiest consumer change and would land after
the comparisons are gone, in a milestone titled "Retire RD". Suggested order:
editor path moves (with D2's port) → new reference → delete RD, the deletion
alone in the last milestone. Or state that the `lower.File` differential
survives M5.

### D7 — RESIDUAL — §5 M1: four deliverables in one milestone, and its exit depends on M2

M1 carries the `lower` rewrite, psc's parser switch with chart refusal codes,
the `.tpm` reader and module loading leaving `internal/parse`, and generation
from `CORE.tpm` with the sync test. The last is independent of the bridge,
fully ruled, and needs no RD consumer change: it can go first as its own
milestone and de-risk M1. M1 "starts with files that have one reading", but
the share of corpus files with one reading is not given, so M1's G5 (batch)
exit is undefined until M2. State M1's exit on a measured subset.

### D8 — RESIDUAL — §5, §7: no rule for a stalled milestone, and two lowerings for five milestones

RD serves the editor until M6, so `lower` must read both trees from M1 to M6
(13 files, 351 `parse.Node` references on the RD side). The design does not
say so, nor what happens if M2 or M3 stalls: the repository would keep two
parsers and two lowerings, the opposite of the maintainability bought. The
precedent is in the tree: `IncrementalRepair` has sat `false` behind its flag
since it was built. Add a stall rule (what is reverted, who decides) and
state the dual-lowering period as a cost.

### D9 — RESIDUAL — §3 G3/G6, §4.2: "real scope" per keystroke, and G6's reach

"Nothing is cached by default" for module declarations, while psc already has
`parse.ModuleCache` for exactly this and G3 is measured "with real scope". On
the editor path that is every imported module re-parsed per keystroke by a
parser 1.8× slower. Say the default applies to batch, and that M1 measures
the editor case. Separately, G6 should name the chart's own production
imports of `internal/parse` (`forest`, `grammar`, `cmd/ratchet`), since the
chart is production code once psc runs on it.

### D10 — RESIDUAL — §3 G2: one typing sequence on one generated file

G2 is checkable but thin: `edit5k.pl` is generated, and RD's recovery tests
(`internal/parse/recovery_test.go`) cover more shapes. M3's own decision
should widen the population; note it here so G2 is not read as sufficient.

## Not checked

- The §2 timings, `readings-total` (the chart README at this revision reads
  633,019 where the design says 232,577), the 1.18 terminals-per-token figure
  and the 60/35/4.5% split: not re-measured; other lenses.
- Whether the sync test (§6) is buildable, and §4.2's sufficiency: not my lens.
- `make test` was not run; nothing was changed.
