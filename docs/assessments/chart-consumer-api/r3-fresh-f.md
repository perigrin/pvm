# Round 3, participant F (resumed)

**Revision read:** `43449354`, read from `git show 43449354:docs/plans/2026-12-13-chart-consumer-api-design.md`: the whole file first, then `r3-diff.patch`. Code checked on origin/pu, perl claims on `/opt/perl-5.42.0/bin/perl`, and rulings on `origin/docs/rulings-assess-r2`.

**Recommendation: modify.** Both of my findings are released. I raise one new blocking finding, F7: a false claim about perl's behaviour that the round-2 edit introduced. It is a one-word fix. I promote no residual.

**Blocking held or raised: 1** (F7).

## My findings from round 2

### F1: released

I set the bar: grading of `infer`'s pick must be delivered in a milestone no later than A, where `infer` starts choosing. The fix meets it.
- G1a is new: "From milestone A, … the reading `infer` keeps is graded against perl's".
- §5.3 A's Delivers now names "G1a's grading of `infer`'s picks".
- A's Rows are now G1, G1a, G5, G7, G8.

Before checking, I asked what else the fix had to change.
- **The anti-goal on `oracle-wrong`.** It now says "over the forest", which agrees with G1.
- **§5.2's cost paragraph.** It now points to G1a.
- **§8's floor call.** It still names G1's `oracle-exact`, which is forest-graded, so it is consistent.
- **C's Rows.** They still carry G1, which is harmless.

The fix's own vacuity risk is gone because G1a is not a gate. It reports a figure, so it cannot pass before its work exists in the way G1 could.

### F2 (promoted P8): released

My bar was that the subject state the cost of "Type errors too" at its measured size, or carry it back to perigrin. The fix does both.
- The subject now reads "2,275 sites in 163 of 224 chalk files, which §5.2a's tags barely reduce".
- perigrin ruled at that size: "Keep, report the misses". That is verbatim on `docs/rulings-assess-r2`.

The orchestrator's "no extra note" call is gone, and the ruling replaces it.

## New findings

### F7: blocking. §5.2a says the builtin bundle starts at `use v5.36`. On 5.42.0 it starts at v5.39.

- **Where:** §5.2a, "A lexical export (`use builtin`, the builtin bundle `use v5.36` and later import, `builtin::export_lexically`) ends with its block". This text arrived in the round-2 answer to P11.
- **Evidence:** on 5.42.0, `use $v; my $x = true;` gives:

  | `$v` | Result |
  |---|---|
  | 5.36.0 | `Bareword "true" not allowed while "strict subs" in use` |
  | 5.38.0 | `Bareword "true" not allowed while "strict subs" in use` |
  | 5.39.0 | `ok` |
  | 5.40.0 | `ok` |

  The loader already has this right. `internal/chart/load/builtins.go` says: "Measured on 5.42.0, ':5.39' through ':5.42' and `use v5.39` and later import the same 13".
- **Consequence if it ships:**
  - The claim is false about the arbiter, and it would be frozen at acceptance.
  - A builder who follows it would make `use v5.36` to `v5.38` import `true`, `blessed` and the other builtins. In code where perl reads those as barewords or as the user's own subs, that removes perl's reading. In the forest that is exactly G1's `oracle-wrong`.
  - The sentence also breaks §7's constraint that "every claim about perl's behaviour names the perl version it was observed on".
- **Why blocking:** it is a false claim by the brief's test, and it is the same class as N1, which round 2 treated as blocking. I hold it only for the word. I would release on "`use v5.39` and later (5.42.0)".

### Residuals (new)

- **F8:** §5.2a's new mechanism doesn't fit the hint decisions the lexer makes itself. The new text says "the lexer marks a hint it cannot read as 'maybe'; … the module's hint tags settle each 'maybe' in `resolve`". But the lexer decides `isa` from `On` alone (`lex.go`, `plainIsa = on.On&FeatureIsa == 0 …`), so under "maybe", perl's infix `isa` reading never reaches the forest for `resolve` to settle. The code's own shortcut comment names the upgrade: "give isa both readings while Maybe holds it". The class-name stash note (`prev == "class" && on.On&FeatureClass`) is the same shape. → A's refinement: list every lexer decision that reads `On` and not `Maybe`.
- **F9:** §9's "How the lexer gets a module's hint tags from the loader at a `use`" is stale. Under the round-2 answer to A2, the lexer never gets tags: `resolve` settles them, and "nothing is injected into the lexer mid-lex". The line now leaves open a mechanism the decision rules out. It should read "how `resolve` gets …". → refinement. I'd class it blocking only if §5.2a were ambiguous, and it isn't.
- **F10:** the strict-subs ruling, as written in §5.2, has a consequence worth checking.
  - The text: "`infer` reports it and does not use it to prefer another reading."
  - At a `BAREWORD`/`FUNC0SUB` node where perl takes the sub reading because the sub exists but the loader could not show it, both readings survive and disagree. That gives a G8 diagnostic plus a reported "Bareword not allowed" that perl does not give.
  - It is the ruling's consequence, so it is not a defect. The open question is whether the strict error is reported as certain, or as part of the G8 diagnostic. → A's refinement, or perigrin if it is read as certain.
- **F11:** G1a does not say how a G8 node is graded, where `infer` keeps no reading, or an agreeing-survivor node, where the CST keeps "any one", against perl. It doesn't gate anything, so this costs nothing yet. → A's refinement.
- **F12:** the header still says the later rulings are in #769 to #771, all merged. The three new rulings the subject quotes are in #773, which the header doesn't name. This extends F6. → refinement.

## Ledger residuals

I read every residual row: R1 to R4, N2, N3, R-P14, R-P15, F3 to F6 and P10. I promote none.
- R4 (§5.1's "incremental reparse reuses a CST") and F9 are the same kind of staleness.
- F4: the round-2 answer to P9 makes tied readings survivors. §8's "all fail is a diagnostic" still overstates the case where every reading contradicts a declaration, the readings agree, and none has a type error. That is an edge case, and it stays residual.

## What I did not re-examine

- I did not re-verify the paragraphs unchanged since round 2 beyond re-reading them. My round-2 checks of §2's figures, the RD-consumer table and the line counts stand.
- I did not check N1's new wording ("mostly class names, before `->new` or after `isa`") against the 812 sites.
- I did not check whether the ratchet can run `infer` on the oracle corpora for G1a.
- I ran no ratchet, oracle or `make test`.
