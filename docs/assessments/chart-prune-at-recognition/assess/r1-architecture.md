# r1 — architecture (prefix A)

**Recommendation: modify.** One blocking finding (A1, a one-sentence fix: §5 attributes to perigrin two test changes no ruling covers). Everything else is residual. The direction does not conflict with V2, the governing design or the rulings.

**Revision assessed:** `2992548e` (origin/pu; the local `pu` checkout is behind at `c383f861` and does not hold the subject, so I read a detached scratch worktree).

Not run: `make test`, the prototype's tests, any timing. I read the prototype diff; I did not execute it.

## Axis 1 — codebase (light; not my weight)

- The prototype's recognizer half matches §3 as written. `prototype.diff`, `recognize.go`: `builder.complete` sets `advanced`/`refusedAny`, appends to `builder.dead` when `refusedAny && !advanced && len(Transitions) == 0`; `builder.prune` runs in `Recognize` after `b.settled()`/`c.keepRefused`, before interning.
- So the prototype already prunes at set close. §6.3's "defer its prune to set close" is what the evidence did, not an open alternative (A7).
- The digest goldens' population is `samplePaths` (`forest/forest_test.go`): `std5k.pl`, port snippets, every 24th Guacamole case. No T1 file. So "the digests did not change" and "one T1 file differs after resolve" are both true (A6).

## Axis 2 — architecture

**Is removing an item an item fact? No.** Evidence:
- `recognize.Item` is `{State, Dist, Ctx}` at pu (`recognize/sets.go`), and the prototype diff does not touch it.
- The only new state is `builder.dead []int` and the existing `builder.seen` map. Both are per-set builder transients, emptied in `prune`; neither reaches `Set`, the intern table, the cache or `Chart`.
- What sits beside the sets shrinks: `refusal` loses its `rule` field, `Chart.RuleRefused`, `LeoLinkContext` and `Predicts` go. The rule-12 lift ("for these refusal records only") is narrowed, never widened.
- The ruling "Items may carry the canonical spine top and nothing else. Adding any other fact to an item is a stop" is about what an item carries. Absence is not carried. And V2 already makes set membership depend on the judgement: a refused completion advances no parent, so the parent's successor item is absent.
- It also fits the README's wording of rule 12 ("nothing beside the sets is shaped for the forest"): the pruned items are inert for recognition itself (no parent advanced, no transition), so the set is not being shaped for Build.

**It moves toward V2's own intent.** V2 §1: "A derivation that bison's precedence would never build is never completed, so it never reaches the forest." As delivered, the item stayed and a record plus a second pass compensated. The prune is closer to §1 than what shipped.

**Governing design** (`origin/docs/chart-parser-v2-design:docs/plans/2026-10-30-chart-parser-v2-design.md`; not in the tree at `2992548e`, the README names the branch):
- Rule 3, "only perl's own rules may prune": the prune acts only on V1's reduce verdicts. Holds.
- Rule 4, "ambiguity may stay": the extra `listexpr ::= term` alternatives are that. Holds.
- Rule 12, "The recognizer stays Boolean": unchanged. "(state, distance)" was already superseded to add the context; nothing more is added.
- §10 "Facts in items" (replaced by V2's stop): not triggered.

**The 2026-11-28 rulings.**
- "Superset + perl present": §5's three checks repeat the ruling's three clauses word for word. Matches.
- "Accept, rewrite test" for `TestBuildDropsAlternativeOfDeadContext`: matches word for word.
- "Test + golden together": §5 applies it to `set-digest.golden` correctly (it is a ruling about commit shape; see A1 for what it does not cover).
- §2's three bullets match the README's "What a difference means" and perigrin's "Perl's parse present, no bound".

**Scoping V2's §7 stop.** Correct. Rulings: "A decision that makes forest equality its stop, as V2's §7 does, still binds within its milestone"; README: "Within a milestone whose decision makes forest equality its stop … the stop still binds there." chart-perly-w4 is closed (`docs/postmortems/chart-perly-w4.md`, "The exit was met"). The proposal is a new decision with its own milestone. But §2 scopes only the stop, and V2 holds equality in four other places (A2).

## Axis 3 — direction

Aligned. The postmortem names the forest stage as the cost nobody bounded (0.67 → 1.13) and asks for cost criteria with headroom and a planned quiet reading; §6.5 and §6.6 carry both. The arbiter is perl's parse, per §2. I see no finding against the direction.

## Findings

### A1 — BLOCKING — §5, lead sentence
- **Where:** §5, "perigrin ruled on these on 2026-11-28", standing over four bullets.
- **Evidence:** `rulings.md`, "2026-11-28, after close: the prune-at-recognition prototype's tests" has two entries: the six differentials and `TestBuildDropsAlternativeOfDeadContext`. `grep TestBuildReadsNoRefusedRule rulings.md` finds nothing. "Test + golden together" rules how a golden is committed, not that `set-digest.golden` should move.
- **Grounds:** a factual claim about the rulings that is false for bullets 3 and 4. "Only perigrin's words are rulings." `TestBuildReadsNoRefusedRule`'s toy half is "rewritten the same way" by the author's analogy.
- **Remedy:** move the sentence onto the two ruled bullets. Mark the other two as proposed by this decision (the set-digest regeneration follows from the prune; the toy-half rewrite is by analogy to "Accept, rewrite test"), so assessment accepts them knowingly or perigrin rules.

### A2 — RESIDUAL (but a decision-text edit, not an issue) — header and §2
- **Where:** "Follows:" line; §2 last paragraph.
- **Evidence:** V2 states forest equality as Goal 4 ("the built forest equals the forest V1 produces … alternative for alternative"), as an anti-goal ("A differential finds a forest that differs from V1's"), in §1 ("the same answers as V1"), in §5 ("The existing differentials stay") and in §7. README header: later decisions "supersede parts of it, and it binds everything they leave alone." V2's own header lists what it supersedes ("Supersede, bounded").
- **Grounds:** the proposal answers §7 only. The ruling covers the rest ("a decision that makes forest equality its stop … binds within its milestone"), so the direction survives; the text just does not say which V2 clauses stop holding for production.
- **Remedy:** one header line in V2's form: supersedes, for the built forest, V2's Goal 4, its third anti-goal and §5's equality comparison, on the 2026-11-28 ruling; leaves the rest of V2 (context as the one item fact, the per-parent refusal record, the answer keys, verdicts) in force. No back-link exists in V2 either; add one if this repo keeps them.

### A3 — RESIDUAL — §3, against V2 §4.4 and the README
- **Evidence:** V2 §4.4: "Build reads that record and never pairs a completion with a parent the recognizer refused." README: Build "keeps no alternative of a rule whose completion the recognizer refused into every parent, though its item stands in the set" (`TestBuildReadsNoRefusedRule`). §3's rule-168 case is exactly that alternative, now kept.
- **Grounds:** at node granularity §4.4 still holds (`Chart.Refused` stays, `TestBuildNeverPairsRefusedParent` stays). At rule granularity it does not. §3 says so honestly; it does not say it is leaving a V2 sentence.
- **Remedy:** name it in A2's header line. §6.1 already owns the README sentence.

### A4 — RESIDUAL — §5, which six, and what stays strict
- **Evidence:** the ruling and §5 both list five kinds for "six". The tree has more equality differentials than six: `TestForestEqualityCorpus`, `…CorpusJudgedRecognizer`, `…CorpusReduceSide`, `…JudgedRecognizer`, `…ReduceSide`, `…GeneratedSentences`, `…Waypoint2`, `…RefereeSentences`, `…Toys`, `…PerlGit`, `TestPrecedenceChainSentencesMatchReference`. `cst-check.md` §4 saw only two fail.
- **Remedy:** refinement names the six by test symbol and says the rest stay strict equality.

### A5 — RESIDUAL — §5, "perl's reading survives" has no stated mechanism
- **Evidence:** `ForestDiff` (`forest/equality.go`) compares against V1 only; the prototype diff edits no differential. For seed-44 sentences there is no perl side. `cst-check.md`: "no oracle marker site separates the extra readings", and the seed-44 perl semantics are "inferred … not run through perl".
- **Grounds:** as written, check 2 is check 1 again wherever the oracle does not compare. The ruling's own text gives the measure: "where the oracle compares".
- **Remedy:** the implementing issue states check 2 as the oracle keys (`oracle-wrong` 0, `oracle-exact-chart` unchanged). Consider an oracle case for `print_indirect_method_postfix.t` line 16, the one corpus input that keeps extra readings; today its evidence is the test's name.

### A6 — RESIDUAL — §4 wording
- "the resolved-forest and forest digests" did not change: say "digest goldens (the corpus sample, no T1 file)". Beside "the forest differs on 6 inputs" it reads as a contradiction.
- "so perl's parse is still among them": what the evidence shows is that no base reading is lost. Say that.

### A7 — RESIDUAL — §6.3
- The prototype already prunes at set close (`b.prune()` after the completion loop), and counts the same-set case in `prunedNullable`. §6.3 should say which the decision takes, or drop to the issue. As implementation detail it belongs there anyway.

### A8 — RESIDUAL — §5 omits a test
- `TestBuildWalksNodeUnderSecondContext` (`forest/judged_test.go`) has `bycontext.go` as its subject and is named in the README. `cst-check.md` §4 lists it; §5 does not. It is deleted with the walk; no ruling covers it. Add it to §5 as proposed (same footing as A1's two).

### A9 — RESIDUAL — no stops
- V2 carried §7 Stops; this proposal has none. Candidates already implied by its own text: a V1 alternative missing, an answer key or verdict moving, a pruned item outside `judge.completed` (§6.2), any item fact. With stops written down an agent knows what goes to perigrin and what does not. Milestone criteria can carry them if the decision does not.

## Blocking findings

One: A1.
