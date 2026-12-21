# Round 4, participant H (fresh reader): M1a fix-up amendment

**Recommendation:** accept. No blocking finding.

Revision read: `docs/plans/2026-12-21-chart-m1a-fixup-compile-order-amendment.md` at commit `373d30ea`, blob `b845be1f`, worktree `/home/user/pvm/.claude/worktrees/asm`. M1a read at the same commit (accepted text `64420d21` plus the "Amended by" line). I did not read the minute or any earlier `r*-*.md` before writing this.

## What I checked

**§5 "Was:" quotes, word for word, against M1a.** All eight match the accepted text: §1 item 3 (line 19), the §4.2 heading (line 60), row C's cell (line 68, quoted in the amendment's §1, minus the cell's lack of a full stop, which the quote keeps), "What follows" bullet 1 (line 77), bullet 2's second sentence (line 78), bullet 4 (line 80, with the parenthesis elided as "(…)"), §8 bullets 3 and 4 (lines 150 and 151). The ellipses cut only leading text or a parenthesis. They change no meaning.

**"Now:" against the rest of M1a.** None contradicts M1a's unchanged text:
- Bullet 5 of "What follows" ("Nothing is injected … nothing is re-lexed") agrees with §2's first bullet and with "re-parsed", not "re-lexed".
- Bullet 3 (the opt-in lexer mode RD never uses) agrees with §4's second item.
- §5.4's "through the §4.2 branch and fix-up" still reads correctly under the new row C.
- §6's anti-goals hold. "A branch point decided other than by the declaration in force at its position" is exactly what the new row C forbids. "decided silently where no declaration can be known" is met by bullet 2's Now: there is a gap diagnostic at its source. That rule comes from `2026-12-14-chart-compile-time-state-amendment.md` (lines 135 to 139, one gap at the write or at the analysed file's `use`). "Perl's reading missing from the token stream" still holds because the lexer still emits every segmentation (§2 bullet 1).
- §6's non-goal "Choosing one reading (M2)" was already compatible with row C's "keeps the branch". The amendment does not move that line.
- Bullet 1's Now sends Kegler's case to bullet 2. That is right: the umbrella (`2026-12-06-chart-replaces-rd-design.md` line 113) gives Kegler's case as the defining example of a declaration that cannot be known.
- Bullet 2's Now is what the consumer-API decision already says. `2026-12-13-chart-consumer-api-design.md` line 9 states that such a site is no longer kept both ways and marked but taken as absent.

**"Now:" true, or what M1a will say once the work lands.** Bullet 4's "read one linear token stream: the decided path" and §8 bullet 4's "`forest.Parse` decides each point by default" describe issues (b) to (d). The ordering in §8 bullet 4 matches the split (b) fix-up, then (d) Parse by default.

**§3 against perl 5.42.0 and the code.**
- *Heredoc: compiled before the rest of its marker line.* Confirmed. `print <<"E" . (foo / 25); # /;` with a body of `@{[ do { BEGIN { eval q{sub foo {1}} } 1 } ]}`: perl gives "Unmatched ) in regex … m/ 25) <-- HERE". The body's BEGIN declared `foo` before perl lexed the `/` that comes earlier in byte order. Without the BEGIN, `-MO=Deparse,-p` gives `('foo' / 25)`.
- *Fourth difference: the importing file's `sub M::bar;` before `use M` is in force inside M.* Confirmed. A `BEGIN` probe in M.pm prints "declared" under `sub M::bar; use M;` and "undeclared" under `use M;` alone.
- *Circular `use`.* Follows from `use` being BEGIN-time. Not separately probed.
- *264 points.* `bed5-cmp.tsv` has 275 rows: 264 where the decision equals perl's, and 11 that perl does not reach (`not-reached`). The figure is correct.
- *"`forest.Parse` never turned branching on, and nothing outside `internal/chart` may import `forest`."* True. `Parse` → `ParseWith` → `ParseWithOptions(…, Options{})` (`forest.go:175`). `Branching` is set only in tests. No non-test or out-of-tree importer of `internal/chart/forest` exists (grep, empty).
- *"The loader already resolves `use` and `BEGIN` in compile order."* True as far as it claims. `session.imports` (`load/begin.go:1445`) interleaves uses and BEGIN blocks by end byte.

## Findings

**H1, residual, §3 third limit ("the file's plain path has no forest").** The ruling ("A decision with no forest", rulings.md line 467) says such a decision reads every word as package main. It diverges from perl only where the package is not main. §3 lists the whole case as one where the mechanism "does not" give perl's branch. That overstates the limit but does not falsify it: it is a "may not" bound, and the ruling names the gap. For the known-gap test in the issue, not the decision.

**H2, residual, M1a's "Amended by" line.** The line says "'What follows' bullets 1, 2 and 4". The amendment replaces only bullet 2's second sentence. The line is less precise than the amendment, but not false. If it is touched again, "bullet 2's second sentence" would match §5.

**H3, residual, bullet 2 Now: XS subs with no `.tpm`.** Bullet 2 places the gap diagnostic "where the compile-time-state amendment places it". That amendment's rule is about compile-time writes it does not know. An XS module's prototypes are set by `XSLoader::load`, which runs during the `use`, so it falls under that rule. Still, nothing yet tests that such a point gets its gap at the `use` and is never silent. That belongs in issue (c)'s tests.

## Not checked

I did not run the spike or any corpus-wide job. I took the 264 figure from `bed5-cmp.tsv` as it stands. I did not probe the circular-`use` case or features (`use feature`) as deciding facts. I did not check the status line's list of round-3 finding ids against the round-3 reports.
