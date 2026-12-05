# r2 — participant direction (prefix D)

**Recommendation: modify.** Revision assessed: `2cdfc234` (branch `docs/prune-assess-r1-repair`), read with `git show`/`git diff` from the session worktree; nothing was checked out, edited or run beyond that.

- **D1: released.**
- **Promoted to BLOCKING: K2 and K7**, both narrow, both one-clause repairs that fit in a single edit. Same footing as D1 had: the subject says something about the code that the code's own text contradicts.
- **Exit and stops (D2, D3, A9): not promoted.** They are decision content, not implementation, but they do not meet the blocking test. Reasoning below.
- **New: none.**

The direction still stands. Nothing in the other two reports moves my axis-3 view; K's measurements strengthen it.

## 1. D1 — released

`git diff 2992548e 2cdfc234` touches two files, 10 insertions and 3 deletions, and nothing else.

- §5's lead now reads "the first two on 2026-11-28, the last two on 2026-12-05", and each bullet names its own ruling.
- `rulings.md` gains "2026-12-05: the prune proposal's remaining test changes" with perigrin's words for both: "Same as the six (Recommended)" and "Regenerate, with reason (Recommended)".
- The `TestBuildReadsNoRefusedRule` bullet now points at the differentials' mechanism (a refused rule in a state that can still shift), which is K1's correction of my own "by analogy to Accept, rewrite test" reading. K was right and the edit follows K.
- The golden bullet now states the golden's own "never regenerate to make a change pass" comment and the ruling that answers it, which was K1's and A1's sharper point.

The claim is now true of the record. Released.

## 2. Exit and stops — direction or implementation?

**It is direction, in the sense of decision content.** What counts as done, and what goes to perigrin, is not something an implementing issue can decide for itself. V2 shows the level it lives at: its exit form was perigrin's ruling ("Relative only") and sat in the decision's §7.

**It is still not blocking under the brief's test.** That test has two limbs:

- *The direction is wrong.* An absent exit does not make pruning at recognition the wrong move. Every axis-3 argument in round 1 holds with or without it.
- *The subject says something wrong.* It does not. §6.6 says a quiet interleaved reading comes "before the speed claim is recorded as met". That is incomplete, not false. §2's "tracked by keys such as `readings-collapsed`" is the ruling's own wording; D3's point is that no key sees *this* cost, which is a gap, not a false sentence.

So D2, D3 and A9 stay RESIDUAL. I am not softening them: they are the residuals with the most bearing on agent autonomy, and they have a specific hazard the others do not.

**The hazard, for whoever carries them.** Refinement can write an exit as milestone criteria, but it cannot rule one. If it copies V2's "after-median below before-minimum" on its own authority, that is D1 again one layer down: an author's analogy standing where a ruling should. So the residual's owner is refinement, and its first act is a question to perigrin, not a criterion. The question is small: the exit form (I suggest V2's, on both `speed-ratio-aggregate-longlived` and `speed-stage-forest-aggregate-longlived`), and whether the extra-readings count gets a reported key.

The stops themselves need no ruling. A9's list and mine agree and all are already implied by the subject's text: a V1 alternative missing, an answer key or verdict moving, a pruned item outside `judge.completed`, any item fact, `Expected` changing. Chain-review can check that the milestone carries them.

## 3. Residual rows, all three reports

### Promoted

**K2 → BLOCKING (narrow).** §3.1: "The only same-set items are predicted ones, and those are never judged."
- **Evidence, mine:** the doc comment on `(*builder).complete` in `internal/chart/recognize/recognize.go` at `2cdfc234`: "A predicted item from this node has empty completions … **a kernel item from this node is one the slipper's zero-width ; advanced**, and completes into the set before the ;." The code names a second kind of same-set item in the sentence after the one the subject paraphrases.
- **Evidence, K's:** 35,986 non-predicted `origin == pos` items entered `complete` in builders other than a node's own over the corpus run; none in a node's own; none refused.
- **Grounds:** a factual claim about the code that is false as written, with measured counterexamples. It is also the stated reason for "Pruning is final at completion", so the soundness argument rests on the false form. The true form is stronger, and K gave it: in a node's own builder `b.c.Sets[pos]` is nil while the set is built, and the prototype prunes at set close.
- **It also casts doubt on the sentence before it**, "A probe that panicked on any `origin == pos` completion never fired". Read literally that cannot sit beside K's 35,986. It is presumably true of a probe scoped to a node's own builder, or to dead items (K counted 0 of those). The repair should say which.
- **Remedy:** scope both sentences to a node's own set (`Chart.Sets`). One clause each. This absorbs D8 and A7: once §3.1 is true, §6.3 is plainly an implementation note.
- **Why I rated it residual-adjacent in round 1 and not now:** I had D8 as a wording disagreement between §3.1 and §6.3. K's probe shows it is a wrong fact, not two phrasings.

**K7 → BLOCKING (narrow).** §1, last paragraph: "The walk exists only because Build reconstructs from items that the recognizer had already judged. The recognizer knows at completion what the walk rediscovers afterwards."
- **Evidence, mine:** `internal/chart/forest/bycontext.go`'s ABOUTME at `2cdfc234`: "neither one of a dead context **nor** one of a rule refused into every parent is attached", and `byContext`'s doc: it "drops the rest: one completed only under a context whose parent chain died, and one of a rule the recognizer refused into every parent." Two jobs. No recognizer judgement covers the first.
- **Grounds:** "only" is false of the code, and the subject contradicts itself: §5 owns dead-context dropping as a behaviour lost with the walk, and §7 offers a way to restore it. A decision that says the walk had one job in §1 and writes off its second job in §5 says something wrong in §1.
- **What keeps it narrow:** K measured that the second job never fires on perly input in the populations tried (0 drops with `RuleRefused` ignored, against 66), so the decision's conclusion is untouched. The sentence is wrong; the direction is not.
- **Remedy:** one clause: the walk also drops alternatives completed only under a dead context, which fires on no perly input measured and is given up under §2 (see §5).

I hold both to the standard D1 was held to, no higher. If K, who measured both and classed them residual, reads either as scope rather than falsehood, I would want that argued on the code's comments quoted above, since those are what make each sentence false and not merely loose.

### Read and left RESIDUAL

| Row | Why it stays residual |
|---|---|
| K3, D6 | Figures without committed evidence or a stated population. Not shown false; §4 hedges and §6.6 re-measures. K's 2,251 against the subject's 7,227 is a population and cache-state difference K explains, not a contradiction. Goes to refinement as "name the population, commit the raw runs". |
| K4 | The `Expected` argument is right and under-stated. A test and README matter. |
| K5 | "Dead" is judged per (item, LHS) in the prototype and stated per item in §3.1. K's probe found no item kept alive by a second LHS, so the two forms agree on every input seen. An edge the implementing issue pins. |
| K6 | Where `prune` is called. Implementation. |
| A2, A3, D7 | Which V2 clauses stop describing the chart. Omission, not falsehood; the ruling covers it. A2 is right that the repair is a header line in the decision, not an issue, and I would fold it into the same edit as K2 and K7 if one is made. It does not block by itself. |
| A4, D4(a) | Naming the six. K's run now names them by symbol, so refinement has the list. |
| A5, D4(b) | "perl's reading survives" has no stated mechanism. Test design. A5's remedy (the oracle keys, and an oracle case for `print_indirect_method_postfix.t` line 16) is better than mine and I adopt it. |
| A6 | §4 wording. The first bullet reads as a contradiction and is not one (the digest goldens' sample holds no T1 file). The second, "so perl's parse is still among them", is an inference from "no base reading is lost"; I looked at whether it is false and it is not, given `oracle-wrong` 0. |
| A8 | `TestBuildWalksNodeUnderSecondContext` is deleted with the walk and §5 does not list it. An omission with no ruling behind it. It does not make §5 false: §5 does not claim to be exhaustive. Flag for refinement, which must ask or state it as proposed, for the same reason as §2 above. |
| A7, D8 | Absorbed by K2. |
| D5 | Sequencing against `01a2200c-112e`. Unchanged: serial, either order, the second re-measures. |
| D9 | "Optionally" on the allocation bound. Unchanged. |

### What the other reports changed in my own view

- **K's probe counts sharpen D3.** 19,245 completions are refused into every parent and left live because their state shifts, against 2,251 pruned. So about nine in ten of what `RuleRefused` used to cover is no longer covered by anything but `alt`'s per-parent pairing, and only 6 inputs show an extra alternative today. That is a thin margin held by one mechanism with no key watching it. It does not change the classification; it raises the price of leaving D3 unowned.
- **K7's finding weakens one sentence of my round-1 axis 3**, where I repeated the subject's "the recognizer knows what the walk rediscovers" as V2's own argument. It holds for the refused-rule job only. The direction argument survives on that job alone, since it is the only one that fires.

## 4. New findings

None.

## Not done

No test, ratchet or timing run in either round. K2's and K7's measurements are K's; the two code comments quoted are read by me at `2cdfc234`.
