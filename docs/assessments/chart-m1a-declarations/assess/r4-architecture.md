# M1a assess, round 4: architecture (prefix A)

**Recommendation: accept.** Revision assessed: `64420d21` (design revision 4).

No blocking finding. Thirteen residuals: nine carried (one changed, one now moot and dropped from the count), four new (A13 to A16). **A13 and A15 should be settled before refinement decomposes**, with A2.

Evidence: the design, rulings and README at `64420d21`, the spike report, `internal/lexer/keyword.go`, `forest/forest_test.go`, `recognize/lattice_test.go`. No test or timing was run.

## 1. The questions put to this lens

### Are the rulings quoted accurately?

Yes. Both new quotes match `rulings.md` at `64420d21` verbatim:

- "This decision feels like it was a false dichotomy … and that maybe we are allowing the current lexer implementation steer us into a local maximum"
- "Adopt branching + fix-up (Recommended)"

Option A's row reports the superseded rulings correctly ("A", then "Keep A (pause at each use)"), and the record says the new ruling supersedes both. The other nine quotes are unchanged from revision 3 and still match. "As perl compiles (Recommended)" is now quoted only for the position rule; the "pause falls there" half of that option is dead with ruling A, and the design does not lean on it.

### Does revision 4 conflict, unstated, with the umbrella?

| Umbrella clause | Revision 4 | Stated? |
|---|---|---|
| §4.2, the limit: where the lexer fixed a site, "perl's parse may be absent" | Lifted for name-dependent sites; both readings held, site marked | **Yes** (§4.2, "What follows") |
| §4.2: "Kegler's case is a test: it yields exactly one marked site, never a silent choice" | Kept, and now with both readings in the forest | Yes |
| §4.2: "Where the undecided site is resolved after the chart, the forest keeps every reading there" | This is now the case for these sites; "keeps both branches and is marked" follows it | Yes |
| §4.2: "The lattice is linear … Declarations must reach the lexer as well as resolve" | Reversed: the lattice branches, and no declaration reaches the lexer | **Half.** The linear lattice is named; the second sentence is not (A16) |
| §4.3: interleaved lexing not chosen | **No conflict.** The lexer does not ask the parser what it expects. It emits both readings without that knowledge | Not stated; worth one clause (A16) |
| Governing rule 2 (no dynamic context in Earley items), and V2's stop "Items may carry the canonical spine top and nothing else" | **No conflict.** The spike changed nothing in `recognize`; the choice is made after the chart, by position | n/a |
| §7 anti-goal: "A reading chosen silently" | Kept by the new anti-goal, except for one uncovered case (A15) | — |
| Minute residual F5/A12/A13/K15 (how declarations reach the lexer; `lexer.Resume` route) | Answered a different way: they do not reach it | Not stated (A16) |

I could not read the governing design (`2026-10-30-chart-parser-v2-design.md` is not in the tree); rule 2 is taken from the umbrella's own description of it.

### The README's invariants

- **"Linear lattices only"** and `TestForestLinearLatticesOnly`: named, README first. Good.
- **"The forest never loads a module"**, caller-supplied `Scope`: kept, and easier to keep than under A (see A4 below).
- **A second linear-only claim is not named**: A13.

### Rulings in force

No ruling is contradicted. "Narrow before recognition", "Lift file-wide: positional", "As perl compiles" and the G7 ruling all still fit. "Perl's parse present, no bound" is served better than before: the design's new anti-goal ("Perl's reading missing from the token stream …") is that ruling applied to the lexer.

## 2. New findings

### A13. RESIDUAL (settle before refinement). §4.2: V2's set-1626 claim, and other linear-only facts, are not on the list of what must learn a branching stream

- **Where:** §4.2, "`recognize.Recognize` accepts a branching token stream already" and the list "`forest.build`, `forest.Narrow`, resolve, `ChartRefusal` and the readings count".
- **Evidence:** README at `64420d21`, precedence section: "Reaching set 1626 is a design §7 stop. … The claim that set 1626 is never reached holds on linear lattices, the only kind production builds: up-front lexing makes them (`lex.Linear`), and `Build` refuses any other (`TestForestLinearLatticesOnly`); a branching lattice, which interleaved lexing would make, is outside it." The argument rests on which token can precede a `{`, and `{` (block or hash) is the spike's second commonest branch (51 sites). The spike's own evidence for `recognize` is a toy (`TestRecognizeToyLatticeRejoin`) and aggregate timings; its "Not checked" list includes Leo.
- **Grounds:** Revision 4 makes production build the kind of lattice an accepted decision's safety claim excludes, and says only that recognition "accepts" it. Accepting is not the same as the judged recognizer's guarantees holding. Also linear by construction and unlisted:
  - `internal/chart/lex`: token classes that read a neighbour (`NotNext`, the token before a `{`, `afterUse`), which on a branching stream is per path;
  - the tdt keys (`tdt-mismatch` aligns one token sequence with perl's `-DT`);
  - the slipper's inserted `;` ("an inserted `;` is followed only by its `}`").
  This is an omission, not a false sentence, and I cannot show the direction fails on it, so it is residual.
- **Remedy:** Add the judged recognizer's linear-only claims to §4.2's list. Make the first branching issue re-establish the set-1626 claim on branching lattices (the existing `make chart-precedence-reference` inputs, plus a branched `{`), and say that reaching it is a stop that goes to perigrin.

### A14. RESIDUAL. §4.2, §6: the fix-up's relation to resolve, to the lexer's own declarations, and to M2 is unstated

- **Evidence:** README "Resolve": resolve already "looks up what the word names at its byte and keeps the readings toke.c's yyl_just_a_word and intuit_method give it there", including the undeclared cases (before `{`, a method whose block is its indirect object). `internal/lexer` already decides by the file's own `sub NAME` declarations in its state (`subs`, `constSubs`). §6's non-goal: "Choosing one reading (M2)". Umbrella §9 leaves "the marked default's representation" to the builder, and its grading call gives marked sites their own bucket.
- **Grounds:** Three boundaries are open.
  - The fix-up applies the same rule resolve ports (what a word names at a byte, read as `yyl_just_a_word` reads it). Two ports of one toke.c function would be the kind of duplicate the anti-goal on hand-kept tables is aimed at. It answers the brief's question, too: "perl's undeclared reading" is statable per construct, as that function's path with no sub found, and resolve already states it.
  - A name the file itself declares is decided by the lexer today and an imported one by the fix-up. The design does not say whether own declarations also branch. One mechanism per fact is the safer reading of the anti-goal "decided other than by the declaration in force at its position".
  - The fix-up chooses a reading and writes the mark. Both were M2's in the umbrella and in round 2's F3 and D17. M1a now needs a mark's representation and the ratchet's bucket for it.
- **Remedy:** One sentence each: the fix-up is resolve's lookup applied to branches, not a second port; own declarations go through it or are named as the exception; M1a delivers the mark and its grading bucket for branch points only, the rest stays M2's.

### A15. RESIDUAL (settle before refinement). §4.2: "no declaration in force" and "cannot be known" leave out an import that is in force but unread

- **Where:** §4.2, "With no declaration in force, the fix-up keeps the reading perl gives an undeclared word … A site whose deciding declaration cannot be known (an XS sub with no `.tpm`, compile-time code that rewrites the symbol table) keeps both branches and is marked".
- **Evidence:** `internal/lexer/keyword.go`, at `isNiladic`: "An unknown word is NOT niladic, and that is the hedge M0 chose rather than an oversight … three different parses come out of the same bytes depending on what a `BEGIN` block declared". README, ratchet section: a module RD "cannot find stays lenient". K8: opaque, dynamic and XS-loading modules yield unknown prototypes (811 imports), and a module the chart refuses yields nothing at all.
- **Grounds:** After a `use` whose exports the loader could not read (not found, refused, opaque, dynamic), every undeclared word that follows may be one of its exports. The rule as written puts those words under "no declaration in force" and picks perl's undeclared reading, which is division for `foo / 2`. Perl, which has the module, may read a pattern. That is a reading chosen silently (umbrella anti-goal) and a route to `oracle-wrong` above 0. The hedge the design calls a lexer error exists for exactly this case.
- **Remedy:** State three cases, not two: declared (decide), provably undeclared (perl's undeclared reading), and undeclared after an unread import in force (keep both, mark). List the unread imports with the refused modules §3 already lists.

### A16. RESIDUAL. Wording: what revision 4 supersedes in the umbrella and README without naming it

- Umbrella §4.2, "Declarations must reach the lexer as well as resolve": superseded for the chart; name it beside the lifted limit.
- "Lifts the umbrella §4.2's stated limit for lexer-fixed sites": true of name-dependent sites only. Segmentation toke.c fixes by its own look-ahead (the 60% positional width) is still fixed by the lexer.
- Umbrella §4.3: say in a clause that branching is not interleaved lexing, since the README's two notes on branching ("when interleaved lexing branches") assume the two come together.
- The record of "Lift file-wide: positional" ends "as the lexer does under ruling A". That is the record's gloss, not perigrin's words, and is now stale; the design does not repeat it.
- §4.2 says `internal/lexer` gains the mode "(my call)". The ruling's question said "the chart lexer". This is the author's to make, and it belongs on A6's path list.

## 3. Earlier residuals of mine

| Row | Status at revision 4 |
|---|---|
| A2 (settle before refinement) | **Stands**, unchanged. §5.3 is untouched. |
| A4 | **Changed, mostly moot.** Nothing is resolved mid-lex, so the forest can lex internally and never load a module. What remains: the loader must know the file's `use` and `BEGIN` statements before the forest's fix-up runs, so either the caller scans for them first or the entry point splits into build, then fix-up with a scope. One sentence in §5.5. |
| A5 | Stands. |
| A6 | Stands; add the `internal/lexer` branching mode (A16). |
| A7 | Stands. |
| A8 | Stands. |
| A9 | Stands. |
| A10 | Stands: §5.5 still cites only "Resolve" for what the positional ruling lifts. |
| A11 | **Moot.** The anti-goal it concerned ("reaches resolve but not the lexer") is replaced. The other half I attached to F4 (the hand-kept-table anti-goal names no package) is F's row and stands there. |
| A12 | Stands: the position rule is unchanged, and the fix-up now depends on it. |

A1 and A3 were released in round 2.

## 4. The three axes at revision 4

1. **Codebase.** From this lens only: the design's claims about `TestForestLinearLatticesOnly`, the README section and `expect.go`'s hedge match the tree. Whether the spike's toggle found every site is the codebase participant's.
2. **Architecture.** No conflict with the umbrella, V2's item stop, rule 2 or any ruling. The one accepted limit it changes is named. A13 is the place where an accepted decision's claim is left behind without being named.
3. **Direction.** Better aligned with "Perl's parse present, no bound" and the umbrella's marked default than option A was, and it removes A4's API problem. It moves work from the shared lexer into the forest stages, which is the chart's own ground.

## Not checked

- The spike's soundness: its toggle definition, the constructs it excludes (indirect objects, `foo (`, `-bar`, `foo ?`, print handles), and forks taken from two whole-file lexes.
- Whether set 1626 is reachable on a branching lattice; A13 says only that the claim no longer covers production.
- perl's behaviour at any branch point, on any version.
- The governing design, which is not in the tree.
- `make test`, the ratchet and every timing.
