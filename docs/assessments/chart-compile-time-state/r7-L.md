**Recommendation: accept** — revision 5917614a

Participant L (loader codebase), round 7. I read revision 8 at `5917614a` (`git diff 08e69cf4 5917614a`), the ledger through round 6 (`fc9148c9`), and the loader on origin/pu (`0e7904a1`).

## Perl claims re-run on 5.42.0

Every new claim in revision 8 holds:

| input | perl 5.42.0 |
|---|---|
| `use VM 1; v 1, 2;`, where `VM.pm`'s `sub VERSION` defines `main::v` | `syntax OK` |
| `BEGIN { *UNIVERSAL::VERSION = sub { *main::w = sub {1}; 9 } } use strict 1; w 1, 2;` | `syntax OK` |
| `BEGIN { require Scalar::Util } List::Util::max 1, 2;` | `syntax OK` |
| `use TS; List::Util::max 1, 2;`, where `TS.pm` holds `use Scalar::Util ();` | `syntax OK` |
| `utf8::encode 1, 2;` | `syntax OK` |

The start-up packages are filled before the first statement, as §3.2 says. Counting the subs `defined &{"P::$_"}` finds over `keys %P::` at startup gives:

| package | subs at startup |
|---|---|
| `UNIVERSAL` | 6 |
| `utf8` | 8 |
| `re` | 5 |
| `version` | 33 |
| `Internals` | 5 |
| `PerlIO` | 1 |
| `mro` | 1 |
| `Regexp` | 1 |
| `DynaLoader` | 1 |
| `main` | 0 |

Under this round's bar, I find nothing in revision 8 that a builder would build wrong against perl, and nothing that stops a builder from proceeding.

## My open findings

All eight are kept. All are residual. Revision 8 answers none of them, because none of them was blocking.

- **L-N2 (`class` forms): kept.** §3.1's `:isa` now also carries `:isa(BASE VERSION)` through §3.2's `VERSION` entry. `method`, `field … :reader` and the implicit `new` are still left for eb47.
- **L-N4 (`forestReader` location): kept.** §1.2 still reads "`forestReader` in `internal/chart/load/begin.go`".
- **L-R3-2 (`resolve`'s inputs): kept, for eb70.** Revision 8 adds a third kind of open package, the start-up packages, and a new gap position for it: "For a package perl fills at start-up, it goes at the read". `resolve` therefore also needs to know the start-up package set, and must give a gap at the site of the read, not at a `use`.
- **L-R4-2 (breadth of the `.tpm`-load rule): kept, and wider.** §3.2 now says: "A load is any of `use`, `no`, a compile-time `require` or `:isa`, in the analysed file or in a module it loads, directly or through other modules." The re-run above confirms this. With 55 embedded `.tpm` files, nearly every program opens every package after its first load. §6's count matters more.
- **L-R5-1 (`DESTROY` wider than perl needs): kept, and wider.** Revision 8 adds "an `AUTOLOAD` that stands in for it" to the unbounded-at-the-write exception. That is right by perl: perl calls `AUTOLOAD` for a missing `DESTROY`. It carries the same over-reach as `DESTROY`. A call happens at compile time only for an object that compile-time code created and freed. In perl 5.42.0's library, 17 of the 28 modules that declare `sub AUTOLOAD` declare no `DESTROY` (`grep -rlE '^\s*sub\s+AUTOLOAD\b'`). Those 17 now join the 57 `DESTROY` modules as unbounded and `Dynamic`. chalk has none. This is a gap count, not a wrong fact.
- **L-R5-2 ("one gap together" against eb32's one line per write): kept.** §3.3 is unchanged on this point.
- **L-R6-1 (unqualified names): kept.** §3.2's last sentence still reads: "it is an unrecorded name read from such a package that gives a gap". The only open packages it covers are those after a `.tpm` load. §3.3 and goal 3 both say "qualified". Revision 8's new start-up paragraph opens no package that unqualified words resolve to, because `main` holds no subs at startup. So the risk is unchanged, and it is still wording.
- **L-R6-2 (module `UNITCHECK`): kept, for eb47.** The loader still lists `UNITCHECK` in `laterPhasers`.

## New findings on revision 8

### L-R7-1: residual. §3.2's start-up packages and `builtin::`

The list "include[s]" nine packages and is not exhaustive. perl 5.42.0 also fills `builtin::` at startup, with 22 subs. The loader records 21 of them as `builtins` (`builtins.go`, held equal to RD's by `TestLoaderBuiltinsMatchRD`); the one not recorded is `import`. A builder could mark `builtin::` open, which would gap an unrecorded `builtin::x`. Or it could mark it closed, because its subs are recorded. Neither choice is wrong against perl: open gives a gap, and closed is right because the table is complete for subs a qualified name would call. eb47's text can name it.

## Verdict

accept. I have no blocking finding. L-N2, L-N4, L-R3-2, L-R4-2, L-R5-1, L-R5-2, L-R6-1, L-R6-2 and L-R7-1 go to the ledger.
