**Recommendation: modify** — revision 104d1300

Participant P (perl semantics), round 2. I read the subject at `104d1300` (`git log -1 --format=%h` in the worktree), compared it with `c47575d4`, and read the ruling "The amendment's direction after round 1" in `rulings.md`. Every perl result below was observed on perl 5.42.0. The loader claims were read at origin/pu (`c6909bfa`). Scratch files are in `/tmp/claude-0/-home-user/f57559af-f6d7-50b1-b4d1-2c3218e70a25/scratchpad/assess-cts/P/`.

The direction is ruled, and revision 3 states the ruling correctly. Its rule (§3.1) is the one P1 asked for. One blocking finding remains: §3.2's list of what an unbounded write reaches is narrower than "may write anything", and narrower than §3.1's own scope.

## Round-1 findings

**P1 (blocking): released.** §3.1 now gives the rule rather than a list: "In compile-time code, each statement is one of three things: Evaluated … Known to leave the state unchanged … Neither. Anything else is an unknown write". It also defines compile-time code to include "a `BEGIN` or `UNITCHECK` block's body; a module's top level as it loads; an `import` or `unimport` …; any sub that code calls which the loader reads". §5 makes this checkable: "A statement in compile-time code that the reader neither evaluates nor allow-lists gives a gap." The round-1 routes `$main::{PI} = \3`, `delete $main::{f}` and `*UNIVERSAL::import` are named in §5's goals. There is one caveat on the allow-list, R1 below, and it is residual.

**P2 (blocking): partly released, and the rest is carried into N1.** The single stash is gone: "every package from that point is open, including packages no statement has named yet". The open/closed status I asked for is in §3.2: "A package is **closed** when every statement that could write it has been evaluated or allow-listed." The list of what an unbounded write reaches still leaves out `@INC`, lexical names, and names already recorded. That is N1.

**P3 (blocking): released.** §3.2: "A package backed by a `.tpm` is open … after `use Carp ()`, perl 5.42.0's `Carp::` holds 31 subs, and the loader records 6." §5 adds: "A qualified name read from an open package that the loader has not recorded gives a gap. This includes a `.tpm` package." The revision also says that this extends "Gap until RD retires" beyond hints and is the orchestrator's proposal, which is correct.

**P4 (blocking): released.** §1.1 now lists "lexically scoped names (`my sub`, `our`, `builtin::export_lexically`)". §3.1 says "The rule applies to every kind of state the parse reads: definitions and exports, `%INC`, `@INC`, hints and lexically scoped names." The state model itself is deferred by ruling, so a missing fifth part of the state no longer arises. §3.2's unbounded case still has to cover lexical names, which is N1.

**P5 (blocking): released.** §1.1 now reads: "Without the `BEGIN` line, perl stops at the `use` with "Can't locate M.pm in @INC". Without both that line and the `use`, `g 1, 2;` is a syntax error at line 3, near "g 1"." That matches 5.42.0.

**P6 (residual, `import` as a method lookup through `@ISA` and `UNIVERSAL`): kept in the ledger.** Under the rule, a `use` whose `import` is found through an open package should be a gap. That is a read rule for eb47's issue.

**P7 (residual, `local` and delete): kept for `local` only.** §5 now names `delete $main::{f}`. `local *main::f = sub {1}` in a `BEGIN` is still a recognisable glob assignment that perl undoes when the block exits. If the loader evaluates it as a plain assignment, it states `f` defined when perl has `f` undeclared.

**P8 (residual, phasers and which scope a module's load writes): released.** §3.1 names `UNITCHECK`. The loader already applies a module's top-level hint calls to the scope that first requires it (`loaded` and `loadTags` in `internal/chart/load/hints.go`: "perl 5.42.0 runs a module's top level once, with the scope that first requires it compiling"). The seal is deferred along with the model.

**P9 (residual, `%INC` statuses and `@INC` hooks): `%INC` statuses mooted, `@INC` hooks kept.** The `%INC` statuses were part of the deferred model. A code ref unshifted onto `@INC` is still an `@INC` edit the loader has to treat as unknown rather than evaluate as a path.

## New findings on revision 3

### N1. BLOCKING. §3.2: an unbounded write reaches less than "anything", and less than §3.1 says

**Claim.** §3.2, "Unbounded. A string `eval`, a call through a variable, an unread helper or an unrecognised statement may write anything". The consequences it then lists are three: every package from that point is open; the hints in force are unknown; any module it could load is an unknown `%INC` write. §3.1 says "The rule applies to every kind of state the parse reads: … `%INC`, `@INC`, hints and lexically scoped names."

**What is wrong.** On 5.42.0 an unbounded write also reaches three things the bullets leave out.

`@INC`:
```
$ perl -e 'BEGIN { my $c = sub { unshift @INC, "inc2" }; $c->() } use Found; print "found\n"'
found
$ perl -e 'BEGIN { eval q{unshift @INC, "inc2"} } use Found; print "found\n"'
found
```

Lexically scoped names:
```
$ perl -MO=Deparse -e 'no warnings; BEGIN { my $c = \&builtin::export_lexically; $c->(lx => sub {1}) } lx 1, 2;'
lx 1, 2;                    # without the BEGIN: Number found where operator expected (Do you need to predeclare "lx"?)
$ perl -MO=Deparse -e 'no warnings; BEGIN { eval q{ builtin::export_lexically(lx => sub {1}); 1 } } lx 1, 2;'
lx 1, 2;
```

Names already recorded, in a package that "open" leaves known for them:
```
$ perl -MO=Deparse -e 'sub f($) {1} print f 1, 2;'
print f(1), 2;
$ perl -MO=Deparse -e 'sub f($) {1} BEGIN { my $s = q{no warnings; *f = sub {1}}; eval $s } print f 1, 2;'
print f(1, 2);
$ perl -c -e 'sub f {1} BEGIN { eval q{delete $main::{f}} } f 1, 2;'
Number found where operator expected (Do you need to predeclare "f"?)
```

**Consequence if it ships.** A builder who implements the three bullets keeps `@INC` known after such a write. §5.2a then lets the loader report "Can't locate Found.pm" and refuse a file that perl compiles. That is worse than a gap: it is a refusal, against G1 and against the accepted "Can't locate applies only when … the loader knows that whole `@INC`". The lexical name `lx` stays absent with no gap. `f`'s recorded `($)` is read as a fact after a write that changed it. Revision 3's own anti-goal, "An unknown that reaches a read as a fact", is broken in all three cases.

**Fix.** In §3.2's unbounded case, add three bullets:
- `@INC` from that point is unknown, so a module the loader does not find is a gap rather than "Can't locate";
- the lexically scoped names in force are unknown;
- names already recorded in an open package are unknown from that point, not only the unrecorded ones.

The simplest way to say all of this is that an unbounded write makes every kind of state §3.1 lists unknown from that point.

### R1. RESIDUAL. §3.1: the allow-list must exclude forms that run user code implicitly

"Known to leave the state unchanged" is false for some forms that look harmless. On 5.42.0:
```
$ perl -MO=Deparse -e 'sub D::DESTROY { *main::dz = sub {1} } BEGIN { my $o = bless {}, "D"; } dz 1, 2;'
dz(1, 2);                   # DESTROY at the BEGIN block's scope exit
$ perl -MO=Deparse -e 'package O { use overload q{""} => sub { *main::oz = sub {1}; "s" } } BEGIN { my $s = "" . bless({}, "O") } oz 1, 2;'
oz(1, 2);                   # overloaded stringification inside a concatenation
```

A tied variable's `STORE` or `FETCH` is the same kind of case. The reason the allow-list records for each form has to hold when the operands are objects, tied, or carry magic. Which forms qualify, and how each one is tested, belongs to eb47's issue, not to the amendment.

## Verdict

**Modify.** One blocking finding, N1, which needs three bullets in §3.2. Everything else from round 1 is either released or a residual in the ledger.
