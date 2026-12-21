# Round 3, participant L (loader codebase): M1a §4.2 row C amendment

**Recommendation:** accept. I release L-N1 and L-N2. Revision 3 introduced nothing I hold as blocking. §3's heredoc exception is true as worded: measured against perl 5.42.0, the case it describes is real. But it names the narrower of two causes. The one that operates today is that the loader reads no code in a heredoc body at all, and it does so silently (L-N5, residual). Two new wording residuals (L-N6, L-N7) go to the ledger.

Revision read: `docs/plans/2026-12-21-chart-m1a-fixup-compile-order-amendment.md` at commit 8cd4bd97 (blob 287e27dc), branch `docs/assess-m1a-fixup`, worktree `.claude/worktrees/asm`. I read the subject first and the diff last. M1a's header is read at 8cd4bd97. Code is origin/pu bd77cb2c, which the branch only adds docs to. Perl is 5.42.0.

Probes run from scratch tests added with `go test -overlay`, so no tree file changed. The tests are in `/tmp/claude-0/-home-user/f57559af-f6d7-50b1-b4d1-2c3218e70a25/scratchpad/probeL/` (`probe2_test.go`, `TestProbeL5`). The perl inputs are `hb.pl` and `hc.pl` in the same place.

## The coordinator's question: is §3's heredoc exception true as worded?

The exception: "It does not where: … the code sits in a heredoc body, which perl compiles before the rest of its marker line, so byte order is not compile order there (row C has the same limit)".

**There is no branch point inside heredoc code.** This is my round-2 result, extended. The on-demand lattice has no node with more than one edge in any of these:
- `print <<E;\n@{[ foo /2/ +1 ]}\nE`
- `print <<"E";\n${\ foo /2/ +1 }\nE`
- `use List::Util qw(max);\nprint <<E;\n@{[ max /2/ +1 ]}\nE`, where `max` is imported

`foo /2/ +1;` outside a string forks at byte 0. So "the code" cannot be the point itself. Read that way, the exception would be vacuous rather than false.

**A deciding declaration in a heredoc body is a real case, and perl confirms the exception's reason.** This is the case the wording covers:

```
$ cat hb.pl
print <<E . foo /2/ +1;
@{[ do { BEGIN { *foo = sub { @_ } } 1 } ]}
E
$ perl -MO=Deparse hb.pl     →  … . foo(/2/ + 1);
$ (the same without the BEGIN) →  … . 'foo' / 2 / 1;
```

The BEGIN block is at a later byte than `foo`, yet perl compiles it first and reads `foo` as a sub. So "perl compiles [the body] before the rest of its marker line" and "byte order is not compile order there" are both true. The chart has a point at `foo` (fork at byte 12). "Row C has the same limit" is also true, since row C is positional too.

**The operating cause is wider than the stated one.** The loader at bd77cb2c gives `decls=[] unread=[] skipped=[]` for hb.pl. It does not read the BEGIN block in the body at all. It also gives nothing for the same BEGIN when the point comes after the heredoc's end (`print <<E;\n@{[ do { BEGIN { *foo = sub { @_ } } 1 } ]}\nE\nfoo /2/ +1;`). There, byte order and compile order agree, and perl still reads `foo(/2/ + 1)`.

The exception's wording, "the code sits in a heredoc body", still covers that case. Its explanation, "which perl compiles before…", does not. So the clause is true but its reason is partial, and the case also falls under §3's own qualifier, "wherever the loader has read what perl compiled before the point". That is not blocking. See L-N5 for the silence.

## My blocking findings from round 2

**L-N1, §5 bullet 2: the gap diagnostic's site.**

What a fix had to change:
- the site named, so that compile-time code is placed at its own source;
- every place the amendment restates the diagnostic's site. There is only bullet 2.

Now: "…and the loader's gap diagnostic sits at its source: the `use`, or the `BEGIN` block." That meets my bar, "at the statement or `BEGIN` block that brings it in". The loader puts a computed glob's gap at the BEGIN block's end (`Unread{Module:"BEGIN", Pos:75}`, round 2), and an unreadable module's gap at the `use`.

One edge remains. A class declaration's `:isa`, and an attribute whose handler perl calls at compile time, sit among the loader's blocks (`beginBlock.what`). Their gaps sit at the declaration's end under `Module` "class" or "attribute" (begin.go:1546–1557). "Its source" covers them; the colon list does not name them. That is residual wording (L-N6).

**Released.** I may be biased toward my own bar.

**L-N2, §3 "gives perl's branch" without exception.**

What a fix had to change:
- §3's sentence;
- consistency with §5 bullet 2 (taken as absent) and bullet 1 (lifted only where the declaration is known);
- the no-forest gap.

Now: "…gives perl's branch wherever the loader has read what perl compiled before the point. It does not where: a deciding fact cannot be known, and is taken as absent (§5, 'What follows' bullet 2); … or the file's plain path has no forest…". This agrees with bullet 1's new "wherever the deciding declaration is known" and with bullet 2.

**Released.** It meets my suggested text, and goes further with the heredoc and no-forest exceptions.

## What revision 2 broke, as revision 3 rewrites it

**"Was:" quotes, word for word against M1a at 64420d21:**
- Bullet 1 is now quoted whole and matches line 77.
- Bullet 4 matches line 80, with the citation elided.
- §8's fourth bullet matches line 151 from "tables before the scope swap".
- The rest are unchanged from round 2 and still match.
- M1a's Amended-by line now names every changed text. It says "bullets 1, 2 and 4" where only bullet 2's second sentence changes, which is close enough and is A's to judge.

**The "Now:" texts:**
- **Bullet 1.** True. It moves Kegler's case under bullet 2 and so does not reintroduce keep-both.
- **Bullet 2.** True, with the L-N6 edge.
- **Bullet 4.** "read one linear token stream: the decided path." True of the target state. The dead citation and "still do" are gone, which closes my L-N4 residual.
- **§3's consumer sentence.** "`forest.Parse` never turned branching on, and nothing outside `internal/chart` may import `forest`." True at bd77cb2c: `ParseWith` passes `Options{}`, and `TestNoConsumerImportsChartInternals` enforces the import rule. This closes L5's wording.

**L-N7 (residual, wording), §5 §8 fourth bullet, Now: "…and the fix-up decides each point before any forest stage reads the stream."** The bullet is a proviso on the order of issues. As an order of issues it is already false: bebf landed forest stages that read a branching stream (`parseBranches`, behind `Options.Branching`) before any fix-up existed. As a run-time property it is true once (d) lands. The intent is clear. Sharper: "…and `forest.Parse` reads a branching stream only after the fix-up has decided it."

## Unchanged paragraphs, read again

- **§2.** Unchanged, and still matches `session.imports` and the byte-keyed `Result`.
- **F4** ("only the decided path is parsed" overstates, since the loader parses the plain path first): I agree it is wording. The loader parses the plain path until the first decision; the parse it finally reads is the decided one.
- **§3's four listed differences.** These were re-checked against perl in round 2 and are unchanged. P-N4 says the fourth is narrower than perl. A narrower example is not false, so residual is right.

## New findings

**L-N5 (residual → a loader issue or (c)).** The loader reads no code in a heredoc body, so a BEGIN block or `use` compiled there leaves no `Decl`, no `Unread` and no `Skipped` (hb.pl and the post-heredoc variant above). A point it decides is then decided as if the fact were absent, but silently. That goes against bullet 2's "gap diagnostic … at its source" and M1a's anti-goal "decided silently where no declaration can be known". This predates the amendment and row C shares it, so it is not blocking. It needs an issue: either read heredoc-body code, or record an `Unread` at the heredoc.

**L-N6 (residual, wording), §5 bullet 2.** A class `:isa` or a compile-time attribute handler is also a gap source, and the loader records it at the declaration's end. "Its source" covers it; "the `use`, or the `BEGIN` block" could say "or other compile-time code". Its blocking twins, A-N1, P-N2 and F1, belong to A, P and F.

## Ledger

I read every row, the new ones included:
- I promote none.
- The heredoc rows A-N4 and P-N3 belong to A and P. My evidence above supports releasing them: the wording is true. I keep L6 residual and note that L-N5 is its stronger form.
- My open residuals: L2, L3, L4, L7 and L8 → (c)/(d); L-N3 → (c); L-N5 → issue; L-N6 and L-N7 wording. L-N4 and L5 are closed by revision 3's text.

I did not check: corpus-wide runs; how often heredoc bodies hold compile-time code in the corpora.
