**Recommendation: modify** — revision 9e747318

Participant L (loader codebase), round 4. I read revision 5 at `9e747318` (`git diff f2e62769 9e747318`) and the ledger through round 3.

origin/pu has moved to `0e7904a1`: eb32 merged as #783, so `Facts.Subs`, `Result.Defined` and the transitive definition gaps are now on pu. I checked each new perl claim in revision 5 on 5.42.0, and each holds:

- `use TA; h 1, 2;` with `TA.pm` holding `use TB;` and `TB.pm` holding `eval q{*main::h = sub {1}}`: `syntax OK`.
- `use Scalar::Util (); List::Util::max 1, 2;`: `syntax OK`. Without the `use`: "Number found where operator expected (Do you need to predeclare "List::Util::max"?)".
- `BEGIN { *CORE::GLOBAL::require = sub {1} } use Nonexistent;`: `syntax OK`.

I also ran a throwaway test against an archive copy of pu (since deleted) to see where today's loader puts the gaps for a nested write. Its output is quoted under L-R4-1.

## My open findings

**L-R3-1 (blocking): released.** §3.4 now reads: "These keep their shape and are built and cached as today. Every source that makes a module `Dynamic` today stays: an unread `BEGIN` or write in its own code, a file it requires, and a `BEGIN` glob naming a same-file `%INC` package. The rule adds one more source … The rule adds no load-order dependence of its own." That names the existing behaviour in `session.topLevel` and `statements.packageFacts`, and the narrowed load-order clause holds.

**L-R3-3 (residual, a confirmation): released.** The exception now also covers "a write to `CORE::GLOBAL::require` that the loader does not read". It still needs only `session.partial` set before the "Can't locate" check.

**L-R3-2 (residual): kept, and wider.** §3.3 now also sends "a package opened by a `.tpm` load" to `resolve`, with the gap "at the analysed file's `use` of the `.tpm`-backed module that opened the package … the first such `use` before the read". `resolve` will therefore need three new inputs on `Result` and `forest.Scope`. The first is the `.tpm`-backed packages. The second is the positions of `.tpm` loads. The third is the packages evaluated code has written, as of each such load. It also needs a diagnostic channel out of `resolve`. This belongs to eb70.

**L-N2 (residual): kept.** Revision 5 does not touch `class`. The loader still skips the class, class-definition and field-declaration statement kinds. Revision 5 adds that "a sub or variable declaration carr[ying] an attribute perl does not define itself … is compile-time code wherever it appears". That reaches chalk's `field $x :reader`, which perl does define itself, so it is safe. But any `:Foo`-style attribute in a source module is now unbounded at the call. This goes in eb47's text and §6's count.

**L-N4 (residual): kept.** §1.2 still reads "`forestReader` in `internal/chart/load/begin.go`".

## New findings on revision 5

### L-R4-1: blocking. §3.3 "One gap per module … That gap is the module-wide `Dynamic` gap" against goal 1's "no more gaps than §3.3 says" and §3.4's "No other diagnostic is removed"

**Claim.**
- §3.3: "Unknown writes in a module's compile-time code … give one gap together. It goes at the `use` or `no` in the analysed file through which the module was loaded, directly or through other modules. That gap is the module-wide `Dynamic` gap §3.4 keeps, and it names the writes."
- Goal 1: "gives a gap, at the place §3.3 says, and no more gaps than §3.3 says: one per write in the analysed file, one per module."
- §3.4: "No other diagnostic is removed."

**Code on pu `0e7904a1`.** A module's writes already reach the analysed file through eb32's definition gap (`Facts.subGaps`, given by `session.define`), not through `Dynamic`. At a direct `use`, both lines are given for one write. The throwaway test put `TB.pm` = `package TB; *{"main::" . "h"} = sub { 1 }; 1;` and `TA.pm` = `package TA; use TB; 1;`, then ran `Load` and `ModuleFacts`:

```
use TA; h 1, 2;  unread=[{Module:TA … Reason:TA may define a sub that is not read: TB may define a sub that is not read: line 2: a glob assignment not read}]
  TA dynamic=false TB dynamic=true
use TB; h 1, 2;  unread=[{Module:TB … Reason:TB may define a sub that is not read: line 2: a glob assignment not read}
                         {Module:TB … Reason:TB may define subs in its caller that no list shows (its own import, a base's, or a computed glob)}]
```

So:
- At `use TA`, through another module, the gap is eb32's definition gap. `TA` is not `Dynamic`, so it is not "the module-wide `Dynamic` gap".
- At a direct `use TB`, one write gives two gaps today.

Goal 1's "no more gaps than … one per module" cannot pass unless eb47 removes one of those two existing diagnostics. §3.4 says no diagnostic other than the two it names is removed.

**Consequence if it ships.** eb47's goal-1 test either fails on today's behaviour or forces a removal that §3.4 forbids. Making `TA` `Dynamic` instead, so that "the `Dynamic` gap" is true at `use TA`, would add a `Dynamic` source §3.4 does not list (a `use` of a dynamic module). That changes `rd-differences.txt` for every module that uses a dynamic one.

**Fix.** State that the per-module gap is the definition gap eb32 built: `Facts.subGaps`, carried transitively by `session.define`, which already names the write and reaches the analysed file's `use`. State that at a direct `use` the existing `Dynamic` line stays beside it. Then goal 1 counts per-module definition gaps and does not count the `Dynamic` line. Alternatively, list the `Dynamic` line's removal at a direct `use` among §3.4's losses.

### L-R4-2: residual. §3.2 "after the first `use` of a `.tpm`-backed module, every package … is open"

The perl claim holds (`Scalar::Util` loads `List::Util`). But 55 modules are embedded as `.tpm` under `internal/parse/declarations/`, including `Carp`, `Exporter`, `List::Util`, `Data::Dumper`, `File::Spec` and `Cwd`. After almost any file's first `use`, therefore, every package that evaluated code has not written is open. In `resolve`, every qualified name the loader has not recorded becomes a gap. That is correct by perl and is labelled the orchestrator's proposal, but it is the widest gap source in the amendment, and §6's count should measure it. A `.tpm` stating the packages its module creates (`Scalar::Util` → `List::Util`) would narrow it. That would sit beside §6's "declare its package closed" question.

## Verdict

modify. Fix L-R4-1 by naming eb32's definition gap as §3.3's per-module gap and saying what happens to the `Dynamic` line at a direct `use`. L-N2, L-N4, L-R3-2 and L-R4-2 go to the ledger.
