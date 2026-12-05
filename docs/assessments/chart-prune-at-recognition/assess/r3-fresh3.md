# Round 3, participant fresh3 (prefix G)

**Recommendation: modify.** One new blocking finding, G1. It is narrow: one clause in the §1 sentence this round's edit added. I promote no residual. Two new residuals, G2 and G3.

**Revision assessed:** `9facd5cf` (branch `docs/prune-assess-r1-repair`), read with `git show`. The chart code at `9facd5cf` is the code at `2992548e`; `git diff 2992548e 9facd5cf` touches only the plan and `rulings.md`.

**Not run:** any test, probe, ratchet or timing. Every count below is K's or fresh2's from rounds 1 and 2. What is mine is the reading of the code and of the prototype diff.

## Axis 1: codebase

Aligned. I checked every factual claim in §1 and §3 against the code.

| Claim | Verdict | Evidence |
|---|---|---|
| §1: a refused item stays in its set, with a rule-level record beside the sets | True | `recognize/judge.go` `refuseRules`, `Chart.RuleRefused`; `complete` records and continues, removing nothing |
| §1: `byContext` is a second pass over the built forest | True | `forest/forest.go` `build` calls `b.byContext()` last |
| §1 (edited): the walk drops alternatives of a rule refused into every parent | True | `bycontext.go` `completedUnder` tests `!b.c.RuleRefused(...)` |
| §1 (edited): it also drops an alternative completed only under a dead context, which no judgement records | True | `byContext`'s doc comment names both; `under` filters on `p.ctx != ctx` with no refusal read |
| §1 (edited): "This decision moves the first job into recognition" | **Not true as written** | G1 |
| §3.1: the three conditions | Match the prototype, with one gap | `refusedAny && !advanced && len(Transitions) == 0`; see G2 |
| §3.1: removed before the set is interned or cached | True of the prototype | `b.prune()` sits after `settled()` and before `relative()`, `intern` and `slot` |
| §3.1 (edited): in a node's own builder, only predicted items have the node as origin | True | `scan` adds `e.From - it.Dist`, and edges run forward. `slip` carries the closure's origins, all at or before `e.From`. `complete` adds `origin - it.Dist`. Only `add`'s epsilon branch adds `b.pos` |
| §3.1 (edited): those are never judged | True | `complete` skips `origin == b.pos && Predicted` before `j.verdict` |
| §3.1 (edited): the slipper's closure completes kernel items with `origin == pos` | True | `semiAt` adds `pos - it.Dist`, which is `pos` for an item predicted there |
| §3.1 (edited): none of those was refused | True, and stronger than stated | `semiAt`'s builder never sets `la`, so `complete` sets `j = nil`. At pu the closure cannot refuse anything |
| §3.1: "for the sets the chart keeps" covers every judged builder whose result is stored | True | Three builders exist: `Recognize`'s, `semiAt`'s and `Expected`'s. `Expected`'s `allowed` is judged, but it stores no set, and its seeds have `origin < pos` |
| §3.2: `Predicts` and `LeoLinkContext` are used only by the walk | True | The only callers outside tests are `bycontext.go` `under`, and `forest.go` `link`, whose `ctx` only `completedUnder` reads |
| §3.3: `alt` reads the per-parent records inline | True | `forest.go` reads `RefusedAt` and `Refused` while pairing |
| §3, last paragraph: a rule refused in a state that can still shift leaves a live item | True | The third condition; the fact for the rule comes from the item's state in `build` |

I also looked for a reader of a stored set that needs a dead item, and found none.
- `Chart.Accepted` reads a transition-less completed item, the start rule's. It is safe under the prototype, because that item has no refusal. It is not safe under §3.1's wording read literally (G2).
- `awaitingOne`, `awaiting`, `goTo` and `semiShift` all need a transition.

## Axis 2: architecture

Aligned. `recognize.Item` is untouched, the refusal record loses its `rule` field, and nothing new sits beside the sets. The 2026-11-28 ruling scopes V2's §7 stop to its closed milestone. I agree with A's round-1 reading and add nothing.

## Axis 3: direction

Aligned. The walk is a second judge over a forest the first judge already shaped. Deleting it is the cheapest route to the forest stage's pre-V2 cost, and the ruling of 2026-11-28 is what makes the six-input cost acceptable. I would not re-sequence it.

## The round-2 edit: K2 and K7

Only direction can release them. My reading:

- **K2: answered.** Both sentences now carry their scope, and each scoped claim is true of the code (table above). The slipper sentence could say "cannot be refused" where it says "none was refused", which is the stronger and checkable form. That is a sharper sentence, not a defect.
- **K7: answered as raised, but the repair sentence overstates the other half.** "Only" is gone and the second job is named. See G1.

## New findings

### G1. BLOCKING (narrow). §1 says the first job moves into recognition; §3 says part of it is given up.

- **Where:** §1, last paragraph, the sentence added in `9facd5cf`: "This decision moves the first job into recognition and gives up the second; §5 records that loss as ruled."
- **Evidence:**
  - §1 defines the first job as dropping "the alternatives of a rule the recognizer refused into every parent".
  - §3's closing paragraph says that after the decision Build may attach exactly such an alternative, where the rule's state can still shift: rule 168 in state 50.
  - The code agrees. At pu, `completedUnder` drops it through `RuleRefused`. In the prototype the item is live, its state's `Reduces` still makes the fact in `build`, and nothing reads a rule-level record.
  - K's round-1 probe: 2,251 dead items pruned, against 19,245 completions refused into every parent and left live.
  - All six differing inputs are this case. The second job's measured loss on perly input is zero (K: 0 drops with `RuleRefused` ignored).
- **Grounds:** a claim about what the decision does that the subject's own §3 contradicts. It also sends the reader to the wrong loss. "That loss" points at §5's dead-context bullet, which never fires on perly input. The loss the evidence shows is the first job's remainder, which §5's first and third bullets rule on. This is the footing K7 was promoted on: one section of the subject says something another section takes back.
- **What keeps it narrow:** the conclusion is untouched. The prune and the kept per-parent records reproduce nearly all of the first job (fresh2: 3 seed-44 forests differ with the prune on, 591 with it off).
- **Remedy:** one clause. For example: "This decision moves the first job into recognition where the refused item's state has no transitions, gives up the rest of it (§3), and gives up the second; §5 records both losses as ruled."
- **If the others read this as loose and not false,** the argument I would want is why K7 was one and this is the other.

### G2. RESIDUAL. Read literally, §3.1's first condition makes the accepting item dead.

- **Where:** §3.1, "the reduce side refused it into every parent that predicted it under its context".
- **Evidence:** the prototype requires at least one refusal (`refusedAny`). The text does not. An item with no parent, or one whose LHS the lookahead skips, meets "refused into every parent" vacuously, advanced no parent, and may have no transitions. The start rule's completed item is one, and `Chart.Accepted` reads it from the last set.
- **Grounds:** an edge of the definition. It extends K5.
- **Remedy:** the implementing issue states "refused into at least one parent, and advanced none", and pins that the accepting item survives.

### G3. RESIDUAL. "Keep it in the dedup map" names a map that small sets do not have.

- **Where:** §3.1.
- **Evidence:** `isNew` in `recognize.go` finds duplicates by scanning `b.items` until the set passes `smallSet` (24), and only then builds `seen`. Below that size, removing an item from the list removes it from the dedup too. The prototype is unaffected because it removes nothing until the set is closed.
- **Grounds:** implementation detail in the decision, and only true of an implementation that prunes at close. With §6.3 it is the third place the decision half-states when the prune runs (D8, A7).
- **Remedy:** §3 keeps the property, that a pruned item is never added or processed again. The mechanism goes to the implementing issue, which prunes at set close.

## Every residual row, r1 and r2

None promoted. "Stands" means I agree it is residual and worth carrying.

| Row | Reading |
|---|---|
| K3, D6 | Stands. Figures with no committed run. I checked one possible contradiction and it is not one: `alloc-per-token-forest` moves in §4's table while §4 says no non-timing key moves, but the README classes that key as timing |
| K4 | Stands. Confirmed in `Expected`: the first closure runs `complete(nil)` over the set's items, and `allowed` re-seeds from `!completed && !Predicted` |
| K5 | Stands. Extended by G2 |
| K6 | Stands. `allowed` resets `b.items` per candidate; a `dead` list would need the same |
| K8 | Stands |
| A2, A3, D7 | Stands. Nearest to the line of the old rows: an accepted decision that leaves V2's Goal 4 unsaid. The ruling permits the move, so it is an omission. I would put it in the same edit as G1 |
| A4, D4 | Stands. K's round-2 list of six test symbols answers "which six" |
| A5 | Stands |
| A6 | Stands |
| A7, D8 | Stands. See G3 |
| A8 | Stands. `TestBuildWalksNodeUnderSecondContext` has no ruling and §5 does not list it. §5 does not claim to be complete, so it is not false |
| A9, D2 | Stands. Decision content, and not blocking: no sentence is false for lacking it. Refinement asks perigrin for the exit form and does not copy V2's on its own authority |
| A10, F1 | Stands. G1 is the same fact seen from §1: the prune is not the whole of what replaces the first job |
| D3 | Stands, and it is the residual I would least want lost. After this change the only gate on the first job's remainder is the per-parent record |
| D5, F2 | Stands |
| D9 | Stands |
| F3 | Stands. A count that fails would be the bound perigrin declined |
| F4 | Stands |

## Blocking findings

One: G1.
