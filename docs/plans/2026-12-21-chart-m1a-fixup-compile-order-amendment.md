# M1a amendment: branch points decided as the loader compiles, one branch kept

**Status:** accepted, 2026-12-21, by crochet:assess fixed point at round 5 on revision 5 (`847c843b`); the outstanding residuals are listed in the minute's "Fixed point" section. Before acceptance: proposed, revision 5. Revision 1 (`062b495d`) was assessed in round 1, revision 2 (`dc7dee82`) in round 2, revision 3 (`8cd4bd97`) in round 3 and revision 4 (`373d30ea`) in round 4. Revision 2 answered round 1's blocking findings D1, A1, A2, P1 and L1; revision 3 answered round 2's: D-N1, D-N2, A-N1 to A-N4, P-N1 to P-N3, L-N1, L-N2 and F1 to F3; revision 4 answered round 3's: D-N4, A-N1, A-N5, A-N6, P-N5, F-N1 and G1; revision 5 answered round 4's: A-N6 (minute: `docs/assessments/chart-m1a-fixup-compile-order.md`).

**Amends:** `2026-12-06-chart-m1a-declarations-design.md`, accepted at revision 4, commit `64420d21`. It changes the text that describes when and how a branch point is decided: §1 item 3, §4.2's heading, row C's cell, bullets 1, 2 (its second sentence) and 4 under §4.2's "What follows", and §8's third and fourth bullets. §5 gives each replaced text and its replacement. The choice of C over A and B, the branching lexer, and what the spike measured are unchanged. So are the other sections and the amendments already made by `2026-12-08-chart-m1a-tpm-grammar-amendment.md` and `2026-12-08-chart-m1a-isa-nonchaining-amendment.md`.

**Amended by:** `2026-12-23-chart-lazy-lattice-amendment.md` (accepted 2026-12-23; the first sentence of §2 and, in §5, of row C's cell: a segmentation is lexed when it is first asked for). `2026-12-23-chart-feature-hook-amendment.md` (accepted 2026-12-23; the last sentence of §2's first bullet: the file is lexed again where a module turns signatures or class on or off).

**Rulings.** perigrin's, recorded verbatim in `docs/assessments/chart-precedence-v2/rulings.md` (chart-consumer-api-a, issue 01a24d84-bed5, 2026-12-21):
- "The loader loop after the re-loading spike": perigrin, "Incremental loader".
- "What \"Incremental loader\" allows": perigrin, "Re-parse is fine (Recommended)".
- "Splitting bed5": perigrin, "Split into (a)–(d) (Recommended)".
- "The all-branches parse and M1a §4.2 row C": perigrin, "Retire it, amend §4.2 (Recommended)". The option as offered: the uncalled all-branches code is deleted, and a short amendment to row C lands as a docs PR before the loader issue.
- Earlier, still in force: "Adopt branching + fix-up (Recommended)" (2026-12-06), which chose row C, and the consumer-API decision's "Build it as if Unread brings nothing", which already superseded row C's keep-both-and-mark for a declaration that cannot be known.

Everything below that is not quoted from perigrin is the orchestrator's proposal.

## 1. What row C says

"At each point where toke.c's choice depends on what a name is, the chart's lexer emits both segmentations and the token stream branches until they rejoin. The chart parses every branch. After every module is loaded, a fix-up pass applies each declaration from its position (§5.5) and keeps the branch perl's compile order gives"

## 2. What the mechanism now is

- **The lexer still emits every segmentation.** The chart's lattice, lexed once on demand, holds each reading a declaration could give a word, including a point inside another reading. Nothing is injected into the lexer and nothing is re-lexed.
- **Points are decided during loading, in compile order.** The loader already resolves `use` and `BEGIN` in compile order. Before it handles a statement that ends past a branch point, it asks the fix-up to decide that point. The fix-up applies resolve's lookup and the features in force, under the declarations the loader has brought in up to that byte.
- **The decided path is re-parsed.** When a decision changes the token stream, the loader re-parses the file's decided path and reads its later statements from it. Nothing is reloaded, and statements already processed are kept. A `use` on a discarded branch is never compiled, and a module named only there is never loaded.
- **One branch is kept per point.** `forest.Parse` decides each point by the same fix-up, under the positional scope the loader gives, and parses the one decided path. The parse of every branch, bebf's all-branches parse, is retired.

## 3. How the outcome compares with row C

Row C keeps "the branch perl's compile order gives". A point's decision depends only on declarations and features in force at its byte, and every one of those comes from code compiled before it. This mechanism decides each point at that moment of perl's compile order, so it gives perl's branch wherever the loader has read what perl compiled before the point. It does not where: a deciding fact cannot be known, and is taken as absent (§5, "What follows" bullet 2); the code sits in a heredoc body, which perl compiles before the rest of its marker line, so byte order is not compile order there (row C has the same limit); or the file's plain path has no forest, the ruled known gap ("Known gap, test + issue (Recommended)").

Row C decided after every module was loaded, which differs from perl wherever what gets compiled depends on a decision, or a point inside a module sees only part of what is finally declared. Where they differ, this mechanism follows perl. The differences known are:
- compile-time code on a discarded branch (a `use` or `no`, a pragma, a `BEGIN` block, an `@INC` edit): perl never compiles it, so no module it names is loaded and nothing it declares applies;
- a `use` seen only on a kept reading that the plain segmentation lacks: perl loads it;
- a point inside a module compiled during a circular `use`: perl decides it before the rest of the outer module is compiled;
- a point inside a module after the importing file has declared a sub in the module's package: perl decides it with that sub in force.

Parsing every branch bought nothing a kept branch needs. Once each point keeps one branch, no consumer reads the others, and no consumer did before: `forest.Parse` never turned branching on, and nothing outside `internal/chart` may import `forest`.

bed5's spike checked the decision at every census point: under today's loader it matched perl 5.42.0 at all 264 points perl reaches.

## 4. What does not change

- Rows A and B, and the reasons C was chosen over them.
- The branching lexer: the opt-in mode that RD never enables, with RD's tokens unchanged.
- "With no declaration in force, the fix-up keeps the reading perl gives an undeclared word."
- §5.5's positional imports.
- RD.

## 5. Replacement text

Each replaced text, as accepted, then what M1a now says.

- **§1 item 3.** Was: "…so the declarations pick among them after loading, at the positions perl's compile order gives them." Now: "…so the declarations pick among them as the loader reaches each point in perl's compile order, and one is kept."
- **§4.2's heading.** Was: "(decided: a branching token stream, decided after loading)". Now: "(decided: a branching token stream, decided in compile order)".
- **Row C's cell.** Was: the text quoted in §1 above. Now: "At each point where toke.c's choice depends on what a name is, the chart's lexer emits every segmentation. As the loader compiles the file in perl's compile order, the fix-up decides each point under the declarations and features in force at its byte (§5.5), reading the parse of the path decided so far, and the path is re-parsed when a decision changes it: one branch is kept per point."
- **"What follows", bullet 1.** Was: "Perl's parse is among the readings at every such point, which lifts the umbrella §4.2's stated limit for lexer-fixed sites, Kegler's case included: both readings are held and the site is marked." Now: "Perl's parse is among the readings the lexer emits at every such point. The fix-up keeps the reading perl's compile order gives wherever the loader has read what perl compiled before the point, except where `2026-12-21-chart-m1a-fixup-compile-order-amendment.md` §3 says it does not, which lifts the umbrella §4.2's stated limit for those sites; where the deciding declaration cannot be known, Kegler's case included, the next bullet applies."
- **"What follows", bullet 2, second sentence.** Was: "A site whose deciding declaration cannot be known (…) keeps both branches and is marked, as the umbrella's marked default says." Now: "A site whose deciding declaration cannot be known (…) is decided with that fact taken as absent, and the loader's gap diagnostic sits at its source, where `2026-12-14-chart-compile-time-state-amendment.md` places it."
- **"What follows", bullet 4.** Was: "…read one linear token stream today (…). M1a teaches them a branching one; the README changes first." Now: "…read one linear token stream: the decided path. The README changes first."
- **§8, third bullet.** Was: "How the chart's lexer emits a branch and finds where the branches rejoin, and how the forest stages index a branching stream." Now: "How the chart's lexer emits a branch, and how the decided path is taken from it."
- **§8, fourth bullet.** Was: "…tables before the scope swap, and the forest stages accept a branching stream before the lexer emits one." Now: "…tables before the scope swap, and the fix-up lands before `forest.Parse` decides each point by default."
