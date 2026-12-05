# crochet:review r2, chart-prune-at-recognition: coverage (prefix C)

Subject unchanged: a5085fb0. I re-derived everything in a scratch worktree, `wt-C2`, now removed, and ran one heavy command at a time.

A bias to state first: in round 1 I found nothing blocking. Q1 is the row most likely to overturn that view, so I tested it directly rather than argue from my round-1 report.

**No blocking findings. Nothing promoted. Nothing demoted.**

## Residual rows

| Row | Verdict | Grounds |
|---|---|---|
| C1 | stays RESIDUAL | `countReadings` sets a collapsed statement's count to 1 before `addSat`, so `readings-total` cannot see readings inside the 835 collapsed statements. The +2 this delivery adds comes from small statements, so nothing reported today is wrong. |
| C2 | stays RESIDUAL | The perl.git twins sit outside `make test`, and their only criterion predates the prune. My two runs at a5085fb0 are green, 620/620 files, 0 extras. |
| C3 | stays RESIDUAL | `Options.NoPrune` was authorised by refinement, not by the decision. P2 is the same row seen through the over-engineering lens. |
| Q1 | stays RESIDUAL, with the evidence and the grounds below | |
| Q2 | stays RESIDUAL | Confirmed. `check` returns before `accepting(c)` unless `c.Accepted()`, and `accepting` restates `Accepted`'s own loop, so the test's error branch cannot be reached. The property is still guarded: the accepting item has no parent, so `refusedAny` stays false. `TestNoPruneKeepsAcceptance` compares acceptance with and without the prune. |
| Q3 | stays RESIDUAL | Confirmed: `forest.go`'s caller turns any `Recognize` error into `Refusal{Reason: err.Error()}`. If the invariant fired, it would show as a verdict change, which the ratchet's accept and refuse answer keys stop on. So it is detectable, though it is mislabelled. |
| Q4 | stays RESIDUAL | `keys_test.go` lines 20 and 51 still say "ten keys" over a list of 11. The milestone Records already noted this at the 5da0 gate ("the `waypoint2Keys` comment still says 'ten keys'"). It is not new. |
| P1 | stays RESIDUAL | The prologues of `ForestSuperset` and `ForestDiff` are duplicated. That is a maintenance cost, not a correctness problem. |
| P2 | stays RESIDUAL | Duplicates C3. The doubled `optionCombos` is a test-time cost only. |
| P3 | stays RESIDUAL | `TestReadingsTotalStable` cannot fail. It was an SQE step on 5da0, and it is cheap. |
| P4 | stays RESIDUAL | Test redundancy. Nothing is lost by keeping it. |
| P5 | stays RESIDUAL | Test redundancy, at about one sample pass of run time. |
| P6 | stays RESIDUAL | §6.3 says "Either assert … or defer". Doing both still satisfies the "either", so it is a count, not a departure. |

## Q1: residual or bar?

### What I re-derived

1. **The Leo line.** I deleted `advanced = true` in the Leo branch of `builder.complete`. The in-tree ratchet differentials stayed green: `TestForestEqualityCorpus`, `…CorpusJudgedRecognizer`, `…CorpusReduceSide` and `TestPrecedenceCorpusMatchesReference`, with the same extras (3 files, 4 extras). This adds the one suite Q1 did not run to Q1's recognize and forest results.

2. **The other two `advanced = true` lines.** The core-path line is pinned: deleting it makes `TestPruneJudgesPerLHS` FAIL. The branch-set line, the `src.core == nil` loop, is not pinned: deleting it leaves every `-run Prune` test in `recognize` passing. So Q1's guess about the branch path is confirmed. Both the Leo line and the branch-set line are unguarded.

3. **Whether the unguarded shapes ever occur.** I put a probe on the unmutated code. It panics on any judged item that has a refusal (`refusedAny`) and was advanced only through Leo, or only through the branch-set path. I tested it at two strengths:
   - **Weaker:** no `completed` or no-transition condition. This is a superset of every case either mutation could affect.
   - **Stronger:** the full dead shape.

   Results:
   - The probe never fired over the in-tree corpus (`TestForestEqualityCorpusJudgedRecognizer`, `TestPrecedenceCorpusMatchesReference`).
   - It never fired over perl.git (`make chart-precedence-reference`: green, all three tests).
   - It never fired over the forest package's toys and seeds 4 and 44 (`TestForestEqualityGeneratedSentences`, `TestForestEqualityJudgedRecognizer`, `TestPrecedenceChainSentencesMatchReference`).

   A control showed the probe is live: changed to fire on any Leo-only advance, it panicked at once in `TestForestEqualityCorpusJudgedRecognizer` (state 273).

### What that means

On every input the project checks (the corpus, perl.git, the seeds and the toys), neither mutation can change a set. Both are equivalent mutants today. Nothing that was delivered loses perl's reading, and the code is correct as written.

The risk Q1 names is real, but it lies in the future. A later edit that drops either line would prune live items only on input shapes no current input has, and every gate (unit, corpus, perl.git, ratchet) would stay green.

### Why it stays RESIDUAL

- BLOCKING means the delivery should not be accepted until it is fixed. Here nothing in the delivery is wrong, and no test can be made red on any existing input, so there is no defect to fix.
- The project's mutation-proof convention covers a property a test pins. It does not require a test for every line.
- A guard whose loss would drop perl's reading should still not stay unpinned for long. I recommend a follow-up issue, ahead of `01a2200c-112e`, which will move the forests again. It needs two toys:
  - a state that reduces two LHSs, one Leo-completed and the other refused;
  - the same for the branch-set path.

  Each toy should be shown red under its line's deletion.

I would promote Q1 if any existing input reached the shape. None does.

## New findings

None. The branch-set half of Q1 is confirmed above rather than raised as a new row.

**Counts: 0 BLOCKING, 13 RESIDUAL (C1–C3, Q1–Q4, P1–P6), 0 promoted, 0 demoted, 0 new.**
