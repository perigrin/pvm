# Confirmation round, participant J

**Read:** `git diff 779af97f ac3e083b -- docs/plans/` (commits 08042ed3, c0089005, d92f7d76, 8eaac0ee, ac3e083b).

## Recommendation: modify

I release J10. This diff adds one new kind of diagnostic, at every source the loader cannot read, and G5's list of allowed changes does not admit it. It has the same shape as I1 and J9, and the fix is one clause.

## J10: released

§8 now reads: "Every `fs.Maybe` a `use` leaves is settled there: by the loader's tags, or as absent where the loader could not detect the fact (§5.2)". §5.2a's "maybe" bullet now settles in `resolve` "as if that source brings nothing undetected". §5.2 and the anti-goal say `infer` never chooses a fact a `use` brings. No sentence still has `infer` choose at an `fs.Maybe` site. The three places I named agree with perigrin's "Build it as if Unread brings nothing".

## Checked

- §5.2a, L1: on perl 5.42.0, `Foo::Bar->new; BEGIN { *Foo::Bar = sub {1} } Foo::Bar->new;` deparses to `'Foo::Bar'->new` and then `Foo::Bar()->new`, as the diff says. With "A lifts `resolve`'s shortcut that keeps every reading of a qualified name", which is `resolve.go` `lookup`'s qualified-name `unknown`, this answers my J-R13.

## Blocking

### J11. G5 does not admit the new "could not be read" diagnostic, and `make test` pins diagnostics against a baseline

- **Section:** §3 G5, against §5.2 and §5.2a as changed in this diff.
- **Defect:** §5.2 now says "the `use` gets a diagnostic saying what could not be read". §5.2a says each undetectable source (an unreadable module, an untaggable `import`, a run-time argument, a string `eval`, a call through a variable, a source filter) "gets a diagnostic at its source". `psc` emits no such diagnostic today. The only diagnostic codes it builds itself are the refusal and `missing_token` (`internal/psc/diagfilter.go`). G5 allows analysis results to change for four reasons only:
  1. perl's oracle settles a difference;
  2. a node `infer` cannot settle becomes a diagnostic;
  3. a G1a miss;
  4. a refusal code moved by A.

  A diagnostic at a `use` the loader cannot read is none of these. It is the loader's report, not a node `infer` leaves unsettled. Round 5's I1 established that refinement cannot widen G5's list.
- **Evidence that `make test` hits it:** `TestPSCCheckLibBaseline` (`internal/psc/lib_baseline_test.go`) runs `psc check` over perl 5.42.0's privlib and "fails on any diagnostic not in testdata/lib_baseline.txt or admitted by testdata/lib_true_positives.txt". I ran `load.Load` over the first 300 privlib `.pm` files, searching privlib and archlib, with a throwaway probe in a scratch copy of the tree. **119 of the 300** leave a module refused, an import unread or a BEGIN block skipped. Carp.pm, for example, has three BEGIN blocks "not read: … a string eval under if" and one "assigns is_safe_printable_codepoint a sub whose prototype is not read". Each of those becomes a new diagnostic under §5.2a, so `lib_baseline.txt` has to change for a reason G5 does not allow. The builder either drops the diagnostic §5.2 requires, or changes the baseline against G5.
- **Fix:** add to G5's list of allowed changes: "or where a source the loader cannot read gains its diagnostic (§5.2, §5.2a)".

## Residuals

| id | section | finding | goes to |
|---|---|---|---|
| J-R15 | §5.2a vs G1 and the anti-goal | "Taken as absent" removes perl's reading wherever an undetected source does bring the fact. G1 says "perl's reading is always among the forest's readings", the anti-goal forbids `oracle-wrong` above 0 "at any point", and the 2026-11-28 ruling says "Perl's parse present". For names this is already today's behaviour (`resolve` treats a word no import declares as undeclared), and `oracle-wrong` is 0. What is new is features, and the extension to BEGIN-block and `eval` sources. I could not run the oracle. If A's start measures any WRONG caused by an undetected source, G1 cannot pass and refinement cannot re-base it. In that case it goes to perigrin, as M1a's "As perl compiles" re-basing did, not to refinement. | A's first measurement, then perigrin |
| J-R16 | §5.2a | The new diagnostic will be common: 119 of 300 privlib files in my sample, mostly BEGIN blocks with a string eval. Its severity (info, as a note, rather than a warning) and whether the anti-cascade cap applies are A's to choose. They decide how noisy `psc check` becomes. | A's refinement |

J-R1 to J-R12 and J-R14 stand as recorded. J-R13 is answered by L1.

## Not examined

The ledger's Round 8 section, which is not at `ac3e083b`'s copy of `ledger.md`. The privlib sample covers 300 of its `.pm` files, not all of them. I ran no tests and no oracle.
