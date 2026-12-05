# Round 4, participant fresh3 (prefix G)

**Recommendation: accept.** G1 is released. I hold no blocking finding, promote none and raise nothing new.

**Revision assessed:** `17fd874e` (branch `docs/prune-assess-r1-repair`), read with `git show` and `git diff`.

**Not run:** any test, probe or timing. The code did not change between `9facd5cf` and `17fd874e`, so my round-3 reading of it stands.

## G1: released

`git diff 9facd5cf 17fd874e` changes one sentence of §1 in the plan, and nothing else.

I checked each clause of the new sentence against the code and against the rest of the subject:

| Clause | Verdict | Evidence |
|---|---|---|
| The first job moves into recognition "only where the refused rule leaves a dead item" | True | The prototype's `refusedAny && !advanced && len(Transitions) == 0` is the only place the prune acts |
| "a rule refused in a state that can still shift stays as an extra alternative (§3)" | True of the walk's job | Where Build attaches such an alternative, the walk dropped it at pu through `RuleRefused`, and nothing drops it afterwards. §3's closing paragraph says the same, with rule 168 in state 50 |
| "a dead context's alternative stays too (§5)" | True | `under` is the only context filter, and it goes with the walk |
| "Both are a cost under §2" | True | §2's third bullet, from the 2026-11-28 ruling |
| "§5 records each as ruled" | True | The shifting-state case: §5's first and third bullets ("Superset + perl present", "Same as the six"). The dead context: its second bullet ("Accept, rewrite test") |

§1 no longer says more than §3 does, and it now points at both losses, not only the one that never fires on perly input. That was the whole of G1.

One reading note, not a finding: "stays as an extra alternative" is about the alternatives Build attaches. Most refused rules in a shifting state are never attached, because the per-parent records stop the pairing (K's 19,245 live completions against 6 differing inputs). §3 says "may", and F1 already carries the point that the README must credit each mechanism correctly.

## Residual rows

I read the rows new in round 3 and re-read the rest. None is promoted.

| Row | Reading |
|---|---|
| K9, A11 | The same point as G1. Answered by this edit, on my reading; K9 is codebase's to confirm |
| G2 | Stands. The implementing issue states "refused into at least one parent" and pins that the accepting item survives |
| G3 | Stands. The decision keeps the property; the mechanism goes to the issue, which prunes at set close |
| All r1 and r2 rows | Unchanged from my round-3 table. D2, D3 and F1 are the ones refinement should not start without |

## New findings

None.

## Blocking findings

None held.
