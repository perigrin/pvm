# Round 3, participant C (codebase lens): chart-consumer-api

**Revision read:** `docs/plans/2026-12-13-chart-consumer-api-design.md` at `43449354`. The branch head `8de941e7` adds only the ledger. I read the subject from `git show 43449354:…` first, then `r3-diff.patch`, then the ledger's Round 2 section. The code is at the worktree, which matches origin/pu in `internal/`. perigrin's three new rulings are taken as given.

**Recommendation: modify.** I release all three findings I held. The edits introduced two new blocking findings, both one-line fixes:
- N4: a false perl version for the builtin bundle.
- N5: a §9 line that contradicts the new §5.2a.

Neither touches a ruling.

**Bias declared.** I set the bars for N1, A10 (as promoter) and P8 (as promoter), so I am inclined to find them met.

## Findings I held

### N1 (§2, chalk's 812 bare-word sites): released
- **Fix check.** The fix had to change only the §2 sentence, and nothing else cites "->new". It now says "mostly class names, before `->new` or after `isa`".
- **Measured.** I re-measured from the evidence's own per-file output (`m1b-measure/out_chalk.jsonl`) against the chalk source, with comments stripped. In the 40 files that hold the 812 sites:
  - 520 are class names after `isa`;
  - 307 are class names before `->`, 264 of them before `->new`;
  - together 827, against 812 sites.

  The sentence is true.
- **A quibble, not a finding.** `isa` is the larger group, but `->new` is named first.

### A10 (anti-goal against comparing with RD): released
- **What the fix had to change.**
  - The anti-goal itself.
  - §8's "Goldens recorded from RD … do not breach 'RD compared against'", which quotes the old wording.
  - Anything that adds a comparison between A and C.
- **The anti-goal.** It now forbids extending or adapting RD and adding new comparisons. It names the existing ones (the ratchet's RD subject and the `make test` differentials) as retiring at C, which matches row C. The day-one violation is gone.
- **§8's quote.** It no longer matches the anti-goal's text. It is harmless, because goldens compared as files are not a new comparison.
- **What still needs reading.** Between A and C, `internal/parse/loader_differential_test.go` will meet new chart loader facts:
  - hint tags;
  - lexical exports ending at their block.

  Its differences are "listed, with a cause, in the loader's testdata" (its ABOUTME). Adding rows there maintains an existing comparison, and I read that as allowed. A's refinement should say so (residual N9).

### P8 (§5.2's "small residue"): released
- **Fix check.** The fix had to change the §5.2 sentence and anything resting on "small". It now gives the measured size (2,275 sites in 163 of 224 chalk files), says the tags "barely reduce" it, and cites perigrin's ruling at that size, "Keep, report the misses". G1a reports the misses.
- **"Barely reduce" is consistent with the code.** None of chalk's kinds is decided by a hint tag:
  - `subname` is decided by lexical subs;
  - the two bare-word kinds are decided by whether a sub or class exists;
  - `listop` is decided by `indirect`, which the bundle sets through `use VERSION`, not an import.
- **Also removed.** The "my call" that leaned on "small" is gone. Nothing else in the text cited it.

## New findings

### N4. Blocking (§5.2a): "the builtin bundle `use v5.36` and later import" is false
- **The claim.** §5.2a, line 137: "A lexical export (`use builtin`, the builtin bundle `use v5.36` and later import, `builtin::export_lexically`)".
- **Perl's behaviour.** On perl 5.42.0, `use v5.36; print true` and `use v5.38; print true` both read `true` as a bareword ("Unquoted string 'true' may clash…"). `use v5.39` and `use v5.40` both print `T`.
- **The code says the same.** `internal/chart/load/builtins.go:39-41` reads "`use v5.39` and later import the same 13", and `isBuiltinBundle` (line 62) requires N ≥ 39.
- **§7 is breached too.** The claim names no perl version, and §7 says every claim about perl's behaviour names one.
- **Consequence.** A builder following the text would import `true`, `false`, `trim` and the rest under `use v5.36` to `v5.38`. `resolve` would then drop the `BAREWORD` reading perl takes there, and `oracle-wrong` would rise above 0. The loader is already right, so the text would push it wrong.
- **Fix.** Write "`use v5.39` and later (5.42.0)".

### N5. Blocking (§9 against §5.2a): §9 still has the lexer taking hint tags from the loader
- **The two passages.**
  - §9, line 206, says: "How the lexer gets a module's hint tags from the loader at a `use`."
  - §5.2a, as answered for A2, says: "after loading, the module's hint tags settle each 'maybe' in `resolve` … Nothing is injected into the lexer mid-lex and nothing is re-lexed (M1a §4.2)." Row A says "settling hints in `resolve`".
- **Consequence.** The two parts contradict. §9 leaves the builder an open question whose only answer is the design that A2 excluded and M1a §4.2 forbids.
- **Fix.** Delete the line, or reword it as "How `resolve` receives a module's hint tags from the loader."

### N6. Residual (§5.2a): the lexer's "maybe" only runs one way, so `->unimport` tags have nothing to settle
- **What the text says.** §5.2a tags `feature->unimport(...)`. It also says the lexer marks an unreadable hint "maybe" "as `featuresAfter` does today", and the tags settle each maybe.
- **What today's lexer does.** It only marks may-be-*on*: `mayBeOn` sets `Maybe` for features known off and leaves features known on as `On` (`lex.go:451-454`).
- **The gap.** Take a module whose `import` turns a feature *off* after `use v5.36` (signatures, or `isa`). The forest never holds the off reading, so `resolve` has nothing to settle, and G1's "perl's reading is always among the forest's readings" fails at that site.
- **Related existing shortcut.** `isa` reads only `On` (`lex.go:193`), so a may-be-on `isa` is refused in the lexer before `resolve` can settle it.
- **Why residual.** Both are edge cases and neither is a regression. A's refinement should make "maybe" two-sided wherever the tags record an unimport.

### N7. Residual (§5.2a): "a lexical export's declaration ends with its block" is K12 work that today's code pins as a known limit
- **The code.** `forest/resolve.go:38-40` (shortcut on `Import`) and `TestResolveLexicalImportEndLimit` (`forest/resolve_test.go:358-370`) pin the opposite. `{ use builtin qw(trim); } trim 1;` is accepted by the chart and refused by perl 5.42.0.
- **What the design dropped.** In round 1 it named `01a2678e` (K12) as unaffected. §5.4 now covers it only generically.
- **What to fix.** The text states lexical end as how things are, but no milestone delivers it. Give it to A, where the lexical-export sentence lives, and flip the limit test there.

### N8. Residual (§3 G1): "perl's reading is always among the forest's readings" says more than `oracle-wrong` measures
`oracle-wrong` counts WRONG at oracle-marked sites in the graded corpora: "committed … with no such site and no hedge" (`internal/chart/README.md`, grading). It is a sample, not "always". The gloss is fine as intent, but G1's criterion is the figure, not the gloss.

### N9. Residual (§6): A's refinement should say that maintaining the loader and `.tpm` differentials is not a "new comparison"
See A10 above.

## Residual rows in the ledger: none promoted

- **R1 and N2.** The caching clause is still in the header: "and 'Nothing is cached by default' only as far as §5.2a reads a module's hint tags". §5.2a still describes no cache. It's stale but harmless, so it stays residual. It is now the second round it has survived.
- **R4.** §5.1 still says "incremental reparse (if built) reuses one [a CST]". Since the CST is `infer`'s record (§8), a reparse would reuse the forest, not a CST. It's stale, but the reparse is optional and comes after C. Residual.
- **F3.** G3 is B's row, while incremental reparse comes "after C only if G3 fails". If G3 fails at B, the remedy is sequenced after the milestone that needs it. The accepted design measured a full chart parse of `edit5k.pl` at about 42 ms (accepted design, line 30), which clears the p50 but not, on that evidence, the p99 with load and `infer` added. Neither side is demonstrated, so it stays residual. If B fails G3, this sequencing contradiction will need settling.
- **F5.** §5.1 says every node gives "its symbol and rule" and "its children", yet a multi-reading SPPF node has neither single rule nor single child list. The forest bears this out: a symbol `Node`'s rule lives on each `Alt` (`forest.go:43-57`). The "readings" bullet two lines below resolves it, so I read it as a clarification, not a contradiction. I wouldn't oppose promotion if F holds it.
- **R2, R3, R-P14, R-P15, F4, F6, P10, N3.** Answered or correctly routed. I checked F4 against the live text: "none left" now treats the tied readings as survivors, so G8 applies.

## Paragraphs that did not change, re-read

- **§8's resolve bullet** ("Where `resolve` cannot tell (`fs.Maybe` …) it keeps both"). It's consistent with the new settling: `resolve` keeps both only where no tag says.
- **§5.3 row A.** It now lists G1 and G1a. G1a's grading means the ratchet's oracle subject must run `infer`, which makes a chart command depend on `infer`. That's A's work, now assigned.
- **§2's tables.** Unchanged and still correct.
- **§5.2's "What `infer` keeps … its project index".** Still describes test-only code (C5, residual).

## What I did not re-examine

- Chalk `script/` (C13) is still unmeasured.
- Why the 613 `true`/`false`-style sites stay ambiguous even though the loader imports the bundle under `use 5.42.0`. I suspect a chart gap that A's measurement will show.
- P's strict-subs wording in §5.2. It's a ruling, and it's P's lens.
- The open chain, G3/G7 timings, and the rulings text on PR perigrin/pvm#773.
