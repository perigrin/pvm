**Recommendation: accept** — revision 5917614a

Participant P (perl semantics), round 7. I read the subject at `5917614a`, compared it with `08e69cf4`, and read the ledger through round 6 (`fc9148c9`). Every perl result below was observed on perl 5.42.0. Scratch files are in `/tmp/claude-0/-home-user/f57559af-f6d7-50b1-b4d1-2c3218e70a25/scratchpad/assess-cts/P/r7/`.

Every new perl claim in revision 8 holds on 5.42.0. I have no blocking findings. There is one new residual, P-R6: the list of packages perl fills at start-up is incomplete, but it is introduced with "include".

## My open findings

None of mine was blocking going into this round. Revision 8 does not answer any of my residuals, so all are kept, ledger only:

- **P6** (`import` read through `@ISA`/`UNIVERSAL`): kept. Revision 8 adds "`VERSION`, including `UNIVERSAL::VERSION`" to "Names perl calls later". That is about writing those names, not about the read of an inherited `import`.
- **P9** (`@INC` code-ref hooks): kept, untouched.
- **P-N2** (the apostrophe as package separator): kept. §3.2 still says "known to hold no package separator".
- **P-R2** (`*f = $x` does not always declare `f`): kept, untouched.
- **P-R3** (the gap count from open packages): kept. Revision 8 widens it again: "after the first load of a module from its `.tpm`, every package is open … A load is any of `use`, `no`, a compile-time `require` or `:isa`", and start-up packages are now open from the start. That is correct by perl and is a count for §6.
- **P-R4** (what counts as "a write of any sub" to `DESTROY`): kept, and widened by revision 8. It now covers "an `AUTOLOAD` that stands in for it". Read literally, every module that defines `AUTOLOAD` without a `DESTROY` becomes an unbounded write and `Dynamic`. perl does call `AUTOLOAD` for a missing `DESTROY` (below). The text errs toward a gap, so this stays residual, for eb47 and the count.
- **P-R5** (unqualified names in an open package): kept, untouched.

## Revision 8's perl claims, checked

| claim | 5.42.0 |
|---|---|
| `use VM 1; v 1, 2;` compiles when `VM`'s `VERSION` defines `v` | `VM.pm`: `sub VERSION { *main::v = sub {1}; 9 }` → deparses `v(1, 2);` |
| `BEGIN { *UNIVERSAL::VERSION = sub { *main::w = sub {1}; 9 } } use strict 1; w 1, 2;` compiles | deparses `w(1, 2);` |
| an `AUTOLOAD` stands in for `DESTROY` | `sub D::AUTOLOAD { *main::da = sub {1} } BEGIN { my $o = bless {}, "D"; } da 1, 2;` → `da(1, 2);` |
| `BEGIN { require Scalar::Util } List::Util::max 1, 2;` compiles | `&List::Util::max(1, 2);` |
| `use TS; List::Util::max 1, 2;`, with `TS.pm` holding `use Scalar::Util ();`, compiles | `&List::Util::max(1, 2);` |
| `utf8::encode 1, 2;` compiles | `utf8::encode(1, 2);` |
| `UNIVERSAL::`, `utf8::`, `re::`, `version::`, `Internals::`, `PerlIO::`, `mro::`, `Regexp::` and `DynaLoader::` hold subs before the first statement | all present under `perl -e` (subs counted below) |

## New findings

### P-R6. RESIDUAL. §3.2: the start-up package list is incomplete

These packages hold subs before the file's first statement on 5.42.0, with nothing loaded:

```
$ perl -e 'for my $p (sort grep /::$/, keys %main::) { my @s = grep { defined &{"main::$p$_"} }
    keys %{"main::$p"}; print "$p(", scalar(@s), ") " if @s }'
DynaLoader::(1) Internals::(5) PerlIO::(1) Regexp::(1) UNIVERSAL::(6) builtin::(22) constant::(1)
mro::(1) re::(5) utf8::(8) version::(33)
```

A nested walk adds `PerlIO::Layer::` (2) and `Tie::Hash::NamedCapture::` (11). §3.2's list leaves out `builtin::`, `constant::`, `PerlIO::Layer::` and `Tie::Hash::NamedCapture::`. Two of those change a parse: `Tie::Hash::NamedCapture::FETCH 1, 2;` deparses as a call, and `constant::_make_const 1, 2;` deparses as `&constant::_make_const(1), 2` (a prototyped unary). `builtin::` is seeded natively (`internal/chart/load/builtins.go`), so it is not open in practice.

The sentence says "these include", so the text does not call the list complete. A builder could still take it as complete and leave the rest closed. eb47's issue should derive the list from perl with the walk above, rather than carry it by hand. This does not change what the amendment decides.

## Verdict

**Accept.** No blocking findings from the perl-semantics lens. Kept as residuals for the ledger and eb47: P6, P9, P-N2, P-R2, P-R3, P-R4, P-R5 and P-R6.
