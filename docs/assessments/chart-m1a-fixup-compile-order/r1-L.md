# Round 1, participant L (loader codebase): M1a §4.2 row C amendment

**Recommendation:** modify. One blocking finding (L1): §3's "the one difference" is false. A BEGIN block on a discarded branch differs too, not only a module. The rest of the codebase claims hold at origin/pu, and the mechanism can be built on this loader. Everything else is residual and goes to issues (b) to (d).

Revision read: `docs/plans/2026-12-21-chart-m1a-fixup-compile-order-amendment.md` at commit 062b495d (blob e5768bf1), worktree `.claude/worktrees/asm` at origin/pu bd77cb2c. Code read at bd77cb2c.

Probes ran from a scratch test added with `go test -overlay`, so no tree file changed. The scratch test is `/tmp/claude-0/-home-user/f57559af-f6d7-50b1-b4d1-2c3218e70a25/scratchpad/probeL/probe_test.go`, run as `go test -overlay …/probeL/overlay.json -run TestProbeL ./internal/chart/load/`. Perl results are from 5.42.0.

## 1. Codebase: do the subject's claims hold?

**"The loader already resolves `use` and `BEGIN` in compile order."** True. `session.imports` (begin.go:1448) merges `f.uses` and `st.begins` and handles each in order of the byte where it ends (`f.uses[u].end < begins[b].end`). A `use` inside a BEGIN block is handled before the block, and an inner block before an outer one. `st.begins` also carries class `:isa` and attribute declarations (`f.declarations`). The rulings' qualifier is still true: the statements come from one read of the whole file (`File.statements` walks the whole forest before `imports` runs).

**"Nothing is reloaded, statements already processed are kept."** This can be built. The first statement that ends past a point P triggers the decision, so every statement already handled ends at or before P. Its tokens are the prefix that the decided path shares with the plain path. What it left behind is keyed by byte: `Decl.Pos`, `Hint.Pos`, `Operator.Pos`, `Unread.Pos`, `Result.Opened` and `session.top`. `Result.Scope` reads only those. Modules are cached in `session.read`, so nothing is reloaded. See L3 for the state that a re-parse does invalidate.

**"Nothing is injected into the lexer and nothing is re-lexed."** This can be built, but not the way the spike did it. The spike injected the decided tokens through `lex.SpikeHook` inside `lex.Tokenize` (`bed5-spike-toggles.diff`) and reloaded from scratch. Building it without injection needs two changes:
- the decided path is walked from the on-demand lattice, as the spike's `walk()` does. `lex.Chart`'s `paths` hold only the plain path and one path per fork that leaves it, so a path with two decisions away from plain is not among them (residual, issue (b));
- the loader's scanner reads that path's tokens (L2).

**"The consumer API never exposed them: not `Forest.Root`, `SPPF.Root()` or `Node[N]`."** True of anything a consumer can do, but loosely worded (L5). Nothing outside `internal/chart` can import `forest` (`TestNoConsumerImportsChartInternals`). `cst.Parse` does not exist at bd77cb2c. No non-test caller sets `Options.Branching`. Inside `internal/chart`, though, `cst/sppf.go` was built to show a branching forest. `SPPFNode.Span` switches to `branchSpan` and `edgeAt` when `Forest.Joins` is set, and `TestSPPFViewOnBranchingLattice` says the view "shows every branch's readings".

**"bed5's spike … matched perl 5.42.0 at all 264 points perl reaches."** Accurate. In `bed5-cmp.tsv`, 264 rows match and 11 are `not-reached` by perl. All 275 points are in top-level `.t` files (perl.git `op/`, `re/`, `io/`, `japh/`; T1 `refcount/`). None is inside a module (L4).

## 2. Architecture

§1 quotes row C exactly as it stands in the accepted design (line 68). The direction follows perigrin's rulings: "Incremental loader", "Re-parse is fine (Recommended)", "Split into (a)–(d) (Recommended)" and "Retire it, amend §4.2 (Recommended)".

One point for the architecture lens. The header says "the two bullets under 'What follows' that describe it" change, but the body never names them or gives their new text. Bullet 4 ("M1a teaches them a branching one") becomes false once the all-branches parse is retired (residual, flagged for A).

## 3. Direction

The direction is right. The loop decides each point when the first statement ending past it is about to be handled. That fits `imports` as it is, and everything already handled is keyed by byte. The rulings already chose this shape over the full rewrite.

## Findings

**L1 (blocking), §3 "The one difference is a module named only on a discarded branch."** This is false. Row C's loader runs every compile-time statement on the plain path before any point is decided. That includes BEGIN blocks, `use lib` and `@INC` edits, pragmas and feature hints, and class or attribute code, not only module loads. The mechanism skips all of them on a discarded branch.

Probe:
```
$ printf 'foo /1;#/; BEGIN { *bar = sub { @_ } }\nbar /2/ +1;\n' > c.pl; perl -MO=Deparse c.pl
'foo' / 1;
'bar' / 2 / 1;
# loader at bd77cb2c, Load(c.pl):
decl bar proto="" known=true pos=38
```
Perl reads `foo` as division, so the BEGIN block sits in a comment and `bar` is undeclared. The loader at bd77cb2c reads the plain path. It runs the BEGIN and declares `bar` as a list operator from byte 38, so the point at `bar` reads a regex. The mechanism decides `foo` before it handles the BEGIN (which ends past the point) and never runs it. That is a difference, and no module is involved.

Issue (c) already says it more broadly: "a `use`, a `sub` or a pragma on a discarded branch does not apply".

There is also a difference in the other direction, depending on how row C is read. A `use` that exists only on a kept branch away from the plain path is never seen by the loader at bd77cb2c:
```
$ perl -MO=Deparse -e 'use Fcntl qw(O_RDONLY); O_RDONLY /1; use Data::Dumper; #/;'   # → use Data::Dumper; compiled
loader: scan uses=[Fcntl]  Loaded=[Fcntl]
```

If it ships: the subject understates what changes. Issue (d)'s re-baseline would be judged against "only modules differ" and would find BEGIN and pragma lines it cannot explain.

Fix: say that compile-time code on a discarded branch (a `use` or `no`, which loads its module, or a BEGIN block) is not run, where row C's loader ran it; and say whether row C is read as loading the plain path's modules or every branch's.

**L2 (residual → issue (c)), §2 "reads its later statements from it".** The loader has a second, plain lexer. `scanAs` (scan.go) calls `lex.Tokenize` and produces `f.toks`, `f.uses`, the package at each token (`f.packages()`), the class-feature flags, and the token indices of BEGIN blocks. `File.statements` only removes scanner uses that the forest does not hold; it never adds one (begin.go:380). `pkgAt` falls back to `"main"` for a forest token with no scanner token at the same byte. So re-parsing the forest alone would miss the Fcntl case above. Issue (c) already says "`scanAs` reads that path's tokens instead of lexing the file itself". Add the Fcntl probe to (c) as a test.

**L3 (residual → issue (c)), loader state that a re-parse invalidates.**
- Byte-keyed state survives (§1 above).
- Scanner token indices survive only because the decided path shares its prefix up to P: `use.at`, `beginBlock.at`, `entry.at` with `compiling.ranBefore`, and `inBegin`'s `st.f.toks[blk.at]`. (c) should state that invariant, including for a nested point decided within a kept non-plain reading.
- Forest-keyed state must be rebuilt from the new forest, by re-running `File.statements`: `fileSub.node` (used by the tagger at hints.go:310 and 317), `forestReader.globs` (keyed by token index), `r.must` (`mandatory`), and the `certain` sets behind "the block reads more than one way" and `tagger.sure`.
- One case is open. A BEGIN block that ends before P and was skipped as reading more than one way under the plain forest stays skipped, even if the decided forest reads it one way. That happens only if readings before P can depend on tokens after P. Test it in (c).

**L4 (residual → issue (c)), points inside a module.** §2 says "the file's decided path" and does not limit it to the top-level file. Issue (c) intends module points ("`rd-differences.txt` … where a module's point is decided"). But the evidence covers only top-level files: all 275 spike points are in `.t` files. A module is built narrowed to an empty scope (`readSource` → `buildAs(…, true, …)`) and resolved under its own `fileScope`. Then `readForest`, `tagImport`, `tagTop` and `definitions` read node ids from that one forest, so all of them must run on the final decided forest. (c) needs at least one module point, checked against perl.

**L5 (residual, wording), §3 "the consumer API never exposed them".** A sharper sentence: "no consumer could reach them: `Parse` never turned branching on, and nothing outside `internal/chart` can import `forest`". Retiring the all-branches parse in (d) also leaves dead code beyond `branches.go`'s 295 lines: `Forest.Joins`, `cst`'s `branchSpan` and `edgeAt`, and `sppf_branching_test.go`. Name them in (d), not in the subject.

**L6 (residual → ledger), §3 "every one of those comes from a statement compiled before it".** Byte position and compile order differ inside a heredoc body. Perl parses the body when it meets `<<E`, before the rest of that line:
```
$ printf 'sub foo { 7 }\nprint <<E; BEGIN { no warnings; *foo = sub () { 4 } }\n@{[ foo /2/ +1 ]}\nE\n' | perl -MO=Deparse
print "@{[&foo(/2/ + 1)];}\n";        # the BEGIN at an earlier byte was not yet compiled
```
With the BEGIN on its own line before the `print`, the body reads `2.0`. Row C's positional rule (§5.5) has the same limit, so the outcome is still unchanged against row C. Record it as a limit of §5.5's positional imports, not of this amendment.

**L7 (residual → issue (b) or (c)), §2 "under the declarations the loader has brought in up to that byte".** The file's own `sub` declarations reach the decision through resolve's `lookup`, which reads them from the forest, not from the loader. When the plain path has no forest (`File.Forest == nil`), `loadFile` calls `refused` and reads no statements, so the incremental loader has nothing to ask about. That is the ruled known gap ("Known gap, test + issue (Recommended)"); (c) should carry its test.

**L8 (residual → issue (d)), the loader's decision and `forest.Parse`'s.**
- `Result.Scope` passes on only the `feature` hints. `Parse` narrows to library operators, while the loader builds un-narrowed.
- Agreement is plausible but untested. (d) should assert that the loader's decided path and `Parse`'s are the same at every census point, beyond the 16 the rulings accept as differing between (c) and (d).

I did not check: corpus-wide runs (a `make test` was already running); whether the chart lexes code interpolated in a heredoc body (L6); and whether the L3 prefix-ambiguity case occurs in practice.
