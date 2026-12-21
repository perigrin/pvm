# Assessment minute: M1a amendment, branch points decided in compile order

- **Subject:** `docs/plans/2026-12-21-chart-m1a-fixup-compile-order-amendment.md`, amending `docs/plans/2026-12-06-chart-m1a-declarations-design.md` (accepted at `64420d21`).
- **Revisions assessed:** round 1, revision 1 (`062b495d`, blob `e5768bf1`, on pu at `bd77cb2c`); round 2, revision 2 (`dc7dee82`, blob `fceb423f`); round 3, revision 3 (`8cd4bd97`, blob `287e27dc`); round 4, revision 4 (`373d30ea`, blob `b845be1f`); round 5, revision 5 (`847c843b`, blob `b494d783`).
- **Date:** 2026-12-21.
- **Session:** crochet:assess (discernment). perigrin asked for it: "Run the assess". The rulings behind the subject are in `docs/assessments/chart-precedence-v2/rulings.md`.
- **Author and drafter:** the bed5 worker drafted the subject from its scoping report. The orchestrator committed it, made revision 2, and drafts this minute. The orchestrator raises no finding; participants confirm the minute.
- **Participants, round 1:** D (direction), A (architecture and rulings), L (loader codebase), P (perl 5.42.0 semantics). All are fresh subagents. Reports are in `docs/assessments/chart-m1a-fixup-compile-order/` as `r1-D.md`, `r1-A.md`, `r1-L.md` and `r1-P.md`.
- **Participants, round 2:** D, A, L and P resumed, plus F, a fresh reader that did not read the minute or the round-1 reports before writing. Reports are `r2-D.md`, `r2-A.md`, `r2-L.md`, `r2-P.md` and `r2-F.md`.
- **Participants, round 3:** D, A, L, P and F resumed, plus G, a fresh reader that did not read the minute or earlier reports before writing. Reports are `r3-D.md`, `r3-A.md`, `r3-L.md`, `r3-P.md`, `r3-F.md` and `r3-G.md`.
- **Participants, round 4:** D, A, L, P, F and G resumed, plus H, a fresh reader that did not read the minute or earlier reports before writing. Reports are `r4-D.md`, `r4-A.md`, `r4-L.md`, `r4-P.md`, `r4-F.md`, `r4-G.md` and `r4-H.md`.
- **Participants, round 5:** D, A, L, P, F, G and H resumed, plus I, a fresh reader that did not read the minute or earlier reports before writing (I disclosed that a grep printed one line of this minute; it did not open the minute). Reports are `r5-D.md`, `r5-A.md`, `r5-L.md`, `r5-P.md`, `r5-F.md`, `r5-G.md`, `r5-H.md` and `r5-I.md`.
- **Models:** every participant ran on opus. The more capable model was not used, because perigrin asked to lower its usage.
- **Verdicts, round 1:** D modify, A modify, L modify, P modify.
- **Verdicts, round 2:** D modify, A modify, L modify, P modify, F modify.
- **Verdicts, round 3:** L accept; D, A, P, F and G modify.
- **Verdicts, round 4:** D, L, P, F, G and H accept; A modify.
- **Verdicts, round 5:** all eight accept.
- **Outcome of round 1:** no fixed point. The earliest possible fixed point is round 2. The bound is 8 rounds.
- **Outcome of round 2:** no fixed point. Every round-1 blocking finding is released by its raiser; revision 2's new text raised new blocking findings. The next round is 3. The bound is 8 rounds.
- **Outcome of round 3:** no fixed point. Every round-2 blocking finding is released except A-N1, which A keeps. The next round is 4. The bound is 8 rounds.
- **Outcome of round 4:** no fixed point. Every round-3 blocking finding is released except A-N6, which A keeps for bullet 1's second sentence only. No new blocking finding; no promotion. The next round is 5. The bound is 8 rounds.
- **Outcome of round 5:** fixed point. No blocking finding is held, none is new (the fresh reader I included), and no residual was promoted. The subject is accepted at revision 5 (`847c843b`).

Round 1 raised 5 blocking findings (D 1, A 2, L 1, P 1) and 23 residual findings (D 6, A 7, L 7, P 3). The blocking findings fall into two groups:
- what the amendment replaces (D1, A1, A2);
- §3's claim that the outcome is unchanged and has "one difference" (L1, P1).

The direction was not challenged. D, A, L and P each say that deciding points in compile order and keeping one branch is the right move.

## Between rounds 1 and 2

Revision 2 answers the five blocking findings and nothing else:
- **D1, A1, A2:** the Amends line names every text that changes: §1 item 3, §4.2's heading, row C's cell, bullets 1, 2 (second sentence) and 4 of "What follows", and §8's third bullet. A new §5 gives each replaced text and its replacement.
- **L1, P1:** §3 is retitled "How the outcome compares with row C". It now says the mechanism follows perl's compile order, and lists the four known places where that differs from deciding after loading: compile-time code on a discarded branch, a `use` seen only on a kept reading, a point inside a module during a circular `use`, and a point inside a module after the importer has declared a sub in its package. "One" is dropped.

No residual was answered in the subject.

Round 2: D released D1, A released A1 and A2, L released L1, and P released P1. Each says it may be biased toward finding its own bar met. All five participants checked §5's seven "Was:" quotes against the accepted M1a text and found them exact. New blocking findings: 13, by raiser D 2, A 4, L 2, P 3, F 3 (counting F's separately). They reduce to six defects, all in text revision 2 added or left unamended:
- bullet 2's "Now:" puts every gap diagnostic at a `use`, though for compile-time code it sits at the `BEGIN` block (A-N1, P-N2, L-N1, F1);
- bullet 4's "Now:" keeps citations of a test and a README section removed in `21bf13c0`, and "still do" is false (D-N1, A-N2, F2);
- §8's fourth bullet still asks for branching-stream forest stages (D-N2, F2);
- M1a's Amended-by line still names only row C (A-N3);
- bullet 1's "Now:" says the fix-up keeps perl's reading in Kegler's case (P-N1);
- §3's "gives perl's branch" has no exception, and its "the consumer API never exposed them" is false (A-N4, P-N3, L-N2, F3).

Promotions: A and P each promoted L6 (heredoc bodies) into A-N4 and P-N3 and hold it there. L, its raiser, reports that the chart's lattice has no branch point inside interpolated heredoc code today and keeps L6 itself residual. A and P hold the promoted form. F raised F3 independently; it covers D7 and L5's wording.

## Between rounds 2 and 3

Revision 3 answers round 2's blocking findings and nothing else:
- bullet 2's diagnostic sits "at its source: the `use`, or the `BEGIN` block";
- bullet 4's "Now:" drops the dead citations and "still do";
- §8's fourth bullet is added to the Amends line and to §5;
- M1a's Amended-by line names every changed text;
- bullet 1's "Now:" gives the whole bullet, and lifts the limit only where the deciding declaration is known, with Kegler's case under bullet 2;
- §3 names its three exceptions (a fact that cannot be known, a heredoc body, the no-forest gap), and its consumer sentence says no consumer could reach the other branches.

Round 3: D released D-N1, D-N2 and D7; A released A-N2, A-N3 and A-N4 and closed A3, and kept A-N1; L released L-N1 and L-N2 and recommends accept; P released P-N1 to P-N3; F released F1 to F3. New blocking findings reduce to three defects:
- §8's fourth bullet and row C's "Now:" say the fix-up decides before anything is parsed, though it reads resolve's lookup over the current path's parse and re-parses (D-N4, A-N5, P-N5, F-N1, G1). D and A each promote F4 into their finding; F keeps F4 itself residual.
- bullet 2's list of where a gap sits is incomplete against the compile-time-state amendment (A-N1, kept).
- bullet 1's "Perl's parse is among the readings" and its second sentence overclaim (A-N6). F judged bullet 1's revision-3 text true; A holds A-N6, and only A releases it.

L reports §3's heredoc exception true as worded (perl compiles a BEGIN in the body before the point on the marker line; probe `hb.pl`). D corrected its own round-2 heredoc probe and reached the same conclusion. L's evidence supports releasing the promoted L6 copies; A (A-N4) released its copy; P released P-N3.

## Between rounds 3 and 4

Revision 4 answers round 3's blocking findings and nothing else:
- row C's "Now:" says the fix-up reads the parse of the path decided so far and the path is re-parsed when a decision changes it;
- §8's fourth bullet states an order of issues: the fix-up lands before `forest.Parse` decides by default;
- bullet 2's gap sits "at its source, where `2026-12-14-chart-compile-time-state-amendment.md` places it";
- bullet 1 says perl's parse is among the readings the lexer emits, and the fix-up keeps perl's reading wherever the loader has read what perl compiled before the point.

Round 4: D released D-N4 and its promoted F4; A released A-N1, A-N5 and its promoted F4; P released P-N5; F released F-N1; G released G1. L closed L-N6 and L-N7. A keeps A-N6 for bullet 1's second sentence only: "wherever the loader has read what perl compiled before the point" still claims perl's reading in two of §3's exceptions, a heredoc body and the no-forest gap. A's proposed answer is to add an exception pointing at §3. G judged bullet 1 consistent with §3; A holds A-N6, and only A releases it. H, the fresh reader, raised no blocking finding and confirmed by perl 5.42.0 probe the heredoc limit and the fourth listed difference, and from `bed5-cmp.tsv` the 264 points (275 rows, 11 not reached by perl).

## Between rounds 4 and 5

Revision 5 answers A-N6 and nothing else: bullet 1's second sentence adds "except where `2026-12-21-chart-m1a-fixup-compile-order-amendment.md` §3 says it does not". It names the file rather than "§3" because once applied the text sits in M1a, which has its own §3 (D-N5).

Round 5: A released A-N6 and D released D-N5. Every participant accepts. I, the fresh reader, raised no blocking finding; it confirmed all eight "Was:" quotes, the code claims, and by perl 5.42.0 probe the heredoc limit and the circular-`use` and cross-package differences. A, D, F and H each noted, as a wording residual, that "which lifts" in bullet 1 now sits after the exception clause (A-N8, D-N7, F-N2, H4); "for those sites" fixes the intended reading.

## Fixed point

Reached at round 5 on revision 5 (`847c843b`, blob `b494d783`). The orchestrator did not author the decision's direction and raised no finding; D, A, L, P, F, G, H and I are neither the author nor roles that hold no view.

Outstanding residuals and where each goes:
- **Issue (b), (c) or (d):** D3, D4, D6, L2 to L4, L7, L8, P3, P4, G3, L-N3, P-N6, H3, I4.
- **New issue:** L-N5, the loader reads no code in a heredoc body and records nothing.
- **ae4c (the no-forest gap):** H1.
- **ec46/ec5a:** D5.
- **Ledger only, wording or covered:** the remaining open rows, including A-N7, A-N8, D-N6, D-N7, F-N2, G2, G4, H2, H4, I1 to I3, L6, P-N4 and P-N7.

## Ledger

| id | raiser | round | class | section | consequence if it ships | evidence | status | revision |
|---|---|---|---|---|---|---|---|---|
| D1 | D | 1 | blocking | Amends, §4.2 | accepted §4.2's heading and bullets 1, 2 and 4 still say keep-both and decide after loading; issues (b)–(d) cite §4.2 | r1-D.md | released round 2 | 1 |
| A1 | A | 1 | blocking | Amends | "Only §4.2 changes" is false: §1 item 3 and §8's third bullet are also stale | r1-A.md | released round 2 | 1 |
| A2 | A | 1 | blocking | Amends | the changed bullets are not named and no replacement text is given | r1-A.md | released round 2 | 1 |
| L1 | L | 1 | blocking | §3 | "one difference" is false: BEGIN, `use lib` and pragmas on a discarded branch also differ; a `use` only on a kept non-plain reading is missed today | r1-L.md, probe `foo /1;#/; BEGIN {…}` | released round 2 | 1 |
| P1 | P | 1 | blocking | §3 | the equivalence and "one difference" are false for points inside modules: a circular `use`, a sub the importer declared first | r1-P.md, probes in scratchpad `assessP/` | released round 2 | 1 |
| D2 | D | 1 | residual | — | the fix-up should record that a decision came from a gap fact, for G8 and hover | r1-D.md | open → (b)/(c) | 1 |
| D3 | D | 1 | residual | §2 | "statement that ends past a point" is loader mechanics, and ambiguous for a nested BEGIN | r1-D.md | open → (c) | 1 |
| D4 | D | 1 | residual | §2 | re-parse cost after (d)'s default flip may grow with points × file length; needs a dense-file timing test | r1-D.md | open → (b) | 1 |
| D5 | D | 1 | residual | — | for the editor, positions now decide tokens, so a scope reused across keystrokes can change decisions | r1-D.md | open → ec46/ec5a | 1 |
| D6 | D | 1 | residual | §3 | the spike decided no point inside a module | r1-D.md | open → (c) | 1 |
| D7 | D | 1 | residual | §3 | "the consumer API never exposed them" should say no consumer parsed with branching on | r1-D.md | open (wording) | 1 |
| A3 | A | 1 | residual | §3 | the ruled no-forest known gap is not among the differences listed | r1-A.md | open | 1 |
| A4 | A | 1 | residual | §3 | the cited spike is not in the tree, ran the reload loop rather than the re-parse, and decided only top-level files | r1-A.md | open | 1 |
| A5 | A | 1 | residual | §2 | relies on "Yes, on bebf's terms (Recommended)" (nested points) without citing it | r1-A.md | open | 1 |
| A6 | A | 1 | residual | Rulings | "superseded row C's keep-both-and-mark" points at row C; the text is in bullet 2 | r1-A.md | open | 1 |
| A7 | A | 1 | residual | §4 | M1a's recorded reason for C over A no longer separates them in outcome | r1-A.md | open | 1 |
| A8 | A | 1 | residual | §2, §3 | implementation detail belongs in the issues | r1-A.md | open | 1 |
| A9 | A | 1 | residual | — | M1a has no link back to the consumer-API decision that partly supersedes it (older gap) | r1-A.md | open | 1 |
| L2 | L | 1 | residual | §2 | the loader's plain scanner (`scanAs`) must read the decided path; add the Fcntl case as a test | r1-L.md | open → (c) | 1 |
| L3 | L | 1 | residual | §2 | loader state keyed by forest node or token index must be rebuilt after a re-parse | r1-L.md | open → (c) | 1 |
| L4 | L | 1 | residual | §2 | no evidence yet for points inside a module | r1-L.md | open → (c) | 1 |
| L5 | L | 1 | residual | §3 | retiring the all-branches parse also leaves `Forest.Joins` and cst's `branchSpan`/`edgeAt` dead | r1-L.md | open → (d) | 1 |
| L6 | L | 1 | residual | §3 | inside a heredoc body byte order is not compile order; row C has the same limit | r1-L.md | residual for L; promoted by A (A-N4) and P (P-N3) | 1 |
| L7 | L | 1 | residual | §2 | a file whose plain path has no forest loads nothing (the ruled known gap) | r1-L.md | open → (c), 01a2997b-ae4c | 1 |
| L8 | L | 1 | residual | §2 | nothing yet tests that the loader and `forest.Parse` decide alike | r1-L.md | open → (d) | 1 |
| P2 | P | 1 | residual | §3 | a `&`-prototype check-time refusal reads the prototype after a BEGIN in the arguments; not modelled today | r1-P.md | open (ledger) | 1 |
| P3 | P | 1 | residual | §3 | the spike's 264 matches do not test this mechanism | r1-P.md | open → (c) | 1 |
| P4 | P | 1 | residual | §2 | nested `use` and BEGIN count as statements; when points after the last `use` are decided | r1-P.md | open → (c) | 1 |
| D-N1 | D | 2 | blocking | §5 bullet 4 | the Now text cites a removed test and README section, and "still do" is false | r2-D.md | released round 3 | 2 |
| D-N2 | D | 2 | blocking | Amends, §5 | M1a §8's fourth bullet still asks for branching-stream forest stages | r2-D.md | released round 3 | 2 |
| D-N3 | D | 2 | residual | M1a header | M1a's Amended-by line describes revision 1 | r2-D.md | raised as A-N3 by A | 2 |
| A-N1 | A | 2 | blocking | §5 bullet 2 | every gap diagnostic is placed at a `use`; a BEGIN write's gap sits at the write | r2-A.md, `begin.go` | kept round 3; see row below | 2 |
| A-N2 | A | 2 | blocking | §5 bullet 4 | as D-N1 | r2-A.md | released round 3 | 2 |
| A-N3 | A | 2 | blocking | M1a header | M1a's Amended-by line gives only row C as the scope | r2-A.md | released round 3 | 2 |
| A-N4 | A | 2 | blocking | §3 | "gives perl's branch" is false for heredoc bodies (L6 promoted) and facts taken as absent | r2-A.md, perl probe | released round 3 | 2 |
| L-N1 | L | 2 | blocking | §5 bullet 2 | as A-N1 | r2-L.md, probe `Unread{Module:"BEGIN", Pos:75}` | released round 3 | 2 |
| L-N2 | L | 2 | blocking | §3 | "gives perl's branch" contradicts §5's taken-as-absent and the no-forest gap | r2-L.md | released round 3 | 2 |
| L-N3 | L | 2 | residual | — | a module's scope is file-wide today; issue (c) must make it positional for §3's module cases | r2-L.md | open → (c) | 2 |
| L-N4 | L | 2 | residual | §5 bullet 4 | as D-N1 | r2-L.md | open | 2 |
| P-N1 | P | 2 | blocking | §5 bullet 1 | claims Kegler's case gets perl's reading; contradicts bullet 2 | r2-P.md | released round 3 | 2 |
| P-N2 | P | 2 | blocking | §5 bullet 2 | as A-N1 | r2-P.md | released round 3 | 2 |
| P-N3 | P | 2 | blocking | §3 | "gives perl's branch" overclaims: unknowable facts, heredoc bodies (L6 promoted), no-forest gap | r2-P.md | released round 3 | 2 |
| P-N4 | P | 2 | residual | §3 | the fourth listed difference is narrower than perl: any earlier declaration in any file counts | r2-P.md | open | 2 |
| F1 | F | 2 | blocking | §5 bullet 2 | as A-N1 | r2-F.md, `begin.go` | released round 3 | 2 |
| F2 | F | 2 | blocking | §5 bullet 4, §8 | as D-N1 and D-N2 | r2-F.md | released round 3 | 2 |
| F3 | F | 2 | blocking | §3 | "the consumer API never exposed them" is false: the SPPF shows every branch through `Node` (`TestSPPFViewOnBranchingLattice`) | r2-F.md | released round 3 | 2 |
| F4 | F | 2 | residual | §5 row C | "only the decided path is parsed" overstates: the plain path is parsed first | r2-F.md | open | 2 |
| D-N4 | D | 3 | blocking | §5 §8 bullet 4 | "decides each point before any forest stage reads the stream" contradicts §2 and the no-forest gap; F4 promoted | r3-D.md | released round 4 | 3 |
| A-N1 | A | 2 | blocking | §5 bullet 2 | kept in round 3: "the `use`, or the `BEGIN` block" omits `no`, `class`, start-up reads and calls perl makes | r3-A.md | released round 4 | 3 |
| A-N5 | A | 3 | blocking | §5 §8 bullet 4, row C | as D-N4, and row C's "only the decided path is parsed"; F4 promoted | r3-A.md | released round 4 | 3 |
| A-N6 | A | 3 | blocking | §5 bullet 1 | "Perl's parse is among the readings" false once one path is parsed; second sentence contradicts §3's heredoc exception | r3-A.md | released round 5 | 3 |
| P-N5 | P | 3 | blocking | §5 §8 bullet 4 | as D-N4 | r3-P.md | released round 4 | 3 |
| P-N6 | P | 3 | residual | §5 bullet 2 | a compile-time attribute handler is an implicit `use attributes`; whether the loader sees it is (c)'s | r3-P.md | open → (c) | 3 |
| P-N7 | P | 3 | residual | §3 | the heredoc exception should clearly cover a point on the marker line | r3-P.md | open (wording) | 3 |
| L-N5 | L | 3 | residual | §3 | the loader reads no code in a heredoc body and records nothing; predates the amendment | r3-L.md, `hb.pl` | open → new issue | 3 |
| L-N6 | L | 3 | residual | §5 bullet 2 | class `:isa` and attribute handlers are gap sources the list does not name | r3-L.md | open (covered by A-N1's answer) | 3 |
| L-N7 | L | 3 | residual | §5 §8 bullet 4 | the bullet is about issue order; as D-N4 | r3-L.md | open | 3 |
| F-N1 | F | 3 | blocking | §5 §8 bullet 4 | as D-N4 | r3-F.md | released round 4 | 3 |
| G1 | G | 3 | blocking | §5 §8 bullet 4, row C | as A-N5 | r3-G.md, `begin.go` `buildAs` | released round 4 | 3 |
| G2 | G | 3 | residual | M1a anti-goal, row A | ambiguous at unknowable sites; covered by "Build it as if Unread brings nothing" | r3-G.md | open (ledger) | 3 |
| G3 | G | 3 | residual | — | a nested BEGIN before the point in the same statement needs a test | r3-G.md | open → (c) | 3 |
| G4 | G | 3 | residual | M1a header | Amended-by says bullet "2", not its second sentence | r3-G.md | open (wording) | 3 |
| A-N7 | A | 4 | residual | §5 bullet 1 | calls the lexer's output perl's "parse" where "segmentation" is meant | r4-A.md | open (wording) | 4 |
| D-N5 | D | 4 | residual | §5 bullet 1 | relies on §3 for its exceptions; once applied, M1a has no such §3 | r4-D.md | released round 5 | 4 |
| D-N6 | D | 4 | residual | §5 bullet 4 | "the decided path" is loose for resolve, which reads the path decided so far | r4-D.md | open (wording) | 4 |
| H1 | H | 4 | residual | §3 | the no-forest limit diverges from perl only outside package main | r4-H.md | open → ae4c | 4 |
| H2 | H | 4 | residual | M1a header | as G4 | r4-H.md | open (wording) | 4 |
| H3 | H | 4 | residual | §5 bullet 2 | no test yet that an XS sub with no `.tpm` gets its gap at the `use` | r4-H.md | open → (c) | 4 |
| A-N8 | A | 5 | residual | §5 bullet 1 | "for those sites" follows the exception clause and could be read as the excepted sites | r5-A.md | open (wording) | 5 |
| D-N7 | D | 5 | residual | §5 bullet 1 | "which lifts" could attach to the exception | r5-D.md | open (wording) | 5 |
| F-N2 | F | 5 | residual | §5 bullet 1 | as D-N7 | r5-F.md | open (wording) | 5 |
| H4 | H | 5 | residual | §5 bullet 1 | as D-N7; two sentences would read more easily | r5-H.md | open (wording) | 5 |
| I1 | I | 5 | residual | §3 | the 264 points come from the re-load spike, not the incremental loader | r5-I.md | open (ledger) | 5 |
| I2 | I | 5 | residual | §5 §1 item 3 | "compile order" without the heredoc qualification given elsewhere | r5-I.md | open (wording) | 5 |
| I3 | I | 5 | residual | §5 bullet 4 | "README changes first" no longer names a change | r5-I.md | open (wording) | 5 |
| I4 | I | 5 | residual | — | (c) should test a `use` nested in a BEGIN ahead of a branch point | r5-I.md | open → (c) | 5 |
