**Recommendation: accept** — revision 08e69cf4

Participant L (loader codebase), round 6. I read revision 7 at `08e69cf4` (`git diff d4a3d190 08e69cf4`), the ledger through round 5, and the loader on origin/pu (`0e7904a1`).

I re-ran revision 7's new perl claims on 5.42.0, and each holds. The `IsaBase.pm` fixture uses the statement form `class IsaBase;`, so `ib` and `import` are in `IsaBase`.

| input | perl 5.42.0 |
|---|---|
| `UNITCHECK { *main::uu = sub {1} } uu 1, 2;` | "Number found where operator expected (Do you need to predeclare "uu"?)" |
| `UC.pm` = `package UC; UNITCHECK { *main::uc2 = sub {1} } 1;`, then `use UC; uc2 1, 2;` | `syntax OK` |
| `class Kid :isa(IsaBase) {} IsaBase::ib 1, 2;` | `syntax OK` |
| the same with `imp 1, 2;`, where `imp` is defined by `IsaBase`'s `import` | "Do you need to predeclare "imp"?". The same `imp` after `use IsaBase` is `syntax OK`. |
| `class IsaBase {} class Kid :isa(IsaBase) {} IsaBase::ib 1, 2;` | predeclare error: no `IsaBase.pm` is loaded once the class is defined |
| `class Kid :isa(Plain) {}`, with `Plain.pm` a plain package | `Class :isa attribute requires a class but "Plain" is not one` |
| `class Kid :isa(IsaBase 9) {}` | `IsaBase does not define $IsaBase::VERSION--version check failed` |
| `BEGIN { *bytes::mine = sub {1} } use Data::Dumper (); bytes::import 1, 2;` | `syntax OK`. Without the `use` it is a predeclare error. |

Under this round's bar, a builder following revision 7 would neither build something wrong against perl nor be unable to proceed.

## My open findings

All six are kept. All are residual, and revision 7 answers none of them, because none was blocking.

- **L-N2 (`class` declarations): kept.** Revision 7 makes `:isa` exact: it "loads `BASE` as `require BASE` would … never calls `BASE`'s `import`". It does not touch `method`, `field … :reader` or the implicit `new`, which still remain for eb47.
- **L-N4 (`forestReader` location): kept.** §1.2 still reads "`forestReader` in `internal/chart/load/begin.go`".
- **L-R3-2 (inputs `resolve` needs): kept, for eb70.**
- **L-R4-2 (breadth of the `.tpm`-load rule): kept, and wider.** §3.2 now reads: "after the first `use` of a `.tpm`-backed module, every package is open, whether or not evaluated code has written it or a `.tpm` file exists for it." The `bytes` re-run shows that is right by perl. It also makes the rule's reach the whole program after almost any file's first `use`, so §6's count matters more.
- **L-R5-1 (`DESTROY` exception wider than perl needs): kept.** Revision 7 does not change §3.2's `DESTROY` text.
- **L-R5-2 ("one gap together" against eb32's one line per write): kept.** §3.3 is unchanged on this point.

## New findings on revision 7 (both residual)

### L-R6-1: residual. §3.2 "every package is open", and unqualified names

§3.2 now says every package is open after a `.tpm` load, and that "it is an unrecorded name read from such a package that gives a gap". `main` is one of those packages. Goal 3 and §3.3's last paragraph speak only of a *qualified* name settled in `resolve`. A builder reading §3.2 alone could gap every undeclared bareword in `main`: a filehandle, a class name before `->`, or `foo(1)`. By perl that is not wrong, because a `.tpm` module's code could define `main::foo`. But it would be the largest gap source of all. Say "qualified" in §3.2's last sentence, or let eb70 decide. This is wording.

### L-R6-2: residual. §3.1 `UNITCHECK` in a module, against the loader as it stands

The loader lists `UNITCHECK` among `laterPhasers` as a block that "define[s] no sub", and `stmtReader.read` skips `bare_statement_phaser`. So today a module's `UNITCHECK` body is passed over with no gap. That is the §1.3 shape, and the `UC.pm` re-run shows perl applies it before the `use` returns. Under revision 7, eb47 must read a module's `UNITCHECK` bodies as compile-time code at the module's end. It must also keep the analysed file's own `UNITCHECK` out, which is what `laterPhasers` does today. This is for eb47's text.

## Verdict

accept. I have no blocking finding. L-N2, L-N4, L-R3-2, L-R4-2, L-R5-1, L-R5-2, L-R6-1 and L-R6-2 go to the ledger for eb47, eb70 and §6's count.
