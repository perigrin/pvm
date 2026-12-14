# Round 4, participant F: revision 5

**Subject:** `docs/plans/2026-12-14-chart-compile-time-state-amendment.md`, revision 5 at `9e747318`, read with the
ledger and minute through round 3. Every perl claim below was observed on perl 5.42.0. Code claims were checked
against `origin/pu`.

**Verdict: accept.** I have no open blocking findings. F-N1 is answered on its merits by the orchestrator's proposal
in §3.2. I release F-N2, F-N3, F-R5, F-R6 and F-R7. I keep six residuals and report five new ones, all residual. The
most important residual is NR3: how many read gaps the `.tpm` rule produces. It belongs with §6's open count and
should be measured before eb47's criteria are fixed.

## Revision 5's perl claims, checked

| Claim | perl 5.42.0 |
|---|---|
| `BEGIN { *CORE::GLOBAL::require = sub {1} } use Nonexistent;` compiles | syntax OK |
| `use TA; h 1, 2;`, with `TA.pm` holding `use TB;` and `TB.pm` holding `eval q{*main::h = sub {1}}`, compiles | syntax OK |
| `use Scalar::Util (); List::Util::max 1, 2;` compiles; without the `use` it is a syntax error | confirmed |
| `our $x :Foo;` with a `MODIFY_SCALAR_ATTRIBUTES` that defines `f` makes a later `f 1, 2` parse | syntax OK |

## My findings

### Released

- **F-N1 (blocking; packages a `.tpm`-backed module creates): released on its merits.** §3.2: "So after the first
  `use` of a `.tpm`-backed module, every package that evaluated code has not written, and no `.tpm` declares, is open
  as well." §3.3: "It goes at the analysed file's `use` of the `.tpm`-backed module that opened the package; for a
  package a `.tpm` load opened, that is the first such `use` before the read." Goal 2 adds `use Scalar::Util ();
  List::Util::max 1, 2;`.

  The proposal is correct against perl in the case I raised: `List::Util::max` gets a gap and is read as absent. It is
  also buildable: the gap has a place, and the read side sits in `resolve` with eb70. It does put a trust boundary on
  what a `.tpm`-backed module's real code may do, and it reads loosely on the exact example. Those are NR1 to NR3
  below, all residual. The proposal is labelled as the orchestrator's ("Both open-package rules are the orchestrator's
  proposal"), which is what F-R4 asked for.
- **F-N2 (two gaps for one write at one `use`): released.** §3.3: "Unknown writes in a module's compile-time code …
  give one gap together. … That gap is the module-wide `Dynamic` gap §3.4 keeps, and it names the writes." Goal 1: "no
  more gaps than §3.3 says: one per write in the analysed file, one per module."
- **F-N3 (attribute handlers): released.** §3.1 now says a handler is "called wherever a sub or variable declaration
  carries an attribute perl does not define itself. It is called in the analysed file as well as in a module, so that
  declaration is compile-time code wherever it appears." That excludes the built-in attributes, and §3.3 puts the gap
  at the declaration. NR4 is a residual on the `my` case.
- **F-R5 (`Dynamic` redefined): released.** §3.4: "Every source that makes a module `Dynamic` today stays … The rule
  adds one more source." NR5 is a residual on the sources it lists.
- **F-R6 ("from that point" for a module's top level): released.** §3.3: "Unknown writes in a module's compile-time
  code, its top level included, give one gap together. It goes at the `use` or `no` in the analysed file through
  which the module was loaded." The point is now the analysed file's `use`.
- **F-R7 (`*UNIVERSAL::import`): released.** §3.2's "Names perl calls later" lists "`UNIVERSAL::import` and
  `UNIVERSAL::unimport`" and says: "Each later call perl makes to it is an unbounded unknown write at that call."

### Kept

- **F-N4 (`'` as a package separator): kept.** §3.2 still says "known to hold no package separator". On 5.42.0, even
  under `use v5.42`, `*{"M::$x"}` with `$x = "X'y"` creates `X::` in `%M::`. Name `::` and `'`.
- **F-R1 (whether a call to a `.tpm`-declared or XS sub is an unread helper): kept.** Revision 5 uses "unread helper"
  only for §3.2's "names perl calls later". A direct call such as `Scalar::Util::blessed(...)` at a module's top level
  is still unclassed. That choice drives §6's count.
- **F-R2 (`@ISA` as a state kind): kept, narrowed.** §3.2 now lists "an `import` or `unimport` reached through `@ISA`"
  among the names perl calls later. A write to `@ISA` itself, such as `@M::ISA = @computed`, changes which `import` is
  reached, and it is still not among §3.1's state kinds. Package variables such as `$VERSION` are not either.
- **F-R3 (§6's count framed under G1): kept.** §6 is unchanged: "The count decides whether eb47's criteria need gaps
  the oracle corpora would feel under G1." A gap moves no reading, so the count bears on G5 and on what users see.
  G7 is still not mentioned. NR3 below makes this weigh more.
- **F-R4 (`.tpm` packages): kept, narrowed.** Whether `CORE::` and `builtin::` count as "backed by a `.tpm`" is still
  not said. CORE.tpm exists, and `CORE::`/`builtin::` names are fixed by perl, so opening them would only add gaps.
- **F-R8 (§1.2's citations): kept.** §1.2 still says "`forestReader` in `internal/chart/load/begin.go`". It is in
  `forest.go`.

## New findings on revision 5 (all residual)

### NR1. "No `.tpm` declares" excludes the F-N1 example, read literally

§3.2 opens every package that "no `.tpm` declares". On `origin/pu`, `internal/parse/declarations/List/Util.tpm`
exists and declares `List::Util`. So in `use Scalar::Util (); List::Util::max 1, 2;`, `List::Util` is a package a
`.tpm` declares. Read literally, the new rule does not open it. Whether it is "backed by a `.tpm`" when its `.tpm` was
never loaded is not said either. Goal 2 fixes the expected result, so a builder can work it out. Proposed wording: "no
`.tpm` loaded so far declares".

### NR2. The trust boundary excludes packages evaluated code has written, and perl shows the gap

A `.tpm` load does not open a package that evaluated code has written. But the module's real code can still write
into that package:

```
perl -c -e 'package List::Util; BEGIN { *mine = sub {1} } package main; use Scalar::Util (); List::Util::max 1, 2;'   # syntax OK
perl -c -e 'package List::Util; BEGIN { *mine = sub {1} } package main; List::Util::max 1, 2;'                        # Number found where operator expected
```

Here `List::Util` stays closed, so `max` is read as absent with no gap. This is contrived. It is also inherent in
trusting a `.tpm` at all: the module's real code is likewise trusted not to touch hints, `@INC` or the caller beyond
what the `.tpm` declares. But the boundary should be stated as a trust boundary, not left implicit. "Packages whose
own module the loader read from source stay closed" is a narrower and more natural line than "packages evaluated code
has written".

### NR3. How many read gaps after the first `.tpm` `use`

`origin/pu` ships 56 `.tpm` files, among them Carp, Exporter, Scalar::Util, List::Util, POSIX, Data::Dumper and Test
modules, so most files reach a `.tpm` `use` early. From there on, every unrecorded qualified name read from a package
no evaluated code wrote gives a read gap. That includes a class name before `->`: under accepted §5.2a, the read of
`Foo::Bar->new` is a read of the sub `Foo::Bar` in package `Foo`. The accepted design's §2 counts 812 nodes of that
kind (mostly class names) in chalk.

§3.3 says "the read gives the gap" but not whether that is one gap per read or one per opening `use`. Goal 1's cap
("one per write in the analysed file, one per module") covers write gaps only. No reading changes, but G5's goldens
and what a user sees depend on the answer. Proposed: one gap per opening `use`, naming the packages and names read
through it. Measure it with §6's count before eb47's criteria are written.

### NR4. A `my` variable's attribute handler runs at run time, not compile time

§3.1 makes any variable declaration with an attribute perl does not define compile-time code. On 5.42.0 that is true
for `our` but not for `my`:

```
perl -c -e 'sub MODIFY_SCALAR_ATTRIBUTES { *main::f = sub {1}; () } our $x :Foo; f 1, 2;'   # syntax OK
perl -c -e 'sub MODIFY_SCALAR_ATTRIBUTES { *main::f = sub {1}; () } my $x :Foo; f 1, 2;'    # Number found where operator expected
```

Treating `my $x :Foo` as compile-time code gives a spurious gap, not a wrong fact. Proposed: exclude `my` (and
`state`) declarations, whose attributes are applied at run time.

### NR5. §3.4's list of today's `Dynamic` sources misses the main ones

§3.4 lists today's sources as "an unread `BEGIN` or write in its own code, a file it requires, and a `BEGIN` glob
naming a same-file `%INC` package". On `origin/pu`, `Dynamic` is also set by:

- the module's own `import` sub (`readForest`, and `packageFacts` checking `Protos["import"]`);
- a base other than Exporter (`noteBase`);
- a computed `@ISA` or `use parent` list, and `use parent` with a version (`useFacts`);
- a computed glob (`forestReader.assignment`).

"Every source that makes a module `Dynamic` today stays" covers all of these, so a builder will not drop them. But the
list as written reads as complete and is not. Either complete it or say "among them".
