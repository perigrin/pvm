# M1a assessment, round 2 — direction (prefix D)

**Recommendation: accept.** Revision assessed: `39ba09a6` (design revision 2).

D1 is settled by perigrin's ruling and the repair. I promote nothing. My thirteen round-1 residuals stand, and the repairs raise three new ones (D15 to D17). D15 should be settled before refinement decomposes: the positional scope and the strict bar can now pull apart, and §3 has no rule for it.

## Round 1's blocking rows

| Row | Settled? | Evidence | Introduces |
|---|---|---|---|
| **D1** (= A3) | **Yes. Released.** | Ruling: "Lift file-wide: positional (Recommended)". §5.5 now says the import records its `use`'s position and resolve honours it, names the lifted shortcut and the umbrella non-goal, README first. The anti-goal reads "at any position in the file" | D15 (the bar's reference is still file-wide) and D16 (the anti-goal's wording against infix words) |
| **A1** | Yes, from this lens | `CORE.tpm` at `39ba09a6` declares `,` (lines 1098–1099) and `++`/`--` (1141–1144); §5.3 now keeps in the grammar only what `CORE.tpm` lacks, as the umbrella's §6 says | Nothing |
| **K1** | Yes | Re-run here on perl 5.42.0, `perl -MO=Deparse,-p -e '<decl> foo / 25 ; # / ; die 1'`: undeclared gives `('foo' / 25)`, `sub foo();` gives `(&foo() / 25)`, `sub foo;` and `sub foo($);` give `die(1)` (a pattern). The repaired sentence matches all four | D17 (an import whose prototype is unknown) |
| **K2** | Yes | The bareword-operator route is dropped; infix words reach resolve from their `use` | D16 |

## Promotions

None. I considered three and left them residual, because each is an omission or a sizing matter the direction survives:

- **K4 / A2** (every `CORE.tpm` edit panics RD unless RD's reader changes). It makes M1a touch `internal/parse/operators.go`, which §5.4's "RD keeps its own `.tpm` reader" hides. I support settling it before refinement, with A6's path list.
- **K6** ("each `use`" misses `require` in `BEGIN`). `./test.pl` serves 434 of the oracle files, so this is where most of the bar is earned. See D15, which the positional ruling sharpens.
- **A4** (who lexes; what a `use` is resolved from). An entry-point change the design does not name. Settle before refinement.

## Round-1 residuals, unchanged

D2 to D14 stand as written in `r1-direction.md`. Two notes:

- **D5** agrees with K3: the 1.67 s (K3: 1.79 s) is `recognize.New`'s first call. Revision 2 still names only `grammar.Generate`.
- **D4 and D9** matter more after the repair; D15 says why.

## New findings

### D15 — RESIDUAL (settle before refinement) — §3 against §5.5: the bar's reference is file-wide and its subject is now positional

- **Evidence.** §3's reference is "what the chart scores with RD's scope": `parse.Imports(rd)`, file-wide. §5.5 now makes the chart's own scope positional. K6 counts about 57 perl.git files that bring `test.pl` in by a run-time `require`, and about 421 by `require` inside `BEGIN`. §5.5 gives a position only to a `use`.
- **Grounds.** Under perl's compile order a run-time `require` gives nothing at compile time. A scope that is honest about that knows less than RD's file-wide scope at those sites, and a site can then move from exact to wider. Nobody has measured which way it goes (K, "Not checked"). So the two rulings, "Strict bar" by count and "positional", can conflict, and §3's only stop is a refused module. The design would stop with no rule, or the builder would keep a file-wide exception to pass the bar.
- **Remedy.** In §5.5, say what position each import source has: `use`, `require` in `BEGIN`, `BEGIN { require M; M->import }`, a glob alias, and a run-time `require` (none). In §3, say that a site whose answer changes because of position is judged against perl and listed, which is D4's per-site form. If the count still falls, that goes to perigrin (D9's general stop).

### D16 — RESIDUAL — §5.4 against §6: infix words meet the anti-goal as worded

- **Evidence.** §5.4: infix words "are imports for this purpose" and "the lexer needs no input for them". §6: "An import that reaches resolve but not the lexer … at any position in the file."
- **Grounds.** Read literally, every library infix word trips the anti-goal. The intent is clear and no behaviour differs, so this is wording.
- **Remedy.** "An import the lexer's segmentation depends on that reaches resolve but not the lexer, or the reverse."
- **Also.** §5.5 lifts the file-wide shortcut for imports. `Scope.LibraryOperators` has a second shortcut: it does not end at a block's `}` or a `no` (`forest/resolve.go`; README line 1793). Say it stays.

### D17 — RESIDUAL — §4.2: an import whose prototype is unknown

- **Evidence.** §4.2 now says an import adds "the name, and whether its prototype is empty". K8 counts 811 of 60,126 imports with `PrototypeKnown: false` (opaque, dynamic and XS modules).
- **Grounds.** For those the second fact does not exist, and the lexer must still segment. A guess of "not empty" reads a pattern where perl may read division. The marked default is M2's.
- **Remedy.** Say what the lexer does there in M1a (the natural choice is what it does today for an unknown word), count the sites, and leave the mark to M2.

## The three axes at revision 2

1. **Codebase.** The repaired claims check out (table above). Open items are residual: K3 to K5, K7 to K11.
2. **Architecture.** The positional ruling removes the one conflict with a standing ruling. A2 and A4 remain to settle before refinement.
3. **Direction.** Right first step, unchanged from round 1. Order (D2, D3), a checkable exit (D4, D6 to D9) and D15 go to refinement.

## Not checked

Everything in round 1's list still applies. In this round I ran only the perl 5.42.0 Deparse check and two greps of `CORE.tpm`. I did not measure whether a positional scope scores above or below RD's file-wide scope, which is the open question under D15.
