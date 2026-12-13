# Round 8, participant H: chart-consumer-api

**Revision read:** `779af97f`. I read `git diff 52a18bb4 779af97f -- docs/plans/` and the ledger's Round 7 section. I then searched the whole design for every statement about who chooses a reading.

## Recommendation: modify

There is one blocking finding, H2, and it is a one-line fix. With it fixed, I would accept.

## J9 (G5): holds

The known-miss list now governs the infer ratchet and the three `psc` readers of those goldens:
- `TestCheckCommandOnLoweredTree`;
- `TestLSPDiagnosticsMatchGolden`;
- the `calls/imported_block.pl` pin.

Each reader skips a listed miss and fails if the miss starts matching. That closes the dead end J9 found, and it agrees with the rest of G5.

## Blocking

### H2: §8 still says `infer` chooses where `resolve` cannot tell, which contradicts the new §5.2 bullet (K1's ruling)

**The new §5.2 bullet (line 125):**
- "`infer` never chooses a fact";
- where the loader cannot detect a fact, "that is reported as a diagnostic at the `use`, and the sites resting on it are unsettled together … neither a type error nor any other site picks a value for it."

**§8, "The chart's `resolve` stays" (line 195), is unchanged:** "Where `resolve` cannot tell (`fs.Maybe`: a feature an import may have turned on), it keeps both, and `infer` chooses."

`fs.Maybe` is exactly a fact a `use` brings that the loader could not detect. So the two sentences give opposite instructions for the same case.

**Why a builder would build the wrong thing.** A builder working from §8, or from the anti-goal (line 174), which still permits a choice "by a declared fact, or a type error", would let type errors pick a feature's value one site at a time. That is the per-node choice K1 showed perl cannot produce: `use Unread; sub f :prototype($) ($x) {$x} sub g ($;$) {shift}` would be reported clean. perigrin has ruled it out ("we aren't guessing").

**Fix (§8, line 195).** Replace "it keeps both, and `infer` chooses" with: "it keeps both; `infer` does not choose: the undetected fact is a diagnostic at the `use`, and the sites resting on it are unsettled together (§5.2)."

Optionally, in the anti-goal (line 174), add "never for a fact a `use` brings" after "as ruled".

## Residuals (refinement or wording; none is blocking)

- **H-R10 (§5.2, "The cost of 'type errors too'", line 130).** The paragraph still sizes the cost as 2,275 chalk sites "which §5.2a's tags barely reduce". Under K1's ruling, most of those sites rest on a fact: whether a name is a sub, or a feature. Those are now settled in `resolve` or left unsettled, and no type error decides them. The cost now covers only ambiguities that rest on no fact, such as the `UNIOP term | termbinop` kind and the chart's own extras. Reword it, and re-measure at A's start alongside K-R3.
- **H-R11 (§1, line 19; §3 goal, line 53).** "What a name is, its prototype" is given as something inference decides, and the goal says "`infer` chooses each reading". That is now true only of readings that rest on no fact. This is intent wording; it should say that facts are `resolve`'s.
- **H-R12 (§5.2 against G8).** The design does not say how a site resting on an undetected fact relates to G8. Is that site also a G8 diagnostic of its own, or only covered by the one diagnostic at the `use`? Is its CST node "unsettled" in the G8 sense? A's refinement should settle this, so that one unknown fact gives one diagnostic and not one per site.
- **H-R13 (§5.2, "sites resting on it").** An unreadable module may define any sub in any package. So the sites that rest on that module are every name the loader cannot place, not just the module's tagged exports. A's refinement should say how `resolve` attributes such a site to a `use`.

## What I did not examine

- Anything outside this diff, the ledger's Round 7 section, and the design's statements about who chooses a reading.
- I ran no probes.
