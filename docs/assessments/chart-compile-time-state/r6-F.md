# Round 6, participant F: revision 7

**Subject:** `docs/plans/2026-12-14-chart-compile-time-state-amendment.md`, revision 7 at `08e69cf4`, read with the
ledger and minute through round 5. Every perl claim below was observed on perl 5.42.0. I applied the brief's bar: a
finding is blocking only if a builder following the text would build something wrong against perl, or could not
proceed.

**Verdict: accept.** I have no open blocking findings, and revision 7 adds none. What I keep, and the two new
findings, are residual: eb47's issue or its refinement can settle each one without changing what the amendment
decides.

## Revision 7's perl claims, checked

| Claim | perl 5.42.0 |
|---|---|
| `UNITCHECK { *main::uu = sub {1} } uu 1, 2;` in the analysed file is a syntax error | confirmed ("Number found where operator expected … near "uu 1"") |
| A module's `UNITCHECK` runs before the `use` that loaded it returns | `U.pm` holding `UNITCHECK { *main::uu = sub {1} }`: `use U; uu 1, 2;` is syntax OK |
| `BEGIN { *bytes::mine = sub {1} } use Data::Dumper (); bytes::import 1, 2;` compiles; without the `use`, a syntax error | confirmed |
| A sub in class `IsaBase` is callable after `class Kid :isa(IsaBase) {}`; one that `IsaBase`'s `import` would define is not | confirmed: `IsaBase::ib 1, 2` is syntax OK and `f 1, 2` is "Number found where operator expected" |
| `:isa` under `use feature "class"` alone | syntax OK |

## My findings

### Released

- **F-N1(r5) (`:isa` read as a `use`): released.** §3.1: "It loads `BASE` as `require BASE` would, so `BASE`'s top
  level runs. It loads nothing when a class `BASE` is already defined. It never calls `BASE`'s `import`, and a version
  after `BASE` is a `VERSION` check." Goal 2 now has "the same with a sub that `IsaBase`'s `import` defines, which perl
  does not import", and the example declares `class IsaBase`. All of this matches what I observed.
- **F-NR1 ("no `.tpm` declares"): released.** §3.2: "every package is open, whether or not evaluated code has written
  it or a `.tpm` file exists for it."
- **F-NR2 (packages written by evaluated code stayed closed): released.** That is the same sentence. The `bytes`
  example is the realistic form of my contrived case, and it holds on 5.42.0. "Names already recorded keep their
  facts" keeps the readings safe.

### Kept (all residual; revision 7 does not touch them)

- **F-R1: kept.** Whether a direct call to a `.tpm`-declared or XS sub is an "unread helper" is still not said.
- **F-R2: kept.** §3.1's state kinds still leave out a write to `@ISA` itself.
- **F-R3: kept.** §6 still says "The count decides whether eb47's criteria need gaps the oracle corpora would feel
  under G1."
- **F-R4: kept.** Whether `CORE::` and `builtin::` count as open is still unsaid. Under revision 7's "every package is
  open" they now are. perl fixes those names, so opening them only adds gaps.
- **F-R8: kept.** §1.2 still says "`forestReader` in `internal/chart/load/begin.go`".
- **F-N4: kept.** §3.2 still says "known to hold no package separator", which should name `'` as well as `::`.
- **F-NR3: kept, and larger.** Revision 7 opens every package after the first `.tpm` `use`. So every unrecorded
  qualified name read after it gives a read gap, and §3.3 still does not say whether that is one gap per read or one
  per opening `use`. Settle this with §6's count. NR-A below adds to it.
- **F-NR5: kept.** §3.4's list of today's `Dynamic` sources is unchanged and still leaves out the module's own
  `import`, a base other than Exporter, a computed `@ISA` and a computed glob.
- **F-N2(r5) (`sub DESTROY` declarations): kept.** §3.2 is unchanged: "A write of any sub to one of them is therefore
  an unbounded unknown write at the write itself."
- **F-N3(r5) (one gap together against one `unread` per write): kept.** §3.3 is unchanged: "give one gap together.
  … That gap is the definition gap eb32 added".

## New findings on revision 7 (both residual)

### NR-A. §3.2 gives a read gap for any unrecorded name; §3.3 and goal 3 only for a qualified one

§3.2's new last sentence reads: "it is an unrecorded name read from such a package that gives a gap (§3.3)". "Every
package" includes `main`. §3.3's paragraph and goal 3 say "a qualified name". Read by §3.2, every undeclared
unqualified bareword in `main` after `use Carp` gives a gap, such as a class name before `->` or a bareword used as a
filehandle. Read by §3.3, only qualified names do. Neither reading gives a wrong fact, since the name is absent
either way, but the gap counts differ widely. The `.tpm`-trust premise, "A `.tpm` declares … what callers see", favours
§3.3's reading. Proposed: say "qualified" in §3.2 as well.

### NR-B. Where the gap goes for a module that `:isa` loads

§3.3 puts a module's gap "at the `use` or `no` in the analysed file through which the module was loaded". A module
that `:isa(BASE)` loads arrives through no `use`. Revision 6's "under the same rule" was dropped, and the text does
not say that the `class` declaration takes the gap. eb47 can settle this as "at the `class` declaration", the same as
the compile-time `require` already listed in §4.
