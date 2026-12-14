# Round 3, participant G: fresh reader

**Subject:** `docs/plans/2026-12-14-chart-compile-time-state-amendment.md`, revision 4, at `f2e62769`.
**Read against:** the accepted design's §3 goal rows, §5.2 and §5.2a. The rulings file's last entry, "The amendment's direction after round 1". The loader at `origin/pu` (`c6909bfa`), `internal/chart/load`, plus `forest/resolve.go`, `parse/loader_differential_test.go` and `chart/cmd/ratchet/oracle.go`. perl 5.42.0.
**Not read before writing:** the ledger and the earlier round reports.

**Verdict: modify.** The direction is sound and matches the ruling ("Rule now, model later (Recommended)"). The amendment keeps `Dynamic`/`Opaque` module-wide, which the ruling says stay until C. Its perl claims check out. A builder could not, however, implement it in eb47 without coming back, for four reasons (B1–B4). Two of them (B1, B2) would ship results that are wrong against perl, with no gap.

## Claims checked and found true (perl 5.42.0 unless noted)

- §1.1's example compiles, and `g 1, 2` deparses as a list-operator call. Without the `BEGIN` line perl stops with "Can't locate M.pm". Without both lines it is a syntax error at line 3, near "g 1".
- All five implicit callers in §3.1 define a sub that changes a later parse. I checked each with `perl -c` (scratch files `t1.pl`–`t5.pl`):
  - `MODIFY_CODE_ATTRIBUTES`;
  - `DESTROY` at the end of a `BEGIN` block;
  - `DESTROY` of a `%^H` value at the end of a block;
  - an `overload::constant` handler;
  - a tied `FETCH` inside a `BEGIN` block.
- `use Carp ()` leaves 31 subs in `Carp::`. `Carp.tpm` names 6.
- `*{"M::$x"}` with `$x = "X::y"` defines `M::X::y`.
- The goal-row inputs behave as claimed:
  - `BEGIN { $main::{PI} = \3 }` gives `PI` the prototype `""`.
  - `sub f {1} BEGIN { delete $main::{f} } f 1, 2;` is a syntax error.
  - `BEGIN { eval q{unshift @INC, "lib"} } use Foo;` finds `lib/Foo.pm`.
  - `BEGIN { *UNIVERSAL::import = sub {...} } use Foo; h 1, 2;` compiles, with `h` imported.
- `exports.go` gives "does not export X, so it is not imported" only when `!facts.Dynamic`, as §3.4 says.
- A `Dynamic` module gives its module-wide `Unread` at every `use` (`session.use`).
- The rulings quoted in the header match `rulings.md` word for word.

## Blocking

### B1. "To one name" is unsound for names perl calls at compile time

§3.2 bounds a write with a known target to that one name. §3.3 lifts "Can't locate" only after a write to `@INC` or `%INC`. Some names are ones perl itself calls later in the compile. For those, a write's effect is not confined to the name:
- `CORE::GLOBAL::require`, which every later `use` and `require` goes through;
- `UNIVERSAL::import` and `unimport`;
- an `import` reached through `@ISA`;
- `MODIFY_*_ATTRIBUTES`;
- `DESTROY`.

On 5.42.0:

```
perl -c -e 'BEGIN { *CORE::GLOBAL::require = sub {1} } use Nonexistent;'
-e syntax OK
perl -c -e 'BEGIN { *CORE::GLOBAL::require = sub { *{"main::h"} = sub {1}; 1 } } use Whatever; h 1, 2;'
-e syntax OK
```

Under §3.2 and §3.3 as written, the first write reaches only `CORE::GLOBAL::require`. The "Can't locate" exception does not apply, so the loader refuses the file with "Can't locate Nonexistent.pm", a compile error perl does not give. Until B's recovery that refusal is the file's only diagnostic (§5.2a), so even the write's own gap is not shown.

If the builder instead evaluates the glob in full (target known, an anonymous sub as the value), there is no unknown write at all. Every later `use` is then loaded as if no override existed. That breaks the anti-goal "a fact that an unknown write may have changed, read with no gap".

This idiom is in an oracle corpus: `perlgit/op/override.t` line 31 is `BEGIN { *CORE::GLOBAL::require = sub { $r = shift; 1; } }`. Its later `use`s are inside string `eval`s, so today it costs nothing, but the shape is real. The goal row `*UNIVERSAL::import` shows the author knows of this class of name, but §3.2 does not say it.

**Fix.** Name these names. A write to any of them, with a known value or not, is unbounded unless the loader also sends the later calls through it. "Can't locate" is lifted after a write to `CORE::GLOBAL::require`, as it is after an `@INC` or `%INC` write.

### B2. Attribute handlers are named, but their call sites are outside the reader

§3.1 counts `MODIFY_CODE_ATTRIBUTES` as compile-time code. What calls it is any named sub declared with a non-built-in attribute, anywhere in the file: the main file's top level, or a named sub nested in another sub's body (`t1.pl`, `t10.pl`). None of those places is on §3.1's list, and the statement reader never visits them. Its `stmtReader.read` covers only `BEGIN` bodies and, for a loaded file, the top level.

The handler is usually a declared or inherited sub (`t6.pl` inherits it through `BEGIN { our @ISA = ('P') }`), not a statement that runs. So no statement writes unknown. §3.3 places a gap "at the statement that wrote unknown", or at the `use` that loaded or ran it. Neither describes this case. A builder who implements §3.1 as written ships `t1.pl` with no gap: the loader reads `h` as undeclared, and perl reads it as a call.

The list is also incomplete. `our $x :Foo` calls `MODIFY_SCALAR_ATTRIBUTES` at compile time (`t9.pl` compiles `h 1, 2` through it), and the same holds for ARRAY and HASH. `my $x :Foo` does not: it runs at run time.

**Fix.** Say that a declaration with a non-built-in attribute (a named sub, or `our`) is a place where compile-time code runs, wherever it sits. The handler it resolves to, through `@ISA`, is read or is an unbounded unknown write, and the gap goes at that declaration.

### B3. A write with a known target and an unknown value: §3.3 and §3.4 disagree

Today `session.glob` handles `BEGIN { *f = $x }` and `BEGIN { *f = sub {...} }` the same way: `isVariableRef` is false and the target is `""`. It declares `f` with `PrototypeKnown: false` and an `Unread`. `forest/resolve.go` `lookup` then returns `unknown` for `f`, which keeps every reading.

The amendment's §3.2 says such a write "reaches that name". §3.3 says the parse "goes on as if the write brought nothing", which means `f` is not declared. §3.4 says "What changes is detection" and that `Facts` are unchanged. Taking §3.3 literally changes the parse: `f 1, 2` moves from every reading to the undeclared reading alone, which drops perl's reading whenever `$x` holds code. That is the G1 risk the "Detect more" ruling exists for, and §3.4 says it cannot happen. Taking §3.4 literally contradicts §3.3. eb47 rewrites "globs in BEGIN" (§4), so the builder meets this on the first statement.

**Fix.** State whether a known-target write declares the name with an unknown prototype, as today, or brings nothing. If it brings nothing, take "only detection changes" out of §3.4. Separately, `*f = sub (...) {...}` has a value the loader can read, and should be evaluated rather than left unknown.

### B4. "Exactly one gap" against `Dynamic`'s gap at every `use`; "its own compile-time code" is undefined

The goal says an unknown write "gives exactly one gap". §3.3 adds that reads give no further diagnostic. §3.4 keeps `Dynamic` and its module-wide gap, and says a module is `Dynamic` "when an unknown write in its own compile-time code" reaches its packages or is unbounded.

§3.1 counts a module's top level as compile-time code, of the file that loads it. From the module's own side, though, that top level is its run time. So "its own compile-time code" can be read two ways:

- **It includes the module's top level.** An unknown write there makes the module `Dynamic`, and `session.use` gives the `Dynamic` gap at every `use` of the module, while perl runs the top level once. Two uses of the module give two gaps for one write, against "exactly one". Every module with one unrecognised top-level statement also flips `Dynamic`. Every such flip adds a line to `rd-differences.txt` and removes "does not export X" for that module.
- **It covers only the module's own `BEGIN` blocks, `use`s and `import`.** Then a top-level write that defines subs in the module's own package leaves the module non-`Dynamic`. "does not export X" can then fire for a name that write made exportable.

Either way the result is a gap, not a wrong fact. But the two readings differ by hundreds of `rd-differences.txt` lines, and §3.4 makes any line that changes "for any other reason" a stop to perigrin. The builder cannot tell which lines are "the rule's".

**Fix.** Define "its own compile-time code" for a module's top level. Then either say that the `Dynamic` gap at a later `use` is not a gap "for that write", or reword the goal row to "at least one gap at the write, and none added by a read".

## Residual

- **R1. `'` is a package separator in a computed glob name on 5.42.0.** `my $x = "a'b"; *{"M::$x"} = sub {1}` defines `M::a::b`. §3.2's "known to hold no package separator" should say so, or a builder will check only `::`. §1.3 mentions `Q'R`, but §3.2 does not.
- **R2. `.tpm` packages being open is underspecified at its edges.**
  - `CORE.tpm` backs `CORE`, so read literally `CORE` is open. perl's `CORE::` is closed (`CORE::nosuch is not a keyword`). No `use CORE` exists to carry the gap.
  - When a `.tpm` module was loaded by another module, or was never `use`d, "at the `use` of the module the `.tpm` declares" has no place to put the gap. "Backed by a `.tpm`" should mean "loaded in this session", and the gap should go up to the top-level file's `use`, as §3.3's first paragraph does for writes.
  - This extends "Gap until RD retires" from hints to definitions. The amendment labels it as the orchestrator's own proposal, not perigrin's ruling, and that is right. It does not conflict with "a `.tpm` governs where present": a `.tpm` is a forward declaration, and an unrecorded name is not present in it.
- **R3. §6 sets the count question against G1, but the rule cannot move G1.**
  - Why it cannot: `Result.Unread` feeds nothing the parse reads. Outside the loader it is read only by the ratchet's `lostCause`. New gaps change no reading. The only exception is a "Can't locate" refusal that becomes a gap, and that turns a refused file into an accepted one.
  - What it does cost: churn in `psc`'s diagnostics under G5, and in `rd-differences.txt`.
  - What else will need gaps: the case certain to need them is chalk's own class syntax, more than Moo. `class X :isa(Y) { field $f :param :reader; method m {...} }` sits at a module's top level. `:isa` requires the parent, and `:reader` and `method` define subs. `readForest` reads none of this, and `stmtReader` does not list `bare_statement_class_definition` among the kinds it passes over. Under the rule, almost every chalk module carries an unknown write, which gives a gap at every `use Chalk::…`. XS bootstrap (`XSLoader::load`) is in the same position.
  - When to measure: before eb47's criteria are written.
- **R4. §1.2 describes the readers imprecisely.**
  - `forestReader` is defined in `forest.go`. The statement reader is `stmtReader`, in `begin.go`.
  - A `BEGIN { push @EXPORT ... }` is not evaluated. `packageFacts`' token scan marks the package `Dynamic` instead.
  - At a loaded file's top level, `stmtReader.read(root, false)` drops even `mayDefine`'s reasons, so the deny-list is weaker there than §1.2 says.
  - The rule has to apply across four readers: `stmtReader`, the tagger (`tagImport`/`tagTop`), `readForest` and `packageFacts`. A statement counts as "evaluated" if any of them evaluates it. §4 speaks of "the statement reader" in the singular.
- **R5. The allow-list is broad but usable.** Case 5 ("an overloaded or tied value used in an expression") keeps almost any expression that reads a variable off the allow-list. Keeping the list to literal forms is correct and conservative. It adds noise, not wrong facts. This is worth one sentence so that the builder does not try to prove variables untied.
- **R6. G5 lists the analysis results that may change.** Gaining a loader gap is on that list. Losing "does not export X" is not. Today this has no effect, because `psc` is not yet on the chart. §3.4 should say so, or cite the clause of G5 that permits the loss.
- **R7. The line count does not match today's loader.** "3,288 of the loader's 3,790 non-test lines" is round 1's figure. The non-test `.go` files in `internal/chart/load` at `origin/pu` `c6909bfa` total 3,525 lines. Nothing depends on the figure.

## Answer to the question

- **Implementable in eb47 without perigrin?** Not yet. B3 and B4 force the builder to choose between two sections. B1 and B2 leave cases the amendment says are in scope with no mechanism. Each fix is a sentence or two and needs no new ruling: B1 and B2 follow from "what does Perl do?", and B3 and B4 are definitions.
- **Correct against perl?** Not with B1 and B2 open. `BEGIN { *CORE::GLOBAL::require = sub {1} } use Nonexistent;` would be refused where perl compiles. `sub MODIFY_CODE_ATTRIBUTES {...} sub x :Foo {} h 1, 2;` would get no gap while `h` changes meaning.
- **The read-side gap in `resolve`.** It can be built once R2's edges are settled. It depends on A lifting `resolve`'s shortcut for qualified names (`lookup` returns `unknown` for any qualified name today), which the accepted §5.2a already schedules.
- **Rulings.** Nothing contradicts an accepted ruling.

Scratch evidence: `/tmp/claude-0/-home-user/f57559af-f6d7-50b1-b4d1-2c3218e70a25/scratchpad/t1.pl` … `t10.pl`.
