# Round 7, participant K (fresh reader)

- **Subject:** `docs/plans/2026-12-14-chart-compile-time-state-amendment.md`, revision 8, `5917614a`. The file is unchanged at the worktree's HEAD (`git diff --stat 5917614a HEAD` touches only the minute and `r7-D.md`).
- **Read:** the subject in full; the minute and ledger at `docs/assessments/chart-compile-time-state.md` (header, ledger and rounds 4 to 6's convergent findings); rulings.md from "M1a, declarations" to the end, including "Rule now, model later (Recommended)", "Gap until RD retires (Recommended)" and "Build it as if Unread brings nothing". I did not read the other round-7 reports.
- **Checked against:** perl 5.42.0 (`perl -c`, `-MO=Deparse`) in `/tmp/claude-0/-home-user/f57559af-f6d7-50b1-b4d1-2c3218e70a25/scratchpad/k7`, and the loader at `origin/pu` `0e7904a1`.
- **Verdict: accept.** I found no blocking finding. The four findings below are residual.

## What I confirmed

Every perl claim in revision 8 that I ran gives what the text says on 5.42.0:
- §1.1's example;
- the analysed-file `UNITCHECK`;
- `use VM 1; v 1, 2;`, and `use VM; v 1, 2;` as its control, which is a syntax error;
- the `UNIVERSAL::VERSION` input with `use strict 1`;
- `CORE::GLOBAL::require`, the `$SIG{__WARN__}` input, and `use TA; h 1, 2;`;
- `use Scalar::Util (); List::Util::max 1, 2;` and its control;
- the `bytes::import` input and its control;
- `BEGIN { require Scalar::Util } List::Util::max 1, 2;`;
- `use TS; List::Util::max 1, 2;`, with `TS.pm` holding `use Scalar::Util ();`;
- `utf8::encode 1, 2;`;
- all three `:isa` inputs, with `IsaBase.pm` declaring `class IsaBase` and an `import` that defines `imp`.

I also confirmed these:
- `:isa(VB 1)` calls `VB`'s `VERSION`, while `:isa(VB)` does not.
- The `AUTOLOAD` that stands in for `DESTROY` defines `d`, as J1 said.
- When a module's top level runs a run-time `require Scalar::Util` (`TS2.pm`), it counts as a compile-time load for the analysed file, and `use TS2; List::Util::max 1, 2;` compiles. §3.1's "a module's top level as it loads" covers this, so §3.2's "compile-time `require` … in a module it loads" reads correctly.

The loader text matches `origin/pu` in these places:
- `session.use` (`exports.go`) gives the `Dynamic` line beside the definition gap.
- `LoadINC` locates a module "after the embedded `.tpm` files". That makes "loaded from its `.tpm`" the same as "has a `.tpm`", which settles I-N2's reading in practice.
- `useIf` routes `use if 1, M` through `session.use`, so a `use if` counts as a load without further work.

## Findings

### K1, residual: §3.2's start-up list leaves out four packages that perl fills with subs

§3.2 says "these include", so the list is not presented as complete. A builder who copies it as the set still leaves four packages closed. Once A lifts `resolve`'s qualified-name shortcut, a call into one of them is read as "not a sub" with no gap, which is J2's symptom.

Evidence, on 5.42.0, from walking `%main::` inside a `BEGIN` with no module loaded:
- These 13 packages hold subs at start-up: `DynaLoader`, `Internals`, `PerlIO`, `PerlIO::Layer`, `Regexp`, `Tie::Hash::NamedCapture` (11 subs), `UNIVERSAL`, `builtin` (22), `constant` (`_make_const`), `mro`, `re`, `utf8` and `version`.
- The amendment names nine of them. It leaves out `PerlIO::Layer`, `Tie::Hash::NamedCapture`, `builtin` and `constant`.
- `Tie::Hash::NamedCapture::FETCH 1, 2;` and `PerlIO::Layer::find 1, 2;` both give "syntax OK". `Nope::f 1, 2;` does not.
- `DynaLoader` is there only because `usedl='define'`, so the set depends on how perl was built.

The codebase already has a measured superset: `startStashes` in `internal/chart/lex/lex.go` lists the stashes perl starts with, and all four missing packages are in it. eb47's issue can point at that list, or derive one from it, and add `Tie::Hash::NamedCapture::FETCH 1, 2;` to goal 2. This does not change what the amendment decides.

### K2, residual: `no M VERSION` also calls `VERSION`

§3.2 says perl calls `VERSION` "for `use M VERSION` and for `:isa(BASE VERSION)`". On 5.42.0, `no VM 1; v 1, 2;` also compiles when `VM`'s `VERSION` defines `v`. The wording is "`use` or `no` M VERSION". eb47's issue can carry this.

### K3, residual: modules that `use parent` and `use base` load are not named as loads

On 5.42.0:
- `use parent "Scalar::Util"; List::Util::max 1, 2;` compiles.
- `use base "Scalar::Util"; …` compiles.
- `use parent -norequire, "Scalar::Util"; …` is a syntax error.

So `parent` and `base` load their bases, and a base can be a `.tpm` module.

On `origin/pu`, the loader does not load the bases:
- `useFacts` (`forest.go`) records the bases through `noteBase`.
- `parent` and `base` are in `quietPragmas` (`exports.go`), so when `parent.pm` is not located they give no gap either.

A builder who keeps that model and reads §3.2's "A load is any of `use`, `no`, a compile-time `require` or `:isa`" as the complete list opens no package at `use parent "Scalar::Util"`. Once A settles qualified names, `List::Util::max` is then read as absent with no gap.

The text already covers this case in two places:
- §3.2's "in a module it loads, directly or through other modules" reaches the `require` that `parent`'s `import` makes.
- §3.1's "A statement the loader recognises but cannot fully evaluate writes unknown for the part it could not evaluate" applies to a `useFacts` model that drops the load.

So a builder who follows the text builds it correctly, and the finding is residual. It is a sharper instance of J3, the kept row on pragmas the loader models in code. §4's list and goal 2 should name `use parent "Scalar::Util"; List::Util::max 1, 2;`.

### K4, residual: when a sub written to a name perl calls later counts as "read" is not stated

§3.2 says: "A write to one of these names, with a sub the loader does not read, installs an unread helper." Today the loader evaluates `BEGIN { *UNIVERSAL::VERSION = sub {...} }` in `session.glob` (`begin.go`). It records the name with `PrototypeKnown` and no gap, and it never reads the body. §1.2 calls a literal glob assignment "evaluated".

A builder could take "evaluated and recorded" to mean "read". Under that reading, `use strict 1; w 1, 2;` gets no gap and `w` stays undeclared, which goes against perl. Goal 2 has that exact input, so the builder's own test would catch it. That is why this is residual.

One sentence in eb47's issue would settle it: a sub counts as read only when the loader evaluates its body at each call perl makes to it.

## Notes, not findings

- **The `charnames` hook.** `BEGIN { $^H{charnames} = sub { *main::cn = sub {1}; "x" } } my $s = "\N{FOO}"; cn 1, 2;` compiles on 5.42.0. It is one more implicit compile-time call, and neither §3.1's implicit-call list nor §3.2's "names perl calls later" names it. Both lists say they are not exhaustive. The write is not on any allow-list, so it gives a gap at the write, and §3.3 covers what it causes. No wrong fact results.
- **A gap with two placements.** A package can be both filled at start-up and opened by a `.tpm` load, for example `utf8::` after `use Carp`. §3.3 then gives two placements for its read gap. This is a G5 golden question, and it belongs with the kept rows on read-gap count and placement (A16, F-NR3, H-R3, J7).
- **`AUTOLOAD` widens the `DESTROY` rows.** Adding `AUTOLOAD` beside `DESTROY` makes every write of a sub to `AUTOLOAD` an unbounded write. That widens the kept `DESTROY`-breadth rows (D-R5, A24, P-R4, L-R5-1, F-N2(r5), I-R9) and does not make them wrong in a new way.

## Revision 8's answers to round 6's blocking findings

As a builder, I can implement I-N1's, J1's and J2's answers from the text. Their inputs give perl's fact or a gap under the rule as written. The only caveat is K1's list for J2.
