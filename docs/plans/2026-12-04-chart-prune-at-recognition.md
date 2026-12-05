# Chart: prune dead completions at recognition, retire Build's context walk

**Status:** accepted, 2026-12-05. crochet:assess reached a fixed point at round 4: all six participants recommended accept, and no blocking finding was held or raised. The minute is `docs/assessments/chart-prune-at-recognition.md`.

**Follows:** `2026-11-25-chart-precedence-v2-design.md` (V2), delivered as milestone chart-perly-w4.

**Evidence:** `docs/assessments/chart-prune-at-recognition/`:
- `prototype.diff.gz`, the prototype, gzipped so the commit hooks keep it byte for byte;
- `cst-check.md`, the check of what survives resolve.

The timing, `Expected` and full-suite figures below come from the second prototype run.

## 1. Problem

V2 judges precedence in the recognizer. When the reduce side refuses a completion into every parent, the item stays in its set, and a rule-level refusal record (`Chart.RuleRefused`) sits beside the sets. `forest.Build` then runs a second pass over the forest it has just built: `(*builder).byContext` in `forest/bycontext.go`. That pass walks every reachable (node, context) pair and drops the alternatives the recognizer had already ruled out.

A profile over the 2211-file ratchet aggregate measured the walk:

| What the profile found | Value |
|---|---|
| Nodes the walk reaches | 98% |
| Alternatives the walk visits | 99% |
| Alternatives it drops | 452, in 55 files |
| Drops caused by `RuleRefused` | all 452 |
| Its share of Build's CPU | 56% |
| Build per aggregate pass, V1 → V2 | 463 ms → 1030 ms |

After issue `01a21db4-4792` removed the walk's hash map, the forest stage still read about 1.13 in RD units, against V1's 0.67. It is the largest stage in the chart pipeline.

The walk does two jobs. It drops the alternatives of a rule the recognizer refused into every parent, which the recognizer already knows at completion. It also drops an alternative completed only under a context whose parent chain died, which no recognizer judgement records. This decision moves the first job into recognition only where the refused rule leaves a dead item, and gives up the rest: a rule refused in a state that can still shift stays as an extra alternative (§3), and a dead context's alternative stays too (§5). Both are a cost under §2, and §5 records each as ruled.

## 2. The rule this decision is judged by

perigrin ruled on 2026-11-28; the ruling is recorded in `docs/assessments/chart-precedence-v2/rulings.md` and in `internal/chart/README.md`, "What a difference means".

- The arbiter of a parse is perl's own parse, not V1's forest and not recursive descent's CST.
- Perl commits to one parse and the chart keeps a forest. So a reading perl would not make is not a defect: **perl's own parse must be among the chart's readings**.
- The number of readings is a cost, not a correctness rule. It is tracked by keys such as `readings-collapsed`.

V2's §7 made forest equality with V1 a stop. That stop bound V2's milestone. It does not bind this decision.

## 3. Decision

1. **Prune dead completions during recognition.** A completed item is dead when all three hold:
   - the reduce side refused it into every parent that predicted it under its context;
   - it advanced no parent;
   - its state has no transitions.

   Remove it from its set's item list before the set is interned or cached. Keep it in the dedup map, so that it is never added or processed again.
   - This adds no item fact. Removing an item records nothing on it, so V2 §7's canonical-spine-top rule holds.
   - Pruning is final at completion, for the sets the chart keeps (`Chart.Sets`). In a node's own builder, the only items whose origin is the node are predicted ones, and those are never judged: a probe that panicked in the prototype's same-set prune branch never fired, over the corpus or over perl.git. Other builders, such as the slipper's zero-width `;` closure, do complete kernel items with `origin == pos`; none of those was refused in the corpus run.
2. **Delete the walk.** Remove `forest/bycontext.go`, `Chart.RuleRefused` and its record, and the accessors that only the walk used (`Predicts`, `LeoLinkContext`).
3. **Keep the per-parent refusal records.** These cover an item refused into some parents but not others, and `alt` already reads them inline.

An item here is a whole LR(0) state, not one dotted rule. So a rule refused in a state that can still shift leaves a live item. Build may then attach that rule, as an extra alternative. The best-known case is `listexpr ::= term`, rule 168, in state 50. Under §2 that is a cost, not a defect, and §4 measures it.

## 4. Evidence from the prototype

All timings come from a single session. They are rough figures, not the quiet interleaved verdict protocol.

| Measure | pu 3671ebda | Prototype | Change |
|---|---|---|---|
| `speed-ratio-aggregate-longlived` | 3.2241 | 2.7085 | −16.0% |
| `speed-ratio-std5k-longlived` | 2.8931 | 2.2565 | −22.0% |
| `speed-stage-forest-aggregate-longlived` | 1.1393 | 0.6297 | −44.7% |
| `speed-stage-recognize-aggregate-longlived` | 0.8839 | 0.8644 | within noise |
| Build, ms per aggregate pass (harness median) | 750.8 | 429.8 | −42.8% |
| `alloc-per-token-forest` | 0.078 | 0.062 | −20.5% |
| `TestBuildAllocsPerTokenBoundedJudged` | 0.4292 | 0.3449 | −19.6% |

These did not change:
- every non-timing ratchet key except `items-per-token` (4.408 → 4.399), including `oracle-wrong` 0, `readings-collapsed` 835 and every acceptance key;
- the oracle facts (`SubjectFacts`), on every input;
- `Expected`, which gave byte-identical output at 933,582 nodes over 3,323 files;
- every cost bound, apart from Build's allocations, which improved;
- the resolved-forest and forest digests.

Readings, summed over 2,501 files: 633,017 → 633,019.
- Only two inputs keep extra readings after resolve: `T1/print_indirect_method_postfix.t` and seed-44 #1852.
- Each is a strict superset of the base readings, so perl's parse is still among them.
- Before resolve, the forest differs on 6 inputs: 3 corpus files and 3 seed-44 sentences.

Under §2, the prototype shows **no real regression**.

## 5. Tests this changes

perigrin ruled on each of these: the first two on 2026-11-28, the last two on 2026-12-05.

- **The six V1-equality differentials** require the judged forest to equal V1's: the corpus, judged-recognizer, generated-sentence, chain-sentence and precedence-reference comparisons. Ruling: **"Superset + perl present"**. Each one becomes a check of three things:
  - every V1 alternative is present;
  - perl's reading survives;
  - the extra alternatives are counted and reported, not failed on.
- **`TestBuildDropsAlternativeOfDeadContext`.** Without the walk, Build keeps an alternative that is valid only under a dead context. This was seen only on a toy grammar. Ruling: **"Accept, rewrite test"**. The rewritten test shows the alternative is now kept, and that it never removes the reading perl makes.
- **`TestBuildReadsNoRefusedRule`.** Its toy half fails for the same reason as the six differentials: a refused rule sits in a state that can still shift (`E PLUS NUM .` beside `E PLUS NUM . TIMES NUM`). Ruling: **"Same as the six"**. It is rewritten to the same superset check. Its perly half already passes, because the refused item there is pruned.
- **`set-digest.golden`** is regenerated, because the sets lose their dead items by design. The golden's own comment forbids regenerating it to make a change pass. Ruling: **"Regenerate, with reason"**. It is committed in the same commit as the prune and its tests (per "Test + golden together"), and the commit message gives the reason. The no-precedence golden does not move.

## 6. Required before production

1. **README first.** Describe the prune and why it is sound. Remove `byContext` and `RuleRefused` from the forest section.
2. **An explicit guard, pinned by a test:** pruning removes only states that a completion produced, never a scanned seed. `Expected` re-seeds from scanned kernels, so this is what keeps it unchanged. The prototype pruned 7,227 items, and none fell outside `judge.completed`. The guard makes that a rule, not an observation.
3. **The same-set case.** Either assert that it cannot occur, or defer its prune to set close.
4. Remove the prototype's diagnostic counters.
5. Optionally tighten `buildAllocsPerTokenBound` from 0.43, keeping stated headroom.
6. **A quiet, interleaved B A B A B A speed reading** before the speed claim is recorded as met.

## 7. Out of scope

- **Folding context pairing into Build's top-down search.** That would restore dead-context dropping without a post-pass. It is not needed under §2.
- **Deforestation, and a CST built directly for deterministic spans.** The ambiguity probe found about 2% of nodes ambiguous, and 71% of ambiguous regions one token wide. That makes the idea plausible, but it is a separate decision.
- **Token classes for string, heredoc and readline**, which is issue `01a2200c-112e`.
