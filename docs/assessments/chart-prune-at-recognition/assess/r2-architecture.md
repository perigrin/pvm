# r2 — architecture (prefix A)

**Recommendation: accept.** I hold no blocking finding. A1 is released. I promote nothing. One new residual (A10).

**Revision assessed:** `2cdfc234` (branch `docs/prune-assess-r1-repair`), read as `git diff 2992548e 2cdfc234` plus the round-1 reading of `2992548e`. The diff touches only §5 of the plan and the end of `rulings.md` (10 insertions, 3 deletions), as the brief says.

Not run: any test or timing. Nothing in the code changed between the two revisions.

## 1. A1 — released

- §5's lead now reads "perigrin ruled on each of these: the first two on 2026-11-28, the last two on 2026-12-05", and each bullet names its ruling.
- `rulings.md` has a new section, "2026-12-05: the prune proposal's remaining test changes", with perigrin's words for both: "Same as the six (Recommended)" and "Regenerate, with reason (Recommended)".
- The `TestBuildReadsNoRefusedRule` bullet now points at the differentials' ruling and names the mechanism (`E PLUS NUM .` beside `E PLUS NUM . TIMES NUM`), which is K1's correction. It no longer leans on "Accept, rewrite test" by analogy.
- The golden bullet now cites a ruling on whether the golden may move, and keeps "Test + golden together" for how it is committed. That is the distinction A1 asked for.

The claim about the rulings is now true of all four bullets.

## 2. Every residual, read against the blocking test

**Exit and stops (D2, D3, A9): decision content, not implementation — and still not blocking.**
- It is not implementation. V2's exit was a ruling ("Relative only") written into the decision, and stops say what goes to perigrin. Refinement cannot invent either.
- It is not blocking, because the test has two limbs and this meets neither. Nothing the subject says is false, and a missing exit does not make the direction wrong.
- What the decision already fixes is enough to derive the correctness stops without a new ruling: perl's parse among the readings (§2), every V1 alternative present (§5), answer keys, verdicts and `Expected` unchanged (§4), no item fact (§3.1), prune only completion-produced states (§6.2).
- What it does not fix is the speed threshold. §6.6 says "before the speed claim is recorded as met" and never states the claim. V2's form (after-median below before-minimum) was ruled for V2's milestone only. Refinement should put the exit in the milestone criteria and ask perigrin for the threshold; that is one question, not a reason to hold the decision.
- D3 (no key sees the cost this accepts) is the strongest of the three. §2's "tracked by keys such as `readings-collapsed`" is the ruling's wording and true in general, so it is not a false claim. It stays residual, and I would make it a refinement requirement: a reported key for the reading total or the extras over V1.

**The rows closest to the line, and why I leave them residual.**

| Row | Why it could be blocking | Why it is not |
|---|---|---|
| K2 (§3.1 "The only same-set items are predicted ones") | Unscoped, it is false: K counted 35,986 non-predicted `origin == pos` items in the slipper's builders | The prune runs only on a node's own set (`Recognize`'s loop), where K found none and showed the case cannot occur. The conclusion holds; the sentence needs its scope. K, who raised it, left it residual |
| K7 (§1 "The walk exists only because…") | The walk has a second job, dead-context dropping, that no refusal covers | §5 names that loss and carries perigrin's ruling on it, so the document does not mislead |
| A2 / A3 / D7 (which V2 clauses stop holding) | A conflict with an accepted decision | The 2026-11-28 ruling resolves it, so the direction survives. Still a one-line header edit I would rather see in the decision than in an issue |
| D6 (56% of Build against a 42.8% cut) | Two figures that do not reconcile | Different revisions most likely (before and after `4792`); §6.6 re-measures |

**The rest are residual without argument:** K3, K4, K5, K6, A4, A5, A6, A7, A8, D4, D5, D8, D9. All are implementation, missing tests, or sharper sentences. A8 still stands at `2cdfc234`: `TestBuildWalksNodeUnderSecondContext` is not in §5, and K reports it passes on the prototype although its subject is deleted.

## 3. New

### A10 — RESIDUAL — the decision does not separate what the prune buys from what deleting the walk buys
- **Where:** title; §3.1 against §3.3; §4.
- **Evidence:** K's probe over the 1881 corpus files: 2,251 dead items pruned, against 19,245 completions refused into every parent whose item stays live because its state shifts. K's reading: "Only 6 inputs show an extra alternative because the per-parent records stop `alt` from pairing the rest." §4's only figure that isolates the prune is `items-per-token`, 4.408 → 4.399.
- **Grounds:** on that evidence the kept per-parent records (§3.3) do most of the work of keeping refused rules out of the forest, and the speed comes from deleting the walk. The prune is still right: it is small, it is what V2 §1 meant by "never completed", and the perly half of `TestBuildReadsNoRefusedRule` passes because of it. But §6.1 asks the README to "describe the prune and why it is sound", and a README that credits the prune with what the per-parent records do would be wrong.
- **Remedy:** the implementing issue reports the extras over V1 with the prune off and the walk deleted, so the README can say what each mechanism does. Not a reason to change the decision.

## Blocking findings

None held, none promoted.
