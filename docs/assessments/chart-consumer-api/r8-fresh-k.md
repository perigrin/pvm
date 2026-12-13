# Round 8, participant K

**Revision read:** `docs/plans/2026-12-13-chart-consumer-api-design.md` at 779af97f (`git diff 52a18bb4 779af97f -- docs/plans/`: the G5 known-miss sentence, and §5.2's new first bullet "`infer` never chooses a fact"). I also read the ledger's Round 7 section.

**Recommendation: accept.** I release K1 and raise no new blocking findings.

## K1: released

My bar was this: the design has to say what the unit of choice is, so that many sites resting on one unknown cannot get answers perl could never give together. The edit meets it, and more strongly than either option I offered:

- **Facts are settled once.** What a `use` brings (hints, exports, whether a name is a sub) is detected and settled in `resolve`, once per fact, before `infer` runs. Every site that rests on that fact gets the same answer.
- **An undetected fact is never guessed.** It is a diagnostic at the `use`, and the sites resting on it are unsettled together. "Neither a type error nor any other site picks a value for it" closes the route by which a type error at one site chose a value for another.
- **My example is no longer silent.** For `use Unread; sub f :prototype($) ($x) {$x} sub g ($;$) {shift}`, `psc` now reports a diagnostic at `use Unread`, so it does not call the file clean. The chart still accepts a file perl refuses under both values of the hint. That is K-R2's measurement, and it is not a silent analysis.

This rests on perigrin's ruling ("we aren't guessing we need to parse the use line and detect the facts it brings"), and the text follows it.

## Residuals (new)

| id | section | residual | goes to |
|---|---|---|---|
| K-R4 | §5.2, first two bullets | The second bullet ("at a node with several readings left after `resolve` … a type error it produces … rules it out") does not exclude a node whose readings rest on an undetected fact. Read alone, it lets a type error pick that fact's value, which the first bullet forbids. The first bullet is explicit, so a careful builder will not go wrong. Still, the second bullet would read cleanly with "whose readings rest on no undetected fact". | refinement (wording) |
| K-R5 | §5.2 first bullet, §5.1 marks | To unsettle "the sites resting on it … together", `infer` must know which unknown each reading rests on. That has to come through the API. §5.1's marks ("anything else the parse knows it does not know") can carry it, but nothing says they must. A's API issue should make "which unknown this reading rests on, and its `use`" part of the marks. | A's refinement |
| K-R6 | §5.2 first bullet vs `resolve`'s `unknown` | Some unknowns are not brought by any `use`. `resolve.go` keeps every reading for "an XS sub's shape, a qualified name the file does not declare", for example `Foo::Bar->new` where nothing used declares sub `Foo::Bar`. Those have no `use` to put the diagnostic at, so they fall to the second bullet's per-node rules. The principle "`infer` never chooses a fact" still covers them. Refinement should name where their diagnostic sits (the first site, or the name) and confirm they are unsettled together. | A's refinement |
| K-R7 | G8 vs §5.2 first bullet | G8 names a diagnostic per site. §5.2 names one at the `use` for an undetected fact. Refinement should say whether a site resting on an undetected fact also gets G8's per-site diagnostic, or only the one at the `use`. F14's concern about noise after an unreadable `use` bears on this choice. | A's refinement |

Still standing from round 7: K-R1 (strict vars and strict refs are not covered by the strict-subs exception), K-R2 (measure the rise in chart-accepted-perl-refused at A's start) and K-R3 (wording). All are in the ledger.

## What I did not examine

- Anything outside the 52a18bb4 to 779af97f diff, beyond checking the new §5.2 bullet against G8, §5.1 and `resolve.go`.
- The G5 known-miss sentence (J9): I checked only that it is consistent with the rest of G5, which it is.
