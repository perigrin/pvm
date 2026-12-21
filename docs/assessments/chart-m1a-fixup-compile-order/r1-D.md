# Round 1, participant D (direction): M1a §4.2 row C amendment

**Recommendation:** modify. The direction is right; one blocking defect in what the amendment says it amends.

**Read:** `docs/plans/2026-12-21-chart-m1a-fixup-compile-order-amendment.md` at commit 062b495d (blob e5768bf1), worktree `.claude/worktrees/asm` at origin/pu bd77cb2c. Read against the accepted `2026-12-06-chart-m1a-declarations-design.md` §4.2, `2026-12-13-chart-consumer-api-design.md` (§3 G8, §5.1, §5.2, line 9), rulings.md lines 346, 417 and 455–470, issues bed5 (a), b553 (b), b761 (c) and b932 (d), and `forest/forest.go`, `forest/branches.go`, `cst/sppf.go` and `load/begin.go`.

## Direction (my lens)

**Deciding in compile order and keeping one branch is the right move, and it is closer to perl than row C was.** toke.c decides each of these points while it lexes, using whatever the compiler has put into the symbol table up to that point. A mechanism that decides each point once the loader has applied every effect ending before it is a model of perl. Row C decides after the whole loading pass and needs an argument to show it reaches the same result. Under the chart's goal ("what does perl do?") the amendment makes the mechanism match perl's own, where before only the result matched. I checked the case where this matters most, a BEGIN inside the same statement as the point, on perl 5.42.0:

```
$ cat d1.pl
my $x = do { BEGIN { *main::foo = sub { 7 } } 1 } + foo / 2; #/;
$ perl -MO=Deparse,-p d1.pl
(my($x) = (do { sub BEGIN { (*foo = sub { 7; }); } 1 } + foo(/ 2; #/)));
$ printf 'my $x = 1 + foo / 2; #/;\n' | perl -MO=Deparse,-p
(my($x) = (1 + ('foo' / 2)));
```

The declaration takes effect partway through the statement, at the BEGIN's `}`, which comes before the point. §3's claim that every declaration in force at a byte "comes from a statement compiled before it" holds if a BEGIN block counts as a statement, and perl treats it as one: Deparse shows it as `sub BEGIN`.

**Retiring the all-branches parse loses nothing a ruled consumer is owed.**
- *infer and G8.* The consumer-API decision (line 9; §5.2) already replaced keep-both-and-mark with "taken as absent". perigrin ruled "We can't 'keep both' since one reading is nonexistent". It also says `infer` never chooses a fact (§5.2), and a branch point is decided by a fact. So under the rules already in force, no branch point would ever have reached G8 as two surviving readings. Deleting the code removes something no ruled path could reach.
- *The SPPF.* `grep -rln "Branching: *true"` outside tests finds only `forest/forest.go` itself. No production consumer has ever had a branching forest under `cst.SPPF`. `cst/sppf.go:83` has a `Joins` path, but nothing calls it outside tests.
- *Cost.* Retiring it also removes the dense-file blow-up that perigrin accepted only as a reported cost ("Branching cost on dense files": 3,000 points take 32 s). That is a gain the amendment does not claim. See D4 for whether the re-parse brings it back.

**Does the subject answer the question it was asked?** It mostly does. The ruling offered "a short amendment to row C". §2 bullet 2's "Before it handles a statement that ends past a branch point" and bullet 3's "Nothing is reloaded, and statements already processed are kept" are loader mechanics. They are ruled ("Re-parse is fine"), but they are issue (c)'s to specify (D3). Saying that the lattice holds "a point inside another reading" (§2 bullet 1) goes beyond the old row C. It is ruled ("Yes, on bebf's terms"), so I accept it.

## Findings

**D1 — blocking. §0 (Amends) and §4: the amendment does not say which text it replaces, and the accepted §4.2 is left contradicting it.**
The amendment says it changes "the two bullets under 'What follows' that describe it", but it does not name them. Read with this amendment, the accepted §4.2 still contains four claims that the amendment makes false:
- the heading "(decided: a branching token stream, decided after loading)";
- bullet 1: "both readings are held and the site is marked";
- bullet 2's second sentence: "keeps both branches and is marked". The consumer-API decision already superseded this, but the amendment should say so where it applies;
- bullet 4: "M1a teaches them [`forest.build`, `Narrow`, resolve, `ChartRefusal`] a branching one". Once one branch is kept, each of those reads one linear decided path, and only the fix-up reads the lattice.

That is at least three bullets and a heading, not "two bullets". §4 quotes only bullet 2's first sentence as unchanged, which suggests what the author meant but does not state it.
*Consequence if it ships:* a reader of the accepted decision cannot tell which sentences are still in force. Issue (d) cites §4.2 to delete code, and the README-first steps in (b) to (d) cite §4.2 as the authority. This is a defect in what the subject asserts, so it is blocking even though the fix is small.
*Fix:* name each replaced sentence, including the heading and bullet 4, and give the text that replaces it.

**D2 — residual (issue b553/b761 or follow-up). Retiring the all-branches parse removes the cheap signal that a decision came from a gap; the fix-up should record it instead.**
Take a point decided because a fact was taken as absent, for example an XS module with no `.tpm`. The only diagnostic is at the `use`, and the site where the reading changed is silent. Two consumers would want the site named. One is G8's "the declaration to add to a `.tpm`" (consumer-API G8). The other is an editor hover saying why `/` was read as division. The all-branches parse never gave this either, so nothing has been lost yet. But the fix-up is the only place that knows "decided at byte N by name X, which is a loader gap". Recording that costs one field and needs no second branch. This is not an argument for keeping the all-branches parse.

**D3 — residual (move to b761). §2 bullets 2–3 carry loader mechanics, and "statement" is ambiguous.**
"Before it handles a statement that ends past a branch point" gives the right answer for d1.pl only if "statement" means the loader's units (use/BEGIN; `File.statements`, `load/begin.go:289`). If it means the enclosing top-level statement, the point in d1.pl is decided before the BEGIN is applied, and the result is wrong. Issue (c) already says it correctly: "any `use` or `BEGIN` that ends past the next branch point". The decision should state the property and leave the procedure to (c): each point is decided under exactly the compile-time effects that end before its byte. Add d1.pl to (c)'s red tests. I did not check whether today's loader reads a BEGIN nested inside an expression.

**D4 — residual (b553). The re-parse cost was measured only where few decisions differ from the plain lex. (d)'s flip of the undeclared default could make it O(points × file).**
(b) starts from the plain path and re-parses "only when a decision changes it". The plain lexer reads an undeclared word followed by `/`, `&`, `%`, `<` or `<<` as taking a term. Once (d) flips the default, every undeclared point differs from the plain path. A file with many of them would then re-parse once per point. That is the same cost class as the all-branches blow-up this amendment retires. The corpora do not show it: of 275 decisions, 16 differ from the plain lex, and at most 3 re-parses were needed per file. A synthetic dense file would. For example, (b) could decide every point up to the next loader effect before re-parsing once. This does not belong in the decision; (b) should get a dense-file timing test like the one the "Branching cost" ruling used.

**D5 — residual (ec46, psc onto the chart). For the editor, positions now decide tokens, not only resolution.**
`cst.Parse(src, scope)` decides points under the scope it is given. Facts in that scope carry byte positions. If an editor reuses a scope from before a keystroke, positions shift, and decisions can change silently. They can also differ from what the loader would decide for that buffer. §5.5 had the same exposure for resolve, but here a stale position changes the token stream. psc's editor path should re-derive the scope on each keystroke, or map positions through the edit. The milestone that moves psc should own that; this decision should not.

**D6 — residual (evidence). The spike decided no point inside a module.**
`cut -d'|' -f2 bed5-cmp.tsv | grep -c '\.pm'` gives 0. All 275 decisions are in top-level test files (229 in perl.git, 46 in T1), and the 11 rows without a perl verdict are `not-reached`. §3's sentence is accurate as worded ("at all 264 points perl reaches"). Issue (c) claims "Modules go through the same `imports` loop" and has no measurement behind it. (c) needs a test with a point inside a loaded module.

**D7 — residual (wording). "the consumer API never exposed them" (§3).**
This is true in practice: nothing outside `forest` ever passes `Branching: true`. On a branching forest, though, `SPPF` did read `Joins`. "No consumer ever parsed with branching on" is the accurate form.

## Axes

1. **Codebase:** the amendment matches what is there. Nothing calls `parseBranches` except the opt-in path in `forest.go:196–235`. The loader's statements are use/BEGIN units read from the forest.
2. **Architecture:** it is consistent with "Adopt branching + fix-up", "Build it as if Unread brings nothing", "Incremental loader", "Re-parse is fine" and "Retire it, amend §4.2". D1 is the one case where the accepted text and the amendment, read together, contradict.
3. **Direction:** right. It follows perl's own compile order. It retires code that no ruled consumer can reach. It removes a cost that had only been accepted, not wanted.

Not checked: whether today's loader reads a BEGIN nested in an expression (D3), and timings on a dense file (D4). Both are left to the issues.
