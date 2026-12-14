# Round 8, participant A (architecture lens): chart-consumer-api

**What I read.** Revision `779af97f`. I started from `git diff 52a18bb4 779af97f -- docs/plans/`, then read §5.2, §5.2a, §5.1, G8 and §8 at that revision.

**Recommendation: modify.** I hold one blocking finding, A18. The fix is about three clauses.

## J9 (G5): the known-miss list now governs every test that reads the perl goldens

This holds. G5 now names every test that reads the `lowered` goldens:

- the infer ratchet;
- `TestCheckCommandOnLoweredTree`;
- `TestLSPDiagnosticsMatchGolden`;
- the `calls/imported_block.pl` pin.

Each one skips a listed miss and fails if that miss starts matching. So the claim that the list is "the one way that list may shrink" now covers every reader of those goldens.

It agrees with "Keep, report the misses" and with "Test + golden together". My R8 (a lowered fixture that gains a G8 diagnostic) stays a residual for A's refinement.

## K1 (§5.2): "`infer` never chooses a fact"

The new bullet applies perigrin's ruling as worded. A fact a `use` brings is detected and settled in `resolve`, once per fact. A fact the loader cannot detect becomes a diagnostic at the `use`, and the sites that rest on it are "unsettled together, as one unknown; neither a type error nor any other site picks a value for it."

**How it fits "Type errors too".** The two rulings fit together. "Type errors too" still governs readings that rest on no fact from a `use`. The K1 ruling takes away its reach over facts a `use` brings. That narrows the territory of the earlier ruling without contradicting it. The cost paragraph's figure of 2,275 sites now overstates what reaches the type-error rule, but that is wording (K-R3).

The bullet was not carried through to the rest of the design. Three places still contradict it, which is A18.

### A18. Blocking: §8, §5.2's next bullet and G8 still let `infer` choose, or leave the case unclassified

1. **§8, "The chart's `resolve` stays"** (line 195), is unchanged. It says: "Where `resolve` cannot tell (`fs.Maybe`: a feature an import may have turned on), it keeps both, **and `infer` chooses**."

   That is exactly the case the new bullet forbids. A feature that an unreadable import may have turned on is a fact a `use` brings, and the loader could not detect it.

   A builder who reads §8, the orchestrator's list of calls, would build `infer` to choose at `fs.Maybe` sites. That is the per-node choice K1 showed lets combinations through that perl refuses: K's example is accepted by the chart and reported clean, while perl 5.42.0 refuses it.

2. **§5.2's next bullet** applies type errors "At a node with several readings left after `resolve`". A site that rests on an undetected fact is still a node with several readings after `resolve`, so a literal reading lets a type error rule a reading out there. That is the move the new bullet forbids two lines earlier.

   §5.2a's "Maybe" bullet ("Those keep both readings and reach `infer`") is true but silent on what `infer` may do with them.

3. **G8 and §5.1 do not classify the unsettled sites.**
   - G8 demands a diagnostic "naming the site" at every node whose survivors disagree. The new bullet reports one diagnostic at the `use` for all the sites together.
   - §5.1's CST holds "none only at a G8 node", which is a third kind of reading-less node.

   A builder has to choose between one diagnostic per site and one per `use`, and between typing the node as the join and leaving it opaque.

**Fix.**
- §8: "it keeps both, and the sites resting on it are unsettled together (§5.2); `infer` does not choose."
- §5.2's type-error bullet: "left after `resolve` that rest on no undetected fact".
- G8 or §5.2: say whether an unsettled-together site is a G8 node, with the diagnostic at the `use` naming its sites and each site typed as the join, so that §5.1's "none only at a G8 node" stays true.

## Residuals

The Round 7 rows are all A's refinement, and I promote none:

- R8
- R12a / R12b
- P19 / F15 / J-R10
- F16
- J-R11
- K-R1 to K-R3

**A new one, R9.** The goal line in §3, "`infer` chooses each reading", now overstates. `infer` chooses only among readings that rest on no fact from a `use`. It is wording.

## What I did not re-examine

- §2 and the evidence.
- The perl behaviour in K1's example, which is K's and is recorded in the ledger.
- Everything else unchanged since round 7.

I ran no tests.
