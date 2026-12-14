# Round 4, participant G

**Subject:** `docs/plans/2026-12-14-chart-compile-time-state-amendment.md`, revision 5, at `9e747318`.
**Read:** the change from `f2e62769`, the ledger through round 3, and my round 3 report. I checked claims against perl 5.42.0 and the loader at `origin/pu` (`c6909bfa`).

**Verdict: modify.** All four of my round 3 blocking findings are answered and released. Of the new claims checked below, all are true. One new blocking finding (G-N1) has a one-sentence fix: for two of the names in the new "Names perl calls later" list, a builder cannot find the calls.

## My open findings

### G-B1: released

Revision 5 adds to §3.2: "**Names perl calls later.** … `CORE::GLOBAL::*`; `UNIVERSAL::import` and `UNIVERSAL::unimport`; an `import` or `unimport` reached through `@ISA`; `MODIFY_*_ATTRIBUTES`; `DESTROY`; a `%SIG` handler. A write to one of these names, with a sub the loader does not read, installs an unread helper. Each later call perl makes to it is an unbounded unknown write at that call."

§3.3 extends the exception: "or a write to `CORE::GLOBAL::require` that the loader does not read, a module the loader cannot locate is a loader gap at its `use`". The goal row adds `BEGIN { *CORE::GLOBAL::require = sub {1} } use Nonexistent;`.

That answers both halves: the bound, and the "Can't locate" refusal. G-N1 below is about how two of the listed names apply, not about this finding.

### G-B2: released

§3.1 now reads: "an attribute handler (`MODIFY_CODE_ATTRIBUTES`, `MODIFY_SCALAR_ATTRIBUTES` and the rest of `MODIFY_*_ATTRIBUTES`), called wherever a sub or variable declaration carries an attribute perl does not define itself. It is called in the analysed file as well as in a module, so that declaration is compile-time code wherever it appears".

Inherited handlers are covered by "reached through `@ISA`" in §3.2. The gap goes "at the write" (§3.3), which is the declaration. The goal row adds `our $x :Foo;`. Over-reach that remains is in G-N3.

### G-B3: released

§3.2: "The name is recorded as today, as declared with what the loader cannot read unknown. For example, `BEGIN { *f = $x }` declares `f` with an unknown prototype."

§3.3: "It applies to what an unknown write may have changed; a name the write targets by name is recorded as §3.2's 'to one name' says."

The disagreement is gone, and the parse keeps today's `PrototypeKnown: false` path in `session.glob`. My suggestion that `*f = sub (...) {...}` be evaluated was not taken. That is a question of detecting more, for the issue, and not part of the finding.

### G-B4: released

§3.3: "**One gap per module, at the analysed file's `use`.** Unknown writes in a module's compile-time code, its top level included, give one gap together. … That gap is the module-wide `Dynamic` gap §3.4 keeps, and it names the writes."

§3.4: "The rule adds one more source: an unknown write in the module's own compile-time code, its top level included".

Goal 1: "no more gaps than §3.3 says: one per write in the analysed file, one per module."

The top level is now defined, and the count is defined. I checked the TA/TB example on 5.42.0: with `TA.pm` = `package TA; use TB; 1;` and `TB.pm` = `package TB; eval q{*main::h = sub {1}}; 1;`, `perl -Itl -c -e 'use TA; h 1, 2;'` gives "syntax OK". One effect on today's behaviour is in G-N2.

### Residuals

- **G-R1: kept.** §3.2 still reads "known to hold no package separator". On 5.42.0, `'` is one in a computed glob name. This belongs in the issue's criteria.
- **G-R2: partly released; the `CORE` part is kept.** Placement is answered: "It goes at the analysed file's `use` of the `.tpm`-backed module that opened the package; for a package a `.tpm` load opened, that is the first such `use` before the read". `CORE.tpm` is still a `.tpm` package, so read literally `CORE` is open, while perl's `CORE::` is closed (`CORE::nosuch is not a keyword`). There is no `use` of it, so no read-side gap can be placed. The issue should name `CORE` as closed.
- **G-R3: kept.** §6 still frames the count against G1. This is for refinement, alongside D-N2 and F-R3.
- **G-R4: kept.** §1.2 and §4 still speak of a single statement reader. eb47 has to apply the rule across `stmtReader`, the tagger, `readForest` and `packageFacts`. This is for the issue.
- **G-R5: released.** Reading the allow-list conservatively is correct, and a builder who does so produces noise, not wrong facts.
- **G-R6: released.** A10's disposition in the ledger reads G5's "a `use` gains §5.2a's diagnostic" as permitting the swap, and §3.4 names the loss: "the module-wide gap takes its place". That is enough.
- **G-R7: released.** Nothing depends on the line count.

## New claims checked (perl 5.42.0)

- `use Scalar::Util (); List::Util::max 1, 2;` gives "syntax OK". `List::Util::max 1, 2;` alone gives "Number found where operator expected … syntax error". True.
- The TA/TB example compiles. True; see G-B4.
- `BEGIN { *CORE::GLOBAL::require = sub {1} } use Nonexistent;` compiles. True; this is from round 3.
- A `%SIG` handler can define a sub that changes a later parse. True:

  ```
  perl -c -e 'use warnings; BEGIN { $SIG{__WARN__} = sub { *main::h = sub {1} } } my $x; my $x; h 1, 2;'
  -e syntax OK
  ```

  Without the second `my $x` there is no warning, and the same line is a syntax error.

## New findings

### G-N1 (blocking, one-sentence fix): `DESTROY` and `%SIG` have no call sites a builder can find

§3.2 places the unbounded write "at that call", meaning each later call perl makes to the name. That works where the call sites are syntax:

- `CORE::GLOBAL::require`: each `use` and `require`;
- `import` and `unimport`: each `use` and `no`;
- `MODIFY_*_ATTRIBUTES`: each attributed declaration.

It does not work for the other two names:

- **A `%SIG` handler.** `__WARN__` runs at any compile-time warning in the analysed file. In the example above, the call comes from `my $x; my $x;`, a statement in the main file. The loader cannot tell which statements perl warns about.
- **`DESTROY`.** It runs whenever an object is freed during compilation.

In both cases a builder cannot place "at that call". There are then two possible outcomes, and both are wrong against perl:

- **The handler's sub is one the loader reads.** Here the "unread helper" clause does not apply. In the example the handler's body is the literal `*main::h = sub {1}`, so the loader can read it. Evaluating the `BEGIN` block records `%SIG` and nothing more, and `h 1, 2` has no gap.
- **The sub is not read.** The write still gives its own gap, but §3.2 bounds that write "to one name" (`%SIG`). So `h` is not a fact that write "may have changed", and nothing covers it.

Either way the anti-goal is met, with no gap where perl defines `h`. In practice `DESTROY` mostly follows a `bless` that is already an unbounded write, and from that point everything after is covered. A `%SIG` handler is not covered that way.

**Fix:** For `DESTROY` and a `%SIG` handler, whose calls the loader cannot place, a write is an unbounded unknown write at the write itself, whether or not the loader reads the sub.

### G-N2 (residual): a repeated `use` loses its `Dynamic` line, against "No other diagnostic is removed"

Today `session.use` gives the `Dynamic` line at every `use` of a `Dynamic` module. Goal 1's "no more gaps than … one per module" removes the line from the second and later `use`s. §3.4 still says "No other diagnostic is removed", and its list of lost diagnostics has two entries, neither of which is this one.

There is also an ambiguity. A module can be `Dynamic` only from today's sources, such as its own `sub import` or a non-Exporter base, which the rule does not touch. A builder cannot tell whether "one per module" applies to that module's line too.

The fix is for §3.4 to name the line as a third lost diagnostic, and to say whether the collapse applies to every `Dynamic` line or only to those the rule adds. This changes no parse, only G5 goldens, so it is residual.

### G-N3 (residual): the attribute rule reaches further than perl does

"Wherever a sub or variable declaration carries an attribute perl does not define itself" also covers `my $x :Foo`, whose handler perl calls at run time (round 3, `t8.pl`). That over-reaches: it adds a gap but no wrong fact.

More importantly, the builder needs the list of attributes perl defines itself in 5.42.0:

- on subs: `:lvalue`, `:method`, `:prototype(...)`, `:const`;
- on variables: `:shared`;
- in the class syntax: `:isa`, and `:param`, `:reader` and `:writer` on a field (`class C { field $x :param :reader :writer; }` gives "syntax OK").

Without that list, 201 chalk files' fields would become handler calls. This belongs in the issue, but the amendment could name the source of the list: `perlsub`'s attributes, `perlclass`, and `attributes.pm`.

## Summary

| finding | disposition |
|---|---|
| G-B1, G-B2, G-B3, G-B4 | released |
| G-R5, G-R6, G-R7 | released |
| G-R2 | partly released; the `CORE` part is kept |
| G-R1, G-R3, G-R4 | kept, for refinement |
| G-N1 | new, blocking |
| G-N2, G-N3 | new, residual |

Verdict: **modify**, for G-N1 alone.
