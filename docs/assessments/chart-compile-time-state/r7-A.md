**Recommendation: accept** — revision 5917614a

Participant A (architecture and rulings), round 7. Subject read: `docs/plans/2026-12-14-chart-compile-time-state-amendment.md` at `5917614a` (revision 8), and `git diff 08e69cf4 5917614a`. Ledger read at `fc9148c9`, my open rows. perl 5.42.0 re-run for every claim revision 8 adds.

Revision 8 stays inside "Rule now, model later (Recommended)". It labels the third open-package rule with the other two: "All three open-package rules … are the orchestrator's proposal." Every new perl claim holds on 5.42.0:
- With `VM.pm` defining `sub VERSION { *main::v = sub {1}; 1 }`, `use VM 1; v 1, 2;` compiles.
- `BEGIN { *UNIVERSAL::VERSION = sub { *main::w = sub {1}; 9 } } use strict 1; w 1, 2;` compiles.
- `BEGIN { require Scalar::Util } List::Util::max 1, 2;` compiles, and so does `use TS; List::Util::max 1, 2;` with `TS.pm` holding `use Scalar::Util ();`.
- `perl -c` passes `utf8::encode 1, 2;` ("syntax OK"), while `nosuch::encode 1, 2;` gives "Number found where operator expected".
- Each named start-up package holds subs before the first statement. Counted in a `BEGIN`: `UNIVERSAL` 6, `utf8` 8, `re` 5, `version` 33, `Internals` 5, `PerlIO`, `mro`, `Regexp` and `DynaLoader` 1 each.
- An `AUTOLOAD` standing in for `DESTROY` runs at a `BEGIN` block's scope end. `package G; sub AUTOLOAD { *main::ha = sub {1} } … BEGIN { my $o = bless {}, "G" } ha 1, 2;` compiles.

## My open findings

| Id | Disposition | Revision 8's text |
|---|---|---|
| A14 (the open-package rules have no end) | **Kept, residual** | "All three open-package rules … are the orchestrator's proposal. They extend 'Gap until RD retires (Recommended)' …". There is still no end. The new sentence "A `.tpm` that declares one of them … makes it backed by a `.tpm` rather than closed" shows that even a declaring `.tpm` never closes a package. §6's second bullet remains the natural end. |
| A16 (count rule for read gaps) | **Kept, residual, now wider** | §3.3's last paragraph now also covers start-up packages: "For a package perl fills at start-up, it goes at the read." That is a gap per read, so `UNIVERSAL::isa(...)` ten times gives ten. The count rule is still unstated for every read-gap path. |
| A18 (implicit-call exclusions) | **Kept, residual** | Unchanged in substance. |
| A19 (the `.tpm`-load rule's breadth) | **Kept, residual, now wider** | "A load is any of `use`, `no`, a compile-time `require` or `:isa`, in the analysed file or in a module it loads, directly or through other modules." This is sound, as the `require Scalar::Util` and `TS` inputs show. In practice, almost any real file opens every package. |
| A20 (§3.4's `Dynamic` source list) | **Kept, residual** | §3.4 is unchanged. |
| A22 (one gap per module, against eb32's per-reason lines) | **Kept, residual** | §3.3's "give one gap together" is unchanged. |
| A24 (`DESTROY` makes a module unbounded) | **Kept, residual, now wider** | "`DESTROY` (and an `AUTOLOAD` standing in for it) … A write of any sub to one of them is therefore an unbounded unknown write at the write itself". Every module that defines `AUTOLOAD` is now unbounded too. That is sound, as the `ha` input shows, and should be measured separately in §6's count. |
| A25 ("an unrecorded name" against "qualified") | **Kept, residual** | §3.2 still reads: "it is an unrecorded name read from such a package that gives a gap (§3.3)." §3.3 and goal 3 say "qualified". Revision 8 adds start-up packages that include `main`'s neighbours, which raises the cost of the literal reading. |

## New findings on revision 8

### A26 — RESIDUAL — Start-up packages put a gap on every ordinary call into `UNIVERSAL::`, `utf8::` and `version::`

§3.2: "A package perl fills before the file's first statement is open from the start, because the loader records none of its subs." With §3.3's per-read placement, every `UNIVERSAL::isa($x, 'Foo')`, `utf8::encode($s)` and `version->parse(...)` that names the package gives a gap at the read. These are perl's own subs, fixed per perl version.

This is sound against perl. It is not a regression in readings either: today the loader records none of these subs, and a gap only adds a diagnostic. So it does not block. The repair the revision points to, a `.tpm` that declares these packages' subs, cannot close them under A14. And a hand-kept list of start-up subs in Go would be the accepted design's anti-goal, "A hand-kept builtin or operator table surviving next to `CORE.tpm`". So the noise has no exit until §6's second bullet is answered. It should be counted separately in §6's first bullet.

## Verdict

**accept.** None of my findings blocks on revision 8. A14, A16, A18 to A20, A22 and A24 to A26 are residuals for the ledger and eb47's refinement.
