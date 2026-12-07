# M1a assess, round 3: fresh reader 2 (prefix F)

**Recommendation: accept.** Revision assessed: `8f4504fa` (design revision 3).

The repair settles F1 (= K6), and I release it. Nothing is blocking. Six residuals: F2 to F5 carried from round 2, and two new ones the repair raises (F6, F7).

This round I read the diff `39ba09a6..8f4504fa`, the three new rulings, the other round-2 reports and K's scratch test for its run-time `require` figure. I ran no new test. Round 2's measurements stand, since `8f4504fa` changes only `docs/`.

## Round 2's blocking row

| Row | Settled? | Evidence | Introduces |
|---|---|---|---|
| **F1 = K6** | **Yes. Released.** | §5.5 gives a position to every compile-time source: a `use` or `no` statement, or a `BEGIN` block that requires a file or calls `import`. §4.2's option A pauses at the same places. A run-time `require` gives nothing. §3 has a rule for the bar if it falls for that reason. All three quotes match `rulings.md` at `8f4504fa` ("As perl compiles (Recommended)", "Keep A (pause at each use)", the G7 ruling). | F6 and F7 below. |

The repair matches what round 2 measured. The files whose facts arrive through a `BEGIN` `require` hold up to 4,656 of the 8,524 sites, and they now have a position and a pause. The anti-goal and the bar can both hold.

The other two changes in revision 3 also check out:

- **§4.3** now moves what `recognize.New` derives to build time with the tables. That answers K3 and D5 by ruling.
- **§4.2** records the declined fix-up pass, and its reason is right: `internal/lexer` fixes segmentation before the chart runs, so metadata fixed afterwards cannot move a token boundary.

## Promotions

None. I considered A2 = K4 again (every `CORE.tpm` edit panics RD unless RD's reader changes with it). Revision 3 does not touch it, and it is still scope the direction survives. Settle it before refinement.

## New findings

### F6. RESIDUAL. §3: the size of the run-time `require` re-base is not known, and the two estimates disagree

- **Evidence.**
  - K's round-2 figure is about 108 sites lost in 109 files. Its selection (`zz_assess_k_r2_test.go`) treats a `require` as inside `BEGIN` only if no `}` sits between `BEGIN {` and it (`BEGIN\s*\{[^}]*$`). A `BEGIN` block with an inner block before its `require` is therefore counted as run-time.
  - My round-2 run matched braces. It found 113 files whose every `require` of a file is at run time. With no imports at all they keep 113 of 120 exact sites, and the 7 lost are from `use Benchmark`. That is a hard upper bound for those files: 0 sites lost to the run-time `require`.
  - My classing can be wrong too. An unbalanced brace in a string would put a run-time file in my "mixed" class (18 files, 496 sites lost under an empty scope).
- **Grounds.** §3 now says the bar "is re-based on those sites, each listed". The re-base is somewhere between 0 and a few hundred sites, and both estimates come from regexes. A re-base sized by a regex could hide a loader miss as a run-time `require`.
- **Remedy.** Refinement's first loader issue decides run-time against `BEGIN` from a tree, not a pattern, and lists the sites. §3's "only because" then has a check: a listed site must be exact under RD's scope with `test.pl`'s subs present and absent from perl's compile-time view.

### F7. RESIDUAL. §5.5: the `BEGIN` forms named are two of several, and each must be read mid-lex

- **Evidence.** §5.5 names a `BEGIN` block "whose body requires a file or calls `import`". RD's `noteBeginEffects` (`internal/parse/use.go`, K8) also reads glob aliases (`*name = \&other`) and literal glob assignments. A `require` inside a condition in a `BEGIN` block (`BEGIN { if (...) { require './test.pl' } }`) is decided at compile time by a branch.
- **Grounds.** None of this conflicts with the ruling. But the pause now falls at a `BEGIN` block's end, where no tree of the file exists yet (A4). The loader must read the block's effects from tokens or a sub-parse of the block. The design does not say which forms it reads, and §5.4's "any fact it does not reach is listed" is the only cover.
- **Remedy.** One clause in §5.5: the forms read are RD's (`noteBeginEffects`), a conditional one is the umbrella's marked default, and every `BEGIN` block that is skipped is listed. Fold the "what is it resolved from" answer into A4.

## Residuals carried from round 2

| Row | State at revision 3 |
|---|---|
| **F2** | Unchanged. §5.5 still says a call before the position "reads as perl reads it there, the same as the lexer". For `foo / 25` with `foo` undeclared, perl 5.42.0 reads division and the lexer reads a pattern (the hedge at `isNiladic`, `internal/lexer/keyword.go`). |
| **F3** (= D17) | Unchanged. An import with an unknown prototype has no "is it empty" fact for the lexer. |
| **F4** (settle before refinement) | Unchanged. The lexer's hand-written builtin tables (`niladic`, `unidor`, `xterm`, `blockTaking`, `handleTakers`) sit inside the anti-goal's wording, and §5.3 deletes only the lists in `grammar/perly.go`. |
| **F5** (= K12, part of A10 and D16) | Partly answered. §5.5 now names `no` as a position, so a `no My::Ops` ends an operator. Whether a block's `}` ends one is still not said, nor which README passages and pinned tests change (`TestResolveImportsAreFileWide`, `TestLibraryOperatorsLimits`). |

Two notes on other participants' rows:

- **A7.** §4.3 now puts two artefacts under "a drift check". The check still gates nothing (`TablesDrift` is called only from the ratchet), so the gap is wider than in round 1.
- **K3.** §4.3 quotes 9 ms for reading the committed tables. K measured a further 44 ms to parse their integers as text. The sentence is true as written and the format is the builder's, but 9 ms is not the load cost of the format that exists today.

## The three axes at revision 3

1. **Codebase.** No claim in the design is false against the code that I can find. Open items are residual.
2. **Architecture.** Every quote of perigrin matches `rulings.md`. The design conflicts with no ruling, and the one umbrella clause it changes is changed by ruling and named.
3. **Direction.** It is the right first step. Its exit now has a rule for each known way the bar can move.

## Not checked

- Anything by a new command this round. No test, ratchet or timing ran at `8f4504fa`.
- Whether the lexer can pause at a `BEGIN` block's end. K5 showed stepping works at `use` boundaries, and nobody has tried a block's `}`.
- The true size of the run-time `require` re-base (F6).
- Everything listed as not checked in my round-2 report.
