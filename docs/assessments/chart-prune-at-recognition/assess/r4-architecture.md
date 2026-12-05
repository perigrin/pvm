# r4 — architecture (prefix A)

**Recommendation: accept.** I hold no blocking finding, promote none and raise nothing new.

**Revision assessed:** `17fd874e` (branch `docs/prune-assess-r1-repair`), read as `git diff 9facd5cf 17fd874e` on top of my earlier readings. The diff changes one sentence in §1 (1 insertion, 1 deletion) and nothing else.

Not run: any test or timing. No code changed.

## 1. G1 — I agree the edit answers it

G1 is fresh3's to release; this is my view only. The same edit answers my A11, which I close, and reads to me as answering K9.

The sentence now makes four claims. Each checks:

| Claim | Check |
|---|---|
| The first job moves into recognition "only where the refused rule leaves a dead item" | §3.1's three conditions; the prototype's `refusedAny && !advanced && len(Transitions) == 0` |
| "a rule refused in a state that can still shift stays as an extra alternative (§3)" | §3's last paragraph, rule 168 in state 50; K's 19,245 live against 2,251 pruned |
| "a dead context's alternative stays too (§5)" | §5's `TestBuildDropsAlternativeOfDeadContext` bullet |
| "§5 records each as ruled" | The first loss: "Superset + perl present" and "Same as the six". The second: "Accept, rewrite test". All three are in `rulings.md` |

G1's second complaint, that "that loss" pointed the reader at the dead-context bullet when the measured loss is the other one, is also answered: the sentence now names both and cites §3 for the one the evidence shows.

§1 no longer says anything §3 or §5 takes back.

## 2. Every residual row, read again

I read all rows in `r1-*.md`, `r2-*.md` and `r3-*.md`: K3–K6, K8, A2–A9, D2–D9, F1–F4, G2, G3. None shows a wrong direction or a false statement at `17fd874e`. I promote none.

The two new to me this round:

- **G2** (§3.1's first condition, read literally, is met vacuously by an item with no parent, such as the accepting item). I looked at this one hardest, because losing the accepting item would change a verdict. It stays residual: "refused it into every parent" presupposes a refusal, the prototype requires one (`refusedAny`), and no verdict moved in any run reported. It is a definition edge for the implementing issue, which should state "refused into at least one parent, advanced none" and pin that the start item survives. It extends K5.
- **G3** ("Keep it in the dedup map" names a map small sets do not have). Residual. It is the third place the decision half-states when the prune runs, with A7 and D8. The property is what §3 should keep; the mechanism is the issue's.

Unchanged from round 3: D2, D3 and A9 (exit and stops) are decision content but not blocking under the test, and F3's caution stands, that a count of extra-reading inputs must be reported and not failed on. A2, A3 and D7 (which V2 clauses stop describing the chart) still go to refinement's doc-first step.

## 3. New

None.

## Blocking findings

None held, none promoted.
