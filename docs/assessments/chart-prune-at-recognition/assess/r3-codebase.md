# Round 3, participant codebase (prefix K)

**Recommendation: accept.** I hold no blocking finding and promote none. One new finding, K9, is residual by my standard; direction should look at it, because it has the same shape as K7.

**Revision assessed:** `9facd5cf` (branch `docs/prune-assess-r1-repair`), read with `git diff 2cdfc234 9facd5cf`. The diff is two sentences in `docs/plans/2026-12-04-chart-prune-at-recognition.md` and nothing else. It is docs only, so I reran nothing; the evidence below is my round-1 probe.

## 1. Does the edit answer K2 and K7?

Direction promoted both, so direction releases them. My view: **yes to both.**

**K2 (§3.1): answered.** Each clause of the new sentence checks against the code and my probe.

| New clause | Verdict | Evidence |
|---|---|---|
| "final at completion, for the sets the chart keeps (`Chart.Sets`)" | True | `prune` runs only in `Recognize`'s loop, on a node's own builder |
| "In a node's own builder, the only items whose origin is the node are predicted ones" | True | Probe: 0 non-predicted `origin == pos` items in a node's own builder over the corpus run. Structurally, `add` gives origin `pos` only to an epsilon-predicted state |
| "those are never judged" | True | `complete` skips `origin == b.pos && Predicted` before any verdict |
| "a probe … in the prototype's same-set prune branch never fired" | True on the corpus | My count of dead items with `origin == pos` is 0. I did not run perl.git |
| "Other builders, such as the slipper's zero-width `;` closure, do complete kernel items with `origin == pos`" | True | `complete`'s own comment; 35,986 in my corpus run |
| "none of those was refused in the corpus run" | True | Probe: 0. For the slipper it is also structural: `semiAt`'s builder sets no `la`, so its closure is never judged |

The probe sentence is no longer ambiguous: it now names the branch it sat in.

**K7 (§1): answered.** The paragraph now names both jobs, matching `bycontext.go`'s doc, and says the second is given up. "which no recognizer judgement records" is right: a dead context is not a refusal. "§5 records that loss as ruled" is right: the ruling is "Accept, rewrite test". See K9 for the one clause that overreaches.

## 2. Residual rows

I read every row in the round-1 and round-2 reports, including K8, A10 and F1–F4. I promote none.

- **A10 and F1** say the same thing from two sides, and F1's figures match mine: with `RuleRefused` ignored on base I also saw 9 of 20,083 seed-4 and 591 of 15,000 seed-44 forests differ. They are a gap in what §4 separates, not a false statement.
- **F2, F3, F4** are sequencing, the wording of a stop, and one more key for the quiet reading. All refinement.
- **D2, D3, A9**: unchanged from my round-2 view. Omissions; the form is already ruled.
- Everything else is as I left it in round 2.

## 3. New

### K9. RESIDUAL. The new §1 sentence says the first job moves into recognition; only part of it does.

- **Where:** §1, last paragraph: "This decision moves the first job into recognition and gives up the second".
- **Evidence:** the first job is dropping "the alternatives of a rule the recognizer refused into every parent". The prune removes such an item only when its state has no transitions. Over the 1881 corpus files my probe counted 2,251 pruned against 19,245 refused into every parent and left live, 15,946 of them in state 50. §3's last paragraph says exactly this, and it is why the six differentials fail.
- **Grounds:** §1 now overstates in the same way the sentence it replaced did, and §3 corrects it, as §5 corrected the old one. I class it residual for the reason I classed K7 residual: the document carries the true statement two paragraphs later and the conclusion does not move. Direction held K7 blocking on that pattern, so the same reading would hold this one.
- **Remedy:** one clause. "…moves the first job into recognition where the refused item is dead, leaves it to the per-parent records where the item's state still shifts (§3), and gives up the second". That also answers part of A10 and F1.

## Blocking findings

None.

## Not checked this round

No test, probe or timing was rerun. The perl.git half of the probe sentence in §3.1 is the author's; my probe covered the corpus and the seed sentences only.
