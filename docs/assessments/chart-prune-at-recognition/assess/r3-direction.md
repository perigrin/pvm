# r3 — participant direction (prefix D)

**Recommendation: accept.** Revision assessed: `9facd5cf` (branch `docs/prune-assess-r1-repair`), read with `git diff 2cdfc234 9facd5cf`; nothing checked out, edited or run.

- **K2: released. K7: released.** I hold no blocking finding.
- **Promoted: none. New: none.**

## 1. The edit

`git diff --stat 2cdfc234 9facd5cf`: one file, 2 insertions, 2 deletions. Two sentences changed, as the brief says.

### K7 — released

§1 now says the walk does two jobs: dropping the alternatives of a rule refused into every parent, and dropping an alternative completed only under a context whose parent chain died, "which no recognizer judgement records". That matches `forest/bycontext.go`'s ABOUTME and `byContext`'s doc, which were my evidence. "Only" is gone, and §1 no longer disagrees with §5: it points at §5 for the loss.

One thing I checked before releasing. The new last sentence says the decision "moves the first job into recognition". Read alone that is coarser than the facts: K counted 19,245 refused completions left live against 2,251 pruned, and §3's closing paragraph says outright that Build may still attach a refused rule in a state that shifts. I do not hold it as false, for two reasons. It is a summary of what the decision does, and §3 is the decision's own definition and carries the exception in plain words. And fresh2's run shows the summary is fair in effect: with the walk deleted and the prune off, 591 of 15,000 seed-44 forests differ from V1's; with it on, 3. This is A10 and F1's point, already residual, and I leave it there.

### K2 — released

§3.1 now scopes "final at completion" to `Chart.Sets` and separates the two builders:

- "In a node's own builder, the only items whose origin is the node are predicted ones" — agrees with K's probe (no non-predicted `origin == pos` item in a node's own builder).
- The probe sentence now says where the probe sat ("the prototype's same-set prune branch"), which removes the reading that clashed with K's 35,986. It agrees with K's "dead items with `origin == pos`: 0".
- "Other builders, such as the slipper's zero-width `;` closure, do complete kernel items with `origin == pos`; none of those was refused in the corpus run" — this is the `complete` doc comment I quoted in round 2, plus K's "None was refused".

Each clause is now true of the code and the measurements on record. "None was refused in the corpus run" is an observation, stated as one; turning it into a rule is §6.3's job and K2's original remedy, in the implementing issue.

## 2. Residual rows, all reports

Read: K3–K6, K8, A2–A10, D2–D9, F1–F4. None promoted. Notes only where round 2 changed something:

- **F3 corrects me, and is right.** My D2 offered "the count of inputs with post-resolve extra readings exceeding the two known" as a stop. As a failing criterion that is the bound perigrin declined ("Perl's parse present, no bound"; "counted and reported, not failed on"). I withdraw that stop in that form. It becomes what D3 asks for: a reported figure that goes to perigrin when it moves.
- **F1 gives D3 its teeth.** A reported key alone can sit unread. F1's paired check — the prune switched off must raise the count — is a test that can fail without bounding readings. Refinement should take D3 and F1 as one item. The 3-against-591 figure is the best argument in the record for the prune itself, and it is not in the decision; that is a pity, not a defect.
- **F2 extends D5.** I covered goldens and the timing base; F2 adds that `01a2200c-112e`'s criterion "every forest-equality differential … pass" means less once six of them count extras. Agreed, with F2's remedy. It is also one more reason for prune first, then re-read that issue's criteria before it starts.
- **K8 retires part of D4.** I leaned on cst-check's "only two fail"; K's full run shows six, by symbol. D4(a) is answered by K's list. D4(b) stands, with A5's remedy.
- **Exit and stops (D2, A9).** My round-2 position holds: decision-level content, not blocking under the test, and refinement's first act on it is a question to perigrin, not a copied criterion.

## 3. Carried to refinement, in the order I would ask for them

1. Exit form, asked of perigrin (D2, A9); stops as milestone criteria, minus the one F3 struck.
2. The extras key with its can-fail pair (D3, F1), and its entry in `01a2200c-112e`'s "may move" list (F2).
3. Order against `01a2200c-112e`: serial, prune first (D5, F2).
4. The six by symbol; "perl's reading survives" as the oracle keys plus an oracle case for `print_indirect_method_postfix.t` line 16 (A4, A5, D4, K8).
5. `TestBuildWalksNodeUnderSecondContext`, which no ruling covers (A8, K7's tail) — ask or state as proposed.
6. Which V2 clauses stop describing the chart (A2, A3, D7).
7. Bounds with stated headroom, and the quiet reading reporting the per-file and recognize keys (D9, F4); raw runs committed (D6, K3).

## Not done

No test, ratchet or timing in any round. Every count cited is K's or fresh2's.
