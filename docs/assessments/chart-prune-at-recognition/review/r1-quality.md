# r1 — QUALITY lens (prefix Q)

Subject: `git diff 2992548e a5085fb0`, read in `/home/user/pvm/.claude/worktrees/p-review`.
Method: paad:agentic-review v2.1.0 taxonomy (Logic & Correctness, Error Handling, Contract & Integration,
Concurrency & State, Security, Spec Compliance), **applied inline and sequentially by one reviewer, with no
sub-agents and no specialist or verifier dispatch**. Nothing was written under `paad/`. Mutations ran in a scratch
worktree (`.../review/wt-Q`, now removed), one package test at a time, with
`T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit`.

**No blocking findings.** Four residuals.

## What was checked and held

- **Prune condition** (`recognize.go` `builder.complete`, `builder.prune`):
  - `refusedAny` is set only where `j != nil`, so the `j.completed[state]` dereference is guarded by short-circuit.
  - `b.dead` is filled in ascending `i`, at most once per item, so `prune`'s merge walk is correct.
  - `deps` is not parallel to `items`, so pruning `items` cannot misalign it. `seen` is per builder.
  - `Recognize` makes a fresh `builder` per node, so `dead` starts nil. `allowed` resets `dead` per candidate and never prunes. Expected's first closure has `b.la == nil`, so it never judges. No state leaks between sets or between parses.
  - The cache stores the pruned set under a key that includes `la`, and `NoPrune` is per recognizer.
  - Leo `awaiting` and `LeoLink`/`awaitingOne` read only items with transitions, and a dead item has none, so the prune leaves both alone.
  - Slipper items carry origin `< pos`, so the same-set assertion cannot fire on them.
  - The scanned-seed, per-LHS, transition, no-refusal and NoPrune guards each have a test that fails if the guard is removed.
- **`ForestSuperset`**: the greedy subsequence match is correct, including duplicate alternatives. Extras are counted correctly, an extra node's alternatives included. The direction, verdict and duplicate-reachability cases are each tested.
- **readings-total**: the sum saturates, and tests cover overflow, file order and the compare rule in both directions. The key is also listed in `keys`, `resetKeys`, `waypoint2Keys`, the baseline and the README table.
- **Retired symbols**: a grep over the worktree, `docs/` excluded, for `byContext|bycontext|RuleRefused|refuseRules|LeoLinkContext|Predicts(|leoFact|leoAt|b.walk|walk(s) by context` finds only historical mentions in `judged_test.go` ("Build has no walk by context", "once the prune replaced the walk by context"). These are accurate and not stale. No dead code is left from the deleted walk: `link.ctx`, `placed.ctx`, `builder.walk` and `builder.leoAt` are all gone, and `settled` lost its `parent < 0` branch along with the rule records.
- **Concurrency**: the diff adds no shared mutable state. `Build` still only reads `c`.
- **Security**: nothing at a trust boundary, so the lens has nothing to examine.

## Findings

### Q1: RESIDUAL. The Leo branch's `advanced = true` is guarded by no test

- **Where:** `internal/chart/recognize/recognize.go`, `builder.complete`: `advanced = true` after `b.add(top[0], top[1], top[2])` in the Leo branch.
- **Evidence:**
  - I deleted that one line in the scratch worktree and ran `go test ./internal/chart/recognize -count=1`: **ok** (121.9 s). `TestSetDigestGolden` passed too.
  - With the same mutation, `go test ./internal/chart/forest -count=1`: **ok** (124.3 s).
  - The case is reachable on perly.y. A throwaway test counted 7 of 772 states that reduce more than one LHS, are `judge.completed` and have no transitions (for example state 55, LHS {89, 108}). In such a state one LHS can Leo-complete (`!dep`) while another is refused.
  - I did not run the ratchet corpus differential under the mutation. The load rule allows one heavy command at a time.
- **Grounds:** if that line were lost, an item that advanced its parent through a Leo top would be pruned whenever a sibling LHS was refused. Build would then lose that completion's fact, which means perl's reading is lost, a STOP class. The code is correct as written. Nothing below the corpus level would catch a regression. The branch-set path's `advanced = true` (the `src.core == nil` loop) is probably in the same position, but I did not mutate it.
- **Remedy:** add a toy where a state reduces two LHSs, one completed through a Leo memo and the other refused before the lookahead. Assert that the item stays (or compare the forest with NoPrune). Mutate each `advanced = true` and confirm the test fails.

### Q2: RESIDUAL. `TestPruneKeepsAcceptingItem` cannot fail on what it names

- **Where:** `internal/chart/recognize/judge_test.go`, `TestPruneKeepsAcceptingItem` and `accepting`.
- **Evidence:**
  - `accepting(c)` is `Chart.Accepted()`'s loop restated (`it.Dist == last && lhs contains Start` over the last set).
  - `check` returns early when `!c.Accepted()`. Its error branch needs `Accepted() && !slipAccepted && !accepting(c)`, which is impossible by construction.
  - If the prune ever removed the accepting item, `Accepted()` would turn false with it, and the test would simply count one acceptance fewer. It fails only if every input is refused.
- **Grounds:** this is a test that passes vacuously. The property it names is actually guarded by `TestNoPruneKeepsAcceptance`, which compares acceptance with and without the prune. So coverage holds, but the test's docstring claims protection it does not give.
- **Remedy:** compare with NoPrune's chart, the accepting item present in both, or fold the test into `TestNoPruneKeepsAcceptance` and delete it.

### Q3: RESIDUAL. The prune's broken-invariant error surfaces as a parse refusal

- **Where:** `recognize.builder.prune` returns an error. In production, `forest.go`'s caller (around line 140) turns any `Recognize` error into `Refusal{Reason: err.Error()}`.
- **Evidence:** reading the code. A same-set dead item would make `CandidateForest` and the pipeline refuse the file, with the assertion text as the reason. Nothing panics, and nothing tells it apart from a genuine refusal.
- **Grounds:** this is the existing pattern for lattice errors, and the ratchet would see it as a verdict change, which is a STOP, so it is detectable. Still, an assertion meant as an internal tripwire is reported to users as a refusal of their code.
- **Remedy:** optional. Give invariant errors a distinguishable type or prefix that callers or the ratchet can count separately. Otherwise leave it and record the behaviour.

### Q4: RESIDUAL. Stale key count in keys_test.go

- **Where:** `internal/chart/cmd/ratchet/keys_test.go:20` ("waypoint2Keys are KEYS's ten keys, with readings-total ...") and `:51` (`TestWaypoint2KeysPrinted`: "the ten keys close the fixed order").
- **Evidence:** `waypoint2Keys` now holds 11 entries.
- **Grounds:** the comments are stale, and line 51 is now false.
- **Remedy:** say "eleven", or "KEYS's ten and readings-total".

## Counts

BLOCKING 0, RESIDUAL 4.
