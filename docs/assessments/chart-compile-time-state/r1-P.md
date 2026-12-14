**Recommendation: modify** — revision c47575d4

Participant P (perl semantics), round 1. Subject read from the file at `c47575d4` (branch docs/chart-compile-time-state). Every perl result below is from perl 5.42.0 (`perl -v`: "v5.42.0 built for x86_64-linux-thread-multi"), scratch files in `/tmp/claude-0/-home-user/f57559af-f6d7-50b1-b4d1-2c3218e70a25/scratchpad/assess-cts/P/`.

The direction is right: perl's parse reads one interpreter state at a position, and a model of that state is the correct move away from per-route records. What does not hold yet is the amendment's central promise, that "A route the loader does not model then lands as unknown by default" (§2, approach 2). §3.2 as written does not deliver it, and the state in §3.1 is missing a part perl has. Four blocking findings, all fixable inside the amendment's direction.

## Confirmed

- §1.3's rows I could run reproduce: `BEGIN { require M; push @M::EXPORT, "f" } use M; f 1, 2;` deparses `f(1, 2)`; `*M::EXPORT = ["f"]` the same; `package M; *a1 = *nosuch` leaves `&M::a1` undefined; `BEGIN { my $n="M::f1"; *$n = sub {1} }` defines `M::f1`.
- §3.2's compile order: `BEGIN { print "block\n"; use if (print("use\n")), "strict" }` prints `use` then `block`.
- §3.4 for the analysed file: `*f = sub {1}; f 1, 2;` is "Number found where operator expected (Do you need to predeclare "f"?)". A run-time write changes nothing that file's parse sees.
- §6's count: after `use Carp ()`, `Carp::` holds 31 defined subs ("6 plus about 25" is right).
- §1.1's hints as lexical: a `require`d file starts with fresh hints (`use strict; use N;` where N.pm assigns `$y = 1` compiles).

## Findings

### P1. BLOCKING. §2 (approach 2) against §3.2: nothing makes an unrecognised write land as unknown

**Claim.** §2: "A route the loader does not model then lands as unknown by default instead of as nothing." §3.2 defines two cases: an effect the loader evaluates is a write, and "an effect the loader cannot evaluate" writes unknown, illustrated by five bullets.

**What is wrong.** Both cases assume the evaluator has already seen that a statement is an effect. A statement it reads as not touching the state (or does not read at all) writes nothing, which is §1.2's failure again: "A route the scanner does not recognise changes nothing, so it produces neither a fact nor a gap." perl's set of routes for writing a stash or a hint at compile time is open, and most of it looks like no write. Each of these runs on 5.42.0 and fits none of §3.2's five bullets:

```
$ perl -MO=Deparse -e 'BEGIN { $main::{PI} = \3 } print PI + 1;'
print 4;                                   # stash hash slot, no glob: a constant
$ perl -MO=Deparse -e 'BEGIN { my $st = \%main::; $st->{K} = \7 } print K + 1;'
print 8;                                   # the stash through a reference
$ perl -e 'BEGIN { my $h = \%^H; $h->{feature_say} = 1; $^H |= 0x20000;
                   $^H = ($^H & ~0x1c000000) | 0x1c000000 } say "via ref";'
via ref                                    # %^H through a reference, $^H bits directly
$ perl -c -e 'sub f {1} BEGIN { delete $main::{f} } f 1, 2;'
Number found where operator expected (Do you need to predeclare "f"?)   # a delete
$ perl -MO=Deparse -e 'BEGIN { *UNIVERSAL::import = sub { *{caller()."::g"} = sub {1} } } use NI; g 1, 2;'
g(1, 2);                                   # NI has no import; UNIVERSAL's runs
$ perl -MO=Deparse -e 'BEGIN { *CORE::GLOBAL::time = sub ($) { 1 } } print time 1;'
print &CORE::GLOBAL::time(1);
```

An evaluator that does not see `$st->{K} = \7` as a write leaves `K` absent: perl reads `K + 1` as a constant, the loader reads a bareword, and there is no gap. That is exactly §1.3's shape ("stated a fact where it should have recorded a gap").

**Consequence if it ships.** The restructuring keeps every existing route and adds the five bullets, and the next review gate finds the next route the same way. §5's goal "every entry it read was written by an effect the loader evaluated" stays an aspiration about completeness that nothing enforces. The anti-goal "an entry treated as known that no evaluated effect … wrote" is met only for *known* entries, while the failures in §1.3 are wrongly *absent* entries.

**What would make the claim true.** It needs a rule, not a longer list: in code that runs at compile time (a `BEGIN` block, an `import`, a module's top level as it loads, a module's `UNITCHECK`, and any sub those call), every operation the evaluator has not shown to leave the state unchanged is a write of unknown, unbounded unless the evaluator bounds it. "Shown unchanged" is the closed list (a `my` assignment to a non-reference, `print`, arithmetic…), and everything else, references and aliases included, is the open default. The five bullets then become examples of the default rather than the definition of it. Whether that default floods real modules with gaps (Moose's `has` at a module's top level, `__PACKAGE__->mk_accessors`) is a measurement for refinement, and §6's first question already asks for it. That cost is a diagnostic, not a reading: §3.3 builds an unknown read as absent, so the parse is the same either way.

### P2. BLOCKING. §3.2: "the whole stash is unknown" bounds an unbounded effect to one stash

**Claim.** "Where it cannot bound what an effect may touch, the whole stash is unknown."

**What is wrong.** An effect the loader cannot bound can touch every stash, including ones that do not exist yet, plus `%INC`, `@INC` and the compiling scope's hints. On 5.42.0:

```
$ perl -MO=Deparse -e 'BEGIN { my $s = "sub Foo::Bar {1}"; eval $s } Foo::Bar->new;'
Foo::Bar()->new;                 # without the BEGIN: 'Foo::Bar'->new;  (a new stash)
$ perl -e 'BEGIN { require feature; eval q{feature->import("say")} } say "hi"'
hi                               # a string eval at BEGIN writes the outer scope's hints
$ perl -MO=Deparse -e 'BEGIN { my $c = sub { *Other::f = sub {1}; $INC{"Q.pm"}=1 }; $c->() } Other::f->x; use Q;'
Other::f()->x;  use Q;           # a call through a variable writes another stash and %INC
```

With "the whole stash" (singular, and presumably the current package's), `Foo::Bar`, `Other`, `%INC` and the hints keep their known or absent entries, and those are wrong facts with no gap.

**And the three statuses cannot hold the fix.** "Known, unknown with a reason, or absent" is per entry. An unbounded write has to make unknown the names nobody has mentioned yet (`Foo::Bar::new`, `Other::f`), and there is no entry to mark. The state needs a status above the entry: each stash is closed (every name it holds was written by an evaluated effect or declared complete) or open (an unmentioned name is unknown, with the reason that opened it), and the state as a whole can be open for stashes not yet created. Then "absent" means "not in a closed stash". The same status answers P3.

**Consequence if it ships.** The `Dynamic` flag the amendment retires was module-wide. Its replacement is narrower, to one stash, exactly where narrowing is not justified, so some routes §1.3 records as "no gap" stay "no gap".

### P3. BLOCKING. §6, last bullet, contradicts §3.1, and "absent" is not perl's answer

**Claim.** §6: "Under §3.1 those names are absent, not unknown: the `.tpm` did not declare them."

**What is wrong.** §3.1 says the opposite: "a `.tpm` that declares nothing about an entry is not a statement that the entry is empty", applying "Gap until RD retires (Recommended)" generally. A `Carp.tpm` that names 6 subs says nothing about `Carp::caller_info`, so under §3.1 that name is unknown, not absent. perl agrees that absent is wrong:

```
$ perl -e 'use Carp (); my @s = grep { defined &{"Carp::$_"} } keys %Carp::; print scalar(@s)'
31
$ perl -MO=Deparse -e 'use Carp (); Carp::caller_info->x; Carp::nosuch->x'
Carp::caller_info()->x;
'Carp::nosuch'->x;
```

Absent makes the loader read `Carp::caller_info->x` the way perl reads `Carp::nosuch->x`, which is a wrong fact, not a gap: the anti-goal of §5.

**Fix.** Settle it rather than leave it open, because §3.1 and the ruling already decide it: a `.tpm`-backed package's stash is open (P2), so an undeclared qualified name in it is unknown, and a `.tpm` may declare its stash closed. A stash read from the module's own source with no unknown write is closed, and only there is an undeclared name absent, as perl has it.

### P4. BLOCKING. §1.1 and §3.1 omit the lexical name scope, which the loader already holds

**Claim.** §1.1 lists what `BEGIN`-time code leaves behind: stashes, `%INC`, `@INC`, and hints (`$^H`, `%^H`, warning bits). §3.1's state is those four.

**What is wrong.** perl also keeps lexically scoped names that the parse reads, and they are neither stash entries nor hints: `my sub`/`state sub`, `our`, `use builtin`'s imports and the `use v5.39`+ bundle's, and `builtin::export_lexically`. On 5.42.0, with `LX.pm` = `package LX; use v5.40; sub import { builtin::export_lexically(lx => sub {1}) } 1;`:

```
$ perl -I. -MO=Deparse -e '{ use LX; lx 1, 2; BEGIN { print STDERR "stash has lx: ",
    (exists $main::{lx} ? 1 : 0), "; hints say? ", ($^H{feature_say}?1:0), "\n" } }'
stash has lx: 0; hints say? 0
    lx 1, 2;                               # a list-operator call, from a lexical, not the stash
$ perl -I. -c -e '{ use LX; } lx 1, 2;'
Number found where operator expected (Do you need to predeclare "lx"?)  # ends with the block
$ perl -MO=Deparse -e 'my sub f {1} f 1, 2;'
f 1, 2;
$ perl -c -e 'use strict; { our $o; } $o = 1;'
Variable "$o" is not imported ...           # our is lexical too, and strict vars reads it
```

The loader holds these today (`Decl.Lexical`; `lexExport` in `internal/chart/load/hints.go`; `internal/chart/load/builtins.go`; the lexical-sub spans in `forest.go`). §5.2a of the accepted design names lexical exports explicitly.

**Consequence if it ships.** Either lexical names stay in today's records beside the state, which is the anti-goal "a second table of the same facts kept beside the state", or the move drops them and §3.5's "What the loader detects" changes. In both cases §5's goal "every fact the loader states is read from the state" cannot pass. Add a fifth part to §3.1, the compiling scope's lexical names, scoped like the hints and bound to no package (or say explicitly that the hint scope carries them).

### P5. BLOCKING (a one-line fix). §1.1: the error quoted without the `BEGIN` line is not perl's

**Claim.** "Without the `BEGIN` line, `g 1, 2;` is "syntax error at -e line 1, near "g 1""."

**Evidence.** Without the `BEGIN` line, the `use M` that remains fails first:

```
Can't locate M.pm in @INC (@INC entries checked: ...) at -e line 3.
BEGIN failed--compilation aborted at -e line 3.
```

Only without both the `BEGIN` line and the `use` is it `Number found where operator expected (Do you need to predeclare "g"?) at -e line 3, near "g 1"` / `syntax error at -e line 3, near "g 1"`. The point stands. The sentence should say "without the `BEGIN` line and the `use`", and quote the line number the example actually has. The design requires every claim about perl to be one observed on a named version (accepted §7), and this one is not what 5.42.0 prints.

### P6. RESIDUAL. §3.1 and §3.3: `import` is a method lookup, not one stash entry

§3.1 makes `import` "an entry like any other". What `use M` runs is `M->import`, resolved through `M`'s `@ISA` chain and then `UNIVERSAL` (P1's `UNIVERSAL::import` example; `BEGIN { @H::ISA=("Exporter"); @H::EXPORT=("g") } use H; g 1, 2;` deparses `g(1, 2)` with nothing written to `H::import`). A read of `import`, or of `can`, has to walk the method resolution order, and an unknown `@ISA` or an open stash anywhere on that path, `UNIVERSAL` included, makes it unknown. When nothing is found, `use NI qw(a b)` is only a warning on 5.42.0 ("Attempt to call undefined import method with arguments … via package "NI""), and the file compiles. In the same vein, reads of a builtin's name consult `CORE::GLOBAL::` (P1). These are read rules for refinement and the regression corpus.

### P7. RESIDUAL. §3.2: writes that perl undoes, and deletes

`local` in a `BEGIN` looks like "a literal glob … assignment", which §3.2 says is evaluated, but perl restores it when the block exits:

```
$ perl -c -e 'BEGIN { no warnings; local *main::f = sub {1} } f 1, 2;'
Number found where operator expected (Do you need to predeclare "f"?)
```

Applied as a write, it states `f` known where perl has it absent. `delete $main::{f}` (P1) removes a declaration, so a write can also remove an entry. Both belong in §4's regression corpus. How the evaluator models scope exit is the implementing issue's call.

### P8. RESIDUAL. §3.2 and §3.4: which compiling scope a module's load writes, and which phasers count

A module's top level runs during its user's `BEGIN`, and a hint call made there lands in the user's compiling scope at the `use`, not only calls made from `import`:

```
TL.pm: package TL; require feature; feature->import("say"); *main::tl = sub {1}; 1;
$ perl -I. -e 'use TL; tl 1, 2; say "say on in caller";'
say on in caller
TS.pm: package TS; require strict; strict->import; 1;
$ perl -I. -e 'use TS; $zz = 1;'
Global symbol "$zz" requires explicit package name ...
```

That top-level run happens once, on the first `use`. A module's `UNITCHECK` also runs before control returns, so it writes the user's state (`UNITCHECK { *main::uf = sub {1} }` makes `use U; uf 1, 2;` compile), while its `CHECK` does not (`cf 1, 2` is a syntax error). §3.2's list of writers should name `UNITCHECK` and say which scope a module's load writes. §3.4's seal should say it is the *analysed file's* run time that is sealed: a loaded module's run time is its user's compile time, and §3.2 already relies on that. Neither is a direction problem.

### P9. RESIDUAL. §3.1: `%INC`'s statuses are not perl's, and `@INC` holds more than paths

perl's `%INC` has three states for a key: absent; present with a true value; present and undef after a failed compile, where a second `require` dies with "Attempt to reload Bad.pm aborted. Compilation failed in require". "Loading (in a cycle)" is not a separate state. The key is set before the file compiles, so a cyclic `use` returns at once, as if the module were loaded (`Cy1.pm` sees `$INC{"Cy1.pm"}` = `Cy1.pm` during its own compile), and `import` is called on a partly compiled package. "Refused" conflates "not found" (absent) with "failed" (undef). The list also differs from §2's known, unknown and absent. `@INC` can hold a code ref that supplies a module (`BEGIN { unshift @INC, sub {...} } use Hk; hk 1, 2;` deparses `hk(1, 2)`), so "a known prefix followed by unknown" needs a hook to count as the unknown point. Layout is §3.6's and the builder's, but the statuses should follow perl.

## Not checked

The eb21 rows of §1.3 (`$^O` guard, `-s` flag, helper `return`, Moose.tpm): Moose was not tried, and the rows were taken as given. No count of how many real modules P1's default would open. That count is §6's first question.
