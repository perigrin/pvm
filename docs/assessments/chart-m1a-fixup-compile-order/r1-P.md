# Round 1, participant P (perl 5.42.0 semantics)

**Recommendation:** modify. The direction is right and §3's main premise holds for perl's segmentation. But §3's equivalence with "after every module is loaded" is false across files, and so is "the one difference" (P1, blocking).

Revision read: `docs/plans/2026-12-21-chart-m1a-fixup-compile-order-amendment.md` at commit 062b495d, blob e5768bf1, worktree HEAD bd77cb2c (origin/pu). perl 5.42.0. The probes are in `/tmp/claude-0/-home-user/f57559af-f6d7-50b1-b4d1-2c3218e70a25/scratchpad/assessP/`.

## Axis answers

1. **Codebase.** §2 matches the loader's shape. `session.imports` (`internal/chart/load/begin.go`) walks `f.uses` and `st.begins` sorted by their end byte. `scan.go` collects every `use` in the token stream, nested ones included. The BEGIN blocks come from anywhere in the forest. So nested `use` and `BEGIN` items are already ordered as perl compiles them. The spike that §3 cites does not test the compile-order mechanism, though (P3).
2. **Architecture.** It is consistent with the rulings "Incremental loader", "Re-parse is fine", "Retire it, amend §4.2" and with §5.5's positional imports. It does not conflict with the M1a anti-goal "A branch point decided other than by the declaration in force at its position". Compile order is that anti-goal, read more strictly than per-file byte position.
3. **Direction.** Right. Deciding as compilation reaches a point is what perl does. Where it differs from row C, the difference always favours the amendment. The defect is that §3 says the two give the same result.

## What I tested against §3's premise

The premise: "a point's decision depends only on declarations and features in force at its byte, and every one of those comes from a statement compiled before it". Each probe ran `perl -MO=Deparse,-p -e '…'`, and each result is consistent with the premise for the **segmentation**:

| Probe | perl 5.42.0 | Reading |
|---|---|---|
| `sub foo {} foo / 2; #/` | `foo(/ 2; #/)` | a definition is in force from its end, and no lookahead races it |
| `BEGIN { *foo = sub {} } foo / 2; #/` | `foo(/ 2; #/)` | the same for BEGIN |
| `my $x = do { BEGIN { *foo = sub {} } 1 } + foo / 2; #/` | `foo(/ 2; #/)` | a BEGIN in the middle of a statement applies from its own end, not from the end of the outer statement |
| `my $y = do { use POSIX "floor"; 1 } + floor / 2; #/` | `floor(/ 2; #/)` | the same for a nested `use` |
| `{ use POSIX "floor" } floor / 2; #/` | `floor(/ 2; #/)` | an import outlives its block |
| `my $x = do { sub foo; 1 } + foo / 2; #/` | `foo(/ 2; #/)` | a forward declaration inside an expression counts |
| `sub foo { foo / 2; #/ }` | `('foo' / 2)` | a sub is not declared inside its own body |
| `sub foo; sub foo { foo / 2; #/ }` | `foo(/ 2; #/)` | unless it was forward-declared |
| `sub foo(); foo / 2; sub foo($); foo / 2; #/` | `(&foo() / 2)`, then `&foo(scalar(/ 2; #/))` | a later prototype changes only later points |
| `use constant L => (1,2); L / 2; #/` | `((1, 2) / 2)` | list constants read as `()` |
| `my sub foo {} foo / 2; #/` / `{ my sub foo {} } foo / 2; #/` / `my sub foo { foo / 2 }` | term / `('foo' / 2)` / `('foo' / 2)` | lexical subs are scoped and not visible inside their own body |
| `BEGIN { eval "sub foo {}" } foo / 2; #/` | `foo(/ 2; #/)` | declared by a string eval; the loader cannot read it (Unread), which is not a compile-order matter |
| f1/f2: `foo / 1; use v5.36; #/;` then `bar {a => 1};` | `foo` declared: the `use v5.36` is swallowed, and `bar {…}` reads as a block. `foo` undeclared: v5.36 turns `indirect` off, which is a syntax error | a feature from a discarded branch never applies, as §2 says |
| f3: `foo / 1; sub bar; BEGIN { *baz = sub {} } #/;` then `bar / 2; baz / 2` | both are operators | declarations and BEGINs on a discarded branch never apply |

## Findings

**P1 (blocking), §3 "So deciding each point as compilation reaches it gives the same branch as deciding all of them after every module is loaded", and "The one difference is a module named only on a discarded branch".**

Both statements are false once a point sits in a module. A module's point depends on how far *other files* have compiled when the module compiles. That position is not a byte in the module, and "after every module is loaded" erases it.

- Circular use. `lib3/A.pm` is `sub early {}; use B2; sub late {}`. `lib3/B2.pm` contains `A::late / 1; print "late:operator\n"; #/;`.
  - `perl -Ilib3 -e 'use A;'` prints `late:operator`. B2 compiles while A is half compiled, so `A::late` is undeclared and the reading is the operator.
  - `perl -Ilib3 -e 'require A; …delete $INC{"B2.pm"}; require B2;'` prints nothing on the second compile, because `A::late` is now declared and the reading is the term.

  Deciding after every module is loaded gives the term. perl gives the operator.
- A declaration from the importer, made before the `use`. `lib2/M.pm` contains `bar / 1; @EXPORT = ("foo"); #/;`.
  - `perl -Ilib2 -MO=Deparse,-p -e 'use M; foo / 2; #/'` gives `foo(/ 2; #/)`.
  - `perl -Ilib2 -MO=Deparse,-p -e 'sub M::bar {} use M; foo / 2; #/'` gives `('foo' / 2)`. main's `M::bar` decides M's point, which decides M's `@EXPORT`, which decides main's point.

  This is a nested dependency of the kind the brief asked about. Compile order handles it, but "from its position" inside M does not.
- A `use` that appears only on a kept non-plain branch is also a difference from row C as it was built. f4 is `sub foo; foo / 1; #/; use NoSuchModXYZ;`, and `perl -c` fails with "Can't locate NoSuchModXYZ.pm". Without `sub foo;` (f5) it compiles. A loader that reads the plain path never loads this module. The amendment's re-parse does.

**Consequence if shipped:** the accepted text claims an equivalence that perl does not have. A later reader, or the implementer of (c), could treat the two orders as interchangeable. For example, they might decide a module's points from its facts once loading is complete, or test (c) against a decide-after-load oracle, and so get the circular and cross-file cases wrong while believing the decision allows it.

**Fix (text only):** say that the mechanism follows perl's compile order. Say it differs from deciding after every module is loaded wherever that would apply something perl has not compiled at the point. List the cases: a module named only on a discarded branch; a module still compiling, as in a circular `use`; and a declaration from another file whose order relative to the point is set by compile order rather than by a byte position. Then drop "one".

**P2 (residual), §3 "A point's decision depends only on declarations … in force at its byte".**

This is true of the segmentation, which toke.c decides when it lexes the word. It is not true of perl's check-time refusal for a `&` prototype. That refusal reads the prototype when the call is complete, and a BEGIN inside the arguments can change the prototype after the point's byte. Evidence:

- `perl -MO=Deparse,-p -e 'use Scalar::Util; sub foo($); foo .5 . do { BEGIN { Scalar::Util::set_prototype(\&foo, "&@") } 1 };'` gives "Type of arg 1 to main::foo must be block or sub {}".
- The same with `foo(&@)` changed to `$` mid-arguments compiles cleanly.

`resolve.called` does not model this refusal today, so nothing ships wrong. It is contrived, and it belongs in the ledger or a known-limit test rather than the decision. At most the sentence could say "segmentation".

**P3 (residual), §3 "bed5's spike checked the decision at every census point … 264 points".**

`spikeFile` in `bed5-spike_test.go.txt` decides every fork with `resl.Scope()` after a complete `load.LoadINC`. That is the decide-after-load order, applied positionally. It also hooks only the top-level source (`lex.SpikeHook` matches `src` only), so module points are never decided. The figure supports positional decisions in top-level files, which is where the two orders coincide. It is no evidence for P1's cases, or for points inside modules at all. The sentence is accurate as written. (c) should carry tests for a module point, a circular `use` and an importer's declaration of a module's sub.

**P4 (residual), §2 "Before it handles a statement that ends past a branch point".**

perl needs nested granularity here: the `do { BEGIN … }`, `do { use … }` and `do { sub foo; }` probes above. A loader that took "statement" to mean a top-level statement would decide those points too early. Today's `session.imports` already orders nested uses and BEGINs by their end, so this is right as built. The granularity, and how points after the last `use` or BEGIN get decided, belong in issue (c) as criteria, not in the decision.

## Not found

- No case where perl lexes a point before a declaration that ends before the point's byte takes effect. I tried BEGIN, `use`, `sub {}`, a forward declaration, `use constant`, `my sub` and `our sub`.
- No case where a declaration compiled after the point's byte changes the point's segmentation.
