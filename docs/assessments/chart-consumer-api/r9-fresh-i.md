# Confirmation round (9), fresh participant I

**Revision read:** `ac3e083b`. I read only `git diff 779af97f ac3e083b -- docs/plans/`.

**Recommendation: accept.** I release I2 and raise no new blocking finding.

## I2: released

The three places that disagreed now say one thing:
- **§5.2:** "What the loader cannot detect is taken as absent … No reading rests on an undetected fact."
- **§5.2a:** "What the loader cannot say is taken as absent": a diagnostic at its source, and `resolve` settles every "maybe" there as if that source brings nothing undetected.
- **§8:** "Every `fs.Maybe` a `use` leaves is settled there: by the loader's tags, or as absent."

Nothing is left for `infer` to choose on a fact a `use` brings. The anti-goal now says the same thing.

## Checked in this diff

- **L1's evidence holds.** On perl 5.42.0, `Foo::Bar->new; sub Foo::Bar {1} Foo::Bar->new;` deparses to `'Foo::Bar'->new` and then `Foo::Bar()->new`.
- **The shortcut A lifts exists.** It is in `internal/chart/forest/resolve.go` (`lookup`): "a qualified name neither the file nor its imports declare keeps every reading; upgrade when parse exports the subs each loaded package defines." Tagging every sub a module defines is exactly that upgrade.
- **The orchestrator's extension is coherent.** Applying "taken as absent" to the other undetectable sources (an untaggable `import`, a run-time argument, a string `eval`, a call through a variable, a source filter) follows from the same ruling, and the design labels it as the orchestrator's reading.

## Residuals

- **I-R8: withdrawn.** No site is "unsettled together" any more, so there is no clash with G8 to resolve.
- **I-R9, new (§5.2a):** "brings nothing undetected" leaves one point unstated. The `use` line's own explicit import list (`use Unreadable qw(foo)`) is itself parsed and detectable, so is `foo` declared or taken as absent? The same question applies to an import the loader sees with `PrototypeKnown` false (`lookup` returns `unknown` today): is the prototype taken as none, making `foo` a list operator? Both readings fit the ruling. A's refinement should pick one and cover it with a test. Under "absent", `use strict` turns every such bare call into a "Bareword not allowed" report, next to the diagnostic at the `use`.
- **I-R7: stands, and is sharper.** §5.2's cost paragraph still cites 2,275 chalk sites "which §5.2a's tags barely reduce". Once every module's subs are tagged and the shortcut on qualified names is lifted, the class-name kinds (812 and 613 sites) are settled in `resolve`. The figure overstates the exposure; re-measure it at A's start.
- **Unchanged:** I-R1 to I-R4, I-R6 and F10.

## What I did not examine

- Anything outside the diff.
- The ledger's Round 8 text.
