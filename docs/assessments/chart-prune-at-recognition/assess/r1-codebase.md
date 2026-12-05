# Round 1, participant codebase (prefix K)

**Recommendation: modify.** One blocking finding (K1), and it is a one-sentence repair in §5. Every claim the proposal makes about the code, and every claim about the prototype I could run, checked out. On axis 1 alone the direction is sound.

**Revision assessed:** `2992548e` (origin/pu). The local `pu` branch in `/home/user/pvm` is at `c383f861` and does not contain the subject, so I worked in detached scratch worktrees at `2992548e`: one with `prototype.diff.gz` applied, one at base. Both are removed. `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` was set on every test command.

## What I ran

- `zcat prototype.diff.gz | git apply --check` at `2992548e`: applies cleanly. 6 files, +62 −222.
- `go test -count=1 ./internal/chart/...` on the prototype.
- A scratch probe in `(*builder).complete` (prototype side) counting dead items and refused-but-live items by state.
- A scratch probe in `(*builder).byContext` (base side) counting dropped alternatives, with and without `RuleRefused` consulted.
- A scratch table dump of rule 168 and states 50, 372, 44, 46.

## Axis 1: codebase

The proposal aligns with the code at `2992548e`. Claim by claim:

| Claim (section) | Verdict | Evidence |
|---|---|---|
| The item stays in its set and a rule-level record sits beside the sets (§1) | True | `recognize/judge.go` `refuseRules`, `Chart.RuleRefused`; `Chart.refused` is "beside the sets and never in them" |
| `byContext` is a second pass after Build (§1) | True | `forest/forest.go` `build` calls `b.byContext()` last |
| `Predicts` and `LeoLinkContext` are used only by the walk (§3.2) | True | The only callers are `bycontext.go` `under` and `forest.go` `link`, whose `link.ctx` only `completedUnder` reads. The README mentions both at lines 2396 to 2398 |
| `alt` already reads the per-parent records inline (§3.3) | True | `forest.go` `alt` reads `RefusedAt` and `Refused`; the prototype keeps both |
| Rule 168 is `listexpr ::= term`, in state 50, which still shifts (§3) | True | Table dump: state 50 reduces only rule 168 and has 29 transitions |
| Pruning happens before the set is interned or cached (§3.1) | True in the prototype | `b.prune()` runs after `settled()` and before `relative()`, `intern` and `slot` |
| "Keep it in the dedup map" (§3.1) | True, trivially | The prototype removes nothing until the set is closed, so `isNew` sees the item throughout `complete` |
| A dead item is never needed by a later set | True | Later sets read a set only through `awaiting`, `goTo`, `memoAt` and `semiShift`, all of which need a transition. The third condition (no transitions) is what makes this hold |
| `Expected` is unchanged because only completion-produced states are pruned (§6.2) | True, and the argument covers more than it says (K4) | `expected.go` `allowed` seeds from `!judge.completed[state] && !Predicted`. An LR(0) state is entered by one symbol, so `completed` is exact |
| The six differentials, the two Build tests and `set-digest.golden` change; the no-precedence golden does not (§5) | True | See the test run below |
| Forest and resolved-forest digests do not change (§4) | True | No digest test in `forest` fails on the prototype |

**The test run on the prototype.** Exactly the failures §5 lists, and no others:

- Six differentials: `TestForestEqualityCorpus`, `TestForestEqualityCorpusJudgedRecognizer`, `TestPrecedenceCorpusMatchesReference` (all `cmd/ratchet`), `TestForestEqualityGeneratedSentences`, `TestForestEqualityJudgedRecognizer`, `TestPrecedenceChainSentencesMatchReference` (all `forest`).
- `TestBuildDropsAlternativeOfDeadContext`, both subtests.
- `TestBuildReadsNoRefusedRule`, at `judged_test.go:227`, the toy half only. The perly half passes.
- `TestSetDigestGolden`. `TestSetDigestNoPrecedenceGolden` passes.
- The packages `chart`, `grammar`, `lex`, `prectab` pass.

**The forest differences are what §3 and §4 say they are.**

- Corpus (1881 files): 3 files differ, `T1/indirect_object_named_args.t`, `T1/print_indirect_method_postfix.t`, `T1/threads_postfix_create_and_invalid_entry.t`.
- Seed 44 (15,000 sentences): 3 differ. Seed 4 (20,083): none.
- Every one is an extra rule-168 alternative on a `listexpr` node that also has rule 166.

**The LR(0)-state point holds, and state 50 is not the only such state.** Probe counts over the 1881-file corpus run, in a node's own set builder:

| What | Count |
|---|---|
| Dead items (pruned) | 2,251 |
| Rule refused into every parent, item left live because its state shifts | 19,245 |
| of those, state 50 (`listexpr ::= term`) | 15,946 |
| of those, state 372 (`optlistexpr ::= listexpr`) | 3,292 |
| of those, state 44 (`termrelop ::= relopchain`) | 6 |
| of those, state 46 (`termeqop ::= eqopchain`) | 1 |
| Rule refused, item live only because another LHS advanced | 0 |
| Dead items whose state a scan produced (outside `judge.completed`) | 0 |
| Dead items with `origin == pos` | 0 |
| Dead items refused only through the parent-dependent path | 0 |

So about nine in ten of the completions that carry a `RuleRefused` record at pu are not pruned. Only 6 inputs show an extra alternative because the per-parent records stop `alt` from pairing the rest.

**"All drops are caused by `RuleRefused`" holds where I could check it.** On base, the walk drops 66 alternatives over the 1881 corpus files. With `RuleRefused` ignored inside `completedUnder`, it drops 0. In the `forest` package the only drops that survive are the 2 of the dead-context toy. Dead-context dropping never fires on perly input in these populations. I did not reproduce the figure 452 in 55 files, which is over the 2211-file aggregate (K3).

## Axis 2: architecture (light, not my weight)

- Removing an item writes nothing on any item, so "no item fact beyond the canonical spine top" (V2 design §7) is untouched. The prototype's `Item` is unchanged.
- The prototype shrinks the refusal record to the per-parent form and deletes the rule-level one.
- §5's attribution of rulings is wrong for one test (K1).

## Axis 3: direction (light)

The prototype removes 222 lines and adds 62, deletes a whole pass, and its only observable cost on these populations is 6 inputs with one extra alternative each. That is the direction the rulings of 2026-11-28 describe.

## Findings

### K1. BLOCKING (narrow). §5 says perigrin ruled on all four test changes; the record shows two.

- **Where:** §5, "perigrin ruled on these on 2026-11-28", above four bullets.
- **Evidence:** `rulings.md`, "2026-11-28, after close: the prune-at-recognition prototype's tests", has two entries: the six differentials and `TestBuildDropsAlternativeOfDeadContext`. Nothing there names `TestBuildReadsNoRefusedRule`. The `set-digest.golden` bullet cites "Test + golden together", which is a ruling on how to commit a golden, not on whether this one may move. `TestSetDigestGolden`'s own comment says "Never regenerate it to make a change pass".
- **Grounds:** a factual claim about the rulings that is false for one bullet and stretched for another. Only perigrin's words are rulings.
- **Remedy:** say which two are ruled. For the other two, either state that they follow from those rulings and why, or ask perigrin. The toy half of `TestBuildReadsNoRefusedRule` is the same mechanism as the six differentials (a refused rule in a state that still shifts: `E PLUS NUM .` beside `E PLUS NUM . TIMES NUM`), not dead-context dropping, so "rewritten the same way" should point at the differentials' ruling.

### K2. RESIDUAL. "The only same-set items are predicted ones" is true of a node's set and false of the slipper's closure.

- **Where:** §3.1, second sub-bullet; §6.3.
- **Evidence:** `complete`'s own comment: "a kernel item from this node is one the slipper's zero-width ; advanced". My probe saw 35,986 non-predicted `origin == pos` items enter `complete` in builders other than a node's own, on the corpus run, and none in a node's own. None was refused.
- **Grounds:** the conclusion stands, the sentence needs its scope. In a node's own builder the case cannot occur at all: `b.c.Sets[pos]` is nil while the set is built, so `b.read(origin, src)` would dereference nil. And the prototype already prunes at set close. So §6.3 asks for a choice the code has already made both ways.
- **Remedy:** scope the sentence to `Chart.Sets`. Move §6.3 to the implementing issue as "pin it with a test".

### K3. RESIDUAL. Several figures have no committed evidence or no stated population.

- **Where:** §1 table (98%, 99%, 452 in 55 files, 56%); §4 timing table; §4 "933,582 nodes over 3,323 files"; §6.2 "7,227 items".
- **Evidence:** the evidence directory holds only the diff and `cst-check.md`. 463 to 1030 ms matches `rulings.md` (2026-11-27) and 0.67 to 1.13 matches the postmortem. `testdata/ratchet/baseline.txt` holds other values (`items-per-token` 4.862, `alloc-per-token-forest` 0.063), so the "pu 3671ebda" column is a session reading, not the committed baseline. The pruned count depends on cache state, since a cached node runs no completion: I counted 2,251 over the 1881 corpus files on a long-lived recognizer.
- **Grounds:** not false, but not checkable. §4 already calls the timings rough and §6.6 already requires a quiet reading.
- **Remedy:** name the population and recognizer mode beside 7,227 and 452, or commit the raw run.

### K4. RESIDUAL. The `Expected` argument is right but names only one of the two closures.

- **Where:** §6.2.
- **Evidence:** `Chart.Expected` first closes all the set's items with no lookahead and no judgement to get the candidates, then `allowed` re-seeds from scanned kernels. A pruned item is rebuilt in the first closure because the child that completed into it advanced, so it is not dead and is still in the set. That also needs "only completion-produced states are pruned".
- **Remedy:** the README text and the guard's test should cover both closures.

### K5. RESIDUAL. The definition of "dead" is per item; the code judges per (item, LHS).

- **Where:** §3.1.
- **Evidence:** the prototype's test is "some LHS was refused, no LHS advanced a parent, no transitions". An LHS the lookahead skips counts as neither. 10 of the 300 transition-less reducing states reduce more than one rule. The probe saw no item kept alive by a second LHS.
- **Remedy:** the implementing issue states the rule per LHS and pins it on a state with two reductions.

### K6. RESIDUAL. Scope of the prune, and prototype leftovers.

- **Where:** §3.1, §6.4.
- **Evidence:** every builder runs `complete` and so collects `b.dead`, but only `Recognize`'s loop calls `prune`. `allowed` resets `b.items` per candidate and not `b.dead`. `semiAt`'s builder sets no `la`, so the slipper's closure is not judged at pu and has nothing to prune.
- **Remedy:** the decision says the prune applies to a node's own set. The rest goes to the implementing issue.

### K7. RESIDUAL. §1 says the walk exists only to re-drop what the recognizer judged.

- **Where:** §1, last paragraph.
- **Evidence:** `bycontext.go`'s doc gives it two jobs: the refused rule, and the alternative completed only under a context whose parent chain died. No refusal covers the second. §5 does own the loss.
- **Remedy:** one clause in §1. Also retire or rename `TestBuildWalksNodeUnderSecondContext`, which passes on the prototype but whose subject is deleted; §5 does not mention it.

## Not checked

- `make test` and `make chart-ratchet` as wholes; I ran `go test ./internal/chart/...` only.
- `TestForestEqualityPerlGit` did not report in my filtered run, so the perl.git leg is unconfirmed by me.
- Any timing figure.
- The post-resolve readings in `cst-check.md` (633,017 to 633,019, the two surviving inputs).
