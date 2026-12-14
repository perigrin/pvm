# Round 5, participant G

**Subject:** `docs/plans/2026-12-14-chart-compile-time-state-amendment.md`, revision 6, at `d4a3d190`.
**Read:** the change from `9e747318`, the ledger through round 4, and my round 4 report. I checked claims against perl 5.42.0 and the loader at `origin/pu` (`0e7904a1`).

**Verdict: modify.** It has one new blocking finding, with a one-clause fix. Revision 6 says a `class`'s `:isa(BASE)` "loads `BASE` as `use BASE` would". On 5.42.0 it does not: `:isa` requires `BASE` but never calls `BASE->import`. A builder following the text would import names and hints that perl does not. Every other finding of mine is released, or kept as residual for the issue.

## My open findings

### G-N1: released

§3.2 now reads: "`DESTROY` and `%SIG` handlers are the exception: perl calls them at points the loader cannot locate, such as any compile-time warning reaching `$SIG{__WARN__}`. A write of any sub to one of them is therefore an unbounded unknown write at the write itself, whether or not the loader reads the sub."

The goal row adds `use warnings; BEGIN { $SIG{__WARN__} = sub { *main::h = sub {1} } } my $x; my $x; h 1, 2;`. That is the fix I proposed, word for word in substance.

### G-N2: released

§3.3: "Where the module is also `Dynamic`, the module-wide `Dynamic` line §3.4 keeps stays beside it at a direct `use`. That line is an existing diagnostic, not the write's gap, and is not counted as one."

Goal 1: "not counting the module-wide `Dynamic` line".

The `Dynamic` line keeps today's behaviour at every direct `use`, so no diagnostic is removed. A `Dynamic` line from today's sources is unaffected. The definition gap is named as the existing "M may define a sub that is not read: …", which is at `exports.go:277` on `origin/pu`.

### G-N3: partly released; the rest kept as residual

§3.1: "It is called at compile time for a sub declaration (named, anonymous or lexical) or an `our` declaration … For a `my` or `state` declaration the handler runs at run time, so that declaration is not compile-time code: on 5.42.0, `my $x :Foo` with a handler that defines `ma` leaves `ma 1, 2` a syntax error".

I checked each case on 5.42.0:
- **At compile time:**
  - an anonymous sub (`my $c = sub :Foo {1}`), a closure included;
  - a lexical sub (`my sub ls :Foo {1}`);
  - `our @x :Foo` (`MODIFY_ARRAY_ATTRIBUTES`).
- **At run time:** `my $x :Foo` and `state $x :Foo`.

The over-reach is fixed. The other half is kept as residual for the issue: the text still does not give the list of attributes perl defines itself. These include `:isa`, plus `:param`, `:reader` and `:writer` on a field. Without the list, chalk's fields would read as handler calls.

### Residuals kept from round 4, for refinement, unchanged in revision 6

- **G-R1.** §3.2 still reads "known to hold no package separator". `'` is one on 5.42.0.
- **G-R2 (`CORE`).** `CORE.tpm` still makes `CORE` open. perl's `CORE::` is closed.
- **G-R3.** §6 still frames the count against G1.
- **G-R4.** §1.2 and §4 still say "the statement reader".

## New findings

### G-N4 (blocking, a one-clause fix): `:isa(BASE)` requires `BASE`; it does not run `BASE->import`

§3.1 says `:isa(BASE)` "loads `BASE` as `use BASE` would … It is a module load like a `use`, under the same rule". §4 lists it among eb47's statements.

On perl 5.42.0, with `ib/IsaImp.pm` holding `use v5.42; use experimental "class"; class IsaImp { sub import { no strict "refs"; *{caller()."::imp"} = sub {1} } } 1;`:

```
perl -Iib -c -e 'use v5.42; use experimental "class"; class Kid :isa(IsaImp) { imp 1, 2; }'
Number found where operator expected (Do you need to predeclare "imp"?) …
perl -Iib -c -e 'use v5.42; use experimental "class"; package Kid; use IsaImp; imp 1, 2;'
-e syntax OK
```

So `:isa` does `require BASE`, and no `import`. A builder taking "as `use BASE` would" at its word routes `:isa` through `session.use`. That runs `BASE`'s import tags (hints) and imports its exports into `Kid`, which perl does not. The loader then states a fact perl does not have, with no gap: here it reads `imp 1, 2` as a call where perl stops with a syntax error. That is wrong against perl, so it meets the brief's bar.

Three more behaviours on 5.42.0, which the same clause should carry:
- `:isa` loads nothing when `BASE` is already a class defined in the file. `class Local1 {} class Kid :isa(Local1) {}` gives "syntax OK", with no `Local1.pm` anywhere.
- `BASE` must be a class. When it is a plain package, perl refuses the file with `Class :isa attribute requires a class but "IsaBase2" is not one`.
- `:isa(BASE VERSION)` checks the version. `class Kid :isa(IsaBase 9) {}` fails with `IsaBase does not define $IsaBase::VERSION--version check failed`.

**Fix.** Replace "as `use BASE` would" with "as `require BASE` would, unless `BASE` is already a class; it calls no `import`".

The goal-row fixture has a related problem: "with `IsaBase.pm` defining `ib`". If `IsaBase.pm` is a plain package, perl refuses the file, so the test's expected answer is a refusal and not `ib`'s call. With `IsaBase.pm` as `class IsaBase { sub ib {1} }`, `class Kid :isa(IsaBase) {} IsaBase::ib 1, 2;` gives "syntax OK", and `IsaBase::ib 1, 2;` alone is a syntax error, as the revision claims. The row should say that `IsaBase.pm` declares `class IsaBase`. That part alone would be residual, but it belongs in the same sentence.

## Summary

| finding | disposition |
|---|---|
| G-N1, G-N2 | released |
| G-N3 | partly released; perl's attribute list kept as residual for the issue |
| G-R1, G-R2 (`CORE`), G-R3, G-R4 | kept, residual, for refinement |
| G-N4 | new, blocking, one-clause fix |

Verdict: **modify**, for G-N4 alone.
