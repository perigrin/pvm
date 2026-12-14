**Recommendation: modify** — revision d4a3d190

Participant P (perl semantics), round 5. I read the subject at `d4a3d190`, compared it with `9e747318`, and read the ledger through round 4. Every perl result below was observed on perl 5.42.0. Scratch files are in `/tmp/claude-0/-home-user/f57559af-f6d7-50b1-b4d1-2c3218e70a25/scratchpad/assess-cts/P/`.

Revision 6 fixes P-N4 correctly. It also adds one new perl claim that is wrong in a way a builder would act on: a `class` declaration's `:isa(BASE)` does not load `BASE` "as `use BASE` would", because it never calls `BASE->import` (P-N5). That is a one-sentence fix. Everything else in the revision holds.

## My open findings

**P-N4 (blocking): released.** §3.1 now reads: "It is called at compile time for a sub declaration (named, anonymous or lexical) or an `our` declaration … For a `my` or `state` declaration the handler runs at run time, so that declaration is not compile-time code: on 5.42.0, `my $x :Foo` with a handler that defines `ma` leaves `ma 1, 2` a syntax error". That matches what I observed in round 4: `Anon`, `Lex`, `Our` and `Named` run at compile time, and `State` and `My` run after `INIT`.

**P6, P9, P-N2, P-R2, P-R3 (residual): kept, ledger only.** Revision 6 does not touch them, and none blocks:
- P6: reading `import` through `@ISA`.
- P9: `@INC` code-ref hooks.
- P-N2: §3.2 still says "known to hold no package separator", and `'` is still one on 5.42.0.
- P-R2: "`BEGIN { *f = $x }` declares `f`" is unchanged.
- P-R3: class names opened after a `.tpm` use. This is a count for §6.

## Revision 6's perl claims, checked

| claim | 5.42.0 |
|---|---|
| `class K2 :isa(NoSuchBase) {}` fails with "Can't locate NoSuchBase.pm" | `Can't locate NoSuchBase.pm in @INC … BEGIN failed--compilation aborted` (with `use feature "class"`) |
| a sub `BASE.pm` defines is callable after `class Kid :isa(BASE) {}` | `class Kid :isa(IsaBase) {} IsaBase::ib 1, 2;` deparses as `IsaBase::ib(1, 2);` |
| `use warnings; BEGIN { $SIG{__WARN__} = sub { *main::h = sub {1} } } my $x; my $x; h 1, 2;` compiles | deparses as `h(1, 2);` |
| `my`/`state` attribute handlers run at run time | holds (round 4's trace) |

## New findings

### P-N5. BLOCKING. §3.1: `:isa(BASE)` requires `BASE` but does not import it

**Claim.** §3.1: "a `class` declaration's `:isa(BASE)`, which loads `BASE` as `use BASE` would … It is a module load like a `use`, under the same rule". §4 puts it among eb47's statements.

**Evidence.** On 5.42.0 `:isa` runs `BASE`'s load, its top level, and a version check if one is given. It does not call `BASE->import`. With `IsaBase.pm` defining `class IsaBase { sub ib {1} }` and an `IsaBase::import` that prints and defines `main::imp`:

```
$ perl -I. -c -e 'use feature "class"; no warnings; use IsaBase; imp 1, 2;'
IsaBase import called
-e syntax OK
$ perl -I. -c -e 'use feature "class"; no warnings; class Kid :isa(IsaBase) {} imp 1, 2;'
syntax error at -e line 1, near "imp 1"           # no "import called": import never ran
$ perl -I. -c -e 'use feature "class"; no warnings; class Kid5 :isa(IsaBase 9) {}'
IsaBase does not define $IsaBase::VERSION--version check failed at -e line 1.
$ perl -c -e 'use feature "class"; no warnings; class Loc {} class Kid3 :isa(Loc) {}'
-e syntax OK                                      # a class already defined is not required
$ perl -I. -c -e 'use feature "class"; no warnings; class Kid2 :isa(PB) {}'
Class :isa attribute requires a class but "PB" is not one at -e line 1.
```

**Consequence if it ships.** A builder following "as `use BASE` would" applies `BASE`'s import tags to the analysed file at the `class` line: its hint calls, exports and lexical exports. On the input above, `imp` would be read as an imported sub, and `imp 1, 2` would be read as a call where perl reports a syntax error. That is a wrong fact. It also breaks "`oracle-wrong` above 0" wherever a base class's `import` turns on a feature or exports a name. It fails this round's bar too: a builder following the text would build something wrong against perl.

**Fix.** "a `class` declaration's `:isa(BASE)`, which loads `BASE` as `require BASE` would (with a version check if one is given), unless a class `BASE` is already defined, and does not call its `import`." The rest of the bullet, "a module load … under the same rule", then holds for the load. `BASE` must be a `class`, not a plain package, but that is a perl compile error the chart need not model here.

### P-R4. RESIDUAL. §3.2: what counts as "a write of any sub" to `DESTROY`

§3.2: "A write of any sub to one of them is therefore an unbounded unknown write at the write itself, whether or not the loader reads the sub." This is right for `%SIG`, and for a glob write to `DESTROY`. Read literally, it also makes every ordinary `sub DESTROY {…}` definition in a module an unbounded write. That marks every class with a destructor `Dynamic`, with its gap, the lost "does not export" diagnostics and changed `rd-differences.txt` lines (§3.4). But a `DESTROY` can run at compile time only for an object that compile-time code created and freed, and compile-time code that blesses is already either evaluated or itself an unknown write. Whether a plain `sub DESTROY` definition counts is for eb47's issue to decide, and the gap count over chalk and T1 to judge. It does not block, because the text errs toward a gap rather than a wrong fact.

## Verdict

**Modify.** One blocking finding, P-N5, needs a one-sentence fix to §3.1's `:isa` bullet. With that fix I would accept. Released: P-N4. Kept as residuals for the ledger and eb47: P6, P9, P-N2, P-R2, P-R3 and P-R4.
