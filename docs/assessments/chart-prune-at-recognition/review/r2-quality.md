# r2 — QUALITY lens (prefix Q), round 2

Subject: unchanged, `git diff 2992548e a5085fb0`. I re-derived it from a scratch worktree at a5085fb0 (`.../review/wt-Q2`, now removed). Every heavy command ran on its own, at load below 2.3, with `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit`. The paad:agentic-review lenses were again applied inline, with no sub-agents and nothing written under `paad/`.

**No blocking findings.** No row is promoted, and none of mine is demoted.

## Q1 reconsidered, and the branch-set path

**Bias.** In round 1 I classed Q1 RESIDUAL, and I am inclined to keep it there. So I tested the question rather than re-argue it.

**1. Mutation against the corpus differentials.** I deleted the Leo branch's `advanced = true` again. With that mutation, `go test ./internal/chart/cmd/ratchet -run '^(TestForestEqualityCorpus|TestForestEqualityCorpusJudgedRecognizer|TestPrecedenceCorpusMatchesReference)$'` gave **ok**. The extras were identical to the unmutated run: in-tree corpus 3 files / 4 extras, T1 `extra-files=3 extras=4`, and guacamole, std5k and edit5k 0. Round 1 had already shown the recognize and forest packages survive it.

**2. A probe, not a mutation.** I left `complete` intact and added two panics, which fire just before the dead-item check:
- `refusedAny`, with the only advances coming from the Leo branch, in a prune-eligible state;
- `refusedAny`, with the only advances coming from the branch-set (`src.core == nil`) loop, in a prune-eligible state.

Neither panic fired in any of these runs, one at a time:

| Run | Result |
|---|---|
| The three in-tree corpus differentials above | ok, 23.9 s |
| `-tags precedencereference`: `TestPrecedencePerlGitMatchesReference`, `TestForestEqualityPerlGit` (perl.git) | ok, 27.9 s |
| `go test ./internal/chart/recognize ./internal/chart/forest -p 1` (fuzz seeds under all 16 option combos, toys, seed-4/44, samplePaths) | ok, 120.7 s and 115.2 s |

**What that shows.** Both mutants are equivalent on every input the project owns. Neither the suite nor the corpora reach "a refused item whose only advance was via Leo" or "... via a branch set". The mutations survive because the situation never arises, not because a reached case goes unchecked.

Reachability in principle is unestablished. perly.y has 7 prune-eligible states that reduce two LHSs (round 1), but I did not build an input that puts one under a Leo memo or on a branch node.

**Consequence if it were reached.** The item would be pruned. Its `Reduces` facts would be absent from Build's set, so the bottom completion of the Leo chain, or the branch parent's child, would have no fact. That loses V1's reading, which is a STOP class.

**Branch-set path.** It is in the same position. Its `advanced = true` has no test and no observed input that needs it.

**Residual or bar: RESIDUAL**, on these grounds:
- The milestone's stops are behavioural, and on every owned input the behaviour is identical with or without either line (`exit: met`, answer keys unmoved, every differential green).
- The code is correct as written.
- What is missing is a test for a path no input exercises. Holding the delivery for it would be holding it for a hypothetical. Holding it would be right only if the decision had required mutation-adequate tests on the prune guard, and it did not.

**Follow-up remedy.** File one issue that:
- builds a toy reaching each case, a two-LHS state where one LHS Leo-completes and the other is refused, and the same on a branch lattice, then asserts the item stays and the forest holds V1's;
- or, if no grammar the automaton builds can reach a case, says so in a `complete` comment.

The probe shape above is a cheap way to confirm reachability on any new grammar.

## Rows

- **C1:** stays RESIDUAL. The count of 1 for a collapsed statement is documented (README l. 649, the 5da0 Context), and the key is reported, not gated. No stop is engaged.
- **C2:** stays RESIDUAL. My perl.git run above, with the probes in place, was also green.
- **C3:** stays RESIDUAL. It is a process note for the postmortem, and is the same fact as P2.
- **Q1:** stays RESIDUAL (bias declared), with the branch-set path added. See above.
- **Q2:** stays RESIDUAL. `TestPruneKeepsAcceptingItem`'s error branch is unreachable, and `TestNoPruneKeepsAcceptance` holds the property.
- **Q3:** stays RESIDUAL. It is the existing error-to-Refusal pattern, and any firing shows up as a verdict change in the ratchet.
- **Q4:** stays RESIDUAL. Stale "ten keys" at `keys_test.go:20,51`.
- **P1:** stays RESIDUAL. The duplicated prologue is maintenance cost and is correct.
- **P2:** stays RESIDUAL. It is the control for four paired tests; its cost is the doubled fuzz matrix.
- **P3:** stays RESIDUAL. I agree that `TestReadingsTotalStable` cannot fail; it is vacuous, not wrong.
- **P4:** stays RESIDUAL. Redundant layering.
- **P5:** stays RESIDUAL. Confirmed: `TestNoPruneKeepsAcceptance`'s `same` runs `mustRecognize` with default options over `samplePaths`, which fails on the same-set error.
- **P6:** stays RESIDUAL. Defensive, and the gate accepted it.

## New findings

None beyond the extension of Q1 to the branch-set path above. It is recorded there rather than as a new row, because it has the same remedy.

## Counts

BLOCKING 0, RESIDUAL 13 (C1–C3, Q1–Q4, P1–P6). Promoted 0, demoted 0, new 0.
