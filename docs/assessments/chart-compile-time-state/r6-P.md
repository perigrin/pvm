**Recommendation: accept** — revision 08e69cf4

Participant P (perl semantics), round 6. I read the subject at `08e69cf4`, compared it with `d4a3d190`, and read the ledger through round 5. Every perl result below was observed on perl 5.42.0. Scratch files are in `/tmp/claude-0/-home-user/f57559af-f6d7-50b1-b4d1-2c3218e70a25/scratchpad/assess-cts/P/`.

Revision 7 fixes P-N5 as proposed, and its three new perl claims hold on 5.42.0. I have no blocking findings.

## My open findings

**P-N5 (blocking): released.** §3.1 now reads: "a `class` declaration's `:isa(BASE)`. It loads `BASE` as `require BASE` would, so `BASE`'s top level runs. It loads nothing when a class `BASE` is already defined. It never calls `BASE`'s `import`, and a version after `BASE` is a `VERSION` check … The base must be a class: a plain package is a compile error". That is what I observed in round 5. §5 also adds the import-not-called input as a goal.

**P6, P9, P-N2, P-R2, P-R3, P-R4 (residual): kept, ledger only.** Revision 7 does not touch them, and none blocks under this round's bar. One note on P-R3: revision 7 widens the open-package rule to "every package is open" after the first `.tpm`-backed `use`. That raises the gap count P-R3 asks §6 to measure. It does not change what perl does.

## Revision 7's perl claims, checked

| claim | 5.42.0 |
|---|---|
| `UNITCHECK { *main::uu = sub {1} } uu 1, 2;` in the analysed file is a syntax error | `Number found where operator expected (Do you need to predeclare "uu"?) … near "uu 1"` |
| `BEGIN { *bytes::mine = sub {1} } use Data::Dumper (); bytes::import 1, 2;` compiles, and is a syntax error without the `use` | deparses `bytes::import(1, 2);`; without the `use`, `Number found where operator expected (Do you need to predeclare "bytes::import"?)` |
| `:isa` never calls `import` | `class Kid :isa(IsaBase) {} imp 1, 2;` is a syntax error, where `use IsaBase; imp 1, 2;` compiles (round 5) |

The `UNITCHECK` split is right in both directions. A module's `UNITCHECK` writes the user's state (round 1: `use U; uf 1, 2;` compiles). A `UNITCHECK` inside a string `eval` run at `BEGIN` also takes effect before the rest of the file is parsed (`BEGIN { eval q{UNITCHECK { *main::ue = sub {1} } 1} } ue 1, 2;` compiles). That case is already an unbounded write as a string `eval`, so the text needs nothing more.

## New findings

### P-R5. RESIDUAL. §3.2/§3.3: an unqualified name in an open package

With every package open after a `.tpm`-backed `use`, §3.3 gives the read gap for "a qualified name read from an open package". A module's top level can also write the user's own package without any `import`, as `TL.pm` did in round 1 (`*main::tl = sub {1}` at top level; `use TL; tl 1, 2;` compiles). If that module is `.tpm`-backed, an unqualified `tl 1, 2` reads as absent with no gap, because the name is not qualified. This is rare: a `.tpm` already declares what callers see, and a write into the caller's package is normally the `import` the `.tpm` declares. Whether unqualified reads in an open current package also gap, at the cost of a gap on most barewords after any `.tpm` use, is a count for §6 and a choice for eb47. It does not change what the amendment decides.

## Verdict

**Accept.** No blocking findings from the perl-semantics lens. Released: P-N5. Kept as residuals for the ledger and eb47: P6, P9, P-N2, P-R2, P-R3, P-R4 and P-R5.
