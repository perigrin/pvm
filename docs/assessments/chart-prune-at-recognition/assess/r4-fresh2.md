# Round 4, participant fresh2 (prefix F)

**Recommendation: accept.** I hold no blocking finding and promote none. One new residual, F5.

**Revision assessed:** `17fd874e` (branch `docs/prune-assess-r1-repair`), read as `git diff 9facd5cf 17fd874e` on top of my earlier readings. The diff changes one sentence in §1 and nothing else.

Not run this round: any test or timing. No code changed. The figures below are K's from round 1 and mine from round 2.

## 1. Does the edit answer G1?

I did not raise G1, so I cannot release it. I agree the edit answers it.

- §1 now limits the move into recognition to "where the refused rule leaves a dead item". That is the prune's condition in §3.1.
- It names the remainder of the first job as given up, and points at §3 for it. G1's complaint was that §1 and §3 disagreed. They no longer do.
- "§5 records each as ruled" is true of both losses:
  - the rule refused in a state that still shifts is covered by "Superset + perl present" and "Same as the six" (§5, first and third bullets);
  - the dead context is covered by "Accept, rewrite test" (§5, second bullet).
- G1 also said the old sentence sent the reader to the wrong loss. The new one names the loss the evidence shows first.

It answers K9 and A11 on the same reading. K9 is codebase's to confirm.

## 2. Every residual row, read again

None promoted. My round-2 and round-3 readings stand. The rows new since then:

| Row | Reading |
|---|---|
| K9, A11 | Answered by the edit, as above. |
| G2 | Stands as residual. The prototype needs at least one refusal (`refusedAny` in `complete`), so the accepting item is safe in the evidence. The decision's wording is looser than the code. The implementing issue should pin that the accepting item survives. |
| G3 | Stands as residual. It joins A7 and D8: the decision half-states when the prune runs. The prototype prunes at set close, where the point does not arise. |
| F1 (with A10 merged) | Mine, unchanged. The new §1 sentence makes it more useful, see F5. |
| F2, F3, F4 | Mine, unchanged. |
| D2, D3, A9 | Unchanged. Not blocking under the brief's test. Refinement should not start without them. |

## 3. New finding

### F5. RESIDUAL. The new clause says the refused rule "stays as an extra alternative"; mostly it does not.

- **Where:** §1, last paragraph: "a rule refused in a state that can still shift stays as an extra alternative (§3)".
- **Evidence:**
  - §3 says Build "may then attach that rule".
  - K's round-1 probe over the 1881 corpus files counted 19,245 completions refused into every parent whose item stays live. Three of those files show an extra alternative.
  - The per-parent records, which §3.3 keeps and `alt` reads, stop the rest from being paired.
- **Grounds:** the item stays, and the alternative can stay. §1 states the cost as larger than the evidence shows. I do not class it blocking:
  - §3 carries the exact statement, with "may";
  - the clause errs toward overstating a cost, so the conclusion in §4 does not depend on it;
  - nothing in §5 or §6 follows from the stronger reading.

  The same pattern was held blocking as K7 and G1, where one section stated what another took back. Here §1 and §3 differ by one modal verb and point the same way. Another participant may weigh that differently.
- **Remedy:** "can stay" in place of "stays", if the decision is edited again for any reason. Otherwise the README text that §6.1 requires says it exactly, using F1's figures and K's.

## Blocking findings

None.
