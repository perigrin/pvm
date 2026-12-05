# Round 4, participant fresh4 (prefix H)

**Recommendation: accept.** I hold no blocking finding and promote none. Two new findings, H1 and H2, are both residual.

**Revision assessed:** `17fd874e` (branch `docs/prune-assess-r1-repair`). The chart code there is the code at `2992548e`: `git diff 2992548e 17fd874e` touches only the plan and `rulings.md`.

I read the subject before any report, and formed the axis views below from the code and my own runs. I then read every row of the r1, r2 and r3 reports.

## What I ran

All in a detached scratch worktree at `17fd874e` with `prototype.diff.gz` applied, now removed. `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` was set on every test command.

- `zcat prototype.diff.gz | git apply`: applies cleanly.
- A panic in place of the prototype's `prunedNullable++`, which is the same-set prune branch §3.1 names.
- `go test -count=1 ./internal/chart/...`, then again with `-tags precedencereference`, which is the tag the perl.git legs need.
- A scratch table probe for rule 168 and the states that reduce it.
- A scratch static probe over the judged recognizer's tables (H1).

| Result | Value |
|---|---|
| Failing tests, with and without the tag | Exactly §5's list: the six differentials, `TestBuildDropsAlternativeOfDeadContext` (both subtests), `TestBuildReadsNoRefusedRule` (toy half, `judged_test.go:227`), `TestSetDigestGolden` |
| The six, by symbol | `TestForestEqualityCorpus`, `TestForestEqualityCorpusJudgedRecognizer`, `TestPrecedenceCorpusMatchesReference`, `TestForestEqualityGeneratedSentences`, `TestForestEqualityJudgedRecognizer`, `TestPrecedenceChainSentencesMatchReference`. Same as K's list |
| `TestForestEqualityPerlGit` | Passes, 620 of 620 files compared |
| The same-set panic | Never fired, in either run, perl.git legs included |
| `TestBuildWalksNodeUnderSecondContext` | Passes on the prototype (A8) |
| Rule 168 | `listexpr ::= term`. Only state 50 reduces it; that state has 29 transitions and is not predicted |
| Epsilon targets | Every state's `Epsilon` target is a `Predicted` state |

Not run: `make test`, `make chart-ratchet`, any timing, and the post-resolve reading counts of `cst-check.md`.

## Axis 1: codebase

Aligned. I checked every factual claim in §1 and §3 against the code and the prototype.

| Claim | Verdict | Evidence |
|---|---|---|
| §1: a completion refused into every parent leaves its item in the set, with a rule-level record beside the sets | True | `recognize.go` `complete` calls `refuseAll` and `refuseRules` and continues; `judge.go` `RuleRefused` |
| §1: `byContext` is a second pass over the forest Build has just built | True | `forest.go` `build` calls `b.byContext()` last |
| §1: the profile table | Consistent with the record; not rerun | 463 → 1030 ms is in `rulings.md` (2026-11-27). The 56% share is that same pair: (1030 − 463) / 1030 = 55% |
| §1: issue `01a21db4-4792` removed the walk's hash map | True | Commit `6a555065`. A small map remains for a node's second context only |
| §1: forest read 1.13 against V1's 0.67, and is the largest stage | True | Postmortem line 53. §4's own figures give forest 1.1393 against recognize 0.8839 |
| §1 (edited): the walk's two jobs | True | `byContext`'s doc comment names both. `completedUnder` reads `RuleRefused`; `under` filters on context with no refusal read |
| §1 (edited): the first job moves only where the refused rule leaves a dead item | True | Prototype: `refusedAny && !advanced && len(Transitions) == 0` |
| §1 (edited): a rule refused in a state that can still shift stays as an extra alternative | True of what the walk dropped; see H2 | `build` makes a fact from each item state's `Reduces`. With the walk gone nothing filters by rule |
| §1 (edited): a dead context's alternative stays too | True | My run: "Build attaches rules [3 2] to X over 1 to 4; want [C T A]'s 3 alone" |
| §1 (edited): §5 records each as ruled | True | `rulings.md`: "Superset + perl present" and "Same as the six" for the refused rule; "Accept, rewrite test" for the dead context |
| §3.1: the three conditions | Match the prototype | As above. For the gaps at the edges see G2, K5 and H1 |
| §3.1: removed before the set is interned or cached | True | `b.prune()` runs after `settled()` and before `relative()`, `intern` and `slot` |
| §3.1: adds no item fact | True | The prototype does not touch `Item`. `refusal` loses its `rule` field |
| §3.1: in a node's own builder only predicted items have the node as origin | True, structurally | `add` gives origin `b.pos` only in its epsilon branch, and every epsilon target is `Predicted`. `scan`, `slip`, `complete` and `leo` all add an earlier origin |
| §3.1: those are never judged | True | `complete` skips `origin == b.pos && Predicted` before `j.verdict` |
| §3.1: the probe never fired, over the corpus or perl.git | True on my run | The panic above |
| §3.1: the slipper's closure completes kernel items with `origin == pos`; none was refused | True, and it cannot refuse | `semiAt` adds `pos - it.Dist` and never sets `b.la`, so `complete` runs with no judge |
| §3.2: `Predicts` and `LeoLinkContext` are used only by the walk | True | The only callers are `bycontext.go` `under` and `forest.go` `link`, whose `ctx` only `completedUnder` reads. No test calls either: the prototype compiles with one test file edited |
| §3.3: `alt` reads the per-parent records inline | True | `forest.go` `alt` reads `RefusedAt` and `Refused` |
| §3, last paragraph: rule 168 in state 50 | True | The table probe |

I also looked for a reader of a stored set that needs a dead item. I found none.
- `awaiting`, `goTo`, `awaitingOne` (Leo) and `semiShift` all need a transition, and a dead item has none.
- `semiAt` seeds only from items that shift `;`. It does not complete the stored items again.
- `Expected`'s first closure rebuilds a pruned item from the child that completed into it. That holds only for a completion-produced state (K4); H1 shows it holds for every dead item in perly's tables.
- `Accepted` reads a completed start item. That item is never refused, so the prototype keeps it (G2).

## Axis 2: architecture

Aligned.
- V2 §7's stop is "a fix would need any item fact other than the canonical spine top". An absent item carries nothing.
- The rule-12 lift covers refusal records. The decision narrows what is kept: `RuleRefused` goes and the per-parent record stays.
- §2 matches the README's "What a difference means" and the 2026-11-28 ruling, including "the stop still binds there" for V2's own milestone.
- The decision does leave V2's Goal "the built forest equals the forest V1 produces" without saying so (A2, A3, D7). The ruling permits the move. It is an omission, not a conflict.

## Axis 3: direction

Aligned. The walk is a second judge over a forest the first judge already shaped, and it costs the forest stage its pre-V2 speed. Deleting it is a net removal of code (62 lines added, 222 removed).

The price is real and should be seen plainly: six strict-equality differentials become superset checks, and the extras they stop failing on are held near zero by the prune alone (F1: 3 forests against 591 with the prune off). perigrin ruled on that trade. So D3 with F1, a reported key and a check that fails when the prune stops firing, is the residual I would least want lost.

## The round-3 edit

- **G1.** fresh3 releases it; my view is that the edit answers it. §1 now limits the move to dead items, names both things given up, and points at §5 for both rulings. The pointer G1 called wrong ("that loss") is gone.
- **K9 and A11.** The same sentence; I read both as answered.

## Every residual row, r1 to r3

None promoted. No row shows a wrong direction or a false statement in the subject at `17fd874e`.

| Row | Reading |
|---|---|
| K2, K7, K9, A11, G1 | Answered by the edits. Each edited clause is true (table above) |
| K3, D6 | Stands. D6's two figures reconcile: the 56% share belongs to the 463 → 1030 ms pair, before issue `4792`; §4's 42.8% is after it. The table should say which revision it describes |
| K4 | Stands. See H1 |
| K5, G2 | Stands. 10 of the 300 transition-less reducing states reduce more than one rule (my table probe agrees with K's count) |
| K6 | Stands. In the prototype `allowed` and `semiAt` also fill `b.dead` and never empty it |
| K8 | Stands. My run confirms six failing differentials, not two |
| A2, A3, D7 | Stands. One header line; refinement's doc-first step can carry it |
| A4, D4 | "Which six" is answered by symbol. D4's can-it-fail tests for the superset mode stand |
| A5 | Stands |
| A6 | Stands. Both sentences are true as measured; the wording invites a misreading |
| A7, D8, G3 | Stands. The decision still half-states when the prune runs, in three places. The property is right; the timing belongs to the implementing issue |
| A8 | Stands. The test passes on the prototype with its subject deleted, and no ruling covers it |
| A9, D2 | Stands. Decision content, not blocking: no sentence is false for lacking it. Refinement asks perigrin for the exit form |
| A10, F1 | Stands, as one item |
| D3 | Stands. See axis 3 |
| D5, F2 | Stands. Serial, prune first |
| D9 | Stands |
| F3 | Stands. A count that fails would be the bound perigrin declined |
| F4 | Stands |

One note for refinement. `go test ./internal/chart/...` does not run the perl.git legs. They need `-tags precedencereference`, which `make` passes. That is why K's round-1 run did not see `TestForestEqualityPerlGit` report.

## New findings

### H1. RESIDUAL. §6.2's guard is a fourth condition that §3.1 does not state; on perly's tables it is implied.

- **Where:** §3.1's three conditions and "Remove it"; §6.2, "pruning removes only states that a completion produced, never a scanned seed"; §1's "only where the refused rule leaves a dead item".
- **Evidence:** a static probe over the committed tables and the derived precedence.
  - 97 states are entered by a terminal, hold a reduction and have no transitions.
  - For every rule in those states and every terminal in its LHS's follow set, `ReduceAt` is 0. None can be refused.
  - No state is entered by both a terminal and a nonterminal.
- **Grounds:** read together, §3.1 removes a dead scanned item and §6.2 keeps it. For perly the set is empty by the tables, not only by the 7,227 observed. So nothing the subject says about perly is false, and §1's clause holds. The gap is real only for other tables, such as the toys, or after a grammar change.
- **Why not blocking:** it is an edge of the definition with no member on perly, the same class as G2. G1 had 19,245 measured counterexamples and sent the reader to the wrong loss.
- **Remedy:** the implementing issue states the fourth condition in the definition. It pins the guard with this table check, which can fail when the grammar changes, beside the runtime assertion. The README says a dead scanned item, if a grammar ever has one, stays as an extra alternative.

### H2. RESIDUAL. §1 says the refused rule "stays as an extra alternative"; §3 says Build "may" attach it.

- **Where:** §1's edited clause against §3's last paragraph.
- **Evidence:** K counted 19,245 completions refused into every parent in a live state, and six inputs with an extra alternative. The per-parent records stop `alt` from pairing the node in the other cases. The extra shows only where another rule completes the same symbol over the same span, as rule 166 does beside 168.
- **Grounds:** within the walk's first job the clause is true. The walk only ever dropped alternatives Build had made, and each of those now stays. Read alone, it suggests every such refusal costs an alternative, which overstates the cost. §3 carries the exact form. The clause also lists the live state as the whole of "the rest"; an item kept live by a second LHS (K5) is a member too, with none observed.
- **Remedy:** the README text of §6.1 says "stays wherever Build makes it". No edit to the decision.

## Blocking findings

None.
