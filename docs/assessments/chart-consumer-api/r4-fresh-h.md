# Round 4, participant H (fresh): chart-consumer-api

**Revision read:** `42329567` on `docs/plans/2026-12-13-chart-consumer-api-design.md`. While I was reviewing, `0b36e0d1` landed on the branch. It changes one sentence of §5.2a, to say that "maybe" runs both ways and that `isa` and `class` get both readings. It does not touch §5.3 or §3, where H1 sits. I comment on it once, under residual H-R2.

## Recommendation: modify

There is one blocking finding, H1. Without it, I would accept.

## Blocking

### H1: no milestone produces perl's compile errors that RD refuses and the chart accepts. Following "re-keyed to the chart's" literally drops them, and G5 forbids that (§5.3 A, §3 G5)

**What the subject says.** §5.3 A says "Refusal codes and the conformance corpus are re-keyed to the chart's." G5 is gated at A, and it allows analysis results to change in only two cases:
- perl's oracle settles a difference in the chart's favour;
- a node `infer` cannot settle becomes a G8 diagnostic.

§5.2 gives `infer` exactly one perl compile error to report: strict subs.

**What the code does.** Some of RD's refusal codes are not syntax. They are perl's op-check compile errors, and `psc` reports them as "perl refuses this [code]":
- `call_arity` ("Not enough arguments for push", "Too many arguments")
- `ref_scalar_slot` ("Type of arg 1 to main::sref must be scalar", "Can't modify constant item in preincrement")

`internal/psc/check_command.go`'s `perlRefuses` lists them as codes perl always refuses: call_arity 138/138 and ref_scalar_slot 24/24, both measured. RD emits `call_arity` from `parse.refuseArity` in `internal/parse/arity.go`. The chart's refusal reasons are only grammar, scope, precedence and lex-unmapped, and nothing in `internal/chart` handles arity.

**Evidence I measured.** I ran `forest.Parse` under `load.Build(src).Load()` scope, through a `go run -overlay` probe, so no file in the repository changed. Each input below is refused by perl 5.42.0 and **accepted** by the chart:

| Input | perl 5.42.0 says |
|---|---|
| `push();` | "Not enough arguments for push" |
| `my $x = each();` | "Not enough arguments for each" |
| `sub f($$){} f(1);` | "Not enough arguments for main::f" |
| `++1;` | "Can't modify constant item in preincrement (++)" |
| `sub sref(\$){} sref(1);` | "Type of arg 1 to main::sref must be scalar" |

`test/e2e/testdata/check/diagnostics.pl` is also accepted. That matches §2's 11 of 11.

**Consequence if it ships.** After A, nothing emits these diagnostics. The chart accepts the input, `lower` is deleted, and the new `infer` has no instruction to emit them. Three tests break:
- `TestPSCCheckDiagnostics` (`test/e2e/psc_check_test.go:98-100`) asserts `diagnostics.pl:1:1: error: perl refuses this` and `[call_arity]`.
- `TestRefusalIsReported` (`internal/psc/check_command_test.go`) asserts `call_arity` on `push(); my $x = length();`.
- psc check's non-zero exit on such files also goes.

Neither of G5's two exceptions covers this, because perl refuses these inputs. So the difference is settled in RD's favour, not the chart's. A builder who follows §5.3 literally re-keys `call_arity` and `ref_scalar_slot` to nothing. They then either:
- break G5, or
- invent a home for these checks that the decision does not give.

**A decision only the author can make, plus possibly a ruling.** If `infer` takes these checks over, which is the natural home since it holds CORE.tpm's signatures and the declared prototypes, someone has to decide how they relate to "Type errors too". Is an arity or lvalue error at one reading a type error that rules that reading out? Or is it perl's own compile error, reported and not used to choose a reading, as perigrin ruled for strict subs ("No, report it")? It matters at §2's kinds:
- `NOAMP optlistexpr` vs `UNIOPSUB term`;
- `LSTOP indirob listexpr` vs `LSTOP optlistexpr`.

At those sites the readings differ in how many arguments a call gets. Only perigrin can say which treatment applies.

**Fix.**
1. In §5.3 A, after "re-keyed to the chart's", add: "RD's refusals that are perl compile errors the chart accepts (`call_arity`, `ref_scalar_slot`: psc's `perlRefuses` less what the chart refuses itself) move to `infer`, which reports them with their codes."
2. In §5.2, beside the strict-subs sentence, state how such an error is treated when choosing a reading. If that needs a ruling, put the question to perigrin: "report, do not prefer" is the strict-subs precedent, and "rules a reading out" is the reading of "Type errors too".

## Residuals

- **H-R1 (§5.3 A, "damaged subs found ... before inference, as they are today").** Today's damage step is not free of inference. `damageFromTreeDiff` spreads damage to callers by callee name, and to readers through `writes()`, which is `infer.AssignedNames(lower.Lower(...))` (`internal/psc/incremental_analyze.go:383`). On the forest, both facts depend on which reading is taken: `foo $x` may or may not be a call (the BAREWORD/FUNC0SUB kinds), and assignments can sit inside a reading. Taking the union over readings keeps the damage step before inference and conservative. A's refinement should say so. This sits next to C11 and C12.
- **H-R2 (§5.2a as of `0b36e0d1`, outside my revision).** "Maybe" now runs both ways. After any `use` whose tags are unknown, every feature that is On becomes Maybe, alongside the Off ones that already do. In the oracle corpora (T1, perl.git), the loader cannot read many of the imported modules. So sites decided by a feature move from exact to wider. That can push the chart's `oracle-exact` below G1's gated floor of 8,524, even though it is the correct direction for `oracle-wrong`. This is the same tension as R2 (reopened). Measure it at A's start. If it falls, re-base the floor on the listed sites.
- **H-R3 (§3 G8, §8 "survivors agree").** "Agree on the analysis (the types or diagnostics they produce)" does not say whether agreement is local to the node or covers the whole file. Take `subname ::= BAREWORD | PRIVATEREF`, the largest kind (689 sites in chalk). The two readings agree locally. They differ in the symbol table (a package sub or a lexical one), which is visible to method resolution and to the project index. §8's "keeps any one of them" could then change later analysis silently, which the anti-goal forbids. Settling the PRIVATEREF reading in `resolve` (C10) removes most of this. Otherwise, A's refinement should define agreement as covering symbol-table effects.
- **H-R4 (§5.2a, loader tagging over a forest).** The loader finds `feature->import(...)` in a module's chart parse before `infer` has run, so it reads a forest that may have several readings. For example, `feature` is itself a BAREWORD/FUNC0SUB site when undeclared. A hint call present in only some readings should be tagged "maybe", not taken. Otherwise the loader makes a silent choice, and the anti-goal forbids that.
- **H-R5 (§5.3, between A and B).** `TestCheckCommandOnBrokenFile` ("the rest of the file is still checked") and `TestTypeDiagnosticsGatedOnParseErrors` ("elsewhere is still checked") are not repair tests. They need recovery, though, and the "skipped until B" list should name them. This extends C12.

## What I did not examine

- Chalk's `script/`.
- G7 timing with import tagging.
- `be50`, `be66` and `be81`.
- Whether `ambiguous_sigil`, `empty_deref`, `format_not_terminated` and `unclosed_brace` are all refused by the chart. I probed only `call_arity` and `ref_scalar_slot`, and `missing_operand`, which the chart refuses as grammar.
- I ran no `make test`, ratchet or oracle.
