# Round 2, participant P (perl semantics and direction)

**Revision read:** `docs/plans/2026-12-13-chart-consumer-api-design.md` at `4e6aca8f`. The worktree is checked out at `3a41beef`, which adds only `ledger.md` and leaves the subject identical. I read the subject from `git show 4e6aca8f:…` first, then the diff `c1bdd2d9..4e6aca8f`, then the ledger.

**Recommendation: modify.**

| Finding | Status |
|---|---|
| P1 | Released (split correct); P11 is a remaining gap |
| P2 | Released |
| P3 | Released as asked; its fix creates P12 |
| P4 | Released |
| P8 | Promoted to blocking |
| P11 | New, blocking |
| P12 | New, blocking |
| P13 | New, blocking |

Each of the four blocking findings has a fix of a sentence or less.

**On my bias.** I set the P1 to P4 bars myself, and I am inclined to find them met. To offset that, for each one I first state what else the fix would have had to change, and I check that before checking the fix itself.

All perl observations are on **perl 5.42.0** (`/opt/perl-5.42.0/bin/perl`). Probe modules are in `/tmp/claude-0/-home-user/f57559af-f6d7-50b1-b4d1-2c3218e70a25/scratchpad/assess-cca/perl/lib/My/`. `My::Lex.pm` is new this round.

---

## Round 1 blocking findings

### P1: released, with a remaining gap raised as P11

**What else the fix had to change.** Splitting hints from exports needed three things:

1. A home for exports that is not the lexer.
2. Withdrawing the "file-wide shortcut for subs" claim.
3. A rule for the *third* scoping class: lexical exports, which are exports scoped like hints.

The text does (1): exported subs go "by position and package through the loader's declarations … the lexer does not consult the loader for them". It does (2): the claim is gone. It does not do (3); see P11.

**Re-run on 5.42.0 (the split itself):**

| Probe | Result | What it shows |
|---|---|---|
| `{ use List::Util qw(max); } my $r = max 1, 2;` | `&max(1, 2)` | Package export outlives the block. |
| `use List::Util qw(max); package Other; max 1, 2;` | `Number found where operator expected (Do you need to predeclare "max"?)` | Package export is bound to its package. |
| `use List::Util qw(max); package Other { 1 } max 1, 2;` | `&max(1, 2)` | Back in `main`, the export applies again. |
| `{ use feature "say"; } say "x";` | `String found where operator expected` | A hint ends at the block. |

The design's new example matches perl, and so does its statement about hints. I release P1 for what it said.

### P2: released

**What else the fix had to change.** The fix had to name what the exemption covers without exempting anything §5.2 does not rule. The anti-goal now exempts choices "by §5.2's rules (a declared fact, or a type error one reading has and another lacks, as ruled)". The contradiction with "no extra note" is gone.

The wider exemption now also covers §5.2's "none left" branch. I checked whether that lets a silent pick through. §8's call "A node whose readings all fail is a diagnostic, not a crash" keeps that branch loud, so P9 stays residual (below).

### P3: released as asked; the fix opens P12

G1 now grades "the reading `infer` keeps" at every multi-reading oracle site, with `oracle-wrong` at 0. That is the row I asked for, so I release P3.

**What else the fix had to change**, and did not:

- **§5.2's cost paragraph.** That paragraph accepts that `infer` "prefer[s] a reading perl would not take". The new G1 and the unchanged anti-goal "`oracle-wrong` above 0 at any point" make that same event a failure wherever an oracle marker sits. See P12.
- **The milestone table.** `infer`'s choices first exist at A, but G1 is listed only under C (§5.3: A carries G5, G7 and G8). A's decision would not carry the clause that grades the code A writes. This is a residual (R-P14 below), since "throughout" arguably reaches A anyway.

### P4: released

**What else the fix had to change.** Compile-order facts mean `infer` has to read declarations positionally. That is a how-question (C5 already covers how facts reach `infer`). The new text says "made before the site … a declaration later in the file does not count", which is perl's rule for choosing a reading.

Re-checked on 5.42.0: `my $x = 1; foo $x; sub foo {…}` deparses to `$x->foo`, and `use strict; my $y = bar; sub bar {1}` gives `Bareword "bar" not allowed`. One honest gap remains. "Before the site" also includes other files compiled earlier into the same package, so "in the file" is a narrowing. It is a residual, not a defect.

---

## New and promoted findings

### P11 (blocking, a false claim; one-clause fix): §5.2a says every exported sub is a package glob, but lexical exports end at the block, like hints

§5.2a now reads: "An exported sub is a glob in the importing package, in force from the `use` onward in that package and not ended by a block". On 5.42.0 that is false for lexical exports, which are neither globs nor package-bound:

| Probe | Result |
|---|---|
| `use strict; { use builtin qw(true); } my $r = true;` | `Bareword "true" not allowed while "strict subs" in use` (ends at the block). |
| `{ use v5.42; } my $r = true;` | Prints `[true]`, the string, so the builtin bundle that `use VERSION` imports ends at the block. Chalk has `use 5.42.0` in all 224 files. |
| `My::Lex` (`import` calls `builtin::export_lexically(foo => \&foo)`, `foo :prototype($)`): `use strict; { use My::Lex; } my $r = foo 1;` | `Number found where operator expected (Do you need to predeclare "foo"?)` (ends at the block). |
| `use My::Lex; package Other; my $r = foo 1, 2;` | `foo(1), …` (not bound to a package; it outlives `package Other`, unlike `max` above). |

The text also says exports reach the chart "as they do today". Today `resolve` deliberately does *not* end a `Lexical` import at `}`. That limit is pinned by `TestResolveLexicalImportEndLimit` (`internal/chart/forest/resolve_test.go:358`) and recorded as a shortcut on `forest.Import`.

So the new paragraph states a false rule about perl. It also leaves a known divergence with no owner, and the divergence decides readings: whether `true` is `FUNC0SUB` or `BAREWORD`, and whether `foo 1, 2` is unary.

**Fix:** state three scopes, not two. A hint or lexical export (`use builtin`, a `use VERSION` bundle, `builtin::export_lexically`) lasts to the end of its block. A package export lasts from the `use` onward in that package. The lexical end becomes A's work or is named as a known limit.

### P12 (blocking, two parts contradict): the new G1 forbids the cost §5.2 accepts

§5.2's cost paragraph says that where readings remain, "a genuine bug … can make `infer` prefer a reading perl would not take … accepted by ruling". G1 now says `oracle-wrong` is 0 over "the reading `infer` keeps" at every multi-reading oracle site. The anti-goal says `oracle-wrong` above 0 "at any point" is a failure even if every row is green.

The oracle corpora (`in-tree`, T1, perlgit) are code perl accepts. Perl's reading there can still produce a type error in `infer`'s sense, through `infer`'s imprecision or deliberate edge-case tests. T1 is PerlOnJava's unit suite. Wherever that happens at an oracle marker, "Type errors too" makes `infer` pick the other reading, and G1 fails.

The design gives no route out. A G8 diagnostic does not help, because the rule leaves one survivor, so G8 never fires. The subject therefore accepts a cost in §5.2 and forbids it in §3 and §6.

I asked for perl to grade `infer`'s choice, and I still want that. What I did not foresee is that grading at 0 turns the ruled heuristic into a hard constraint.

**Fix (the orchestrator's choice, perhaps perigrin's).** One of:

- (a) report `infer`'s WRONG choices as their own figure, "may not rise", and leave the anti-goal on the forest's `oracle-wrong`; or
- (b) keep 0, and say in §5.2 that a type-error elimination that contradicts perl at an oracle site is a defect to fix in `infer`'s facts.

Option (b) narrows the ruling's accepted cost to code outside the oracle corpora, so it may need perigrin.

### P13 (blocking, a step wrong when followed literally; one-phrase fix): a module the loader cannot read gets no "maybe"

This paragraph is unchanged since round 1. I missed it then.

§5.2a replaces `featuresAfter`'s "every feature maybe on" after a `use` it cannot read with the loader's tags. It then says "'Maybe' is left **only** where the text does not say", followed by a closed list: a run-time argument, a string `eval`, a call through a variable, a source filter.

A module the loader does not find has no text at all. That covers:

- a CPAN dependency not on the search path;
- an XS module without a `.tpm`;
- a module whose own `import` the loader leaves unread today (C9).

The loader has a `"not found"` reason for the first case (`internal/chart/load/load.go:199`), and `psc` runs with a nil project index in production (C5).

None of these is on the list. Read literally, such a module turns on no features. `resolve` then drops the signatures and keyword readings after `use Some::Missing;`. If the module does turn them on (Mojo::Base, Moose and Modern::Perl-style bases do), perl's reading is no longer in the forest.

That breaches the binding ruling in §7 ("perl's parse … must be among the readings"). It is also an oracle-wrong at the forest level, which no choice by `infer` can repair.

**Fix:** add "a module the loader cannot read" to the maybe list.

### P8 promoted to blocking (an unsupported claim, which the subject's own §2 now contradicts)

§5.2's cost paragraph is unchanged: "It arises only where declarations leave more than one reading, which §5.2a makes a small residue". The rewritten §2 now says chalk's largest kind is "a bare word read as `BAREWORD`, `FUNC0SUB`, `NOAMP` or `UNIOPSUB` (812, most of them a class name before `->new`)".

On 5.42.0, that kind is decided by whether a sub of that name is defined at that point: `sub Chalk::X {"Y"} Chalk::X->new` deparses to `Chalk::X()->new`. It is not decided by any hint or import, so §5.2a cannot touch it.

The new P4 wording makes this sharper. An *absent* declaration is not "a declared fact", so these readings reach `infer`'s type rule or G8. By the subject's own evidence, then, the residue includes at least 812 of chalk's 2,275 nodes. The "my call" accepting the cost rests on the residue being small.

**Fix:** drop "which §5.2a makes a small residue", or tie it to the measurement §5.2a schedules at A's start. Alternatively, say that the absence of a sub in the loaded program, as perl's compile-time stash has it, counts as a declared fact. That last option is a design change and may need perigrin.

---

## Ledger residuals: promotion review

I read every row in `ledger.md`.

| Row | Verdict |
|---|---|
| A5, A10, A12, A13 | Not promoted. They are refinement or C's work, and no subject claim is false. |
| A9 | Not promoted; it is with perigrin. It does bear on P12: a CST whose reading perl rejects at an oracle site is not "more accurate to the actual source". |
| C5 | Not promoted, but it feeds P13 (nil index in production means more unread modules) and P4 (positional facts must come from the loader). |
| C6, C7, C8, C11, C12, C13 | Not promoted. They are implementation, sizing or tests. |
| C9 | Not promoted on its own; it is the mechanism behind P13. |
| C10 | Not promoted. If the sub-name kind is settled in `resolve`, that is a chart bug fix allowed by the non-goal. |
| P5, P6 | Not promoted. Unchanged. |
| P7 | Not promoted. The new G1 will now catch a type-chosen reading where `indirect` or `bareword_filehandles` decides perl's, so the gap becomes measurable rather than silent. |
| P9 | Not promoted. §8 makes "all readings fail" a diagnostic, so it is not silent. What the CST holds there is still unspecified (residual). The `.tpm`-vs-forward-declaration half stays residual. |
| P10 | Stays with perigrin. |

## Re-read of unchanged paragraphs

- **§5.2a, first bullet.** It still lists "and the subs it exports" among the loader's tags, while the next bullet sends exports through the existing declarations. That is consistent, given that C9 covers the new work.
- **§5.2a's opening sentence** still omits that `use M ()` skips `import` (P5).
- **§8, "The chart's `resolve` stays".** It says `resolve` keeps both readings only "where `fs.Maybe`". After P13's fix that remains true. Without the fix, unreadable modules produce no `Maybe`.

## Residuals raised this round

- **R-P14.** G1's clause on `infer`'s readings is in force from A, but G1 is listed only under milestone C.
- **R-P15.** "A declaration later in the file does not count" is right but narrow. Perl's compile order also includes earlier-compiled files declaring into the same package.

## What I did not re-examine

- The "Supersedes in part" list, §5.4, and the §2 package table beyond reading them. These are A's and C's lenses.
- The editor path (C1's fix).
- §5.1.
- G4 and G6.

I did not run the chart or the oracle. P12's claim that perl's reading carries an `infer` type error at some oracle site is argued, not measured. P13's consequence is inferred from the text and from `load.go`'s `notFound`, not run.
