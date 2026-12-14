**Recommendation: accept** — revision f2e62769

Participant D (direction), round 3. Read: revision 4 at f2e62769 and its diff from 104d1300; the minute and ledger at `docs/assessments/chart-compile-time-state.md`. Two of §3.1's implicit-call routes checked on perl 5.42.0 (below).

## My open findings

**D-N1 — released.** §3.3 now says: "**The parse goes on as if the write brought nothing.** … names already recorded keep their facts; hints in force stay in force; `@INC` and `%INC` keep their entries; lexically scoped names stay as they were." Known hints survive an unknown write, which matches "Build it as if Unread brings nothing" and what `hintsOf`/`useHints` do today.

**D-N2 — kept, residual, half answered.**
- Answered: one gap per use or per read. §3.3 now says "**One gap per unknown write, at the write.** … Reads add no further diagnostic for that write."
- Not answered: §6's first bullet still asks whether the count means "eb47's criteria need gaps the oracle corpora would feel under G1". Under §3.3 no reading moves, so G1 cannot feel the rule. The count to take is gapped uses per file, plus modules newly `Dynamic`. The second matters because §3.4 now says each one swaps its per-name "does not export X" diagnostics for the module-wide line.
- This is for refinement, not the subject.

**D-N3 — released.** The minute records the `.tpm`-open extension as the orchestrator's proposal, not a ruling. Revision 4 keeps the label: "This is the orchestrator's proposal, extending 'Gap until RD retires (Recommended)' from hints to definitions. That ruling covered hints only."

**D5, D6, D7 — released, mooted by the ruling.** The text they addressed (§2.1's chalk analogy, the restructuring and its gate in §4) is gone. §2 approach 3 is "deferred", and §4 lands the rule "into eb47, per the ruling".

**D8 — kept, residual, for the review gate and not the subject.** A finding on a constructed input that lands as a gap should be residual, and one that lands as a wrong fact should be blocking. Revision 4's anti-goal now draws exactly that line: "A fact that an unknown write may have changed, read with no gap given for that write". eb47's review gate can use it as its blocking test.

**D9 — released.** §3.4 now says "**What changes is detection.**" The `.tpm`-completeness question sits in §6's second bullet as open, and is no longer decided by the state's semantics.

## New findings on revision 4

### D-R1 — residual — §3.1: "may call user code implicitly", read strictly, rules out almost every expression

**Claim.** §3.1 lists five implicit-call routes and says "A form that may call user code implicitly, such as one of the five cases above, is not on [the allow-list]."

**Check on perl 5.42.0.** Both routes I tried hold:
- `package M; sub MODIFY_CODE_ATTRIBUTES { *main::g = sub {1}; () } package main; BEGIN { package M; sub h :Foo {1} } g 1, 2;` deparses `g(1, 2)`.
- A `FETCH` of a tied scalar read in `BEGIN` that assigns `*main::g` does the same.
- Without such a route, `g 1, 2` is "syntax error at -e line 1, near "g 1"".

**Consequence.** Any variable *may* be tied or overloaded. A builder who reads "may" literally can allow-list no expression that reads a variable, so nearly every module's top level becomes unbounded and `Dynamic`. Per §3.4, that swaps each module's per-name "does not export X" diagnostics for the module-wide line. No reading changes. The cost is diagnostics, and it is L-N2's flood made larger.

**Suggestion for refinement.** Read "may" against what the loader has already seen. A value is suspect only after a `tie`, a `bless` into a package that uses `overload`, or `overload::constant`, each of which is a statement the reader sees and classifies. An attribute is suspect where its package, or a base class, defines `MODIFY_*_ATTRIBUTES`. Otherwise a plain expression stays allow-listable. This is a matter of the builder's reading, not a defect: the rule as written is sound and only conservative.

### D-R2 — residual — §3.3: where a transitively loaded module's gap lands

**Claim.** §3.3: "If that statement is in a module, the gap is given at the `use` or `no` that loaded or ran it."

**Consequence.** Suppose the file says `use A`, `A` says `use B`, and `B`'s top level makes an unbounded write. The `use` that loaded `B` is in `A`, not in the file being analysed. eb32's review found exactly this: the `Dynamic` line was given only for a direct `use` (`N::f2`). The anti-goal would catch a builder who gives the gap only inside `A`, so this is not blocking.

**Suggestion.** In the issue, say that the gap is given at the `use` in the analysed file that led, directly or transitively, to the load.

### D-R3 — residual — §3.3 and §3.4: "Can't locate" becomes rare in practice

After an unknown `@INC` or `%INC` write, a module the loader cannot locate is a gap, not a refusal. Under §3.2 every unbounded write reaches `@INC` and `%INC`, and the case is common: an unread helper, or `class` in 201 of chalk's 224 files (L-N2). So after almost any earlier `use`, a missing module gives a gap, not perl's compile error. That is consistent with §5.2a ("'Can't locate' applies only when … the loader knows that whole `@INC`"), so it is not a conflict. It is a large practical change to a ruled behaviour, though, and refinement should measure it alongside the §6 count.

## Direction check

Revision 4 stays within the ruling: the rule, open or closed per package, in eb47 on the existing loader, with `Facts`/`Dynamic`/`Opaque` unchanged and no restructure. It now states each consequence it introduces:
- one gap per write;
- the parse continues as if the write brought nothing;
- the `.tpm` read-side gap is placed in `resolve`;
- two diagnostics can be lost, and the revision names both.

No wrong fact remains reachable without a gap, and the anti-goal states that line so a reviewer can test it. My remaining findings are about cost and wording, and they belong to refinement.
