<!-- internal/chart/README.md verbatim as of f30dde83, before it was rewritten to describe the directory only; kept here for its process record. -->

<!-- ABOUTME: Orientation for internal/chart, the chart-parser research spike beside internal/parse, under the V2 precedence decision. -->
<!-- ABOUTME: Covers its status, the perly.y grammar, the `.tpm` parser, the loader, the corpora, the ratchet contract, chart/lex, the recognizer, the forest, the oracle facts, the precedence constraint, prectab and the tables. -->

# internal/chart

An Earley chart recognizer for Perl, built as a research spike beside the
recursive-descent parser in `internal/parse` and measured against it. Nothing
outside the spike consumes this tree.

The governing design is `docs/plans/2026-10-30-chart-parser-v2-design.md`, on
the branch `origin/docs/chart-parser-v2-design`. Three later decisions
supersede parts of it, or of one another, and it binds everything they leave
alone. The Chart Parser
Recovery Plan, `docs/plans/2026-11-13-chart-parser-recovery-plan.md` (on the
branch `docs/chart-recovery-plan`), governed the recovery after the waypoint-2
speed stop: it supersedes the design's §2 question, its §10 speed line and its
§9.5 key rule. The V2 decision,
`docs/plans/2026-11-25-chart-precedence-v2-design.md`, moves precedence into
the recognizer (perigrin: "Supersede, bounded"). It reverses every clause of
the governing design that puts precedence after the chart: §2's "conflicts are
kept as ambiguity and resolved in the forest", §6's data flow, which runs
precedence over the forest, §8, rule 6's "after the chart", and rule 12's
"items stay (state, distance)". It also reverses rule 12's scope clause, "Scope
… collapses what remains, after the chart", for library operators: their
readings are narrowed before recognition ("Library operators"), while resolve
still decides the other scope-decided words after the chart. The design's
rule 2 still binds: context enters only before the chart and after it, never
inside Earley items. That rule is about dynamic context, and the context an
item now carries, the canonical spine top, is a fact of the grammar.

The prune decision, `docs/plans/2026-12-04-chart-prune-at-recognition.md`
(milestone `chart-prune-at-recognition`), supersedes part of V2. The
recognizer removes a completion the reduce side has left dead, and `Build`'s
second pass over its forest, which dropped the alternatives of refused rules,
is gone; the per-parent refusal records V2 §4.4 added remain ("The judged
recognizer" under `recognize`, and "The forest"). It also retires, of V2, the
goal "the built forest equals the forest V1 produces" and the anti-goal "a
differential finds a forest that differs from V1's": neither describes the
chart now, which holds every V1 alternative and may hold more, under
perigrin's ruling of 2026-11-28 that perl's own parse must be among the
chart's readings and their number is a cost ("What a difference means",
under the precedence constraint).

## Status: waypoint 2

Waypoint 2 (spec §9.4, milestone `chart-perly-w2`) parses Perl as recursive
descent does. It was stopped on 2026-11-13 by spec §10's long-lived speed
kill, resumed on 2026-11-15 after chart-recovery (below), and finished under
perigrin's ruling that day that no speed ceiling stops it: every speed key is
reported and none is gated but `lex-overhead`'s 1.3.

Waypoint 2 builds, with precedence judged in recognition as the V2 decision
moved it:

- **precedence in the recognizer**: `recognize.New` refuses each completion
  and scan bison's resolutions of `perly.y` forbid, so the chart holds no
  derivation bison would not build, and agrees with bison on every kept
  generated sentence ("The judged recognizer" under `recognize`, and
  `prectab` for the tables it reads);
- **the forest** over a recognized chart, read from the chart's sets, its Leo
  memos, the slipper's closures and the judged recognizer's refusal records,
  so it arrives judged and no precedence pass runs after it (`forest`,
  below). The forest's precedence constraint, `Constrain`, stays as the
  tests' referee, and so does `ConstrainReference` ("The precedence
  constraint");
- **resolve**, keeping a word's readings by the subs the file declares and
  imports and by the features in force ("Scope-decided words");
- **the readings count**, each statement's readings after precedence and
  scope, collapsing a statement above 2^10 ("The forest", Readings);
- **the chart as an oracle subject** and **per-site grading** of the chart
  and recursive descent against perl's committed facts (`forest/facts.go`,
  `cmd/ratchet/oracle.go`): no WRONG site, and the chart's exact sites at or
  above recursive descent's;
- **perl.git `t/`** labelled with the pinned perl's verdicts
  (`testdata/labels/perlgit.txt`) and in the superset population, the
  refusal gates and the grading;
- **library operators**, a library's infix operators read as perl's
  `PLUGIN_*` terminals where a `use` brings them into scope, the lattice
  narrowed to them before recognition ("Library operators").

The V2 decision's verdict reading is
`docs/assessments/chart-perly-w4/verdict/` (issue 01a21447-d2d1), six ratchet
runs interleaved before and after V2, with every run's raw output kept beside
it. It ends `exit: met`: `speed-ratio-aggregate-longlived`'s after-median,
3.0753, is below its before-minimum, 3.3255, and each of the 27 answer keys
reads the same in all six runs.

The prune decision's verdict reading is
`docs/assessments/chart-prune-at-recognition/verdict/`, six ratchet runs
interleaved B A B A B A in one quiet session, before at 2992548e (pu at
refinement) and after at f8c5c431 (every code issue of the milestone merged),
with every run's raw output kept beside it. It ends `exit: met`: on both exit
keys the after-median is below the before-minimum,
`speed-ratio-aggregate-longlived` 2.7416 against 3.2069 and
`speed-stage-forest-aggregate-longlived` 0.6847 against 1.1088. Each of the
27 answer keys reads the same in all six runs, `oracle-wrong` is 0 in every
after run, and `readings-total` reads 633,019 after against 633,017 at the
commit that added it.

Whether the exit holds is what the ratchet and the milestone's criteria say,
read from a run. Speed checkpoint 3's two readings, the whole pipeline timed
on the chart side, are the ratchet's own output in
`testdata/ratchet/checkpoint3.txt`, each under its commit, load and core
count ("The speed protocol"). Compare them with chart-recovery's verdict
reading below, taken on the same host, not with CI's advisory job.

**Parity limits**, each pinned where its section says:

- **Library operators between perl's levels.** An operator recursive descent
  places between two of perl's levels, or at a level no `PLUGIN_*` bucket
  names, groups at the bucket above it ("Library operators", "The parity
  limit").
- **An import has a start and no end.** The 2026-11-10 shortcut "File-wide
  for now" is lifted where an import starts (M1a §5.5, perigrin: "Lift
  file-wide: positional (Recommended)"): `forest.Scope` holds the chart's own
  types, and resolve applies each fact from its position in the package in
  force there. Where it ends is not decided (K12): a lexical import (`use
  builtin`) and a library operator apply past the block whose `use` brought
  them in, and past a `no` ("Resolve", "Library operators";
  `TestResolveLexicalImportEndLimit`). RD's scope,
  which the ratchet converts only for its RD-scope figure (`chart-rdscope`),
  has no positions, so under it a call written before its `use` still reads
  as imported.
- **Other known limits** run both ways: some accept what perl refuses and some
  refuse what perl accepts. Each section's Limits paragraph names its own pinned
  tests. Among them are `TestResolveKnownLimits`,
  `TestResolveFeaturesOpaqueImportLimit` (perl.git's Test-Simple
  `t/regression/10-set_and_dne.t`, refused where perl accepts it),
  `TestLibraryOperatorsLimits` (a library operator is read only where an
  operator is expected, and one spelled as a keyword reads as the keyword, each
  accepting what perl refuses), `TestOracleSubject` and
  `TestPortScopeDecidedKnownLimits`.
- **Grading pools a site at its top-level statement**, in both directions
  (chart-perly-w2-inputs `01a1ed19-0c33`): an interpolated-code hedge over a
  whole block grades a wrong reading inside it WIDER, not WRONG; and a decided
  site anywhere in every top-level statement holding others (for example a
  `sub`, `package` block, bare block, `if`, `for`, `while`, `given`, `unless`,
  `BEGIN`, `class`, `try`, `eval {}`, `do {}` or `my $f = sub {...};`) accounts
  for perl's site of that marker anywhere else in it, so a miss grades EXACT
  where it would grade WRONG at its own statement ("Per-site grading").

**Not built** (spec §13): interleaved lexing beyond the `;` toke.c inserts
where a scope ends, incremental reparse and convergence, and error recovery.
V2 leaves interleaved mode one question for the next decision: the
recognizer's reduce side judges a completion against the lookahead, the
terminals of the next token that can follow the rule's left-hand side, and
interleaved mode, running at lookahead 0, will not have that token yet.

### chart-recovery's verdict reading

At the stop, the aggregate long-lived chart/recursive-descent ratio, with the
forest timed on the chart side, read a median of 3.51 in three quiet readings at 3487d258,
against the limit of 3 (`docs/postmortems/chart-perly-w2.md`). The milestone
`chart-recovery` then brought the recognizer and forest in line with the
literature under the recovery plan, with no speed limit (perigrin's D1: every
key reported, none gated but `lex-overhead`'s 1.3), and ended with one
verdict reading.

**The verdict reading**, 2026-11-14 on pu cd855330 (every R and F issue
merged; R4 dropped by R3's profile; F2's inserted-`;` reuse kept): three quiet
ratchet runs, 08:10–08:16 UTC, each started at a 1-minute load below 3 (0.78,
0.83, 1.53) with no other ratchet, `make test` or `go test` on the machine.
Median (min–max), in recursive-descent units:

| Key | Reading | Plan §4, R1–R3 + R5 + F2 (good / cautious) | The same + F1 at × 0.80 |
|---|---|---|---|
| `speed-stage-lex-aggregate-longlived` | 0.6023 (0.5988–0.6151) | 0.65 | 0.65 |
| `speed-stage-recognize-aggregate-longlived` | 0.7194 (0.7185–0.7244) | 0.71 / 1.00 | 0.71 / 1.00 |
| `speed-stage-forest-aggregate-longlived` | 0.6874 (0.6767–0.6982) | 0.85 / 0.92 | 0.68 / 0.74 |
| sum, lex + recognize + forest | 2.0210 (1.9949–2.0249) | 2.21 / 2.57 | 2.04 / 2.39 |

The floor, lexing alone, is 0.65 in §4's units. Also from the same runs:
`lex-overhead` 1.144 (1.140–1.164), within 1.3; `alloc-per-token-recognize`
1.094 and `alloc-per-token-forest` 0.261 (exact counts, identical in all
three); `gc-cpu-share-chart` 0.1204 (0.1170–0.1205) and `gc-cpu-share-rd`
0.1081 (0.1074–0.1098); `speed-ratio-aggregate-longlived`, lex plus
recognize, 1.3996 (1.3594–1.4130). Every run exited 0 with every gated count
key 0.

**Which comparison is like for like.** §4's figures are in units of the 3.51
kill reading, taken on a different host: the session moved hosts on
2026-11-14, and with no recognizer or forest change between them the quiet
stage sum fell from 3.638 (M1's reading) to 3.1329 (on pu 57caafca), so
readings across the move are not comparable. The like-for-like comparison is
against this host's own quiet reading before any R or F issue, on 57caafca:
lex 0.5980, recognize 1.4246, forest 1.1348, median per-run sum 3.1329. Against it,
recognize fell × 0.505 (§4: × 0.46–0.64 for R1–R3 with R5), forest × 0.606
(§4: × 0.65–0.70 for F2, × 0.52–0.56 with F1 at × 0.80) and lex × 1.007
(unchanged, as §4 assumes). §4's factors applied to the per-stage medians
above (sum 3.1574) project 1.99 (good) to 2.31 (cautious) for R1–R3 + R5 +
F2, and 1.84 to 2.15 with F1; scaled to 3.1329, 1.98 to 2.29 and 1.83 to
2.14. The reading's 2.02 lies inside both ranges: recognition near the
good end, and the forest past F2 alone but short of the F1 row (× 0.606
against × 0.52–0.56). The machine also drifts between
sessions on one commit (recognize read about 0.77 and about 0.90 on
a5498fa4), so only this reading's own three runs bound it. The absolute
comparison is flattered by the host move; the projection is met either way,
and the lowest sum is below 2.57, so nothing is reported under D1.

What chart-recovery changed, each in its own section below:

- **the postdot index** per set core for scan, completion and the Leo test
  (R1; "Postdot index" under `recognize`);
- **no per-node maps or slices** in the recognizer's builder (R2; "No
  per-node maps or slices");
- **Leo eligibility in constant time**, storing only real memos (R3; "Leo
  memos");
- **each set hashed once** in the interner (R5; "Items");
- **a pointer-free forest**, nodes and alternatives as int32 indexes (F1; "A
  node" under `forest`);
- **F2's parts as kept**: first blocks sized from the file, grammar-only data
  once per tables value, and the slipper closures recognition built reused
  for built nodes ("First blocks", "Grammar-only data" and "The slipper's
  `;`").

### Waypoint 1

This is the spike's second attempt. The first (`chart-waypoint`, design
`docs/plans/2026-10-29-chart-parser-design.md`) was stopped on 2026-10-30 by
its speed kill; `docs/postmortems/chart-waypoint.md` records why. Its LR(0)
generator, recognizer, Leo memos and ratchet comparison carry over; Guacamole's
grammar, the SLIF reader, the token cut, chart/lex's predicate mapping and the
conflict probes are gone. Guacamole's CORE.tpm cross-check is replaced by the
`parse.CoreShapes()` cross-check (spec §5.3; "Builtin classes against
`parse.CoreShapes()`", below). Guacamole's snippets stay, as corpus.

Waypoint 1 (spec §9.2) is built, as the milestone `chart-perly-w1`:

- **the grammar**, `perly.y` at perl blead 94e50866 ported over
  `internal/lexer`'s own tokens, the port complete (`ledger-gaps 0`; below);
- **chart/lex**, one table lookup per significant token (`lex`, below);
- **the recognizer** over terminal-set ids, with the `;` toke.c inserts where
  a scope ends (`recognize`, below);
- **perl's verdicts**, the pinned `-DDEBUGGING` perl's labels and its `-DT`
  tokens aligned with pvm's (`offline/`, `testdata/labels/`, `testdata/tdt/`);
- **the cross-checks** of the builtin classes against `parse.CoreShapes()`
  and of the precedence levels against chapter 4 and
  `parse.LevelsAccountedFor()`, each holding a reviewed difference list
  (below);
- **the ratchet**, with spec §9.5's key set and §9.3's speed protocol.

Whether the waypoint's exit holds is what the ratchet and the milestone's
criteria say, read from a run; speed checkpoint readings are recorded in the
milestone, not here, since a timing is true only of the run that took it.
Waypoint 1's speed figure is a lower bound: it can stop the spike, not pass it
(spec §2).

**Not built.** Recognition judges precedence (`recognize.New`) and, but for
the `isa` feature, reads no scope, so a form perl refuses for want of a
declaration is accepted by recognition; the judged chart refuses one perl
refuses only by precedence (`$a <=> $b <=> $c;`), and the sections below name
the scope ones known. Error
recovery and interleaved lexing (spec §13) are not built either.

Some forms perl refuses as grammar fit neither category: nothing in the
tokens the chart reads marks them, so it accepts them. On the corpus there
are 14 such files, which recursive descent accepts too (so no gated key
counts them; they sit in `chart-accepted-perl-refused`): 10
malformed number literals (`08`, `0xap_+2`, `0x_.8`, `0b2`, `0b_` and kin) in
`parsent/Statements-Expressions-Value-Literal-0{05,08..16}` (v0.1
01a18830-730b); `$foo->$ *` and `$foo->$#` in
`parsent/Statements-Expressions-Value-ArrowDerefVariable-00{1,6}`; and `$#`
and `$*` alone in
`parses/Statements-Expressions-Value-NonLiteral-Variable-0{17,24}`. Perl
refuses the last four since 5.30, which removed `$#` and `$*`; the lexer emits
them as ordinary variables (`$foo->$ *` as `Variable "$ *"`, `$foo->$#` as
`Variable "$#"`), a root filed as v0.1 `01a1b717-ad05`.

Two limits hold off the corpus, where the gates cannot see them:

- **Refused where perl accepts.** `$y = x { 1 };` and `sub x {1} $y = x 1, 2;`
  are refused (`perl -c`: syntax OK). After a statement-start token (a file's
  start, `;`, a block's `{` or `}`, a label's colon) the table
  (`grammar/perly.go`, `addStatementX`) gives the word `x` every reading any
  plain word gets there, so `x {1};`, `sub x {} x {1};` and
  `sub x {1} x 1, 2;` are recognized as perl accepts them
  (`TestScopeDecidedParity`), and `forest.Parse` accepts all but
  `sub x {} x {1};`, which it refuses as it refuses `sub foo {} foo {1};`
  (see "Resolve": internal/lexer opens that `{` as a block); elsewhere `x` where no operator is
  expected is still `BAREWORD` only, plus `PRIVATEREF` before `(`. The ruling
  (01a18fa6-ec70) makes `x` a word wherever an operator is not expected; the
  rest of that is a shortcut, pinned in `TestPortScopeDecidedKnownLimits`.
- **Refused by resolve, accepted by recognition.** `print STDOUT $foo bar();`,
  `say STDOUT $foo bar();` and `print STDOUT $foo bar;` are recognized, a
  non-keyword word before a `Variable` reading as `METHCALL0` even after
  `print` or `say`, and `forest.Parse` refuses them as perl does: resolve
  (`forest/resolve.go`) keeps a word in a filehandle's slot BAREWORD only
  (`TestScopeDecidedParity`, beside `print $foo bar();` accepted; see
  "Indirect objects").

## The Guacamole corpus

`testdata/guacamole/` holds the waypoint's corpus: every `parses` and
`parsent` argument of Guacamole's own suite, recorded by running it with the
stand-in `testdata/guacamole/Guacamole/Test.pm`, one case file per unique
text. Each case is `preamble.pl` (one line) followed by Guacamole's bytes
unchanged, so the whitespace pre-commit hooks skip the case directories.
`stubs/` supplies the modules cases `use` that perl cannot find, each
exporting what the cases import from it, `foo` and `bar` by Exporter
(perigrin: "Stubs export what's imported (Recommended)").

Which cases perl accepts is said by the committed perl labels,
`testdata/labels/in-tree.txt`, not by running perl: the pinned `-DDEBUGGING`
perl's `perl -c` verdict on every case, with the stubs as `PERL5LIB`, and a
reviewed category for each refusal (spec §9.1). `offline/label.sh` writes them and
`offline/README.md` gives their format. A `parses` case perl refuses is not
scored. `TestPerlLabels` checks every case is labelled under the pinned perl and
every refusal's category is reviewed.

`extract.pl` regenerates the whole directory from a Guacamole checkout.
`PROVENANCE` gives the revision and the command. Nothing here reads the
checkout afterwards. `TestGuacamoleCasesUnique` and
`TestGuacamoleCasesStartWithPreamble` guard the files.

## The convergence edits

`testdata/convergence-edits.jsonl` holds the 200 single-statement edits to
`testdata/std5k.pl` that §8 fixes before the first step.
`testdata/convergence-edits-guacamole.jsonl` holds the same kind of edits to
the corpus's three multi-statement `parses` cases, those with at least two
editable statements after the preamble. Each line is one edit:
`offset`, `removed` and `inserted` bytes, and the statement span
`stmt_start`..`stmt_end` it lies in. The corpus list also names its `case`.
`drawEdits` draws both lists with a fixed seed, over recursive descent's
`;`-terminated statements that hold no other such statement. The guards hold
each edit inside its statement and require the edited file to parse with no
refusal. **The lists are fixed once committed.** A later step may add a list,
but must never redraw one: `-chart.update-convergence-edits` exists only to
write a list for the first time.

## The `make chart-ratchet` output contract

`make chart-ratchet` runs `cmd/ratchet`. Every issue of the spike closes
against it, so this section is a contract. The key set below was fixed by the
reset of `docs/plans/2026-10-30-chart-parser-v2-design.md` §9.5: **no key is
added, renamed or retired after it**, except `lex-overhead-aggregate`
(perigrin, 2026-11-07, spec §9.3). For the recovery that rule is superseded
by the Chart Parser Recovery Plan
(`docs/plans/2026-11-13-chart-parser-recovery-plan.md` on
`docs/chart-recovery-plan`; perigrin's D2 and D5, 2026-11-13), which adds
`speed-stage-lex-aggregate-longlived`,
`speed-stage-recognize-aggregate-longlived` and
`speed-stage-forest-aggregate-longlived`, renames
`speed-ratio-aggregate-cold` to `speed-ratio-aggregate-perfile`, and adds
`alloc-per-token-recognize`, `alloc-per-token-forest`, `gc-cpu-share-chart`
and `gc-cpu-share-rd` (below). Every
key of the first attempt is retired. Waypoint 2 adds its ten keys, from
`oracle-wrong` to `chart-beats-rd` (KEYS, 01a1c324-1fa1), all in one issue
that took their baselines, under perigrin's ruling of 2026-11-10:
"Yes, in one issue".
KEYS also retires std5k's cold speed ratio, under perigrin's ruling of 2026-11-14:
"Retire speed-ratio-std5k-cold".
The state-free precedence decision
(`docs/plans/2026-11-23-chart-stateless-precedence.md` §4, milestone
chart-perly-w3) added three stage keys, for the precedence constraint,
resolve and the readings count (STAGEKEYS, 01a20950-3f3c), under perigrin's
ruling of 2026-11-23: "Rule them in". They depart from §9.5's rule by that
ruling, as D5's keys did, and like every `speed-` key they are printed,
listed in the baseline and never gated. The V2 decision retires the
precedence stage key, by perigrin's ruling, with its baseline line, because
`forest.ParseWith` no longer runs `Constrain` and there is no such stage to
time; `speed-stage-resolve-aggregate-longlived` and
`speed-stage-readings-aggregate-longlived` remain.
The prune at recognition (`docs/plans/2026-12-04-chart-prune-at-recognition.md`)
adds `readings-total`, under perigrin's ruling of 2026-12-05: "Add a reported
key (Recommended)". It is printed, listed in the baseline and never gated.
M1a (`docs/plans/2026-12-06-chart-m1a-declarations-design.md` §8, which leaves
"how the ratchet reports the two scope figures" to the builder) adds
`oracle-exact-chart-rdscope`, `oracle-bar-lost` and `loader-refused-unlisted`,
before `oracle-wrong`, which report the chart under RD's scope beside its own
while both exist (D4, D6). They are printed, listed in the baseline and never
gated here: the bar is gated by the milestone's resolution (`bar-lost 0`).
Since the scope swap (01a24d84-bddd) `oracle-exact-chart` is the chart's own
scope's figure and `oracle-exact-chart-rdscope` RD's, which took over the
retired `oracle-exact-chart-ownscope`: two keys state both figures.
`TestCommittedBaselineMatchesKeys` holds the committed baseline to exactly the
keys the ratchet prints, so a key retired from one and not the other fails in
`make test`, not only in `make chart-ratchet`.

- **Line form.** `make -s chart-ratchet` prints one line per key on stdout,
  `chart-ratchet: <key> <value>`, every key once, in the fixed order of the
  table below, and nothing else there. Diagnostics go to stderr.
- **`na`.** A key nothing measures prints `na`. Every key prints a number
  since waypoint 1 was built; the rule stays because spec §9.5 states it. A
  key whose baseline is `na` and that prints a number fails with "baseline
  still na; take a baseline", and a number may not become `na`.
- **Exit rule.** `cmd/ratchet` exits 1 on a regression against
  `testdata/ratchet/baseline.txt`, naming the key, the baseline and the value
  on stderr, and 2 on an error: a measurement that cannot be taken, a missing
  corpus or label, a generator refusal, or a baseline that is malformed,
  names a key the ratchet does not print, or omits one. It never exits
  non-zero because the waypoint's exit is still unmet. `go run` turns every
  non-zero exit into 1 and `make` then returns 2, so through `make` only the
  stderr text (`exit status 2`) tells an error from a regression.
- **Inputs.** The ratchet reads the working tree and two directories
  outside it: the aligned `-DT` pairs (`TDT_FIXTURES`), with a default
  (below), and perl.git `t/` (spec §9.1), every `.t` file under
  `$PERL5_CORPUS/t` (default `/opt/corpora/perl5`, the variable
  `parseoracle` reads), as the corpus `perlgit`, each file named
  `perlgit/<path under t/>` as `testdata/labels/perlgit.txt` names it
  (perigrin, 2026-11-10: "Accept it, pinned"). That tree must be clean
  (`git status --porcelain` empty) and at 94e50866, or the ratchet exits 2
  with one stderr line naming the tree and the reason:
  `perl.git corpus <path>: no such directory`, `: not clean` or
  `: not at 94e50866`. perl.git `t/` joins the result keys (`lex-unmapped`,
  the superset population, both refusal gates, `leo-disagree`) and the speed
  aggregate, never the tdt keys nor `terminals-per-token`, `items-per-token`
  and `set-reuse` (perigrin, 2026-11-15, results first). Recursive descent
  resolves a perl.git file's imports from its own directory, then `t/`, the
  tree and its `lib/`, as the oracle's subject does from `t/`; an in-tree
  file's, from its own directory, then Guacamole's `testdata/guacamole/stubs`,
  as the oracle's does (`TestVerdictsSearchOraclesDirs`: both take a corpus's
  roots from `corpusRoots`). T1 is in the tree:
  `testdata/perlonjava/unit` (see `testdata/perlonjava/README.md`), and
  `T1_CORPUS` overrides it. It reads no commit, no
  `refs/zhi` and no network. Of Guacamole it reads only the corpus snippets
  under `testdata/guacamole/`, never its grammar. It imports `chart/grammar`
  for the tables, `chart/lex` to time it and to count `lex-unmapped`,
  `recognize` for `leo-disagree`, the verdict keys' recognition counts and
  the speed ratios' recognizer, `forest` for the chart's verdict and the
  speed ratios' chart side (`forest.Parse`, `forest.ParseWith`), the forest,
  resolve and readings stage keys and `BenchForest`,
  `chart` for the perl labels, `internal/lexer` for `lex-overhead`'s
  reference side and the tdt keys, and `internal/parse` for recursive
  descent's verdicts and times.
- **Recursive descent has two sides.** Verdict keys only (perigrin,
  2026-11-14): the verdict keys and the superset population judge recursive
  descent as psc runs it, `parse.ParseWithLoader` with a loader, which reads
  `internal/parse/declarations/*.tpm` and follows `use` (a module it cannot
  find stays lenient). Bare `parse.Parse` resolves nothing, so it refused
  paren-less calls to imported functions (`plan skip_all => ...`) that psc
  accepts, searching the file's own directory and its corpus's roots as
  `parse.ParseFileFrom` does.
  The speed ratios and stages (`speed-ratio-*`, `speed-stage-*`) and
  `lex-overhead-aggregate`'s file exclusion time bare `parse.Parse`: "Leave it
  out" (perigrin, 2026-11-10) computes scope facts outside the timed span on
  both sides. The chart's resolve reads them as `forest.Scope`, the chart's
  own from its loader (`chartScope`, `cmd/ratchet/scope.go`), obtained once
  per file before any timed span; so neither side is charged for loading modules
  (`TestSpeedChartSideExcludesScopeFacts`). (`lex-overhead`'s reference side
  is `lexer.Tokenize`.) The speed keys' aggregate is drawn from the superset
  population, which now uses resolving recursive descent: that adds 163
  files, and their timing baselines were retaken by VERDICT and KEYS.
- **Budget.** One run is budgeted at 300 s on the development machine, and
  is over it: 543 s on pu 7ac822090 before KEYS merged, and 664 and 683 s in
  KEYS's verifying and baseline runs (its commit message), which
  chart-perly-w2-inputs `01a1ec3c-556c` covers. Corpus-wide sweeps and
  benchmarks belong here, never in `make test`.
  `BenchmarkLex`, `BenchmarkRecognize` and `BenchmarkExpected` (on
  `std5k.pl`) keep their bodies in `bench.go`, outside a test file, and
  `BenchmarkForest` in `forest/bench.go`; the ratchet runs the same bodies
  with `testing.Benchmark`, after every key is measured, printing one stderr
  line each: `chart-ratchet: BenchLex <n> ns/op <n> allocs/op` (likewise
  `BenchRecognize`, `BenchExpected`, `BenchForest`). They are not keys and
  nothing compares them. On a file the chart refuses, `BenchForest` (and so
  `measureBench`) is an error, not a figure: there is no forest to time
  (`TestMeasureBenchNeedsAcceptance`). Run by hand there,
  `BenchmarkRecognize` and `BenchmarkExpected` time only the prefix the
  grammar reaches.
- **Mainline.** `make test` never runs the ratchet. Its CI job,
  `.github/workflows/chart-ratchet.yml`, runs on changes under
  `internal/chart/**`, `internal/lexer/**` and the workflow itself, and is
  advisory (`continue-on-error: true`). It fetches perl.git `t/` at the revision
  `internal/perltest/testdata/perl542.pin` names and runs
  `go run ./internal/chart/cmd/ratchet skip-tdt`: CI has no tdt fixtures, since
  capturing them needs a `-DDEBUGGING` perl, so `skip-tdt` measures every key
  but the five `tdt-*` keys, prints those as `na`, leaves them out of the
  comparison with the baseline and says so on stderr (perigrin, 2026-12-08:
  "CI runs all but TDT keys (Recommended)"). Without `skip-tdt` the ratchet
  still errors (exit 2) on missing fixtures; T1 is in the tree.

**Isolation (§11).** The chart reads `internal/lexer` and `internal/parse`,
and a chart issue changes only `internal/chart/` unless perigrin rules another
path in for it. chart-perly-w2's lexer and parse issues changed both under such
rulings, recorded in its Records and its scope criterion (LIBOPSEXPORT's
`internal/parse` exports, ORACLEFACTS' `internal/parseoracle/corpus.go`, on
2026-11-18 the `internal/lexer` and `internal/parse` files the w2 lexer and
parse issues changed, and on 2026-11-19 `internal/parse/use.go` for REVIEWFIX3
("Rule parse in") and REVIEWFIX4 ("REVIEWFIX4, parse in"),
`internal/parse/shape.go` ("Rule shape.go in") and `internal/parse/decl.go`
("Rule decl.go in") for REVIEWFIX3, and `internal/parse/parse.go` and
`exports.go` for REVIEWFIX4 ("Rule parse.go in")). chart-perly-w3 admits the `Makefile` target
`chart-precedence-reference` (build tag `precedencereference`, run outside
`make test`) and the `ci.yml` Ratchets step that runs it, for
PERLGITREF, ruled in on 2026-11-23 ("Rule them in (Recommended)"). M1a
(chart-m1a-declarations and chart-m1a-branching) admits, for M1a only and
ruled in on 2026-12-07 ("Rule all in (Recommended)"): in `internal/parse`,
`export_test.go`, a differential test, an exported accessor for the embedded
`.tpm` files, `internal/parse/declarations/CORE.tpm` and `README.md`,
`operators.go`, the RD goldens that move with them and
`testdata/tpm-differences.txt`; the typed lexer where a `CORE.tpm` edit needs
it, and `internal/lexer/expect.go`, `checkpoint.go` and `lexer.go` with their
tests for the opt-in branching mode; `docs/rfcs/0001-type-libraries.md`,
`docs/contributing/core-module-declarations.md`,
`docs/contributing/development-workflow.md`, the two verdict readings under
`docs/assessments/chart-m1a-declarations/`; and the `Makefile` only if
embedding needs a target. A lexer defect found here without such a ruling is filed
against the v0.1 milestone and listed — on `lex-unmapped`'s known list, or on
the lexer-defect list — never worked around.

**What M1a leaves for M6** (§5.4: "each such call is listed for M6, which moves them out before RD is deleted", and
"any fact it does not reach is listed"). Two lists under `testdata/m1a/` hold it. `parse-calls-m6.txt` has a line for
each place the chart's non-test Go code reaches into `internal/parse` (a call, a function value, a type or a
constant, found by parsing the Go source and resolving the import's local name, so an aliased import is found too):
file, function, symbol and why, tab-separated. `loader-unreached.txt` has a line for each fact RD's loader reaches
that the chart's does not: every row of `load/testdata/rd-differences.txt` where the chart holds nothing, every
module it lists as `unread` there, and every block in `skipped-begin.txt`, each with its reason as that file gives it.
`TestParseCallsListedForM6` holds the first equal to the source, and `TestLoaderUnreachedListed` the second equal to
its two sources. Each is run by `make test` and runs without the corpora.

To take a baseline after an intended change, run
`go run ./internal/chart/cmd/ratchet > /tmp/baseline.txt`, move it over
`internal/chart/testdata/ratchet/baseline.txt` and review the diff.

### The rules

- **May not rise:** `tables-drift`, `leo-disagree`, `ledger-gaps`,
  `rd-accepted-chart-refused`, `chart-accepted-both-refused`, `lex-unmapped`,
  `oracle-wrong`, `precedence-disagree`, `precedence-uncovered-unlisted`,
  `collapse-over-limit`.
  **May not fall:** `tdt-aligned`, `precedence-covered` (spec §8: "Coverage
  may not fall").
- **Timing** keys (`lex-overhead*`, `speed-ratio-*`, `speed-stage-*`,
  `alloc-per-token-*`, `gc-cpu-share-*`) are never compared with the baseline, and no speed
  key has a limit (D1). `lex-overhead` fails **absolutely** when
  it prints a number above 1.3, whatever its baseline.
- **From the port's completion**, read from the same run's `ledger-gaps`
  being `0`: `tdt-mismatch`, `tdt-unseen-unlisted` and
  `tdt-unaligned-unlisted` must be 0; `terminals-per-token` and `tdt-unseen`
  may not rise; and the files `lex-unmapped` counts must equal
  `testdata/lex-unmapped-known.txt` as `(path, first unmapped byte)` pairs.
  Each entry is `<path> <byte> <issue ref>` and the comparison reads its
  first two fields. A listed file refused at another byte is a mismatch, so
  an entry cannot name an arbitrary byte of a refused file. Before
  completion `lex-unmapped` is only a may-not-rise count: the chart's own
  table is still growing, and those files are not lexer defects.
- **Reported** only: every other key.
- **The tdt keys read `TDT_FIXTURES`**, the directory `offline/tdt-align.sh`
  writes the aligned pairs into (they are not committed). Unset, it is
  `/var/tmp/pvm-chart-tdt`, where this milestone generates them; naming no directory, or a corpus file with no fixture there, is an
  error (exit 2). perl.git `t/` is not among their corpora. A pair is a token class and the terminal it declares, written
  `<terminal> <key>` as in `testdata/tdt/unseen-reviewed.txt`, where each entry
  sits under a `reason:` line saying why toke.c never produces it over the
  corpora; an entry naming no pair of the table is an error. Only whole
  captures are counted. On stderr the ratchet names each mismatched token,
  each unlisted unseen pair and each unaligned token outside a family.
- **The tdt comparison's fits and skips** (perigrin's TDTREV rulings). A
  fitted terminal stands for the toke.c pair its family folds, keyed by
  family: PRIVATEREF for a call's `&` and name (noamp) and for a constant
  sub's `NAME()` BAREWORD (constant-sub), and KW_SUB_named for the
  KW_SUB_named or KW_SUB_named_sig a statement word's phaser family folds
  (the `_sig` half because the chart does not track signatures; perigrin:
  "Both stand"). Two lists skip single tokens, from the mismatch check and
  from the unaligned count alike (perigrin: "Both stand"):
  `testdata/tdt/lexer-rooted.txt`
  (`<path> <byte> <issue ref>`, a token whose lexer root is filed, plus the
  `}` closing a listed `{`) and `testdata/tdt/overrides.txt`
  (`<path> <byte> <reason>`, a builtin the file overrides through
  CORE::GLOBAL, `use subs` or an import, which toke.c resolves as the sub).
  **There are two lexer lists because they answer different questions:**
  `lexer-defects.txt` drops whole files from the superset population,
  where `lexer-rooted.txt` skips one token in the width check, so a file the
  chart recognizes keeps its place in the population. A listed byte where no
  token starts is an error, and so is a reviewed tdt-unseen entry for a pair
  that is seen, whose reason no longer holds. A reason saying "no corpus
  token matches the key" is held to a scan of every corpus file with the key
  compiled alone (`TestTDTAbsentReasonsHold`). Each file is tokenized and
  traced once (`lex.Trace`), and a claim is looked up only at its candidates,
  the tokens of its key's own kind and text, with their neighbours interned
  under the claim's table. A one-class table leaves `Map`'s running state as
  the trace's unless its class is Completes: only a Completes neighbour
  changes `Intern`'s Glob on a `*`, and through it the names, stashes and
  typed my's after it (Repeat on an `x` feeds only the next `*` or `x`;
  `Trace.Holds` checks it too, conservatively). Where the state changes
  (`Trace.Holds`), the file is mapped whole under the claim's table
  (`TestAbsenceAdmitsMapsWhereStateChanges`).
  **The per-claim reference runs in `make chart-absence-reference`, not in
  `go test ./...`**, and `make test` runs it after the suite: it maps the
  corpus once per claim, which is the cost the candidates remove, so it sits
  behind the build tag `absencereference`.
  `TestTDTAbsentReasonsMatchPerClaimScan` holds `falseAbsences` to a table per
  claim over every corpus file, and `TestAbsenceCandidatesMatchFullMap` holds
  the candidate judgement to `lex.Map` for every key over every T1 file.
  It runs under `make test` and in CI's corpus-backed Ratchets job.
- **The perl.git precedence checks run in
  `make chart-precedence-reference`, not in `make test`** (PERLGITREF, and
  two the V2 decision added). The target runs three tests over every
  perl.git `t/` file, loaded as the ratchet loads it:
  `TestPrecedencePerlGitMatchesReference` compares production's forest (the
  judged chart's `Build`) with `ConstrainReference`'s judgement of the
  no-precedence forest, as `TestPrecedenceCorpusMatchesReference` compares
  the in-tree corpora, by verdict alone where the judged chart refuses the
  file, as a superset check that counts extras; `TestSet1626NeverReachedPerlGit`
  is the set-1626 observer ("The feasibility counters", below); and
  `TestForestEqualityPerlGit` is the forest-equality differential against V1
  (below), also a superset check. Each sits behind the
  build tag `precedencereference`, because `go test ./...` runs on machines
  without perl.git. A missing perl.git fails each, never skips it, and so
  does one that compares no file or, for the observer, sees no completion of
  `indirob ::= scalar`. CI's corpus-backed Ratchets job runs the target with
  `PERL5_CORPUS` set. No in-tree precedence test sits behind
  `precedencecorpus`, so `make test` wires no second tag for it.
- **The chart's verdict is the whole pipeline** (VERDICT, 01a1c324-1f72): a
  file is accepted when `forest.Parse` accepts it, under its own scope, the
  loader's (`chartScope`, the oracle's builder too), so a
  precedence or scope refusal is the chart's refusal
  (`TestRatchetVerdictIsPipeline`, `TestRatchetCountsPipelineOverRefusal`).
  The recognition keys stay recognition's, not the pipeline's, and
  recognition is the judged recognizer, `recognize.New`, so a file it
  refuses for precedence is one recognition refuses. `items-per-token` and
  `set-reuse` read it over the lattice `forest.Narrow` narrows under the
  file's scope, the run production makes; `leo-disagree` compares its charts
  with Leo on and off over the un-narrowed lattice; `lex-unmapped` reads
  chart/lex (`TestRecognitionKeysUnchangedByPipeline` holds those four to a
  file recognition accepts and the pipeline refuses for scope).
  `terminals-per-token` reads the un-narrowed tokens' committed sets, never
  the narrowed lattice's (`TestTerminalsPerTokenCountsUnnarrowedTokens`).
- **The oracle keys** sum `gradeOracle`'s sites (below, "Per-site
  grading") over `in-tree.txt`, `t1.txt` and `perlgit.txt`: `oracle-wrong`
  is the chart's WRONG sites under its own scope, `oracle-exact-chart` its
  EXACT ones and `oracle-exact-rd` recursive descent's, graded with its
  imports resolved.
  Each WRONG site is named on stderr. A facts file that is missing,
  unreadable or holds no record is an error (exit 2), never a 0
  (`TestWaypoint2KeysMissingInputIsError`).
- **The two scope figures** (M1a D4, D6) come from the same grading run:
  `oracle-exact-chart-rdscope` is the chart's EXACT sites under RD's scope
  (`chart-rdscope`), reported beside its own until §3's bar is met,
  `oracle-bar-lost` the sites the chart
  grades EXACT under RD's scope and not under its own, per site, less the
  listed re-based sites, and `loader-refused-unlisted` the modules the loader
  refuses over the same files that `testdata/m1a/refused-modules.txt` does
  not list. A list that is missing or malformed is an error (exit 2).
- **The precedence keys** are the perly.y referee's (below, "The precedence
  constraint"), `chart.CountPrecedence` over `testdata/precedence/`, the same
  code `TestPrecedenceReferee` holds at none: `precedence-disagree` counts
  the kept sentences whose chart verdict or grouping differs from bison's,
  `precedence-covered` the bison (rule, token) resolutions a kept sentence
  covers, and `precedence-uncovered-unlisted` those no kept sentence covers
  and `uncovered-reviewed.txt` does not list. Each disagreement and each
  unlisted resolution is named on stderr. `PLUGIN_*` resolutions are among
  them, under the same referee (perigrin's ruling A), so there is no
  separate plugin key. A fixture file that is missing, unreadable or
  malformed is an error (exit 2), never a 0.
- **The readings keys** read `forest.Readings` from each file the pipeline
  accepts, over every corpus, perl.git `t/` included: `readings-collapsed`
  sums the statements above 2^10 readings, `readings-total` sums
  `Readings.Total` (each statement's readings, a collapsed one counted once,
  saturating) over the same files and corpora, the cost of the extra
  readings a forest may hold beside perl's ("What a difference means"), and
  `collapse-over-limit` counts
  the corpora (`guacamole`, `std5k`, `edit5k`, `T1`, `perlgit`) where more
  than 1%, and at least 5, of the statements collapse. That is a §10 stop:
  report it to perigrin, never tune toward it.
- **`superset-population-perlgit`** counts the perl.git `t/` files in
  `superset-population` (PERLGITPARITY documents the corpus input), and
  **`chart-beats-rd`** (41b5) the files perl and the chart accept that
  recursive descent with import resolution, the verdict side's, refuses.
- **The verdict keys read perl's committed labels** (`testdata/labels/`,
  reviewed categories); a missing label file, or a corpus file with no label,
  is an error (exit 2).
- A rule exists only for a key the ratchet prints.

| Key | Meaning | Rule |
|---|---|---|
| `tables-drift` | committed tables differing from what `make chart-tables` writes | may not rise; 0 at the exit |
| `leo-disagree` | files where Leo on and off differ in acceptance or `Expected` at any position, over every corpus file | may not rise; 0 at the exit |
| `ledger-gaps` | reference alternatives with no ledger mark, plus grammar citations not in the ledger | may not rise; 0 at the exit |
| `rd-accepted-chart-refused` | superset-population files the chart refuses, by the whole pipeline's verdict (`forest.Parse`), so a constraint or resolve that over-refuses counts here | may not rise; 0 at the exit |
| `chart-accepted-both-refused` | perl refusals in the categories grammar, precedence and scope that recursive descent also refuses and the chart (`forest.Parse`) accepts, less both lexer lists | may not rise; 0 at the exit |
| `lex-unmapped` | files with a token the chart's table leaves unmapped | may not rise; known list from completion |
| `tdt-aligned` | tokens aligned with perl's `-DT` | may not fall |
| `tdt-mismatch` | aligned tokens whose terminal set misses perl's | 0 from completion |
| `tdt-unseen` | table pairs perl's `-DT` never showed | may not rise from completion |
| `terminals-per-token` | the table's width: terminals per mapped token, over the un-narrowed tokens' committed sets (a token the table cannot map holds none and is not counted) | may not rise from completion |
| `tdt-unseen-unlisted` | `tdt-unseen` pairs not on the reviewed list | 0 from completion |
| `tdt-unaligned-unlisted` | unaligned tokens outside a reviewed fitting family | 0 from completion |
| `lex-overhead` | chart/lex time over `lexer.Tokenize` time, long-lived, on the two psc latency buffers: the larger of the `std5k.pl` and `edit5k.pl` figures, each the median of three, each pass lexing its buffer 25 times | timing; ≤ 1.3 absolutely |
| `lex-overhead-std5k` | the same on `std5k.pl` alone | timing |
| `lex-overhead-aggregate` | the same over the aggregate, never gated | timing |
| `speed-ratio-std5k-longlived` | chart over recursive descent on `std5k.pl`, long-lived (§9.3) | timing |
| `speed-ratio-aggregate-longlived` | the same over the aggregate, long-lived | timing |
| `speed-ratio-aggregate-perfile` | the same over the aggregate, a fresh recognizer per file over tables already derived; renamed from `speed-ratio-aggregate-cold` (review Q1) because since CTORONCE (01a1b913-414b) a later `recognize.New` no longer derives tables, so the old key fell from 4.99 to 2.72 by redefinition, not by recognition getting faster; not comparable with cold figures from before CTORONCE | timing |
| `speed-stage-lex-aggregate-longlived` | chart/lex alone (`lex.Lex`, then `forest.Narrow` under the file's own scope, as `forest.Parse` narrows) over recursive descent, over the aggregate, long-lived | timing |
| `speed-stage-recognize-aggregate-longlived` | recognition alone, on lattices lexed outside the timed span, the same way | timing |
| `speed-stage-forest-aggregate-longlived` | building the forest alone (`forest.Build`), from charts recognized outside the timed span, the same way | timing |
| `speed-stage-resolve-aggregate-longlived` | resolve alone (`forest.Resolve`), on a fresh copy per pass of each file's forest as `forest.ParseWith` builds it (the judged chart of the lattice narrowed under the file's own scope, then `forest.Build`), the same way | timing |
| `speed-stage-readings-aggregate-longlived` | the readings count alone (`(*forest.Forest).CountReadings`), on a fresh copy per pass of each file's forest after resolve, the same way | timing |
| `alloc-per-token-chart` | the chart side's heap allocations (`runtime.MemStats.Mallocs`) per lexer token, cold, over the aggregate; it counts the side the speed ratios time, the whole pipeline (`forest.ParseWith`: chart/lex, narrowing, recognition judging precedence, the forest, resolve and the readings count) | timing |
| `alloc-per-token-rd` | recursive descent's, the same way and over the same tokens | timing |
| `alloc-per-token-recognize` | `Mallocs` per lexer token over the aggregate for recognition alone: one long-lived pass, its lattices and its recognizer made outside the count | timing |
| `alloc-per-token-forest` | the same for building the forest alone (`forest.Build`), from charts recognized outside the count | timing |
| `gc-cpu-share-chart` | `/cpu/classes/gc/total:cpu-seconds` over `/cpu/classes/total:cpu-seconds` (`runtime/metrics`) around one long-lived pass of lex, recognition and `forest.Build` (not resolve or the readings count, so not the speed ratios' chart side), over the aggregate; 0 to 1 | timing |
| `gc-cpu-share-rd` | the same around one pass of recursive descent | timing |
| `items-per-token` | Earley items per token, over files recognition accepts (§7's cost on recognized input), whatever the pipeline does after | reported |
| `set-reuse` | share of positions whose Earley set was already interned, over files recognition accepts, each recognized by a fresh recognizer (cold), so only reuse within a file counts | reported |
| `ledger-excluded` | ledger alternatives marked excluded (reasons, a closed list in `grammar/ledger.go`: `keyword-plugin`, `refused-in-action`, `conditional-refusal`, `error-recovery`, `interpolation-only`, `folded-into-token`) | reported |
| `superset-population` | files both perl and recursive descent accept, less both lexer lists | reported |
| `superset-recognized` | share of that population the chart (`forest.Parse`) accepts | reported |
| `rd-accepted-perl-refused` | files recursive descent accepts and perl refuses | reported |
| `chart-accepted-perl-refused` | files the chart accepts and perl refuses | reported |
| `oracle-exact-chart-rdscope` | the chart's EXACT sites over every oracle-graded file under RD's scope, file-wide, beside its own | reported |
| `oracle-bar-lost` | sites EXACT under RD's scope and not under the chart's own, per site, less `rebased-sites.txt` | reported; the bar is 0 |
| `loader-refused-unlisted` | modules the loader refuses over the same files that `refused-modules.txt` does not list | reported; 0 at the bar |
| `oracle-wrong` | the chart's WRONG sites over every oracle-graded file, perl.git `t/` included, under its own scope, the loader's | may not rise; 0 at the exit |
| `oracle-exact-chart` | the chart's EXACT sites over the same, under its own scope | reported; the exit needs it at or above `oracle-exact-rd` |
| `oracle-exact-rd` | recursive descent's EXACT sites, with import resolution, over the same | reported |
| `precedence-disagree` | kept generated sentences whose chart verdict or grouping differs from the referee's fixture | may not rise; 0 at the exit |
| `precedence-covered` | bison (rule, token) resolutions covered by a kept sentence | may not fall |
| `precedence-uncovered-unlisted` | resolutions covered by no kept sentence and on no reviewed list | may not rise; 0 at the exit |
| `readings-collapsed` | statements collapsed (above 2^10 readings) over every corpus | reported |
| `readings-total` | each statement's readings (a collapsed one counted once, saturating), summed over the same files and corpora | reported |
| `collapse-over-limit` | corpora where more than 1%, and at least 5, of the statements collapse | may not rise; 0 at the exit (a §10 stop) |
| `superset-population-perlgit` | perl.git `t/` files in the superset population | reported |
| `chart-beats-rd` | files perl and the chart accept that recursive descent with import resolution refuses | reported |

### The speed protocol

Every timing ratio — `lex-overhead*` and `speed-ratio-*` — comes from one
protocol in `cmd/ratchet/speed.go` (spec §9.3), code over injected sides, a
clock and a collector, so it is tested on fake timings
(`TestSpeedProtocol`, `TestSpeedProtocolExclusionBoundary`,
`TestSpeedProtocolRefusesUnknownTimedPath`, `TestSpeedLifetimes`):

- **Alternation.** The chart side and the reference side (recursive descent,
  or `lexer.Tokenize` for `lex-overhead`) are timed in alternating passes in
  one process: chart, reference, chart, reference. Each pass covers every
  file of the set once. A GC is forced before each pass, outside the timed
  span; within a pass collection is left to the runtime.
- **A measurement** is 2 warm-up pairs then 9 timed pairs; its ratio is the
  median of the 9 per-pair ratios (chart pass over reference pass), with min
  and max printed on stderr. A figure is the median of three measurements.
- **Lifetimes.** Long-lived: one parser per pass, reused across its files.
  Cold: a fresh recognizer per file. std5k's cold figure is no longer a
  key: a second speed line nothing gates on. chart/lex's pooled lookup cache
  (`grammar.LookupCache`, from a `sync.Pool`) persists from file to file
  within a pass, cold or not; the GCs forced before each pass empty the pool,
  so no pass replays a cache warmed by an earlier pass. A `lex-overhead`
  pass lexes its one buffer 25 times (below), so within a pass a copy can
  meet a cache warmed by the copy before it, until a GC inside the span
  drops it: an LSP re-lexing one buffer in a warm process meets the same.
- **The file set is an input.** `lex-overhead` passes `std5k.pl` and
  `edit5k.pl` each alone, long-lived, and takes the larger figure (the edit5k
  figure is a `lex-overhead-edit5k` measurement line on stderr, not a key);
  `lex-overhead-aggregate` passes the aggregate; the speed ratios pass
  `std5k.pl` alone and the aggregate. A `lex-overhead` pass lexes its buffer
  25 times (`lexRepeat`), about 200 ms of work rather than 8 to 10 ms: perigrin
  ruled it on 2026-11-10, the definition's fourth amendment, after a pass of
  one buffer read 1.336 under load on code that reads about 1.15 quiet. On a
  loaded machine the measuring thread waits for a CPU for most of a short
  pass, so a one-buffer pair's wall ratio was decided by the scheduler, not
  the work (per-pair ratios 0.09 to 8.5 at load 15 to 21; GC was not the
  cause: every span held one collection on each side, and `GOGC=off` left the
  spread unchanged). The 9 pairs, the medians, the wall clock and the GC
  placement are unchanged (`TestLexOverheadDefinitionUnchanged`,
  `TestLexOverheadProductionClock`). `TestLexOverheadStableUnderLoad` shows
  why on a fake clock: delays landing independently per unit of work average
  out over 25 copies. Real load did not behave so: under heavier load (1-minute
  load 10 to 14 rising to 26 and 27) the 25-copy pass still read 1.306 and
  1.553, which is why lex-overhead is now measured only on a quiet machine
  (next point). The 1.3 protects chart/lex's share of an
  LSP call, which re-lexes one buffer in a warm process; over many small
  files each call starts with cold CPU caches, so the aggregate measures
  per-call start-up and is reported, never gated.
- **A quiet machine only** (perigrin, 2026-11-11). Just before lex-overhead
  is measured, chart-ratchet reads the 1-minute load average once from
  `/proc/loadavg`; above the CPU count (`runtime.NumCPU()`, 4 on the machine
  the readings came from) it measures nothing and exits 2 with
  `chart-ratchet: lex-overhead: machine too busy to measure: 1-minute load
  <load> above <limit>`, printing no keys, so it never passes; a close waits
  for a quiet machine. The limit is the CPU count because above it runnable
  threads queue for a CPU, the cause LEXLOAD established. The evidence for
  it is thin and is stated by pass length (loads are 1-minute averages when
  the run started). On the 25-copy pass: one ratchet started at 3.76 (3.8 to
  4.9 while lex-overhead ran) read 1.179, per-pair ratios 0.94 to 1.56; the
  failures, beside a busy loop per CPU and a second ratchet, started
  at 14.46 (1.306) and 10.44 (1.553); one ratchet alone started at 22.48
  read 1.160, so a busy machine can also pass by luck. On the one-buffer
  pass, before the amendment: a ratchet started at 3.88 (rising to 8.24)
  read 1.169, and the reproduction started at 6.37 (rising to 22.34) read
  1.336. The limit sits at the highest load the 25-copy pass was seen
  reliable at and below the lowest load any failure started from. The
  ratchet's own thread counts toward the load it reads. An unreadable load
  is an error, never a pass; off Linux there is no `/proc/loadavg`, so there the ratchet fails
  (a shortcut, pinned in `TestLoadAvg`). Only chart-ratchet reads the load:
  `make test` tests the gate on an injected load
  (`TestLexOverheadRefusesBusyMachine`), and `TestLexOverheadProductionLoad`
  pins the production path and limit.
- **What the speed ratios run.** The chart side is the whole pipeline,
  checkpoint 3's definition: `forest.ParseWith`, which is `forest.Parse` on a
  judged recognizer the caller keeps: chart/lex, narrowing the lattice to the
  library operators in scope, recognition judging precedence, the forest,
  resolve and the readings count, with no precedence pass, each file under
  scope facts obtained before any timed span (`TestSpeedChartSideIsPipeline`).
  Long-lived reuses the recognizer across a pass's files (its intern table
  and cache persist), per-file makes a fresh one per file. Recursive descent
  is `parse.Parse`, which holds no state between files, so its two lifetimes
  coincide. On a file the chart refuses,
  every position after the refusal holds no items and costs little, so
  until the chart recognizes the population (`superset-recognized`) a ratio
  is a lower bound on the finished recognizer's, reported for warning (§9.3
  checkpoints). On `std5k.pl` alone the long-lived figure is effectively the
  cold one (quiet readings at 52b8900a: long-lived 1.2207 and 1.1476 against
  cold 1.1479 and 1.1565; the baseline's single run is noisier than this),
  because one file is one pass and the recognizer has nothing to carry from
  file to file. chart/lex's pooled
  `grammar.LookupCache` does persist within a pass. A `sync.Pool` keeps its
  objects through one GC and drops them at the second, and two GCs are forced
  between consecutive chart passes (one before the reference pass between
  them), so each chart pass starts with the pool empty. Allocations are one
  cold pass after a GC, counted in `Mallocs`, over the lexer's tokens on the
  aggregate (`lexer.Tokenize`'s count, the same denominator for both sides).
  `lex-overhead` stays chart/lex alone (`TestLexOverheadExcludesPipeline`).
  Each of `speed-stage-lex-*`, `speed-stage-recognize-*` and
  `speed-stage-forest-*` times only its own stage against recursive descent,
  long-lived. The lex stage is chart/lex then `forest.Narrow` under the
  file's own scope, as `forest.ParseWith` narrows; the other two take inputs
  prepared once outside the span: those narrowed lattices for recognition
  (`TestStageRecognizeTimesNarrowedLattice`), and the judged recognizer's
  charts of them for the forest (a file the chart refuses has no forest, so
  `forest.Build` returns nil at once). So the forest key times the build
  after recognition as `forest.Bench` does, not `forest.Parse`, which runs
  every stage (`TestSpeedStagesTimed`). The three are in RD units, and their
  sum, lex + recognize + forest, is printed on stderr
  (`speed-stage sum lex+recognize+forest`), not a key. It is the sum of the
  three keys' medians, each against its own recursive-descent passes, not
  one ratio.
- **The stages after the forest.** `speed-stage-resolve-aggregate-longlived`
  and `speed-stage-readings-aggregate-longlived` time `forest.ParseWith`'s
  later stages each alone, the same way. There is no precedence stage
  between the forest and resolve, since recognition judges precedence and
  `ParseWith` runs no `Constrain`, and the precedence stage key is retired
  with it (`TestPipelineStagesHaveNoPrecedenceStage`). Each stage's input is
  prepared once, outside every span: for resolve, the forest `forest.Build`
  makes of the judged chart of the lattice `forest.Narrow` narrows under the
  file's own scope (`chartScope`'s, the scope the speed ratios' pipeline
  runs under, imports and library operators alike; `TestPipelineStageKeys`
  holds that a scope with library operators is honoured); for the readings
  count, that forest after resolve. Library operators narrow the lattice,
  not the forest, so their work is timed in the lex stage. Resolve changes
  the forest it is handed, so the protocol has a **per-pass preparation hook**
  (`Protocol.Prepare`): run before each chart pass, after its GC and before
  its clock starts, it makes a fresh copy (`(*forest.Forest).Copy`) of every
  file's prepared forest, and the pass drops each copy once timed, so one
  pass's copies are held at a time and the reference pass's GC collects
  them. A side with no hook times exactly as before
  (`TestProtocolPrepareOutsideSpan`). **A refused file** stays in the one
  timed population every stage uses: a file the chart refuses has no forest,
  and one resolve refuses has no input for the readings count, which then
  does nothing for it; each stage prints how many such files it had on
  stderr, `chart-ratchet: <key>: <n> of <m> files refused before the stage`
  (`TestPipelineStageKeysRefusedFiles`). The stage keys are separate ratios,
  so they do not sum to the pipeline's, and the stderr sum stays lex +
  recognize + forest.
- **Checkpoint 3** (spec §9.3, at waypoint 2's exit) is two ratchet runs on
  as quiet a machine as could be had, each appended as the ratchet printed it
  to `testdata/ratchet/checkpoint3.txt` under three header lines, its commit,
  the 1-minute load and the core count:
  `{ echo "# commit: $(git rev-parse HEAD)"; echo "# load: $(cut -d' ' -f1 /proc/loadavg)"; echo "# cores: $(nproc)"; env -u T1_CORPUS -u TDT_FIXTURES make -s chart-ratchet; } >> internal/chart/testdata/ratchet/checkpoint3.txt`.
  The speed ratios there time the whole pipeline above. A reading records its
  load rather than requiring a quiet one (perigrin, 2026-11-15), and no speed
  key is gated, so the figures are a report, read from that file and not
  restated here.
- **Allocation per stage.** `alloc-per-token-recognize` and
  `alloc-per-token-forest` count `Mallocs` over one long-lived pass of the
  same stage side the `speed-stage-*` key times, its prepared inputs and its
  recognizer made before the count, over the same tokens as
  `alloc-per-token-chart` (`TestAllocPerStage`). `alloc-per-token-chart`
  stays cold and counts the whole pipeline the speed ratios time, as the key
  table says.
- **Collector share.** `gc-cpu-share-chart` and `gc-cpu-share-rd` are
  `/cpu/classes/gc/total:cpu-seconds` over
  `/cpu/classes/total:cpu-seconds`, the difference of each across one
  long-lived pass of that side over the aggregate. The runtime updates the
  `/cpu/classes` metrics only when a collection ends, so a forced collection
  precedes each read: the window is the pass, with its own last garbage
  collected inside it. The denominator is the runtime's, GOMAXPROCS
  integrated over the wall-clock span, so idle processors count in it; the
  share is comparable between the two sides and across runs on one machine,
  not with process CPU time. Both are taken before the stage keys prepare
  their lattices and charts, so those (about 400 MB) are not live. An
  unsupported metric, or a total that does not move, is an error, never a
  0 or NaN figure (`TestGCShareMissingMetricIsError`). **There is no
  per-stage collector key**: collection is concurrent and process-wide, so
  garbage made in recognition is collected during the forest's span, and a
  stage's collector time cannot be separated from its neighbours'. A forest
  change reports its stage key and `alloc-per-token-forest`, with
  `gc-cpu-share-chart` as context only.
- **The aggregate** is the timed set less `std5k.pl`, `edit5k.pl` and any
  file whose recursive-descent time alone is more than 10% of recursive
  descent's time over the **whole** population, whatever subset is timed.
  Exactly 10% stays in. Recursive descent is passed to `Aggregate`
  explicitly, even when the reference side is `lexer.Tokenize`, so every
  figure reads one aggregate. A timed file outside the population is
  refused, never kept unchecked. Each excluded file and each corpus's share
  of the aggregate's recursive-descent time are printed on stderr.

  The 10% rule excludes one file, `T1/code_too_large.t`: 10,001 lines of flat
  top-level statements, 34.3% to 36.1% of recursive descent's population time,
  read from two `make -s chart-ratchet` runs at 03e4097b: 36.1% on the first
  (load not recorded) and 34.3% on the second, at load average 8.15 (one
  minute). Other runs have read 37.6% to 40.1%. The share moves with load, and
  so does which files the rule excludes: a gate run at load 16 to 20 read 17.7%
  and also excluded `T1/require_module_return.t` (26.3%). Re-read it rather than
  trust it. No key prints the chart's ratio on it, so it is
  recorded here, observed at c6de5c76 (before) and on the branch of
  01a1b879-ae82 (after), on a 4-core machine at load average 1.2 to 1.3.
  Each figure is chart/lex plus a fresh recognizer with default `Options`
  against `parse.Parse`, 11 pairs with a GC before each side, the
  median of the last 9; recognition alone is the median of 9 of 11 runs.

  | input | lines | chart/RD before | chart/RD after | recognition before | after | with `NoCache: true` |
  |---|---|---|---|---|---|---|
  | `code_too_large.t`, first lines | 1,251 | 3.07 | 2.86 | 27 ms | 24 ms | 26 ms |
  | `code_too_large.t`, first lines | 2,501 | 3.71 | 2.94 | 71 ms | 49 ms | 56 ms |
  | `code_too_large.t`, first lines | 5,001 | 4.92 | 2.35 | 268 ms | 98 ms | 98 ms |
  | `code_too_large.t`, whole | 10,001 | 10.10 | 2.95 | 1,231 ms | 212 ms | 212 ms |
  | `std5k.pl` | 5,019 | 1.03 | 1.13 | 9.5 ms | 10.1 ms | 46 ms |
  | `edit5k.pl` | 5,054 | 1.23 | 1.25 | 10.9 ms | 9.6 ms | 41 ms |

  The before column was quadratic: the transition cache scanned a per-key
  list that grew by one entry per statement (see the recognizer's transition
  cache). After, the cache costs no more than no cache on this file and
  leaves `std5k.pl` and `edit5k.pl` where they were (their ratios move
  within the run-to-run spread; recognition alone on `std5k.pl` was 10.7 ms
  before and 10.4 ms after, the medians of five alternating benchmark runs).
  The whole-file ratio is still near 3, but no longer grows with the file:
  recognition time doubles from 5,001 lines to 10,001.

### The lexer lists

Two lists name the files a lexer defect takes out of the gates (§11):
`testdata/lex-unmapped-known.txt`, for a token the chart's table leaves
unmapped, and `testdata/lexer-defects.txt`, for a token that is mapped but
wrong. Refusal counts exclude the files on either list and no others. Both
started empty; an entry is added only by the issue that meets the defect, filed
against the v0.1 milestone, and the gate review confirms the construct at the
entry's byte is that issue's.

`lex-unmapped-known.txt` holds 9 entries. One perl accepts,
`T1/nested_heredoc.t 1821 01a1a846-5aea`, a heredoc lexer defect, and nothing
checks that the chart would accept that file lexed right.

Each non-blank line is one entry, `<path> <byte> <issue ref>`:

- **path** names a corpus file. An in-tree file is repository-relative:
  `internal/chart/testdata/std5k.pl`, `internal/psc/testdata/latency/edit5k.pl`,
  or a `*.pl` directly under `internal/chart/testdata/guacamole/parses/` or
  `.../parsent/`. A T1 file is `T1/<name>.t`, a top-level `*.t` of T1,
  resolved as `<name>.t` under `testdata/perlonjava/unit`, or under
  `$T1_CORPUS` when that is set. A perl.git file is `perlgit/<path under t/>`,
  a `.t` file of the pinned perl5 tree's `t/` (`$PERL5_CORPUS`, by default
  `/opt/corpora/perl5`). `lexer-defects.txt` holds 11 such entries and
  `tdt/lexer-rooted.txt` 97; `lex-unmapped-known.txt` holds none, since no
  perl.git file has a token the table leaves unmapped.
- **byte** is a decimal offset inside that file (below its size), with no
  sign or leading zero, since the ratchet matches `<path> <byte>` as text: for
  `lex-unmapped`, the first byte the chart leaves unmapped; for a defect, the
  first byte of the wrong token.
- **issue ref** is a prefix of the open lexer issue's git-zhi uuid made of
  whole segments, at least two (`01a1882d-d8a4`), extended segment by segment
  until it names one issue: the first two segments are the creation time to
  the millisecond, so issues from one refinement run share them. Never the
  second segment alone or the 8-character short id.

`TestLexerLists` checks every entry's form, that its path is a corpus file
that exists and that its byte lies inside it. It never calls `git zhi`, so
`make test` never reads the chain; a separate criterion resolves the refs and
checks the issues are open. T1 entries resolve
against the in-tree copy, so the test does not skip. `T1_CORPUS` set but
naming no directory fails the test. perl.git entries are checked only where
the perl5 tree is present: without it the test leaves them unchecked rather
than failing.

Five of `internal/lexer`'s own tables state facts `CORE.tpm` states too, and
are kept by hand beside it: `niladic` (an empty prototype), `unidor` (a named
unary), `xterm` (a builtin taking arguments with no leading block or handle
slot), `blockTaking` (a leading code slot or a slot taken with no comma) in
`keyword.go`, and `handleTakers` (a slot taken with no comma, the invocant
colon) in `lexer.go`. `testdata/m1a/lexer-hand-kept-tables.txt` names the
fact each mirrors and lists every entry that differs, and
`TestLexerHandKeptTablesAgainstCORE` holds the list to a run that reads the
tables from the lexer's source and the facts from `CORE.tpm` with `tpm`'s
reader. These tables fall outside the bootstrap of
`docs/plans/2026-12-08-chart-m1a-tpm-grammar-amendment.md` §2.2, which covers
only perly's classes and precedence. The list's header records that, that
deriving them has no bootstrap cycle (measured), and perigrin's ruling: they
are listed until M6.

M1a (`docs/plans/2026-12-06-chart-m1a-declarations-design.md`) keeps its
committed records and lists under `testdata/m1a/`: `bar-rdscope.txt`, the
`oracle-grade:` lines for `chart` and `rd` measured at its base `100d59c8`,
whose `chart` exact sum is the §3 bar and whose `rd` lines are the RD floor;
and `g7-module.txt`, the G7 module, its selection rule (`g7-closure.pl`), chalk
commit, perl library, machine and command. `TestM1aRecords` checks both are
complete. `refused-modules.txt` and `rebased-sites.txt` are the bar's lists
("Per-site grading").

**G7, start-up.** `cmd/g7` is a minimal binary: it loads the embedded tables, the `.tpm` grammar, and the G7
module's imports with the loader, uncached and transitively, then parses the module to its first result and exits,
printing its per-stage split (embedded tables, `.tpm` grammar load, the `.tpm` files the closure reads with each
one's and their total recognition time, import load, parse) and a `branching=` field. `offline/g7.sh` builds it with
`go build`, takes the module, chalk commit and perl library from `testdata/m1a/g7-module.txt`, refuses a chalk at
`${CHALK_DIR:-/home/user/perigrin/chalk}` that is not at the recorded commit, times seven runs from exec as wall
clock, prints them with the machine, the stage split and `median <ms> branching=off|on`, and exits 1 with
`G7 bound exceeded` where the median passes `${G7_BOUND_MS:-100}` ms; any other failure exits with another status.
It appends to `testdata/m1a/g7-timings.txt` only under `G7_RECORD=1`, and refuses a perl library root that does not
exist. The `.tpm` per-file times re-read each file after the import load, whose recognition of the same file left the
recognizer's cache warm, so they are a lower bound on what the load paid for it, and inside its figure, not beside it.

## The grammar: `grammar/perly.go`

`grammar/perly.go` holds `perly.y`'s rules as data, one rule per line in
`perly.y` order, each citing the alternative it implements:
`lhs: rhs # perly.y:N`, or `# perly.y:N, fitted: <why>` where the rule takes
what `internal/lexer` emits in place of what toke.c does. The committed
tables hold 349 rules over 112 nonterminals and 124 terminals.

- **The reference list**, `grammar/testdata/perly/alternatives.txt`, is
  bison's report of `perly.y` at 94e50866: 348 alternatives over 114
  nonterminals. `offline/perly-alternatives.sh` regenerates it byte for byte.
- **The ledger**, `grammar/testdata/perly/ledger.txt`, marks every
  alternative: 289 ported, 37 fitted, 18 excluded and 4
  refused-by-precedence. An exclusion's reason is one of the closed list in
  `grammar/ledger.go`; today 5 `refused-in-action`, 8 `folded-into-token`,
  2 `keyword-plugin`, 1 `conditional-refusal`, 1 `error-recovery` and 1
  `interpolation-only`. `TestPortLedger` holds the citations and the ledger
  equal, `TestLedgerExclusionReasons` the reasons to the list, and
  `TestUnfittedRulesMatchPerlyY` every rule not marked `fitted:` to the text
  of the alternative it cites, symbol for symbol, less bison's mid-rule
  actions and `%empty`.
- **Refusals.** The five alternatives whose actions refuse unconditionally
  (`perly.y:1105`, `1109`, `1541`, `1546`, `1553`, on
  `grammar/testdata/perly/refused-in-action.txt`) have no rule, and the four
  comparison chains (`1466`, `1468`, `1484`, `1486`) are
  `refused-by-precedence`. `TestLedgerRefusals` holds, for each,
  `testdata/refusals/<line>/refused.pl`, which the chart refuses (a chain's
  dangling form, `$a <=> $b <=>`), beside `accepted.pl`, a nearby form the
  chart accepts; the pinned perl gives both verdicts.
  `testdata/port/refused-where.txt` holds where each port snippet under a
  `*-refused` directory is refused, one `<snippet> <table|grammar> <byte>`
  line each: `table` where chart/lex finds a token no class admits
  (`lex-unmapped`), `grammar` where the recognizer refuses.
  `TestRefusedSnippetsRefusedWhere` fails on a snippet
  that moves to the other cause or byte until the list is reviewed.
- **Start forms.** All seven of `perly.y`'s start forms (`perly.y:187-268`)
  are start rules. The program form is the one a file is recognized by, and
  the only one graded. Each of the other six begins with its `GRAM*`
  selector, a token perl's parser pushes and the lexer never emits, so
  `TestStartForms` puts the selector before the lexed tokens itself, and tests
  each form only on input that lexes the same from statement start:
  `internal/lexer` exports only statement-start states.
- **Token classes** are declared beside the rules by terminal name, one slot
  per lexed token `perly.y` declares (`%token`, `%left`, `%right`,
  `%nonassoc`), in the order it first declares it; the `GRAM*` selectors,
  `PLUGEXPR`, `PLUGSTMT`, `PREC_LOW` and `UMINUS` have none, and the
  `PLUGIN_*` terminals' classes are derived ("Library operators"). A builtin's or an operator `CORE.tpm` declares keeps
  only its slot here, its classes being generated from `CORE.tpm` ("The generated tables: `make chart-tables`"). They are
  compiled into the token table
  (`grammar/tokens.go`, spec §7). toke.c is the authority for which terminal
  a token is, cited by line where a class is not plain. Where pvm's key cannot see what toke.c reads,
  perigrin has ruled extensions of §7, each named in the section that uses
  it: the neighbour flags `Glob`, `Name`, `Label`, `SortParen` and `Array`;
  the token's own `Global`, `LineColon` and `Blanks`; the prefixes for a
  version, a package name and `CORE::`; and the fitted terminals `CAST_*`
  and `amper: PRIVATEREF`.
- **Precedence** is generated from `CORE.tpm`, but for the tokens it does not declare, which `perly.go` anchors by
  name, and ignored by recognition (below).

Each family's section below gives its fits and its known limits. A limit
carries a `shortcut:` comment in the code and, where a test can reach it, a
pinned test row that fails when the limit goes.

### Attribute lists

`internal/lexer` emits `my $x :Foo(arg) Bar` as a colon, words and a
parenthesised argument scanned as Perl; toke.c emits one COLONATTR and one
ATTRLIST holding every attribute and its argument as an opaque string
(perly.y:1070 is fitted to the lexer's tokens). Known limits:

- An attribute's argument is one token, never `(` or `)`. `:Foo(a, b)`,
  `:Foo(1+2)` and `:Foo(())` are refused, where perl accepts them, until the
  lexer scans an argument as one token
  (`01a19fb5-79d7-76c5-a8b1-25fd04ddfb4a`). No corpus file meets this, so
  `lexer-defects.txt` has no entry for it.
- An attribute name is a plain identifier to toke.c. pvm emits a
  package-qualified word as one token, so `:Foo::Bar`, `:Foo::` and `:Foo'Bar`
  are accepted where perl refuses them ("Invalid separator character"), until
  the same lexer issue (`01a19fb5-79d7-76c5-a8b1-25fd04ddfb4a`) lands.
- An attribute after one whose name some class names (e.g. `use`, `my`) is
  not matched: `:use shared`, `:my shared` and `:no Foo` are refused where
  perl accepts them. `grammar.OtherWord` stands for a word no class names, so
  the set of such names grows as classes name words.
- `state`, `when`, `given` and `default` map to KW_MY, KW_WHEN, KW_GIVEN and
  KW_DEFAULT with or without their feature, and resolve keeps those readings
  only with the feature on ("Resolve"), so `state $x :Foo(1) = 2;`,
  `$y = 1 when $x;`, `given ($x) { 1 }` and `given ($x) { default { 1 } }` are
  refused without it, as perl refuses them (`TestResolveFeatures`). `when` and
  `default` outside a topicalizer are accepted under the feature, which is
  parity: under `use feature 'switch'` the pinned perl gives syntax OK for
  `when (1) { 1 }` and `default { 1 }` and fails only at run time, so there is
  no scope refusal to make.
- `for our (…)` and `for state (…)` at a statement start are refused, as toke.c's
  `yyl_foreach` croaks "Missing $ on loop variable" there (only `my` may open a
  parenthesised list); `1 for our ($x);` stays accepted. The statement start is
  read as the token two back from `our`: a file's start, `;`, a block's `{`, a
  block's `}`, a label's `:`. The label's colon is told from an attribute list's by
  a neighbour flag (`Label`, on a label's word and on its colon), so
  `L: for our ($x) (1) {}` is refused as perl croaks, while
  `my $y : for our ($x);` stays accepted.
  One leftover: a `do`, `eval` or anonymous-sub block's `}` reads as a statement
  start, so `do {1} for our ($x);` is refused where perl accepts it, because the
  lexer does not mark what a `}` closes (`01a1a422-9176-7153-8625-6535b483a4b4`).
  The croak is not a syntax error, so these forms are inline rows in
  `TestPortLoopsRefusals`, not snippets.
- `my $x :if;` is accepted, where toke.c refuses the keyword as an attribute.
- A `:` after `my`, `our` or `state` and a variable is the attribute colon when
  an identifier character follows (toke.c's `yyl_colon`), so
  `$c ? my $x : shared;` is refused as perl refuses it. The key sees two
  tokens back, so two cases stay accepted where perl refuses them, until the
  lexer marks the `)` that closes a `my` list and the colon that separates
  attributes (`01a1a314-e3f8-765f-abf2-159425ed764e`):
  `$c ? my ($x) : shared;`, which looks like `$c ? (my $x) : shared;`, and
  `$c ? my $x : shared : 1;`, whose second colon looks like the one in
  `$a ? $b ? 1 : c : d;`. `TestPortTermsAttributeColon` pins both. A word opens
  an identifier only with a letter, `_` or a UTF-8 byte (under `use utf8`), so `$c ? my $x : ::foo;` is accepted
  as perl accepts it.
- Because `state` is a declarator with or without `use feature 'state'`
  (`01a1a29c-cd50-79a8-b87a-e9615c52af65`), `$c ? state $x : shared;` is refused
  without the feature, where perl reads `state` as a word and accepts it.
- A quote-like neighbour's class also records whether it opens with a letter
  (`qw`, `q`, `qq`, `m`, `s`, `tr`, `y`), and an unnamed word's whether it opens
  with a letter, `_` or a UTF-8 byte. This extends spec §7's neighbour class, which names the
  text only of words, operators and closing brackets, so that a class can say
  "an identifier character follows". Lookup stays constant-time and
  allocation-free: the extra ids are fixed at compile time and `Intern` adds one
  branch.
- `tdt-unseen` counts seven ATTRLIST pairs (a word after a word or `)`, and a
  word, number, quote or variable after `(`) that no `-DT` fixture shows, an
  artifact of the fitting; they are reviewed at completion.

The string-bitwise operators are feature-blind. `internal/lexer` emits `|.`,
`&.`, `^.` and `|.=` as operators with or without `use feature 'bitwise'`
(toke.c lexes them only under it), so `$y = $a |. $b;` is accepted where perl
refuses it without the feature. Known limit, until the lexer tracks the
feature (`01a1a24e-f0aa-7a97-90d8-e4f86efa1e3b`).

`try`, `catch`, `finally` and `defer` map to their keywords with or without
`use feature 'try'` or `'defer'` (toke.c reads them as words without it), and
resolve keeps the keyword readings only with the feature on, so
`try { 1 } catch ($e) { 2 }` is refused without it, as perl refuses it
(`TestResolveFeatures`). Where perl reads them as plain words they are words
too (see "Scope-decided words"), so `sub try {} try 1;` and `catch(1)` are
accepted.

A LABEL is a word with no package separator and a one-byte colon after it on
its own line (blanks only between; the word's `LineColon`), where a statement may start: toke.c's label
scan reads a line at a time and scans the word without `::`. `L\n: 1;`,
`L #c\n: 1;` and `L::M: 1;` are refused.

`catch (` takes a plain lexical name: `catch ($::e)`, `catch ($Foo::e)`,
`catch ($_)`, `catch ($1)`, `catch ($^W)` and `catch ($')` are refused, as the
action declares the variable with `my`, and `catch ($e)`, `catch ($a)` and
`catch ($ARGV)` are accepted. The refusal is a PERLY_DOLLAR class excluded two
tokens after the word `catch` with a `(` between (a `Global` part: no plain
identifier, or `$_`), so `catch => $_;` and `print catch . $_;` keep the
variable. `$p->catch($Foo::x);` is accepted because a word after `->` is a name
(`Neighbour.Name`), which the exclusion's `catch` word does not match.
shortcut: the exclusion also refuses `catch($_);`, which perl accepts with the
try feature off; it is pinned in `TestPortScopeDecidedKnownLimits`.

### Version tokens after `package`, `use` and `no`

toke.c forces a version into a BAREWORD after `package NAME` and after `use`
or `no` (and an empty one when none is written); `grammar/versions.go` gives
pvm's Number or v-string that class. The key drops a number's text and what
follows it, so chart/lex derives both into the Number's `Prefix`
(`lex.versionShape`): `grammar.VersionStrict` for what `force_strict_version`
reads (`1`, `1.23`, not `01`, `1_0`, `1.`, `0x10`, `1e3`), `grammar.VersionLax`
for what `force_version` reads (digits, `_` and `.`), and neither unless
whitespace, `;`, `{`, `}` or the end of the file follows, as `lib 1.2, 3` is a
term to toke.c. Known limits:

- `package Foo v1.2.3;` and `package Foo v1.4.0 {1}` are refused: after a
  package name the lexer does not scan a v-string (`scanVString` wants a term),
  so it emits `v1`, `.`, `2.3`. The lexer issue is
  `01a1a481-ebef-7f2d-99bd-fab0cc8aaf7c`; the two Guacamole files that hit it
  are on `testdata/lexer-defects.txt`.
- `use VERSION MODULE` (`use 5.036 strict;`) is refused. toke.c lexes that
  module as an ordinary term, so taking it would take `use 5.036 foo bar;` too.
- The version BAREWORD is also the term BAREWORD, and no terminal tells them
  apart. After a version that follows a module, `TokenClass.NotNext` (a list)
  refuses the comma and the operators that only join two terms
  (`=> . x ? == != || // && .. ... =~ !~ ** <=> eq ne lt gt le ge cmp = += -> | ^ >> > >=`
  and the other assignment operators, not `**=` and `//=`). `- + * % & < / <<`
  and `**=`, `//=` can open a term (a glob, a match), so they are accepted, as
  perl accepts them; `<=` is a readline's `<` to toke.c, so it stays accepted
  too. `use lib 1.2 x;`, where `x` is a word, is refused, and `isa` is a plain
  word there to perl, so `use lib 1.2 isa 3;` is accepted where perl refuses
  `isa 3`, as on the base.
- A bare word after `use MODULE` is a term (`use constant FOO => 1`,
  `use lib foo bar`, `use lib foo %h`), and refused when what follows is
  something toke.c refuses after an unknown bareword: a number, a quote, `[`,
  `\`, `!`, `~`, an array or `$#` variable (the neighbour's `Array` flag), a
  `::` word and any keyword that is not an operator word, `not` included.
  `use lib foo x;`, `use lib foo x, 1;` and `use lib x x;` are accepted where perl
  refuses them, since refusing `x` after a word would also refuse `use lib foo x 3;`,
  which perl accepts (pinned in `TestPortPackageAndUseRefusals`). `use lib foo { }` and
  `use lib foo $$x` are accepted, as perl does (pinned beside the other
  `use lib` rows), and `use lib foo __END__` is refused where perl accepts it,
  for want of the indirect-object family.
- `Neighbour.Array` is on a variable opening with `@` or `$#`, so a word's key
  can tell `foo @x` from `foo $x`. Like `Glob`, `Name` and `Label` it is a
  neighbour flag decided from the token's own text, an extension of spec section
  7's neighbour class by perigrin's ruling; INTERN's reference derives it
  independently (`refClassOf`) and `keyText` renders it with the neighbour.
- A delimited number two after `use` or `no` is a version and no term, unless
  `=>` stands between, after which toke.c reads a term (`(no => 1 , 2)`).
- The Number version shape extends spec section 7's key with a part it did not
  have: the number's own text and the byte after it, derived by chart/lex
  into `Prefix`. perigrin ruled it so, as he did for `Glob` and `Name`.

### The repetition operator `x`

toke.c's `KEY_x` makes `x` the repetition operator exactly when `PL_expect`
is XOPERATOR, which a token that completes a term leaves; otherwise it is a
word. A token class marked `Completes` is such a token, and `init` in
`grammar/perly.go` derives MULOP's `x` classes from the marks. As a word `x`
is `BAREWORD`, `PRIVATEREF` before `(`, and after each statement-start token
(`stateStarts`: a file's start, `;`, a block's `{` or `}`, a label's colon)
every scope-decided reading a plain word gets there (`addStatementX`:
`FUNC0SUB`, `UNIOPSUB`, `LSTOPSUB`, `NOAMP`, `METHCALL0`, `METHCALL`), with the
`{` after it a block as after any such word, so `x {1};`, `x { a => 1 } 1;` and
`sub x {1} x 1, 2;` are accepted as perl accepts them. A block's `}` includes
the `}` of `map`, `grep` and `sort`, so `@a = sort { 1 } x 1;` and
`@a = map { 1 } x 3;` are accepted too, as perl accepts them once `sub x;` is
declared. After a term that is not a block the set is unchanged
(`TestXOperatorAfterTermUnchanged`). After the `}` of a `do`, `eval` or
anonymous sub, where perl expects an operator, the readings follow as well,
by the shortcut that reads such a `}` as a statement start
(`01a1a422-9176-7153-8625-6535b483a4b4`): `$y = do { 1 } x 3;` gives `x`
`BAREWORD FUNC0SUB MULOP NOAMP UNIOPSUB`. No verdict changes, because the
grammar never sets two terms side by side; the set is pinned in
`TestXAfterBlockBraceKnownLimit`. The widening raised
`tdt-unseen` from 860 to 915: no corpus file starts a statement with a call to
a sub named `x`, so perl's `-DT` never shows the 55 new pairs, each reviewed in
`testdata/tdt/unseen-reviewed.txt`. `terminals-per-token` stayed 1.213, as no
corpus token is `x` after a statement-start token. Known limits:

- A block's `}` is not treated as completing a term for the `*` that follows
  it (`if (1) { } *print x 3;` is accepted, as perl does), because the
  neighbour cannot tell a statement block's `}` from a `do` block's. So
  `$y = do { 1 } * ref x 3;` is accepted, where perl refuses it, until the
  lexer marks what a `}` closes (`01a1a422-9176-7153-8625-6535b483a4b4`).
  The row is pinned in `TestPortListOperatorsXRule`.
- A class that ends a term must be marked `Completes`, or `x` after it is
  read as a word: `]`, the `}` closing a subscript or an anonymous hash, a
  quote-like (`qw`), a variable, a number and a string are marked; a family
  that adds one (`PMFUNC`, `PRIVATEREF`) marks it too.
- A bareword after `sort` (or `sort(`) is the sort sub's name and does not
  complete a term, so `sort foo x 3;` is refused as perl does. After the other
  list operators that take a filehandle the bareword is one only when no sub
  of that name is declared, so `print FH x 3;` is scope's to decide and is
  accepted (see Indirect objects).
- The `{` after a list operator whose `PL_expect` is XTERM is an anonymous
  hash to toke.c, whatever the lexer decided, so `sprintf {$fh} $x;` is
  refused as perl does; the `{` of a sub named like such an operator
  (`sub open {`, `sub join {`) is a block again through a class conditioned on
  `sub` two tokens back.

### Subs and phasers

**Citing a rule inside a fitted alternative.** The ledger marks an
alternative, not a rule. An alternative with one rule as written and another
fitted (638) is marked `fitted`, and its as-written rule is cited
`perly.y:N, fitted: as written; ...`, naming the rule that is the fit.

A named sub's attributes are the same ATTRLIST fit, with the same limits
(`01a19fb5-79d7-76c5-a8b1-25fd04ddfb4a`). `internal/lexer` emits the argument of
`:prototype(...)` as one Prototype token, which the fit takes as an argument.
Beyond them:

- `sub foo :lvalue ($$) { 1 }` is accepted where perl refuses it: the tokens
  are the same with or without a space before the parenthesis, so the chart
  cannot tell an argument from a stray list. Until the lexer scans an argument
  only where the parenthesis touches the name (`01a19fb5-79d7-76c5-a8b1-25fd04ddfb4a`).
- A colonless attribute after `method` or after `:prototype(...)` is refused
  where perl accepts it (`sub :method lvalue { 1 }`, `sub :prototype($) lvalue { 1 }`): the token table
  reads a word as ATTRLIST after a colon, a parenthesis or a word no class names, and `method` is named
  and a Prototype is no word (`01a19fb5-79d7-76c5-a8b1-25fd04ddfb4a`). No corpus file meets this.
- The lexer scans a prototype only after `sub NAME`, so the `(` after `BEGIN`,
  `END` and their kin is an ordinary parenthesis and `BEGIN ($$) { 1 }` is
  refused where perl accepts it (`01a1a44e-8f26-706b-96d4-b3e6d7f55c3f`). No corpus file meets this.
- `sub` is KW_SUB_named when a name follows it (an identifier, or a word
  opening with `::` or `'`, as toke.c's yyl_sub reads it) and KW_SUB_anon when
  none does. BEGIN, END, CHECK, UNITCHECK, INIT, AUTOLOAD and DESTROY are
  KW_SUB_named when no name follows, and rule 638 is fitted to take them with
  no name. `TokenClass.NextName` and `NotNextName` test this through a derived
  table part (one bit per next class), not a list of classes.

### Signatures

toke.c makes `sub` KW_SUB_named_sig (or KW_SUB_anon_sig) under the signatures feature and KW_SUB_named
otherwise (`yyl_sub`, `toke.c:5965-5975`, `is_sigsub`), and scans a prototype only without it. Recognition does not
track the feature, so each `sub` is both terminals of its pair, and the split is the lexer's tokens: a Prototype
token after the name is the traditional rule's, parentheses holding parameters are the signature's.
`sub f { 1 }` and `sub f;` are therefore recognized both ways. Resolve keeps one by the feature in force at the `sub`
(`use feature 'signatures'`, `use experimental 'signatures'`, `use v5.36`; "Resolve" below). Without the feature a
parenthesised list straight after the name is a prototype, which perl accepts (`sub f ($x) {}`, `sub f ($x = 1) {}`),
and one after an attribute list is refused, as perl refuses it (`sub f :lvalue ($x) {}`;
`TestResolveFeaturesPrototypeNotRefused`, `TestWaypoint2Refusals`).

`internal/lexer` emits a parameter's sigil and name as one Variable token (`$x`, `@r`, `%h`) and a bare placeholder
as the sigil alone (`$`, `@`, `%`), which is the sigil's terminal either way (as `scalar: PERLY_DOLLAR` is fitted at
perly.y:1846). So `sigvar: PRIVATEREF` (1089) is `excluded folded-into-token`, and `sigvar: %empty` (1087) is the
only sigvar the chart ever uses. A parameter's default is a `term`, as written. Rules 1105 and 1109 (a slurpy
parameter with a default) and 1546 (an anonymous sub with no body) refuse in their actions and have no rule:
`TestPortSignaturesRefusals` pins them. A signature after the attributes is the grammar's order, and one before them
(`sub f ($x) : lvalue { 1 }`) is refused, as perl does.

Known limits, each pinned in `TestPortSignaturesKnownLimits`, accepted where perl refuses:

- A conditional refusal in an action is not ported: `sub f (@r, $y) { 1 }` (slurpy not last),
  `sub f (@r, @s) { 1 }` (two slurpies), `sub f (:$n, $x) { 1 }` (positional after named),
  `sub f ($x = 1, $y) { 1 }` (mandatory after optional) and `sub f ($x = ) { 1 }` (an empty default is legal for the
  placeholder `$=` only, and `$x` and `$` are one terminal).
- toke.c reads a signature in a state of its own (`yyl_sigvar`, `toke.c:5524`), which `internal/lexer` does not
  model (v0.1 `01a1a903-2d8d-713e-b264-bc8119a6a737`), so its tokens are the general ones: `sub f ($x += 1) { 1 }` lexes `Variable:$x Operator:+= Number:1`, where
  yyl_sigvar reads only `=`, `//=` and `||=` after a parameter; `sub f ($x::y) { 1 }` lexes one `Variable:$x::y`, where it
  reads a name with no package; and `sub f ($_) { 1 }` and `sub f (@_) { 1 }` are the globals, which perl refuses in a signature.
- Named parameters (`:$n`) take `optcolon` as written; `:@n` and `:%h` are refused, as perl does.
- toke.c makes BEGIN, END and their kin KW_SUB_named_sig under the feature (`toke.c:8315`), and the chart gives those
  words no signature alternative, so `END ($x) { 1 }` is refused where perl accepts it
  (`TestPortSignaturesPhaserLimit`; BEGIN dies at run time under `-c`, so END is the pinned row). The lexer scans
  neither a prototype nor a signature after those words (`01a1a44e-8f26-706b-96d4-b3e6d7f55c3f`). A fitted 608 without the name and seven more classes would take it, and would
  accept `BEGIN ($$) { 1 }` through the signature (that row in `TestPortSubsRefusals` would flip).

### Classes, methods and fields

`class NAME VERSION` is fitted as `package` is (perly.y:278, 294): pvm emits the name and then the version, which toke.c
forces first, so each rule has a form with and without the version BAREWORD, and a word two after `class` is never the
version (`afterWordSlot`). The name is a BAREWORD wherever it stands, keyword or not (`toke.c` KEY_class forces it with no
keyword check), as is a method's (`yyl_sub`). `method` is KW_METHOD_named or KW_METHOD_anon on the same split as `sub`
(a name follows or not). `class`, `field`, `method`, `ADJUST` and `__CLASS__` are feature-gated: each is its keyword and,
as toke.c reads it with the class feature off, a word (`class(1);`, `my $x = field;`; see "Scope-decided words"), and
resolve keeps the keyword with the feature on and the word with it off. The mid-rule actions (`$@8`, `$@24`) are not ported. 1553 (`method` with no body) refuses in its action and has
no rule. Known limits, pinned in `TestPortClassesKnownLimits`:

- `class Foo v1.2.3;` is recognized, as perl accepts it, but only by `class`'s word reading: its keyword reading is the
  package limit above (`01a1a481-ebef-7f2d-99bd-fab0cc8aaf7c`; the lexer emits `Word:v1 Operator:. Number:2.3`), so
  `forest.Parse`, which keeps only the keyword under the class feature, refuses it (`TestResolveKnownLimits`).
- Refused where perl accepts: `field $x :param //= 1;` (the lexer scans `//` after an attribute as a pattern, `01a1aa23-746a-7830-abd3-900a685fa6b0`).
- Attribute arguments are the sub family's limit (`01a19fb5-79d7-76c5-a8b1-25fd04ddfb4a`). `class Bar { } class Foo :isa(Bar 1.2);`
  is refused where perl accepts it: pvm emits `( Word Number )` where toke.c delivers one ATTRLIST. And `method m :lvalue ($$) { 1 }`,
  `method m :lvalue (1) { 1 }` and `my $c = method :lvalue (1) { 1 };` are accepted where perl refuses them as bad signatures: pvm emits
  `( Variable:$$ )` and `( Number )` with or without a space before the parenthesis, so an argument and a stray list look alike.
- There is no refusal row for an attribute list after a class block: neither tokenizer marks that colon as an attribute colon.
- Accepted where perl refuses, each by an action rather than the grammar: a field named `$::x`, `$_` or `$1`, and a
  class that inherits from itself.
- Recognized where perl refuses, and refused through `forest.Parse`: `field`, `method` (named and anonymous) and
  `ADJUST` outside a class under the class feature ("Cannot 'field' outside of a 'class'", `croak_kw_unless_class`;
  `TestWaypoint2Refusals`), a class's scope being its package's (`TestResolveClassScopeEnds`); and, by a word reading
  resolve drops with the feature on, `class if Bar;`, `class Foo Bar;`, `method ;`, `my $c = method;` and the forms
  under `testdata/port/feature-gated/` (`class ;`, `field ($x);`, ...). Without the feature `field $x;` and
  `my $c = method { 1 };` are calls perl accepts, and so does the chart.

### Formats

`internal/lexer` emits a format's picture lines, argument lines and closing
`.` as one FormatBody token (`01a1a5b7-1bcb-7c4c-bbdc-1abedccd7e6b`); toke.c
emits FORMRBRACK, THING and FORMLBRACK … FORMRBRACK terminals. Rule 787 is
fitted to the token (FORMRBRACK stands for it), and 836, 837, 906, 924 and 925,
which build that sequence, are marked `excluded folded-into-token` (a reason
added to the closed list in `grammar/ledger.go`; `ledger-excluded` counts them).
Known limit:

- The argument lines are not parsed, so `format STDOUT =\n@<<<\n$x +\n.\n`
  (a dangling operator) is accepted where perl refuses it, until the lexer
  emits the body's tokens (`01a1a5b7-1bcb-7c4c-bbdc-1abedccd7e6b`). A pinned row
  in `TestPortFormatsRefusals` fails when the limit goes.

### Quote-likes and heredocs

`internal/lexer` emits a quote-like with its interior as one token (Quote,
HeredocOpen or Readline) where toke.c sublexes it, so rule 1328 is fitted as
`listop: FUNC` and rule 1699 as `term: PMFUNC`, each terminal standing for its
whole `SUBLEXSTART … SUBLEXEND` run; `optrepl` (1797, 1798), the substitution's
replacement inside the token, is `excluded folded-into-token`. The terminal
follows toke.c's `S_sublex_start`: THING for `'…'`, `q` and `<<'EOF'`; FUNC
for `qq`, `` `…` ``, `qx`, the other heredocs and a glob `<*.c>`; PMFUNC for
`m//`, `//`, `qr`, `s///`, `tr` and `y`; QWLIST for `qw`. A `"…"` is THING
when it holds no `$`, `@`, `\` or non-ASCII byte and FUNC otherwise, and a
readline `<FH>` THING where a glob is FUNC; chart/lex reads which from the
token's text and gives the constant ones `grammar.ConstantString`, so each
such token admits one. A quote-like's FUNC is always followed by toke.c's
SUBLEXSTART, never by `(`, so the FUNC classes exclude a `(` next (`NotNext`):
otherwise `"abc"(1)` would be read as a call (1326). Heredoc bodies are trivia
(see chart/lex below). Known limits:

- Interpolated code, `s///e` bodies and `qw` lists are inside their one token,
  so `$y = "@{[ 1 + ]}";` is accepted where perl refuses it. It counts in
  `chart-accepted-perl-refused`; a pinned row in `TestPortQuoteLikesRefusals`
  fails when the limit goes.
- A multi-line quote-like begun on a heredoc opener's line swallows the
  heredoc's body (`<<E1 . "a\nbody\nE1\nb"`), so the opener has no body and
  the file is refused where perl accepts it (`01a1a846-5aea`);
  `T1/nested_heredoc.t` is on `lexer-defects.txt`.

### Subscripts

The `;` perly.y spells before a subscript's `}` (`expr PERLY_SEMICOLON PERLY_BRACE_CLOSE`) is toke.c's artifact,
so the three brace rules (1366, 1369, 1373) are fitted without it, and a written `;` there (`$h{1;}`) is
refused, as perl does. A subscript's `{` is `PERLY_BRACE_OPEN` when the lexer did not open it as a block and it
follows a variable, `->`, or a closing `]` or `}` (the cases `ClassOf` calls `BraceSubscript`).

A word alone in a subscript's braces is a string (toke.c's `yyl_leftcurly`, `toke.c:6656-6679`):
`$h{time}`, `$h->{shift}`, `$h{-if}`. `+{ time }` is an anonymous hash and keeps its call reading. toke.c forces the
word only when it is a plain identifier (`scan_word(..., FALSE, ...)` reads no package part, so `Foo::bar`,
`Foo'bar`, `::foo` and `foo::` are not forced) and only spaces or tabs separate it from the `{`, from a minus (but see the filetest letters below)
before it, and from the `}`; a newline or a comment anywhere there leaves the word to the grammar, so
`$h{if\n}` is refused and `$h{time\n}` calls `time`, as perl does.

`TokenClass.Lone` states it: the Lone class names its surroundings (`Prev2`, `Prev1`, `Next` and `Blanks`) and
`CompileTokens` cuts every other class of a word wherever they all hold, as one copy of the class per part the Lone
class names with that part's value excluded, so `Lookup` does no more work. The blanks and the plain name are one
token bit, **`Blanks`**, a §7 extension by perigrin's ruling ("Add the blanks bit"): `chart/lex` sets it from the
gaps between raw tokens, in constant time and without allocating, only on a word a closing bracket follows (the
other words never pay for it), and the table tests it as key part 11. INTERN's reference reads the same bit off the
source bytes (`refBlanks`), and `TestBlanksAgreeWithReference` holds the two together.

One limit, pinned in `TestPortSubscriptsKnownLimits`. `$h{-e}` (and every filetest letter) reads as a filetest,
where toke.c forces the string, because `internal/lexer` emits `-e` as one token (v0.1 `01a1a805-a94e-7b39-8021-c61fe44b13ec`);
the minus rule above holds for every other word. `f()->{foo}` is accepted through the scope-decided family's
call (see "Scope-decided words").

A statement-start `{` is `HASHBRACK` where toke.c's `yyl_leftcurly` default case says so (`internal/lexer`'s
`braceIsHash`, issue `01a1aec4-5d3a`). One limit, pinned in the lexer's `TestStatementStartBraceStaysBlock`: word
characters are ASCII only, so under `use utf8` `{ é => 1 };` reads as a block where perl reads `HASHBRACK`.
A second, pinned in the same test: after `try`, `catch`, `finally`, `default` or `defer` the `{` is always a block
(`preblock`), so a declared sub of that name called with a hash, `sub try {} try { "a", 1 };`, reads as a block
where perl reads `HASHBRACK`.

The first token of a block opened in XREF (`map`, `grep`, `sort`, and the handle slot of `print`, `printf`,
`system`, `exec` and `CORE::say`) follows toke.c's `block_expectation`: a `{` there is `HASHBRACK` whatever is
inside it, and `sub` then `:` an attributed anonymous sub rather than a label (`internal/lexer`'s
`blockExpectsTerm`, issue `01a1ea64-2d7c`). So `map { { $_->get_columns } } @x` builds an anonymous hash, and
`map { { 1; } } @x` is refused, as perl -c refuses it. A sub or method named like one of those words is not
XREF: `sub print { { 1; } }` keeps its block. Two limits, pinned in `TestBlockExpectationBraceKnownLimits` here and in
the lexer: a bare `say` is not XREF, because the lexer does not track the say feature, so `use v5.10; say { {1;} } 1;`
is accepted where perl reads `HASHBRACK` and refuses; and a newline or comment between `sub` and `:` is skipped as a
space is, so `map { sub` NEWLINE `: lvalue {1} } @x` is accepted where toke.c loses the `sub` with its line and perl
refuses.

A `{` after `use` or `no` MODULE is `HASHBRACK`, as toke.c's `S_tokenize_use` leaves a term expected after
the module name (`internal/lexer`'s `useArg`, issue `01a1c83a-0466`). One limit, pinned in the lexer's
`TestUseModuleBraceVersionKnownLimit`: after the version the lexer still expects an operator where toke.c
expects a term, so every term-or-operator character after a version (`% & * < / .`) is read as an operator:
`use M 1.0 %h;` reads `%` as modulus, `use M 1.0 <FH>;` and `use M 1.0 .5;` are refused and `use M 1.0 / 3;`
accepted, where perl -c accepts the first three and refuses the last. Taking it moves `**`, `//` and `<=>` after a version
off `notAfterVersion` (they lex as a glob, a match and a readline), and the version/term shortcut in
`grammar/versions.go` then lets recognition take `use lib 1.2 ** 3;`, which `forest.Parse` refuses by scope.

### Indirect objects

`indirob` is ported as written: a bareword, a scalar, a block or a
PRIVATEREF, after a list operator (`print STDERR 1`, `print $fh 1`,
`print {$fh} 1`, `print(STDERR 1)`), a method word (`new Foo`,
`new Foo(1)`, `meth $obj 1`, `meth { $obj } 1`) or `&` (perly.y:1842's
as-written rule, so `&$code`, `&$code(1)` and `\&$code` are accepted).

- A word before a variable, a block or another word is METHCALL0 (toke.c's
  yyl_just_a_word and intuit_method); before another word it is METHCALL as
  well, since only the token after that word says which. A declared sub
  would be called instead, which scope decides, so the word stays a BAREWORD
  too.
- A `{` the lexer took for an anonymous hash after a word no class names is
  also a block: without a declared sub toke.c's METHCALL0 leaves PL_expect at
  XBLOCKTERM, so `foo { a => 1 };` is a method call with a block indirob, and
  with one the `{` is a hash, which scope decides.
- After `sort` a bareword is the sort sub's name whether or not a sub of that
  name is declared (toke.c:8158, "indir obj regardless for sort"), and
  PL_expect is XTERM after it, so `sort foo x 3;` is refused. The `(` of
  `sort(` carries the neighbour flag `SortParen` (spec §7's neighbour class,
  extended by perigrin's ruling as `Glob`, `Name` and `Label` are), since
  toke.c's yyl_leftparen lets the word after it be the name too, so
  `sort(foo x 3);` is refused. The `(` of an attribute named `sort`
  (`my $x :sort(1);`) carries the flag too, so its argument has ATTRLIST
  classes after the flagged `(`. `init` gives the `x` derived from a class its
  `NotPrev1` as `NotPrev2`.
- A sub's name after `&` is PRIVATEREF and BAREWORD (a lexical sub's or a
  package sub's, scope decides). A glob's name and a bareword filehandle are
  BAREWORD only.

Recognized where perl refuses them, because a declaration would make perl
accept them, and refused by resolve ("Scope-decided words", `forest/resolve.go`).
Recognition's acceptance is pinned in `TestPortIndirectObjectsRefusals`; each
refusal sits beside the declaration under which perl accepts it in
`TestResolveScopeDecidedWords`:

- `print FH x 3;`, `print(FH x 3);` and their kin after printf, say, open,
  binmode, exec and system: toke.c reads the word as a filehandle only when no
  sub of that name is declared, and leaves PL_expect at XTERM after it, so `x`
  is a word; `use constant FH => 1; print FH x 3;` is valid perl.
- `new Foo x 3;` and `foo bar x 3;`: with no declared `new` or `foo`
  intuit_method leaves PL_expect at XTERM after the class.
- `foo { a => 1 } x 3;`: a block after a method, a hash after a declared sub.

`print x x 3;` stays accepted: `x` right after `print` carries no
scope-decided reading in the token table, so resolve cannot read it as a
filehandle (`TestResolveKnownLimits`).

`print STDOUT $foo bar();`, `say STDOUT $foo bar();`, `print STDOUT $foo bar;`
and their kin (`print STDERR`, `print(STDOUT`, `printf`, a declared `FH` or
`bar`, a qualified `main::STDOUT` or `Foo::FH`): recognition reads the handle as METHCALL0 with `$foo` its indirect
object, as in `STDOUT $foo bar();`, which perl accepts. After `print` toke.c
reads the word as a filehandle, or a call if declared, never a method, lexes
`$foo` at XTERM and `bar` where an operator is expected, a syntax error; resolve
drops the method reading, a qualified handle's too though its other readings
stand (the qualified-name shortcut below), so `forest.Parse` refuses each. `print $foo bar();`
stays accepted, `$foo` the handle (`TestScopeDecidedParity`,
`TestPrintFilehandleVarWordForms`). `print {$fh} $foo bar();` is refused by
recognition. The token key cannot state it: `print` is three tokens before `bar`.

`print $fh [];` is accepted by recognition and refused by the forest: perl
refuses it through `indirob: scalar %prec PREC_LOW`, a precedence refusal
(`TestWaypoint2Refusals`, beside `print $$fh[0];`).

### Slices, glob elements, postfix dereference and sigil casts

The slices (1594-1624, `sliceme`, `kvslice`) and glob elements (1349, `gelem`) are ported as written, the brace
forms fitted without toke.c's `;` as the subscripts are. A `{` after a cast's sigil, a glob's `*` or a sub's `&`
opens a block (`*{"g"}`, `&{$c}(1)`, PREREF) unless its `}` follows at once, which toke.c reads as `HASHBRACK`, so
`${}` and `&{}` are refused (that `{` admits nothing, since no `-DT` capture of a file perl accepts holds one); these are classes keyed on the `{`'s neighbours, and `ClassOf` does not record them. A
`{` past the glob's name is a subscript (`*g{CODE}`, TERM): `ClassOf` calls the `{` after any name
`BraceSubscript`, so a lone word there is a string as in `$h{if}`.

**The fitted cast terminals**, an extension of spec §7 by perigrin's ruling ("Fitted cast terminal"): `CAST_DOLLAR`,
`CAST_DOLSHARP`, `CAST_SNAIL`, `CAST_PERCENT_SIGN` and `CAST_STAR` are the only terminals perly.y does not declare
(`grammar.CastTerminals`, held by `TestClassSlotsAreThePerlyYTokens`). pvm emits a whole variable (`$x`) as one token
the variable heads fit as `PERLY_DOLLAR`, and a cast's sigil (`$$x`, `${ … }`, `@{ … }`, `$#{ … }`) as its own `DerefSigil`;
were the sigil `PERLY_DOLLAR` too, `scalar: PERLY_DOLLAR indirob` would read `$y = $x $z;`, `$x{1; 2};` and
`$x foo;` as casts. So a `DerefSigil` maps to the cast terminal, and `scalar`, `ary`, `hsh` and `arylen` gain
`CAST_* indirob` rules fitted to 1846-1862 (`$#$r` and `$#{name}` stay one `Variable`, `arylen: DOLSHARP`); `star: PERLY_STAR indirob` (1868) needs none, since pvm already emits a
glob's `*` apart from its name. The ratchet's tdt comparison reads a cast terminal as the perly.y terminal it names,
matched against toke.c's head or, for the star of a postfix dereference, a type the `postfix-deref` family folds
onto the token.

**The fitted call terminal**, by perigrin's ruling ("Extend fitted-terminal"): `amper: PRIVATEREF`, perly.y:1842's
fit for a word before `(`, stands for toke.c's zero-width `&` and the name. The tdt comparison reads the chart's
PRIVATEREF as matching a token the `noamp` family aligns with `PERLY_AMPERSAND` folded onto it (`callFit`), keyed on
the fixture's family and fold, never on the token's text.

**Postfix dereference** is one `Variable` token after `->` (`$*`, `@*`, `%*`, `&*`, `**`, `$#*`), and a bare
`@` or `%` there opens a slice. By perigrin's ruling ("Yes, if measured small") the variable heads leave `->` out
(`NotPrev1`), and classes keyed on the text after `->` take it: `@*` and `%*` map to their sigil's cast terminal,
`$*` and `**` to `CAST_STAR` (`$*` as its star, since `CAST_DOLLAR` there would read `$r->$*{a}` as a method named
by a cast), `&*` to `PERLY_AMPERSAND` and `$#*` to `DOLSHARP`, which nothing else after `->` is. So `$r->@*[0]`,
`$r->%*{a}`, `$r->**{CODE}`, `$r->$#*[0]` and `$r->$*(1)` are refused, and a `$` variable after `->` stays a
method's name. The lone `$` pvm emits for `->${` is a cast's sigil, `CAST_DOLLAR`, so a method named by a cast
(`$x->${\ 'm'}`, `$x->${$m}(1)`) is accepted. The generator's literal check lexes a class keyed on `->` after one, and a `DerefSigil`'s before a
variable. Interleaved Intern and Lex benchmarks against the base show no per-token cost.

A blank between `->` and `@` leaves toke.c's `->` a `TERM(ARROW)`, and the nameless `@` is then `PREREF(PERLY_SNAIL)`
(yyl_snail), so `$r->@ {"a"}` is the slice `$r->@{"a"}`: the `DerefSigil` after `->` maps to `PERLY_SNAIL`, never to
`CAST_SNAIL`. After `->% {`, `->* {` and `->& {` toke.c reads an operator and perl refuses; `->* {` is accepted, since
the key cannot tell `*{` from `* {`.

One limit, pinned in `TestPortSlicesAndDerefsKnownLimits`: a cast of a block that opens with `{}` is accepted
(`${ {} }`, `@{ {} }`, `%{ {} }`, `&{ {} }`, `*{ {} }`, `$#{ {} }`, `$x->${ {} }`, `${ {} }{a}`, `print ${ {} };`), where
toke.c's `scan_ident` reads `${ {` after any sigil as the punctuation variable `{` and perl refuses the `}` left
over ("Unmatched right curly bracket"); `internal/lexer` emits a `DerefSigil` and two `{` there, so the root is the
lexer's token (v0.1 `01a1a9d4`).

### Scope-decided words

Whether a bareword is a declared sub, and of which prototype, is scope, decided after the chart by resolve (below).
A word the neighbours leave undecided (`TestPortScopeDecidedSuperpositionBounded`) is every terminal it could be:
BAREWORD, NOAMP, FUNC0SUB and UNIOPSUB, LSTOPSUB too before a `{`, and METHCALL0 where the indirect objects
put it (perly.y:1046, 1330, 1646, 1678, 1680, 1691). The neighbours decide the rest, as toke.c's yyl_just_a_word does:

- Before `=>` a word is BAREWORD (toke.c:8176), a keyword too: toke.c checks for `=>` before it looks a word up
  (yyl_fatcomma, toke.c:9332-9336 and 9440-9453), so init's `cutBeforeFatComma` takes every class keyed on a word's
  text away there, `x`'s included (`f(eq => 1, print => 2)`, `{ y => 2 }`; `$a x => 1` is refused, as by perl).
- `AUTOLOAD`, `DESTROY`, `BEGIN`, `UNITCHECK`, `CHECK`, `INIT` and `END` name a sub only where a statement starts
  and are any word elsewhere (toke.c:8313-8322), so init's `addStatementWords` gives them each class of a word no
  class names, after anything but a statement start (`$y = AUTOLOAD();`, `$y = END x 3`).
- The feature-gated keywords (`ADJUST`, `__CLASS__`, `__SUB__`, `all`, `any`, `break`, `catch`, `class`, `default`,
  `defer`, `evalbytes`, `fc`, `field`, `finally`, `given`, `method`, `state`, `try`, `when`) read as words as well as
  keywords: keywords.c at 94e50866 returns each one's KEY_ only under its `FEATURE_*_IS_ENABLED`, and toke.c reads it
  as yyl_just_a_word otherwise. Recognition cannot see a feature, so init's `addStatementWords` gives each, unqualified,
  every class of a word no class names, and a word's after `sort` or `do`, beside its keyword classes (`open(try, "/dev/null");`, `foo(catch, 1);`,
  `my $x = method;`), and resolve keeps one by feature ("Resolve" below). `CORE::try` stays the keyword. `isa` is
  chart/lex's, which reads `use` statements, and `say` stays a keyword (`tdt/overrides.txt`). That accepts what
  perl refuses: `say 1;` and `say "x";` without the say feature are a syntax error to perl -c, and the chart and
  recursive descent both accept them (`TestResolveSayWithoutFeatureLimit`).
- A quote-like's name (`m`, `q`, `qq`, `qr`, `qw`, `qx`, `s`, `tr`, `y`) is a Word only where internal/lexer declines
  the quote: a name it forces (after `->`, `&`, `sub`), before `=>` or a subscript's `}`, and once a lexical sub of
  that name is declared, which toke.c reads before the quote-like (it checks the pad first). So `addStatementWords`
  gives each the classes a feature keyword gets (`quoteOpWords`): `my sub s { 1 } s(1);` and
  `my sub y { 1 } my @a = (y, 1);` are calls (perl.git `op/lexsub.t`, `op/lvref.t`), and a method named `m` reads as
  any other; the `{` after such a name and a `*` gets its own block class too, since otherWord does not cover
  a word with a text (`my sub q { 1 } q *{"x"};`). After a package sub of that name toke.c reads the quote-like, and so does internal/lexer, so
  `sub y { 1 } my @a = (y, 1);` is refused at lex, as by perl. shortcut: before a subscript's `}` the name has no
  word's reading, since internal/lexer emits a Word there even across a newline, where toke.c reads `$h{q` and a
  newline as a quote. A lexical sub of that name in scope is still a call there: internal/lexer marks it `LexSub`
  and chart/lex reads it as `grammar.PlainWord`.
- A lexical sub overrides every keyword where toke.c expects no operator (yyl_keylookup checks the pad first):
  internal/lexer marks that word `LexSub`, and chart/lex gives a marked keyword the text `grammar.PlainWord`, a word
  no class names. So `our sub if() { 42 } my $x = if if if;` parses as `$x = if() if if()` (perl.git
  `op/lexsub.t`), and `my sub if { 1 } if (1) { 2 }` is refused, as by perl.
- A glob's name may be digits (`local *1 = sub { 1 };`, perl.git `op/method.t`): yyl_star's scan_ident reads them
  and forces BAREWORD, where internal/lexer emits a Number, so a Number after a glob's `*` gets BAREWORD too: only
  decimal digits with no leading 0 (`*1_0`, `*1e3` and `*01` are refused, as by perl), which chart/lex marks with the
  Prefix `grammar.GlobDigits` after any `*`; that Number keeps its THING reading.
- A glob's caret name (`*^R`, `*{^R}`, `* ^`) is one Word from internal/lexer, as scan_ident reads it. After a word
  that is not a keyword, internal/lexer reads it only where toke.c expects a term after that word: the word is a print's
  filehandle, or it names a sub that a `sub NAME` read earlier in the file declared, or a `my` or `state` sub in scope,
  without an empty prototype. Empty means after perl strips the spaces, whether the prototype follows the name or is
  `:prototype(...)` in the attribute list. "Names" is in gv_fetchpvn's sense. A qualified name's package is absolute (`'` is `::`, and a leading `::` or `main::` means
  main). A bare name is in the package that the last `package NAME` in an enclosing scope put in force (`class NAME` only
  under the class feature, which a `use feature` list naming `class` turns on and a `no feature` list naming it turns
  off), or in main for the names gv.c's `S_gv_is_in_main` forces there. Otherwise the star
  multiplies, as in toke.c.
  shortcut: a sub declared any other way (an import, `use subs`, a glob assignment or an eval at BEGIN time) is
  undeclared there, so `use POSIX qw(floor); floor *^R;` is refused where perl accepts it. shortcut: a prototype
  spanning lines gets no Prototype token, so `sub A(` newline `) {1} A *^R;` is accepted where perl refuses it. shortcut:
  the class feature is read for the whole file, not to the end of its block, so `{ use feature 'class'; } sub A; class
  Foo; A *^R;` is refused where perl accepts it. shortcut: `use feature ':all'` and a bare `no feature` leave the class
  feature as it was. shortcut: the first prototype is read, where perl takes a later `:prototype(...)` over the parens,
  so `sub A($) :prototype() {1} A *^R;` is accepted and `sub A() :prototype($) {1} A *^R;` refused, each against perl;
  nor is any other attribute read, so `sub A :const {1} A *^R;` is accepted where perl refuses it.
  shortcut: the empty-prototype flag (constSubs) is the file's, by bare name, read by both `wordTakesTerm` and
  `declaredNiladic`, so a sub of either kind takes another's whatever its scope: `sub A() {1} { my sub A {} A *^R; }`
  and `{ my sub A() {1} } sub A {} A *^R;` are refused where perl accepts them. Pinned in internal/lexer's
  `TestGlobCaretNameAfterWord` and `TestGlobCaretNameScope`.
- A typed my's class name (`my Foo $f;`, perl.git `op/multideref.t`) gets no token: toke.c consumes it (KEY_my's
  `PL_in_my_stash`). chart/lex drops it where its stash exists: one the pinned perl starts with (`main`,
  `UNIVERSAL`, `IO::Handle`, ...), `__PACKAGE__`, or one the file made before it with `package`, `class` (its feature
  on), `use`, `no`, `require`, or a qualified name where perl makes a symbol: a variable (`$Foo::x`, `$Foo'x`), a
  word after a sigil (`&Foo::bar`, a glob's `*Foo::x`: one in term position, `grammar.Neighbour.Glob`, which holds
  after a repetition `x`, `grammar.Neighbour.Repeat`), a word alone in the braces after any sigil or cast
  (`@{Foo::x}`, `&{Foo::bar}`, `*{ Foo::x }`, `${Foo::x}`), a word called with `(`, a word before `->` that no method
  name follows (`Foo::bar->[0]`, `Foo::bar->@*`, `Foo::bar->()`), or a sub's name. Neighbours are significant tokens,
  so whitespace, comments and POD between them do not count. A bareword, class or method name (`Foo::bar;`,
  `Foo::Bar->x`, `Foo::bar->$m`, `Foo::`, `$x->Foo::bar()`), a block holding a string (`*{::Foo::x}`) and a word
  after a multiply's `*` make no stash. A name is read as perl reads it: `'` is `::`, one leading `::` and then any
  number of `main::` name nothing more, and a trailing `::` is a stash inside the one before it (`package Foo::`
  makes `Foo::`; `main::::Foo` is `Foo` inside the stash named ""); the class word drops one trailing `::` first
  (`my Foo:: $f`, `my main:: $f`). A v-string after `use`, `no` or `require` (`use v5`) is a version and makes no
  stash, and `CORE::package`, `CORE::require` or `CORE::my` is the bare keyword. Any other is kept, which the grammar
  refuses, as perl's "No such class" does.
  shortcut: a stash made any other way (a string eval, an interpolated `"$Foo::x"` or `"@Foo::x"`, an `s///e`
  replacement, a print's filehandle `print Foo::x "a"`, a module that makes another package) is not seen, so that
  typed my is refused.
- `CORE::kw`, kw a keyword, is kw (yyl_key_core, toke.c:9230-9257): by perigrin's ruling ("Strip CORE:: in chart/lex")
  chart/lex gives such a word kw's text, so kw's classes and every neighbour check on kw apply, and the Prefix
  `CoreQualified` (`C`), a value of an existing key part as `PackageName` is. toke.c reaches yyl_key_core before its
  fat-comma check, so `CORE::eq =>` stays CHEQOP and is refused as by perl: the fat-comma BAREWORD classes leave
  `CoreQualified` out, and `cutBeforeFatComma` keeps a copy of each class it cuts for it. The prefix test runs only on a
  word opening with `C`; INTERN's reference reads it with a regular expression (`refCore`). `CORE::GLOBAL::foo` is a word.
- Before `(` it is a call: toke.c emits a zero-width `&` and the
  name (toke.c:8195-8211), which the word stands for as PRIVATEREF, by a fit of perly.y:1842 (`amper:
  PRIVATEREF`), so `foo(1)` and `f()->{foo}` are accepted.
- A word ending in `::` is a package name, never a call (safebw, toke.c:8098-8111), so `a::()`, `Foo:: 1` and
  `Foo:: $x` are refused (the last was a METHCALL0 before; those classes now leave a package name out too). chart/lex gives such a word the Prefix `PackageName` (`:`), read from its last two bytes: a value of
  an existing key part, as a Number's version shape is, and an extension of spec §7 that perigrin accepted
  (2026-11-05, "Accept").
  INTERN's reference reads it with a regular expression (`refPackageName`).
- After `->`, `&`, a glob's `*`, `sort`, `require`, the loop exits and the words that name something (`sub`,
  `package`, `use`, `no`, `format`) toke.c forces the word to a name (`forcedWord`), so it carries no
  scope-decided reading, and before `(` after `require` or a loop exit it stays BAREWORD, which perl refuses. After
  `do` toke.c forces the word only before `(` (yyl_do), so `do foo(1);` is refused and `do foo;` and `do foo 1;` stay
  scope's (`callForced`). Neither forces a keyword, so `next x(1);`, `require x(1);` and `do x(1);` are calls
  (`xForced`), and yyl_do leaves `CORE` too (`sub CORE {1} do CORE(1);`), where `next CORE(1);` stays refused.
- NOAMP stands for the zero-width NOAMP and the word as `subname` (perly.y:1646's fit). A sub's name is PRIVATEREF
  as well as BAREWORD (a lexical sub's, force_ident_maybe_lex), and `my sub`, `our sub` and `state sub` are a
  fit of perly.y:638 and 768 with the declarator's KW_MY before KW_SUB_named or KW_SUB_named_sig, which toke.c reads
  silently (yyl_my).
- FUNC0SUB completes a term (`TERM`), so `x` after it is the repetition operator; NOAMP, UNIOPSUB and LSTOPSUB
  leave PL_expect at XTERM and do not.

Limits, each with a `shortcut:` comment, pinned in `TestPortScopeDecidedKnownLimits` where a test can: a declared sub
named `x` carries the scope-decided readings only after a statement-start token (`addStatementX`), so
`sub x {1} $y = x 1, 2;` is refused where perl accepts it; a word two after `use` or `no` carries no scope-decided reading (afterUse, the version family's).
`my sub Foo::bar {1}`, its `our` and `state` forms, `CORE::foo(1);` and `$y = CORE::;` are accepted, where toke.c croaks while it
scans the word; by perigrin's ruling ("Pin as known limits") the root is the lexer's (v0.1 `01a1aa1e`).
`CORE::qw`, `CORE::q`, `CORE::qq`, `CORE::m`, `CORE::qr`, `CORE::qx`, `CORE::s`, `CORE::tr` and `CORE::y` with their
delimiters (`@y = CORE::qw(a b);`, `$y = CORE::q{x};`, `$y = CORE::tr/a/b/;`) are refused where perl accepts them:
internal/lexer emits a `CORE::` quote-like as a word and loose tokens (v0.1 `01a1ae56`), so stripping `CORE::` leaves
the operator's name with no delimiters.
Recognition accepts `print FH x 3;`, `new Foo x 3;`, `foo bar x 3;` and `foo { a => 1 } x 3;` ("Indirect objects"),
and `x 1;` as `foo 1;`: perl refuses each, and accepts each once a sub of that name is declared (`sub x; x 1;`), and
`forest.Parse` refuses each through resolve. `terminals-per-token` and `items-per-token` rise by design.
Recognition accepts the forms perl refuses only because a feature is on through a feature-gated word's word
reading (`use feature "try"; foo(try, 1);`, `use feature "class"; no warnings; my $x = method;`, and the families'
former refusals under `testdata/port/feature-gated/`, such as `try { 1 }` with no catch), and `forest.Parse` refuses
each through resolve (`TestResolveFeatures`, `forest.TestForestFromChart`); `catch($_);` is refused
where perl accepts it with the try feature off, because the PERLY_DOLLAR class that guards a `catch (` variable cannot
see the feature (a `shortcut:` in `grammar/perly.go`).

#### Resolve: `forest/resolve.go`

`forest.Parse(tab, src, scope)` runs resolve after `Build` (spec §3 rule 12, §9.4, the scope-decided half). A word
whose token admits NOAMP is scope's; every other word keeps the readings its key gave it (`$x->foo`, `$h{foo}`,
`foo => 1`; `TestResolveKeepsKeyDecidedWords`). For each, resolve looks up what the word names at its byte and keeps
the readings toke.c's yyl_just_a_word and intuit_method give it there, then drops from the token after it the
readings PL_expect rules out: where toke.c leaves XTERM, a token that can begin a term (`tab.First` of `term`) keeps
only those readings. An alternative left without a derivation is unlinked; a file whose root keeps none is refused
with reason `scope`, at the first dropped reading reached from the root.

- **Declared subs** are read from the file's own forest: each `bare_statement_sub_traditional` or
  `bare_statement_sub_signature` node naming a sub, in scope from its node's end, where perl compiles it
  (`sub foo { foo 1; }` is refused, `sub foo; sub foo { foo 1; }` accepted). Its prototype is the last PROTOTYPE
  token before its body, the `:prototype` attribute's included. A package sub is keyed by its qualified name, in the
  package of the `package` statement or block around it (`TestResolvePackageScopedSubs`), except that the
  always-main names (`ENV`, `INC`, `ARGV`, `ARGVOUT`, `SIG`, `STDIN`, `STDOUT`, `STDERR`, `_`) and a name not opening
  as an identifier are keyed in main from every package, as gv.c's `S_gv_is_in_main` puts them
  (`TestResolveAlwaysMainNames`); a `my` or `state` sub lasts to its block's `}`. An `our` sub is keyed in its own
  package, an always-main name included (perl's `&Foo::ENV`), and its alias lasts to its block's `}`, across a
  `package` statement, as a `my` sub does (`{ package Foo; our sub ENV {1} } ENV 1;` is refused,
  `package Foo; our sub X ($) {1} package Bar; X 1, 2;` accepted; `TestResolveOurSubAlwaysMain`).
- **Imported subs** are the caller's `forest.Scope`, in the chart's own types (`forest.Import`): each a name, its
  prototype, the byte it applies from and the package it is imported into, as the loader's `load.Decl` carries them;
  the forest loads no module, and an empty `Scope` imports nothing (`TestResolveEmptyScope`). Resolve applies each
  import from its position (M1a §5.5, perigrin: "Lift file-wide: positional (Recommended)", which lifts the
  2026-11-10 "File-wide for now" and the umbrella's §7 non-goal that kept it), the end of the statement or `BEGIN`
  block bringing it in: on perl 5.42.0 `foo 1; use M qw(foo);` and `use M qw(foo), foo 1;` are refused and
  `use M qw(foo); foo 1;` accepted (`TestResolveImportsArePositional`, `TestResolveImportStartsAfterStatementEnd`).
  It applies only in the package it is imported into, which a bare word reads where that package is in force and a
  qualified one from anywhere: `package P; use M qw(foo); package Q; foo 1;` is refused and
  `package P; use M qw(foo); package Q; package P; foo 1;` and `... package Q; P::foo 1;` accepted
  (`TestResolveImportPackageInForce`, `TestResolveImportPackageReentered`); a qualified call before the `use` is no
  import's (`TestResolveQualifiedCallBeforeUse`). A glob import outlasts the block around its `use`, as perl keeps
  it (`{ use M qw(foo); } foo 1;` is accepted; `TestResolveImportSurvivesClosingBrace`). A `use builtin` import is
  lexical, in scope whatever package follows; shortcut: it does not end at its block's `}`, since where an import
  ends is not decided (K12), so `{ use builtin qw(trim); } trim 1;` is accepted where perl 5.42.0 refuses it
  (`TestResolveLexicalImportEndLimit`); upgrade when the scope carries where a lexical import stops applying. Where the
  file declares a sub of an imported name, whichever came last applies, as perl takes it: `sub nil {} use M qw(nil);
  my @x = (nil 1);` is refused and `use M qw(nil); sub nil {} my @x = (nil 1);` accepted. For its RD-scope figure
  alone (`chart-rdscope`) the ratchet converts RD's `parse.Imports` into these types file-wide, at position 0 and
  keyed by name as RD keys it (package `""`), so under RD's scope a call before its `use` still reads as imported and
  the file's own sub, always the later, is read before an import of its name. An import whose prototype
  is not known (an XS sub) keeps every reading.
- **By what the word names.** Undeclared: before a word that is no keyword and no declared sub it is a method and
  that word its class (METHCALL0 or METHCALL), XTERM after the class; before a `{` a method whose block is its
  indirect object, XTERM after the block; after a list operator taking a filehandle a filehandle, XTERM after it;
  else BAREWORD. Declared: by its prototype as yyl_just_a_word's switch reads it, an empty one BAREWORD or
  FUNC0SUB, a one-argument one UNIOPSUB, `&` before a `{` LSTOPSUB, any other or none NOAMP, each but the first
  with XTERM after it.

- **Imports parse reports beyond `use`**: a `BEGIN` block's glob assignment (not a `local` declaration's own, which
  perl restores when the block ends: `BEGIN { local *X = sub {1} } X 1;` is refused, while a glob assigned in the value
  of `local $x = ...` is kept: `BEGIN { local $x = *ENVX = sub ($) {1} } ENVX 1, 2;` is accepted), the subs of a file
  a `BEGIN` requires (which parse marks `Local`; the file's own declarations are still read by position; an
  always-main name is main's, so `package Foo; BEGIN { require "./h.pl" } STDOUT 1;` is accepted with `sub STDOUT {1}`
  in h.pl; `TestResolveAlwaysMainRequiredAndLocal`), and an import into another
  package, keyed by its qualified name. A bare glob assignment of an always-main name is keyed in main, as perl puts
  it there (`package Foo; BEGIN { *STDOUT = sub {1} } package main; STDOUT 1;` is accepted), and an always-main name
  Exporter imports into Foo stays Foo's, which a bare call there does not read (`package Foo; use E; ENV 1;` is
  refused, as perl refuses it; `TestResolveAlwaysMainGlobImport`, `TestResolveAlwaysMainExporterImport`). A declared sub before a
  word naming a package the file declares earlier is a method, as `intuit_method`'s `gv_stashpvn` finds it (`sub new {} package Foo; package main; new Foo x 3;` is refused).
  A glob parse keys in main is read from every package, an ordinary name's too (G2, input 01a1f051), so
  `BEGIN { *X = sub {1} } package Foo; X 1;` and `BEGIN { local $x = *Y = sub ($) {1} } package Foo; Y 1, 2;` are
  accepted where perl refuses them (`TestResolveAlwaysMainGlobImport`).
  shortcut: only `local *X = V` is read as localized, so a glob localized by its own statement and assigned after it
  is still recorded, and the chart accepts `BEGIN { local *X; *X = sub {1} } X 1;` where perl refuses it
  (`TestResolveKnownLimits`).
- **Features** in force at a byte are chart/lex's (`Stream.FeaturesAt`), read as it reads `isa`'s: a `use feature`,
  `no feature`, `use experimental` or `no experimental` statement turns its features on or off, a bundle's too (`:5.10`,
  `:all`), a bare `no feature` turns them all off, and `use VERSION` replaces them with its version's bundle (state
  from 5.9.5, switch from 5.9.5 to 5.34, current_sub, fc and evalbytes from 5.15, signatures from 5.35, try from 5.39);
  each holds to the end of its block (`TestResolveFeaturesLexicalScope`). As internal/parse reads them
  (`featuresMayBeOn`), a `use` of a module that is no quiet pragma, a feature list not all quoted names, or a `BEGIN`
  block (a `BEGIN` before `{`, not after `->`) may turn any feature on, so each feature known off is unknown after one
  (`use if 1, feature => 'try'`, `use Mojo::Base -signatures`). That maybe-on accepts what perl refuses where the
  block or module turns nothing on: `BEGIN { 1 } try { 1 } catch ($e) { 2 }`, `use POSIX (); try { 1 } catch ($e) { 2 }`
  and `use Data::Dumper; class Foo { field $x; }` are accepted, by recursive descent too (`TestResolveKnownLimits`). Where its feature is unknown a feature-gated keyword
  keeps what either state gives it: its keyword readings, and a plain word's as any word's are decided, at its own
  token only (`use Carp; try 1;` is refused, `use Carp; sub try {} try 1;` accepted); and `sub` keeps both its
  readings (`TestResolveFeaturesMayBeOn`). perl.git's Test-Simple `t/regression/10-set_and_dne.t` is refused where perl
  accepts it: its `field first => 42;` calls a sub Test2::Bundle::Extended exports through an import list
  parse.Imports cannot read, so `field`'s word reading is an undeclared word's (`TestResolveFeaturesOpaqueImportLimit`). A feature-gated keyword ("Scope-decided
  words") keeps its keyword readings only with its feature on, and a plain word's (BAREWORD, NOAMP, FUNC0SUB,
  UNIOPSUB, LSTOPSUB, METHCALL0, METHCALL and PRIVATEREF) only with it off, where it is then decided as any word is
  (`try 1;` and `state 1;` are refused, `use feature "try"; foo(try, 1);` too, and without their feature
  `state $x :Foo(1) = 2;`, `$y = 1 when $x;`, `given ($x) { 1 }`, `given ($x) { default { 1 } }` and
  `try { 1 } catch ($e) { 2 }`, as perl refuses them). Where toke.c forces a name (after
  `->`, `sub`, `&` or `*`) it looks no keyword up, so both stand there (`$x->catch(1)`, `sub try {}`). `sub` keeps its
  signature readings only with the signatures feature on, its prototype's only with it off (`TestResolveFeatures`).
- **Classes**: a `class` statement or block, with the class feature on, declares its package as a `package` one does,
  and marks it a class. `field`, `method` and `ADJUST` with the class feature on keep no reading outside a class, as
  `croak_kw_unless_class` refuses them, where a byte is in a class if its package is one a class statement declared
  before it (`class Foo {} package Foo; method m {}` is accepted, as by perl; `TestResolveClassScopeEnds`).
- **An attribute's argument** follows its name directly: toke.c reads one only where `(` follows the name with no gap,
  which the token table cannot see, so resolve drops the ATTRLIST reading of the token after such a `(`, and the
  PROTOTYPE reading of a Prototype token the lexer scans whole, where a gap parts it from the name (`sub f :Foo (bar) {}`,
  `my $x :shared ($y);` and `sub f :prototype ($) {}` are refused, as by perl; `sub f :prototype($) {}` is accepted).
- **After a term `&` is the bitwise and.** internal/lexer emits an `&` after a word as a sub's sigil (v0.1
  `01a1aec4-5d6a`); after a word no class names, on `x`'s neighbours, the token table gives that `&` BITANDOP beside
  PERLY_AMPERSAND (yyl_ampersand, PL_expect XOPERATOR), so `my $x = FOO & BAR;` stands where `FOO` is no call and
  `foo &bar;` keeps the sigil where it is one. T1/fcntl_accmode.t's three `&` sites now align, so they left
  `testdata/tdt/lexer-rooted.txt`. shortcut: a keyword that completes a term keeps the sigil alone (`time & 1`), as
  before. The word after a `*` that XTERM makes a glob's sigil is the glob's name, no word of scope's
  (`sub is {} is *_{ARRAY}, undef;`).

Limits, each pinned in `TestResolveKnownLimits`, each beside perl's verdict:
shortcut: a qualified name neither the file nor its imports declare keeps every reading (`Foo::bar 1;` and
`package A; sub foo {} package main; A::bar 1;` are accepted), since a module's subs are seen only through what it
imports, and an `our sub` of an always-main name keyed in its package leaves `main::ENV` such a name
(`package Foo; { our sub ENV () {1} } package main; main::ENV 1;` is accepted); shortcut: a declared sub before a word that is no keyword and no declared sub keeps its method readings where
the file declares no such package, since a package or filehandle created elsewhere (a module it loads, naming
`Foo::bar`) cannot be seen (`sub new {} Foo::bar(); new Foo x 3;` is accepted); shortcut: after a filehandle a declared
`x` keeps its operator reading, since the token table gives `x` after a word no call reading (`addStatementX`), so
`sub x {} print FH x 3;` is accepted with perl's verdict and not its grouping; shortcut: a sub `use subs` predeclares
is undeclared, since neither RD's `parse.Imports` nor the loader reports one, where perl 5.42.0 applies it from its
statement's end in its package as it does an import (`use subs qw(foo); foo 1;` is refused); upgrade when the
loader reads `use subs`. Resolve applies a `use builtin` inside a block from its position where the scope reports
it; shortcut: RD's scope reports only a file-scope one, so under it a name a block's `use builtin` imports is
undeclared, or read with a file-scope module import's prototype if there is one
(`{ use builtin 'indexed'; my @a; for my ($i, $v) (indexed @a) {} }` is refused, and
`use M qw(true); { use builtin qw(true); my @x = (true 1, 2); }` is accepted, M's `true` having no prototype);
upgrade when the ratchet retires its RD-scope figure. shortcut: under RD's scope, whose imports are all at position
0, a sub the file declares is always the later, so an import of its name, by `use builtin` or by a module, does not
shadow it, where perl takes whichever came last
(`sub true {1} use builtin qw(true); my @x = (true 1, 2);`, its form with the `use` in a block and
`sub nil {} use M qw(nil); my @x = (nil 1);` are accepted), and neither does a `BEGIN` glob alias of its name after it
(`sub ENV () {1} BEGIN { *ENV = \&CORE::length } ENV 1, 2;` is refused, where perl and recursive descent accept it),
which resolve decides by position wherever the scope gives one; upgrade with the ratchet's swap to the loader's scope;
`print x x 3;` is accepted (above, "Indirect objects"); after a call toke.c's XTERM reads `<` as a `<>`, `**` as two
glob sigils and `?` and `/` as a pattern, which the token table gives no reading after a word, so `sub foo {} foo < 3;`,
`sub foo {} my $x = foo ** 2;`, `sub foo ($) {} foo ? 1 : 2;`, `sub foo {} foo/a/b/e;` and
`my sub s { 1 } s/a/b/e;` are accepted; `*` before a Number wherever toke.c
expects a term is refused after a word (`new Foo * 2;`, `sub foo {} foo * 2;`, `print STDOUT * 2;`),
where perl reads `*2` as a glob, since the token table reads a `*` after a word as a
multiplication and so gives the Number after it no glob name's reading (it gives one only to the `{` of `*{`), and
resolve, which makes the word a call or a filehandle, is left no reading. shortcut: `__CLASS__` outside a method or a field's initializer is
accepted (`use feature 'class'; no warnings; my $x = __CLASS__;`), where perl refuses it, since resolve reads a class's
scope and not a method's. The `indirect` feature is not read, so a word before a variable stays a method where it is
off: `use v5.36; no feature "state"; state $x = 1;` is accepted, where perl refuses it. `use feature 'class'; class Foo
v1.2.3;` is refused where perl accepts it (the lexer's v-string, "Classes, methods and fields"). A `{` the lexer opens as
a block after a word and a bareword (an indirect object or a filehandle), empty or not unless its first item is followed
by `,` or `=>`, is refused where perl reads an anonymous hash (01a1e9a2): `method foo {}` with the class feature off,
`new Foo {};`, `meth foo {};` and `new Foo { %h };` (perl's `Foo->new({...})`), and `print STDOUT {};`. internal/lexer
marks that `{` a block, so the forest holds no method-call or print-list reading of it and resolve finds the word
undeclared. The same `{` after a declared sub whose prototype leaves a term expected (none, or `$`, `;$`, `_`, `+`,
`*`, `@`, `%`, `$$` and the like), where toke.c's XTERM reads an anonymous hash, is refused too: `sub x {} x {1};`,
`sub foo; foo {};`, `sub foo; my $x = foo {1};`, `sub foo {} foo {1};`, `sub foo; foo {1}, 2;`, `sub foo; foo { %h };`,
`sub foo ($); foo {1};`, `sub foo (;$); foo {1};` and `sub foo (@); foo {}, 1;`, which perl and recursive descent
accept (shortcut in `called`, pinned in `TestResolveKnownLimits`); `sub foo; foo { a => 1 };` and a `&` prototype's
block are accepted.
The corpus guard: resolve refuses no file the pinned perl, recursive descent following its `use` statements and
recognition all accept, over the in-tree labels (the Guacamole cases, `std5k.pl`, `edit5k.pl`) and T1, each with the
scope parse gives it (`TestResolveKeepsCorpusAccepted`, 1,654 files at 1f700a15f); and resolve refuses no Guacamole case (each under
`use feature ':5.36'`) or `std5k.pl` that perl and recognition accept (`TestResolveFeaturesKeepCorpusAccepted`). Over the ratchet's labelled population (in-tree, T1 and perl.git `t/`), 2,231 files the pinned
perl and recognition accept, `forest.Parse` refuses three, each of which recursive descent refuses too:
`T1/hash_util_fieldhash_identity.t`, `T1/interpreter_chained_method_invocant_lifetime.t` and perl.git
`op/hash-clear-placeholders.t` (measured on 2026-11-19 with resolve as at 1f700a15f, through the ratchet's `corpus`,
`perlGit` and `realInputs`). `TestResolvedForestDigestGolden` holds the forests `forest.Parse` leaves of the forest's
sample, constrained by precedence and resolved, to
`forest/testdata/resolved-forest-digest.golden` (only `-forest.update-resolved-digest` rewrites it).

### Library operators

perigrin's ruling A (2026-11-10, "do what perl does"): an infix operator a
library declares reads as the `PLUGIN_*` terminal toke.c's
`tokentype_for_plugop` gives its level (toke.c:9264-9288, perl.h's
`INFIX_PREC_*`). A word where `x` is the operator, unless it is a keyword or
a class names it and it is no identifier (`x=`, which internal/lexer lexes as
a word; `CORE`, which a class names, stays: `yyl_keylookup` asks the plugin
about it), and an operator no class names anywhere, also admit the eleven `PLUGIN_*` terminals
(perly.go's `init`; toke.c checks a plugin in `yyl_keylookup` and `yyl_try`).
`forest.Scope.LibraryOperators` are the chart's own type (`forest.LibraryOperator`): a library's infix words are
imports for this purpose (M1a §5.4), each the byte it applies from and its level (`grammar.LibraryLevel`), its
`:infix(CLASS)` and where the order that placed it puts it against the anchors. The loader takes the level from
`tpm.LibraryLevels`, the chart's level order (`load.Operator.Level`); for its RD-scope figure the ratchet converts
RD's `parse.LibraryOperators`, each from the end of the statement that brings it in and placed by RD's binding
powers. Before recognition `forest.Parse` narrows the lattice
(`forest.Narrow`), so a token keeps its `PLUGIN_*` reading only where a library operator of its spelling is in
scope, from the end of the statement bringing it in (BEGIN imports it at the
`;`, so `use My::Ops 1 plus 2;` is refused), and only the terminal
`grammar.LibraryTerminal` gives it: its `:infix(CLASS)` where that is one of
perl's eleven, otherwise the first level whose anchor (`or`, `and`, `=`, `||`,
`&&`, `==`, `+`, `*`, `**`) the order places at or above it, by
`tokentype_for_plugop`'s `<=`, and `HIGH` above them all
(`TestPlugopLevelBoundaries`, on the chart's level order); a reading it drops never reaches the
recognizer (`TestNarrowBeforeRecognition`). A kept operator's narrowed set
is one the committed tables lack, so it takes an id from
`recognize.NarrowedBase` (`recognize.SetID`), kept beside the tables value,
never reassigned and never written into `TerminalSets`
(`TestNarrowKeptLibraryOperator`, `TestNarrowedSetIdsStableAcrossFiles`,
`TestNarrowLeavesCommittedTerminalSetsUnmutated`). A file the narrowed chart
refuses is refused for scope at the narrowed no-precedence chart's byte where the un-narrowed
rerun accepts it, a byte that may differ from where V1's pruning located it
(`foo plus 2 plus 3;`: 11, V1 4). The judged recognizer then reads the terminal as `perly.y` does,
and the referee covers its resolutions ("The precedence constraint").
`TestLibraryOperatorsAsPerl` holds an operator of each bucket in
`testdata/libops/declarations/My/Ops.tpm` to perl's grouping against the core
operators either side, and refuses one before its `use` or with none.

**The parity limit.** An operator recursive descent places strictly between
two of perl's levels (`:tighter(+) :looser(*)`), or at a level no plugin
bucket names (`:equiv(&)`, `:equiv(..)`), groups here at the bucket above it,
where recursive descent groups it between: `use My::Ops; 1 ⊕ 2 * 3;` is
`((1 ⊕ 2) * 3)` at `PLUGIN_MUL_OP`, and `(1 ⊕ (2 * 3))` in recursive descent.
Two of perl's own buckets place differently from recursive descent too: `LOW`
(`:infix(LOW)`), where `$a lowop $b or $c` is `(($a lowop $b) or $c)` here and
in perl and `($a lowop ($b or $c))` in recursive descent; and `==`'s level
(`EQUALITY`, `ORDERING`, `:equiv(==)`), read as `PLUGIN_REL_OP`, where
`$a < $b same $c` is `($a < ($b same $c))` here and in perl and
`(($a < $b) same $c)` in recursive descent, and `$a same $b < $c`,
`1 same 2 same 3` and `1 high 2 high 3`, which recursive descent accepts, are
refused here and by perl (`%nonassoc`). All pinned in
`TestLibraryOperatorsAsPerl`. shortcut: a class XS::Parse::Infix
names and perl.h does not (`EQUALITY`, `RELATION`, `ISA`, `MATCHRE`, ...) is
placed by its level the same way, which puts `RELATION`, `ISA` and
`MATCHRE` above `REL` (pinned in `TestPlugopLevelBoundaries`).

`TestLibraryOperatorsLimits` pins three shortcuts, each accepting what perl -c
refuses under an XS module registering My::Ops's operators.
shortcut: an operator starts where its statement ends and does not end, where
perl's `%^H` is lexical: `{ use My::Ops; } 1 plus 2;`,
`sub f { use My::Ops; } 1 plus 2;`, `if (1) { use My::Ops; } 1 plus 2;` and
`use My::Ops; { no My::Ops; 1 plus 2; }` are accepted, since where a library
operator or an import ends is not decided (K12; M1a §5.5 decides only where it
starts); upgrade when the scope carries where each operator stops applying.
shortcut: a word reads as a library operator only
where an operator is expected, where toke.c's `yyl_keylookup` asks the plugin
about every word: `use My::Ops; my $x = plus;`, `foo(plus);` and `print plus;`
are accepted (whether XS::Parse::Infix checks `PL_expect` is not known).
shortcut: a library operator spelled as a keyword reads as the keyword, where
toke.c asks the plugin first: with a plugin operator `print`,
`use My::Ops; print 1 plus 2;` is accepted.
And one limit refuses what perl accepts: a library operator spelled with core
operators' characters (`===`, `=:=`, `<~>`; CPAN's Syntax::Operator::Equ
declares `===`) is refused, since internal/lexer lexes `1 === 2` as `==` then
`=` and `parse.LibraryOperators` drops such a declaration, where toke.c's
`yyl_try` offers the whole run of such characters to the plugin before any
core operator.

Recognition reads every word after a term as a possible library operator,
so the forms perl refuses as a word where an operator is expected are refused
by resolve, not by recognition: `$x isa Foo;` with the feature off is
refused for scope at `isa`, and `@x foo;` by the grammar at the `;` after
`foo` (byte 6), not at `foo`. The new readings are tdt-unseen pairs, listed
in `testdata/tdt/unseen-reviewed.txt` under one reason: no corpus file loads
an infix plugin.

### Builtin classes against `parse.CoreShapes()`

The builtin classes are generated from `CORE.tpm`'s subs ("The generated tables: `make chart-tables`"), so this
comparison is a differential against RD, kept in a test until RD retires in M6.
`TestCoreShapeDifferences` (`grammar/coreshapes_test.go`) compares the words the committed grammar classes as `FUNC0`,
`FUNC0OP`, `UNIOP`, `FUNC1`, `LSTOP` and `BLKLSTOP` with the shapes `parse.CoreShapes()` gives them (spec §5.3,
§3 rule 9), under a stated correspondence: niladic is `FUNC0` or `FUNC0OP`, unary is `UNIOP` or `FUNC1` (toke.c
decides by the next token, so either or both), list is `LSTOP`. Every word with a shape and no such class, a class
and no shape, or a class its shape does not correspond to is a difference, and
`grammar/testdata/core-shape-differences.txt` lists each with both sides and a reason decided by toke.c and
`perl -c`. The test holds the computed differences equal to that list, so one appears or goes only by a reviewed
edit. Neither side is changed to shorten the list: `internal/parse` is read-only and a class change is its
family's.

The correspondence is a hypothesis, amended once: `FUNC0OP` is niladic (`FUN0OP`, toke.c:263, differs from
`FUN0` only in the token and the op it returns). `BLKLSTOP` is not folded into `LSTOP`; `all` and `any` are listed.

### Precedence levels against chapter 4 and `parse.LevelsAccountedFor()`

The grammar's 32 precedence levels, loosest first, are generated from `CORE.tpm`'s operators
(`grammar.DeriveCORE`), with the tokens `CORE.tpm` does not declare anchored by name in `grammar/perly.go`
("The generated tables: `make chart-tables`"), and held in the committed derivation. Every rule whose alternative
carries a `%prec` carries it in `perly.go` too, as `lhs: rhs %prec TOKEN # perly.y:N` (`TestPrecedenceCitations` holds
them to perly.y's 39 uses, and each `%prec` token to a level).

**Recognition judges both** (the V2 decision, superseding spec §8):
`recognize.New` refuses `$a <=> $b <=> $c;`, `1 .. 2 .. 3;` and
`print $fh [];` in the chart, where the no-precedence constructor,
`recognize.NewNoPrecedence`, accepts all three
(`TestDefaultRecognizerJudgesPrecedence`); `forest.Parse` refuses them as perl
does (`TestWaypoint2Refusals`); and the forest's constraint refuses each on the
no-precedence forest, as V1 did
(`TestForestEqualityV1SideRecognizesPrecedenceRefusals`).
The generated tables (`make chart-tables`) carry no precedence.
`grammar.Committed` carries it on the grammar, read from the committed
derivation, as `Grammar.Levels` (the levels), each `Rule.Prec` (rule *r* of the grammar is rule *r* of its
tables, since perly.y's port has no sequence rule) and `Grammar.Refused` (the
four comparison chains the ledger marks refused-by-precedence, which the tables
leave out). `prectab.NewPrecedence` reads them with the tables ("The precedence
tables: `prectab`"), and so does the generator's unused-precedence refusal.
`POSTJOIN`, perly.y:177's level-mate of `++`, has no level, since its one
rule (1512) is excluded interpolation-only and the refusal would refuse it.
The generated level of `!` also holds `PERLY_MINUS` and `PERLY_PLUS`, which perly.y leaves without a level and places
by `%prec UMINUS` in that level (`grammar/testdata/sync-differences.txt`). With them levelled, the judgement refuses
reducing a list's trailing comma, a bare `LOOPEX`, `UNIOP`, `UNIOPSUB` or `KW_REQUIRE` before a prefix `-` or `+`,
which perly.y's levels leave unresolved; no answer key of the ratchet moves.

`TestLevelDifferences` (`grammar/levels.go`) compares each generated level, by number, with chapter 4's level table
(associativity and tokens) and with `parse.LevelsAccountedFor()` (presence only: its account is prose), and holds
every difference equal to `grammar/testdata/level-differences.txt`, each entry with both sides and a reason.
Associativity agrees with chapter 4 on all 32 levels; the differences are tokens chapter 4 leaves out or spells by character.
`internal/parse` and chapter 4 are read, never changed.

## The `.tpm` parser: `tpm`

RD's typed mode is no longer the only reader of `.tpm` files. `tpm` reads
them with perly's grammar extended with the declaration forms, on the chart's
engine (M1a amendment, `docs/plans/2026-12-08-chart-m1a-tpm-grammar-amendment.md`
§2.1, perigrin's "Switch: extend perly (Recommended)", 2026-12-08). Its grammar
is every rule of `grammar.Committed()` plus the rules and alternatives
`tpm/grammar.go` adds for what a declaration says: typed signature parameters,
return types, `multi sub`, typed `our`, and attribute arguments that name an
operator or list words (`:tighter(<<)`, `:export_ok(all, default)`). No
perly rule is edited. `tpm.Read(src)` lexes with `lexer.TokenizeTyped`, maps
with `lex.MapTyped`, narrows with `forest.Narrow`, recognizes with a judged
recognizer, builds the forest with `forest.Build` and resolves it with
`forest.Resolve`, the steps `forest.ParseWith` takes for a `.pl` file, so a
signature default is read as the same expression is in code.

**Facts.** `tpm.ReadFacts(src)` reads a recognized file's facts from its
forest (`tpm/facts.go`), by package: a statement before any `package` is
`main`'s, and one after `package X;` is `X`'s. Each package holds its subs'
typed signatures (a `multi sub` keeps every candidate in the order declared; a
plain `sub` redeclared replaces the one before it, unless the name is also a
`multi sub`, which is then a warning), each sub's prototype (stated with
`:prototype`, or derived from its types by RFC 0001's table, and a typed
signature derived from a prototype where only that is stated), the shapes
`:unary` and `:listop` state, declared syntax (`:sublike`, `:keyword`,
`:statement`), typed `our` variables, exports, defaults and tags from
`:export` and `:export_ok`, the operators `:infix`, `:prefix` and `:postfix`
declare, and the relations a named operator states (goto's `:equiv(=)`). The
file holds the errors and warnings. A statement with more than one derivation
is an error, never a reading picked silently, and so is a signature whose `(`
touches an attribute's name, which perl reads as that attribute's arguments
(`sub f :x(Int $y) Int;`). An error drops the fact it is about, as RD's
`readDeclaration` does: a sub whose signature is in error, the touching `(`
among them, states nothing, neither signature, prototype nor export; a bad
relation, or `:unary`, `:listop` or `:context` with no signature after it,
drops the signature the sub would derive while its prototype and export mark
stand. On a file holding only declarations the reader makes these of
`readDeclaration`'s error checks, and the error corpus holds an input for
each: a `:context` attribute, `:unary` with `:listop`, and either or
`:context` with no signature; an invocant that is a List; a List parameter
not last; a mandatory parameter after an optional one; the order of perl
5.44's named parameters (`:$x`) and a `:` not touching their sigil; a colon
touching the word after a parameter (`$x:Int`), which is a parameter
attribute and no invocant colon; a parameter attribute other than
`:bareword`; a `\(` list form not holding an array, an aliased glob, and a
type that does not fit its slot or sigil (`Int \@a`, `Int &c`, `Array @a`,
`Str @a`); a type that may be absent defaulting to `die`; a wrapper with no
argument (`Maybe`); an unknown type in a signature, a return type or an
`our`; and the scalar-lvalue check on a `\$`
parameter's default (a literal, parenthesised or not, a whole array or hash,
`!` or an aggregate dereference, a declared aggregate, or a call by plain or
package-qualified name to a sub the file declared without `:lvalue`); a prototype
that disagrees with its types; `:unary` with more than one operand; an
operator's operand count that does not fit its fixity, a class on `:prefix`,
an unknown class, two fixities, an unknown `:assoc` and a relation naming no
operator; an unknown attribute; ambiguous `multi sub` candidates; a multi's
candidates marked for export differently, and an `our` redeclared with a
different type or mark; an `our` whose sigil its type does not fit
(`our Str %h`); an `our` naming
an export list (`@EXPORT`, `@EXPORT_OK`, `%EXPORT_TAGS`); and a name
declared both `sub` and `multi sub`, a warning. This list names the checks
the corpus exercises; it is no proof that no other check of RD's applies
on such a file, and what holds the reader to RD is the differential below,
not the list. A default is perly's `term`, judged with perly's precedence,
so `1 + 2 * 3` has one grouping as in code (`TestTPMRecognizerJudgesPrecedence`).
A default that is not one term before a `,` or `)` (`1 2`, `$y(1)`,
`g(1)(2)`) leaves the file without a derivation, and the file is refused whole,
which matches RD's error under D13. What is not grammar stays with the fact
reader, as perl's check-time refusals do in perl (R25): a `die` default makes
its parameter required, and a `\$` parameter's default is held to RD's
`notScalarLvalue`, read over the default's forest node, with two departures,
each a listed difference perigrin ruled "List: chart matches perl
(Recommended)" (2026-12-08): in a `\$` slot an infix operator on a bare call
to a declared sub, `g || 1`, is refused, as perl 5.42.0 does ("must be scalar
(not null operation)") and RD does not; and after `sub abs;` a call to `abs`
is refused, as perl 5.42.0 does ("must be scalar (not abs)"), where RD exempts
a builtin's name from the check. `TestTPMDefaultsReadAsPerl` holds the nine
default classes A3's fifth gate found (file tests, a nested ternary,
`&$c(1)`, `$v->$m`, `isa`, `sort {…}`, `print STDERR`, `sprintf "%d", 1`,
`<FH>`) to what perl 5.42.0 does with each in a signature default in code:
each reads, or the file is refused where perl refuses it.
`tpm/derive.go` is a copy of RD's `internal/parse/derive.go`, ruled "Accept
copy until RD goes (Recommended)" (2026-12-07); the differential catches the
two drifting.

**Levels.** `tpm.Levels(ops)` (`tpm/levels.go`) derives the precedence order,
tightest first, from operators' relations, as RD's `precedenceOrder` does:
`:equiv` and a class's anchor join two levels, `:tighter` and `:looser` order
them, and a relation names the infix operator of its spelling before the
prefix or postfix one. A cycle, two levels left unordered, a level related to
nothing, a relation naming no declared operator, and two associativities
stated in one level are errors naming the operators, save that a level that
chains, `chained` or `chain_na`, holds `nonassoc` operators, declared before
or after the level's stater: each chains with nothing at that level and keeps
its precedence (M1a amendment
`docs/plans/2026-12-08-chart-m1a-isa-nonchaining-amendment.md` §2.2). That is
perly.y's pairing of a chaining and a non-chaining terminal at one level. In
`==`'s `chain_na` level `==`, `!=`, `eq` and `ne` chain and `<=>`, `cmp` and
`~~`, perly.y's `NCEQOP`, do not (`TestCOREDeclaresNonChaining`); in `<`'s
`chained` level `<`, `lt` and their row chain and `isa`, perly.y's `NCRELOP`,
does not (`TestCOREIsaDoesNotChain`). `CORE.tpm` states `:assoc(nonassoc)` on
those four, and each level keeps its own associativity. The exception is
`CORE.tpm`'s (perigrin, "CORE.tpm only (Recommended)"): `tpm.LibraryLevels`,
like RD's library reader, refuses a library's operator stating `nonassoc` in a
chaining level, with a reason naming it. Every infix spelling in
`CORE.tpm` carries one class (`TestCOREEachOperatorOneClass`): those
XS::Parse::Infix classes, and `BITAND` (`&`, `&.`), `BITOR` (`|`, `^`, `|.`,
`^.`), `SHIFT` (`<<`, `>>`), `RANGE` (`..`, `...`), `COMMA` (`,`, `=>`) and
`ARROW` (`->`, RFC 0001's 2026-12-11 amendment) for the levels it classes no operator at, each anchored at the first
operator named (perigrin, "Add the facts to CORE.tpm (Recommended)"). `CORE.tpm`'s relations alone leave `,` and `not` unordered: the
named-unary, list-operator and term levels are perly.y's rows, which the
grammar anchors by relation to `CORE.tpm`'s operators (`tpm.ShapeLevels`), as
RD's `shapeRelations` does. The named-unary level's members are `CORE.tpm`'s
named unaries, each a builtin it declares `:unary` or whose prototype makes it
one (`parse.ShapeOf`, as RD's shapes), less one stating a relation of its own
(goto's `:equiv(=)`), so a relation may name that level by any of them, as in
RD (`TestTPMEquivAnyNamedUnaryResolves`), and no one spelling keys it
(`TestTPMNamedUnaryLevelNotKeyedOnOneName`, A5's residual N1). Each level that
chains states `nonassoc` on exactly perl 5.42.0's non-chaining operators, `<`'s
on `isa` and `==`'s on `<=>`, `cmp` and `~~` (`TestCOREChainingLevelNonassocSets`).
`CORE.tpm`'s 27 file tests, perl 5.42.0's `-r -w -x -o -R -W -X -O -e -z -s
-f -d -l -p -S -b -c -t -u -g -k -T -B -M -A -C`, are `:prefix` operators
stating `:equiv(defined)` (decision §5.3): toke.c lexes each as `FTST` and
returns it as `UNIOP`, so it binds as a named unary does, `-e $x << 1` being
`-e ($x << 1)` and `-e $x < 1` `(-e $x) < 1` (Deparse, perl 5.42.0). The typed
lexer reads `sub -e` as one name, as it reads a file test in code: one of the
27 letters with no word byte after it, so `sub -foo` names nothing and the file
is refused. A file test's spelling is not `-`'s, so `-` keeps its own infix and
prefix lines (`TestCOREDeclaresFileTestsPrefix`, `TestCOREFileTestLettersExact`,
`TestCOREFileTestsDoNotShadowMinus`, `TestCORENonFileTestDashWordUnclassed`).
`TestTPMLevelOrderMatchesRD` holds the order
`CORE.tpm` derives to RD's binding powers (`parse.InfixInfo`): operators in
one level share a power, a tighter level has a higher one, the associativity
of each level holding one is RD's, and between two levels holding an infix or postfix
operator there are as many levels as RD has.

**The differential (decision §5.2).** While RD exists it is the reference.
`TestTPMDifferentialAgainstReadDeclaration` (`internal/parse`, package
`parse_test`, reading RD through `export_test.go`) reads all 55 shipped files
with both readers and compares every field of `moduleFacts` a declaration
fills: signatures, operators, relations, variables, exports, defaults, tags,
prototypes, declared syntax, `declared`, loadsXS, errors and warnings, the
chart's packages taken together as RD keys nothing by package (two packages
stating one fact differently is a difference). It holds
the fields outside that list empty on RD's side (packages, globs, opaque,
dynamic, builder). loadsXS is a listed, ruled difference: RD sets it on
`DynaLoader.tpm` and `XSLoader.tpm`, its `readDynamic` reading their declared
`bootstrap` and `bootstrap_inherit` as calls that load C, and the chart states
no such fact; perigrin ruled the two lines "Accept as difference
(Recommended)" (2026-12-07). It also reads the error corpus,
`internal/parse/testdata/tpm-errors/`, deliberately bad files covering
`readDeclaration`'s error checks (perigrin, "Add an error corpus",
2026-12-07), and compares every field there too; a corpus file named
`refused-*.tpm` holds a statement the chart refuses whole (one no rule
derives, or one that is no declaration), which the chart must refuse
whole and RD must report as an error. A whole-file refusal where RD reports
an error is no difference: under D13 the chart's refusal of a file matches
RD's error, though RD keeps the other statements' facts beside it; perigrin
ruled it "Equivalent (Recommended)" (2026-12-08). The `refused-*` branch
passes only when the chart refuses the file and RD reports an error, and
either alone is a difference. Every difference is a line of
`internal/parse/testdata/tpm-differences.txt` with its file, field, both values
and perigrin's ruling quoted; a fixed one leaves the file, and a listed one
the run no longer produces fails the test, so the list cannot go stale.
`TestTPMDifferentialBothSidesNonEmpty` keeps it from passing on two empty
sides: each fact field is non-empty somewhere on both, over at least 55
files, and since every shipped file reads cleanly, errors and warnings are
held non-empty on both sides over the error corpus instead.
`TestTPMDefaultShapesAgainstReadDeclaration` holds the chart's reading of a default to RD by
generation rather than by example. It builds every default of depth two or
less from an alphabet of atoms (a number, a string, `(1)`, `(1,)`, `()`, `$v`,
`@v`, `%v`, a declared `g` and `Foo::g`, the declared builtin names `any` and
`abs`, and an undeclared `h`) and constructors (a call, `->[0]`, `->{a}`,
`->()`, a group, a trailing comma, `||`, `.`, `+` and juxtaposition), puts each
in a plain, an aliased `\$` and a named `:$x` parameter and in a plain one
followed by `@z`, which a list operator's arguments may take, and requires both
readers' facts and errors on each file to agree, or the file's line, its two
verdicts, to be listed with a ruling. The set is fixed and its size printed:
10,477 shapes, 41,908 files. The 1,126 files it lists are the two ruled classes
above, and the stale-entry test reads them too. The differential retires with
RD in M6.

**What a file may say.** A `.tpm` file holds the four statement forms the
shipped files use: `sub`, `multi sub`, `package` and `our` (amendment §2.1,
"What a `.tpm` file may say is unchanged"). The grammar's extent is perl's,
so recognition accepts any Perl statement; `tpm.ReadFacts` refuses a file
holding any other statement whole, with its reason
(`TestTPMFactReaderRefusesNonDeclaration`). A `sub` takes attributes
(`:export`, `:infix(ADD)`, `:tighter(<<)`, `:prototype($;)`, …), a typed
signature, an optional invocant (`Str $class:`), named parameters (`:$x`),
defaults, and a return type; its name may be an operator spelling (`sub <<`,
`sub /`, `sub x`, `sub ...`), which the typed lexer gives as a word. A sub
without a signature, `sub extends :export;`, is perly's own forward
declaration. A `(` is an attribute's arguments only where it touches the
attribute's word, as toke.c reads `:export(…)`, so `sub f :export () Str;` has
`()` for its signature. A statement is read when its readings differ at most in
the terminals a sub's name and its attributes read as: the name, declared or
called with `&` (`&g` in a default), `BAREWORD` or `PRIVATEREF`, which code
leaves to scope as well, and an attribute's argument
`*` `PERLY_STAR` or `MULOP`, `or` `ATTRLIST` or `OROP`; the fact reader reads
each by its text, the same either way. A statement whose readings differ in
anything more is an error, never a reading picked silently.

**Building the grammar.** Perly's rules come from `perly.go`, and its classes,
levels, rule precedences and refused rules from the committed derivation,
through its loader (`grammar.CommittedDerivation`, `Derivation.Grammar`;
amendment §2.2, row 2, "The generated tables: `make chart-tables`"); the reader
never calls the generator that derives them from `CORE.tpm`
(`TestTPMReadNeverCallsCOREGenerator`), nor `grammar.Generate`, which refuses
rules that cite no `perly.y:<line>`. `tpm.ReadFactsWith` reads with a given
derivation in place of the committed one, as the fixed-point check does. `tpm` builds its tables with the steps beneath it:
`grammar.BuildTables`, `grammar.RefuseUncited` (each of `Generate`'s refusals
but the citation check: class literals, classless terminals, unreachable
nonterminals, unused precedence tokens), `ResolveClasses`, `CompileTokens` and
`Tables.FillTerminalSets`. The declarations add two classes beside perly's:
`KW_MULTI`, the word `multi` before `sub`, and `WORD`, every word, which the
added rules take for a type, a glob's or code parameter's name and an
attribute's argument, so a word reads there as one terminal whatever perly's
classes make of it elsewhere. Compiling the token table costs what perly's
does, about five seconds; `make chart-tables` pays it, and the reader loads the
embedded tables and derivation ("The generated tables: `make chart-tables`",
"Embedded at build"; amendment §2.3).

**Precedence.** The engine's derived judgement covers only tables whose rules
are perly's, so `tpm` gives perly's precedence explicitly:
`prectab.NewPrecedence` with the derivation's levels, each perly rule's `%prec`
and the refused rules, then `recognize.NewJudged`, which refuses a grammar
`prectab.Feasible` refuses. An added rule carries no `%prec` and takes bison's
default, its last terminal's level: `type: type BITOROP typeatom` (`Int|Undef`)
takes `BITOROP`'s. `TestTPMPrecedenceFeasible` holds both: Feasible passes on
the extended automaton, and the union rule has `BITOROP`'s level. Both are
built by `make chart-tables` and embedded; the reader loads them.

**Tokens.** The mapping is `lex.Map`'s, through the extended grammar's token
table. `lex.MapTyped` adjusts it for what a declaration adds, opt-in, so a `.pl`
file's tokens and every ratchet key are unchanged: the signatures feature is on
from the first token, as `lexer.TokenizeTyped` lexes it, so resolve keeps a
`sub`'s signature reading as it does under `use feature 'signatures'`; and a
word after `my`, `our` or `state` is kept, since in a `.tpm` it is a type,
where `lex.Map` drops a word naming a stash already made (K9):
`TestTPMOurAfterPackageKeepsType` holds `our IO::Handle $x;` after
`package IO::Handle;` to its type. `lexer.TokenizeTyped` stays beneath it for
the operator-spelled names. The `;` is perly's `PERLY_SEMICOLON`, so the
recognizer's zero-width `;` before a `}` and every feature behave as in code.

**Refusal.** A file the extended grammar does not derive, or a statement cut
off at end of file, is refused whole with its reason (the byte, line and token
where recognition died) and yields no statement: a `.tpm` is never read in
part. `tpm/testdata/refused.txt` lists every shipped file refused, with its
reason, and `TestTPMRefusesOutsideSubset` holds the run to it; it lists none.
An empty or comment-only file is recognized with no statements.

## The loader: `load`

`load` resolves a file's `use` statements to the declarations they import (M1a §5.4), for the caller to put in the
chart's scope. The forest never loads a module (§5.5): no file under `forest` imports `load`, and `forest.Scope`
stays what the caller hands it. `forest.Scope` holds the chart's own types (`forest.Import`,
`forest.LibraryOperator`), each fact with its position and package (M1a §5.5). The ratchet builds the chart's
scope from the loader's result in one place, `chartScope` (`cmd/ratchet/scope.go`), for its verdicts and its
oracle alike, and converts RD's `parse.Imports` file-wide only to grade the chart under RD's scope beside its own
(`chart-rdscope`, "Per-site grading"); a module the loader
parses is given its own imports file-wide too, filled from the loader's declarations at position 0 and keyed by name
as RD keys them; no RD parser function runs. Each infix operator the loader places carries its level in the chart's
order (`load.Operator.Level`, from `tpm.LibraryLevels`), as `grammar.LibraryTerminal` reads it.

**Build, then load** (M1a residual A4; the split below is the orchestrator's call, recorded at this issue's
refinement, not a ruling of perigrin's). `load.Build` lexes the file, recognizes it un-narrowed (no library operator
is in scope yet, and an un-narrowed lattice accepts whatever a narrowed one does) and builds its forest; `Load` on
the result reads the file's `use` statements and `BEGIN` blocks from that forest and only then loads anything.
`load.Load` is the two together. A file the chart refuses has no forest, so nothing is read or loaded: its
refusal is `File.Refusal`, and `load.Load` gives it an empty result. The forest still never loads a module, and parsing the file under the scope, narrowed to
the library operators it brings in (`forest.Parse` with it), is the caller's: the ratchet's, through
`chartScope`. A
module the loader parses builds narrowed to an empty scope, which is all a module's scope ever holds, and is
resolved under its own imports (`forest.Resolve`), one recognition as before.

**What it returns.** A `use` is one the forest holds as a `use` statement, read as `lex.Map` reads one: the word
`use` followed by a module name, a version or a v-string. Each import is a declaration carrying its prototype, the
byte where it takes effect and the package in force there (`package NAME;` to the end of its block, `package NAME {`
for its block), not a file-wide map. The result also holds the infix operators a `.tpm` brings in, at the same
position, the modules read, every import left unread, every module refused and every `BEGIN` block skipped, each
with its reason.

**As perl compiles** (§5.5; perigrin: "As perl compiles (Recommended)"). A fact applies from the end of the
statement or `BEGIN` block that brings it in at compile time: a `use`'s `;`, or a `BEGIN` block's `}`. In the file
being parsed a run-time `require`, one outside every `BEGIN` block, gives nothing, as perl's compiler sees it; so
does one in a sub body or a string `eval`. On perl 5.42.0, with `t.pl` declaring `sub foo`, `perl -MO=Deparse,-p
-e '$y = foo / 25 ; # /; 1' -e 'BEGIN { require "./t.pl" } $x = foo / 25 ; # /; 1'` reads `('foo' / 25)` before
the block and `foo(/ 25 ; # /)` after it, and `require "./t.pl"; $x = foo / 25 ; # /` reads `('foo' / 25)`. A file
loaded at compile time has run in full by the end of the statement that loads it (residual A12 = D19), so a
module's or a required file's own top-level literal `require` of a `.pl` file and its `CLASS->import` calls on a
literal class give it what they define: with `M.pm` requiring `./t.pl` and calling `List::Util->import("first")`
at its top level, `use M` gives main t.pl's `bar ($)` and `first (&@)` on 5.42.0, and a `require` in one of M's
sub bodies gives nothing. Where such a `require` or `import` is not read, the module is dynamic, and so it is where
a file one of its `BEGIN` blocks requires is not read in full or may define subs no list shows, or one of its
`BEGIN` blocks is skipped. What a `BEGIN` block's `require` defines is the module's until the module declares a sub
of the same name after the block: on 5.42.0, with `t.pl` declaring `sub bar ($)`, a module holding `BEGIN { require
"./t.pl" }` and then `sub bar ($$)` ends with `$$`, and one holding them the other way round ends with `$`.

**What a `BEGIN` block says** (residual F7: RD's `noteBeginEffects`, read from the tree, not a pattern, F6). A
`BEGIN` block is one the forest holds as one, `sub BEGIN {...}` and a block nested in a sub or another block
included. Its statements are read as statements, a bare block's opened: `require 'FILE.pl'` declares each sub
the file declares, with its prototype, and each glob it assigns, prototype unknown, into the package in force;
`CLASS->import(LIST)` on a literal class is read as `use CLASS LIST` (`->import` alone the bare `use`), RD's
`beginImport` reading. `->import()`, `->import(())` and `->import(qw())` are read as the empty list and import
nothing, which is RD's reading and not perl's: on 5.42.0 `BEGIN { require Mo; Mo->import() } $y = one 1, 2;` reads
`(($y = &one(1)), '???')`, Mo's defaults imported. `*name = \&target` declares `name` with the target's prototype where the target is `CORE::`'s, an
import already in scope or a sub the file declares before it, and unknown otherwise; `*name = \$var` declares
nothing. A required file not found, refused or unread is unread with its reason, never a name with no prototype.
`require MODULE` and a statement doing neither (`BEGIN { $x = 1 }`) give nothing. Anything else that may define
names is not read: a `require` or `import` guarded by `if`, `unless`, a loop, a logical operator or `eval`
(residual G3: on 5.42.0 `BEGIN { require "./t.pl" if $ENV{NOPE} } $x = foo / 25 ; # /; 1` reads `('foo' / 25)`),
a string `eval` or `do FILE` (K14, folded into K8), `unimport`, a computed `require`, glob or class, or a
statement a reading of the forest holds differently. Each such block is unread from its end, so a word after it
cannot be known, and is skipped with its reason. `TestLoaderSkippedBeginListed` holds
`testdata/m1a/skipped-begin.txt` equal to every block skipped over the three oracle corpora.

**`use if`** (`useIfTarget`). `use if COND, MODULE => LIST` is `use MODULE LIST` where COND is a literal number or
quoted string perl holds true, an empty LIST, `()` included, being the bare `use MODULE`: if.pm calls
`MODULE->import` with the list, and on 5.42.0 `use if 1, Mo => ()` imports Mo's defaults where `use Mo ()` imports
nothing. It imports nothing where COND is one perl holds false (`0`, `''`, `'0'`; `'0.0'` is true, as
on 5.42.0). Any other condition, `$] > 5` among them, is not known statically, and the import is unread.

**What a module says.** A module with an embedded `.tpm` (`parse.DeclarationFile`) is read from it, before any
directory, by `tpm.ReadFacts`, its packages' facts taken together as RD takes them. Its infix operators are placed
among `CORE.tpm`'s and those already in scope by `tpm.LibraryLevels`, so a library naming `CORE.tpm`'s class names,
or stating `:assoc(nonassoc)` in a level that chains, is refused through the loader (perigrin: "CORE.tpm only
(Recommended)"), as is one whose `:equiv` names a list operator (`print`), which RD accepts: the module is listed refused with that reason, its operators stay out of scope, and its other facts
are kept, as RD keeps them. Any other module is found as `parse.DirLoader` finds it, each directory in order,
`My/Mod.pm` and then `My-Mod/Mod.pm`, at most `parse.MaxSourceBytes` (16 MB), and parsed by the chart
(`forest.Parse`) under its own imports, which load first. From its forest the loader reads what RD's `moduleFacts`
reads: each named sub's prototype, a `my` or `state` sub excepted; the `@EXPORT`, `@EXPORT_OK` and `%EXPORT_TAGS`
assignments among its top-level statements; `@ISA`, `use base` and `use parent`; glob assignments; and the words that
load C. Its XS source, `My/Mod.xs` beside it, adds `parse.XSSubs`'s prototypes for the subs it does not declare. A
fact read from a node that is not in every reading of the module's forest leaves the module opaque rather than
taking one reading's word for it (`Helper::install *alias = sub {...}`, where the chart cannot see whether
`Helper::install` is a sub, reads a glob assignment one way and a product the other); the two readings of `sub f { ... }`, a traditional sub and a
signature sub with no signature, count as one fact for that certainty, but both are read, and the later one's
prototype overwrites the earlier one's without a check. That overwrite is a residual (perigrin: "Remove it; log chart
defect (Recommended)"): perl 5.42.0 accepts no input found where the two differ. `use constant` declares each name it names with the empty prototype. `use builtin`,
its version bundles and `use VERSION` from 5.39 import `builtin::` functions lexically, from the loader's copy of
RD's `interpreterSubs` (perigrin: "Chart copy until RD goes (Recommended)"), which `TestLoaderBuiltinsMatchRD` in
`internal/parse` holds equal to RD's and which M6 deletes with RD.

**Unread, never guessed.** An import whose exports were not read is recorded unread, with its position, package and
reason: its module not found, refused by the chart, over the size cap, opaque or dynamic; a computed import list; a
tag the module's `%EXPORT_TAGS` does not hold literally; a Test::Builder::Module list or a `.tpm` `import` key it
cannot read. A word after it is one that cannot be known, never one with no prototype. A name a module exports and
never declares has no prototype only where the module loads no C, RD's rule (perigrin, 2026-09-30); a module that does
leaves it unknown. A name the list asks for that the module does not export is not imported, as Exporter refuses it,
and is recorded unread with that reason; RD imports it. A module read and exporting nothing is read, and its `use`
imports nothing.

**Order and lifetime.** Modules load in `use` order, a module's own `use` statements before its declarations are
read. A module is read at most once per `Load`, and nothing outlives the call: there is no cache. A `use` that
re-enters a module still compiling is answered as perl 5.42.0's compile order answers it. The module's run-time
`@EXPORT` is not yet assigned, so nothing is imported: with `A.pm` `package A; use Exporter 'import'; our @EXPORT =
qw(fa); use B; sub fa($) { 1 }` and `B.pm` `package B; use A;`, `perl -I. -e 'use A'` defines `fa` in main and not in
B. Where the module has declared its own `import`, or holds a BEGIN block, before the `use` that re-enters it, the
import is unread. RD answers a cycle as not found; `TestLoaderMatchesRDModuleFacts` compares facts, not that answer.

**Against RD.** `TestLoaderMatchesRDModuleFacts`, in `internal/parse` because RD's `moduleFacts` is reachable only
through its `export_test.go` (perigrin: "Move it into internal/parse (Recommended)"), compares the loader's facts with
RD's over every module RD loads for the three oracle corpora, each searched as the ratchet's oracle searches it; every
difference is listed with its cause in `load/testdata/rd-differences.txt`, and `TestLoaderMatchesRDModuleFactsNonEmpty`
holds that both sides read every module and hold a fact of each beyond whether it is declared.

**Not yet.** A library operator does not reach a module the loader parses, so a module that uses one is refused
rather than read wrongly. A loaded file's own `use` imports reach its facts only as RD's do, and its top-level
string `eval`, `do FILE` and guarded `require` are not read, as before. A required `.pl` file's subs go to the
requiring package whatever `package` it names, as RD's do.

## The thin chart/lex: `lex`

`lex.Lex(src, table)` runs the production lexer up front (`lexer.Tokenize`)
and then does **one table lookup per significant token** through the
compiled token table (`grammar.TokenTable`), yielding its terminal-set id
(spec §5.2, §7). The lookup allocates nothing, and it uses no regexp. It
walks the table laid out flat (`TokenTable.Lookup`), behind a cache of answers
by whole key (`grammar.LookupCache`) that each `Map` call borrows from a pool.

**The stream is the lexer's tokens, not a copy of them.** `Stream.Raw` is
the slice `lexer.Tokenize` returned; what the chart adds sits beside it.
`Stream.Tokens` holds one `lex.Token` per significant token: its index into
`Raw` and its terminal-set id, no pointers, so the garbage collector never
scans it. The first unmapped byte is `Map`'s second result, and heredoc
bodies are a side table. `Map` allocates the same small number of times
whatever the file's length.

- **Trivia** (`lexer.IsTrivia`: whitespace, comments, pod, the data section)
  attaches to the next significant token by index: `Stream.Lead(i)` is the
  `Raw` run between token `i` and the one before it, and trivia after the
  last one is `Stream.Tail()`. Nothing is dropped: `Stream.Text` gives back
  the source.
- **Heredoc bodies** attach to their heredoc's opening token, never to the
  token after the opener's line: each body goes to the first waiting opener
  whose tag its terminator line spells, in the stream's `Bodies` side table
  under its opener's index (`Stream.Body(i)`). Trivia a body interrupts still
  goes to the next significant token; `Lead` leaves the body out. A body no
  waiting opener names has its opener inside a quote-like (`"@{[ <<EOF ]}"`,
  one Quote token), and goes to the token before it, a known limit pinned in `TestPortQuoteLikesHeredocBodyIsTrivia`
  (only `Stream.Body` and the tdt pairing read which token holds a body), and
  an opener no body follows gets set 0, as perl finds no terminator for it.
- **Every token is mapped.** A token whose key matches no class gets set 0,
  the empty set, and the stream goes on, so a file is always lexed whole;
  `Lex` also returns the byte of the first such token, or -1. The recognizer
  refuses there, and the ratchet's `lex-unmapped` counts the file.
- **The key** a token is looked up by is its lexer kind, text, flags and
  prefix (a variable's sigil, `#` for `$#`; a quote's opening quote or
  operator, `Q` for `qq`; `grammar.ConstantString` for a constant `"…"`,
  heredoc opener or readline), and the classes of the two significant tokens
  before it and the one after. Each token is interned once and its class id
  reused where it is a neighbour. A neighbour's class carries what its own
  predecessor decided: a `{` its brace (subscript, hash or block), a `*`
  whether it is a glob sigil (`Glob`: the token before it completes no term,
  toke.c's `yyl_star`; after a word scope decides, so the `{` after that `*`
  is a block's as well as an anonymous hash's, and `is *{$_[0]}` after a
  declared `is` is a glob's), and a word whether it names something (`Name`: it
  follows `->`, `&` or a glob's `*`). This extends spec §7's neighbour class,
  by perigrin's ruling on the `x` fitting; the key still reads three classes,
  so the lookup stays constant-time and allocation-free.
- **Interning** (`TokenTable.Intern`) writes the token's class, class id and
  text id into a `grammar.Token` the caller holds, reading its predecessor's
  class through a pointer: `Map` keeps the last token and the one being
  interned in two alternating slots, and takes the token's `TokenView` by
  pointer too. Copying a freshly written class or view by value stalled on
  store forwarding, and was most of Intern's cost. A text whose first byte
  and length no dictionary text has, and a class whose kind no neighbour
  class has, get id 0 without being hashed; the rest are looked up in two
  open-addressed tables keyed by an integer (`classKey`, and a text of at
  most seven bytes packed with its length), a multiply and a probe where a
  Go map hashed, and a longer text in the text map.
  `TestInternIdentityOverCorpus` holds every corpus file's ids to a
  reference that matches each class directly.

- **The isa feature** is the one bit of scope `Map` tracks, by perigrin's ruling ("Track the isa feature"): toke.c
  reads `isa` as a keyword only where the feature is on (keywords.c:353), and elsewhere `Map` gives the word the
  text `grammar.PlainIsa`, which no class names, so `ok(isa Foo('x'))` is an indirect method call and `$x isa Foo`
  is refused. A `use` or `no` statement sets the bit as feature.pm does (`featuresAfter`): `feature` or `experimental`
  naming `isa`, `:all` or a bundle from `:5.35`, a bare `no feature`, and `use VERSION` (on from 5.35, off
  below it, `use 5.008` and `use 5` included). Every `{` saves it and the matching `}` restores it, which is the block scope; a hash's or a
  subscript's braces save and restore it too, harmlessly, since no `use` stands inside one. The work is a kind
  and length test per token, and a scan of the statement at a `use` or `no`. INTERN's reference reads the same
  statements with regular expressions (`refIsaAfter`). The isa bit reads only the features known on, never those
  "maybe on" (a `shortcut:` at `plainIsa` in `Map`): a module's import or a `BEGIN` block marks every feature maybe
  on, and resolve keeps both readings for every other feature's words, but `isa` stays the plain word, so the chart
  refuses `BEGIN { require feature; feature->import("isa") } my $y = $x isa Foo;`, which perl and recursive descent
  accept. A feature a string eval turns on is not seen at all (a `shortcut:` in `featuresAfter`). `use v5;` leaves the bit, where perl clears it,
  because internal/lexer emits a bare `v5` as a Word rather than a version (`corpus-covers-t2` `01a0dc72`); pinned in
  `TestPortRelationalAndUnaryIsaLimits`.

`lex.Map` is the same over tokens the caller already has; `Lex` is `Map` over
`lexer.Tokenize`'s, and the ratchet times `Map` with its `Tokenize` call
inside the span, so `lex-overhead`'s numerator always includes the lexer.

## The recognizer: `recognize`

`recognize.Recognize` runs a YAEP-style Earley recognizer over the generated
tables and a `chart/lex` lattice. Error recovery is not built yet.

- **Input** is a lattice of terminal-set ids; the recognizer never sees a
  terminal name. Each edge's token carries one id, `lex.Token.TerminalSet`,
  an index into `grammar.Tables.TerminalSets`, whose entries are sorted
  lists of terminal symbol ids; a token is read as every terminal in its
  set, so a token whose set holds several is scanned as each of them. **Id 0
  is the empty set**, so a token never given an id refuses rather than
  scanning. An id from `NarrowedBase` up names a set `SetID` gave a
  narrowed lattice that the tables lack ("Library operators"); `Chart.Terminals`
  reads either kind. `BuildTables` leaves `TerminalSets` empty; `grammar.Generate`
  fills it from the grammar's compiled token classes, and tests on toy
  grammars fill it themselves (the empty set, then one singleton set per
  terminal). Sets may be appended after `New`, and a recognizer built
  earlier reads them (`TestRecognizeSetAddedAfterNew`); a set already
  there is never changed. Nodes are
  numbered so that every edge runs forward. `Recognize` validates this and
  returns an error, never a panic, for an edge with a node outside the
  lattice, an edge that does not run forward (a zero-length one included),
  or a set id outside the table. A lattice with no edges is valid: the
  grammar accepts or refuses it.
- **Class keys are set ids.** A token's class is its set id. The lookahead
  at a node is the set id of the edges leaving it, or the end-of-input class,
  key -2, where none leave, so a set appended later never takes its key; each
  class's bitset is built once per tables value (below), so the per-token
  lookup allocates nothing
  (`TestClassKeysAllocationFree`). Where edges with different sets leave one
  node, its lookahead is their union, built there, and the transition cache
  is not used at that node.
- **Construction.** What depends only on the tables (each state's LHS
  sets, the FOLLOW bitsets, the Leo items, each set's lookahead bitset and
  whether it holds a `}`) is built by the first `New` over a
  `*grammar.Tables`, kept beside that value keyed by the built value's type
  (`grammar.Derived`, so each builder gets its own value, built once per
  tables value: `TestDerivedTwoBuilders`; a builder asking for its own
  type, directly or through another builder, deadlocks), and shared
  read-only by every recognizer over it, from any goroutine. The forest is
  the second builder beside the same value (its grammar-only data, below);
  a later `New` allocates 6 objects where it allocated 1,672 at c99366f8
  (`BenchmarkNew`).
  A tables value anywhere works, a package variable's included
  (`TestNewOverAnyTablesValue`). A set appended to the tables is covered when
  a recognizer first meets its id, without writing what other recognizers
  read; two recognizers doing so at once agree, race-free
  (`TestRecognizersExtendSharedTablesConcurrently`). The tables' states,
  rules, items, symbols and FOLLOW sets must not change after the first
  `New`; a copy of a tables value is a value of its own and shares nothing
  (`TestRecognizersOverDistinctTablesShareNothing`). The first `New` over a
  tables value writes beside it, so do not copy `*tab` while that `New` runs;
  copying it beside a later `New` is safe (`TestCopyTablesBesideLaterNew`).
- **Not safe for concurrent use.** A `Recognizer`'s intern table and
  transition cache change with every recognition, across inputs, and stay
  its own (`TestRecognizerStateNotShared`).
- **The judged recognizer** (the V2 decision's §4). `recognize.New` is
  `recognize.NewJudged(tab, nil, opts)`, the derived form: over tables whose
  rules are perly.y's committed grammar rule for rule (their count, and each
  LHS and RHS by name) it judges perly.y's precedence, read through
  `prectab.ParsePrecedence` once per tables value, a copy or regeneration
  included (`TestDefaultRecognizerJudgesPrecedence`,
  `TestJudgedJudgesCopyOfCommittedTables`); over any other tables it declares
  no levels and judges nothing, so it recognizes as the no-precedence
  recognizer does (`TestJudgedOverLevellessTablesRecognizesAsBefore`). The
  explicit form, `NewJudged(tab, p, opts)`, judges a toy's own precedence. A
  precedence `prectab.Feasible` refuses, or a failed derivation, is the
  constructor's error, which `Recognize` returns for every input, so a judged
  recognizer never recognizes unjudged
  (`TestJudgedRecognizerRefusesInfeasibleGrammar`,
  `TestJudgedRefusesFailedDerivationOnPerlyTables`).
  `recognize.NewNoPrecedence`, which judges nothing, is reached only by the
  refusal rerun, the referees, the V1 side of the differentials, the pinned
  guards and tests.
  - **The reduce side.** A completion is refused where V1's reduce verdict
    forbids its rule before every terminal of the lookahead set that can
    follow its LHS, and kept where any of them allows it
    (`TestReduceSideRefusesForbiddenCompletion`,
    `TestReduceSideMixedVerdictSetKept`,
    `TestReduceSideIgnoresTerminalsOutsideFollow`). A set none of whose
    terminals can follow the LHS refuses it vacuously, with lookahead or
    under `NoLookahead` (`TestReduceSideNoFollowingTerminal`), and
    `NoLookahead` changes no acceptance
    (`TestReduceSideNoLookaheadSameAcceptance`). The six parent-dependent
    pairs are judged per parent state; only indirob's two can be followed by
    their terminal, so myterm's four are refused vacuously.
  - **Refusal records.** Each completion refused for a parent state is
    recorded beside the node's set, never in it, as (symbol, origin, parent
    state), so sets differing only in their records share one `*Set`
    (`TestRefusalRecordsOutsideSetIdentity`), and a cache hit serves the
    records its storing node kept (`TestRefusalRecordsServedByCache`). These
    per-parent records are the only ones: no record is kept per rule.
    `Build` reads them as it pairs a completion with a parent ("The forest").
  - **The prune** (`docs/plans/2026-12-04-chart-prune-at-recognition.md`
    §3). A completed item is dead, and removed from its set, when four
    things hold of it:
    1. the reduce side refused it into at least one parent that predicted it
       under its context;
    2. it advanced no parent;
    3. its state has no transitions, so it awaits nothing;
    4. its state is one a completion produced (`judge.completed`), never a
       scanned seed.

    Each is judged per (item, LHS), over every LHS the state reduces: an LHS
    the lookahead cannot follow is neither refused nor advanced, and one LHS
    advancing a parent keeps the item however its others fare
    (`TestPruneJudgesPerLHS`, `TestPruneKeepsItemWithNoRefusal`). The first
    condition asks for at least one refusal, and the second for no advance:
    the accepting item has no parent to be refused into, so it is never dead
    (`TestPruneKeepsAcceptingItem`). An item whose state still shifts stays
    (`TestPruneKeepsItemWithTransition`). On perly's tables the first three
    imply the fourth; the guard makes that a rule rather than an
    observation, since `Expected` re-seeds from the scanned kernels
    (`TestPruneNeverRemovesScannedSeed`).

    **When it runs.** Dead items are gathered during completion and removed
    once the node's set is closed, before it is made relative, interned or
    cached, so a parent added later in the same set is never short of an
    item. A pruned item stays marked seen, whatever structure records that,
    so it is never added or processed again. In a node's own builder a dead
    item whose origin is the node, and that was not predicted there, is a
    broken invariant: only prediction gives an item the node as its origin,
    and completion never judges a predicted item. `Recognize` returns an
    error naming it rather than pruning it (`TestPruneSameSetCase`,
    `TestPruneSameSetIgnoresPredicted`). The slipper's closure completes
    kernel items from its own node, but it stores no set and prunes nothing,
    so the assertion does not reach it (`TestPruneSameSetSkipsSlipper`).
    Each builder's dead list is its own, so nothing carries from one input to
    the next (`TestPruneDoesNotLeakAcrossInputs`).

    **Why it is sound.** A dead item's origin set is closed, so no later
    step can advance a parent with it; it awaits nothing, so no scan can
    advance it; and removing it records nothing on any item, so items stay
    (state, distance, context). Acceptance is unchanged, and so is
    `Expected`, through both of its closures: the candidate closure of the
    pruned set rebuilds every item `NoPrune` keeps there, and `allowed`'s
    re-seeding reads the scanned kernels, which the fourth condition spares
    (`TestPruneLeavesExpectedUnchanged`). Under every combination of
    `NoCache`, `NoLookahead` and `NoLeo` the judged chart then `Build`
    accepts what the defaults accept and holds V1's forest
    (`TestPruneHoldsUnderEveryOption`). `Build` never reads a pruned item.

    **What it leaves.** An item is a whole LR(0) state, not one dotted rule,
    so a rule refused in a state that can still shift leaves a live item,
    and `Build` may attach that rule beside V1's as an extra alternative
    (`listexpr ::= term`, rule 168 in state 50, is the known case). It
    mostly does not: over the 1,881 corpus files, 19,245 items advanced no
    parent and stayed live because their state still shifts, and 3 files
    carry an extra alternative, because the per-parent records stop the
    rest. Under the 2026-11-28 ruling an extra alternative is a cost,
    counted, not a defect ("What a difference means", under the precedence
    constraint). Two claims about it are narrower than they read: the forest
    and resolved-forest digest goldens did not move, but they digest the
    corpus sample, which holds no T1 file, and all three corpus files with
    an extra are T1's; and "perl's parse is still among the readings" means
    that no reading the forest held before the prune is lost.

    **What it replaces.** V2 §4.4
    (`docs/plans/2026-11-25-chart-precedence-v2-design.md`) put refusal
    records beside the sets for `Build` to read. As built, every refused item
    stayed in its set, a rule-level record sat beside the per-parent ones,
    and `Build` dropped the refused rules' alternatives in a second pass over
    its forest, walking it by context. By the prune decision, the prune and
    the per-parent records replace the rule-level record and the walk. The
    prune is what holds extra alternatives near zero:
    `TestPruneHoldsExtrasDown` holds it to that relatively, since over the
    seed-44 sentences more forests carry extras under `Options.NoPrune` than
    without it, both sides holding every V1 alternative, so a prune that
    stops firing fails it; it sets no bound on either count. Deleting the
    second pass is what buys the speed, read in the prune's verdict reading
    ("Status: waypoint 2"). `Options.NoPrune` keeps dead items in their
    sets, and `Build` then reads them: it does not restore the forest from
    before the prune. The judged set digest was regenerated for the prune
    (below).
  - **The shift side.** A scan is refused where V1's shift verdict for the
    item's context, its core item and the terminal forbids it, and the same
    scan under `none` is kept (`TestShiftSideRefusesForbiddenScan`). `do`,
    `UNIOP` and `my \` predict under their real top, so a shift V1 forbids
    inside each one's operand is refused (`TestPredictorTakesNonNoneTop`).
    The slipper's inserted `;`, and the `}` scanned after it, are judged the
    same way (`TestShiftRefusalThroughSlipper`).
  - **The pairing rule** (§4.3). A completion advances only the parents that
    predicted it under its context, a Leo chain included
    (`TestCompletionPairsUnderContext`). A set inside a branch, built by
    searching every item rather than through the postdot index, is judged and
    paired the same way (`TestJudgedBranchSetsAgree`).
  - **Its forest holds V1's.** Through `Build` alone, with no `Constrain`,
    the judged chart's forest holds every V1 node and alternative, in V1's
    order, and may hold more, each extra counted: over the toys
    `prectab.Feasible` passes and seeds 4 and 44
    (`TestForestEqualityJudgedRecognizer`), and over the corpus narrowed as
    production narrows it (`TestForestEqualityCorpusJudgedRecognizer`). Both
    are superset checks under the 2026-11-28 ruling, two of the six ("The
    forest-equality differential", under the precedence constraint), and
    that candidate never enters `Constrain`
    (`TestForestEqualityJudgedCandidateNeverConstrains`). The reduce side's
    forest with `Constrain` run after it equals V1's, strict, over the toys,
    seeds 4 and 44 and the in-tree corpus (`TestForestEqualityReduceSide`,
    `TestForestEqualityCorpusReduceSide`): `Constrain` drops what the prune
    leaves, so those stay equalities.
    The cost bounds hold for the derived judged recognizer at the default's
    constants (`TestCompletionProbesBoundedJudged`,
    `TestLeoMemoEntriesBoundedJudged`).
- **Items** are an LR(0) state, the distance in lattice nodes back to the
  item's origin, and a context (`TestItemIsStateDistanceContext`). The
  context is the canonical spine top, an item of `prectab`'s automaton, or
  `none` (the V2 decision's §4.2). Only a judged recognizer sets anything but
  `none`, and an item under `none` prints as (state, distance) did, so the
  no-precedence recognizer's set digests did not move. A predicted item takes
  the context its predicting kernel state gives it, from
  `prectab.PredictionContexts` ("The precedence tables: `prectab`"); every
  other item inherits the context of the item it advances. A set is its
  items, sorted, so two positions with equal content share one `*Set`, and
  sets differing only in a context do not. A predictor whose top forbids no
  shift predicts under `none`, so its sets intern as one
  (`TestContextCollapseInternsEqualSets`), and the transition cache keys on
  the source set, so on its contexts (`TestTransitionCacheKeysOnContext`).
  A set is interned by one hash of its states and one
  map lookup (`TestInternOneLookup`; YAEP's `set_core.hash` and `dists_hash`):
  the table's value is the core, which holds its sets in an
  open-addressed table keyed by a hash of their distances (a core's list was
  3235 sets long over the ratchet's aggregate, so a scan cost 220 steps per
  intern). Hashes only narrow the search and items decide identity, so a
  collision never merges two sets (`TestInternHashCollisionKeepsSetsDistinct`).
  A node that an edge passes over is inside a branch:
  its set is built but not interned.
- **Postdot index.** Per interned set core, built with the core, the items
  waiting on each symbol and their target states (YAEP's `core_symb_vect`,
  Marpa's postdot index). Items are sorted by state, so one index serves
  every set of its core. Scan, completion and the Leo test read it, so
  completion no longer walks the whole parent set with a `goTo` binary
  search per item: over the corpus sample, default options, 8.31 searches
  per token became 0.60 (`TestCompletionProbesBounded`, its bound recorded
  in chart-recovery's Records; 0.63 since the feature-gated keywords read as
  words too, which widened the grammar, and 0.64 since the quote-likes' names
  do). `TestPostdotIndexMatchesSetScan` holds the
  index to a whole-set scan at every set, and
  `TestPostdotIndexConcurrentRecognizers` runs two recognizers over one
  tables value at once; each recognizer owns its cores. Branch sets are not
  interned and have no core, so they keep the whole-set loop (a `shortcut:`
  in code, until interleaved mode makes branches common). `Chart.LeoLink`
  reads the index too, for an interned set, and scans a branch set through
  the uncounted `transition`; the slipper still uses `goTo`.
- **No per-node maps or slices.** A node's builder finds duplicate items
  and origin-set dependencies by scanning while it holds at most 24 of
  each, and keeps a map only past that (YAEP's `sit_dist_insert`, adapted;
  `TestAddDedupAcrossMapThreshold`). Every node's in and out edges are
  carved from one array each, and the builder's item, dependency and
  sorted-item buffers are the recognizer's, reused from node to node and
  from file to file (`TestRecognizerReuseMatchesFresh`). So whatever keeps
  a builder's items copies them: the interner copies a new set's items,
  and its key lookup allocates nothing
  (`TestInternedSetsSurviveBufferReuse`); a branch set copies its own.
- **Lookahead.** In up-front mode a complete item's rule completes only if
  the next token, or the end of input, can follow its LHS. That keeps
  out of each set the completions the next token cannot continue. Observed
  at aa5aed2f, summing `len(Set.Items())` over every node of `Chart.Sets`
  (node 0 included), as every item count below does: 100 statements
  `$x = 1;` give 2,001 items with lookahead and 2,201 without; both are
  linear, since perly's `stmtseq` is left-recursive.
  `Expected(pos)` is the union of the expected terminals of every state in
  the set at `pos` as recognition without lookahead builds it: it closes
  the set again under every completion, outside the interned content, so a
  refusal point still names what was expected there. On a judged chart it
  is the terminals precedence allows there (the V2 decision's §4.4): each
  candidate is judged as the lookahead, by closing the set's seeds again with
  it, the kernel items a scan made and node 0's start item, the reduce side
  judging every completion before it, and is kept where an item of that
  closure scans it unrefused. So after `1 .. 2` no `DOTDOT` is offered, and
  `;` and a tighter operator still are (`TestExpectedJudgesPrecedence`,
  `TestExpectedKeepsAllowedContinuations`); a terminal whose shift an item's
  context forbids is omitted (`TestShiftRefusalThroughExpected`); and a
  prediction made by a completion refused before the candidate offers
  nothing (`TestExpectedSeedsNoPredictionOfARefusedCompletion`). The seeds
  are enough because no state of the committed tables is reached by both a
  terminal and a nonterminal, and no predicted state is reached at all
  (`TestCompletedStatesHaveOneAccessingKind`). Judged `Expected` is exactly
  the no-precedence `Expected`'s terminals that `Recognize` scans there
  given each as the next token, `}` aside, which the slipper's `;` lets it
  scan where no item does (`TestExpectedMatchesRecognizeGivenEachCandidate`).
  Where precedence forbids every candidate it is empty, without error
  (`TestExpectedEmptyWhenPrecedenceForbidsAll`). It is the same with Leo on
  and off (`TestExpectedLeoAgreesUnderPrecedence`), and so `leo-disagree`,
  which compares `Expected` on judged charts, reads 0 over T1
  (`TestLeoDisagreeZeroUnderPrecedence`).
- **The transition cache** is keyed by (set, token, lookahead) and the
  edge's span. A key alone does not fix the result: completion reads the
  sets where complete items began, which are not part of the source set. So
  each entry records those sets, and a hit requires them to be the same.
  `TestCacheChecksOriginSets` fails without that check. The cache is not
  used inside a branch (`TestCacheNotKeyedOnBranchSet`), nor where two edges
  meet (`TestCacheNotUsedAtJoin`), and a transition that read any set inside a
  branch is never cached. A key's entries are a trie over those origin sets,
  in the order the transition read them: which set it reads next follows
  from the key and the sets already read, so a lookup reads one set per
  dependency and follows its id. For a token with several terminals, scan
  adds items terminal by terminal from the postdot index, so the order a
  transition reads its origin sets follows the index. A lookup returns what a scan of the entries
  in the order stored would, the first whose sets hold
  (`TestCacheMatchesNoCache`, which also holds a warm cache to no cache on
  acceptance and `Expected` at every node of the corpus sample's whole
  files). At c6de5c76 each key held a list that every lookup scanned, and
  on flat top-level statements a key's list grew by one entry per statement,
  each differing only in the set where its statement began: recognition time
  was quadratic in the statement count though the item count was linear
  (`TestCacheLookupBounded` holds the longest scan of one lookup equal from
  100 such statements to 400). The cost on the files the aggregate excludes
  is under "The aggregate" in the speed protocol. The `Expected` memo had
  the same per-statement growth and is keyed the same way, in the same trie
  under span 0 (`TestExpectedMemoBounded`, `TestExpectedMemoMatchesNoCache`):
  observed at eab40199 (before) and on the branch of 01a1b8a6-e81e (after),
  `Expected` at every node after recognition took 1,595–1,778 ms before and
  363–392 ms after on the whole `code_too_large.t` (its longest memo list
  had 9,997 entries; a lookup now examines at most 4 distances), and
  15.7–17.5 ms before and 18.5–19.9 ms after on `std5k.pl`, load 1.6–2.4.
- **Leo memos** (Leo 1991) complete a right recursion in one step. A memo is
  made at a node for a symbol B only where the node's whole set holds one
  item awaiting B, and that item is a Leo item of the tables (`leo.txt`). It
  resolves the chain of completions to its top item, by reference to the
  memo at the item's origin, and the top carries its item's context, so a
  completion through the chain pairs under that context
  (`TestLeoMemoCarriesContext`). The test reads the set's postdot index, so
  it is constant time; a branch set, which has no index, searches every item
  on each call. Only real memos are stored, in one map per chart keyed by
  (node, symbol), never a "none": 1,278 entries over corpusSample's 35,645
  nodes, where a per-node table storing every computation held 20,511
  (`TestLeoMemoEntriesBounded`, `TestLeoMemoOnlyWhenUnique`). Leo is on by
  default (`TestLeoOnByDefault`). Memos live beside the sets, never in a
  set, so two nodes whose sets differ only in their tops share one set
  (`TestLeoTopOutsideSetIdentity`). With lookahead, a chain whose top cannot
  be followed by the next token is completed link by link, as without Leo.
  Every set a chain read is a transition-cache dependency. Leo never changes
  acceptance.

  **A chain never skips a refused completion.** In a judged recognizer, a
  chain crossing a completion the reduce side refuses is not taken, so
  completion goes link by link and refuses there, as without Leo
  (`TestLeoCrossesRefusedCompletion`), and nor is one whose first completion
  needs its parent state to be judged
  (`TestLeoTakesNoParentDependentCompletion`). To find a crossing, the Leo
  step walks the memo chain, and each memo keeps its verdict per lookahead,
  keyed by its class or, for a union, which has none, by its terminals, so a
  walk stops at a link already judged before the same lookahead. A right
  recursion whose LHS can be followed by the token that continues it takes a
  chain at every node, and its walk visits each link once per distinct
  lookahead rather than once per node: linear in its depth, where re-walking
  would be quadratic, whether the lookahead stays the same, alternates or
  cycles, by class or by union (`TestJudgedLeoWalkLinear`). A verdict kept
  for one lookahead is never served for another
  (`TestLeoCrossingVerdictPerLookahead`), and over the corpus sample the
  walk is held to `leoLinksPerTokenBound`
  (`TestLeoLinksPerTokenBoundedJudged`).

  At lookahead 0, where interleaved mode will run, Leo makes `S ::= A S | A`
  and a toy right-recursive, nullable statement sequence linear, where
  without it they are quadratic (`TestLeoLinearAtLookaheadZero` and
  `TestLeoStatementSeqAtLookaheadZero`). perly has one production of that
  shape, `else: KW_ELSIF … mblock else | empty`. No test reproduces the
  counts that follow, observed at aa5aed2f, before recognition judged
  precedence. `if (1) { 1 }` followed by 50, 100 and 200 ` elsif (1) { 1 }`
  arms has 1,375, 2,725 and 5,425 items at lookahead 0 with Leo and 2,551,
  7,576 and 25,126 without. With lookahead on, the default, it is linear
  either way (1,028, 2,028, 4,028 with Leo; 1,076, 2,126, 4,226 without).
  Operator chains then got no Leo benefit, since precedence was not applied
  in recognition: `$a` followed by 50, 100 and 200 ` = $a` and a `;` has
  5,463, 20,913 and 81,813 items at lookahead 0, with Leo or without,
  quadratic. Linear here means the item count, not time: with the cache on,
  each use of a chain walks it to record its sets, so time stays quadratic
  until memos are interned. Leo chains were not the only such term: at
  c6de5c76 the transition cache's lookup was quadratic in the number of
  top-level statements in default mode (see the transition cache above). A
  chain stops at a start-rule item from node 0, which acceptance must see.
  `Options.NoLeo` turns it off; it is the only Leo switch.
- **The `;` toke.c inserts, by a narrow ruby slipper** (spec §5.2). toke.c
  inserts a `;` where a scope ends: before the `}` that closes it
  (`yyl_rightcurly`, which forces the `}` and returns `PERLY_SEMICOLON`
  first, toke.c:6890-6897 at 94e50866) and at the end of the file
  (`yyl_fake_eof`, toke.c:7670). pvm's lexer emits neither, and its tokens do
  not change. So at a node whose next token's set holds `PERLY_BRACE_CLOSE`,
  or that ends the input, and whose set expects `PERLY_SEMICOLON`, the
  recognizer scans a zero-width `PERLY_SEMICOLON` there **beside** the next
  token, never instead of it. This models the language, not toke.c's
  mechanism (spec §5.2, amended at 63a92338): a statement's terminating `;`
  is optional where a scope ends, and a `;` written there is a null
  statement, so the insertion accepts nothing perl refuses. A `}` whose set
  expects no `;` gets none, and a missing `;` before any other token is
  still refused. The items the `;` advances are closed beside the
  node's set, never in it: `Sets[pos]` and `Expected(pos)` stay what the
  source may contain next, and the next node scans the `}` from both, the
  inserted items' origin sets being cache dependencies like any other. At
  such a node the lookahead that prunes completion holds `;` as well as the
  next token. `(*Chart).Inserted()` is the nodes where a `;` was scanned,
  ascending. The reference recognizer inserts the same `;` with a set of
  its own, so it stays the oracle (`TestSlipperReferenceAgrees`). Nothing
  else is inserted; interleaved lexing is future work (spec §13). No
  statement rule is fitted for the inserted `;`. The subscript,
  anonymous-hash and slice rules, where `perly.y` spells toke.c's `;` before
  every real `}` (`expr PERLY_SEMICOLON PERLY_BRACE_CLOSE`, perly.y:1349,
  1366, 1369, 1373, 1536, 1614, 1624; toke.c:6897), are fitted without it
  (`fitted: the ; before } is toke.c's, not the source's`), because that `;`
  never appears in source; so `$h{1;}` is refused, as perl refuses it
  (spec §5.2).

`make fuzz-chart-recognize` runs `FuzzRecognize`. It checks that recognition
never panics, that acceptance is the same with a dead-end branch added and
through a cache warmed by earlier inputs, that the warm recognizer's `Expected`
(memoized across inputs) equals the reference's, and that, under every `Options`
combination, acceptance and `Expected` at every position equal the reference
recognizer's (`recognize/reference_test.go`). The reference is a textbook
Earley recognizer, test-only: predict, scan and complete over the grammar's
rules, run to a fixed point, with no LR(0) states, interning, cache or Leo, and
sharing no code with `recognize` (`TestReferenceSharesNoCode`), so it fails
independently of the recognizer it checks. With no grammar argument each input
byte is the singleton set id of one terminal of the toy statement grammar, so
every input is a valid terminal string; with one, its bytes decode to a small
grammar (the first rule's left-hand side is the start, and may sit on a
right-hand side) and the input's bytes pick among that grammar's terminals.
There it fuzzes `recognize.New` and `recognize.NewNoPrecedence`, which
recognize alike, since the statement grammar and the fuzzed grammars declare
no levels: over a level-less grammar the judged recognizer judges nothing.
Precedence is fuzzed over a toy with levels that `prectab.Feasible` passes, the
committed
`testdata/precedence/toys/mixed.txt`: with the third argument true, the
input's first 24 bytes pick among its terminals, and the judged recognizer in
the explicit form must agree with the judged reference. The committed seeds
for it are bison's sentences of the toy, each recognized as the judged
reference recognizes it under every `Options` combination, and at least one
has a completion or scan the reference refuses
(`TestFuzzPrecedenceToySeeds`, `TestFuzzPrecedenceToyIsFeasibleWithLevels`).

The judged reference is a second implementation of the judgement, still
sharing no code with `recognize`. Given a precedence, each item also carries
its context, the canonical spine top: a start item is its own, a child
predicted at its rule's first position inherits its parent's, and one
predicted at a later position takes the predicting item. A scan is refused
where V1's shift verdict for (context, item, terminal) forbids it. A
completion is refused where V1's reduce verdict forbids its rule before every
terminal of the lookahead that can follow its left-hand side, by the
reference's own FOLLOW, the parent item deciding the parent-dependent pairs,
and it advances only the parents that predicted it under its context.
`Expected` judges each candidate as the lookahead. Without a precedence the
reference is the textbook one above.

`TestReferenceRecognizer` (`recognize/agree_test.go`) holds the recognizer to
the same reference, under every `Options` combination, on acceptance, on
`Inserted` and on `Expected` at every node: over every short input of toy
grammars (left and right recursion, nullable chains, ambiguity, a dead end,
`;`-terminated statements in braces) and over a deterministic corpus sample
(`std5k.pl`, the port snippets and every 24th Guacamole case, each lexed
through `chart/lex`, at most 300 tokens). Agreement does not need acceptance:
`TestReferenceAgreesOnTruncatedFiles` cuts each sample file mid-statement (after
its first `=`, else its first token but `;`) and requires both to refuse at the same node with the same `Expected`.
`TestReferenceRecognizerCatchesDroppedTransition` removes a start-state
transition the sample uses and requires the disagreement to be reported.
Those three hold the no-precedence recognizer,
`recognize.NewNoPrecedence`, to the textbook reference.
`TestReferenceRecognizerPrecedence` holds `recognize.New` to the
judged reference with perly.y's precedence, under every `Options` combination,
over the same corpus sample, on acceptance, `Inserted` and `Expected` at every
node. The judgement is not vacuous: it logs the completions and scans the
reference refused, requires both non-zero, and requires some set to differ
from the unjudged reference's.

`TestSetDigestGolden` (`recognize/setdigest_test.go`) holds set identity to
its golden, `recognize/testdata/set-digest.golden`. Over the same corpus
sample, each file recognized whole, with one judged recognizer (`recognize.New`) per option set
(`Options{}`, `NoCache`, `NoLeo`, `NoCache` with `NoLeo`, `NoLookahead`), it
hashes every set at every node (`Set.Items()`), `Inserted()` and `Expected` at
every 37th node, and writes one line per option set: its name, the accepted
count, the cached count and the digest. Only
`go test ./internal/chart/recognize -run '^TestSetDigestGolden$' -recognize.update-set-digest`
rewrites the golden; nothing regenerates it by default.
`TestSetDigestDetectsChange` keeps it from passing vacuously: every option set
accepts files, the cached count is 0 under `NoCache` and above 0 otherwise, and
one changed item, `Inserted` entry or sampled `Expected` each moves the digest.
A change that moves the golden has changed set identity: it is never
regenerated to make a change pass, and in chart-recovery a regeneration after
P2 is a stop reported to perigrin. It was regenerated when the sets lost their
dead items (the prune, above), by perigrin's 2026-12-05 ruling "Regenerate,
with reason"; any other move is still a change of set identity.
The no-precedence mode's sets are pinned apart, by
`TestSetDigestNoPrecedenceGolden` against `recognize/testdata/set-digest-noprecedence.golden`,
which no flag rewrites.

## The forest: `forest`

`forest.Parse(tab, src, scope)` runs the pipeline in this order: it lexes
`src`; narrows its lattice to the library operators in scope (`forest.Narrow`,
"Library operators"; a file no token of which admits a `PLUGIN_*` reading
narrows to its own lattice, `TestNarrowWithoutLibraryOperatorsIsIdentity`);
recognizes it with the judged recognizer, `recognize.New`, so precedence is
judged in the chart; builds its shared packed forest after recognition (spec
§9.4), which no precedence pass follows (`TestParseWithNeverConstrains`,
`TestConstrainNeverEnteredByParse`); resolves its scope-decided words
("Scope-decided words"), refusing with reason `scope` a file resolve leaves no
derivation; and counts the readings left (Readings, below). `ParseWith` is
`Parse` on a recognizer the caller keeps. Nothing a caller passes turns
precedence off (`TestParseHasNoPrecedenceSwitch`): `ParseWith` panics on a
recognizer built by `recognize.NewNoPrecedence`, and, over tables whose rules
are perly.y's, on one judged with any precedence but the one `recognize.New`
derives for them. Over other tables `recognize.New` judges nothing and an
explicit precedence stays allowed. A judged recognizer whose constructor
failed, over a grammar `prectab.Feasible` refuses or a derivation that
failed, refuses every file with that error
(`TestParseRefusesInfeasibleGrammar`,
`TestPrecedenceGenerationErrorRefusesEveryFile`).

A file the chart refuses gets a `Refusal` and no forest, never a partial one
(`TestForestRefusedChartHasNoForest`). The judged chart dies at the token
whose set is empty, or at the end of the file where every set survived
(`TestRefusalEverySetAliveAtEnd`), and its reason is decided as V1 decided it,
by rerunning recognition without precedence (`forest.ChartRefusal`), each
rerun with a no-precedence recognizer of its own, so the caller's serves one
mode only (`TestRefusalRerunLeavesCallerRecognizerUntouched`). The reasons are
tried in V1's order, `lex-unmapped` and `grammar` before `scope` before
`precedence`, wherever in the file each fault lies (`TestRefusalRerunOrder`):

- **`lex-unmapped`**, with no rerun, where the judged chart died at the first
  token no terminal admits, since every run dies there
  (`TestRefusalLexUnmappedNotRerun`).
- **`grammar` or `lex-unmapped`** where the rerun on the un-narrowed lattice
  dies, at its byte: `lex-unmapped` where that byte is the first unmapped
  token, else `grammar`. That is recognition's rule, the one the port's
  refusal list records (`TestParseRefusalMatchesRecognition` over
  `testdata/port/refused-where.txt`; an unmapped token past the dead set does
  not move it, `TestParseRefusalUnmappedAfterDeadSet`). The rerun dying
  anywhere decides it, at the narrowed chart's own byte or past a scope or
  precedence fault (`TestRefusalRerunTieIsGrammar`,
  `TestRefusalRerunLaterGrammarFaultIsGrammar`,
  `TestRefusalRerunScopeThenUnmappedIsLexUnmapped`,
  `TestRefusalRerunPrecedenceThenUnmappedIsLexUnmapped`).
- **`scope`** where the un-narrowed rerun accepts, narrowing changed the
  lattice and the rerun on the narrowed lattice dies, at that rerun's byte.
  It may differ from where V1's pruning of the built forest located it:
  `foo plus 2 plus 3;` is refused at 11, where V1 gave 4
  (`TestRefusalRerunScopeVersusGrammar`).
- **`precedence`** where the un-narrowed rerun accepts and, if the lattice
  was narrowed, so does the narrowed one, at the byte where the judged
  chart died, never byte 0 (`TestPrecedenceRefusalByteWhereChartDied`), even
  where precedence forbids every candidate and `Expected` there is empty
  (`TestRefusalByteWhereExpectedEmpty`).

The port's `recognizeSource` reads `testdata/port/refused-where.txt` by the
same rule, `forest.ChartRefusal`, and agrees with `Parse` on every row
(`TestRefusedWhereReadersAgree`).

- **The item carries one fact, its context, and nothing beside the sets is
  shaped for the forest but the slipper's closures and the refusal records.**
  Spec §3 rule 12 kept items (state, distance); the V2 decision's §4.2 adds
  the canonical spine top, `none` in every item of the no-precedence
  recognizer, and recognition stays Boolean. perigrin's ruling "Lift rule 12
  for refusals" admits the judged recognizer's refusal records beside the
  sets ("The judged recognizer", under `recognize`). `Build` judges no
  precedence itself, and no precedence pass runs over its forest after it.
  Precedence reaches it in two ways, both settled during recognition:
  - **Dead completions are gone.** The recognizer pruned them from their
    sets ("The prune", under `recognize`), so `Build` never reads one. On
    perly the refused `UNIOPSUB term` completion in `_ - $h{1} - $fh;` is
    pruned, and `Build` keeps V1's `termbinop` alone, strict; on a toy
    whose refused rule stands in a state that still shifts, the item stays
    and `Build` keeps its alternative as a counted extra beside V1's
    (`TestBuildReadsNoRefusedRule`).
  - **The per-parent records.** As `alt` adds an alternative it checks the
    records at the node's end, and never pairs a completion with a parent
    state the recognizer refused it for
    (`TestBuildNeverPairsRefusedParent`).

  Nothing else is dropped for precedence. An alternative completed only under a context
  whose parent chain dies, which V1 never reaches, is kept beside V1's live
  rule as a counted extra, so perl's reading is never removed
  (`TestBuildKeepsAlternativeOfDeadContext`, by the 2026-11-28 ruling
  "Accept, rewrite test"). `Build`'s allocations per token over the corpus
  sample's judged charts stay within a bound
  (`TestBuildAllocsPerTokenBoundedJudged`).

  It reads the chart through read-only accessors: in `recognize/finished.go`,
  `LeoLink` and `Slipped` (below); in `recognize/judge.go`, `RefusedAt` and
  `Refused`, the per-parent refusal records. A rule the chart completed is a reduce
  of a state in some set, or one a Leo memo skipped (`LeoLink`), or one the
  inserted `;` completed beside a set (`Slipped`). Each is a derivation the
  chart proved, so every node has one. Every node on a derivation of the file
  is completed in the chart, so none is missing.
- **Grammar-only data** (the `;` symbol, each rule's first core item id,
  the symbols a Leo item awaits) is built once per tables value through
  `grammar.Derived`, keyed by its own type beside the recognizer's and `prectab`'s, and only
  read after; a copy of the tables builds its own, and the recognizer's
  value is untouched (`TestForestGrammarDataOncePerTables`).
- **First blocks.** `Nodes` and `Alts` start sized from the file: 6 and 5
  per token, about the 90th percentile over the ratchet's aggregate (medians
  5.0 and 3.9), so most builds never grow them; one that does doubles. A
  zero- or one-token source sizes them without panic and gets the same
  forest as unsized blocks (`TestForestBlocksSizedForTinySources`).
- **A node** is a symbol over a span of lattice nodes, or a rule position
  there: a rule's first symbols, which binarizes a long rule so the forest
  stays cubic. A node's alternatives are the ways its span divides, each the
  rule's earlier symbols (`Left`) and its last (`Right`). Nodes and
  alternatives are int32 indexes into `Forest.Nodes` and `Forest.Alts`,
  slices that hold no pointers, so the collector traces nothing in them
  (`TestForestNodesPointerFree`). Index 0 is none in both, its slot a
  placeholder; a node's `Alt` is its first alternative and each one's `Next`
  the one after. One forest's indexes never reach into another's, and a
  refused source has no forest while an empty one has a well-formed
  zero-width one (`TestForestReparseIndependent`,
  `TestForestRefusedAndEmptySources`). shortcut: an index wraps past
  2^31-1 nodes or alternatives, over 48 GiB of nodes alone, and nothing
  checks for it (`TestForestNodesPointerFree` pins the int32 width); widen
  the indexes if a forest nears that. A node is tried only by
  the rules the chart completed for it. A split is tried only where the
  rule's earlier symbols stand as an item in the chart. The candidate starts
  are read from whichever list is shorter: the last symbol's completions at
  the node's end, or the nodes where an item from its start stands. That keeps
  a right recursion and a left one linear (`TestForestRightRecursionLinear`).
- **Leo.** Where a memo completed a right recursion in one step, the links it
  skipped are added at a node only where the chain's top is among that
  node's completions, which is where recognition took the chain. Each memo
  is read once, as `LeoLink` makes it from the sets, through the postdot
  index where the set is interned. A node the transition cache served ran no
  completion and made no memo, though its set holds the chain's top, so
  `LeoLink` reads the sets rather than the side table, and stores nothing.
  Leo on and off give the same forest, on a file of cached sets included
  (`TestForestFromChart`).
- **The slipper's `;`** is a zero-width `PERLY_SEMICOLON` leaf at a node in
  `Inserted()`; `Slipped` is the items it advances there, closed under
  completion. Where recognition built the node after the `;`, or the `;` is
  at the end of input, recognition already closed them (`semiAt`, Leo on),
  and the chart keeps a copy by node and next terminal set, which `Slipped`
  returns for the forest to read. A node the transition cache served made no
  closure, so the closure is cached with the transition (R6): the storing
  node's kept closure rides on the cache entry, and a hit keeps it for the
  served node, which follows from the key and dependencies the hit checked
  (`TestSlippedCacheServedNodesKeepClosure`). Every node the slipper ran at
  therefore keeps its closure, and `Slipped` returns it or nil, recomputing
  nothing. One kept closure is shared by the storing chart, the cache entry
  and every chart the entry serves; nothing writes it once it is kept, so a
  later recognition on the same recognizer leaves it unchanged
  (`TestBuiltSlipperClosureOwnedByChart` and `TestSlippedOwnsItsItems`,
  under `-race`). What `Slipped` returns is read-only: the caller writes
  none of it. The Leo-off recomputation (`slippedLeoOff`) survives as a test
  reference: the two closures give the forest the same completed (symbol,
  origin, rule) facts once Leo chains are expanded as the forest expands them
  (`TestSlipperClosuresAgree`, over the corpus sample, where no slipper
  closure takes a Leo memo, and the right-recursive slipper toys, where some
  do), and the forest is the same with the cache and Leo each on or off
  (`TestForestSameAcrossCacheAndLeo`). A derivation's `;` leaves
  are a subset of `Inserted()`, not all of it: `{ 1; }` uses none, though
  the slipper inserted at the `}`. Aligning leaves to `-DT`'s tokens must
  allow for that.
- **Cycles.** No node has an `Alt` whose child is the node itself; such an
  `Alt` is dropped as it is built, since no derivation can use it. That
  removes perly.y's one cycle shape, `stmtseq` over a span beside a
  zero-width `;` statement. So a perly.y forest is acyclic, and a count of
  readings taken as a product over its packed nodes is exact. The test holds
  every forest of the corpus sample to that with a full cycle search, not
  only self-loops (`TestForestFromChart`; `TestForestCycleCheck` shows the
  search finds a two-node cycle). A cycle in a perly.y forest is a defect to
  fix, not something to count around. A toy grammar can still build a
  longer cycle, which `Derivations` survives by treating a node met again on
  its own path as having no derivation there.
- **Derivations.** `(*Forest).Derivations(n int32, limit int) ([]*Tree, bool)`
  enumerates at most `limit` trees of node `n`, in no promised order: a
  node's alternatives are listed newest first, and which trees a cut keeps
  follows that order, while a complete enumeration gives the same set. It also reports `cut` when a bound stopped it:
  the limit, reached even if exactly `limit` trees exist, or a budget of
  steps proportional to `limit` and the forest's size. A derivation never holds a (symbol, span) node inside itself. So a
  cycle adds none, and a slipper `;` appears only where a statement needs
  it, never as a null statement beside one that does not (`{ 1; }` has one
  derivation, not one per `;`; `TestForestFromChart`). Enumeration stops at
  its limit on a cyclic, nullable, exponentially ambiguous toy. On a diamond
  of unit-rule cycles, whose dead ends grow exponentially with its depth, it
  stops at its budget and says so (`TestForestEnumerationBounded`).
- **Outside reference** (spec rule 11). On toy grammars (left and right
  recursion, nullable chains, ambiguity, a cycle, Leo beside ambiguity), under
  every recognizer option, every derivation is checked against the grammar's
  rules, and their number equals a brute-force enumerator's, written in the
  test from the rules alone. Toy grammars naming `PERLY_SEMICOLON` and
  `PERLY_BRACE_CLOSE` put the slipper in that comparison, with an enumerator
  that admits a zero-width `;` exactly before `}` and at end of input, Leo on
  and off (`TestForestSlipperBruteForce`). Those toys declare no levels, so
  they judge nothing. Precedence is brute-forced over the fuzz oracle's toy with
  levels, `testdata/precedence/toys/mixed.txt`: over every input of up to three
  of its terminals and bison's sentences of it, the
  derivations `ConstrainReference` keeps of the no-precedence forest equal the
  derivations of the judged recognizer's (explicit form) `Build` forest, and
  some derivations are refused (`TestBruteForceJudgedOverLeveledToy`). Over the corpus sample (`std5k.pl`, the port
  snippets, every 24th Guacamole case) a file has a forest exactly where the
  chart accepts it, and a derivation whose leaves are its tokens in order. An
  empty file, one of comments only, and files of `;` do too
  (`TestForestDegenerateFiles`).
- **Linear lattices only.** shortcut: the token ending at node j is edge
  j-1, and an inserted `;` is followed only by its `}`, as up-front lexing
  makes them; `Build` refuses any other lattice
  (`TestForestLinearLatticesOnly`). Index the edges by node, and keep a
  `;`'s completions apart, when interleaved lexing branches.
- **Readings** (`forest/readings.go`, spec §9.4). After precedence and
  resolve, `Parse` counts each statement's readings into `Forest.Readings`:
  `Statements`, `Collapsed` and `Total`. A statement is perly.y's
  `fullstmt` at any depth, a node reachable from the root that is wider than
  the slipper's zero-width `;`; one nested in another's block is counted once,
  as its own (`TestReadingsNestedStatementsCountedOnce`). Its readings are the
  derivations left under its node, a product over its packed nodes summed over
  their alternatives, memoized per node and saturating at `math.MaxUint64`, so
  no derivation is enumerated and a statement with more readings than a
  uint64 holds is counted in time linear in the forest
  (`TestReadingsCountBoundedOnPathologicalInput`). An outer statement's count
  includes its nested statements', so readings multiply up a block. **A
  statement with more than 2^10 (`CollapseAbove`) readings collapses**: it is
  counted once as collapsed, contributes one to `Total`, and no reading of it
  is enumerated or chosen; at exactly 2^10 it is kept (`TestReadingsCollapse`,
  on toys checked against brute force and on perly.y, where five
  `Foo::bar { a => 1 };` in a block are 4^5 readings and six collapse it).
  **Collapse is not a refusal**: the file is accepted and its other
  statements keep their counts (`TestReadingsCollapsedFileStillAccepted`).
  A collapsed statement's oracle sites are read from the packed forest, which
  still holds every reading: only a site its readings disagree on answers
  `Unresolved` (WIDER), as in any statement (perigrin, 2026-11-16, "Narrow
  it"; `forest/facts.go`). A node met again on its own path counts 0,
  exact on perly.y's acyclic forests; shortcut: on a toy's cyclic forest a
  count memoized below a cycle omits that path wherever the node is reached
  again (the cyclic row of `TestReadingsCollapse`). The per-corpus rate is measured, not stored:
  `go test ./internal/chart/forest -run '^TestReadingsCorpusRate$' -forest.readings-rate -v`
  logs each corpus's statements and collapsed statements (with `T1_CORPUS`
  and `PERL5_CORPUS` as the ratchet reads them) and whether it is over spec
  §10's limit, more than 1% and at least 5 of a corpus's statements
  collapsing, which is a stop reported to perigrin, never tuned toward; the
  ratchet's `collapse-over-limit` is the gate. Each string, heredoc and
  readline token is `THING` or `FUNC` by toke.c's rule, never both, so a
  string literal adds nothing to the ambiguity that multiplies into a
  collapse. A named sub's name reads as `BAREWORD` or `PRIVATEREF`, a width
  resolve does not decide, which does not change what the chart accepts.
- **Forest identity.** `TestForestDigestGolden`
  (`forest/forestdigest_test.go`) holds the forests `Build` makes of the
  corpus sample's judged charts (`recognize.New`), before resolve, to
  `forest/testdata/forest-digest.golden`: the accepted count, then one line
  per accepted file, its path and the hash of a text dump of its forest. The
  dump visits every node reachable from the root and writes them in a fixed
  order, by span, then symbol name or rule position, never by pointer, map or
  allocation order: a symbol node gives its symbol's name and span, a rule
  position its rule, dot and span, and each alternative its rule, its split
  (where its last symbol starts, or the node's end for an empty rule) and both
  children's keys, a child's key being its label and span
  (`s<symbol>:<from>-<to>` or `r<rule>.<dot>:<from>-<to>`, `-` for none);
  the alternatives are sorted. It names no Go type, so a rewrite of
  the node types rewrites the dump and leaves the golden. Only
  `go test ./internal/chart/forest -run '^TestForestDigestGolden$' -forest.update-forest-digest`
  rewrites the golden; nothing regenerates it by default.
  `TestForestDigestDetectsChange` keeps it from passing vacuously: the sample
  has accepted files; one alternative's split, its Left rewired to a
  same-span node or nil, its Right to a same-start node, its Left and Right
  swapped around a zero-width Left, or one node's span each changes the
  dump; and the same nodes built in reverse order with reversed alternatives
  do not. A change that moves the golden has changed the forest: it is never
  regenerated to make a change pass, and in chart-recovery a regeneration
  after P5 is a stop reported to perigrin.
- **Cost.** `BenchmarkForest`, and the ratchet's `BenchForest` (the same
  `forest.Bench`), time the forest of `std5k.pl` after recognition: a median
  15.7 ms per op and 8,331 allocations in `BenchForest` (three runs
  interleaved with pu d6c53b07, load 0.5–3.5, chart-recovery's F2). Its
  first blocks are sized from the file ("First blocks"), so most builds
  never grow `Nodes` or `Alts`, and it reads the slipper closures
  recognition built rather than recomputing them. The span checkpoint 3
  times includes it (spec §9.3).

## The chart as a parseoracle subject: `forest/facts.go`

Spec §9.4's per-site grading needs the chart to answer `parseoracle`'s subject
contract (`internal/parseoracle/subject.go`), as recursive descent does through
`internal/parse/cmd/subject`. The chart answers in-process:
`forest.SubjectFacts(tab, src, path, scope)` returns `parseoracle.SubjectFacts`,
which marshals to the contract's JSON as it stands. There is no command-line
wrapper (perigrin, 2026-11-15: ORACLEGRADE grades in-process).

- **`ok`** is `forest.Parse`'s verdict under `scope`. A refused file answers
  `ok` false, an empty one `ok` true, each with both lists empty, never `null`
  (`TestSubjectFactsRefusedAndEmpty`).
- **`prototypes`** are the ones resolve saw: the file's own named subs (the
  last declaration of each) and its imports' known prototypes, keyed `name` in
  main and `Pkg::name` elsewhere, spelled as `prototype()` returns them.
- **`call_sites`** are one per decision at an oracle marker, read from the
  forest's rules and leaves: a call to a sub (NOAMP, UNIOPSUB, FUNC0SUB,
  LSTOPSUB, or `f(...)`; a written `&f(...)` bypasses the prototype and
  decides nothing); a `\` the source wrote (`term: REFGEN term`); the
  reference op.c's `ref_array_or_hash` takes to an array or hash operand of
  `~~`, or one that is `given`'s or `when`'s condition (`@a`, `%h`, `@{...}`,
  `->@*`, `->%*`, through parentheses; not a slice or `[@a]`), unresolved
  where some readings of the operand are one and others not
  (`TestOracleGradingSmartmatch`); a hash read where perl builds an rv2hv,
  not at every hash-shaped token (`TestOracleSubjectHashSites`, each row
  checked against `perl -MO=Concise`): a named hash, `%h`, `@h{...}` or
  `%h{...}`, only where it is a package hash, since toke.c's `S_pending_ident`
  makes a name it finds in the pad padhv (a `my`, `state`, `field` or
  signature hash, a `%name` directly after the signature's own `(` or `,` and
  not one in a default, in scope from the end of its statement, the whole statement
  where it stands in parentheses, to its block's end,
  or to the end of the `if`, `while` or `for` whose condition declares it; an
  `our` is the package's); a dereference (`%$r`, `%{...}`, `->%*`, `->%{`,
  `@$r{...}`, `->@{`), never `%h[...]` or `->%[`, which slice an array; and an
  element level `{...}` as peep.c's `S_maybe_multideref` folds it: none while
  its key is a constant or a plain scalar, one for a computed key (a variable
  read, a string that interpolates as toke.c's `scan_const` reads it (a `$`
  before anything, an `@` before a name or one of `:'{$+-`), an op-quote
  (`qr`, `m`, `s`, `tr`, `y`, a backtick or `qx`), a `,`, or a `qw` of two words
  or none; a `qw` of one word and a v-string are constants) unless a folded
  run comes before it, unsure for a key that may fold (a call, a `qq` whose
  delimiter is `$` or `@`, which `scan_str` unescapes, or any other quote). Where a chain
  that reads through a reference or a package hash is dereferenced
  (`@{$r->{a}}`, `->@*`), the context op.c's `op_lvalue` and `doref` give the
  dereference decides it, read up the forest's rules to the operator that
  takes it (`context`): a modified, sliced or aggregate-taking `@{...}` or
  `%{...}` (OPpDEREF_AV or _HV: `push`, `keys`, `each`, `foreach`, an
  assignment's left side, a sub's arguments, `scalar` under any of them) keeps
  every level of its last run, a modified `${...}` (OPpDEREF_SV) a lone last
  level, and a read (`my @x = @{...}`, `print`, `join`, a condition) none; a
  postfix slice `->@{...}` over a level with a constant key folds its own
  rv2hv too (`multideref($r->{"a"}->)`); `delete local` keeps the last level;
  a `sort` block holding a `<=>` or `cmp` anywhere, at any depth, always
  hedges, since op.c's `S_simplify_sort` drops a block whose one op, after
  constant folding, is a comparison of the current stash's `$a` and `$b`,
  which neither spelling, folding nor lexical declarations let the chart
  settle; a block holding no comparison is kept, as perl keeps it.
  A refalias of a package hash (`\%h = ...`, `(\%h, $x) = ...`, `local \%h`,
  `\local %h`, `our \%h`, `our (\%h, ...)`, `\our %h = ...`, `for \%h
  (...)`) builds no rv2hv, and one that declares a lexical (`my \%a`, `\my
  %a`, `for my \%a (...)`) is in scope over its statement's rest, or over the
  loop's body and `continue` block but not its list. A key of
  `+$x` or `$$` is a plain scalar; `+word` calls a constant, which hedges. In
  a file that names `export_lexically`, a package hash's read hedges.
  A context perl was not measured in, `$#{...}`, a `?:` whose condition may be
  constant, and a refassign's `\$h{a} = ...` hedge. A hash a feature that may be off
  declares (`state`, `field`, a signature) is unsure. shortcut: a lexical %h
  a module installs (`builtin::export_lexically`) reads as the package hash;
  and after a range whose constant fold perl abandons (`"*x".."az"`), perl
  folds no later statement of the main program into multideref, so perl.git
  `op/range.t:301` and `:446` hold an rv2hv the chart does not report; they
  grade no-answer, not WRONG, only because the chart reports no hash site
  anywhere else in that file; a match (an `m//`
  or `//` pattern, or `=~`/`!~` against anything but a pattern token, which
  reports itself); a readline (`<FH>`, `<$fh>`, `<>`, `<<>>`, the builtin
  `readline`; a handle's name may open with a digit (`<1>`, `<$1>`) and is
  read in runes only where a `use utf8` statement is in force, block by block,
  so `<FÉ>` is readline under `use utf8` and a glob without it, after its
  block ends, or after `no utf8`, by `parse.IsReadlineTerm`, with `<<>>`
  read as readline beside it, a shortcut: `parse.IsReadlineTerm` calls `<<>>`
  a glob where toke.c reads readline, and the `<<>>` clause is dropped when
  parse's predicate learns it (recursive descent's answer moves then, so its
  own issue); `<*.c>` is a glob); an anonymous hash (`HASHBRACK`). Each is on
  its top-level statement's first and last lines, as `parse.PerlLines`
  numbers them after `#line`; a site a directive moves into another file is
  dropped.
- **Ambiguity is answered honestly.** A site is keyed by its kind and token.
  At each node with more than one alternative, the sites every derivation
  holds are intersected and those any holds united; a site some readings hold
  and others do not is `Unresolved`, which grades WIDER, never a guess
  (`Foo::bar { a => 1 }`, whose `{` is an anonymous hash in some readings and
  a block in others). The facts come from whatever `forest.Parse` runs: the
  judged chart, resolve and the readings count. A statement with
  more than 2^10 readings is answered the same way: its readings are not
  enumerated, but the packed forest holds them all, so a site every reading
  holds is decided and only one they disagree on is `Unresolved`
  (`collapsed.pl`).
- **Prototype slots.** A call to a declared sub is fitted slot by slot, as
  op.c's `ck_entersub_args_proto` does: a reference site at each argument a
  `\` slot takes, `\[...]` included, at a `+` slot's array or hash, and at a
  `*` slot's glob; none at `$`, `_`, `&` or `;`, nor from `@` or `%` on, nor
  for `&f(...)` (`TestOracleGradingPrototypeSlots`, `protoslots.pl`). Where the
  arguments are not one list of terms in every reading, the call's word is an
  `Unresolved` reference site.
- **Known limits**, each pinned in `TestOracleSubject`: a call whose prototype
  resolve cannot see (a word nothing declares included, since a module resolve
  cannot see may give it one) is `Unresolved` (`is_shared(@array)` under
  `use threads::shared`); under RD's scope, whose imports the ratchet
  converts at position 0, a file's own sub is read before a
  later `use` that imports one of the same name, so a call to it is decided on
  the file's declaration where perl applies the import's prototype
  (`sub r {1} use R qw(r); r(@a);` under R's `\@` grades WRONG), though
  resolve takes whichever came last where the scope gives positions; code
  interpolated in a literal or heredoc body (`"@{[ \@a ]}"`, `/b${\ \@a}/`)
  is one token the forest does not read, so its statement hedges every marker,
  over the body's lines too, as recursive descent does; `parse.InterpolatesCode`
  is asked of every quote and body, so a `'${\ x}'` or a `<<'E'` body holding
  code hedges where perl compiles nothing, which costs nothing, since a hedge
  explains only a deficit (pinned in `TestOracleSubject`'s `singlequote.pl` and
  `quotedheredoc.pl`); a `use utf8`
  a `BEGIN` block, string eval or `use if` imports is not seen, so `<FÉ>` after
  `BEGIN { utf8->import }` or `use if 1, 'utf8';` reports nothing where perl
  reads a readline. An empty list, `use utf8 ()` or `no utf8 qw()`, calls
  neither import nor unimport and leaves the pragma as it was.

`TestOracleSubject` decodes each sample's JSON with `parseoracle`'s own
decoder, through a subject command that prints it, so the facts are the
contract's and not only Go values.

### Per-site grading: `cmd/ratchet/oracle.go`

Spec §9.4 grades the chart and recursive descent per site against perl's
committed facts (`testdata/oracle/`). For every record of `in-tree.txt`,
`t1.txt` and `perlgit.txt`, in-process, `gradeOracle` parses the file once with
recursive descent, `parse.Session.ParseSourceFrom` searching the corpus's
directories as perl was run (in-tree: Guacamole's stubs; T1: the file's own;
perl.git: `t/`, the tree and `lib/`, as `internal/parse/cmd/subject` does).
That tree gives recursive descent's answer, `parse.Sites` renumbered by
`parse.PerlLines`. The chart, `chart`, is graded under its own scope (M1a D4,
D6), the one `chartInputs` judges its verdicts under, from the one builder
`chartScope` (`scope.go`): `load.Load` over the file, searching its directory
and then the corpus's as recursive descent does, each declaration and library
operator converted from its position and package, and the file recognized
again under that scope by `forest.SubjectFacts` (`TestRatchetOneScopeBuilder`;
the scope both receive carries the loader's library operators, each from the
end of the `use` statement bringing it in,
`TestRatchetOneScopeBuilderLibraryOperator`;
a module the loader refuses is the same refusal for both,
`TestRatchetOneScopeBuilderRefusedModule`). In the same run the chart is
graded a second time, as `chart-rdscope`, under RD's scope, reported beside
its own until §3's bar is met: the tree's `parse.Imports` and
`parse.LibraryOperators` converted into `forest.Scope`'s types file-wide
(`rdScope`, in `scope.go` too, which feeds nothing else).
`parseoracle.CompareFacts` grades each, and each of
perl's sites is counted in the bucket `parseoracle.Result.SiteBuckets` gives it:

- **EXACT**: the subject decided the marker in the site's statement.
- **WIDER**: it marked the statement `Unresolved` for that marker instead.
- **WRONG**: it committed to the statement with no such site and no hedge.
- **no-answer**: it refused the file, or reported no site of the marker's
  kind anywhere in it; never EXACT (`TestOracleGradingNoAnswerIsNotExact`).

A corpus with no record is an error, never WRONG 0, and so is a malformed
record; a record whose file cannot be read is named on stderr and counted,
each subject's sites on it no-answer (`TestOracleGradingWithoutFactsFails`).
Recursive descent is graded with its imports resolved: an imported `\@`
prototype grades EXACT only with its module found
(`TestOracleGradingRDResolvesImports`).

`go run ./internal/chart/cmd/ratchet oracle` (from the repository root, under
`env -u T1_CORPUS -u TDT_FIXTURES`; perl.git from `$PERL5_CORPUS`, default
`/opt/corpora/perl5`) prints one line per subject and corpus,
`oracle-grade: <chart|chart-rdscope|rd> <in-tree|T1|perl.git> exact <n> wider <n> wrong <n> no-answer <n>`,
each followed by the same per marker,
`oracle-grade: <subject> <corpus> <srefgen|rv2hv|match|readline|anonhash> exact ...`,
then `oracle-grade: bar-lost <n>`, `oracle-grade: bar-rdscope <n>` (the exact
sum of the `chart` lines `testdata/m1a/bar-rdscope.txt` records, the §3 bar,
beside it; that record predates the swap, so its `chart` graded RD's scope),
`oracle-grade: refused-unlisted <n>`, `oracle-grade: unreadable <n>` and
`oracle-grade: seconds <s>`, and lists each WRONG site on stderr as
`oracle-grade: <subject> WRONG <file>:<line> <marker>`.
It takes about 50 s. The ratchet sums the same grading over the three corpora
into `oracle-wrong` and `oracle-exact-chart` (the `chart` subject's),
`oracle-exact-rd`, `oracle-exact-chart-rdscope` (`chart-rdscope`'s),
`oracle-bar-lost` and `loader-refused-unlisted`.

**The bar, per site** (§3, "Strict bar"; D4). A site is perl's, named
`<key>:<line>:<marker>` by its record's key; sites sharing all three are
counted together, since nothing tells them apart. `bar-lost` counts each site
the `chart-rdscope` subject grades EXACT and `chart` does not, once per such
site, so a site gained elsewhere never offsets one lost
(`TestOracleBarLostNotNetted`). Each lost site goes to stderr as
`oracle-grade: bar-lost <site> chart-rdscope exact chart <bucket> cause <cause>`, the
cause read from the loader's result for the file: the modules it refused, the
imports it left unread and the `BEGIN` blocks it skipped before the site, and
each run-time `require` before it by the tree; "no loader gap" where there is
none. The bar is `bar-lost 0`. Two committed lists (D8) serve it:

- `testdata/m1a/refused-modules.txt`: every module the loader refuses over the
  three corpora, one per line as `<module>\t<reason>`, `#` lines comments.
  `refused-unlisted` counts the run's refusals it does not hold, each named on
  stderr as `oracle-grade: refused-unlisted <module> <reason>`, and
  `TestRefusedModulesListed` holds it equal to the run's. A refused module
  needed for the bar is a stop to perigrin (§3), never a listing.
- `testdata/m1a/rebased-sites.txt`: §3's re-base, "if the bar falls only
  because a run-time `require` no longer supplies facts that RD's file-wide
  scope gave" (D18), one site per line as `<site> <rd-bucket> <cause>`, field
  2 the site's bucket under RD's scope and the cause `run-time require at
  line <n>`, `#` lines comments. Each listed site is subtracted from
  `bar-lost` once. `TestRebasedSitesListed` holds it equal to the run's lost
  sites and each entry to a run-time `require` the file's forest
  (`load.Build`) holds at that line, outside every `BEGIN` block, at or before
  the site (F6: from the tree, never a pattern;
  `TestRebasedSitesRejectsNonRequireCause`). Any other cause leaving
  `bar-lost` above 0 is a stop to perigrin with the sites listed by cause
  (D9), not a re-base.

Measured at this section's change, the two scopes grade every corpus and
marker alike: `bar-lost 0`, no module refused, so both lists hold comments
only.
`TestOracleWrongZero` holds spec §9.4's result over the same grading: no
chart WRONG site and the chart's exact sites at or above recursive descent's
on every corpus, listing each WRONG site when it fails. Both subjects report
each site spanning its top-level statement (`forest/facts.go`'s `walk`,
`parse.Sites`), so the grading pools every top-level statement holding others,
for example a `sub`, `package` block, bare block, `if`, `for`, `while`, `given`,
`unless`, `until`, `BEGIN`, `class`, `try`, `eval {}`, `do {}` or
`my $f = sub {...};` alike: a correct site elsewhere in it can account for a miss, which then grades
EXACT where at its own statement it would grade WRONG, and a hedge over it turns
a wrong reading WIDER. Recursive descent is graded the same way, and a
surplus is never graded, so `oracle-wrong 0` is that much weaker evidence than
it reads (chart-perly-w2-inputs `01a1ed19-0c33`).

The two subjects answer the rv2hv question by different routes, so their
totals are not one measure. Both read what is done with a dereferenced chain;
recursive descent hedges a package hash read after any module import or
`BEGIN` block, where the chart decides it. Before HASHFACTS the chart reported
a hash site at every hash-shaped token, which perl's grading cannot penalise,
so its rv2hv lead was not a parse result. The split per marker (exact /
wider / WRONG / no-answer), measured at 1f700a15f and unchanged by REVIEWFIX5's
hash-fact fixes, is a reading, not a contract: re-run
`T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit go run ./internal/chart/cmd/ratchet oracle`
from the repository root for the current counts.

| corpus | marker | chart | recursive descent |
|---|---|---|---|
| in-tree | srefgen | 2/0/0/0 | 2/0/0/0 |
| in-tree | rv2hv | 507/1/0/0 | 504/3/0/1 |
| in-tree | match | 153/0/0/0 | 153/0/0/0 |
| in-tree | readline | 15/0/0/0 | 12/0/0/3 |
| in-tree | anonhash | 138/0/0/0 | 138/0/0/0 |
| in-tree | total | 815/1/0/0 | 809/3/0/4 |
| T1 | srefgen | 800/4/0/9 | 803/5/0/5 |
| T1 | rv2hv | 234/7/0/0 | 217/21/3/0 |
| T1 | match | 397/0/0/0 | 397/0/0/0 |
| T1 | readline | 158/0/0/2 | 157/0/0/3 |
| T1 | anonhash | 564/0/0/2 | 565/0/0/1 |
| T1 | total | 2153/11/0/13 | 2139/26/3/9 |
| perl.git | srefgen | 1755/29/0/7 | 1779/11/1/0 |
| perl.git | rv2hv | 560/8/0/2 | 376/194/0/0 |
| perl.git | match | 1869/0/0/4 | 1869/0/0/4 |
| perl.git | readline | 311/0/0/5 | 312/0/0/4 |
| perl.git | anonhash | 1061/0/0/0 | 1061/0/0/0 |
| perl.git | total | 5556/37/0/18 | 5397/205/1/8 |

The chart has 8524 exact sites and recursive descent 8345, at or above it on
every corpus. perl.git's two rv2hv no-answer sites are the range limit above:
a site the chart misses, graded no-answer rather than WRONG because the chart
reports no other hash site in `op/range.t`, so `oracle-wrong 0` does not show
them.

## The precedence constraint: `forest/precedence.go`

Spec §8, built and refereed on toy grammars (PRECTOY), applied to `perly.y`
(PRECPERLY) and made state-free by V1 (milestone chart-perly-w3). It was
production's precedence judgement until the V2 decision moved that judgement
into the recognizer ("The judged recognizer", under `recognize`). Production
no longer runs it: `forest.Parse` builds the judged chart's forest, which
already lacks every alternative the constraint would drop, and refuses a file
precedence forbids at the byte where the chart died
(`TestParseWithNeverConstrains`). The constraint is now a test-only referee,
fed the no-precedence mode's forest: the V1 side of the forest-equality
differential, the judge of a toy `prectab.Feasible` refuses, and the subject
of the instruments that hold it to `ConstrainReference`.

It runs on a built forest,
`f.Constrain(prectab.NewPrecedence(tab, g.Levels, rulePrec, g.Refused))`,
reading only the forest, the grammar's tables and its precedence. The tables
are `prectab`'s ("The precedence tables: `prectab`"); `Constrain`,
`ConstrainReference` and their tests stay in `forest`. The tests that apply
the constraint apply it to `Build`'s forest of the no-precedence chart, before
resolve (`builtForest` in package `chart`), since a sentence's token choice, as
bison read it, stands in for scope there. Nothing judges the slipper's
zero-width `;` after recognition, and nothing needs to: no reduction before
`;` and no shift of it has a forbidding verdict
(`TestSlipperSemicolonReduceNeverForbidden`,
`TestSlipperSemicolonShiftNeverForbidden`).

- **The parser states are bison's**, built from the grammar's tables alone
  (`NewPrecedence`): the canonical LR(0) automaton, whose states bison's
  LALR(1) tables share, never the chart's split states. The state-free
  tables find a conflict exactly where bison's state has one, and bison resolves a conflict only in
  a state where it arises: `indirob: scalar %prec PREC_LOW` meets `[` in a
  conflict after `print` (LSTOP), where `scalar [` can follow, and never after
  `@` (T1/array.t's `@$array[1..3]`, which keying on the rule and the token
  alone refused) nor after `sort print`, whose state after LSTOP is another
  (the `indirobsort` toy). An earlier form keyed the state on the one symbol
  before the span, which over-refused where two states share it (the
  `twostates` and `indirobsort` toys, found at the gate).
- **The state-free tables** (decision §3.1, §3.2). From those states
  `NewPrecedence` generates, once per grammar, the tables a judgement with no
  parser state reads, and stores them on `Precedence`. The reduce side is
  keyed by the rule and the terminal after its span: bison's resolution of
  that pair in every state that reduces the rule. Where the states disagree
  the pair also takes the parent item, the item whose dot stands before the
  reduced symbol; on `perly.y` that is six pairs, `indirob` and `myterm`
  before `[` and `{`, and generation derives them rather than listing them
  (`TestPrecedenceParentItemPairsDerived`). The shift side is keyed by the
  spine-top item (the item the node's left spine hangs from, or the start
  item at the root), the rule-position item before the shift and the
  terminal shifted: bison's verdict on that shift in every state holding the
  spine-top item and the rule-position item. A state that shifts the terminal
  allows it where every reduction it holds with that terminal in its LALR(1)
  lookahead resolves to shift; a state that holds the key without shifting
  the terminal, reached through a nullable prefix, counts as allowed, as
  bison has no shift/reduce conflict there (precedence does not decide a
  reduce/reduce conflict, which bison resolves by rule order). The tables are dense slices indexed by rule, terminal and
  item, read with no map access; the maps that build them live only in
  `NewPrecedence`.
- **The generation guard.** A key whose decision is state-dependent even with
  its whole key, a parent item or spine-top item that bison's states still
  disagree on, makes `NewPrecedence` return an error naming the key, so the
  tables never hold a guess. The judged recognizer's constructor returns that
  error, as it does any error deriving the precedence, and `forest.Parse`
  refuses every file with it.
  `TestPrecedenceGenerationGuard` holds three toy grammars that fail
  generation, one per side and one (`nullable_prefix`) whose shift key one
  state forbids while another holds it without shifting the terminal, and
  `perly.y`, which generates; `TestPrecedenceGenerationErrorRefusesEveryFile`
  that the error reaches every file the parse path is given.
- **The state-free evaluator** (decision §3.3). `Constrain` judges each
  derivation with no parser state, by the keys of the state-free tables:
  the rule and the terminal after its span (and, for a pair that needs it, the
  parent item), and for each shift the spine-top item, the rule-position item
  before it and the terminal shifted. What it carries up the forest is the
  first terminals of the derivations that survive in that context, so the
  parent can judge the boundary between two children. The root's spine top is
  the start item of each root alternative's own rule. A child's context is
  canonicalised before it keys the memo: a spine top that forbids no shift and
  a parent item its symbol does not need are dropped, so two encodings of one
  context share one entry. A pair that needs a parent item and reaches the
  evaluator without one panics, naming the pair, rather than being allowed.
  The memo uses no hashing: each node holds an `int32` head of its own lists
  of entries, eval's and mark's, in arenas indexed by position, so no hash
  table, built-in or hand-written, is read or written per derivation; a list
  may grow to any length (`TestPrecedenceMemoManyEntriesOneNode` puts more
  than 24 on one node). All of it lives on the call, never on the shared
  `Precedence`, so one `Precedence` judges many files at once
  (`TestPrecedenceConcurrentCallsShareNothing`,
  `TestPrecedenceConstrainCallsIndependent`). Cached first-terminal lists are
  shared between parents and never appended into. `TestPrecedenceStateFreeTraps`
  pins each of these on a toy forest, with the empty-right-child exemption
  below. Toy forests pin the branches no other input reaches: a token
  admitting two terminals, of which precedence keeps one
  (`TestPrecedenceMarkFirstFilter`), a pair decided under a parent item at
  dot 0 (`TestPrecedenceLeftParentItemDotZero`), and a forbidden shift at
  rule position 2 (`TestPrecedenceShiftForbiddenPastDotTwo`).
- **The reference.** `(*Forest).ConstrainReference` is the judgement
  `Constrain` made before the state-free evaluator, kept for tests only
  (decision §3.4): it is the fixed point the differential checks compare
  against, verdict and kept set, so production can move without moving what
  it is judged by. The instruments compare `Constrain` against it; the
  production differentials compare the judged chart's forest against it. It judges each derivation in its
  edge context: the parser state the derivation holding it has reached at its
  span's start (the start state at the root), a child's state being its
  parent's advanced over the symbols before it, and the terminal after it,
  memoised in maps keyed by that context. `TestPrecedenceReferenceAgreesWithBison`
  holds it to bison's verdict and grouping on every committed toy sentence, as
  `TestPrecedenceToyReferees` holds `Constrain`. Nothing outside a test calls
  it, and `Constrain` does not call it. **Its known defect:** its `shifts`
  forbids a terminal wherever a reduction the state holds, with that terminal
  in its lookahead, resolves to reduce, even where the state does not shift
  the terminal, so there is no conflict and bison simply reduces. On the toy
  `S: NUM A; A: E PLUS NUM; E: %empty %prec HIGH` (`%left PLUS` below
  `%left HIGH`), `NUM PLUS NUM` is refused by the reference and accepted by
  `Constrain` and by bison 3.8.2, whose state 1 has no shift on `PLUS` and
  reduces `E` by default. `TestPrecedenceReferenceKnownDivergence` pins that
  divergence with bison's answer, and goes red if the reference calls
  `Constrain`. Observed on 423da4dd7: generation over `perly.y`'s grammar,
  instrumented, finds 0 shift keys where the defect applies, and no in-tree or
  perl.git file diverges; so the reference stays unchanged (ruled
  2026-11-24). The pinned toy is the one divergence ruled the reference's;
  any other failing differential check is a Stop reported to perigrin
  (decision §5), with this defect as the first diagnosis to check.
- **Keep.** A reduction with a terminal next that the state could also shift
  survives only where bison's resolution is reduce; a shift survives only
  where, if the state before it shifts that terminal, every reduction it
  holds with that terminal in its LALR(1) lookahead resolves to shift; where
  it does not shift it, bison reduces and the shift is judged where it
  happens (the reference checks it there too: its known defect, above); where the right child is empty
  it reduces before the terminal is read, so that shift is not checked (the
  empty-right-child exemption). So of two derivations of one span the one
  bison builds is kept, and the other is dropped even where the one bison
  builds does not exist (`print $fh []`), except where a forbidden shift
  key's terminal is reached only after a nullable symbol derives the empty
  string (the known limit below), where both are dropped.
- **Forbid.** A `%nonassoc` resolution is an error action and fails both
  sides, adjacent (`1 .. 2 .. 3`) or split by a tighter operator
  (`1 .. 2 + 3 .. 4`). Prefix after prefix is no conflict and is kept
  (`- - 1`, `++ ++ $x`); a prefix and a postfix at one `%nonassoc` level
  (`++$x++`) are refused.
- **Refuse.** A span with no derivation left in its context fails every
  derivation holding it there, and a file whose root has none is refused
  (`Constrain` returns false); the alternatives no surviving derivation uses
  are unlinked from the forest.
- **Rules refused in an action.** `perly.y` refuses a non-chaining
  comparison chain through four rules whose action is `yyerror`
  (`termeqop: termeqop NCEQOP`, perly.y:1466-1487). The tables leave them out,
  so recognition never derives them, but `NewPrecedence` builds their items
  into its automaton and lookaheads, as bison's states hold them: there
  `term: termeqop %prec PREC_LOW` meets the second `<=>` in a conflict the
  shift wins, so `$a <=> $b <=> $c;` keeps no derivation, and neither does a
  chain split by a tighter operator (`$a <=> $b + 1 <=> $c;`).
- **The toy referees.** `offline/referee/toys/build.sh` builds thirteen toys with
  bison (a `%left`/`%right` ladder, `%nonassoc` chains, prefix and postfix
  operators, indirob and indirob after `sort`, two states after one symbol,
  a lookahead narrower than the follow set, lookaheads merged by state and
  passed through nullable symbols, empty rules and an empty rule's reduction
  beating a shift, and all of the operators mixed) and commits every sentence of
  up to five to seven terminals with bison's verdict and grouping
  (`testdata/precedence/toys/`). `TestPrecedenceToyReferees` requires both on
  every one of the 4,395 sentences; `TestPrecedenceConstraintOrderInvariant`
  the same results with Leo off, the cache off and every node's alternatives
  reversed.
- **The perly.y referee.** `TestPrecedenceReferee` judges each of the 1,296
  kept generated sentences' renderings (`testdata/precedence/`, above) with
  the judged recognizer (`recognize.New`) then `forest.Build`, before resolve
  and with no `Constrain`, since bison's token choice stands in for scope
  (design §4.5), and requires bison's verdict and grouping on every one.
  They cover 1,304 of bison's 1,347 resolutions, the `PLUGIN_*` ones among
  them, each rendered as a word of `testdata/libops`'s `My::Ops` under the
  preamble `use My::Ops;` (a sentence's distinct preambles are written once
  each, told apart by their whole text). A token admits a set of terminals
  and bison read one, so the lattice is first narrowed, before recognition,
  to the sentence's own terminals (`foo` is `UNIOPSUB` there, not a
  bareword): each token past the preamble takes its terminal's singleton
  set, by `recognize.SetID`'s id where the committed tables lack it
  (`TestRefereeSingletonSetIdsOutsideCommittedTables`), so a sentence bison
  refuses dies in the chart (`TestPrecedenceRefereeJudgesRecognizer`).
  Lattice narrowing keeps the slipper's zero-width `;` leaves, which no
  verdict or grouping reads (`TestPrecedenceRefereeKeepsSlipperLeaves`), and
  a preamble's reductions are left out of the grouping, which counts
  terminals from `GRAMPROG` at 0. `precedence-disagree`, as the ratchet
  reads it from `chart.CountPrecedence`, is 0 over every kept sentence
  (`TestPrecedenceRefereeAllSentencesAgree`, which logs how many it compared
  of how many it loaded). `TestPrecedenceRefereeDetectsMismatch` shows a
  swapped grouping and a flipped verdict reported, and
  `TestPrecedenceKeepsCorpusAccepted` that `Constrain`, on the no-precedence
  forest, refuses no in-tree file perl and the no-precedence chart accept (the
  Guacamole snippets, `std5k.pl`, `edit5k.pl`), logging how many it kept.
- **The differential checks** compare against `ConstrainReference`, the
  fixed point (decision §3.4), and come in two kinds.
  - **The production differentials** compare production's forest, the
    judged recognizer's over the narrowed lattice (`recognize.New`, or the
    explicit form over a toy's own precedence) then `Build`, with no
    `Constrain`, with `ConstrainReference`'s judgement of the no-precedence
    forest. A strict one requires the same verdict and the same kept
    alternatives on every node reachable from the root. A superset one,
    under the 2026-11-28 ruling (`ForestSuperset`, under "The
    forest-equality differential" below), requires the same verdict and
    every node and alternative the reference keeps, in its order, and counts
    production's extras without failing on them. Two of the six superset
    differentials are here: `TestPrecedenceChainSentencesMatchReference`
    (seed 44), and `TestPrecedenceCorpusMatchesReference` with its perl.git
    twin `TestPrecedencePerlGitMatchesReference`, which pass superset to
    `cmd/ratchet`'s `compareProduction`, log per corpus `extra-files` and
    `extras` beside their other fields, and fail on a missing reference
    alternative or a differing verdict only
    (`TestPrecedenceSupersetReportsMissing`). The rest are strict:
    `TestPrecedenceToyForestsMatchReference`,
    `TestPrecedenceOperatorSentencesMatchReference` (seed 4),
    `TestPrecedenceRefereeMatchesReference` and
    `TestWaypoint2RefusalsMatchReference`.
    Where the judged chart refuses an input they
    compare verdicts alone, the reference refusing too, and log
    `<test name> verdict only: N`. Where production accepts an input that the
    no-precedence chart or `LibraryOperators` refuses, so the reference has
    no forest to judge, the input fails as a difference; it never drops out
    of the count. A toy `prectab.Feasible` refuses has no judged recognizer,
    so `Constrain` and the reference judge copies of its no-precedence forest
    (`TestInfeasibleToysJudgedByConstrain`). The inputs, by package:
    - In `forest`, `TestPrecedenceToyForestsMatchReference` on every toy
      fixture sentence, and the seeded generators of decision §2, rewritten
      from the assessment's harnesses, on each sentence under the empty
      scope, the reference judging the no-precedence forest after
      `LibraryOperators`: `TestPrecedenceOperatorSentencesMatchReference`
      (seed 4: 83 handcrafted sentences and 20,000 random operator
      sentences) and `TestPrecedenceChainSentencesMatchReference` (seed 44:
      15,000 Leo-chain and nullable-wrapped sentences). A generated sentence
      both sides refuse is not counted as compared. Each generator logs
      `sentences=N compared=C refused=R pruned=P` and requires a sentence
      compared, one refused and one pruned; seed 44 also logs
      `extras: inputs=I alternatives=E`, the inputs whose forest holds
      alternatives the reference lacks and how many in all;
      `TestPrecedenceDiffDetectsDifference` shows their shared comparison
      report a dropped alternative and a flipped verdict.
    - In `chart`, `TestPrecedenceRefereeMatchesReference` on every kept
      referee sentence, those bison refuses included: the referee's judged
      forest against `ConstrainReference` on `Build`'s no-precedence forest
      narrowed to the sentence's terminals (`referee.narrowed`), with
      zero-width slipper `;` leaves dropped from both sides; and
      `TestWaypoint2RefusalsMatchReference` on every row of
      `waypoint2Refusals` and `waypoint2ScopeRefusals`, production's forest
      under `forest.Scope{}` against the reference's judgement of the
      no-precedence forest after `LibraryOperators` under the same scope.
    - In `cmd/ratchet`, `TestPrecedenceCorpusMatchesReference` on every file
      of the ratchet's in-tree corpora (T1, Guacamole's `parses` and
      `parsent`, `std5k.pl`, `edit5k.pl`; `T1_CORPUS` overrides T1 as it
      does for the ratchet), perl-refused files included, one file at a
      time, through `compareProduction`: production's forest of the file
      (the judged chart of the lattice narrowed under the pipeline's own
      scope, then `Build`) against `ConstrainReference` on the no-precedence
      chart's forest after `LibraryOperators` under that scope
      (`chartInputs`'s, the loader's, which carries library operators as
      well as imports). A file the judged chart
      refuses is compared by verdict alone and counted in the logged
      verdict-only line. A file the no-precedence chart does not recognize
      is not counted as compared, and one `LibraryOperators` refuses is
      counted as `prelib-refused`, not compared; either still fails the test
      where production accepts it. It logs per corpus `corpus=NAME
      compared=C prelib-refused=L precedence-refused=R pruned=P
      perl-refused-compared=Q`, fails on a corpus that contributes no
      compared file, and runs in `go test ./...`;
      `TestPrecedencePerlGitMatchesReference` runs the same comparison over
      perl.git `t/` ("The perl.git precedence checks", above).
  - **The instruments** compare `Constrain` itself with `ConstrainReference`
    on independent forests made from one before either judges: `forest`'s
    `judgeBoth` judges two copies, and `cmd/ratchet`'s `comparePrecedence`
    judges one copy with `Constrain` and the original with the reference.
    Each requires the same verdict and the same kept alternatives on every
    node, and counts an input pruned only where the reference dropped an
    alternative of a node reachable from the root (both judgements drop
    every alternative of an unreachable node). `judgeBoth` judges the toys
    `prectab.Feasible` refuses and the toy forests that pin the evaluator's
    branches (`TestPrecedenceStateFreeTraps`, `TestPrecedenceMarkFirstFilter`
    and the others below); `comparePrecedence` honours a scope with library
    operators (`TestComparePrecedenceUsesScope`).
    `TestPrecedenceHarnessesDoNotAlias`, in each package, shows the
    instrument report an over-pruning judgement through the harness itself,
    so neither compares a copy with itself.
- **What a difference means** (perigrin, 2026-11-28). The arbiter of a
  parse is perl's own parse of the source, not recursive descent's CST and
  not V1's forest. A forest or CST that differs from either is not by that
  fact a defect: it is investigated, and accepted when it agrees with perl
  at least as well, measured where the oracle compares
  (`oracle-exact-chart`, `oracle-wrong`, and the accept or refuse keys
  against perl). A change that claims to be more accurate where the oracle
  does not compare adds an oracle case or a test against perl that shows
  it. Perl commits to one parse and the chart keeps a forest, so a reading
  perl would not make is not a defect: the rule is that perl's own parse is
  among the chart's readings. How many readings there are is a cost, not a
  correctness rule, tracked by `readings-collapsed`, the statements above
  2^10 readings, and `readings-total`, every statement's readings summed,
  which is where the extra readings the prune leaves show (633,017 before
  it, 633,019 after). A milestone whose decision makes forest equality its
  stop is bound by it within that milestone, as V2's §7 bound
  chart-perly-w4. The prune decision makes no such stop, and it retires
  V2's forest-equality goal and anti-goal for the chart as it stands (the
  opening of this README), which is why six differentials are superset
  checks (below).
- **The forest-equality differential** (`forest/equality.go`, the V2
  decision's §5). `ForestDiff` compares a candidate's forest with V1's:
  accept or refuse, the set of nodes reachable from the root, and each
  reachable node's kept alternatives in order. Nodes are matched by what
  they derive (symbol, rule position and span), never by index, so a
  renumbered forest compares equal and a node unreachable from the root is
  not compared. Two distinct reachable nodes sharing a key are a difference
  (`TestForestDiffDuplicateKey`), never one overwriting the other.
  `ForestSuperset`, beside it, is the superset check of the 2026-11-28
  ruling: the same verdict, every node reachable in V1's forest reachable
  in the candidate's, and each such node's V1 alternatives present there in
  V1's relative order, each matched to its own candidate alternative. So
  every V1 reading is a reading of the candidate. It counts, and never
  fails on, the candidate's reachable alternatives V1 lacks, an extra
  node's included.
  - **The six superset differentials**, converted under the 2026-11-28
    ruling "Superset + perl present" because the prune leaves extra
    alternatives (the prune decision §5): in `forest`,
    `TestForestEqualityGeneratedSentences` (seeds 4 and 44),
    `TestForestEqualityJudgedRecognizer` (the toys and both seeds) and
    `TestPrecedenceChainSentencesMatchReference` (seed 44, against
    `ConstrainReference`); in `cmd/ratchet`, `TestForestEqualityCorpus`,
    `TestForestEqualityCorpusJudgedRecognizer` and
    `TestPrecedenceCorpusMatchesReference` (against `ConstrainReference`).
    Two have perl.git twins under `make chart-precedence-reference`, run the
    same way: `TestForestEqualityPerlGit` of `TestForestEqualityCorpus`, and
    `TestPrecedencePerlGitMatchesReference` of
    `TestPrecedenceCorpusMatchesReference`. Each logs, per seed, toy or
    corpus, how many inputs carry extras and how many in all.
  - **The strict ones**, on `ForestDiff` or the same comparison: the reduce
    side's `TestForestEqualityReduceSide` and
    `TestForestEqualityCorpusReduceSide`, `TestForestEqualityToys`,
    `TestForestEqualityWaypoint2`, `TestForestEqualityRefereeSentences`,
    `TestForestEqualityUnionShortcut`, and the strict production
    differentials ("The differential checks", above).
  - **Perl's reading survives** is checked in two places. Per input, every
    superset differential requires every V1 alternative: V1's forest is
    bison's judgement of `perly.y`, the grammar perl parses by, so perl's
    reading is among V1's, and a candidate that lost it would lack a V1
    alternative. At the ratchet, the oracle answer keys
    grade the chart against perl's committed facts and labels
    (`oracle-wrong`, `oracle-exact-chart` and the accept or refuse keys),
    and the prune's verdict reading found all 27 answer keys unmoved.
  - **The V1 side** (`V1Forest`, `V1ToyForest`) is the old pipeline: the
    recognizer `V1Recognizer` builds, through the explicit no-precedence
    constructor `recognize.NewNoPrecedence`, never `recognize.New`
    (`TestJudgedRecognizerIsExplicit`), then `Build`, `LibraryOperators` (for
    a source) and `Constrain`.
  - **The candidate** (`CandidateForest`, `CandidateToyForest`) is
    production's forest before resolve: the judged chart of the narrowed
    lattice, then `Build`, which never enters `Constrain`
    (`TestForestEqualityCandidateNeverConstrains`), except for a toy
    `prectab.Feasible` refuses, judged by `Constrain` over the no-precedence
    forest. Each is a variable, so a test can swap in another. The candidate
    narrows the lattice before recognition where V1 prunes the built
    forest, and the two agree on every input the differentials load.
  - **Its own checks.** `TestForestEqualityDetectsPerturbation` shows a
    dropped alternative, reordered alternatives, an added and a removed
    reachable node, a flipped verdict and a changed rule position each
    reported, and a renumbered forest, a change to an unreachable node and
    two refusals not reported. `ForestSuperset`'s own tests do the same
    for it: a dropped, unreachable or reordered V1 alternative and a
    differing verdict, nil forests included, are reported
    (`TestForestSupersetReportsMissingAlternative`,
    `TestForestSupersetReportsReorderedAlternatives`,
    `TestForestSupersetVerdicts`), an extra never masks a missing one
    (`TestForestSupersetExtraDoesNotMaskMissing`), a duplicate never stands
    in for one (`TestForestSupersetDuplicateDoesNotSubstitute`), the check
    is directional (`TestForestSupersetIsDirectional`), extras are counted
    (`TestForestSupersetCountsExtraAlternative`), and a differential
    converted to it reports a real seed sentence with one alternative
    dropped (`TestForestSupersetDifferentialCatchesDroppedAlternative`).
    The ratchet's corpus loop is held the same way
    (`TestForestSupersetCorpusReportsMissing`,
    `TestForestSupersetCorpusExtraDoesNotMaskMissing`,
    `TestForestSupersetCorpusReportsVerdictDifference`), and its reduce side
    stays strict (`TestForestEqualityCorpusReduceSideStaysStrict`).
    `TestForestEqualityV1SideRecognizesPrecedenceRefusals` shows the V1
    side's chart accept `print $fh [];`, `$a <=> $b <=> $c;` and
    `1 .. 2 .. 3;` and its `Constrain` refuse each, and
    `TestForestEqualityV1SideRunsOldPipeline` that the V1 side enters its
    own `Constrain` and `LibraryOperators` once per input.
    `TestForestEqualityHarnessesUseCandidate` shows the candidates never
    enter the V1 side's stages, and that the loops report a swapped-in
    candidate that refuses everything, as
    `TestForestEqualityRefereeReportsADifferingCandidate` does for the
    referee loop, so none compares V1 with itself.
  - **Its inputs.** The toys (`TestForestEqualityToys`), the seed-4 and
    seed-44 generated sentences (`TestForestEqualityGeneratedSentences`),
    and a constructed input on which V1 keeps one node's alternatives under
    two contexts with two different non-empty sets, the union `Constrain`'s
    `shortcut:` takes (`TestForestEqualityUnionShortcut`). Every waypoint2
    row (`TestForestEqualityWaypoint2`, V1's §5 pipeline, in package
    `chart`), and every referee sentence
    (`TestForestEqualityRefereeSentences`), where V1's path is the
    referee's own: V1's recognizer, `Build`, `narrow`, `Constrain`, with no
    `LibraryOperators` (`TestForestEqualityRefereePathOmitsLibraryOperators`),
    and the candidate is the referee's judged forest, which never enters
    `Constrain` (`TestForestEqualityRefereeCandidateNeverConstrains`). The
    referee comparison drops zero-width slipper `;` leaves from both sides
    and nothing else
    (`TestForestEqualityRefereeIgnoresOnlyZeroWidthSlipperLeaves`). The toy,
    generated-sentence, waypoint2 and referee differentials each log how
    many inputs they compared of how many they loaded. The ratchet's
    in-tree corpora get the same comparison, `TestForestEqualityCorpus` in
    `cmd/ratchet`: each file's candidate forest against V1's under the
    file's own scope (`TestForestEqualityCorpusUsesFileScope` for the
    loop's handing of it to both sides,
    `TestForestEqualityFileScopeIsThePipelines` for its derivation), logging
    `compared N of N files` and failing below 1,800 files or on any file left
    uncompared; a candidate that differs is reported
    (`TestForestEqualityCorpusReportsDifference`). `TestForestEqualityCorpus`
    runs `compareForests` in superset mode, a parameter each test chooses,
    logging how many files carry extras and how many extras in all
    (`TestForestSupersetCorpusReportsMissing`).
    `TestForestEqualityPerlGit` runs it, in superset mode, over perl.git `t/`
    under `make chart-precedence-reference`. In a strict differential any
    difference from V1 fails the test; in a superset one, a missing or
    reordered V1 node or alternative, or a differing verdict, does, and an
    extra alternative is a cost, counted. Either failure is reported to
    perigrin, never tuned away; V2's §7 stop on any forest difference no
    longer binds ("What a difference means").

Known limits, measured on `perly.y`: none in the parser states or their
lookaheads, which are bison's (each reduction's LALR(1) lookahead is
propagated over the LR(0) automaton to a fixed point, and on every toy equals
bison's report state for state; the follow set, used before gate pass 2,
refused `Y W T Z` in the `follow` toy, where bison has no conflict).

An alternative kept in one context is kept in all. This is a property of the
shared-node forest, not of one judgement: a node is one node whatever context
reaches it, so it holds the union of the alternatives its contexts keep. It is
the `shortcut:` on `Constrain`, unchanged by the state-free evaluator, whose
contexts are its keys as the reference's are parser states, and it holds for
V2's production forest as it does for `Constrain`, since the forest-equality
differential requires the two equal on the input built to take that union
(`TestForestEqualityUnionShortcut`). It leaves the verdict exact and can only
add a derivation to what a later reader enumerates; on the 1,296 sentences it
adds none (each keeps one grouping). `Build` keeps the alternatives of a
context whose parent chain dies, which V1 never reaches, as counted extras
beside V1's (`TestBuildKeepsAlternativeOfDeadContext`).

The refused rules leave the tables' FIRST sets and nullability as they are
(the `shortcut:` in `NewPrecedence`), exact because each of the four begins
with its own left-hand side, which derives no empty string
(`TestPrecedenceRefusedRulesLeftRecursive`; a nullable `A` in `A: A X` would
add FIRST(X) to FIRST(A)). `optlistexpr: empty %prec PREC_LOW`
(perly.y:1787), the one nullable rule with a precedence, is in the automaton
as written: no bison resolution names it (ruled 2026-11-14, no guard added).

A shift key is judged in the state before the rule-position item's symbol,
so a terminal reached there only after a nullable symbol derives the empty
string is judged as shifted in that state, where bison reduces the empty
rule first and shifts it in a later one. Where that state also shifts the
terminal through another item and a reduction beats the shift, the key is
recorded as forbidden and both `Constrain` and `ConstrainReference` refuse
what bison accepts: on the toy `S: TA V | TA K2; V: TC P; K2: TC X F TH;
P: X Y; Y: E F; E: %empty %prec HIGH; X: TX` (`%left F` below `%left HIGH`),
`TA TC TX F`, which bison 3.8.2 accepts by reducing `E` in its state 9.
Because the two judgements agree, no differential check can see it.
`TestPrecedenceNullableShiftKnownLimit` pins it against bison's answer, and
`TestPrecedenceNullableShiftLimitAbsent` counts the keys of its shape,
nullable chains of any length included: 0 on `perly.y`, and at least one on
the toy. Fixing it changes what precedence decides, which decision §6 puts
outside V1, so it is a follow-up (the `shortcut:` at the shift-side loop in
`stateFree`; ruled 2026-11-24).
The toy trips a feasibility counter (below), so it has no judged recognizer
and stays judged by `Constrain`.

### Feasibility

The judged recognizer rests on assumptions about the grammar that the V2
decision's §3 states as counters, each 0 where the recognizer can judge a
grammar's precedence. Design §5 pins them as tests over the committed tables
(`forest/feasibility_test.go`, counting through `prectab.Feasible`), so a
grammar change that breaks an assumption fails a test, and production applies
them as a refusal.

- **The counters.** Each reads 0 on `perly.y`, logs its count over its
  denominator, and counts every synthetic case built to trigger it:
  1. rule-reduce conflicts (`TestFeasibilityRuleReduceConflicts`);
  2. parent conflicts (`TestFeasibilityParentConflicts`);
  3. context conflicts (`TestFeasibilityContextConflicts`, three checks as
     subtests `a`, `b` and `c`);
  4. forbidden shifts whose terminal is not the rule-position item's own
     next terminal (`TestFeasibilityShiftsOwnNextTerminal`, 674 forbidden
     triples; the toys `emptyred`, `nullableShift` and
     `TestPrecedenceMarkFirstFilter`'s each count);
  5. all-nullable rules with a non-allow reduce verdict
     (`TestFeasibilityAllNullableRulesAllow`, 13 empty and 16 non-empty
     rules; toy `empty` counts);
  6. core items of one state, under one context, scanning one terminal with
     different shift verdicts, where a dot-0 item V1 never checks counts as
     allowed (`TestFeasibilityCoreItemsShiftAgree`; toy `scancollide`
     counts).
- **The closing terminals.** `;`, `}` and EOF carry no precedence level
  (`TestFeasibilityClosingTerminalsHaveNoLevel`), which is why the
  recognizer's closing sets, which add `;`, agree with V1's slipper
  judgement. The level lookup it reads cannot report no level for a
  terminal it failed to find: a name that is no terminal is an error, and
  `ADDOP` reads its level (`TestFeasibilityTerminalLevelLookupControl`).
- **The refusal.** `prectab.Feasible` is the six counters as one refusal
  over a grammar's tables, naming each counter that is not 0, and
  `recognize.NewJudged` applies it before judging: a grammar it refuses has
  no judged recognizer, and `forest.Parse` refuses every file with its error
  (`TestJudgedRecognizerRefusesInfeasibleGrammar`,
  `TestParseRefusesInfeasibleGrammar`). `NewPrecedence` does not call it, so
  the toys that fail it still load and `Constrain` still judges them
  (`TestFeasibleRefusesFailingToys`). Such a grammar has no judged chart to
  read `Expected` from, and on its no-precedence chart `Expected` is V1's at
  every node (`TestExpectedOnInfeasibleGrammarIsNoPrecedence`).
- **The narrowed mixed-set lister.** `TestFeasibilityNarrowedMixedSets`
  lists the terminal sets, `;` added beside `}`, holding two terminals of
  some rule's FOLLOW(LHS) with different reduce verdicts. There are 63 of
  the 1,878 un-narrowed sets, and narrowed to at most one `PLUGIN_*`
  reading, as production narrows, exactly one: set 1624 (1626 when the
  set-1626 observers were named),
  `{HASHBRACK, PERLY_BRACE_OPEN}`, for `indirob ::= scalar`. On such a set
  the reduce side would keep a completion one of its terminals forbids.
- **The set-1626 observers.** A table cannot say whether an input reaches a
  set, so `TestSet1626NeverReachedCorpus` (`cmd/ratchet`, in `make test`)
  counts the tokens carrying set 1626 where the chart holds
  `indirob ::= scalar` completed, over every in-tree corpus file and the
  constructed inputs in `cmd/ratchet/testdata/set1626-inputs.txt`, and
  requires 0; `TestSet1626ObserverCountsAnOccurringPair` shows the same
  count non-zero for a pair the corpus does reach, and
  `TestSet1626NeverReachedPerlGit` makes the observation over perl.git `t/`
  (`make chart-precedence-reference`). Reaching set 1626 is a design §7
  stop. The lexer cannot reach it: a scalar ends in a Variable or a cast
  block's `}` (`internal/lexer` emits a DerefSigil only before `{` or `$`),
  and HASHBRACK's class excludes both as the token before its `{`, so the
  `{` after a scalar is `{PERLY_BRACE_OPEN}` alone. Each constructed input
  therefore carries set 1626 one or two tokens after a completion (a word,
  or a glob's `*` and name, between), which the test requires and logs per
  input. The claim that set 1626 is never reached holds on linear lattices,
  the only kind production builds: up-front lexing makes them
  (`lex.Linear`), and `Build` refuses any other
  (`TestForestLinearLatticesOnly`); a branching lattice, which interleaved
  lexing would make, is outside it.

## The precedence tables: `prectab`

Package `prectab` holds a grammar's precedence tables, which the recognizer
judges by and the forest's referees read. They moved out of `forest` for the
V2 decision, so that `recognize` can import them; `prectab` imports only
`grammar`.

- **The tables.** `Precedence` is a grammar's precedence declarations read
  bison's way, each terminal's and each rule's level and each level's
  associativity, with bison's LR(0) parser states and LALR(1) lookaheads and
  the state-free tables generated from them. `NewPrecedence(tab, levels,
  rulePrec, refused)` builds it from the grammar alone, and "The precedence
  constraint" above describes the states, the state-free tables and the
  generation guard. `ParsePrecedence(tab)` is the committed grammar's
  `Precedence` over a tables value, built once per value through
  `grammar.Derived`, and an error where the tables are not the committed
  grammar's. `recognize.New` derives its precedence through it, and the
  forest's referees judge with it.
- **The item mapping.** The recognizer's items are the tables' core items,
  and the state-free tables are keyed by the automaton's items.
  `Precedence.Item` maps each of the tables' 1,212 core items to the
  automaton item of its rule with its dot; the automaton's other 12 items
  are the four refused rules', which the tables leave out
  (`TestPrectabItemMapping`, which matches rules by their symbols, not their
  ids).
- **`Feasible`** is the V2 decision's six §3 counters over a `Precedence`'s
  tables, with an error naming each that is not 0: the refusal
  `recognize.NewJudged` applies before judging ("Feasibility", under the
  precedence constraint). The counters' building blocks are exported beside
  it for the tests that count them one by one.
- **The context table.** `PredictionContexts` is the context each predictor
  gives the item it predicts, computed once per grammar: the start state's
  item at node 0, and for each kernel state with a predicted state, the
  canonical spine top its predicted rules begin under, or `none`. A
  predictor's rules all take its one canonical top that is not `none`; `do`,
  `UNIOP` and `my \` begin some rules under `none` beside it, and taking the
  real top is exact. Feasible's context counter b is 0 on any grammar the
  recognizer judges, so there is at most one such top. At predictor granularity
  the V2 decision's §4.3 collapse, of a top that forbids no reachable shift
  to `none`, adds nothing to §4.2's choice: a canonical top forbids shifts
  only in rules predicted from it, which lie in its own predictor's region.
  `TestContextCollapseTable` checks the table against a brute-force search
  over every terminal: on `perly.y` each predictor's context is its top
  exactly where that top forbids a shift some item reachable at its origin
  makes, and `none` otherwise. Every item reached from a predicted item
  inherits its context, so this table is every context an item can carry.
- **The slipper's `;`.** `TestSlipperSemicolonReduceNeverForbidden` and
  `TestSlipperSemicolonShiftNeverForbidden` hold that no reduction before
  `;` and no shift of it has a forbidding verdict in the tables, which is
  why nothing judges the zero-width `;` the slipper inserts.

## The generated tables: `make chart-tables`

`make chart-tables` runs `grammar/cmd/gen`, which builds the tables
(`grammar.BuildTables`) of the grammar generated from `CORE.tpm` and writes them to
`grammar/testdata/tables/`, with the token table compiled from the
grammar's token classes (`tokens.txt`). The ratchet's `tables-drift` holds
every one of them to what the generator writes. A grammar with no rule is
refused, as any other inconsistency is.

**The committed derivation** (M1a amendment
`docs/plans/2026-12-08-chart-m1a-tpm-grammar-amendment.md` §2.2). Beside the
tables `make chart-tables` writes `grammar/testdata/tables/derivation.json`:
perly's token classes before `finishClasses` derives the rest from them, its
levels, each rule's `%prec` and the rules refused by precedence, every one
keyed by terminal or rule name, never by symbol id, since ids shift when a rule
is added and the `.tpm` grammar adds rules. The LR(0) tables hold the classes
only compiled into terminal-id sets and none of the rest. `grammar.Committed`
is perly.go's rules with the committed derivation, embedded at build
(`grammar.CommittedDerivation`), and so is the `.tpm` reader's grammar: reading
a `.tpm` file never calls the generator that derives the classes and precedence
from `CORE.tpm`, at build time or at run time. A missing, empty, truncated or
corrupt derivation fails its load naming the file and is never regenerated in
its place; a lost one comes back from git history.

This is a bootstrap, one build behind. `make chart-tables` reads `CORE.tpm`
with the committed derivation, derives, and writes; `tpm.FixedPoint` also
requires that reading `CORE.tpm` with what it derived yields the same facts,
and so the same derivation. A `CORE.tpm` edit whose effect on its own reading
has not settled fails it, naming the levels it moved, and no level is guessed.
`TestCommittedDerivationFixedPoint`, which `-short` does not skip, holds the
committed derivation to that fixed point in `make test`. A `CORE.tpm` the
committed derivation cannot read makes `make chart-tables` write nothing and
exit 1, so such an edit is staged in two commits: first what the committed
derivation reads, regenerated and committed, then the edit that needs it.

**Embedded at build** (M1a §4.3; amendment §2.3). Start-up loads data and
computes nothing from the grammar. Beside the tables `make chart-tables`
writes what start-up loads in their place, each file `encoding/gob`, deflated,
under the SHA-256 of what follows it: `tables.gob`, the tables `grammar.Generate` builds, its
token table among them (`grammar.EncodeTables`); `judged.gob`, what
`recognize.New` derives from them on its first call, the grammar-only tables,
perly.y's precedence over them (`prectab.NewPrecedence`) and the judgement read
from it (`recognize.EncodeJudged`); and `tpm-tables.gob` and `tpm-judged.gob`,
the same two for the `.tpm` grammar (`tpm.EmbeddedFiles`). `grammar` embeds
them with `go:embed`. `recognize.Embedded` is the chart's entry point, which the
ratchet reads its tables from: it loads perly's two, once per process, and
`recognize.New` over what it returns derives nothing, so neither
`grammar.Generate` nor the derivation runs (`TestStartupComputesNothingFromGrammar`).
The `.tpm` reader loads its two and the committed derivation, and builds nothing
from either grammar: no `BuildTables`, no `prectab.NewPrecedence`, no generator
(`TestTPMStartupComputesNothingFromGrammar`). A missing, truncated or corrupt
file fails its load, naming the file, and nothing is generated or built in its
place (`TestEmbeddedLoadRejectsCorruptData`, `TestEmbeddedTPMLoadRejectsCorruptData`).
The ratchet's `tables-drift` reads only the text tables, so the drift check is
in `make test`, and `-short` does not skip it: `TestEmbeddedTablesMatchBuild`,
`TestEmbeddedDerivationMatchBuild` and `TestEmbeddedTPMGrammarMatchBuild` load
each file and hold it to a fresh build, written again by the test's own process,
since gob numbers a type in the order a process first writes it. A change to
`CORE.tpm` or to the chart's grammar therefore needs `make chart-tables`, or
`make test` fails. Loading perly's two is bounded at 40 ms
(`TestEmbeddedLoadWithinBudget`).

The generator refuses an inconsistent grammar (`grammar/refuse.go`, spec §5.2):
it prints every offence to stderr, writes no table, leaves those already there
as they were and exits 1. The offences are a rule without a citation, or one
outside the reference list (`testdata/perly/alternatives.txt`); a class literal
the lexer does not lex to the class's kind and text, between two terms or from
a statement's start through `lexer.Checkpoints` and `lexer.Resume`; a class
naming a terminal no rule uses, or a nonterminal; a terminal no class admits, but the seven `GRAM*` start selectors, `PLUGEXPR`
and `PLUGSTMT`; an unreachable or unproductive nonterminal; and a precedence
token no rule and no `%prec` uses. `TestCommittedGrammarConsistent` holds the
committed grammar to them. Token classes are declared by
terminal name, the grammar's own in `grammar/perly.go`, one slot per lexed token as "The grammar" above states, and
the builtins' and operators' derived from `CORE.tpm`, and resolved to ids
at generation (`Grammar.ResolveClasses`), so a rule added elsewhere does not
move a class off its terminal. The output depends only on the grammar's rule order, never on map iteration or the clock,
so regenerating it is byte-identical (§10).

**The tables come from `CORE.tpm`** (M1a §5.3). The operator classes, builtin
classes and precedence levels are derived from `CORE.tpm`
(`tpm.GrammarLevels` reads its order, each operator with the class and
associativity it states, and `tpm.GrammarBuiltins` each sub's shape and whether
its every signature takes a block first; `grammar.DeriveFromCORE` derives).
`perly.go` keeps no hand-kept operator class, builtin class or precedence table:
what is left there is the grammar's keywords (`do`, `goto`, `dump`, `catch` and
`method` among them, whose `CORE.tpm` stubs derive nothing) and the precedence
tokens `CORE.tpm` does not declare (`TestNoHandKeptClassBesideCORE`).
No spelling is read but the 13 names of one binding table, `boundTerminals` in
`perly.go`, below. An infix
operator's terminal is its class's (`ADDOP` for `ADD`), or the non-chaining one
of its level's class (`NCEQOP`, `NCRELOP`) where it states `nonassoc` in a level
that chains; a prefix or postfix operator's comes from its fixity and its level:
`UNIOP` at the named-unary level, `PREINC` and `POSTINC` at a nonassoc level,
`NOTOP` at a right one. A builtin's terminal comes from its shape: `FUNC0` for a
niladic sub, `UNIOP` for a unary one and `LSTOP` for a list one, with `FUNC1`
and `FUNC` where a `(` follows (the `(` the token model gives after its name,
sort's included), and `BLKLSTOP` alone for one whose every signature takes a
`\&block` first (`any`, `all`); a word a keyword class reads takes none, unless
that class is limited to a next token, which the builtin class then excludes
(`continue`'s `{`); and a prefix word operator before `(` is `FUNC1` (`not`).
perly.y's terminals that differ from their level-mates
only in the op perl builds, `DORDOR`, `PREDEC`, `POSTDEC` and the prefix
`PERLY_MINUS`, `PERLY_PLUS`, `PERLY_EXCLAMATION_MARK`, `PERLY_TILDE` and
`REFGEN`, are bound by name to their `CORE.tpm` operator in `perly.go`
(`boundTerminals`; perigrin, "Bind by name in perly.go (Recommended)"). Two
builtin facts `CORE.tpm` cannot state are bound there too, to their `sub`:
`__FILE__`, `__LINE__`, `__PACKAGE__` and `__SUB__` are `FUNC0OP` (toke.c's
`FUN0OP`), and `return` is `LSTOP` alone, before `(` as anywhere (toke.c's
`OLDLOP`) (perigrin, "Bind 5 names in perly.go (Recommended)"). A binding naming
an operator, fixity or sub `CORE.tpm` does not declare is refused
(`TestBoundTerminalsNameCOREOperators`). The precedence tokens `CORE.tpm` does
not declare (`?:`, the list-operator and named-unary levels, `PREC_LOW`,
`UMINUS`, `KW_REQUIRE`, `PLUGIN_LOW_OP`, `PLUGIN_REL_OP`, `PLUGIN_HIGH_OP`) are
anchored in `perly.go` by a named `CORE.tpm` operator (`undeclaredPrecedence`),
never by a level number, and a library operator's other `PLUGIN_*` terminals
join the level of their class. `TestGeneratedTablesMatchCommitted` holds the
tables generated from `CORE.tpm` to `grammar/testdata/tables/` byte for byte,
apart from the lines `grammar/testdata/generated-differences.txt` lists, each
with perl 5.42.0's reason. The sync test reports, against the reviewed
`grammar/testdata/sync-differences.txt`, every operator whose perly.y terminal
or level differs from the derivation (`TestCORESyncWithPerly`) and every
expression at a pair of adjacent levels that perl 5.42.0 groups or refuses
otherwise than `CORE.tpm`'s order predicts (`TestCORESyncWithPerl`, over
`grammar/testdata/perl-levels.txt`, captured by `offline/perl-levels.sh`). An
unlisted difference fails it, and so does a listed one it no longer reports
(`TestCORESyncDifferencesNoStaleEntries`). Its perly.y side is an oracle kept as
test data, not the committed grammar, which is generated from `CORE.tpm` and would
compare `CORE.tpm` with itself (perigrin, "Keep perly.y oracle as test data
(Recommended)"): perly.y's 32 precedence declarations, read from perly.y itself
(perly.y:150-182 at 94e50866), in `grammar/testdata/perly/precedence.txt`, which
`TestPrecedenceCitations` holds to its perly.y lines, and each spelling's terminals
as `perly.go`'s lists held them before the swap (toke.c's facts, which have no other
record here), in `operator-terminals.txt`; both recorded by `offline/perly-oracle.sh`.
`TestPerlyOracleMatchesHandKeptLists` held the terminals equal to those lists while
the lists existed.

The tables are the split LR(0) automaton with nullable closure, Aycock and
Horspool's ε-DFA:

- A sequence rule is expanded first: `X ::= Y*` becomes `X ::=` and
  `X ::= X Y`, and `X ::= Y+` becomes `X ::= Y` and `X ::= X Y`.
- A **kernel** state holds the items a transition reached. A **predicted**
  state holds the items a kernel state predicts. Both are closed under dot
  advancement past nullable symbols.
- An Earley item's origin is its kernel's origin in a kernel state, and the
  current position in a predicted state.
- **The start state is state 0**, the start symbol's predicted state. The
  grammar has no augmented start rule, so the recognizer **accepts** when the
  last Earley set holds a complete item of one of the start symbol's rules
  whose origin is 0, meaning the item's rule appears in the reduce list of a
  state in that set.

Every line is space-separated numbers and names:

- **`symbols.txt`**: `<id> <kind> <name>`, where kind is `terminal`,
  `nonterminal` or `nullable` (a nonterminal that derives the empty string).
  The nonterminals come first, in order of their first rule, then the
  terminals in name order.
- **`rules.txt`**: `<id> <LHS> ::= <RHS>`, with sequences expanded. An empty
  RHS is an empty alternative.
- **`items.txt`**: `<id> <rule> <dot>`, the integer core items, rule by rule
  and dot by dot.
- **`states.txt`**: `start <symbol>`, then one line per state:
  `<id> kernel|predicted <ε-state> items <item ids> reduce <rule ids>`. The
  ε-state is a kernel state's predicted state, or `-1`. The reduce list holds
  the rules of the state's complete items.
- **`transitions.txt`**: one line per state, `<id> <symbol>:<target> ...`,
  in symbol order. The target is always a kernel state.
- **`expected.txt`**: one line per state, `<id> <terminal ids>`, the
  terminals after a dot in the state's items, in symbol order.
- **`leo.txt`**: one line per Leo item, `<id> <item>`. A Leo item is a
  state's one item awaiting some nonterminal B, with B its rule's last
  symbol and deriving the rule's own LHS at its right edge (`S ::= A . S`).
  Other items in the state do not matter, so `S ::= A . S` is a Leo item
  beside `S ::= A .`. The right edge reaches past trailing nullables, but an
  item with anything after B is not a Leo item: what follows B could still
  read a token, and the memo skips the item that would read it. This is
  necessary, not sufficient: the recognizer also requires the whole Earley
  set to hold one item awaiting B.

- **`tokens.txt`**: the compiled token table (`TokenTable.Text`). First
  `set <id> <terminal ids>`, one line per terminal set, set 0 the empty set;
  then the table's nodes, children before parents, each shared node once:
  `node <n> leaf set <id>`, or `node <n> part <part> otherwise <n>` followed
  by one `  <value> -> <n>` line per value that leads elsewhere. A part is
  0 kind, 1 text, 2 `OpensBlock`, 3 `TermFollows`, 4 prefix, 5–7 the
  classes of the second and first previous and the next token, 8 whether a
  sub's name follows, 9 `Global`, 10 `LineColon` and 11 `Blanks`; a text is
  printed quoted and a neighbour class as its fields. Last, `root <n>`.

These are separate files so that `states.txt` stays under the
check-added-large-files limit.
