# r3 — architecture (prefix A)

**Recommendation: accept.** I hold no blocking finding and promote none. One new residual (A11). I correct my own A10.

**Revision assessed:** `9facd5cf` (branch `docs/prune-assess-r1-repair`), read as `git diff 2cdfc234 9facd5cf` on top of my earlier readings. The diff changes two sentences in the plan (2 insertions, 2 deletions) and nothing else, as the brief says.

Not run: any test or timing. No code changed.

## 1. K2 and K7 — I agree the edit answers both

They are direction's to release; this is my view only.

**K7 (§1).** The paragraph now says the walk does two jobs, names the second ("an alternative completed only under a context whose parent chain died, which no recognizer judgement records"), and says the decision gives it up with §5 recording the ruled loss. That matches `bycontext.go`'s own doc as direction quoted it, and §1 no longer contradicts §5.

**K2 (§3.1).** The paragraph now:
- scopes "final at completion" to `Chart.Sets`;
- limits "only predicted items have `origin == pos`" to a node's own builder, which is where K's probe found none and showed the case cannot occur;
- says which probe never fired: the one in the prototype's same-set prune branch. That removes the clash with K's 35,986;
- states that other builders, the slipper's closure among them, do complete kernel items with `origin == pos`, none refused in the corpus run.

Each clause matches K's round-1 evidence. I see nothing in the new text that is false.

## 2. Every residual row, read again

I read all rows in `r1-*.md` and `r2-*.md`: K3–K6, K8, A2–A10, D2–D9, F1–F4. None shows a wrong direction or a false statement in the subject at `9facd5cf`. I promote none.

Rows where round 2 changed what I think:

| Row | Change |
|---|---|
| A4, D4(a) | Settled by K: exactly six differentials fail on the prototype, named by symbol. The "two" in my A4 came from `cst-check.md`, which did not run the whole tree (K8) |
| A10 | Corrected below |
| D2, D3, A9 | Unchanged: decision content, not blocking under the test. F3 is right that a failing criterion on the count of extra-reading inputs would be the bound perigrin declined ("Perl's parse present, no bound"); it must be a reported figure |
| A2, A3, D7 | Unchanged. Still a header line I would rather see in the decision. Two edits have now passed without it, so it goes to refinement's doc-first step with the README header, which already lists what each later decision supersedes |
| A7, D8 | Narrowed, not gone. §3.1 still says "final at completion" while the prototype prunes at set close and §6.3 leaves the choice open. With the new scoping the property is stated correctly; the timing is the implementing issue's |

**A10, corrected.** I inferred from K's counts that the per-parent records do most of the work and the prune little. fresh2 measured it (F1): with the walk deleted and the prune off, 591 of 15,000 seed-44 forests differ from V1's; with the prune on, 3. So the prune is what holds the extras near zero. My inference was wrong; the remedy stands and is the same as F1's. Treat A10 as merged into F1.

## 3. New

### A11 — RESIDUAL — §1's new sentence overstates by a word
- **Where:** §1, "This decision moves the first job into recognition and gives up the second."
- **Evidence:** §3's last paragraph: a rule refused in a state that can still shift leaves a live item, and Build may attach it (rule 168, state 50). K counted 19,245 such completions against 2,251 pruned; three corpus files and three seed-44 sentences show the extra alternative.
- **Grounds:** the first job is moved for dead items and given up, as a counted cost, for refused rules in live states. §3 says so two paragraphs later and perigrin's "Same as the six" covers that mechanism, so the document does not mislead. This is a sharper sentence, not a false claim.
- **Remedy:** refinement's README text says "for items the prune removes" where it describes what recognition now does. No edit to the decision needed.

## Blocking findings

None held, none promoted.
