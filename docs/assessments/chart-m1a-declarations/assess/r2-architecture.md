# M1a assess, round 2: architecture (prefix A)

**Recommendation: accept.** Revision assessed: `39ba09a6` (design revision 2).

No blocking finding held or raised. Nine residuals: seven carried from round 1 (A2, A4 to A9), two new (A10, A11). A2 and A4 are still "settle before refinement". A3 is released.

Evidence this round is the diff `f1c03773..39ba09a6` and the round-1 reports; no command beyond `git diff` and reading was run.

## 1. Round 1's blocking rows

| Row | Settled? | Notes |
|---|---|---|
| **A1** (mine) | **Yes.** Released. | §5.3 now keeps in the grammar only what `CORE.tpm` does not declare, and says `,` and `++`/`--` derive from `CORE.tpm`. That matches the ruling "I want CORE.tpm to be the source of truth", the umbrella §6's rule and M1a's anti-goal. The widened examples (list-operator and named-unary levels, `POSTJOIN`) are all undeclared in `CORE.tpm`, and RFC 0001 already says a named operator's level "is derived, not stated", so the grammar anchoring them is within the author's call. Introduces nothing. |
| **D1** (= A3) | **Yes.** A3 released. | The ruling is quoted verbatim in §5.5 ("Lift file-wide: positional (Recommended)") and matches `rulings.md` at `39ba09a6`. A later decision lifting the umbrella's non-goal by perigrin's ruling is in order; the design names both the 2026-11-10 shortcut and the non-goal it lifts. It introduces two residuals, A10 and A11 below, and eases A4. |
| **K1** | **Yes, from this lens.** | The new sentence names the perl version and the command, as §7 requires. No ruling or invariant is touched. |
| **K2** | **Yes, from this lens.** | The false mechanism is gone. The repair leaves a wording clash with the anti-goal (A11). |

## 2. Promotions

None. I considered promoting A2 (which K4 confirms on four trial edits) and did not: §5.3's sentence about RD's verdicts is a requirement on each edit, not a claim that an edit to the file alone suffices, and the direction survives. It stays "settle before refinement", with K4's evidence added.

## 3. Residuals carried, with changes

- **A2 (settle before refinement).** Unchanged in the subject. K4 widens the evidence: a class on `<<`, a new attribute, and `sub -e :prefix …` each panic RD too, not only `:assoc(nonassoc)`. So §5.3's own decided item, "the 27 file tests become `:prefix` operators", needs a change to RD's reader and the shared typed lexer, and §5.4's "RD keeps its own `.tpm` reader" reads as untouched. One sentence is owed: RD's reader learns each new fact in the same commit, and RFC 0001's "A level states it once" and its class vocabulary are added to §7's amendment. K4's note that perly.y puts `NCEQOP` on `CHEQOP`'s `%left` line suggests the fact is a class, not an associativity.
- **A4 (settle before refinement).** Eased, not answered. With positional imports, `forest.Parse(tab, src, scope)` can keep lexing internally and replay the imports by position, so the invariant "the forest never loads a module" can hold without an API change. But then the file is lexed twice (once by the caller to find and resolve each `use`, once by the forest), and §4.2's "One pass" is not what happens. The design should say which: a stream-taking entry point, or two lexes. What a `use` is resolved from mid-lex is still unstated.
- **A5** (RD's typed mode not replaced in M1, unmarked), **A6** (paths outside `internal/chart` for Isolation §11; K4 and K5 add `internal/parse/operators.go`, the typed lexer and new `internal/lexer` API), **A7** (`tables-drift` gates nothing; K3 and D5 add that the anti-goal should name everything derived per tables value, not only `grammar.Generate`), **A8** (M1a bounds the chart's share of G7; it does not meet G7), **A9** (unmarked "permanently"; the `CLAUDE.md` attribution of "changes first", now repeated in §5.5; no stop stated if the table swap moves verdicts): all unchanged.

## 4. New findings

### A10. RESIDUAL. §5.5, §5.4: "the position of its `use`" does not cover every import the loader must reach

- **Where:** §5.5 "The chart's import records the position of its `use`"; §5.4 has the loader reach `require`d files; §4.2 pauses "at each `use`".
- **Evidence:** K6: 518 perl.git files bring `test.pl` in by `require`, about 421 in a `BEGIN` block and about 57 at run time; RD's file-wide scope, which sets §3's bar, counts all of them. Umbrella §4.2: a `.tpm` describing the file itself applies "from the start". README "Library operators": `use My::Ops; { no My::Ops; 1 plus 2; }` is accepted and cites the same "File-wide for now" ruling the repair lifts.
- **Grounds:** Three positions are undefined after the ruling. An import made by `BEGIN { require M; M->import }` (the block's end, as perl compiles it). A run-time `require`, which gives perl's compiler nothing, so a positional chart may score below the file-wide RD scope there; that is a route to §3's stop, and worth knowing before refinement sizes the loader. And whether lifting "File-wide for now" also ends the library-operator shortcut past its block and past `no`, which cites the same ruling. None conflicts with the ruling; each is a hole in what "positional" means.
- **Remedy:** Say "each statement that imports at compile time, at the position perl compiles it" (K6's wording), state what a run-time `require` gives, and say whether the library-operator shortcut is lifted with it. If a run-time `require` must still count to meet the bar, that is perigrin's call.

### A11. RESIDUAL. §5.4 against §6: the infix-word sentence trips the anti-goal as worded

- **Where:** §5.4 "A library's infix words … are imports for this purpose: they reach resolve … The lexer needs no input for them today"; §6 "An import that reaches resolve but not the lexer … at any position in the file".
- **Grounds:** Read literally, the design names a class of import that reaches resolve and not the lexer, which is what the anti-goal forbids. The author's intended reading is clear from the next sentence (the anti-goal is the test if the lexer ever needs one), and K2's evidence shows no behaviour gap, so this is wording, unlike D1.
- **Remedy:** Word the anti-goal by what it protects: "a declared fact the lexer's segmentation depends on that reaches resolve but not the lexer, or the reverse, at any position in the file".

## 5. The three axes at revision 2

1. **Codebase.** The two false sentences (K1, K2) are repaired; nothing new from this lens.
2. **Architecture.** No conflict with the umbrella, V2, the README's invariants or any ruling remains. Eight quotes of perigrin now match `rulings.md` verbatim. The one accepted clause the design changes (the umbrella's file-wide non-goal) is changed by a ruling and named.
3. **Direction.** Unchanged: right first step. The exit's checkability is the direction participant's (D4, D6 to D9).

## Not checked

Everything listed in round 1, plus: no test, timing or ratchet run at `39ba09a6`; K's and D's measurements are taken from their reports; perl's reading of a call before its `use`, or after a run-time `require`, was not measured.
