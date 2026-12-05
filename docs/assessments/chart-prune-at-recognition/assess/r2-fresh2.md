# Round 2, participant fresh2 (prefix F)

**Recommendation: accept.** I hold no blocking finding, promote none, and raise four new residuals (F1 to F4).

**Revision assessed:** `2cdfc234` (branch `docs/prune-assess-r1-repair`), in a detached scratch worktree, with `prototype.diff.gz` applied for the runs below. `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` was set on every test command. The worktree is removed.

## What I ran

- `zcat prototype.diff.gz | git apply` at `2cdfc234`: applies cleanly.
- `go test -count=1 ./internal/chart/forest -run 'TestForestEqualityJudgedRecognizer$|TestBuildReadsNoRefusedRule$|TestForestEqualityGeneratedSentences$'`, twice:
  - on the prototype as committed;
  - on the prototype with the one call `b.prune()` replaced by `b.dead = b.dead[:0]`, so the walk is deleted and nothing is pruned.
- `git zhi issue show 01a2200c-112e`.

| Population | Prototype | Prototype, prune off |
|---|---|---|
| seed 4 (20,083 sentences), forests differing from V1's | 0 | 9 |
| seed 44 (15,000 sentences), forests differing from V1's | 3 | 591 |

The three seed-44 differences on the prototype are the ones `cst-check.md` names, each an extra rule-168 alternative beside rule 166.

## The D1 = A1 = K1 edit

I did not raise it, so I cannot release it. On my reading the edit answers it:
- `rulings.md` now has "2026-12-05: the prune proposal's remaining test changes", with both quotes.
- §5 attributes each of its four bullets to a ruling, and the quoted words match the record.
- `git diff 2992548e 2cdfc234` touches nothing else.

## Axis 1: codebase

Aligned. I checked the three places a stored set is read after it closes, looking for a reader that needs a dead item.

- **Later sets.** `(*builder).complete` reads an origin set through `awaiting` and `goTo`. Both select items with a transition on the completed symbol. A dead item has no transitions.
- **The slipper.** `(*Recognizer).semiAt` seeds only from items for which `semiShift` finds a transition on `;`. It does not complete the set's stored items again under the inserted `;`. So an item refused under the real lookahead is not one the slipper could have revived.
- **The refusal records.** `(*builder).settled` scans `b.items` to drop a parent record that another rule allowed. The prototype calls `prune` after `settled`, so `settled` still sees the dead items. The order matters and the prototype has it right.

## Axis 2: architecture

Aligned. I agree with round 1's reading: `recognize.Item` is untouched, the refusal record loses a field, and the 2026-11-28 ruling scopes V2's §7 stop to its closed milestone.

## Axis 3: direction

Aligned. The three questions the dispatch put to me:

### Can pruning lose perl's reading, not only add one?

I found no case, and I looked for four.

1. **A dead item whose rule another parent could still use.** Build pairs a child node with a parent, not with a rule. If item A (rule r1) is refused into parent P and item B (rule r2, same LHS, same span) is allowed, `settled` drops P's record. At pu nothing then removes r1's alternative under P, unless A's refusal was rule-level. With the prune, A is gone. So here the prune removes an alternative the judge refused, which V1 does not have. That is a reading fewer, and not perl's.
2. **A second LHS on the dead item.** An LHS the lookahead skips counts as neither refused nor advanced (K5). The skip tests `follow[lhs]`, which is per LHS, so every other state reducing that LHS is skipped too. Nothing could have paired with it.
3. **The slipper**, above.
4. **A second derivation re-adding the item.** The judge's verdict reads the state, the LHS index, the follow set, the lookahead and the parent state. None depends on the child's derivation, so the same item gets the same verdict.

A loss would show as a V1 alternative missing. On the prototype no differential reports one. That check is what the "Superset + perl present" ruling keeps, so a loss stays detectable after the change.

The judge being wrong about perl is not a prune question: at pu a refused completion already advances no parent.

### Could the speed claim fail the quiet protocol?

I do not think so, and I took no timing.

- The saving is a deleted pass, not a tuned one. `speed-stage-recognize-aggregate-longlived` is within noise, so the prune itself buys no speed and costs none in that mode.
- The margin is −16% on the headline key. The record's between-session spread on one commit is about 3.5% (before-minimums 3.2143 and 3.3255, per D).
- One gap, F4: §4 reports only long-lived keys.

### Does it conflict with `01a2200c-112e`?

Not in direction. That issue changes token classes in the lexer and the grammar's terminal membership. The prune acts on the judge's reduce verdicts. Neither needs the other. Two interactions are real, D5 and F2.

## Every residual row, read

None promoted. "Stands" means I agree it is residual and worth carrying.

| Row | Reading |
|---|---|
| K2 | Stands. Not promoted: read as "items of a set in `Chart.Sets`", the sentence is true. The slipper's closure sits beside the set and its builder has no judge, so nothing there is refused. It needs its scope written. |
| K3 | Stands. |
| K4 | Stands. |
| K5 | Stands. See case 2 above for why the per-LHS form is safe. |
| K6 | Stands. |
| K7 | Stands. §1's "only" is loose, and §5 owns the lost second job. |
| A2, D7 | Stands. One header line. The ruling already permits it. |
| A3 | Stands. |
| A4, D4 | Stands. D4's can-it-fail tests for the superset mode matter more after F1. |
| A5 | Stands. |
| A6 | Stands. |
| A7, D8 | Stands. The prototype prunes at set close. |
| A8 | Stands. |
| A9, D2 | See below. Not promoted. |
| D3 | Not promoted, but strengthened by F1. |
| D5 | Stands. See F2. |
| D6 | Stands. A profile share of 56% and a wall-time cut of 42.8% do not contradict each other. |
| D9 | Stands. |

### D2, D3 and A9: direction or implementation?

- **The exit is direction.** It says what the decision claims, so it is not an implementation detail.
- **The stops are governance of the delivery.** They are neither.
- **Neither is blocking under the brief's test.** Nothing the subject says is false, and the direction does not fail without them. The ruled exit form already exists ("Relative only": after-median below before-minimum), so refinement can carry it onto the milestone without a new ruling. A different threshold would be perigrin's to rule.
- **D3 is a missing key.** The test names a missing test as residual.

I agree with D that refinement should not start without them.

## New findings

### F1. RESIDUAL. The decision does not show what the prune buys apart from deleting the walk.

- **Where:** §3 and §4.
- **Evidence:** the table under "What I ran". With the walk deleted and the prune off, 591 of 15,000 seed-44 forests and 9 of 20,083 seed-4 forests differ from V1's. With the prune on, 3 and 0.
- **Grounds:** the speed comes from deleting the walk. The prune is what keeps the extra alternatives near zero. §4 measures the two together, so a reader cannot see that. Once the six differentials stop failing on extras, a prune that silently stops firing moves 3 to 591 and no gate fails, except the single perly case in `TestBuildReadsNoRefusedRule`.
- **Remedy:** state the two figures in §4. In refinement, give D3's reported key a paired check that can fail: the prune switched off must raise the count.

### F2. RESIDUAL. The prune changes what a criterion of `01a2200c-112e` means.

- **Where:** §7, third bullet; the issue's negative scenario "Every forest-equality differential and `make test` pass".
- **Evidence:** the issue was refined while those differentials were strict equality. After this decision six of them count extras and do not fail on them.
- **Grounds:** if the prune lands first, the token-class change could add alternatives over V1 and still pass its own criterion. D5 covers the goldens and the timing base, not this.
- **Remedy:** refinement names the order (I agree with D: prune first). It adds to that issue's "only these keys may move" list the key that counts extras.

### F3. RESIDUAL. One of D2's suggested stops would be the bound perigrin declined.

- **Where:** D2's remedy, "the count of inputs with post-resolve extra readings exceeding the two known".
- **Evidence:** `rulings.md`, 2026-11-28: "Perl's parse present, no bound", and "Extra alternatives are counted and reported, not failed on."
- **Grounds:** written as a failing criterion, that stop is a bound on readings.
- **Remedy:** refinement writes it as a reported figure that goes to perigrin when it moves, not as a criterion that fails.

### F4. RESIDUAL. §4 reports no key where the cache is off.

- **Where:** §4's table.
- **Evidence:** `cmd/ratchet/speed.go` also measures `speed-ratio-aggregate-perfile`. On a long-lived recognizer a cached node runs no completion (K3), so the prune's bookkeeping in `complete` is mostly unseen by the keys §4 lists.
- **Grounds:** I expect the cost to be negligible: two booleans and one branch per completed item. It is unmeasured.
- **Remedy:** the quiet reading of §6.6 reports the per-file key and the recognize stage beside the headline key.

## Blocking findings

None.

## Not checked

- Any timing figure.
- `make test`, `make chart-ratchet`, and the corpus and perl.git legs of the differentials. I ran three tests in `internal/chart/forest` only.
- What perl itself does with the two inputs that keep extra readings.
- How `01a2200c-112e` moves the count of extras. That needs the issue implemented.
