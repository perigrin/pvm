# Round 6, participant G

**Subject:** `docs/plans/2026-12-14-chart-compile-time-state-amendment.md`, revision 7, at `08e69cf4`.
**Read:** the change from `d4a3d190`, the ledger through round 5, and my round 5 report. I checked claims against perl 5.42.0.

**Verdict: accept.** My one open blocking finding, G-N4, is answered and released. Every new perl claim in revision 7 holds on 5.42.0. I have no new blocking findings, and my residuals stay in the ledger for eb47's issue and refinement.

## My open findings

### G-N4: released

§3.1 now reads: "a `class` declaration's `:isa(BASE)`. It loads `BASE` as `require BASE` would, so `BASE`'s top level runs. It loads nothing when a class `BASE` is already defined. It never calls `BASE`'s `import`, and a version after `BASE` is a `VERSION` check. … The base must be a class: a plain package is a compile error".

The goal row now reads: "under `use feature "class"`, `class Kid :isa(IsaBase) {} IsaBase::ib 1, 2;`, with `IsaBase.pm` declaring `class IsaBase` and defining `ib`; the same with a sub that `IsaBase`'s `import` defines, which perl does not import".

That is the clause I proposed, together with the three behaviours I asked it to carry, and the fixture correction. The goal row also names `use feature "class"`, which it needs: on 5.42.0, `use v5.42` alone does not enable `class` (`Bareword found where operator expected … near "class Local1"`).

### Residuals: kept, for refinement

- **G-R1.** §3.2 still reads "known to hold no package separator". `'` is one on 5.42.0.
- **G-R2 (`CORE`).** This now follows from the text rather than from a reading of it. §3.2's new sentence says "after the first `use` of a `.tpm`-backed module, every package is open, whether or not evaluated code has written it or a `.tpm` file exists for it". That includes `CORE`, whose names perl fixes: `CORE::nosuch is not a keyword`. Under the rule, `CORE::nosuch` after a `use Carp` gives a gap where perl gives a compile error. The result is a gap, not a wrong fact, so this stays residual. The issue should treat `CORE` as closed.
- **G-R3.** §6 still sets the count against G1.
- **G-R4.** §1.2 and §4 still say "the statement reader".
- **G-N3 (perl's own attribute list).** §3.1 still says "an attribute perl does not define itself" without the list: `:lvalue`, `:method`, `:prototype`, `:const`, `:shared`, and the class syntax's `:isa`, `:param`, `:reader` and `:writer`. This belongs in the issue.

## Revision 7's new claims, checked on 5.42.0

| claim | result |
|---|---|
| `UNITCHECK { *main::uu = sub {1} } uu 1, 2;` in the analysed file is a syntax error | true ("Number found where operator expected … near \"uu 1\"") |
| A `UNITCHECK` in a module runs before the `use` that loaded it returns | true: `ib/UC.pm` = `package UC; UNITCHECK { *main::uu = sub {1} } 1;`; `use UC; uu 1, 2;` gives "syntax OK" |
| `BEGIN { *bytes::mine = sub {1} } use Data::Dumper (); bytes::import 1, 2;` compiles, and without the `use` it is a syntax error | true, both |
| `:isa` behaviour | true, each as checked in round 5 (`r5-G.md`) |

One case is not new: a `UNITCHECK` inside a compile-time string `eval` (`BEGIN { eval q{UNITCHECK { *main::ev = sub {1} }} } ev 1, 2;` gives "syntax OK"). It is already covered, because a string `eval` is an unbounded write.

## New findings

**G-N5 (residual): every package open after one `.tpm` use multiplies the read-side gaps.**

Packages that become open:
- §3.2 now opens every package after the first `use` of any `.tpm`-backed module.
- The shipped `.tpm` files include `Carp`, `Exporter`, `Test::More`, `Scalar::Util` and `List::Util`, so in practice every package is open from early in most files.

Gaps that follow:
- Every unrecorded qualified name that `resolve` reads from then on gives a read-side gap.
- A16 already asks how many there are. The gap count is the open question: one per name per `use`, or one per read.

Why it is residual:
- The `bytes::import` example justifies the rule, and it produces gaps, not wrong facts.
- What remains is the gap count and G5's goldens, which the issue settles.
- It strengthens D-N2, F-R3 and G-R3: §6's count should be measured before eb47's criteria are written.

## Summary

| finding | disposition |
|---|---|
| G-N4 | released |
| G-R1, G-R2 (`CORE`), G-R3, G-R4, G-N3 (attribute list) | kept, residual, for refinement |
| G-N5 | new, residual |

Verdict: **accept**.
