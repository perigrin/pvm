# Round 7, participant F: revision 8

**Subject:** `docs/plans/2026-12-14-chart-compile-time-state-amendment.md`, revision 8 at `5917614a`, read with the
ledger and minute through round 6 (`fc9148c9`). Every perl claim below was observed on perl 5.42.0. Code claims
were checked against `origin/pu`. I applied the brief's bar: a finding is blocking only if a builder following the
text would build something wrong against perl, or could not proceed.

**Verdict: accept.** I have no open blocking findings, and revision 8 adds none. I release F-R4. Everything I keep is
residual, and so is the one new finding, which eb47 can settle by measurement.

## Revision 8's perl claims, checked

| Claim | perl 5.42.0 |
|---|---|
| `use VM 1; v 1, 2;` compiles when `VM`'s `VERSION` defines `v` | syntax OK |
| `BEGIN { *UNIVERSAL::VERSION = sub { *main::w = sub {1}; 9 } } use strict 1; w 1, 2;` compiles | syntax OK |
| `:isa(BASE VERSION)` calls `VERSION` | `class K :isa(IV 1) {} iv 1, 2;` is syntax OK when `IV`'s `VERSION` defines `iv` |
| An `AUTOLOAD` stands in for a missing `DESTROY` at compile time | `BEGIN { my $o = bless [], "D" }`, with `D::AUTOLOAD` defining `f` on `DESTROY`, makes `f 1, 2` compile |
| `BEGIN { require Scalar::Util } List::Util::max 1, 2;` compiles | syntax OK |
| `use TS; List::Util::max 1, 2;`, with `TS.pm` holding `use Scalar::Util ();`, compiles | syntax OK |
| `utf8::encode 1, 2;` compiles | syntax OK |
| The packages perl fills before the first statement include `UNIVERSAL::`, `utf8::`, `re::`, `version::`, `Internals::`, `PerlIO::`, `mro::`, `Regexp::`, `DynaLoader::` | each holds subs at start-up; the list is incomplete (NR-C) |

## My findings

### Released

- **F-R4 (`CORE::` and `builtin::`): released.** §3.2: "A `.tpm` that declares one of them, as `CORE.tpm` does for
  `CORE::`, makes it backed by a `.tpm` rather than closed." That answers `CORE::`. `builtin::` is a start-up package
  and is covered by the start-up rule. What remains of it is NR-C below.

### Kept (all residual)

- **F-R1: kept.** Whether a direct call to a `.tpm`-declared or XS sub is an "unread helper" is still not said. §3.2
  is unchanged: "A string `eval`, a call through a variable, an unread helper or an unrecognised statement".
- **F-R2: kept.** §3.1's state kinds still leave out a write to `@ISA` itself.
- **F-R3: kept.** §6 still says "The count decides whether eb47's criteria need gaps the oracle corpora would feel
  under G1."
- **F-R8: kept.** §1.2 still says "`forestReader` in `internal/chart/load/begin.go`".
- **F-N4: kept.** §3.2 still says "known to hold no package separator", which should name `'` as well as `::`.
- **F-NR3: kept, and larger.** Revision 8 adds the start-up packages. For those, "it goes at the read", which is one
  gap per read with no grouping by `use`. The question of one gap per read or per opening load is still open.
- **F-NR5: kept.** §3.4's list of today's `Dynamic` sources is unchanged ("an unread `BEGIN` or write in its own
  code, a file it requires, and a `BEGIN` glob naming a same-file `%INC` package").
- **F-N2(r5) (`sub DESTROY` declarations): kept.** §3.2 still says "A write of any sub to one of them is therefore an
  unbounded unknown write at the write itself". It now also covers "an `AUTOLOAD` standing in for it", so every
  module that declares `sub AUTOLOAD` and no `DESTROY` is caught too. That widens the conservative reading. A named
  declaration is still not distinguished from a glob write.
- **F-N3(r5) (one gap together against one `unread` per write): kept.** §3.3 is unchanged: "give one gap together.
  … That gap is the definition gap eb32 added".
- **F-NR-A (any unrecorded name, or only a qualified one): kept.** §3.2 still ends "it is an unrecorded name read from
  such a package that gives a gap (§3.3)". §3.3 and goal 3 still say "qualified". This matters more now, because
  `main` is open after any `.tpm` load.
- **F-NR-B (where the gap goes for a module loaded through `:isa`): kept, narrowed.** The read-side gap is answered:
  "it goes at the analysed file's statement that led to the load (the `use`, `no`, `BEGIN` or `class` statement,
  directly or through other modules)". The write-side paragraph is unchanged: "It goes at the `use` or `no` in the
  analysed file through which the module was loaded". A module that `:isa` or a `BEGIN { require }` loads still has
  no `use` or `no` there. Use the read-side paragraph's list in both places.

## New finding on revision 8

### NR-C (residual). The start-up list is not perl 5.42.0's whole set

§3.2: "On perl 5.42.0 these include `UNIVERSAL::`, `utf8::`, `re::`, `version::`, `Internals::`, `PerlIO::`,
`mro::`, `Regexp::` and `DynaLoader::`." I walked `%main::` under plain `perl -e` on 5.42.0. These packages also
hold subs before the first statement:

| Package | Subs at start-up |
|---|---|
| `builtin::` | 22 |
| `Tie::Hash::NamedCapture::` | 11 |
| `PerlIO::Layer::` | 2 |
| `constant::` | 1 (`_make_const`) |

Two of them, checked on 5.42.0:

```
perl -MO=Deparse -e 'Tie::Hash::NamedCapture::FETCH 1, 2;'   # Tie::Hash::NamedCapture::FETCH(1, 2);
perl -MO=Deparse -e 'constant::_make_const 1, 2;'            # &constant::_make_const(1), 2;
```

"Include" marks the list as open, so the rule ("A package perl fills before the file's first statement is open from
the start") governs. But "Nothing is run", so the loader needs a fixed table. A builder who copies the listed nine
leaves `Tie::Hash::NamedCapture::` closed and reads `FETCH` as absent with no gap.

On `builtin::`, the loader's `builtins` table (`builtins.go`) records 21 names. perl holds 22, the extra one being
`builtin::import`. So `builtin::` could be called recorded rather than open, but the text should say which.

eb47 can settle all this by measuring the set on 5.42.0 into the table, with its source named. It is residual for
that reason. The set can also vary with the perl build, `PERL5OPT` and `sitecustomize`, which the table's note should
say.
