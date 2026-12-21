# Round 2, participant L (loader codebase): M1a §4.2 row C amendment

**Recommendation:** modify. I release L1. Revision 2 introduced two new false claims, which I hold as blocking:
- **L-N1:** §5's new text for "What follows" bullet 2 puts the gap diagnostic "at the `use`". For the bullet's own example, compile-time code that rewrites the symbol table, the loader puts it at the end of the BEGIN block.
- **L-N2:** §3 now says the mechanism "gives perl's branch" without exception. That contradicts §5's own "decided with that fact taken as absent".

Both fixes are a few words. Everything else is residual.

Revision read: `docs/plans/2026-12-21-chart-m1a-fixup-compile-order-amendment.md` at commit dc7dee82 (blob fceb423f), branch `docs/assess-m1a-fixup`, worktree `.claude/worktrees/asm`. I read the subject first and the diff last. Code is origin/pu bd77cb2c, which the branch only adds docs to. Perl is 5.42.0.

Probes run from scratch tests added with `go test -overlay`, so no tree file changed. The tests are in `/tmp/claude-0/-home-user/f57559af-f6d7-50b1-b4d1-2c3218e70a25/scratchpad/probeL/` (`probe_test.go`, `probe2_test.go`, `overlay.json`).

## My blocking finding from round 1

**L1, §3 "the one difference".**

What a fix had to change:
- §3's claim of a single difference;
- a list that covers every kind of compile-time code the loader runs: `use` and `no`, pragmas and feature hints, BEGIN blocks, `@INC` edits, and class or attribute code;
- a statement of how row C is read, plain path or every branch, since the `use` seen only on a kept reading depends on it;
- §2 bullet 3, if it claimed to be exhaustive. It does not: it says only that a discarded `use` is not compiled, which is still true.

Score against my bar:
- "One" is gone, and the list is introduced as "the differences known", not as complete.
- Bullet 1 names `use`/`no`, pragmas, BEGIN blocks and `@INC` edits. Class and attribute code fall under "compile-time code", and the parenthesis reads as examples.
- Bullet 2 settles the row C reading with "that the plain segmentation lacks".
- I re-checked both bullets against perl:
  - `foo /1;#/; BEGIN { *bar = sub { @_ } }` then `bar /2/ +1;` deparses to `'bar' / 2 / 1;` (the BEGIN block is never run);
  - `foo /1;#/; use lib "/nonexistent-L";` leaves `@INC` without the entry;
  - the Fcntl case deparses with `use Data::Dumper;` compiled, while the loader at bd77cb2c has `Loaded=[Fcntl]`.

**Released.** I may be biased toward accepting a fix to my own finding. It mitigates that this fix goes further than my suggested text did, and that I re-ran the probes rather than reading the diff.

## What revision 2 broke

### The §5 "Was:" quotes, word for word against M1a at 64420d21

All seven match:
- §1 item 3 (line 19);
- §4.2's heading (line 60);
- row C's cell (line 68);
- bullets 1, 2 (second sentence) and 4 (lines 77–80);
- §8's third bullet (line 150).

The ellipses drop only text that the "Now" keeps.

### The new texts

**L-N1 (blocking), §5, "What follows" bullet 2, Now: "…and the loader's gap diagnostic sits at the `use`."**

This is false for the bullet's own example. The bullet names "compile-time code that rewrites the symbol table". The loader records such a gap at the end of the BEGIN block, and there is no `use` at all:

```
src: my $n = 'foo';
     BEGIN { no strict 'refs'; *{"main::" . 'foo'} = sub { @_ } }
     foo /1;#/;
Load: Unread{Module:"BEGIN", Pos:75, Reason:"the BEGIN block at line 2 is not read: line 2: a computed glob"}
      Skipped{Line:2, Pos:75}
perl -MO=Deparse: foo(/1;#/);
```

`session.begin` (begin.go:1543–1557) puts each unread write at `blk.end`. The same holds for a glob assignment with an unknown prototype (`session.glob`, `Module: "BEGIN"`). The consumer-API wording "the `use` gets a diagnostic" comes from the `use Unread` ruling. Carried into a bullet that covers BEGIN blocks, it becomes wrong.

If it ships: the accepted M1a states a diagnostic site that the loader does not use. Issue (c) or (d) could "fix" the loader to match it, or a reviewer could flag correct code.

Fix: "…and the loader's gap diagnostic sits at the statement or `BEGIN` block that brings it in."

**L-N2 (blocking), §3 paragraph 1, "This mechanism decides each point at that moment of perl's compile order, so it gives perl's branch."**

Revision 1 claimed only equivalence with row C. Revision 2 claims an unconditional outcome, and the amendment itself contradicts it. §5's new bullet 2 says a site whose deciding declaration cannot be known "is decided with that fact taken as absent". Where the fact is real, that is not perl's branch: in the probe above, perl reads `foo(/1;#/)`, and taking the computed glob as absent reads `foo` as undeclared, which is division. The ruled known gap does the same: on a path with no forest, every word is read as package main (A3, "Known gap, test + issue (Recommended)").

If it ships: two parts of the amended decision contradict each other. A reader could take "gives perl's branch" as the acceptance bar for (c) and (d), against "Detect more" and the known-gap ruling.

Fix: "…so it gives perl's branch wherever the loader has read what perl compiled; a fact it could not read is taken as absent (§5, bullet 2)."

Promoting A3 would cover the same ground, so I raise this as a new finding instead.

**L-N3 (residual → issue (c)), §3 bullets 3 and 4 against the loader as it stands.**

Both bullets are true of perl. I re-ran P's probes:
- `perl -Ilib3 -e 'use A;'` prints `late:operator`;
- `use M; foo / 2; #/` gives `foo(/ 2; #/)`;
- with `sub M::bar {}` before the `use`, it gives `('foo' / 2)`.

The mechanism can follow perl in both cases, but not with today's module scope:
- `fileScope.scope` (exports.go:342–365) is a shortcut: "file-wide, as the ratchet's conversion of RD's scope is". Every import sits at position 0, the module's own `use`s only.
- So a point in a module would see its own later imports, and would not see a sub the importer declared in its package.
- The circular case does come out as perl reads it today, because a module still compiling has `e.compiling != nil` and no facts.

(c) has to give a module's points the session's state at the moment the module compiles, positionally. §2's "the declarations the loader has brought in up to that byte" does not say which file's byte that is. This is implementation, so it goes to (c), not the subject.

**L-N4 (residual, wording), §5, "What follows" bullet 4, Now: "…read one linear token stream (…), and still do: each reads the decided path."**

The "(…)" keeps the original citation, `TestForestLinearLatticesOnly`; README, "Linear lattices only". Neither exists at bd77cb2c (grep finds no match). bebf replaced them with README "Branch points" and `testdata/branching/linear-readers.txt`.

Also, "still do" is not true of today's tree. `forest.Build`, `narrowLattice`, `branchRefusal` and the per-branch `resolve` read a branching lattice under `Options.Branching`. It becomes true once (d) retires that path.

As a statement of the state the decision targets, it stands. Suggested wording: "…read one linear token stream: each reads the decided path (`testdata/branching/linear-readers.txt`)."

**§5's other new texts:**
- §1 item 3 and the heading: true, and consistent with §2.
- Row C's cell: true, with L-N3's caveat for modules.
- Bullet 1: consistent with "Build it as if Unread brings nothing", and reintroduces no keep-both.
- §8's third bullet: true.

## Unchanged paragraphs, read again

- **§2.** Still matches `session.imports`, which handles statements in order of their end byte, and the byte-keyed `Result`. Its "statement that ends past a branch point" stays D3/P4's residual.
- **§3 paragraph 1, "every one of those comes from code compiled before it".** I checked my L6 case, where byte order and compile order differ inside a heredoc body. The on-demand lattice has no point inside interpolated code. On `print <<E; BEGIN {…}\n@{[ foo /2/ +1 ]}\nE` and on `"@{[ foo /2/ +1 ]}"` it has no node with more than one edge, while `foo /2/ +1;` forks at byte 0. So no chart point exists where the premise fails, and L6 stays residual as a limit of §5.5.
- **§3, "the consumer API never exposed them".** Unchanged. D7 and L5 stay residual.
- **§3, the 264-point spike.** Accurate as worded ("under today's loader"). A4 and P3 stay residual.

## Ledger

I read every row. I promote none:
- **A3:** carried by L-N2.
- **A6 to A9, D2 to D7, P2 to P4:** each concerns implementation, citation or wording, and none makes a statement in revision 2 false.

My own L2 to L8 stay residual. L6 now has the probe above in its favour.

I did not check: corpus-wide runs; whether lifting `fileScope.scope`'s file-wide shortcut changes any oracle site.
