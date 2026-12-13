# Round 2, participant C (codebase lens): chart-consumer-api

**Revision read:** `docs/plans/2026-12-13-chart-consumer-api-design.md` at `4e6aca8f`. The worktree is at `3a41beef`, which adds only `ledger.md`; `git diff 4e6aca8f HEAD` touches no other file. I read the subject first, then `r2-diff.patch`, then the ledger. Code was read at the worktree, whose `internal/` matches origin/pu.

**Recommendation: modify.** The fixes for C1 to C4 landed, and I release all four. The edits introduced one new false claim (N1). I promote two residual rows, A10 and P8, on codebase grounds. All three are one-sentence fixes, and none touches a ruling.

**Bias declared.** I set the bars for C1 to C4, so I am inclined to find them met. For each one below I first say what else the fix would have had to change, and then check that too.

## My round 1 findings

### C1 (editor path): released
- **What the fix had to change.** Three things:
  - The A row must say what the diff compares and what `Reanalyze` walks.
  - §8's "Reanalyze walks the CST" must go.
  - Anything that relied on the editor keeping only a CST must still hold.
- **What landed.**
  - The A row now says damage is found "by diffing the previous parse against the new one, before inference, as they are today", and that `Reanalyze` walks the damaged subs on the new forest and reuses the previous analysis for the rest.
  - §8 now says the CST "is not what the editor's diff compares".
- **Checked against the code.** This is today's shape. `damageFromTreeDiff` runs over the two full parses before inference (`internal/psc/incremental_analyze.go:30-50, 76-108`). Because `parse.IncrementalRepair` defaults to false, the tree-diff path is the one production takes. A declaration change already forces `Full` (`ClassB`), which also covers the case where a reading choice in an undamaged sub depends on a declaration made earlier in compile order.
- **What the fix leaves behind** (residual, N3 below). The editor must now keep the previous *forest* between keystrokes as well as the analysis. Two passages relied on the old picture: §5.1's "the editor keeps one [a CST] between keystrokes", and §8's reason for two types, "The CST's ability to outlive its forest". The editor no longer shows that ability; only the optional incremental reparse would. The two passages don't contradict each other, but the stated reason for option 3 is now weaker. Option 3 was perigrin's ruling, so this goes to him and is not a defect.

### C2 (hint and export scope): released
- **What the fix had to change.** Split hints from exports. Drop the file-wide claim. Stop the lexer from consulting the loader for subs. Correct the A row and §9 if either still said "imports" for the lexer.
- **What landed.** §5.2a has a new bullet that separates the two.
  - Hints are lexical, to the end of the enclosing block. That is what `lex.go:136-189` does today with its `scopes` stack.
  - Exports are package-scoped, "by position and package through the loader's declarations". That is what `load.Decl.Pos` and `resolve.go:358-394` do today.
  - M1a's branching and fix-up is named and exists (`internal/chart/branching.go`; m1a design §4.2, line 68).
  - The file-wide claim is gone.
  - §9 now says "hint tags".
- **Checked against perl.** I re-ran the perl claim: on perl 5.42.0, `perl -MO=Deparse -e '{ use List::Util qw(max); } max 1,2'` prints `&max(1, 2);`. The claim holds.
- **Wording I let pass.** The A row still says "§5.2a's import tags, applied by the lexer". §5.2a itself now confines the lexer to hint tags, so I read the row through it.

### C3 (G1 floor): released
- **What the fix had to change.** Both G1 and §8's matching line.
- **What landed.** Both changed. The floor is now the chart's own figure at acceptance, "8,524 on the baseline today". That matches `internal/chart/testdata/ratchet/baseline.txt:41` (`oracle-exact-chart 8524`).
- **Note.** `checkpoint3.txt:39` records 8,538, but it is a checkpoint, not the baseline, so the text is correct as written.
- **A new G1 clause, from A8/P3.** It grades `infer`'s kept reading at multi-reading oracle sites. The ratchet already grades such sites as `wider` (README line 691: `exact / wider / wrong / no-answer`). `SubjectFacts` marks them `Unresolved` (`forest/facts.go:214-220`). So the clause can be built. It does mean the ratchet's subject must run `infer`, which makes a chart command depend on `infer`; that is A's refinement to work out. The anti-goal "`oracle-wrong` above 0 at any point" now applies to `infer`'s choices as well, so A cannot pass G1 until `infer` is graded. That is the intended effect.

### C4 (§2 false claims): released
Each correction is checked against the code or the evidence.
- `lower` is "about 2,700" non-test lines. Measured: 2,696.
- The `conformance` row now names `parse.Parse` (`run.go:139`, `ratchet.go:337`).
- `g7` and `parseoracle` rows were added (`cmd/g7/main.go`; `parseoracle/subject.go:154`).
- The forest "keeps every reading; only its count … stops past 2^10" matches `readings.go:31-58`.
- The new kinds paragraph has these figures right:
  - static inputs: 597 `subname`, then 45 `listop`;
  - chalk: 812, 689 and 613;
  - `barestmt` "minor in the test inputs and absent from chalk".

  All match the evidence (lines 84-94, 111-122).
- **One new clause is false.** That is N1.

## New findings

### N1. Blocking. §2: "812, most of them a class name before `->new`" is false
The evidence gives one example per file and doesn't support "most". I measured it from the evidence's own per-file output (`scratchpad/m1b-measure/out_chalk.jsonl`) against the chalk source:
- **Totals.** The 40 chalk files that hold the 812 sites contain **264** `Class->new` occurrences and 374 `Class->method` occurrences of any method, as matched by `\b[A-Z]\w*(::\w+)*\s*->\s*new\b`. Even if every `->new` were a site, `->new` would account for at most 264 of 812, which is 33%.
- **The two largest files hold 344 of the 812 sites.**
  - `Chalk/Bootstrap/Perl/Actions.pm`: 231 sites, 35 `->new`.
  - `Chalk/Bootstrap/Perl/Target/Perl.pm`: 113 sites, **1** `->new`. Its sites are class names on the right of `isa`, as in `$var isa Chalk::IR::Node::Constant` (lines 575, 585, 665, 780).
- **Consequence.** The clause tells the reader what decides chalk's largest kind. P8 (below) shows that this bears on the subject's "small residue" claim. A reader who believes the kind is mostly `->new` misjudges what has to decide it.
- **Fix.** Use a neutral phrase such as "mostly a class name, before `->` or after `isa`", or drop the clause.

### N2. Residual. A dangling supersession in the header
The header still supersedes the accepted design's "Nothing is cached by default" (§4.2 of `2026-12-06-chart-replaces-rd-design.md`, line 109) "only as far as §5.2a reads a module's hint tags". The A3 edit removed the cache line from §5.2a, so the header now authorises a cache the body never describes. Either drop that clause or restore the cache.

### N3. Residual. The editor keeps the previous forest (follows from the C1 fix)
See C1 above. This should go to perigrin alongside A9, because it bears on the stated reason for option 3. Memory for `edit5k.pl`'s forest between keystrokes is a G3 and memory question for A.

## Promoted from the ledger

### A10. Promoted to blocking: the anti-goal is violated on the day the decision is accepted
- **The conflict.** §6's anti-goal says "RD extended, adapted or compared against after this decision." §5.3 row C says "The ratchet's RD subject and comparisons retired". In other words, RD comparisons continue until C.
- **What compares against RD today.**
  - `make test` runs RD differentials: `internal/parse/loader_differential_test.go` and `internal/parse/tpm_differential_test.go`. In all, 21 test files under `internal/chart` import `internal/parse`.
  - The ratchet baseline carries rows that compare against RD: `rd-accepted-chart-refused`, `oracle-exact-rd`, `oracle-bar-lost`, `oracle-exact-chart-rdscope` and `chart-beats-rd` (`baseline.txt`).
- **Consequence.** Read literally, as §8's "Goldens recorded from RD … do not breach 'RD compared against'" shows the author reads it, the decision fails one of its own anti-goals from the moment it is accepted until C.
- **Fix.** Make the anti-goal match §4.4's "nothing new is built against it". For example: "a new comparison against RD, or any RD comparison surviving C".

### P8. Promoted to blocking, narrowly: §5.2's "which §5.2a makes a small residue" is contradicted by §2's own chalk figures
- **The premise.** §5.2 accepts the cost of "type errors too" (a user's bug can go unreported) with no note. The ground it gives is the orchestrator's call that §5.2a leaves only a small residue.
- **What §5.2a's tags reach in chalk.** They are hint tags: features, strict, warnings. Chalk's kinds are:
  - `subname` (689): decided by lexical subs, not hints;
  - the two bare-word kinds (812 and 613): decided by whether a sub exists;
  - `listop`/`indirob` (138): decided by the `indirect` feature of `use 5.42.0`'s bundle. That bundle is a `use VERSION`, not an import, and the lexer tracks neither it nor `indirect` (`featureNames`, `lex.go`; P7).
  - `barestmt`, the signatured-or-traditional kind the tags would touch, is absent from chalk.

  So §5.2a removes essentially none of chalk's 2,275 sites (163 of 224 files).
- **What I am not claiming.** Whether `infer`'s declared-fact rule leaves a small residue is unmeasured, and §5.2a already commits to measuring it at A's start. My point is narrower: attributing the smallness to §5.2a is false on §2's own figures. The orchestrator's call rests on that attribution.
- **Fix.** Ground the claim in the declared-fact rule and the measurement at A's start, or drop "small".

## Other ledger rows: not promoted

- **C5, C6, C7, C9, C10, C11, C12, C13, A5, A12, A13, P5, P6, P7.** These are implementation, sizing or measurement. They are correctly residual.
- **C8.** `TestPSCCheckLibBaseline`, and the documented `psc parse --tree lowered` (`README.md:96`). This is unnamed cost and user-facing loss, but no claim in the subject is false. It stays residual. I'd still like A's decision to name it.
- **A9, P10.** Correctly routed to perigrin.
- **A11.** Confirmed answered: "File-wide" no longer appears in §5.2a.
- **P9.** This is a real gap between §5.2's "none left" branch and G8's "every node where the surviving readings disagree". The text doesn't say whether tied readings count as survivors. I read it as underspecified rather than contradictory, so I leave it residual. If P holds it as a contradiction, I wouldn't oppose promoting it.

## Unchanged paragraphs, re-read

- **§2's acceptance table.** It still matches the evidence.
- **§5.2's "What `infer` keeps … its project index".** This still describes test-only code: `psc` passes `nil` (`check_command.go:172`, `incremental_analyze.go:50`). It remains residual under C5.
- **§5.1's "stable identity".** It is still stated only for mapping a cursor. C11 stays residual.
- **§5.2a's hint timing.** The lexer applies a feature change at the `use` token (`lex.go:187-189`), not "from the end of the `use` statement". I found no observable difference, because the statement's own tokens are quoted names. Not a finding.

## What I did not re-examine

- **Chalk `script/` (20 files) remains unmeasured.** I tried to run the evidence's kept `m1b` binary on it and could not recover its invocation.
- The open chain and `refs/zhi`.
- G3/G7 timings.
- Whether the privlib and T1 refusals are perl-refused.
- Why `true`/`false` (613 `BAREWORD|FUNC0SUB` sites) stay ambiguous although the loader imports the version bundle (`load/builtins.go:39-48`). This may be a chart gap worth a look in A.
- The rulings text itself, which belongs to the decisions lens.
