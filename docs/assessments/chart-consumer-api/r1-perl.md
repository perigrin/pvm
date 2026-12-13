# Round 1, participant P (perl semantics and direction)

**Revision read:** `docs/plans/2026-12-13-chart-consumer-api-design.md` at `c1bdd2d9` (worktree `rul-m1b`), with the rulings on `origin/docs/rulings-import-tags` and the evidence file at the same revision. Code read at the worktree (origin/pu plus docs).

**Recommendation: modify.** The direction holds: tagging the hint calls an import makes is how perl itself behaves, and it moves `psc` toward "the chart, with perl as arbiter". Three things need fixing in the text before acceptance:

- one scoping claim is wrong about perl (P1);
- one anti-goal contradicts §5.2 (P2);
- nothing grades the new chooser against perl (P3).

P4 is a one-phrase correction to how §5.2 states perl's rule.

All behavioural claims were observed on **perl 5.42.0** (`/opt/perl-5.42.0/bin/perl`). The probe modules are in `/tmp/claude-0/-home-user/f57559af-f6d7-50b1-b4d1-2c3218e70a25/scratchpad/assess-cca/perl/lib/My/`.

---

## Blocking

### P1: §5.2a gives package exports the scope of a lexical hint (blocking: a false claim about perl)

§5.2a says the lexer applies tags "from the end of that statement to the end of its scope, exactly as `use feature 'signatures'` is applied today". It also says this replaces the file-wide shortcut "for subs as well as features (my call: the same tag answers both)".

That is true of hints and of lexical exports (`use builtin`, `builtin::export_lexically`). It is false of package exports, which means Exporter and every glob-assigning import. Observed on 5.42.0:

| Source | Result |
|---|---|
| `{ use List::Util qw(max); } my $r = max 1, 2;` | Deparses to `&max(1, 2)`: the import outlives the block. |
| `{ use feature "say"; } say "x";` | Syntax error: the feature ends at `}`. |
| `{ use builtin qw(true); } my $r = true;` | Under strict, `Bareword "true" not allowed`: the lexical export ends at `}`. |
| `use List::Util qw(max); package Other; max 1, 2;` | `Number found where operator expected (Do you need to predeclare "max"?)`: the import is bound to the package, not the scope. |

A package export goes into a stash. It applies from the statement onward, in that package, for the rest of the compilation. It does not end at a block's end.

`forest.Scope.Import` already models this correctly, keyed by `Pos` and `Package`, and it marks only `Lexical` imports as needing an end (`internal/chart/forest/resolve.go`, the `Import` doc comment).

**Consequence if it ships:** a builder who follows the text literally ends `List::Util`/`Test::More`/`POSIX` imports at the first `}`. Every call inside a later sub body would then lose its prototype, and perl's reading would be dropped (for example, `first { … } @x` read without `(&@)`). Or the builder makes them leak across `package` statements.

**Fix:** state two scopes. A hint or lexical export ends at the end of the block. A package export lasts from the statement to the end of the compilation, within that package.

### P2: The anti-goal cites a "§5.2 note" that §5.2 says does not exist (blocking: two parts contradict)

§6's anti-goal reads: "A reading chosen silently where the choice changes the analysis: … by `infer` without a G8 diagnostic or §5.2's note".

§5.2 says the cost of "type errors too" "is accepted by ruling, **with no extra note**".

An elimination by type error leaves one survivor, so G8 does not fire. Read literally, every such elimination is a choice by `infer` that changes the analysis (that is the stated cost: the bug goes unreported) with neither a G8 diagnostic nor a note. The ruling-mandated behaviour therefore fails the anti-goal.

This looks like text written before the "no extra note" call, which is the blind spot the brief names.

**Fix:** reword the anti-goal so it exempts readings ruled out by §5.2's two rules (a contradicted declared fact, or a type error that another reading avoids), and drop "§5.2's note".

### P3: Nothing checks `infer`'s choice against perl (blocking: direction)

The oracle grades the forest only. `forest.SubjectFacts` marks a site "only some readings hold" as `Unresolved`, and `gradeOracle` scores that as **WIDER**, never WRONG (`internal/chart/README.md`, "Grading against perl").

G1's `oracle-wrong` and `oracle-exact` are therefore measured before `infer` chooses. After this design, `infer` resolves every WIDER site, partly by type errors (§5.2). No row asks whether the reading it kept is perl's.

That makes `infer` an arbiter of the parse that perl never audits, which is the opposite of "perl as arbiter". The anti-goal "`oracle-wrong` above 0" cannot detect a wrong choice by `infer`.

**Consequence:** the cost §5.2 accepts ("a genuine bug … `infer` prefer[s] a reading perl would not take") is unmeasured. The claim that it is "a small residue" can never be falsified.

**Fix:** add a goal row, or extend G1, that grades the CST's reading at every oracle site the chart left WIDER. A count of WRONG choices by `infer` should be reported at minimum, and probably "may not rise". The oracle facts already exist, so this needs no new corpus.

### P4: §5.2 states perl's rule without perl's compile order (blocking: a step wrong when followed literally; a one-phrase fix)

§5.2 says a reading is ruled out by "a declared fact it contradicts (a name's declaration, prototype or import, a feature in force, across the project index)". The project index has no order. Perl's reading depends only on what was declared *before the site*, in compile order. Observed on 5.42.0:

- `my $x = 1; foo $x; sub foo { $_[0] + 1 }` deparses to `$x->foo`, an indirect method call. Perl ignores the later `sub foo`.
- `use strict; my $y = bar; sub bar { 1 }` gives `Bareword "bar" not allowed while "strict subs" in use`.
- With `sub bar` first, the same line deparses to `bar()`.

The chart's `resolve` already gets this right: it reads the file's own subs "each from its position" (`resolve.go` ABOUTME).

The risk is in exactly the residue that reaches `infer`. Take an opaque `use` that leaves `foo` maybe-declared, followed by `foo $x;` and then a later `sub foo`. `infer` would treat the later declaration as a fact and rule out `$x->foo`, which is perl's reading if the import did not export `foo`.

**Fix:** "declared before the site, in perl's compile order". Facts from the project index count only for modules compiled before that point.

---

## Residual

### P5: §5.2a names too few of the channels through which hints reach the caller

Observed on 5.42.0. Each case tests whether `my $s = sub ($x) { $x }; $s->(7)` returns 7. The modules are in the scratchpad.

**Transitive imports.** In `My::Outer`, `import` calls `My::Inner->import`, and `My::Inner::import` calls `feature->import('signatures')`. Signatures are on in the caller. `%^H` is the *compiling scope's*, whatever the call depth. Tags must be closed over the call graph of `import`, not read from the module's own body. §5.2a names only direct calls and `import::into`.

**Hint calls in a module's body, not in its `import`.** `My::Body` runs `feature->import('signatures')` at top level. That turns signatures on in the caller *even under `use My::Body ()`*, which never calls `import`. It happens only on first load:

- `use My::Pre (); use My::Body ();` leaves signatures off, where `My::Pre` loads `My::Body` first.
- `-MMy::Pre` then `use My::Body ()` also leaves them off.

So "tagged once per run and cached" is right for `import` but not for body-level calls. Their effect depends on whole-program load order. They are rare; neither chalk nor T1 has one that I found. They should be listed among the "maybe" cases.

**`use M ()` calls no `import`.** Probe: `use My::Inner ();` leaves signatures off. The opening sentence of §5.2a ("`use M LIST` as `BEGIN { require M; M->import(LIST) }`") needs perl's exception for `()`.

**Imports made outside a `use`.** `BEGIN { require X; X->import(...) }` appears in T1, for example `defined_cached_code_ref.t:26`, and `clone.t` and `namespace_autoclean_xsaccessor.t`, which calls `Moo->import`. It is the same compile-time effect as `use`. §5.2a speaks only of `use`. Today the lexer treats every BEGIN block as `mayBeOn`.

**Lexical sub exports through `builtin::export_lexically`** (T1 `builtin_export_lexically.t`). This is a sub export with *lexical* scope, which is a third case for P1.

**A generated `import`** (`*import = sub { feature->import(...) }`, probe `My::Gen`) takes effect. Moose's `import` is built at run time by `Moose::Exporter`, so only a `.tpm` can describe it. `Moose.tpm` exists.

**`feature->import` without `require feature`** (probe `My::N`) prints `Attempt to call undefined import method … via package "feature"` and turns nothing on. Whether a tagged call takes effect therefore depends on global state. This is an edge case only.

### P6: "Nothing is run" needs a small evaluator, and the design does not name that cost

The real modules that matter have no literal hint calls:

- **`experimental.pm`** (5.42.0's `lib/5.42.0/experimental.pm`): `import` loops over `@pragmas` and calls `_enable($pragma)`. That calls `feature->import($pragma)` and `warnings->unimport("experimental::$pragma")`, both with computed arguments, recursing through `%additional`. A literal-call tagger marks it "maybe" for 202 chalk files. That is no regression only because `featuresAfter` special-cases `experimental` by name (`internal/chart/lex/lex.go`). The design should say that the special case, or an `experimental` `.tpm`, stays.
- **Mojo::Base** (from memory; not installed here, unverified): flags are handled in a loop with `$flag eq '-signatures'` tests. `$_->import for qw(strict warnings utf8)` is "a call through a variable" unless a literal loop is unrolled.
- **Version tests:** `use if $] >= 5.036, …` and Feature::Compat::Try-style `if ($] >= …)` are decidable only by folding `$]`.

The boundary in §5.2a ("maybe only where the text does not say") is real only with constant-folding of `$]`, unrolling of literal lists and a few branches on argument equality. That is left to the builder (§9's last bullet). It is still a cost, and the size of A depends on it.

### P7: The feature set the lexer applies misses the features that decide the indirect-object kinds in §2

5.42.0's bundles turn off features that the chart's `lex.Features` does not carry:

- **`indirect`**, off from `:5.36`. `use v5.36; my $x = 1; foo $x;` gives `syntax error … near "foo $x"`.
- **`bareword_filehandles`**, off from `:5.38`. `use v5.38; print FH "x";` gives `Bareword filehandle "FH" not allowed`.
- **`say`**: without it, `say "x"` is a syntax error.
- **`smartmatch`**, off in `:5.41`/`:5.42`. `use v5.42; 1 ~~ 1;` is a syntax error.
- **`apostrophe_as_package_separator`**, off in `:5.41`/`:5.42`.

The full bundle lists came from `%feature::feature_bundle`. `resolve.go:122` records `indirect` as a shortcut. `featureNames` holds 12 features.

These decide the `indirob` and `LSTOP indirob` kinds in §2 (1,617 and 488 sites on the psc side). Those are also the kinds where perl's reading most often produces a "type error" (a method on a non-object, printing to a non-handle). Unless these features are applied, types will decide where perl's own hint decides.

The `utf8` hint changes lexing too. Observed: `my $café` is `Unrecognized character \xC3` without it, and is accepted when a module's `import` calls `utf8->import`. Chalk has 225 `use utf8`.

**On §5.2's question of how common such sites are:** they are the indirect-method and filehandle readings above, plus signatures against a prototype in the maybe zone. In that zone, the prototype reading makes `$x` a global, and under strict perl rejects it. `infer` then keeps the signatures reading and hides the user's missing `use v5.36`, which is the case the ruling accepts. Which reading wins depends on applying the features listed here.

### P8: The largest chalk kind is not import-decided, so "a small residue" (§5.2) is unsupported

Chalk's top kind is `term ::= BAREWORD | FUNC0SUB | NOAMP | UNIOPSUB` on `Chalk::Bootstrap::LR0DFA->new`: 812 sites in 40 files (evidence, "Top kinds, chalk"). Perl decides it by whether a sub of that name is *defined at that compile moment*. Observed: `sub Chalk::X { "Y" } my $v = Chalk::X->new;` deparses to `Chalk::X()->new`.

No import tag touches this. Unless `infer` treats the *absence* of a declaration in the loaded program as a fact (a closed world, as perl's compile-time stash is), these readings disagree on the analysis: one is an LR0DFA object, the other `Any`. They then become G8 diagnostics in volume.

§5.2's "§5.2a makes a small residue" is a prediction stated as fact, and the measurement promised at A's start may refute it. The ruled cost is fine. The text should not assert the size.

### P9: G8 and §5.2's "none left" branch leave a silent pick possible

When every reading is ruled out, "the analysis continues on the readings that tie". If those readings disagree, G8 does not fire, because it covers *surviving* readings that disagree. §8 says what the CST holds only for G8 nodes and for agreeing survivors.

What the CST keeps at a none-left node is therefore unspecified, and keeping one would be the silent pick the anti-goal forbids. "Tie" is also undefined when some readings fail on a declaration and others on a type error.

Separately, G8's "the declaration to add to a `.tpm`" is the wrong remedy for an order-decided site (P4). There, the fix perl accepts is a forward declaration (`sub foo;`) in the file.

### P10: Under `strict`, perl's BAREWORD reading is an error, not a different reading

Observed: `use strict; my $v = Foo;` gives `Bareword "Foo" not allowed`, while `Foo->new` is accepted. strict subs does not change which reading perl takes; it rejects perl's reading.

`psc` should report what perl reports. Under "type errors too", `infer` must not treat that error as grounds to prefer `FUNC0SUB`. This is a corner of P4 and P7.

---

## G8 against the anti-goals

- They are consistent on "survivors that agree are not a choice".
- They are consistent on `resolve` staying (§8): it removes readings perl cannot produce, provided it stays order-faithful (P4).
- They are inconsistent on type-error eliminations (P2) and on the none-left branch (P9).

## What I did not examine

- I did not run the chart or `resolve` on my perl probes. Which of the P4 and P7 readings actually survive to `infer` today is inferred from `resolve.go` and the evidence file, not measured.
- Mojo::Base, Moo, Import::Into and Feature::Compat::Try are not installed on this machine. Claims about their `import` bodies are from memory and unverified. Import::Into appears in neither chalk nor T1.
- I did not check why chalk's `true` (`Bindings.pm:155`, under `use 5.42.0`, which imports `builtin::true` lexically on 5.42.0) is still a BAREWORD|FUNC0SUB site. It may be a loader gap inside `class` blocks.
- I did not examine §5.1's API, milestone sizing, G5 golden churn, the editor regression, or source filters (8 T1 files mention `Filter::`).
