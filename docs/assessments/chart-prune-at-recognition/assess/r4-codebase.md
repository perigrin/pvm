# Round 4, participant codebase (prefix K)

**Recommendation: accept.** No blocking finding held, none promoted, nothing new.

**Revision assessed:** `17fd874e` (branch `docs/prune-assess-r1-repair`), read with `git diff 9facd5cf 17fd874e`. The diff is one sentence in §1 of `docs/plans/2026-12-04-chart-prune-at-recognition.md` and nothing else. It is docs only, so I reran nothing; the evidence is my round-1 probe.

## 1. K9: answered

The edit answers K9, and in my view G1 too (fresh3 releases that one). Clause by clause:

| New clause | Verdict | Evidence |
|---|---|---|
| "moves the first job into recognition only where the refused rule leaves a dead item" | True | The prototype prunes on "refused, advanced no parent, no transitions". 2,251 such items over the 1881 corpus files |
| "a rule refused in a state that can still shift stays as an extra alternative (§3)" | True | 19,245 completions refused into every parent and left live, 15,946 in state 50. All six differing inputs are rule 168 on such an item |
| "a dead context's alternative stays too (§5)" | True | `TestBuildDropsAlternativeOfDeadContext` fails on the prototype with the alternative kept |
| "Both are a cost under §2, and §5 records each as ruled" | True | §5 quotes "Superset + perl present" and "Same as the six" for the first, "Accept, rewrite test" for the second; all three are in `rulings.md` |

I checked one possible overstatement: "stays", where §3 says Build "may" attach it. It is not one. The sentence is about alternatives the walk used to drop. Where the item is live, nothing else drops them, so they do stay. The 19,245 are completions, most of which never became an alternative on a reachable node, so the walk had nothing to drop there either (it dropped 66 in all over that corpus).

"Gives up the rest" names only the still-shifts case. That matches what was observed: the probe saw no refused rule kept alive any other way. The second-LHS edge is K5, already residual.

## 2. Residual rows

I read every row in the round-1 to round-3 reports. I promote none.

- **A11** is K9 again and is answered by the same edit.
- **G2** (the accepting item read as dead under a literal §3.1): agreed as residual. The prototype needs at least one recorded refusal, so the start item is never pruned there. It extends K5, and the implementing issue should pin it.
- **G3** ("dedup map" does not exist for small sets): agreed as residual, and correct on the code. `isNew` scans `b.items` up to `smallSet`. The property holds in the prototype only because nothing is removed until the set is closed.
- **D2, D3, A9, F1–F4, K3–K6, K8** and the rest: unchanged from my earlier rounds. Omissions, implementation or sharper wording.

## 3. New

None.

## Blocking findings

None.

## Not checked this round

No test, probe or timing was rerun. The round-1 gaps remain: `make test` as a whole, the perl.git leg, the timings and the post-resolve reading counts.
