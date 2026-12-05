<!-- ABOUTME: Minute of the crochet:assess session on pruning dead completions at recognition and retiring Build's context walk. -->
<!-- ABOUTME: Covers rounds 1 to 4 and revisions 2992548e to 17fd874e, ending in a fixed point at round 4: outcome, blocking findings and repairs, rulings, and the residual list for refinement. -->

## Assessment: Chart: prune dead completions at recognition, retire Build's context walk

**Recommendation: accept**, at revision `17fd874e`. This is the fixed point of round 4: all six participants recommended accept, and no blocking finding was held or raised.

- **Subject:** `docs/plans/2026-12-04-chart-prune-at-recognition.md`
- **Evidence:** `chart-prune-at-recognition/`, which holds the prototype diff and the CST check
- **Briefs and every participant's report, by round:** `chart-prune-at-recognition/assess/`

## The three axes, as the participants found them

1. **Codebase.** Every factual claim about the code and the prototype checked out, once the three corrections below were made. The prototype applies cleanly at the revision assessed: 6 files, +62/−222. Its test results match §4 (codebase, rounds 1–4).
2. **Architecture.** No conflict with the V2 decision, the governing design, or perigrin's rulings.
   - Removing an item records nothing on it, so V2 §7's rule against adding an item fact holds.
   - V2 §7's forest-equality stop bound only V2's milestone, which is closed.

   (architecture, rounds 1–4)
3. **Direction.** This is the right next move: the chart is faster, perl's parse is the arbiter, and the production change is small and net-negative. Nothing needs to be sequenced first. Its interaction with `01a2200c-112e` goes to refinement (direction D5; fresh2 F2).

## Participants

All six ran on `fable`, the model assess calls for.

| Participant | Prefix | Rounds | Final recommendation |
|---|---|---|---|
| codebase | K | 1–4 | accept |
| architecture | A | 1–4 | accept |
| direction (ran `paad:pushback`'s lenses inline; the skill is interactive) | D | 1–4 | accept |
| fresh2 | F | 2–4 | accept |
| fresh3 | G | 3–4 | accept |
| fresh4 | H | 4 | accept |

None of the participants authored the subject. The orchestrator drafted it and the repairs, and holds no view.

## Rounds

| Round | Revision | Recommendations | Blocking raised or promoted | Repair |
|---|---|---|---|---|
| 1 | `2992548e` | 3 × modify | D1 = A1 = K1: §5 claimed rulings for four test changes; the record held two | perigrin ruled on the other two (below). §5 attributes each bullet: `2cdfc234` |
| 2 | `2cdfc234` | 3 accept, 1 modify | Direction promoted K2: §3.1's "only same-set items are predicted ones" is false of the slipper's closure. Direction promoted K7: §1's "the walk exists only because…" ignored its second job | Both sentences scoped and corrected: `9facd5cf` |
| 3 | `9facd5cf` | 4 accept, 1 modify | G1 (codebase's K9 as a residual): §1 said the walk's first job moves into recognition, but §3 gives part of it up | One clause in §1: `17fd874e` |
| 4 | `17fd874e` | **6 × accept** | none | none |

Every repair answered a recorded blocking finding and changed nothing else. The decision grew by four sentences across the session, and none of the repairs added implementation.

## Rulings made during the session

Both are recorded in `docs/assessments/chart-precedence-v2/rulings.md`, dated 2026-12-05.

- **`TestBuildReadsNoRefusedRule`, toy half:** "Same as the six (Recommended)".
- **`set-digest.golden`:** "Regenerate, with reason (Recommended)".

## Residuals for refinement

None of these is blocking. Each is answered where it lands: in an implementing issue, in chain-review, or in the README text that §6.1 requires. The decision is not edited for them. The full text of each is in its participant's report.

**Settle before refinement decomposes:**

- **D2, D3, A9 — exit and stops.** The decision states neither. Direction and architecture class them as decision content that does not meet the blocking test. Refinement must ask perigrin for the exit form, and must not copy V2's by analogy (direction, round 2).
  - F3 and direction's round-3 withdrawal: any stop on the number of inputs with extra readings would reintroduce the bound perigrin declined.
  - D3: the cost the decision accepts, the total number of readings, is tracked by no ratchet key. One is needed if it is to be watched.
- **D5, F2 — sequencing against `01a2200c-112e`** (string-token classes). The prune changes what one of that issue's criteria means.

**Wording and scope**, for the README text §6.1 requires, or for a later supersede:

- **F5, D10, H2:** §1 says a refused rule in a live state "stays as an extra alternative". §3 says "may". The corpus showed 19,245 such refusals and only 3 files with an extra alternative, because the per-parent records stop the rest.
- **A11:** closed by `17fd874e`.
- **G2:** read literally, §3.1's first condition makes the accepting item dead.
- **G3:** "keep it in the dedup map" names a map that small sets do not have.
- **H1:** §6.2's guard is a fourth condition that §3.1 does not state. On perly's tables it is implied.
- **K5:** "dead" is defined per item, but the code judges per (item, LHS).
- **A3:** reconcile §3 with V2 §4.4 and the README.
- **A2, D7:** the header and §2 should say what of V2 this retires: its forest-equality goal and anti-goal.

**Evidence and measurement:**

- **K3, D6, A6, F4:** some figures have no committed evidence or no stated population. Two timing figures do not reconcile. No key is reported with the cache off. A quiet interleaved reading (§6.6) replaces them.
- **F1, A10:** the decision does not separate what the prune buys from what deleting the walk buys.
- **K8:** `cst-check.md` carries two statements the full run does not support. Its 2026-12-04 note covers the "spurious" wording.

**Tests and implementation:**

- **A4, A5, D4:** §5 is the largest piece of work and is specified least:
  - which six differentials, and which comparisons stay strict;
  - the mechanism behind "perl's reading survives";
  - the superset check's design.
- **A8:** §5 omits `TestBuildWalksNodeUnderSecondContext`, whose subject is deleted.
- **K4:** the `Expected` argument names only one of its two closures.
- **K6:** the prune's scope, and the prototype's leftovers.
- **A7, D8:** §6.3 is an implementation note, since the prototype already prunes at set close.
- **D9:** postmortem changes 1 and 2 (a cost criterion and bounds with headroom) are optional here, and refinement should apply them.

**Released:** D1, A1, K1, K2, K7, G1 and K9. A10 was merged into F1, and A11 was closed by its repair.

## Outcome

**Accepted**, at the fixed point of round 4, revision `17fd874e`. Refinement records the acceptance and carries the residuals above.
