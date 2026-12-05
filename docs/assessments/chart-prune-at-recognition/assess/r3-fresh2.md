# Round 3, participant fresh2 (prefix F)

**Recommendation: accept.** I hold no blocking finding, promote none, and raise nothing new.

**Revision assessed:** `9facd5cf` (branch `docs/prune-assess-r1-repair`), read as `git diff 2cdfc234 9facd5cf` on top of my round-2 reading of `2cdfc234`. The diff changes two sentences of the plan, one in §1 and one in §3.1, and nothing else.

Not run this round: any test or timing. No code changed between the two revisions. The code references below are from my round-2 reading.

## 1. Does the edit answer K2 and K7?

I did not promote either, so I cannot release them. I agree the edit answers both.

**K7, §1.** The paragraph now names the walk's two jobs and says which one the decision gives up.
- This matches `forest/bycontext.go`'s own account, as K quoted it in round 1.
- "§5 records that loss as ruled" is true: §5's second bullet carries "Accept, rewrite test", and `rulings.md` has it under 2026-11-28.

**K2, §3.1.** The sentence is now scoped to `Chart.Sets`, and it separates a node's own builder from the others.
- A node's own builder: matches `(*builder).complete`, which skips an item with `origin == b.pos` in a predicted state.
- The probe: it is now placed in "the prototype's same-set prune branch". That branch exists in the prototype (the `prunedNullable` counter in `complete`). The old wording, "any `origin == pos` completion", was the ambiguous part.
- Other builders: "none of those was refused in the corpus run" agrees with K's round-1 count (35,986 such items, none refused).

One note, not a finding. For the slipper the new sentence is weaker than the code allows. `(*Recognizer).semiAt` builds its builder without setting `b.la`, and `complete` runs no judge when `b.la` is nil. So those items cannot be refused there, on any input. The sentence says only that none was. That is true, and it is the safer claim for "other builders" in general, so I would leave it.

## 2. Every residual row, read again

None promoted. My round-2 readings stand, with these changes:

| Row | Reading |
|---|---|
| K2, K7 | Answered by the edit, above. |
| A7, D8 | Partly answered by the K2 edit, which now says where pruning is final. §6.3 still offers a choice the prototype has made. Residual. |
| K8 | New in round 2. Stands as residual: it corrects the evidence file's untested "probable cause", which the file itself marks as untested. |
| A10 | New in round 2. Stands. It is the same point as my F1, and F1's figures are the measurement its remedy asks for: with the walk deleted and the prune off, 591 of 15,000 seed-44 forests and 9 of 20,083 seed-4 forests differ from V1's, against 3 and 0 with the prune on. |
| F1 to F4 | Mine. Unchanged, all residual. |
| D2, D3, A9 | Unchanged. The exit is decision content and the stops are delivery governance. Neither meets the blocking test. Refinement should not start without them. |
| All others | Unchanged from my round-2 table. |

A10 and F1 read the same evidence differently in one respect, and refinement should know it. A10 infers from K's corpus counts that the per-parent records do most of the work. On the generated sentences the prune does most of it: 591 against 3. Both can be true, because the populations differ. The README text that §6.1 requires should be written from both.

## 3. New findings

None.

## Blocking findings

None.
