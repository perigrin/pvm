> **Note, 2026-12-04:** this check ran before perigrin's ruling of 2026-11-28 that a reading perl would not make is a cost, not a defect. Read "spurious" below in that light: the extra readings are a strict superset that keeps perl's reading. See `docs/plans/2026-12-04-chart-prune-at-recognition.md` §2.

> **Note, 2026-12-05:** two statements below are not supported by the full run (assessment finding K8). First, exactly six differentials failed on the prototype, not the two §4 names: `TestForestEqualityCorpus`, `TestForestEqualityCorpusJudgedRecognizer` and `TestPrecedenceCorpusMatchesReference` in `cmd/ratchet`, and `TestForestEqualityGeneratedSentences`, `TestForestEqualityJudgedRecognizer` and `TestPrecedenceChainSentencesMatchReference` in `forest`; every other equality test passed. Second, the cause of the extra alternatives is the decision's §3 state granularity, not "refused into one parent, allowed into another" as §1's probable cause says: an item is a whole LR(0) state, so `listexpr ::= term` (rule 168), refused in state 50, which can still shift, leaves a live item that `Build` may attach. Every extra is rule 168 on a `listexpr` node. See `docs/assessments/chart-prune-at-recognition/assess/r2-codebase.md`.

# Prune prototype: does the final parse differ?

**Verdict: no, not on all six inputs.** Four of the six end up with the same final parse as base, because resolve removes the extra `listexpr ::= term` (rule 168) alternative. The other two keep it after resolve, and there it adds **extra, spurious readings**:

- `T1/print_indirect_method_postfix.t`
- seed-44 sentence #1852

The oracle facts (`SubjectFacts`), which are the only thing the chart derives for a consumer, are identical on all six. No ratchet answer key moves except `items-per-token`.

Across the full sweep of the 2501 corpus and perl.git files plus the 15,000 seed-44 sentences, those two are the only inputs whose post-resolve forest differs.

## What "the CST" is here

Nothing outside `internal/chart` consumes the chart. The README says "Nothing outside the spike consumes this tree", and no non-test Go file outside it imports `internal/chart`. The repository's CST is `internal/parse`'s recursive-descent tree, which `internal/lower` lowers, and the prototype does not touch it.

From the forest, production derives three things, and each was compared:

- **The post-resolve forest.** `forest.Parse`, which is lex, narrow, recognize, `Build`, resolve, then `CountReadings`.
- **The readings.** `Forest.Readings`, each statement's reading count, and the enumerated readings: every derivation of every `fullstmt`, with `Derivations` limited to 5000 and never hitting the limit.
- **The oracle subject facts.** `forest.SubjectFacts`, which `cmd/ratchet/oracle.go` grades against perl.

## Method

Scratch worktrees were made at origin/pu: base, and base plus `prototype.diff`. A scratch test, `zz_cst_dump_test.go` (never committed, removed with the worktrees), wrote one line per input with:

- a structural digest of the forest before resolve (`forest.JudgedForest`) and after it (`forest.Parse`). The digest is the `forestText` form from `forestdigest_test.go`: it is order-free, keyed by symbol or rule position and span, and uses no node ids;
- the refusal reason;
- `Readings`;
- a hash of the per-statement counts;
- a hash of the JSON of `SubjectFacts`;
- a check that `forest.ParseWith` on a long-lived recognizer gives the same post-resolve forest as `Parse`. It did, everywhere, on both sides.

Corpus files were run under their own scope (`fileScope`, which is `chartInputs`, as the ratchet does it). The SubjectFacts scope is Imports plus LibraryOperators from recursive descent's tree, as the oracle builds it. Seed-44 sentences ran under `Scope{}`, as `sentenceDiffs` does. `T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` was set on every command.

## 1. The six inputs

| Input | Extra 168 alt before resolve | After resolve | Readings (base → proto) | SubjectFacts |
|---|---|---|---|---|
| T1/indirect_object_named_args.t (listexpr 52..58) | yes | **removed by resolve**: post forest identical | identical | identical |
| T1/threads_postfix_create_and_invalid_entry.t (54..75) | yes | **removed by resolve**: identical | identical | identical |
| seed44 #2778 `my $x = () = (not print return …);` (10..18) | yes | **removed by resolve**: identical | identical | identical |
| seed44 #5801 `ref not $a, $a \|\| … for ();` (13..23) | yes | **removed by resolve**: identical | identical | identical |
| T1/print_indirect_method_postfix.t (54..71) | yes, and also at 55..71 | **survives**: post forest differs | statement 53..79: **2 → 4**; Total 24 → 26 | identical |
| seed44 #1852 `sub f :lvalue { print $a = … }` (20..26) | yes | **survives**: post forest differs | statement 5..48: **2 → 3**; enclosing sub statement 0..49: 4 → 6; Total 7 → 10 | identical |

Nothing collapses: every count stays far below 2^10.

In the four inputs where resolve removes the alternative, the `term` under it carries a scope-decided word that resolve drops. In #2778, for example, it is an undeclared `f`. Base and proto then converge byte for byte after resolve.

### print_indirect_method_postfix.t

The statement is line 16:

```perl
print create PrintIndirectFactory sub {…}=>->join->()();
```

- **Base keeps 2 readings.** Both have `print`'s argument as the whole chain: `print( (create … sub{…} =>)->join->()() )`.
- **Proto adds 2 more.** In them `print`'s listop ends at the `=>` (`listexpr 54..71 ::= term`, and `listop 53..71`), and the postfix chain applies to **print's result**: `(print create … sub{…} =>)->join->()()`.

That is a different tree, with a different invocant. The file's own test name says "print preserves an indirect postfix call chain", so perl parses it the base way. V1, the no-precedence chart plus `Constrain` (bison's resolutions), does not keep it either.

### seed44 #1852

The fragment is `not sort -$a == $a => !~$a`. Token 26 is `!~`, which is MATCHOP.

- **Base keeps** `not( (sort) - $a == $a , ) !~ $a`. Here `sort` has an empty list and the `-` is binary ADDOP.
- **Proto adds** `not( sort(-$a == $a ,) ) !~ $a`. Here `sort` swallows the trailing comma and the `-` is unary.

V1 does not admit this reading.

**Is it spurious?** Both surviving extras are derivations that the reference, V1's precedence judgement, refuses. The base judged chart is held equal to that reference. So by the project's own definition they are spurious extra readings, not lost or changed ones. Every base reading is still present in proto, so it is a strict superset. The oracle facts do not change only because no oracle marker site separates the extra readings from the kept ones.

**Probable cause.** This is my reading, not tested. The prototype prunes only items that advanced **no** parent. Here the `term ::= listop` completion was refused into one parent and allowed into another. `Build` pairs completions with parents by node, not by context. The deleted `RuleRefused` record and the `byContext` walk are what used to drop that pairing.

## 2. Ratchet answer keys

`make chart-ratchet` exited 0 in both worktrees, with no regression lines. All 29 non-timing keys are identical except one:

- `items-per-token`: 4.408 → 4.399. This is expected: the prototype removes items. It is reported, not gated.

| Key | Value (both) | What it compares against |
|---|---|---|
| tables-drift | 0 | committed tables against what `make chart-tables` writes |
| leo-disagree | 0 | the chart with Leo on against Leo off (acceptance and `Expected`) |
| ledger-gaps | 0 | the grammar's reference alternatives against the ledger |
| rd-accepted-chart-refused | 0 | the chart's verdict (`forest.Parse`) against recursive descent and perl, over the superset population |
| chart-accepted-both-refused | 0 | the chart against perl's refusal **and** RD's refusal |
| lex-unmapped | 9 | the token table's coverage |
| tdt-aligned / tdt-mismatch / tdt-unseen / tdt-unseen-unlisted / tdt-unaligned-unlisted | 0.9943 / 0 / 2967 / 0 / 0 | chart/lex terminal sets against perl's own `-DT` token trace |
| terminals-per-token | 1.243 | the table's width |
| set-reuse | 0.694 | interning within a file |
| ledger-excluded | 18 | the ledger |
| superset-population / -perlgit | 2214 / 562 | files perl's labels and RD both accept |
| superset-recognized | 1.000 | the chart against that population |
| rd-accepted-perl-refused | 230 | RD against perl's labels |
| chart-accepted-perl-refused | 225 | the chart's verdict against **perl's own verdict** (the committed labels) |
| oracle-wrong | 0 | the chart's oracle sites graded against **perl's committed facts** (`testdata/oracle`, from perl itself) |
| oracle-exact-chart | 8524 | the same grading: sites where the chart matches perl exactly |
| oracle-exact-rd | 8345 | RD's sites against perl's facts |
| precedence-disagree | 0 | kept seed-4 generated sentences: the chart's verdict and grouping against the **bison-derived referee fixture** |
| precedence-covered / -uncovered-unlisted | 1304 / 0 | bison's (rule, token) resolutions against the kept sentences |
| readings-collapsed | 835 | statements above 2^10 readings |
| collapse-over-limit | 0 | §10's 1% / 5 limit |
| chart-beats-rd | 3 | files perl and the chart accept that RD refuses |

No key sees the two extra-reading inputs, for three reasons:

- the oracle facts are identical;
- `precedence-disagree` reads the seed-4 population, not seed-44;
- `readings-collapsed` counts only collapses, and the reading **total** is not a key.

## 3. Wider sweep

There were 2501 files: the in-tree corpus with T1 from `T1_CORPUS` (1881, which includes the 2214-file superset population's corpus part), plus perl.git `t/` (620, at `/opt/corpora/perl5`). Base accepts 2453 of them. I also ran all 15,000 seed-44 sentences.

| Population | Pre-resolve forest differs | Post-resolve forest differs | Readings differ | SubjectFacts differ | Verdict differs |
|---|---|---|---|---|---|
| corpus + perl.git (2501) | 3 (the three T1 files) | **1** (print_indirect_method_postfix.t) | 1 | 0 | 0 |
| seed-44 (15,000) | 3 (#1852, #2778, #5801) | **1** (#1852) | 1 | 0 | 0 |

perl.git contributes no difference at any stage. The 2 post-resolve differences both survive into the final readings, as extra readings, and into the enumerated trees. Neither reaches `SubjectFacts`. `ParseWith` on a long-lived recognizer, with the cache on, matched `Parse` on every input on both sides.

## 4. Other downstream changes

- `items-per-token` falls slightly, which is the intended effect.
- Refusal reasons and bytes are unchanged on every input in the sweep, and so are accept/refuse verdicts.
- The prototype edits `TestBuildReadsNoRefusedRule` to assert that the item is pruned. `TestBuildDropsAlternativeOfDeadContext` and `TestBuildWalksNodeUnderSecondContext` still exist in `judged_test.go`, but their subject, `bycontext.go`, is deleted. I did not run `make test` on the prototype.
- The README's "Forest" section still describes `byContext` and `RuleRefused`, so it would need a doc-first update if this goes ahead.
- `TestForestEqualityCorpusJudgedRecognizer` and the seed-44 leg of `TestForestEqualityJudgedRecognizer` fail on the prototype, which is the forest difference itself. `TestForestEqualityPerlGit` passes.

## Not checked

- I did not run `make test` in either worktree.
- The perl semantics of the seed-44 sentence are inferred from V1's refusal and the token kinds, not run through perl. For the T1 file, the test's own name stands as evidence of what perl does.
