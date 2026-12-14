# Round 3, participant F: revision 4

**Subject:** `docs/plans/2026-12-14-chart-compile-time-state-amendment.md`, revision 4 at `f2e62769`, read with the
ledger and minute through round 2 (`docs/assessments/chart-compile-time-state.md`). Every perl claim below was
observed on perl 5.42.0. Code claims were checked against `origin/pu`.

**Verdict: modify.** All seven of my blocking findings are released. One new finding is blocking: a module backed by a
`.tpm` can write packages its `.tpm` does not declare, and revision 4 gives those packages no gap (N1). Eight
residuals stay open, most of them narrowed, and there are four new residuals.

## My findings

### Released

- **F-B1 (a gap per writer or per read): released.** §3.3: "One gap per unknown write, at the write. … Reads add no
  further diagnostic for that write." Goal 1: "gives exactly one gap, at the place §3.3 says." The two now agree.
- **F-B2 (goal 3 cannot be met in eb47): released.** §3.3: "This read happens where qualified names are settled, in
  `resolve`, not in the statement reader." §4: "The read-side gap for open packages lands where qualified names are
  settled." That is eb70's work, so eb47 can be built without it.
- **F-B3 (recorded names, and what "absent" means): released.** §3.3 says that "names already recorded keep their
  facts; hints in force stay in force; `@INC` and `%INC` keep their entries; lexically scoped names stay as they were",
  with the write's gap covering "A wrong fact the unknown write might have caused". The anti-goal now reads "A fact that
  an unknown write may have changed, read with no gap given for that write." That is the rule I proposed.
- **F-B4 (`@INC` and lexically scoped names left out of the unbounded case): released.** §3.2: "`@INC`, `%INC` and the
  lexically scoped names may have changed." §3.3: "After an unknown write to `@INC` or `%INC`, a module the loader
  cannot locate is a loader gap at its `use`, not a 'Can't locate' refusal." Goal 2 adds `BEGIN { eval q{unshift @INC,
  "lib"} } use Foo;`.
- **F-B5 (`*{"M::$x"}`): released.** §3.2: "A computed glob name is confined to package `M` only when its computed part
  is known to hold no package separator … Otherwise it is unbounded." This is conservative and correct. N4 below is a
  wording residual on it.
- **F-B6 (compile-time code left out of §3.1): released.** §3.1 now covers "a `use` or `no` statement's argument
  list". It also lists the implicit calls: attribute handlers, `DESTROY` at a `BEGIN` block's scope end, `%^H`
  scope-end hooks, `overload::constant`, and "an overloaded or tied value used in an expression". I checked the
  last of these on 5.42.0:

  ```
  perl -c -e 'package T; sub TIESCALAR { bless [] } sub FETCH { *main::f = sub {1}; 1 } package main;
              BEGIN { tie my $x, "T"; my $y = $x } f 1, 2;'                      # syntax OK
  perl -c -e 'package O; use overload q{""} => sub { *main::f = sub {1}; "" } ; package main;
              BEGIN { my $o = bless [], "O"; my $s = "$o" } f 1, 2;'          # syntax OK
  ```

  Both compile. Without the `BEGIN`, `f 1, 2` is a syntax error. The claim is true.
- **F-B7 ("No existing diagnostic is removed"): released.** §3.4 now names the two losses, "does not export X, so it
  is not imported" and "Can't locate", and says "No other diagnostic is removed." I checked every read of `.Dynamic`
  on `origin/pu` outside tests: `exports.go`'s `case facts.Dynamic` and `!facts.Dynamic`, and `begin.go`'s
  `require`. The `require` read only adds an `unread`. I found no third loss.

### Kept

- **F-R1 (what may go on the allow-list): kept, narrowed.** §3.1 now says: "A form that may call user code implicitly,
  such as one of the five cases above, is not on it." That answers the `DESTROY` half. It still does not say whether a
  call to a sub declared by a `.tpm`, or to an XS sub, is an "unread helper" (§3.2) and so unbounded. Examples are
  `Scalar::Util::blessed(...)` at a module's top level and Moo's `has`. That decides the size of §6's count.
- **F-R2 (`@ISA` and package variables): kept.** §3.1 still lists the state kinds as "definitions and exports, `%INC`,
  `@INC`, hints and lexically scoped names". `@ISA` decides which `import` a `use` runs (`noteBase`), and it is not
  named.
- **F-R3 (what §6's count is for): kept, narrowed.** Whether a gap is per write or per read is answered (F-B1). §6
  still says "The count decides whether eb47's criteria need gaps the oracle corpora would feel under G1". Under §3.3's
  "as if the write brought nothing", a gap moves no reading, so the count bears on G5 and on what users see, not on G1.
  G7 is still not mentioned.
- **F-R4 (`.tpm` packages open): kept, narrowed.** §3.4 answers the `Dynamic` question. A module is `Dynamic` from
  "an unknown write in its own compile-time code", so a package that is open only because it is `.tpm`-backed is not
  `Dynamic`. Still open: whether `CORE::`, `builtin::` and `UNIVERSAL::` count as "backed by a `.tpm`". The minute
  records the extension of "Gap until RD retires" as the orchestrator's proposal, which is what I asked for. N1 below
  is the blocking question this leads to.
- **F-R5 (`Dynamic` redefined): kept.** §3.4: "A module is `Dynamic` when an unknown write in its own compile-time
  code reaches its own packages or is unbounded. That matches today's meaning, 'may define subs'." Today's meaning is
  "may define subs in its caller", which comes from its own `import`, a base other than Exporter, or a computed glob
  (the comment on `Facts`). A write confined to the module's own package defines nothing in its caller. And the
  sentence does not say that the existing triggers stay. Proposed: "This adds a trigger; the existing ones stay."
- **F-R6 ("from that point" for a module's top level): kept.** §3.2's "From that point:" is unchanged. A module's top
  level runs after the module is compiled, so its effect on the importer starts at the end of the `use`.
- **F-R7 (`*UNIVERSAL::import`): kept.** Goal 2 lists it. §3.2 still does not say that a write into `UNIVERSAL`
  reaches every `use` of a package that has no `import` of its own.
- **F-R8 (§1.2's citations): kept.** §1.2 still says "`forestReader` in `internal/chart/load/begin.go`". It still says
  a statement "counts as a gap only if `mayDefine` … matches it", but at a loaded file's top level that match is passed
  over (`stmtReader.read`).

## New findings on revision 4

### N1 (blocking). A `.tpm`-backed module's own code can write packages its `.tpm` does not declare, and they get no gap

§3.2 makes "a package backed by a `.tpm`" open. §3.3 treats that as the case of an open package "with no unknown
write", whose gap is given "at the `use` of the module the `.tpm` declares". So loading a module from its `.tpm` is
not treated as an unknown write. But the real module's top level still runs, and in perl it can create packages the
`.tpm` does not mention:

```
perl -MO=Deparse -e 'use Scalar::Util (); List::Util::max 1, 2;'   # &List::Util::max(1, 2);
perl -c -e 'List::Util::max 1, 2;'                                  # Number found where operator expected … near "List::Util::max 1"
```

On `origin/pu`, `internal/parse/declarations/Scalar/Util.tpm` declares only `package Scalar::Util`. A
`List/Util.tpm` also exists, but this file has no `use List::Util`. A builder cannot apply §3.2 and §3.3 here:

- If "backed by a `.tpm`" means "a `.tpm` file exists for it", `List::Util` is open. But the gap's place, "the `use` of
  the module the `.tpm` declares", does not exist in this file.
- If it means "a package a loaded `.tpm` declares", `List::Util` is closed: no statement the loader saw wrote it, and
  loading from a `.tpm` is not an unknown write. `List::Util::max` is then read as absent with no gap. That is the
  anti-goal "A fact that an unknown write may have changed, read with no gap", and perl disagrees.

The fix is a decision about what the loader may assume of a `.tpm`-backed module's real code. There are three options:

- **(a)** Loading from a `.tpm` is an unbounded write. This is correct, but it puts a gap at every `use` of every
  `.tpm`-backed module.
- **(b)** Loading from a `.tpm` opens every package the loader has not seen closed, with the gap at that `use`.
- **(c)** A `.tpm` declares the packages its module loads, and the rest are a gap.

That is perigrin's call or an explicit orchestrator proposal to be assessed. A builder should not pick one silently.

### N2 (residual). Two gaps for one write at the same `use`, against goal 1's "exactly one"

Take an unrecognised statement at module M's top level. §3.3 gives "one gap per unknown write … at the `use` or `no`
that loaded or ran it". §3.4 also makes M `Dynamic`, so `exports.go` adds its module-wide `unread`, "M may define subs
in its caller that no list shows (its own import, a base's, or a computed glob)", at the same `use`. Goal 1 says
"exactly one gap". The `Dynamic` line also does not carry what §3.1 requires a gap's reason to be, "the statement's
position and kind". Proposed: say that for a newly `Dynamic` module, the module-wide line is that write's gap, and that
it carries the write's position and kind.

### N3 (residual). Which attribute declarations call a handler, and where their gap goes

§3.1 makes "an attribute handler (`MODIFY_CODE_ATTRIBUTES`)" compile-time code. The statement that runs the handler
is `sub h :Foo {}`. That statement is usually in the main file's top level, which is not compile-time code itself.
perl's built-in attributes (`:lvalue`, `:method`, `:const`, `:prototype(...)`) call no handler. Say that a `sub`
declaration with an attribute that is not built in runs the package's `MODIFY_CODE_ATTRIBUTES`, unbounded unless the
loader reads that sub, and that its gap is at the declaration.

### N4 (residual). "Package separator" should name `'` as well as `::`

On 5.42.0, a symbolic glob name still splits at `'`, even under `use v5.42`:

```
perl -e 'use v5.42; my $x = "X'\''y"; no strict "refs"; *{"M::$x"} = sub {1}; print join(",", keys %M::), "\n"'   # X::
```

§3.2's "known to hold no package separator" is right only if the builder counts `'` as one. Name both.
