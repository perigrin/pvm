# Round 2, participant F (fresh reader): M1a §4.2 row C amendment, revision 2

**Recommendation:** modify. Two blocking findings in §5 "Now:" text (F1, F2) and one in §3 (F3). Each is a false claim or a contradiction, and each has a one-line fix. The direction and §3's list of differences hold.

**Revision read:** `docs/plans/2026-12-21-chart-m1a-fixup-compile-order-amendment.md` at commit `dc7dee82`, blob `fceb423f`, in `/home/user/pvm/.claude/worktrees/asm`. The amended text is `docs/plans/2026-12-06-chart-m1a-declarations-design.md` at the same commit. Its passages are unchanged since `64420d21`, apart from the status and "Amended by" header lines. I did not read the minute or any `r1-*` report.

## §5 "Was:" quotes, checked word for word

| Item | Source line | Quote matches |
|---|---|---|
| §1 item 3 | 19 | yes ("…so the declarations pick among them after loading, at the positions perl's compile order gives them.") |
| §4.2 heading | 60 | yes |
| Row C cell (§1 of the amendment) | 68 | yes. The source also has no final period. |
| What follows, bullet 1 | 77 | yes |
| Bullet 2, second sentence | 78 | yes. The ellipsis stands for "(an XS sub with no `.tpm`, compile-time code that rewrites the symbol table)". |
| Bullet 4 | 80 | yes. The ellipsis stands for "(`TestForestLinearLatticesOnly`; README, \"Linear lattices only\")". |
| §8, third bullet | 150 | yes |

All seven quotes are faithful. The problems are in three of the "Now:" texts and in one sentence of §3.

## Findings

**F1, blocking. §5, bullet 2's "Now:". The diagnostic does not always sit at the `use`.**
The replacement keeps the sentence's parenthetical, so the amended text reads: "A site whose deciding declaration cannot be known (an XS sub with no `.tpm`, compile-time code that rewrites the symbol table) is decided with that fact taken as absent, and the loader's gap diagnostic sits at the `use`." The second example is a `BEGIN` block, not a `use`. The loader records an unread glob assignment in a BEGIN block as a `Skipped` at the block's end:
- `internal/chart/load/begin.go:143`: `Skipped{Line: blk.line, Pos: blk.end, …}`
- `begin.go:736`: `globAssignment + " not read"`

`Unread.Pos` belongs to imports only (`load.go`, `type Unread`). Read literally, the "Now:" text puts the diagnostic for `BEGIN { *foo = … }` at a `use` that need not exist.
*Consequence:* an implementer looks for a `use` to attach the diagnostic to and finds none, or the decision states a false fact about the loader.
*Fix:* "…sits at its source: the `use`, or the BEGIN block." Issue 01a29987-b553 has the same phrase ("at its source, the `use`"). That copy is residual and belongs to the issue.

**F2, blocking. §5, bullet 4's "Now:" against §8's fourth bullet, which is left unamended. They contradict, and the cited evidence is gone.**
The "Now:" says forest.build, forest.Narrow, resolve, ChartRefusal and the readings count "read one linear token stream (…), and still do". The amendment's header says the other sections are unchanged. So §8's fourth bullet still reads: "…and the forest stages accept a branching stream before the lexer emits one." The amendment keeps the lexer emitting every segmentation (§2, first bullet; §4). The amended M1a therefore both makes issue order wait on the forest stages accepting a branching stream and says they never do.
"Still do" is also false of the code today:
- Commit `21bf13c0` is "chart: teach forest.Build and Narrow a branching lattice".
- `internal/chart/forest/branches.go`'s ABOUTME says "Parse's stages after Build read a branching lattice branch by branch: resolve, ChartRefusal and SubjectFacts".
- The citations behind the ellipsis no longer exist. `git log -S TestForestLinearLatticesOnly` shows the test removed, and `grep -rn "Linear lattices only" internal/` finds nothing.

*Consequence:* the amended M1a contradicts itself on issue order, and it cites a test and a README section that are gone.
*Fix:* also amend §8's fourth bullet (for example "…tables before the scope swap, and the fix-up decides a point before the lexer's branching is turned on by default"), and add it to the header's list. In bullet 4, say "read one linear token stream: the decided path" without "still", or drop the dead citations.

**F3, blocking. §3, "the consumer API never exposed them: not `Forest.Root`, `SPPF.Root()` or `Node[N]`".**
Under `forest.ParseWith(…, Options{Branching: true})`, an exported entry point that `cmd/g7` calls, the SPPF view does show every branch:
- `internal/chart/cst/sppf_branching_test.go`'s ABOUTME: "every branch's readings show through Node, by bytes".
- `TestSPPFViewOnBranchingLattice` pins this.
- `cst/sppf.go:80-126` reads `Forest.Joins` so that `Node.Span` names each branch's bytes.

The interface's shape did not change, which is what the consumer-API decision's §5.1 promises (line 116). But the readings of the other branches were exposed through `Node[N]`.
*Consequence:* the argument for retiring the all-branches parse rests in part on a false sentence.
*Fix:* "no consumer reads the others: none passes the option that parses them, and the consumer API's shape (`Forest.Root`, `SPPF.Root()`, `Node[N]`) does not change." Or delete the clause. "No consumer reads the others" carries the argument by itself.

## §3's list of differences, checked

- **The general claim.** "A point's decision depends only on declarations and features in force at its byte, and every one of those comes from code compiled before it." It holds. I found no case where a decision reads something compiled later in the same statement, since a `use` or BEGIN cannot sit inside the statement that holds the point.
- **Compile-time code on a discarded branch.** True by definition of the mechanism.
- **A `use` only on a kept non-plain reading.** True. For example, an undeclared `foo <<EOF;` is a heredoc on the plain reading, and perl's reading is a shift, which makes the next line's `use` code.
- **A point inside a module during a circular `use`.** True. I measured it on perl 5.42.0. `AA.pm` is `use BB; sub foo;` and `BB.pm` is `use AA; sub t { AA::foo / 25 } # /`. Running `perl -I. -e 'use AA; … coderef2text(\&BB::t)'` gives `'AA::foo' / 25`: division, decided before AA's `sub foo` is compiled. Row C, deciding after loading, would see `foo` declared and read a pattern.
- **A sub declared in the module's package by the importer.** True. I measured it on 5.42.0 with `Foo.pm` holding `sub t { my $x = bar / 25; 1 } # /;`:
  - `sub Foo::bar; use Foo;`: Foo.pm fails to compile, because `/` is read as a pattern.
  - `use Foo; sub Foo::bar;`: `'bar' / 25`.
- **"Under today's loader it matched perl 5.42.0 at all 264 points perl reaches."** Matches the spike data. `bed5-cmp.tsv` has 264 `eq` rows, plus 11 that perl does not reach.

I found no further difference. This list is not proof of completeness. In particular, the spike decided top-level files only, as the sentence about 264 points implies.

## Residuals (for the issues, not the subject)

- **R1. Row C "Now:", "only the decided path is parsed".** Under issue b's loop, the plain path is parsed first and re-parsed only when a decision changes it. The final parse is the decided path, but the plain path is parsed on the way. A sharper phrase would be "one branch is kept per point". Its effect is small. If the orchestrator reads "only" as a claim about the work done rather than the result, it becomes blocking.
- **R2. Issue 01a29987-b553 repeats F1's phrase** "at its source, the `use`". Correct it there.

## Probes

- `git show dc7dee82:docs/plans/2026-12-21-chart-m1a-fixup-compile-order-amendment.md`, and `grep -n` of each "Was:" phrase in the M1a design. Lines are given in the table above.
- `grep -n "Skipped{" internal/chart/load/begin.go` gives lines 143 and 210.
- `git log --oneline -S TestForestLinearLatticesOnly` gives `21bf13c0`, among others.
- `head -30 internal/chart/cst/sppf_branching_test.go`.
- The perl 5.42.0 probes for differences 3 and 4 are in the scratchpad `f2probe/` directory.
- `awk -F'\t' '{print ($2==$3)?"eq":"ne"}' bed5-cmp.tsv | sort | uniq -c` gives 264 `eq` and 11 `ne`, all of them `not-reached`.
