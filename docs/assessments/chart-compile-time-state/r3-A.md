**Recommendation: modify** — revision f2e62769

Participant A (architecture and rulings), round 3. Subject read: `docs/plans/2026-12-14-chart-compile-time-state-amendment.md` at `f2e62769` (revision 4), and `git diff 104d1300 f2e62769`. Ledger read: `docs/assessments/chart-compile-time-state.md`, my rows A10 to A14. Loader read at origin/pu `c6909bfa`. perl 5.42.0 re-run where noted.

Revision 4 stays inside the ruled direction. It labels its own calls. It is consistent with §5.2a in a way it does not claim but should note: its "Can't locate" exception (§3.3) is already §5.2a's rule, "'Can't locate' applies only when neither holds and the loader knows that whole `@INC`", extended to `%INC` as "Follow Perl: read %INC writes (Recommended)" implies. One new finding blocks, and it is a one-sentence fix.

## My open findings

| Id | Disposition | Revision 4's text |
|---|---|---|
| A10 ("No existing diagnostic is removed") | **Released** | §3.4: "Two existing diagnostics can be lost: … 'does not export X, so it is not imported.' A module the rule newly marks `Dynamic` stops giving this per-name diagnostic … and the module-wide gap takes its place. … 'Can't locate.' … No other diagnostic is removed." My `Opaque` half is moot: §3.4 gives the rule no route to `Opaque`, so `importsFrom` loses no imports. Only `Dynamic` is newly set: "when an unknown write in its own compile-time code reaches its own packages or is unbounded". |
| A11 (order-dependent `Facts`) | **Released** | §3.4: "These are per module, built from that module's own code. … A package opened by another module's write does not change this module's `Facts`, so `Facts` do not depend on load order." This is the repair I proposed. |
| A12 (does a recorded entry survive an unbounded write) | **Released** | §3.2: "names already recorded may have been redefined or deleted". §3.3: "names already recorded keep their facts … A wrong fact the unknown write might have caused is covered by that write's gap." Anti-goal 2 is now "A fact that an unknown write may have changed, read with no gap given for that write", which agrees with §3.3. This applies "Build it as if Unread brings nothing", the ruling §3.3 quotes, so it needs no separate label. |
| A13 (one gap per read or per writer) | **Released** | §3.3: "**One gap per unknown write, at the write.** … Reads add no further diagnostic for that write." Goal 1: "gives exactly one gap, at the place §3.3 says." See A16 for the `.tpm` read path, which this does not cover. |
| A14 (the `.tpm`-open extension has no end) | **Kept, residual** | §3.2 is unchanged: "A package backed by a `.tpm` is open. … This is the orchestrator's proposal …". §6: "Whether a `.tpm` should be able to declare its package closed." It is labelled, so it is not a misattribution. The end parallel to "Gap until RD retires" is still unstated. It stays in the ledger and does not block. |

## New findings on revision 4

### A15 — BLOCKING (a one-sentence fix) — §3.3 places a transitive module's gap at "the `use` … that loaded it", which is not in the analysed file

**Claim.** §3.3: "If that statement is in a module, the gap is given at the `use` or `no` that loaded or ran it." Goal 1: "exactly one gap, at the place §3.3 says." Anti-goal 2: "A fact that an unknown write may have changed, read with no gap given for that write."

**Evidence.** On perl 5.42.0, with `lib/TA.pm` = `package TA; use TB; 1;`, `lib/TB.pm` = `package TB; eval q{*main::h = sub {1}}; 1;`, and the file `use TA; h 1, 2; print "ok\n";`, running `perl -Ilib` prints `ok`. A module the file never names directly defines a sub in the file's `main`, and that changes the parse of line 2.

The `use` that "loaded" TB is `use TB` inside `TA.pm`, not a statement in the analysed file. A builder reading §3.3 literally reports the gap in TA's source, which `psc` does not show for this file. The analysed file then reads `h` with no gap, and anti-goal 2 fails.

This is the failure the amendment's own earlier evidence named. Revision 2's §1.3 had an eb32 row: "the module-wide `Dynamic` line is emitted only for a direct `use`". The loader at origin/pu already carries a module's load-time hint gaps out to the analysed file's `use`: `hints.go`, `applyTags` writes `Unread{… Pos: u.end …}` at the file's `use` for the module's `loadTags`. `exports.go`'s `Dynamic` line does not do the same. Revision 3 dropped that row from §1.3 and gave it no goal.

**Repair.** "If that statement is in a module, the gap is given at the `use` or `no` in the analysed file through which the module was loaded, directly or through other modules." Add the transitive input to goal 2's list.

### A16 — RESIDUAL — The `.tpm` read-side gap has no count rule

§3.3's last paragraph: "the read gives the gap, at the `use` of the module the `.tpm` declares." Goal 1's "exactly one gap" governs unknown *writes*, and this path has none. The decision does not say whether ten reads of `Carp::x` give one gap or ten. That is the same question A13 asked of writes, and G5's goldens record the answer. Suggest one gap per unrecorded name per `use`. It does not block.

### A17 — RESIDUAL — The `Dynamic` line and the per-write gaps at the same `use`

A module the rule makes `Dynamic` produces two things at the file's `use`: the module-wide "may define subs …" line (`exports.go`, `case facts.Dynamic`), which §3.4 keeps, and, under §3.3, "one gap per unknown write". Goal 1's "exactly one gap" holds only if the `Dynamic` line *is* that write's gap, or is counted apart from it. Say which, so eb47's goldens have one answer. It does not block.

### A18 — RESIDUAL — §3.1's implicit-call exclusions may empty the allow-list in practice

§3.1 says a form that "may call user code implicitly … is not on" the allow-list. That includes "an overloaded or tied value used in an expression". I confirmed the `DESTROY` case on 5.42.0: `BEGIN { my $o = bless {}, 'G' }`, where `G::DESTROY` assigns `*main::h`, lets `h 1, 2;` compile. Read strictly, any expression in compile-time code that touches a variable the loader cannot show to be plain becomes an unbounded write. That may make most modules with a non-trivial top level `Dynamic`, which in turn affects A10's swap and `rd-differences.txt`. §6's first bullet is the right place to measure it, and the "Detect more" stop backs it, so this does not block. The count should report how many unknown writes come from this clause alone.

## Verdict

**modify.** A15 blocks, and is one sentence and one goal input. A14 and A16 to A18 are residuals.
