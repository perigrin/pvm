# Round 8, fresh participant L

**Revision read:** `docs/plans/2026-12-13-chart-consumer-api-design.md` at 779af97f as briefed. The worktree moved while I read it: `08042ed3` and `c0089005` now carry the no-chosen-fact ruling through §3, §5.2, §5.2a and §8. I judged HEAD `c0089005`, since that is what a builder would plan from. The one blocking finding below holds at both revisions. At 779af97f, §8 still said "`infer` chooses" at `fs.Maybe`, which contradicted §5.2. `c0089005` fixes that, so I do not raise it.

**Recommendation: modify.** There is one blocking finding, and its fix is one sentence.

## Blocking

### L1: "whether a name is a sub" is listed as a fact `resolve` settles, but §5.2a never detects the largest population of it, so `infer` would guess it node by node

**Sections:** §5.2 ("`infer` never chooses a fact") against §5.2a ("The loader tags a module's `import`").

**The contradiction.**
- §5.2 names "whether a name is a sub" among the facts a `use` brings. It says those facts are detected by loading the module and settled in `resolve` once per fact. It also says that only a fact on §5.2a's "maybe" list reaches `infer` as an unknown.
- §5.2a's loader records two things: the module's hint calls and "the subs it exports". It does not record the subs a module defines. A qualified name such as `Chalk::Bootstrap::LR0DFA->new` or `Foo::bar $x` is decided by subs that were defined, not by subs that were exported.
- A qualified name is also not on the "maybe" list. The module was found and read, so the `use` gets no diagnostic.
- So none of §5.2's first two routes applies, and these nodes fall to the third bullet: "At a node with several readings left after `resolve` that rest on no undetected fact". There `infer` rules readings out per node by type error. That is the per-site guess the newest ruling forbids ("we aren't guessing we need to parse the use line and detect the facts it brings"), and it is K1's item 3: `Foo` can be read as two different things at two sites.

**Why it matters: this is the largest population.**
- §2's largest chalk kind is the bare word read as `BAREWORD`, `FUNC0SUB`, `NOAMP` or `UNIOPSUB`: 812 nodes, mostly class names.
- Those nodes come from `resolve`'s shortcut in `internal/chart/forest/resolve.go` (`resolver.lookup`), which says: "a qualified name neither the file nor its imports declare keeps every reading; upgrade when parse exports the subs each loaded package defines".
- `load.Facts` (`internal/chart/load/exports.go`) holds `Exports`, `Packages` and `Globs`, and no defined subs.
- §2 names this site: `Chalk/Bootstrap/BNF/Target/C.pm:115`, `Chalk::Bootstrap::LR0DFA->new(`. Its file has `use Chalk::Bootstrap::LR0DFA;` at line 11, and that module is on the loader's path. So the fact can be detected, and perl does settle it.
- perl 5.42.0 settles it this way:
  - `my $o = Foo::Bar->new;` deparses to `'Foo::Bar'->new`.
  - With `BEGIN{ package Foo; sub Bar {"X"} }` before it, the same line deparses to `Foo::Bar()->new`.
- So the answer is whether some sub was compiled earlier, which is a fact that loading the module reveals.
- A builder who follows §5.2a literally tags exports only. They keep the shortcut and send the 812 chalk sites to per-node choice by type error. That builds the very guess the ruling forbids, on the population it matters most for.

**Fix (one sentence in §5.2a's first bullet):** add "and the subs it defines, in every package, so that `resolve` settles a qualified name against what the file and the modules loaded before the site define (a name none of them defines is not a sub, as perl has it); the shortcut in `resolve.go` that keeps every reading for a qualified name is lifted in A". A name whose definer the loader could not read is then an undetected fact on the "maybe" list, and the `use` that failed to load gets the diagnostic.

## Residuals

| id | section | residual | goes to |
|---|---|---|---|
| L-R1 | §5.2 vs G8, §8 | At `c0089005`, §5.2 says "Each such site is a G8 node, typed as the join of its readings" for every site resting on an undetected fact. G8's row and §8 say that survivors which agree get no diagnostic and that the CST keeps any one of them. This leaves open whether an agreeing site resting on an unknown is made opaque (`Hole`-like) and named in the `use`'s diagnostic. Making it opaque loses the analysis downstream for nothing, by the reasoning of perigrin's "No diagnostic (Recommended)". It is narrow, because most of these sites disagree. | A's refinement (wording) |
| L-R2 | §5.2, G5 | The diagnostic at an unreadable `use` is emitted even when no site rests on the unknown. G5's list of allowed golden changes names "a node `infer` cannot settle", not a `use` with no unsettled site. I measured 17 unfound top-of-line `use`s in perl 5.42.0's privlib, all of them in POD examples, so `TestPSCCheckLibBaseline` is barely exposed. "An `import` it cannot tag" is unmeasured. Measure it with F14 at A's start. | A's first measurement |
| L-R3 | §5.2 | The ruling covers facts a `use` brings. Other things decide whether a name is a sub: an earlier `require`, `do FILE`, a glob assigned in `BEGIN` (perl 5.42.0: `BEGIN{*Foo::Bar=sub{}}` makes `Foo::Bar->new` a call), or another file compiled earlier (R-P15). Those still reach per-node choice by type error. Say whether that is intended, or whether they are unknowns too. | A's refinement; perigrin if the scope of "we aren't guessing" is in doubt |
| L-R4 | header | The task named 779af97f as the last change, but the design moved twice during this round (`08042ed3`, `c0089005`). Round 8's other participants may have judged different texts. | orchestrator |

## What I did not examine

- §5.1's API shape, B, C, G2 to G4, G7.
- Whether the 812 sites are all qualified names. The shortcut and the one site §2 names show that they are; I did not census them.
- Whether `infer` today flags a call to an undefined sub as a type error, which decides what per-node choice would pick at those sites.
