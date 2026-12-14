# Round 8, participant G (fresh reader, resumed)

**Revision read:** `779af97f`. I read the change since `52a18bb4` (`git diff 52a18bb4 779af97f -- docs/plans/`) and the Round 7 section of the ledger. I then grepped the full document at `779af97f` for every remaining place that has `infer` choose, or that sends "maybe" readings to `infer`.

## Recommendation: modify (one sentence)

I hold one blocking finding. It is a stale sentence in §8 that K1's answer did not reach.

## Blocking

### G8-1. §8 still has `infer` choosing a "maybe" feature, which §5.2 now forbids. (blocking; §8 against §5.2)

- §5.2 (new, from perigrin's K1 ruling) says: "**`infer` never chooses a fact.** … Where the loader cannot detect a fact (§5.2a's 'maybe' list), that is reported as a diagnostic at the `use`, and the sites resting on it are unsettled together, as one unknown; neither a type error nor any other site picks a value for it."
- §8, "The chart's `resolve` stays" (line 195 at `779af97f`), still says: "Where `resolve` cannot tell (`fs.Maybe`: a feature an import may have turned on), it keeps both, and **`infer` chooses**."

**Why a builder would build the wrong thing.** Read literally, §8 tells the builder to have `infer` choose, site by site, whether a "maybe" feature is on. That is exactly the per-node choice K1 showed perl cannot produce:
- `use Unread; sub f :prototype($) ($x) {$x} sub g ($;$) {shift}` is accepted per node.
- perl 5.42.0 refuses it with signatures both on and off.

perigrin ruled that out. §8 is the orchestrator's own list of calls, which a builder reads as decided.

**Fix.** Make §8's clause say: "…it keeps both, and the sites resting on that feature are unsettled together, with a diagnostic at the `use` (§5.2)". §8 also wrongly calls `fs.Maybe` "a feature an import may have turned on". Since round 5 it is two-way, so the fix should change that to "on or off".

**Same edit, not a separate hold.** The next §5.2 bullet, "At a node with several readings left after `resolve`, `infer` types each reading … a type error … rules it out", reads literally as covering an unsettled-fact site too. The K1 bullet above it exempts such sites ("neither a type error nor any other site picks a value"), and the more specific rule wins, so a careful reader reconciles them. Opening that bullet with "Apart from sites resting on an undetected fact," would remove the need to reconcile. §5.2a's "Those keep both readings and reach `infer`" is compatible as it stands: they do reach `infer`, as unsettled.

## Checked and holding

- **J9 (G5).** The known-miss list now governs every test that reads the perl-written goldens.
  - The tests G5 names exist: `TestCheckCommandOnLoweredTree` (`internal/psc/check_command_test.go:242`), `TestLSPDiagnosticsMatchGolden` (`internal/psc/lsp_inference_test.go:215`), and the `calls/imported_block.pl` pin (`check_command_test.go:460`).
  - "Skips a listed miss and fails if it starts matching" mirrors the infer ratchet's two-way check.
  - This closes the dead end J9 found and is consistent with round 7's split.
- **K1 (§5.2) against the rest.**
  - **§5.2a** detects facts by parsing the `use` line and loading the module, and settles them in `resolve` "once per fact". That matches §5.2a's tags settled in `resolve` and M1a §4.2's "nothing injected mid-lex".
  - **The anti-goal on silent choice** is strengthened, not strained.
  - **The goal line** "`infer` chooses each reading" still holds: `infer` chooses among readings left after `resolve`, not among facts.

## Residual

- **G8-R1 (K1 against G8).** For sites unsettled together under one unknown fact, the design does not say whether each site is also a G8 diagnostic, as G8's "every node where the surviving readings disagree" reads, or only the one diagnostic at the `use`, as "as one unknown" suggests. A's refinement should settle it. One diagnostic plus a mark on each site seems to be the intent.
- **G8-R2 (K1 against G1a).** Sites left unsettled by an undetected fact keep no reading, so G1a should exclude them, as it should G8 nodes (F11/G6).

## What I did not examine

- I ran no tests.
- I did not re-read sections untouched by the change, beyond grepping them for `infer` choosing and for "maybe".
