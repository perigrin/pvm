**Recommendation: modify** — revision f2e62769

Participant L (loader codebase), round 3. I read revision 4 at `f2e62769` (`git diff 104d1300 f2e62769`), the ledger through round 2, and the loader on origin/pu (`c6909bfa`). On perl 5.42.0 I spot-checked two of §3.1's implicit calls. A `DESTROY` that runs when a `BEGIN` block's scope ends and an attribute handler (`MODIFY_CODE_ATTRIBUTES`) each define `main::g`, and with that sub defined, `g 1, 2;` compiles. Revision 4 answers my round-2 blocker. One new sentence in §3.4 misstates what `Dynamic` is built from today, and the fix is one sentence.

## My open findings

**L-N1 (blocking): released.** §3.4 now reads: "Two existing diagnostics can be lost: **'does not export X, so it is not imported.'** A module the rule newly marks `Dynamic` stops giving this per-name diagnostic. Today `exports.go` gives it only for a module that is not `Dynamic`, and the module-wide gap takes its place." It also says: "No other diagnostic is removed." That is the guard in `session.use` (`if !quiet && !facts.Dynamic`), stated as it is.

**L-N3 (residual): released.** §3.2 now says that after an unbounded write "names already recorded may have been redefined or deleted". §3.3 adds: "names already recorded keep their facts … A wrong fact the unknown write might have caused is covered by that write's gap." The anti-goal now reads: "A fact that an unknown write may have changed, read with no gap given for that write." Recorded entries survive the write, the gap covers them, and the anti-goal no longer forbids what §3.2 decides. A builder has no reason to remove imports. G1 stays safe.

**L-N2 (residual): kept, for eb47's issue text.** The subject does not mention `class`, and under the brief residuals stay out of the subject. Revision 4 makes the case wider rather than narrower. §3.1 now keeps off the allow-list "a form that may call user code implicitly", including "an overloaded or tied value used in an expression". At a module's top level that means almost any expression involving a variable or a method call. Together with chalk's `class` statements (201 of 224 `lib` modules; the loader skips the class, class-definition and field-declaration statement kinds), nearly every module read from source becomes unbounded, and so `Dynamic`. That includes G7's `Chalk::IR::Node::Negate`. Readings do not move (§3.3), but the "may define subs" gaps and the lines in `rd-differences.txt` will run to hundreds. eb47 should evaluate `class`, `method` and `field … :reader`, bounded to their package, and its criteria should carry §6's count.

**L-N4 (residual): kept.** §1.2 still reads "`forestReader` in `internal/chart/load/begin.go`". `type forestReader struct` is in `forest.go`; `stmtReader` and `mayDefine` are in `begin.go`. This is wording only.

## New findings on revision 4

### L-R3-1: blocking. §3.4, "built from that module's own code … `Facts` do not depend on load order"

**Claim.** §3.4: "`Facts`, `ModuleFacts`, `Opaque` and `Dynamic`. These are per module, built from that module's own code. A module is `Dynamic` when an unknown write in its own compile-time code reaches its own packages or is unbounded. That matches today's meaning … A package opened by another module's write does not change this module's `Facts`, so `Facts` do not depend on load order."

**Code.** Today `Dynamic` is also set from code outside the module.

- **`session.topLevel` (`begin.go`).** A module is `Dynamic` when a file it requires defines something with an unknown prototype, leaves something unread, or skips a `BEGIN` block (`e.beginUnread`, `len(sc.unread) > 0`). That file is another file's code. It is pinned by `TestLoaderModuleBeginUnreadMakesItDynamic`'s "dynamic file" case: `R.pm` requires `d.pl`, whose `*{"main::" . "x"}` makes `R` dynamic.
- **`statements.packageFacts` (`load.go`).** A same-file package located through `%INC` becomes `Dynamic` when any `BEGIN` block in the file, from any package, mentions `*M::…` or `M`'s export variables. eadc round 2 put it this way: "any glob named `*M::...` from any package now makes M's facts dynamic". It is pinned by `TestLoadINCWriteExportListMentionIsGap`.
- **Load order.** `session.module` caches a module's `Facts` on first read. `topLevel` resolves the module's requires through `session.require`, against the session's `@INC` (`s.lib`, `s.written`) at that moment. A `use lib` earlier in the main file therefore changes which file a module's `require` finds, and so changes its `Facts`. That is perl's behaviour too, but it is a dependence on load order.

**Consequence if it ships.** If eb47's builder implements §3.4's definition as written, both pinned tests change result, and §3.4's stop rule fires on a change that the amendment caused rather than one the rule did. If the builder keeps today's behaviour instead, the amendment's description of what does not change is false.

**Fix.** Replace the sentence with: `Dynamic` keeps today's sources — the module's own compile-time code, what it requires, and, for a same-file `%INC` package, the file's `BEGIN` writes naming it — and the rule adds unknown writes in any of those. Drop "do not depend on load order", or limit it to "a package opened by another module's write does not make this module `Dynamic`", which is the part that holds.

### L-R3-2: residual. §3.3's read-side gap and §4, "in `resolve`"

§3.3: "If the loader has not recorded that name, the read gives the gap, at the `use` of the module the `.tpm` declares. This read happens where qualified names are settled, in `resolve`." §4: "The read-side gap for open packages … lands where qualified names are settled."

`resolve` (`internal/chart/forest`) sees only `forest.Scope`, which `cmd/ratchet/scope.go` builds from `Result.Decls` and `Result.Operators`. Neither carries which packages are open or `.tpm`-backed, and `resolve` gives no loader gaps today. So this needs a new `Result` field (eb32's `Result.Defined` is the precedent), a new `forest.Scope` field, and a diagnostic channel out of `resolve`. The issue to own it is eb70, the qualified-name shortcut lift. eb70's text should say so; the amendment need not.

### L-R3-3: residual. §3.3's "Can't locate" exception is cheap

This is a confirmation, not a defect. The exception fits the code as it stands. `Result.Error` is set only when `session.partial == ""`. An unknown `@INC` or `%INC` write needs only to set `partial` (an `INC` read once from `s.inc`), and the existing "Can't locate only where all of @INC is known" path then gives the gap. No new mechanism is needed.

## Verdict

modify. Fix L-R3-1's sentence in §3.4. L-N2, L-N4, L-R3-2 and L-R3-3 go to the ledger.
