# Round 2, participant F (fresh reader)

**Revision read:** `4e6aca8f`, `docs/plans/2026-12-13-chart-consumer-api-design.md` (read with `git show 4e6aca8f:...`). Code checked against origin/pu `02a681cb`, and perl claims against `/opt/perl-5.42.0/bin/perl`.

**Recommendation: modify.** The direction holds. Two findings are blocking, and both can be fixed in a sentence or a table cell: one about which milestone grades `infer`'s choice, and one promoting P8.

**Blocking count: 2** (F1 is new; F2 promotes P8).

## What I checked and found true

I found these true, so nobody needs to re-check them:

- §2's table and kind counts match `evidence-multi-reading-sites.md`: 267/270 with 3 `parsent`, 52/110, 19/543, 3/5, 163/2,275, 597/45, 812/689/613.
- The RD-consumer table matches a grep of non-test imports of `tamarou.com/pvm/internal/parse`: lower 13, infer 6, psc 8, conformance 5, ratchet 5, g7 1, and chart `load` 2 + `lex`/`forest`/`tpm` 1 each. psc has exactly 52 `parse.Node` references.
- `lower` is 2,696 non-test lines and `infer` is 6,812. `lower/node.go` has 47 node structs ("about 45").
- `featuresAfter` (`internal/chart/lex/lex.go`) is block-scoped through `scopes`, and returns `mayBeOn()` for a `use` of a module that is not a quiet pragma. §5.2a describes it correctly.
- On 5.42.0, `{ use List::Util qw(max); } print max 1,2` deparses to `print &max(1, 2);`. That confirms §5.2a's export scoping.
- `forest.CollapseAbove = 1 << 10` only counts and never drops readings (`forest/readings.go`), as §5.2a says. The ratchet key `readings-collapsed` exists.
- `baseline.txt`: `oracle-exact-chart 8524`, `oracle-wrong 0`.
- `infer.Reanalyze(prev, f, pos, damaged []string, …)` exists, and psc finds damage by `damageFromTreeDiff`/`damageFromRepair` before inference (`internal/psc/incremental_analyze.go`), as §5.3 A says.
- `lower.Hole` exists, and `resolve` reads `fs.Maybe` (`forest/resolve.go`).
- Every ruling the subject quotes is on origin/pu verbatim. #769, #770 and #771 have all merged, so the header's pointer to the PRs is stale. That one is cosmetic.

## Findings

### F1: blocking. §3 G1 against §5.3: nothing grades `infer`'s chosen reading until C, so "throughout" passes vacuously through A and B

- **Section:** §3 G1, §5.3's Rows column, and §6's anti-goal "`oracle-wrong` above 0 at any point".
- **What the subject says:** G1 requires "`oracle-wrong` is 0 throughout, and it covers the reading `infer` keeps". This clause is A8/P3's answer. §5.3, however, gives G1 to **C** and gives A only G5, G7 and G8. No milestone's Delivers column names the work of making the oracle grade `infer`'s kept reading:
  - A delivers tags, the API, `infer`, G8, the `psc` move and re-keyed refusals.
  - C delivers RD's retirement.
- **Evidence:** today the ratchet grades the chart subject on the forest (`internal/chart/cmd/ratchet/oracle.go`, which sums `g.Sites["chart"][…][parseoracle.BucketWrong]`).
  - At a site the forest holds several ways, `parseoracle` scores the subject as hedged. That bucket is `BucketWider`, never `BucketWrong` (`parseoracle/compare_facts.go`, `decideMarker`).
  - Nothing in A changes what the ratchet grades. So once `infer` starts choosing at A, `oracle-wrong` stays 0 and `oracle-exact` stays at 8,524 whatever `infer` chooses.
- **Consequence if it ships:** A's central behaviour is `infer` choosing perl's reading, including by "type errors too". That behaviour ships, and `psc` runs on it through A and B, with no measure of whether the choices match perl.
  - Under the umbrella's rule, A only has to "leave the rest no worse". The figures that would show it worse cannot move.
  - The anti-goal "`oracle-wrong` above 0 at any point" cannot be detected between A and C.
  - The clause A8 added passes before its work exists, for two milestones.
- **Smallest fix:** put G1, or at least its "covers the reading `infer` keeps" clause, in A's Rows and Delivers. It can stay in C's Rows for the parts that need RD gone.

### F2: blocking, promoting P8. §5.2's "which §5.2a makes a small residue" is contradicted by the subject's own §2

- **Section:** §5.2, the paragraph "The cost of 'type errors too'".
- **What the subject says:** the cost "arises only where declarations leave more than one reading, which §5.2a makes a small residue."
- **Evidence:**
  - §2's chalk figures were measured *with* the loader's declarations (`load.Load`), so imported subs are already applied. What §5.2a adds is hint tags: features, `strict` and `warnings`. Its exports "reach the chart as they do today". `strict` and `warnings` do not change a parse. The only kinds a feature decides are `sub` bodies with or without signatures, and anonymous subs. §2 itself says that kind is "absent from chalk".
  - Chalk's measured residue is 2,275 sites in 163 of 224 files. It is dominated by 812 `Class->new` sites, decided by whether a sub exists; 689 `sub` name sites; and 613 bareword-or-`FUNC0SUB` sites. §5.2a removes essentially none of it.
  - Example: the 613 include `true` at `Chalk/Bootstrap/Bindings.pm:155`. That file starts `use 5.42.0;`. On 5.42.0, `perl -MO=Deparse -e 'use 5.42.0; my $x = true;'` gives `my $x = !0;`, so the bundle's lexical `builtin::true` decides it. That is a `use VERSION` import, not a hint tag (`internal/chart/load/builtins.go` already carries `builtinBundle`).
  - The subject does not measure the residue. It defers the measurement ("Measured at A's start") while asserting the result.
- **Consequence if it ships:**
  - The cost of a ruling perigrin accepted is stated as small when the subject's own data says it covers about three quarters of chalk's files. Wherever a type error separates the readings, a user's bug can steer the choice instead of being reported.
  - The paragraph's call, "no extra note", is the orchestrator's. perigrin should weigh it against the true size.
  - This is a false claim in the subject, which is the brief's blocking test, and it bears on a ruling's cost. That is why I would not stand aside on it.
- **Smallest fix:** say the residue is unmeasured and on §2's data probably large in chalk. Then either keep "no extra note" with that stated, or take it back to perigrin with P10.

## Residuals (new)

- **F3:** §5.3 gives G3 to B, but "Incremental reparse stays optional, built after C only if G3 fails without it". If G3 fails at B, B cannot close, yet the remedy is scheduled after C. A chart full parse of `edit5k.pl` was about 42 ms (umbrella §2), so this probably never bites. → B's decision.
- **F4:** §8 says "A node whose readings all fail is a diagnostic". Under §5.2's "None left" rule, when every reading contradicts a declaration and none has a type error, no diagnostic is named. This supports P9, but I class it as an edge case. → A's refinement.
- **F5:** §5.1 gives every node "its symbol and **rule**" and "its children". For an SPPF node with several readings, the rule and children belong to each reading, not to the node. → wording, builder.
- **F6:** The header says the later rulings "are in perigrin/pvm#769, #770 and #771". All three are merged on origin/pu. → cosmetic.

## Ledger residuals: promote or not

- **P8:** promoted (F2).
- **P9:** not promoted. It is an edge case (perl's reading contradicting a declaration implies a wrong declaration), and F4 adds a supporting note.
- **A10:** not promoted. The anti-goal "RD … compared against after this decision" is literally breached by the ratchet's RD subject and G4's "5× RD's time" until C. §4.4 makes the intent ("nothing new is built against it") clear to a planner.
- **C10, C7, C12, C13, P5, P6, P7:** not promoted. Each is how A is done or sized, not something the decision states wrongly.
- **A5, A11 to A13, C5, C6, C8, C9, C11:** not promoted. They are implementation or refinement material.
- **A9, P10:** perigrin's to decide, so not mine to promote.

## What I did not examine

- I ran no ratchet, oracle, census or `make test`, and measured nothing new. F2's size argument rests on §2's evidence plus one deparse.
- I did not read `r1-*.md`, only the ledger.
- I did not check chalk `script/` acceptance (C13), the G7 timing, or the be50, be66 and be81 issues.
- I did not verify that `true` at `Bindings.pm:155` stays ambiguous for the reason I gave. I showed only that §5.2a's hint tags are not what decides it.
