# Round 8, participant P (perl semantics and direction)

**Revision read:** `docs/plans/2026-12-13-chart-consumer-api-design.md` at `779af97f`. I read `git diff 52a18bb4 779af97f -- docs/plans/`, which touches G5 (J9) and §5.2 (K1), and the ledger's Round 7 section. I also grepped the whole file for every place that still says `infer` chooses where `resolve` cannot tell.

**Recommendation: modify, by one line.** The K1 answer is faithful to perl. One unchanged paragraph, §8's call on `resolve`, still says the opposite, so a builder could build exactly the per-node choice the ruling rejects (P20).

All observations below are on **perl 5.42.0** (`/opt/perl-5.42.0/bin/perl`). Probe modules are in `/tmp/claude-0/-home-user/f57559af-f6d7-50b1-b4d1-2c3218e70a25/scratchpad/assess-cca/perl/lib/My/`. `My::Def.pm` is new this round.

## K1 (§5.2, "`infer` never chooses a fact") against perl

I checked each perl claim the bullet rests on.

**1. One fact, one answer for every site resting on it.** K's example shows why choosing per node is wrong. `sub f :prototype($) ($x) {$x} sub g ($;$) {shift}`:

| Signatures | Result |
|---|---|
| Off | `syntax error … near ":prototype($) ("` |
| On (`use feature "signatures"`) | `Illegal character following sigil in a subroutine signature … near "($"` |

Perl refuses the file under either value of the one fact. A per-node choice (signatures on for `f`, off for `g`) would accept it. The bullet's "every site that rests on one fact gets the same answer" is perl's own behaviour.

**2. Whether a name is a sub is a fact a load brings, and it is positional.** `My::Def` is `package My::Def; sub Chalk::Z { "W" } 1;`.

| Probe | Result |
|---|---|
| `use My::Def (); Chalk::Z->new` | `Chalk::Z()->new` |
| `Chalk::Z->new` without the `use` | `'Chalk::Z'->new` |
| `my $a = Chalk::Z->new; use My::Def (); my $b = Chalk::Z->new;` | `'Chalk::Z'->new` before the `use`, `Chalk::Z()->new` after it |

Three things follow:

- The fact is brought by *loading* the module, even with `()` and no `import`, and into any package, not only by exports.
- The sites before the `use` do not rest on it.
- This is the kind behind chalk's 812 class-name sites (round 1's P8). Treating it as a fact `resolve` settles is the right frame, and it supersedes my old concern that an absent declaration was not a fact.

**3. "Detected by parsing the `use` line and loading the module".** This holds, provided that "loading" records every sub the module's load defines in any package, transitively, not only its exports (see R-P21).

## Findings

### P20 (blocking, two parts contradict): §8 still says `infer` chooses where `resolve` cannot tell

§8's "The chart's `resolve` stays" is unchanged, and still reads: "Where `resolve` cannot tell (`fs.Maybe`: a feature an import may have turned on), it keeps both, and **`infer` chooses**."

The new §5.2 says: "`infer` never chooses a fact … Where the loader cannot detect a fact …, that is reported as a diagnostic at the `use`, and the sites resting on it are unsettled together, as one unknown; neither a type error nor any other site picks a value for it."

An `fs.Maybe` feature is exactly a fact the loader could not detect, so the two sentences prescribe opposite behaviour for the same case.

The next bullet in §5.2 compounds it. It applies the type-error rule "at a node with several readings left after `resolve`" and does not exclude readings that differ only by an undetected fact. Following §8, a builder builds the per-node choice that K1 showed perl refuses (finding 1 above) and that perigrin's ruling rejects.

**Fix:**

- In §8, replace "and `infer` chooses" with "and the sites resting on that fact are unsettled together (§5.2)".
- In §5.2, scope the "several readings" bullet to readings left after `resolve` that do not differ by an undetected fact.

### R-P21 (residual): facts come from more than `use`

The bullet speaks of "what a `use` brings". On 5.42.0, other statements bring the same facts:

- `BEGIN { require List::Util; List::Util->import("max") } max 1, 2` deparses to `&max(1, 2)`, the same fact as `use`. T1 does this (for example `clone.t`, and `defined_cached_code_ref.t:26`).
- `no Module` brings facts through `unimport` (round 5).
- A module's load defines subs in any package (finding 2 above).

The bullet's headline, "`infer` never chooses a fact", covers all of these. Only its mechanism (a diagnostic at the `use`) is worded for `use`. A's refinement should put that diagnostic at the BEGIN block or `no` statement too, and have the loader record subs defined in any package.

### R-P22 (residual): the volume of G8 under "unsettled together"

G8 says every node whose survivors disagree is a diagnostic naming the site. K1 adds one diagnostic at the `use` for an undetected fact.

The text does not say whether each site resting on that fact also carries a G8 diagnostic. If it does, one unreadable module can produce one diagnostic per signatured sub or class-name site. That is ledger F14's concern, now sharper. A's refinement should decide whether the diagnostic at the `use` stands for its sites.

### Stale wording (already ledger K-R3)

§5.2's cost paragraph still says type errors can choose across "2,275 sites". After K1, sites resting on an undetected fact are not type-chosen, so the figure overstates the ruled cost. This is wording only.

## G5 (J9)

The known-miss list now governs the infer ratchet and `psc`'s three readers of the lowered goldens. This makes no claim about perl, and it keeps perl-written goldens perl's. I raise nothing.

## What I did not re-examine

- Anything else outside §5.2 and G5.
- I did not run the chart or the loader. Whether the loader today records subs that a module defines in other packages is not checked.
