# Assessment minute: M1a amendment, branch points decided in compile order

- **Subject:** `docs/plans/2026-12-21-chart-m1a-fixup-compile-order-amendment.md`, amending `docs/plans/2026-12-06-chart-m1a-declarations-design.md` (accepted at `64420d21`).
- **Revisions assessed:** round 1, revision 1 (`062b495d`, blob `e5768bf1`, on pu at `bd77cb2c`).
- **Date:** 2026-12-21.
- **Session:** crochet:assess (discernment). perigrin asked for it: "Run the assess". The rulings behind the subject are in `docs/assessments/chart-precedence-v2/rulings.md`.
- **Author and drafter:** the bed5 worker drafted the subject from its scoping report. The orchestrator committed it, made revision 2, and drafts this minute. The orchestrator raises no finding; participants confirm the minute.
- **Participants, round 1:** D (direction), A (architecture and rulings), L (loader codebase), P (perl 5.42.0 semantics). All are fresh subagents. Reports are in `docs/assessments/chart-m1a-fixup-compile-order/` as `r1-D.md`, `r1-A.md`, `r1-L.md` and `r1-P.md`.
- **Models:** every participant ran on opus. The more capable model was not used, because perigrin asked to lower its usage.
- **Verdicts, round 1:** D modify, A modify, L modify, P modify.
- **Outcome of round 1:** no fixed point. The earliest possible fixed point is round 2. The bound is 8 rounds.

Round 1 raised 5 blocking findings (D 1, A 2, L 1, P 1) and 23 residual findings (D 6, A 7, L 7, P 3). The blocking findings fall into two groups:
- what the amendment replaces (D1, A1, A2);
- §3's claim that the outcome is unchanged and has "one difference" (L1, P1).

The direction was not challenged. D, A, L and P each say that deciding points in compile order and keeping one branch is the right move.

## Between rounds 1 and 2

Revision 2 answers the five blocking findings and nothing else:
- **D1, A1, A2:** the Amends line names every text that changes: §1 item 3, §4.2's heading, row C's cell, bullets 1, 2 (second sentence) and 4 of "What follows", and §8's third bullet. A new §5 gives each replaced text and its replacement.
- **L1, P1:** §3 is retitled "How the outcome compares with row C". It now says the mechanism follows perl's compile order, and lists the four known places where that differs from deciding after loading: compile-time code on a discarded branch, a `use` seen only on a kept reading, a point inside a module during a circular `use`, and a point inside a module after the importer has declared a sub in its package. "One" is dropped.

No residual was answered in the subject.

## Ledger

| id | raiser | round | class | section | consequence if it ships | evidence | status | revision |
|---|---|---|---|---|---|---|---|---|
| D1 | D | 1 | blocking | Amends, §4.2 | accepted §4.2's heading and bullets 1, 2 and 4 still say keep-both and decide after loading; issues (b)–(d) cite §4.2 | r1-D.md | answered in rev 2, open | 1 |
| A1 | A | 1 | blocking | Amends | "Only §4.2 changes" is false: §1 item 3 and §8's third bullet are also stale | r1-A.md | answered in rev 2, open | 1 |
| A2 | A | 1 | blocking | Amends | the changed bullets are not named and no replacement text is given | r1-A.md | answered in rev 2, open | 1 |
| L1 | L | 1 | blocking | §3 | "one difference" is false: BEGIN, `use lib` and pragmas on a discarded branch also differ; a `use` only on a kept non-plain reading is missed today | r1-L.md, probe `foo /1;#/; BEGIN {…}` | answered in rev 2, open | 1 |
| P1 | P | 1 | blocking | §3 | the equivalence and "one difference" are false for points inside modules: a circular `use`, a sub the importer declared first | r1-P.md, probes in scratchpad `assessP/` | answered in rev 2, open | 1 |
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
| L6 | L | 1 | residual | §3 | inside a heredoc body byte order is not compile order; row C has the same limit | r1-L.md | open (ledger) | 1 |
| L7 | L | 1 | residual | §2 | a file whose plain path has no forest loads nothing (the ruled known gap) | r1-L.md | open → (c), 01a2997b-ae4c | 1 |
| L8 | L | 1 | residual | §2 | nothing yet tests that the loader and `forest.Parse` decide alike | r1-L.md | open → (d) | 1 |
| P2 | P | 1 | residual | §3 | a `&`-prototype check-time refusal reads the prototype after a BEGIN in the arguments; not modelled today | r1-P.md | open (ledger) | 1 |
| P3 | P | 1 | residual | §3 | the spike's 264 matches do not test this mechanism | r1-P.md | open → (c) | 1 |
| P4 | P | 1 | residual | §2 | nested `use` and BEGIN count as statements; when points after the last `use` are decided | r1-P.md | open → (c) | 1 |
