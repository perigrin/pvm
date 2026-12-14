# Round 5, participant P (perl semantics and direction)

**Revision read:** `docs/plans/2026-12-13-chart-consumer-api-design.md` at `e6e5db29`. I read the diff `42329567..e6e5db29 -- docs/plans/` and the ledger's Round 4 section. The diff touches two places: §5.2a, on "maybe" running both ways, and §5.3's row for milestone A, on compile-error codes moving to `infer`.

**Recommendation: accept.** I held nothing coming into this round, so there is nothing to release. I raise no new blocking finding.

All observations below are on **perl 5.42.0** (`/opt/perl-5.42.0/bin/perl`). Probe modules are in `/tmp/claude-0/-home-user/f57559af-f6d7-50b1-b4d1-2c3218e70a25/scratchpad/assess-cca/perl/lib/My/`. `My::Cls.pm` is new this round.

## §5.2a: "maybe" runs both ways (my P18, promoted by A, answered)

The new text claims three things:

1. A hint that may turn a feature off is marked "maybe", like one that may turn it on.
2. While a feature is "maybe", the lexer emits both readings of every token it decides by that feature, `isa` and `class` included.
3. The shortcut that decides them from `On` alone is lifted in A.

I re-proved each case on 5.42.0:

| Case | Probe | Result |
|---|---|---|
| Off, through an `import` | `use v5.36; use My::Off; sub f ($$) { 1 }`, where `My::Off::import` calls `feature->unimport('signatures')` | Deparses to the prototype `sub f ($$)`. Perl's reading needs "maybe off". |
| On, through `no Module` | `no My::Off; try { 1 } catch ($e) { 2 }`, where `My::Off::unimport` calls `feature->import('try')` | `syntax OK`. Without the `no`, it is a syntax error. |
| `isa`, through an `import` | `use My::Isa; … $o isa Foo` | Deparses to `($o isa 'Foo')`. |
| `class`, through an `import` | `use My::Cls; class Pt { field $x; } my Pt $p;` | `syntax OK`. The control `my Pt $p;` alone gives `No such class Pt`. |

The `class` result confirms that typed-`my` stash registration depends on the class feature. So for `class`, the lexer's "both readings" means the stash may exist.

The text now matches perl. It names the lexer change as A's work, so a builder knows to build it. A `no Module` statement is a hint the lexer cannot read, so the text covers it.

**Cost.** Two-way "maybe" widens the forest after every unread `use`. That is ledger R2/H-R2, measured at A's start. It is a residual, not a defect, because perl's reading is now kept.

## §5.3 A: compile-error codes move to `infer` (H1)

I checked each of H1's examples, with controls, using `perl -c`:

| Input | Result |
|---|---|
| `push();` | `Not enough arguments for push` |
| `each();` | `Not enough arguments for each` |
| `sub f($$){} f(1);` | `Not enough arguments for main::f` |
| `++1;` | `Can't modify constant item in preincrement (++)` |
| `sub sref(\$){} sref(1);` | `Type of arg 1 to main::sref must be scalar (not constant item)` |
| Control: `my @a; push(@a);` | OK |
| Control: `my %h; each(%h);` | OK |
| Control: `sub f($$){} f(1,2);` | OK |
| Control: `sub sref(\$){} my $x; sref($x);` | OK |
| Order: `f(1); sub f($$){}` | OK |

The order row shows a prototype declared later does not apply. That agrees with §5.2's compile-order rule ("a declaration later in the file does not count"), which the new clause invokes for prototypes.

These are perl compile errors on input that has one parse, so the chart rightly accepts the input and `infer` rightly reports the error. The clause "where every reading is [contradicted], the error is reported with its code" is consistent with §5.2's "none left" branch: ties are treated as survivors and their errors reported.

The perl claims hold. I find no defect that would make a builder build the wrong thing.

## Residuals

No ledger residual promoted. One note for A's refinement on H-R4: a hint call found in only some readings of a module, tagged "maybe", interacts with the two-way rule. Such a call can be a `feature->unimport`, so the tag should then carry "maybe off" as well.

## What I did not re-examine

Anything outside the two changed paragraphs, beyond checking that they do not contradict §5.2, §8 or the anti-goals. I did not run the chart or the oracle.
