# Round 3, participant G (fresh reader)

**Recommendation:** modify. One blocking finding (G1): the replacement text for §8's fourth bullet, and the last clause of row C's replacement, say that no parse happens before the fix-up decides. The amendment's own §2 and issue (b) say the reverse: the fix-up decides from a parse of the current path. Everything else I checked holds.

**Revision read:** `docs/plans/2026-12-21-chart-m1a-fixup-compile-order-amendment.md` at commit `8cd4bd97`, blob `287e27dc` (revision 3). I also read M1a, `docs/plans/2026-12-06-chart-m1a-declarations-design.md`, at the same commit, including its changed "Amended by" line. I did not read the minute or any r1-/r2- report.

## What I checked and found true

- **Every §5 "Was:" quote matches M1a word for word**, at M1a lines 19 (§1 item 3), 60 (heading), 68 (row C, also quoted in the amendment's §1), 77 (bullet 1), 78 (bullet 2's second sentence), 80 (bullet 4), 150 and 151 (§8). The ellipses drop only leading text, or the parenthetical that bullet 2 and bullet 4 carry.
- **The header's list of amended texts, §5's eight entries and M1a's "Amended by" line all name the same eight texts.** The header says "2 (its second sentence)", M1a's line says "2". See G4.
- **§3's three exceptions hold on perl 5.42.0:**
  - Heredoc. `print <<"E", foo / 1; #/;` followed by the body `${\ do { sub foo; 1 } }`: perl reads `foo(/ 1; #/)`. Without the body's `sub foo;` it reads `('foo' / 1)`. So a declaration in the body, which comes later in byte order, decides a point on the marker line.
  - Unknowable facts: covered by the ruling "Build it as if Unread brings nothing".
  - No forest: "Known gap, test + issue (Recommended)" is in rulings.md, line 467.
- **§3's module differences hold on perl 5.42.0:**
  - Importer's declaration. `lib/M.pm` holds `package M; sub g { foo / 1; #/` ... `}`. `sub M::foo; use M;` gives `foo(/ 1; #/)`. `use M; sub M::foo;` gives `('foo' / 1)`.
  - Circular `use`. `lib/A.pm` holds `package A; use B2; sub A::foo;` and `lib/B2.pm` holds `package B2; use A; sub g { A::foo / 1; #/ }`. `require A` gives `('A::foo' / 1)` in B2::g, and `require B2` gives `A::foo(/ 1; #/)`.
- **"264 points perl reaches" is right.** `bed5-cmp.tsv` has 275 rows: 11 that perl does not reach, 264 where perl and the spike agree, and 0 where they differ.
- **Every ruling quoted in the header appears verbatim in rulings.md** (grep -cF finds each once or more). "Retire it, amend §4.2 (Recommended)" says the amendment lands before (c), and the amendment says so too.
- **`forest.Parse` never turns branching on.** `Options` zero value at `forest/forest.go:178`; `Branching` is read only in `ParseWithOptions`.
- **`load.Result` has a gap channel**, `Unread` (load.go:630–640), so bullet 2's "the loader's gap diagnostic" names something that exists.

## Findings

### G1 (blocking): §5's "§8, fourth bullet" Now, and the last clause of row C's Now, contradict §2

**The texts in question.**
- §8's fourth bullet, Now: "…and the fix-up decides each point before any forest stage reads the stream."
- Row C's Now: "…and only the decided path is parsed: one branch is kept per point."

**They contradict the amendment and the code:**
- §2 bullet 2: "The fix-up applies resolve's lookup". M1a's "What follows" bullet 4, both Was and Now, names resolve as one of the forest stages that read the token stream. So a forest stage reads the stream as part of the fix-up deciding, not after it.
- §2 bullet 3: "When a decision changes the token stream, the loader re-parses the file's decided path". A re-parse means the path was parsed once before the decision.
- Issue (b) 01a29987-b553, "The shape": "start from the plain path, and take each point on the current path in byte order. At each point, ask the caller for the scope in force at its byte, given the current path's forest and stream. Build a resolver over the current path…". The fix-up cannot run without a forest of an undecided path.
- The loader today. `load/begin.go` `buildAs` runs `forest.Narrow`, `recognize.Recognize` and `forest.Build` over the whole file's stream (lines 80–94) before `File.statements` reads any `use` or `BEGIN`. Issue (c) keeps that first whole-file parse and re-parses on a change.
- Row C's "only the decided path is parsed" is therefore false at every point decided away from the plain path. bed5's spike found 16 such points (issue (c)). The plain path was parsed there, and that parse was thrown away.

**Also, §8's bullet sets the order of issues** ("The order of issues, provided …"). The Now clause is a claim about what happens at run time, not an order of issues. Read literally as a condition the issues must meet, no order meets it, because (b)'s fix-up is built on forest stages.

**If it ships,** M1a's "Left to the builder" sets a condition that the decided mechanism breaks by construction. A builder who follows it literally would have to decide points without a parse, which is option A or B, not C.

**Small fix.** I don't prescribe the wording; two possible shapes:
- §8: "…tables before the scope swap, and the fix-up lands before `forest.Parse` decides by default".
- Row C: "and only the decided path's parse is kept".

### G2 (residual): M1a's unchanged anti-goal and row A's trade-off read ambiguously against bullet 2's Now

**What M1a still says.**
- Anti-goal, line 134: "Perl's reading missing from the token stream at a point whose segmentation a declaration decides."
- Row A's trade-off cell: "perl's parse can be missing wherever a declaration is unknowable."

**What changed.** Under bullet 2's Now, a site whose deciding declaration cannot be known is decided with that fact absent, and only that path is parsed. So perl's reading is missing from the stream the stages read, which bullet 4's Now calls "the decided path". The lattice still holds it, so the anti-goal survives if "token stream" means the lexer's lattice. The ruling "Build it as if Unread brings nothing" already decided the direction. This is a matter for the ledger, so readers don't take row A's reason for rejection as something that still separates C from A at those sites. Nothing in the subject should change.

### G3 (residual, for issue (c)): a `BEGIN` nested inside the statement that holds the point

On perl 5.42.0, `my $x = do { BEGIN { eval "sub foo {1}" } 1 } + foo / 1; #/;` reads `foo(/ 1; #/)`. Without the BEGIN it reads `('foo' / 1)`.

§2 decides "under the declarations the loader has brought in up to that byte", and that covers this case. But its trigger, "Before it handles a statement that ends past a branch point", could be built at statement granularity and decide before handling the inner block. This example's `eval` string is probably an unknowable fact anyway. A `BEGIN { require X; X->import }` in the same position is not. Issue (c) should have a test for it. It is not a defect in the subject.

### G4 (residual): "bullet 2" against "its second sentence"

The amendment's header says bullet 2 is amended in its second sentence. M1a's "Amended by" line says "bullets 1, 2 and 4" without that qualifier. Nothing contradicts. The M1a line is just less precise.

## Probes

The probe files are in `/tmp/claude-0/-home-user/f57559af-f6d7-50b1-b4d1-2c3218e70a25/scratchpad/g3/`:
- `h0.pl`, `h1.pl`: heredoc;
- `lib/M.pm`, `m1.pl`, `m2.pl`: importer's declaration;
- `lib/A.pm`, `lib/B2.pm`: circular `use`;
- `n0.pl`, `n1.pl`: nested BEGIN.

All were run with `perl -MO=Deparse,-p`, or with `B::Deparse->coderef2text` for the module cases.
