# Round 8, fresh participant I

**Revision read:** `779af97f`. I started from `git diff 52a18bb4 779af97f -- docs/plans/`. Two answers changed the design: J9 in G5 (§3), and K1 in §5.2.

**Recommendation: modify.** There is one blocking finding. Two sentences fix it: §8's last bullet and the end of §5.2a's "maybe" bullet still say the K1 ruling's opposite.

## J9: holds

G5 names the tests that read the perl-recorded goldens, and each one exists as named:
- `TestCheckCommandOnLoweredTree` (`internal/psc/check_command_test.go:242`);
- `TestLSPDiagnosticsMatchGolden` (`internal/psc/lsp_inference_test.go:215`);
- the `calls/imported_block.pl` pin (`check_command_test.go:452`, which reads `matching.txt`);
- the infer ratchet (`internal/infer/golden_test.go`).

No other test file refers to `testdata/lowered`. The rule that each test "skips a listed miss and fails if it starts matching" is the same two-way discipline as the ratchet's. I-R5 from round 7 is answered.

## Blocking

### I2: §8 and the end of §5.2a still have `infer` choosing a fact a `use` may bring, which the K1 ruling forbids

**The new §5.2 bullet** (line 125): "`infer` never chooses a fact. What a `use` brings (hints, exports, whether a name is a sub) is … settled in `resolve` before `infer` runs … Where the loader cannot detect a fact (§5.2a's 'maybe' list), that is reported as a diagnostic at the `use`, and the sites resting on it are unsettled together, as one unknown; neither a type error nor any other site picks a value for it."

**Two passages were not updated:**
- **§8, "The chart's `resolve` stays"** (line 195): "Where `resolve` cannot tell (`fs.Maybe`: a feature an import may have turned on), it keeps both, and `infer` chooses." That is the exact case K1 covers: a feature hint the loader could not detect. §8 says `infer` chooses it; §5.2 says nothing picks a value for it.
- **§5.2a, "'Maybe' is left wherever the loader cannot say"** (line 139) ends: "Those keep both readings and reach `infer`." Read beside §5.2's next bullet, which says `infer` types each reading and rules some out by type error, this sends the "maybe" sites through type-error choosing.

**Why it blocks:** §8 is where a builder looks to see what `resolve` does and what it leaves for `infer`. Followed literally, it produces the per-site, type-error-driven guess perigrin ruled out ("we aren't guessing"). Different sites resting on one undetected `use` could then get different answers, which is what "once per fact" exists to prevent. It is an internal contradiction on the point the last ruling settled.

**Fix:**
- §8: "Where `resolve` cannot tell (`fs.Maybe`: a fact the loader could not detect), it keeps both; the `use` gets a diagnostic, and every site resting on that fact is unsettled together (§5.2). `infer` does not choose it."
- §5.2a: end the bullet with "Those keep both readings, and the sites resting on them reach `infer` unsettled, with a diagnostic at the `use` (§5.2)."

## Residuals

- **I-R7, §5.2 "The cost of 'type errors too'":** the paragraph still sizes the cost at "2,275 sites in 163 of 224 chalk files, which §5.2a's tags barely reduce". After K1, type errors choose only among readings that do not rest on a fact a `use` brings. Whether a name is a sub is now `resolve`'s, or unsettled; that is chalk's kinds 1 and 3, 812 and 613 sites. So the figure overstates the exposure. A should re-measure what is left for type errors to choose and record it beside G1a.
- **I-R8, G8 against K1:** G8 asks for a diagnostic at "every node where the surviving readings disagree", naming the site. K1 asks for one diagnostic at the `use` and unsettles its sites "together, as one unknown". The design does not say whether the `use` diagnostic stands in for per-site G8 diagnostics or comes as well as them, nor whether G1a grades such sites. The likely reading is that the `use` diagnostic stands in. A's refinement should state it, and G8's wording could exempt sites resting on an undetected `use` fact. This is not blocking: either answer satisfies G8 as written, but it decides how noisy the output is.
- **I-R1 to I-R4, I-R6 and F10** stand unchanged. K1 narrows I-R1: whether a `()` sub is a constant still lies outside what `use` detection settles. It also narrows I-R2, since the mixed case is now limited to facts the file itself declares.

## What I did not examine

- Anything beyond the diff and the passages that refer to the "maybe" sites and `infer`'s choice (§3 goal, §5.2, §5.2a, §8).
- The ledger's Round 7 text, beyond the coordinator's summary.
