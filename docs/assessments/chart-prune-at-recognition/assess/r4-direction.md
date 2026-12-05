# r4 — participant direction (prefix D)

**Recommendation: accept.** Revision assessed: `17fd874e` (branch `docs/prune-assess-r1-repair`), read with `git diff 9facd5cf 17fd874e`; nothing checked out, edited or run.

- **Blocking held: none.** G1 is fresh3's to release; I agree the edit answers it.
- **Promoted: none.**
- **New: D10, RESIDUAL.**

## 1. G1 — the edit answers it, and fresh3 was right to raise it

`git diff --stat 9facd5cf 17fd874e`: one file, one line. §1's last sentence now reads: the decision "moves the first job into recognition only where the refused rule leaves a dead item, and gives up the rest: a rule refused in a state that can still shift stays as an extra alternative (§3), and a dead context's alternative stays too (§5). Both are a cost under §2, and §5 records each as ruled."

Checked against what G1 asked:

- **The overstatement is gone.** "Only where the refused rule leaves a dead item" is §3.1's definition, and it agrees with K's counts (2,251 pruned, 19,245 refused and left live).
- **The reader is sent to the right loss.** G1's second point was that "that loss" pointed at the dead-context bullet, which never fires on perly input, while the measured loss is the first job's remainder. The sentence now names both and cites §3 and §5 separately.
- **"§5 records each as ruled" is true of the record.** The refused-rule-in-a-live-state case is ruled by "Superset + perl present" (the six) and "Same as the six" (`TestBuildReadsNoRefusedRule`'s toy half, 2026-12-05). The dead-context case is ruled by "Accept, rewrite test". All three are in `rulings.md`.

**On my round-3 reading.** I released K7 and, in the same report, looked at this sentence and called it a fair summary. fresh3 asked why K7 was false and this was loose. I do not have a good answer: both were one section saying what another took back, and K had already said the same reading would hold this one. G1 applied my standard more evenly than I did. I should have held it in round 3.

## 2. D10 — RESIDUAL — the new clause states as certain what §3 states as possible

- **Where:** §1, "a rule refused in a state that can still shift stays as an extra alternative (§3)".
- **Evidence:** §3's closing paragraph says Build "*may* then attach that rule". K's round-1 probe: 19,245 such completions over the corpus, and an extra alternative on 6 inputs, "because the per-parent records stop `alt` from pairing the rest". So in nearly every case the alternative does not stay.
- **Why I asked myself whether this is G1 again, and why I say it is not.** K7 and G1 each hid a loss: the sentence claimed more for the walk's single purpose, or for the decision's reach, than the code supports. This clause errs the other way. It names the loss, overstates how often it lands, and cites the section that carries the exact form. A reader misled by it expects more extras than there are, checks §3, and finds "may". No claim about the code, the evidence or the rulings is false in a way a reader would act on wrongly. It is a sharper-sentence finding, which the brief's test puts in residual.
- **It is the last piece of A10 and F1.** The full account has three parts: the prune removes dead items; the kept per-parent records (§3.3) stop most remaining pairings; a few alternatives stay. §1 now has the first and third.
- **Remedy:** none to the decision. The README text §6.1 requires says "may stay", and credits the per-parent records with what they do, as A10's remedy already asks.

If another participant reads D10 as blocking on the K7 footing, the argument I would want is which loss it hides.

## 3. Residual rows, all reports

Read: K3–K6, K8, K9, A2–A11, D2–D9, F1–F4, G2, G3. None promoted.

- **K9, A11:** the same point as G1, answered by the same edit. K's suggested clause is close to what was written.
- **G2:** read literally, §3.1's first condition is met vacuously by an item with no parent, and the accepting item is one. I considered this the nearest to blocking of the new rows, since it is in the decision's own definition. It stays residual: the prototype requires at least one refusal, §4's evidence is the prototype's, and "refused it into every parent" is ordinarily read as presupposing a refusal. The implementing issue must state "refused into at least one parent, and advanced none" and pin that the accepting item survives. That pin is cheap and I would make it a named criterion, not a note.
- **G3:** "keep it in the dedup map" is mechanism, and true only of an implementation that prunes at close. With D8 and A7 it is the third place the decision half-states when the prune runs. The property stays in §3; the mechanism goes to the issue. Agreed.
- The rest stand as in my round-3 §3 list. Add to that list, after item 4: G2's pin, and D10/A10/F1's three-part account in the README.

## Not done

No test, ratchet or timing in any round. Every count cited is the codebase or fresh2 participant's.
