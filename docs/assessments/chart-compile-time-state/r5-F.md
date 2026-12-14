# Round 5, participant F: revision 6

**Subject:** `docs/plans/2026-12-14-chart-compile-time-state-amendment.md`, revision 6 at `d4a3d190`, read with the
ledger and minute through round 4. Every perl claim below was observed on perl 5.42.0. Code claims were checked
against `origin/pu`. I applied the brief's bar: a finding is blocking only if a builder following the text would
build something wrong against perl, or could not proceed.

**Verdict: modify.** Revision 6 adds one new blocking defect. §3.1 says a `class` declaration's `:isa(BASE)` loads
BASE "as `use BASE` would", but on 5.42.0 `:isa` does not call `BASE->import`. A builder following the text would
import names perl does not import (N1). The fix is one sentence. With it, I would accept.

## Revision 6's perl claims, checked

| Claim | perl 5.42.0 |
|---|---|
| `use warnings; BEGIN { $SIG{__WARN__} = sub { *main::h = sub {1} } } my $x; my $x; h 1, 2;` compiles | syntax OK; without the `BEGIN`, a syntax error near "h 1" |
| `my $x :Foo` with a handler that defines `ma` leaves `ma 1, 2` a syntax error | confirmed |
| An attribute handler runs at compile time for anonymous and lexical subs | `my $c = sub :Foo {}` and `my sub g :Foo {}` each make a later `f 1, 2` parse |
| `class K2 :isa(NoSuchBase) {}` fails with "Can't locate NoSuchBase.pm" | confirmed |
| "a sub `BASE.pm` defines is callable after `class Kid :isa(BASE) {}`" | only if `BASE.pm` declares `class BASE`; see N1 |
| eb32's definition gap reads "M may define a sub that is not read: …" | `exports.go`, the loop over `facts.subGaps` |

## My findings

### Released

- **F-NR4 (`my $x :Foo`): released.** §3.1: "For a `my` or `state` declaration the handler runs at run time, so that
  declaration is not compile-time code."

### Kept (all residual; none is touched by revision 6)

- **F-R1: kept.** Whether a direct call to a `.tpm`-declared or XS sub is an "unread helper" is still not said. §3.2
  uses the term only for "Names perl calls later".
- **F-R2: kept.** §3.1's state kinds are still "definitions and exports, `%INC`, `@INC`, hints and lexically scoped
  names". A write to `@ISA` itself is not among them.
- **F-R3: kept.** §6 is unchanged: "The count decides whether eb47's criteria need gaps the oracle corpora would feel
  under G1."
- **F-R4: kept.** Whether `CORE::` and `builtin::` count as `.tpm`-backed is not said.
- **F-R8: kept.** §1.2 still says "`forestReader` in `internal/chart/load/begin.go`".
- **F-N4: kept.** §3.2 still says "known to hold no package separator", which should name `'` as well as `::`.
- **F-NR1: kept.** §3.2 still says "and no `.tpm` declares", where it should be "no `.tpm` loaded so far declares".
- **F-NR2: kept.** §3.2 still says "every package that evaluated code has not written", and that boundary is still
  not stated as a trust boundary.
- **F-NR3: kept.** §3.3 still says "the read gives the gap", with no count per read or per opening `use`.
- **F-NR5: kept.** §3.4 still lists today's `Dynamic` sources as "an unread `BEGIN` or write in its own code, a file
  it requires, and a `BEGIN` glob naming a same-file `%INC` package". The list leaves out the module's own `import`,
  a base other than Exporter, a computed `@ISA` and a computed glob. "Every source … stays" still governs.

## New findings on revision 6

### N1 (blocking). `:isa(BASE)` is a `require`, not a `use`: it does not import

§3.1 says `:isa(BASE)` "loads `BASE` as `use BASE` would" and "is a module load like a `use`, under the same rule".
On 5.42.0, `:isa` loads BASE only when it is not already a class, it never calls `BASE->import`, and a version
argument runs a `VERSION` check. Here `IB3.pm` declares `class IB3 {}` and gives package `IB3` an `import` that
defines `f` in its caller:

```
perl -I. -c -e 'use v5.42; use experimental "class"; class Kid :isa(IB3) {} f 1, 2;'   # Number found where operator expected … near "f 1"
perl -I. -c -e 'use v5.42; use experimental "class"; use IB3; f 1, 2;'                 # syntax OK
perl -I. -c -e 'use v5.42; use experimental "class"; class Kid :isa(IB3 9) {}'         # IB3 does not define $IB3::VERSION--version check failed
perl -c -e 'use v5.42; use experimental "class"; class Base {} class Kid :isa(Base) {} 1'   # syntax OK: a class already defined is not loaded
```

A builder applying "as `use BASE` would" runs IB3's import tags and declares `f`. The chart then reads `f 1, 2` as a
call, where perl refuses it. That is a wrong fact. Proposed wording: "loads `BASE` as `require BASE` would, when
`BASE` is not already a class: its top level runs under the rule, its `import` is not called, and a version argument
is a `VERSION` check."

Goal 2's example has a related wording problem. It is `class Kid :isa(IsaBase) {} IsaBase::ib 1, 2;`, "with
`IsaBase.pm` defining `ib`". If `IsaBase.pm` holds only `package IsaBase; sub ib {1}`, perl 5.42.0 stops with
`Class :isa attribute requires a class but "IsaBase" is not one`. The example needs `IsaBase.pm` to declare `class
IsaBase`. That part is residual: the builder's test will show it.

### N2 (residual). Whether a `sub DESTROY` declaration is a "write" to `DESTROY`

§3.2: "A write of any sub to one of them is therefore an unbounded unknown write at the write itself, whether or not
the loader reads the sub." Read literally, every module that declares `sub DESTROY { … }` is unbounded, `Dynamic` and
gapped. That is common in OO modules. It is not wrong against perl, only conservative.

It is also not needed. A `DESTROY` can only run at compile time on an object created at compile time. Creating one
means a call (`->new`, `bless`), which §3.1 already keeps off the allow-list as a form "that may call user code
implicitly". Proposed: say that a named `sub DESTROY` declaration is not such a write, and that a glob or computed
write to `DESTROY` or `%SIG` is. Otherwise, count it with §6.

### N3 (residual). "One gap together" against eb32's one `unread` per write

§3.3 says a module's writes "give one gap together. … That gap is the definition gap eb32 added". On `origin/pu`,
`exports.go` adds one `Unread` per entry in `e.facts.subGaps`, so a module with three unread writes gives three lines
at the `use`. Either eb47 merges them into one line naming the writes, or §3.3 and goal 1 should say "one gap per
unread write, at the `use`". eb47 can settle this without changing what the amendment decides.
