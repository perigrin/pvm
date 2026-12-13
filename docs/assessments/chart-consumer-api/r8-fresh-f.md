# Round 8, participant F

**Revision read:** `779af97f`. I read the diff from `52a18bb4` in `docs/plans/` (G5 in §3, and a new first bullet in §5.2) and the ledger's Round 7 section. Then I grepped the whole file at `779af97f` for every sentence that says who chooses at a "maybe" site, and for every test that reads the lowered goldens.

**Recommendation: modify.** I raise one blocking finding, F17: a stale sentence in §8 that contradicts K1's answer. The fix is one clause.

**Held/raised blocking:** F17. **Promoted:** none.

## J9 (G5): holds

- **Every reader is named.** I grepped for tests that read `infer/testdata/lowered`. They are exactly the four G5 names:
  - `internal/infer/golden_test.go`, the ratchet;
  - `internal/psc/check_command_test.go:242`, `TestCheckCommandOnLoweredTree`;
  - the `calls/imported_block.pl` pin at `:452-490`;
  - `internal/psc/lsp_inference_test.go:215`, `TestLSPDiagnosticsMatchGolden`.

  There are no others.
- **"Skips a listed miss and fails if it starts matching"** is the same two-way rule the ratchet already applies, so the four tests agree with each other.
- **It is consistent with G1a** ("reported, not gated") and with the round-7 sentence that perl-recorded goldens are never edited.
- **One related test is outside the list.** `internal/infer/precision_test.go` (`TestInferencePrecision`, with a floor in `TestPrecisionFloorRejectsADrop`) also takes perl as the oracle, by running `precision_corpus.pl` live. It doesn't read the lowered goldens, so J9's sentence rightly leaves it out. But a G1a miss in that corpus lowers a precision floor that has no known-miss route. This is residual F18.

## K1 (§5.2): the new bullet is sound, but one older sentence contradicts it

The new bullet says:
- `infer` never chooses a fact;
- facts a `use` brings are settled in `resolve` once per fact;
- a fact the loader cannot detect is a diagnostic at the `use`, with the sites resting on it unsettled together;
- "neither a type error nor any other site picks a value for it".

It holds with:
- the §5.2 bullet that follows, now "left after `resolve`";
- §5.2a's mechanism, in which `resolve` settles each "maybe";
- the anti-goal against a silent choice;
- perigrin's ruling, quoted verbatim.

It also answers my F14 in the right shape: an unreadable module is now one diagnostic at the `use`, not one G8 diagnostic per signatured sub.

What else K1 had to reach:

### F17: blocking. §8 still says `infer` chooses at a "maybe" site

- **Where:** §8, "The chart's `resolve` stays", at line 195 of `779af97f`: "Where `resolve` cannot tell (`fs.Maybe`: a feature an import may have turned on), it keeps both, and `infer` chooses."
- **Why it contradicts §5.2:** `fs.Maybe` is exactly a fact a `use` brings that the loader could not detect. §5.2 now says `infer` never chooses one, and that no type error picks its value. §8 says `infer` chooses there.
- **Why a builder would build the wrong thing:** §8's sentence is the more specific of the two, and it names the mechanism (`fs.Maybe`). A builder implementing `infer` at those sites from §8 would build per-node choice by type error. That is the behaviour K1's counterexample showed perl refuses, and the behaviour perigrin ruled out: "we aren't guessing".
- **Also stale:** "may have turned on" is one-way. Since round 4, "maybe" runs both ways (§5.2a).
- **Fix:** replace the clause with something like: "it keeps both; the fact is reported at the `use` and the sites resting on it are unsettled together (§5.2); `infer` does not choose".

  In the same pass, §5.2a's "Those keep both readings and reach `infer`" could gain "unsettled, as §5.2 says". On its own that phrase is not wrong, since the readings do reach `infer`.

### Residuals

- **F18:** a G1a miss can lower `TestInferencePrecision`'s floor (perl-observed types, `precision_corpus.pl`), and no known-miss route covers it. → A's refinement: say whether the floor is re-based, or the corpus's sites are listed.
- **F19:** G8's row says every node whose survivors disagree is a diagnostic "naming the site". K1 puts the diagnostic at the `use`, with the sites unsettled together. → A's refinement: say whether an unsettled site also carries a per-site G8 diagnostic, or only a pointer to the `use`.
- **F20 (wording):** §1 still says the reading "often depends on what inference knows: what a name is, its prototype". After K1, where a `use` brings those facts they are `resolve`'s, not inference's. §5.2's cost paragraph (2,275 sites) also overstates what type errors now decide, since K1 removes the use-brought facts from it. This is adjacent to K-R3. → refinement wording.

## Ledger residuals

I read Round 7's rows (R8, R12a, R12b, P19/F15/J-R10, F16, J-R11, K-R1 to K-R3). I promote none. They are A's refinement work or wording.

## What I did not re-examine

- I did not re-read paragraphs unchanged since round 7 beyond the greps above.
- I did not re-probe K1's counterexample on perl.
- I ran no ratchet, oracle or tests.
