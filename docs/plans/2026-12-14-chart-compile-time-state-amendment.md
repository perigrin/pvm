# Consumer-API amendment: the loader keeps perl's compile-time state

**Status:** proposed, 2026-12-14, revision 2 (eb32's review evidence added to §1.3, one question added to §6). Not yet assessed.

**Amends:** `2026-12-13-chart-consumer-api-design.md`, accepted at `d261df6d` and amended the same day in §5.2a. It changes how §5.2a's loader holds what it detects, and adds one row to §9. It does not change what the loader detects, what any ruling says, §5.1's consumer API, or any goal row.

**Asked for by perigrin**, 2026-12-14, during milestone A's execution, after the orchestrator answered his question "Do we need to pick up some of the compile time MOP from chalk to model application state?" with a recommendation to borrow the shape, not the code: "Yes, write up the amendment before eb47". He has not yet ruled on its content. Everything below that is not quoted from him or from an earlier ruling is the orchestrator's proposal.

## 1. Why

### 1.1 What perl does

perl runs `use M LIST` as `BEGIN { require M; M->import(LIST) }` the moment the statement is parsed. What that leaves behind is state in the interpreter, and the rest of the file is lexed and parsed against it:

- **Stashes.** One per package. Each holds globs: subs (with prototypes), `@ISA`, `@EXPORT`, `@EXPORT_OK`, `%EXPORT_TAGS`, `import`.
- **`%INC`.** The modules already loaded.
- **`@INC`.** Where the next `require` looks.
- **The compiling scope's hints.** `$^H`, `%^H` and the warning bits; lexical, ending with the enclosing block.

Any `BEGIN`-time code can write any of these, by any route perl allows, and the parse that follows depends on the result. On perl 5.42.0:

```
package M; sub g {1}
package main;
BEGIN { *M::import = sub { no strict "refs"; *{caller()."::g"} = \&M::g }; $INC{"M.pm"} = 1 }
use M;
g 1, 2;
```

compiles, and deparses `g 1, 2` as a list-operator call. Without the `BEGIN` line, `g 1, 2;` is "syntax error at -e line 1, near "g 1"". A glob assigned in one package's stash, from another package, decides whether a statement three lines later parses at all.

### 1.2 What the loader holds today

`internal/chart/load` keeps this state in pieces, each added by the issue that needed it:

| perl state | held as | added by |
|---|---|---|
| stashes | `Facts` per **module**, its packages "taken together" (`Exports`, `Defaults`, `Protos`, `Tags`, `Globs`, `Packages`), with `Opaque` and `Dynamic` as module-wide booleans for what it cannot see | M1a, eb32 (in flight) |
| `%INC` | the session's `read` map, plus the file's own literal writes | eadc (#780) |
| `@INC` | the `INC` struct, plus in-file `use lib` and `unshift` | eadc (#780); other edits are eb47's |
| hints | `tags` and `loadTags` per module; `Result.Hints` | eb21 (#781) |

Each piece is a record of what the loader's scanner recognised, not a model of the state perl changes. A route the scanner does not recognise changes nothing, so it produces neither a fact nor a gap. That is how a loader built to give "a gap and never a wrong fact" keeps giving wrong facts.

### 1.3 The evidence: A's review gates

Every blocking finding in A's first three code issues has this one shape. perl changed the state by a route the loader did not model, and the loader stated a fact where it should have recorded a gap:

| issue | route the loader missed | perl 5.42.0 | the loader |
|---|---|---|---|
| eadc, round 1 | `BEGIN { push @M::EXPORT, 'f' }` from `main` | imports `f` | imported nothing, no gap |
| eadc, round 2 | `BEGIN { *M::EXPORT = ['f'] }`, `BEGIN { *M::import = sub {...} }` from `main` | imports `f` | imported nothing, no gap |
| eb21, round 1 | `if ($^O eq 'linux') { feature->import('say') }` in `import` | say on | no hint, no gap |
| eb21, round 1 | `my ($c,$flag)=@_; if ($flag eq '-s')` | say off | say **on** |
| eb21, round 1 | a helper's `return` inside `import` | say on | stopped reading; no hint, no gap |
| eb21, round 1 | Moose.tpm's `import` with no hint stated | strict, warnings on | "sets no hints" |
| eb32, round 1 | `my $n="M::f1"; *$n = sub {1}` (a glob through a variable, no braces) | defines `M::f1` | nothing, no gap |
| eb32, round 1 | `*{"N::f2"} = sub {1}` in a module loaded through another (`use M`, where `M` uses `N`) | defines `N::f2` | nothing, no gap: the module-wide `Dynamic` line is emitted only for a direct `use` |
| eb32, round 1 | `BEGIN { if (1) { *b3 = sub {1} } }` | defines `M::b3` | nothing, no gap |
| eb32, round 1 | `*a1 = *nosuch;` | defines no sub | `M::a1` defined |

Each was fixed by teaching the scanner one more route. Of the review gaps still open, all three are routes too: `no M` running `unimport`, a same-file `%INC` package's hints, and `*M'import`. eb47 alone carries `push`, `shift` and `splice @INC`, `no lib`, `use if`, compile-time `require` and `do FILE`, and globs assigned in `BEGIN`. With the record shape kept, each is a new special case and a new chance to state a fact the scanner did not earn.

The module-wide `Dynamic` flag is the other half of the problem. One unrecognised write anywhere in a module makes every name in it "may define subs", and the reviews twice found that flag standing in for a more specific gap ("a mislabelled diagnostic").

## 2. Approaches

1. **Keep the records, add routes per issue.** No restructuring cost. Every route the scanner misses stays a silent wrong fact until a reviewer or a user finds it. A's remaining loader issues (eb47, eb70, ebd4) each add a slice beside the others.
2. **Model the state, as chalk's MOP does (recommended).** One compile-time state per load, written by every `BEGIN`-time effect. Each entry is known, unknown (with the reason), or absent. Anything the loader cannot evaluate marks the entries it may touch unknown. A route the loader does not model then lands as unknown by default instead of as nothing.
3. **Ask perl for the state.** Run perl over the file and read the stashes back, as chalk's producer does (B::SoN). It would be exact, but perigrin ruled the loader runs nothing ("We don't need to run the code to tag whether feature->import('signatures') was called in the compiling scope"; §5.2a: "Nothing is run"), and `psc` often has no perl to ask. Ruled out.

### 2.1 What is taken from chalk, and what is not

`Chalk::MOP` (perigrin/chalk `b425f55`, `lib/Chalk/MOP.pm`, `lib/Chalk/MOP/Class.pm`) is a compile-time registry of packages. Three of its properties carry over:

- **Known and unknown, per name.** A class holds `symbols` and `symbols_unknown` separately (`has_symbol`, `symbol`, `symbols_unknown`). A name is known, known to be unknown, or not there.
- **Declared versus seeded.** `was_declared` separates what the source said from what the model assumed (it seeds `main`). The `.tpm` ruling below has the same split: a `.tpm` import with no `:hint` is not a statement that it sets none.
- **A seal.** Construction ends when compilation ends; a store, delete or clear on a sealed stash is refused as "a change to the MOP at run time".

What does not carry over:

- **How it is filled.** Chalk fills its MOP from what perl compiled. The loader has to fill this state by reading source, so the evaluator that writes it is new work; chalk has none.
- **Hints, `%INC` and `@INC`.** Chalk's MOP records imports but holds no lexical hint scope, no `%INC` and no `@INC`. Here they sit beside the stashes as the interpreter's state.
- **The code.** Chalk is Perl; the loader is Go. The shape is taken, not the code.

## 3. What is decided

### 3.1 The state

The loader keeps one compile-time state per load:

- **A stash per package**, not per module. A module that defines `Foo` and `Foo::Bar` writes two stashes. Each name in a stash is a sub (with its prototype, or the default where none is given), another glob slot, or unknown with a reason. `@ISA`, `@EXPORT`, `@EXPORT_OK`, `%EXPORT_TAGS` and `import` are entries like any other. Each can be literal, built up through statements the loader evaluates, or unknown.
- **`%INC`**: located, loading (in a cycle), refused, or unknown.
- **`@INC`**: the list in perl's order (§5.2a, unchanged), or a known prefix followed by unknown.
- **The hint scope**: what §5.2a and eb21 already specify (lexical, ending with its block, "maybe" both ways). It is held here rather than in each module's `tags`.

Every entry records where it was written: the source said it, a `.tpm` declared it, or the loader seeded it (CORE, the pragmas it reads natively). This matters because a `.tpm` that declares nothing about an entry is not a statement that the entry is empty. That is perigrin's "Gap until RD retires (Recommended)" applied generally.

### 3.2 Writes

Every `BEGIN`-time effect the loader evaluates is a write to the state. That covers a `use`, a `BEGIN` block, a module's top level as it loads, an `import`, a literal glob or array assignment, and an `@INC` edit. Effects are applied in perl's compile order (§5.2a's order and eadc's: a `use` inside a `BEGIN` before the block that contains it).

An effect the loader cannot evaluate writes **unknown** to every entry it may touch, with the reason:

- a computed glob name;
- a call through a variable;
- a string `eval`;
- a guard the loader cannot decide;
- a helper it cannot read.

Where it cannot bound what an effect may touch, the whole stash is unknown.

This replaces the module-wide `Dynamic` and `Opaque`. "May define subs" becomes unknown entries in the stashes the effect could reach, each with its reason.

### 3.3 Reads

What the chart and `infer` consume is read from the state at a position: the declarations, exports, prototypes and hints in force there. That covers `Result`'s `Decls`, `Hints` and `Unread`, `resolve`'s settling, and `ProjectIndex`. A read that reaches an unknown entry is a loader gap at the `use` (or `BEGIN`) that wrote it, taken as absent: "Build it as if Unread brings nothing", unchanged. A read never turns an unknown into a fact.

### 3.4 The seal

At the end of compilation the state is sealed. A write the file would make at run time (a stash change, a `require`, an `import` call outside `BEGIN`) changes nothing the parse sees, as in perl. Where the loader meets one it is noted, not applied. §5.2a's "A string `eval` at run time brings nothing, as in perl" is this rule.

### 3.5 What does not change

- §5.1's consumer API, and every goal row (G1, G1a, G5, G7, G8).
- Every ruling: what perl does is the answer, nothing is run, undetected means absent with a diagnostic, and A detects more until no gap costs an oracle site.
- What the loader detects. The scanner's existing routes become writers to the state instead of fields on a record.
- `Result`'s exported shape, so the issues and tests that read it keep their meaning. It is read out of the state rather than filled by hand. If a field has to change, that is the builder's call, recorded in the issue.

### 3.6 §9, one row added

- How the state is laid out, and how it is read at a position. One state per load, keyed as §3.1 says, is decided; the data structure is not.

## 4. What it costs, and where it lands in A

- **Order.** It lands before eb47, as perigrin directed. eadc (#780) and eb21 (#781) are merged. eb32 (recording every sub per package) is in flight and finishes as scoped. A's refinement of this amendment adds an issue ahead of eb47 that introduces the state and moves eadc's, eb21's and eb32's facts onto it with no change to any test's result. eb47, eb70 and ebd4 are then re-read to write and read the state rather than add records.
- **A regression corpus.** Every input in §1.3's table, and the open gaps' inputs (`no M` with `unimport`, a same-file `%INC` package's hints, `*M'import`), becomes a loader test asserting perl's fact or a gap at the right `use`. The perl result is recorded on 5.42.0 beside each.
- **Speed.** G7's 100 ms bound stands (perigrin: "Proceed; G7 at re-time"). The state replaces records rather than adding a layer, so no extra cost is expected. That expectation is unmeasured and G7's re-time judges it.
- **Risk.** It moves code that two merged issues just reviewed. The restructuring issue's criterion is that no existing test changes result. Anything that does is a stop to perigrin, not a fix-up.

## 5. Goals, non-goals, anti-goals

**Goals**
- Every fact the loader states is read from the state, and every entry it read was written by an effect the loader evaluated or by a `.tpm` that declared it.
- §1.3's inputs and the three open gaps each give perl 5.42.0's fact, or a gap at the `use` or `BEGIN` that wrote the entry.
- No module-wide "may define subs": each unknown names its stash, its entry where known, and its reason.

**Non-goals**
- Running perl, or any code (ruled).
- Modelling run-time state.
- A MOP for `infer`'s own types. This is the loader's compile-time state only.

**Anti-goals** (failures even if every row is green)
- An entry treated as known that no evaluated effect or declaration wrote.
- A second table of the same facts kept beside the state.
- RD extended or adapted (§6 of the accepted design, unchanged).

## 6. Open for assessment

- Whether "unknown with a reason, per entry" is the right granularity, or whether some routes (a computed glob name) honestly bound to "the whole stash" often enough that the gain over `Dynamic` is small. A count over chalk and T1 would answer it.
- Whether the hint scope belongs in this state or stays where eb21 put it, with only stashes, `%INC` and `@INC` moving.
- Whether eb47's scope shrinks once routes become writers. If so, A's refinement should say by how much rather than carry its steps unchanged.
- Whether a `.tpm`-backed module's stash is complete. A `.tpm` declares what the module exports and what callers see, not every sub it defines. `use Carp ()` records 6 subs, while perl 5.42.0 defines `Carp::caller_info`, `Carp::longmess_heavy` and about 25 more, so a qualified call to one of them reads as perl would not read it. Under §3.1 those names are absent, not unknown: the `.tpm` did not declare them. They could instead be unknown, which means a gap on any qualified name in a `.tpm` module's package, and a `.tpm` could then state that its stash is complete. Raised by eb32's review gate (finding 6).
