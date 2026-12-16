# Spike: lexing on demand against fork-and-rejoin

Issue `01a28021-f6c4` of milestone `chart-consumer-api-a`, asked for by perigrin on 2026-12-16 ("Spike on-demand
lexing (Recommended)", rulings.md, "Lexing on demand before bebf"). The figures are the record. The recommendation
at the end is **the spike's**, not a ruling; perigrin decides.

**Base.** pu at `264e3233` (bea2's branching mode, merged).

**Prototype.** Branch `spike/ondemand-lex` (pushed, never merged). Its diff against pu is kept beside this report as
`on-demand-lex-spike.diff.gz` (`git diff origin/pu...spike/ondemand-lex | gzip`). Everything it adds is in
`internal/lexer/spike_*.go`. It does not change the lexer's existing code, and nothing in `internal/chart`:

- `spike_fixed.go`: **fixed fork-and-rejoin.** This is bea2's `Branch` with the review's two fixes.
  - `ForkShared` copies only the tail of the token history, not the whole slice. The tail is 8 significant tokens,
    extended over an `x` run and one token before it; in typed mode with a `[` open, it is the whole history.
  - `sameToBoundary` replaces `sameToEnd`. It stops at the first checkpoint-safe `;` or block `}` (`atCheckpoint`)
    where both readings have equal states and equal tokens since the candidate. It stops early, returning false, at
    the first common byte where the tokens differ.
- `spike_ondemand.go`: **on demand.** `OnDemand` builds a token lattice whose nodes are (byte, lexer state). Each
  node is lexed once in its own state.
  - At a word that `Candidate` reads by its declaration, the node is also lexed once in each other reading's state.
    The reading is part of the state: the `branch` field, which the word spends.
  - Nodes are taken in byte order. Nodes at one byte whose keys are equal are merged before either is lexed. That
    merge is the memo. Nothing behind the lowest byte still awaited is ever asked for again, so the memo keeps no
    entry behind the frontier.
  - There is no fork of a token history, no rejoin search and no verification lex.
  - A path more than `BranchBound` (128) significant tokens off the plain path is closed, as bea2's bound closes a
    branch.
  - It runs in two variants: readings asked only on the plain path, and readings asked on every path. The second is
    what a recognizer whose items expect nested readings would ask for.
- `spike_test.go`, `spike_quick_test.go`, `spike_span_test.go`, `spike_size_test.go`: the harness behind every
  figure below.

**What the spike did not build.** The recognizer is not wired to request tokens. `recognize.Recognize` takes a whole
`lex.Lattice`, and an interleaved recognizer is not a spike-sized change. `OnDemand` instead asks every reading at
every candidate, on every path in the nested variant. That is an upper bound on what a recognizer's items would ask:
a recognizer would ask fewer.

## What a lexer state holds, and the memo key

`lexer.State` is the lexer struct with `src`, `pos`, `toks` and `peekEnd` cleared (`checkpoint.go`). Measured with
`unsafe.Sizeof` on this machine (amd64, Go as in `go.mod`):

| Part | Size |
|---|---|
| Fixed part: expect state, about 40 one-token carries (bools and ints), pragma bits, features (`signatures`, `classFeature`, `typed`, `utf8Pragma`, ...), `branch`, `listSlot` | 368 B |
| Bracket stack (`brackets`) | 8 B per open bracket |
| Pending heredocs (`pending`): the queued bodies' terminators | 40 B + terminator per heredoc |
| `lexSubs`, `lexSubBodies`, `packages` | 32 B each |
| `pragmaScopes` | per block with a scoped pragma |
| `subs`, `constSubs`: every sub and constant the file has declared so far | name + map overhead per name; **grows with the file** |

The other things the brief asks about:

- **Quote delimiters.** There are none. Quotes, regexes, POD, heredoc bodies and format bodies are each one token,
  lexed within one step, so no step boundary falls inside one. No sublex or delimiter stack is carried.
- **Heredoc bodies.** Carried as the `pending` queue, at about 40 B each. The step that lexes the newline releases
  the bodies. So a node between a `<<EOT` and its body keys on the queued terminator, and that keys correctly.
  `TestSpikeQuick` holds a heredoc and a 128-line heredoc case equal across all arms.

**The key is not the State alone.** The brief's premise, "two readings in the same state at the same byte are the same
token", fails for this lexer. Its scanners read the token history behind the cursor:

- `significantBefore`, `afterUserWord`, `inHandleSlot` and `wordTakesTerm` read up to 4 significant tokens back.
- `endsTerm` recurses through a run of `x` words with no limit, then reads the token before the run.
- `containerTypeSigil`, in typed mode only, walks back to balance `[` with no limit.

So the memo key is **(byte, State, history window)**. The window is the last 4 significant tokens and the trivia
among and after them, extended back over an `x` run and one token before it. In typed mode with a `[` open, the whole
history is in the key, so nothing merges there. `keyWindow` builds it.

The window is load-bearing, and so is its `x`-run extension:

- With the extension removed (`SPIKE_NO_XRUN=1`), on-demand merges falsely on bea2's own fixture,
  `foo /1/ x x x x x*%y;`. It reports the operator reading rejoined after the fourth `x`, where the readings go on to
  differ at `%y` (`TestSpikeQuick` fails: 13/11 tokens against the merged mode's verified 30/22).
- With the extension, it gives the merged mode's tokens exactly.

Fork-and-rejoin can verify a candidate rejoin after the fact. On-demand cannot, because a merge is final. So every
lookbehind read must be in the key, and a lookbehind read added to the lexer later must be added to `keyWindow` too.

**Measured key sizes.** State plus window, at every comparison of two nodes at one byte:

| Input | mean | max |
|---|---|---|
| synthetic 1,000 and 3,000 points | 575 B | 608 B |
| T1 (1,508 files) | 704 B | 3,040 B |
| perl.git t/ (620 files) | 788 B | 4,545 B |
| chalk (244 files) | 1,428 B | 4,970 B |
| Builder/Calls.pm (100 KB) | 2,541 B | 4,177 B |
| edit5k.pl | 10,524 B | 20,660 B |
| std5k.pl | 17,432 B | 17,445 B |

The window is a few hundred bytes (32 B a token). The growth is `subs`: edit5k.pl and std5k.pl declare hundreds of
subs. A real memo would need to hash this key, and every hash of a state would cost O(subs declared so far). The
prototype never hashes: it compares only the nodes that land on one byte, with `State.Equal` (`reflect.DeepEqual`
over clones). A production memo would need the declaration sets interned (hash-consed, persistent), so the key holds
an ID, not the map.

## Correctness

**Method.** `TestSpikeArmsAgree` runs over every file of the three census corpora: T1 (1,508), perl.git t/ (620) and
chalk (244), with a leading BOM stripped.

- It compares each arm's points with the merged mode's (`Branch`, bea2 as merged) by reading, rejoined or not, and the
  tokens of both the reading and the default up to the rejoin. Unrejoined branches are compared on the tokens both
  arms lexed.
- At **every census point** in `internal/chart/testdata/branching/points/*.txt`, it renders each arm's segmentation
  for every reading, perl's reading among them. It renders with the census's own `render`: the first five significant
  tokens, up to the latest rejoin. Each render is compared with the census's column.
- The census records perl 5.42.0's declaration at each point and the reading toke.c gives it. That is the judge here,
  not the prototype's own expectation.

Run on the final prototype (`3f348309`); log `exit=1`, for the late-rejoin points listed below. Figures with `SPIKE_NO_XRUN=1` are from a run on the
prototype's first commit `6650f953`, before the `sameToBoundary` change, which touches only the fixed arm.

| | merged | fixed fork-and-rejoin | on-demand (plain path) | on-demand (every path) |
|---|---|---|---|---|
| Points, T1 / perl.git / chalk | 46 / 229 / 0 | 46 / 229 / 0 | 46 / 229 / 0 | 46 / 229 / 0 |
| Unrejoined points, perl.git | 16 | 16 | 16 | 16 |
| Files whose points differ from merged | — | **0** | 2 | 2 |
| Census points checked | 275 | 275 | 275 | 275 |
| Points where perl's reading is missing or renders otherwise than the census | 0 | **0** | **0** | **0** |
| Readings whose render differs only in where the latest rejoin falls | — | 0 | 5 | 5 |

- **Fixed fork-and-rejoin** gives the merged mode's points exactly (`reflect.DeepEqual`) on all 2,372 files. The
  shared-prefix fork and the bounded verification move no point and no rejoin.
- **On-demand** gives the same points, readings and tokens everywhere but three points. At these it rejoins **one
  shared token later**:
  - perl.git `op/lexsub.t` bytes 9913 and 20164 (`is x, 3, ...`, after `state sub x`);
  - `op/lvref.t` byte 10532 (`is %x, 0, ...`, whose operator reading lexes `% x`).

  In each, an `x` word sits in the window, and the `x`-run extension holds the key apart for one more token. The
  extra token is the same on both paths, so every reading's segmentation is the same tokens. Only the rejoin, and the
  census's "..." marker on five rendered readings, move.
- With the extension off, on-demand equals the merged mode on all 2,372 files and all 275 points. That would be
  unsound (see the fixture above). The merged mode is right at these three points only because `sameToEnd`
  verified them.
- **Constructs.** No construct failed on demand.
  - Heredoc bodies key on the pending queue and pass: the census's 34 `<<` points in perl.git, and the long-heredoc
    fixture.
  - State that cannot be keyed in bounded space: the typed-mode `[` walk (`containerTypeSigil`). The prototype puts
    the whole history in the key there, which in effect turns merging off inside an open `[` in typed mode. The
    census is untyped, so this is unmeasured.
  - The `subs` and `constSubs` maps can be keyed, but cost O(file) per key, as above.

### A forest node is one symbol over one byte span

perigrin, 2026-12-16, on be81's review: "Never share such nodes (Recommended)". Readings that end at different bytes
get different forest nodes, so Span and ID are exact. be81's example is `$x = Foo::foo / 25 ; # /;`, forked as an
operator.

- The operator reading's statement ends at byte 20: `/`, `25`, `;` at 19..20, then the comment `# /;`.
- The default reading's statement ends at byte 25: the regex `/ 25 ; # /`, then `;` at 24..25.

**Fork-and-rejoin, merged and fixed alike.** The chart side (`BranchLattice` in `internal/chart/branching.go`)
splices each reading in as a region of edges between two nodes of the plain lattice. It finds the region by trimming
the edges both lexes share, compared by bytes and terminal, from either end. The region's last edge is pointed at the
plain lattice's node: `to = len(lin.Edges)-suf`.

In the example, the shared suffix begins at the next statement. So the operator reading's `;` at 19..20 ends on the
plain node at offset 25, and any symbol ending there gets the plain lex's end offset. That is the sharing be81 found.
Neither the lexer fix (a shared prefix) nor the bounded verification touches this: the merge point is the chart's
choice, not the lexer's.

To get the property, the lattice builder must end each region edge on a node at that edge's own end offset. It must
then join the paths at the first node where the offsets agree again, which means duplicating the first shared edge
out of each distinct end node. That edge's token is the same, so its forest node is per path. The cost is in the
chart (be81's fix): one extra node and edge per reading whose end offset differs, with no lexing cost.

**On demand.** A lattice node is (byte, state), and its byte is the byte the lexer stopped at on that path. No node's
offset is taken from another path. `TestSpikeSpanExample` dumps the example's lattice:

- The operator path's `;` ends on node 17 at byte 20.
- The default path's `;` ends on node 20 at byte 25.
- The two paths stay distinct nodes at every byte after that, at 25, 26, 27, 28 and 29, because their windows differ.
  Here they never merge before end of input. With four more significant tokens after the comment they would.

So the property holds **by construction for the lattice**, at no added cost, on one condition. When the chart drops
trivia edges, a node must keep the end offset of the significant token before it, as `lex.Linear` does today (`Offset:
s.Raw[t.Index].End`). It must not take the byte after the trivia, which is where an on-demand step boundary falls.
Taking the step boundary would put the operator reading's statement end at 25 (node 19) and recreate the defect.

The other direction also follows. Two paths at the same byte in different states (nodes 19 and 20, both at 25) are
two lattice nodes. A forest keyed by (symbol, start byte, end byte), as the ruling reads, gives a symbol over the same
span on both one node. That is consistent with "one symbol over one byte span". It needs the forest to key by the
node's byte, not by its lattice index, and the lattice already carries the byte.

## Timing

**Method.** `TestSpikeTiming` runs each arm over each input 5 times and reports the median, with the fastest and
slowest run, and the bytes allocated per run (`runtime.MemStats.TotalAlloc`, an upper bound on peak allocation).

- Every arm includes its own plain lex: the merged and fixed drivers call `Tokenize` and step a `Cursor` beside it,
  as bea2's `modeOn` does.
- **Machine state:** 4 CPUs, shared with other workers. Each input started only once `pgrep -f "make test|go test
  \./\.\.\.|chart-ratchet|cmd/ratchet"` was empty and the 1-minute load was under 4. The load is logged before and
  after each input (`01a2-timing.log`, below). The machine was quiet but not idle.
- **Synthetic files** (the bea2 reviewer's construction): `foo /1/; $x = 1;\n` repeated 1,000 times (17,000 B) and
  3,000 times (51,000 B). Every `foo` is a point: its operator reading lexes `/ 1 /` as division.
- **The 100 KB file with no points:** chalk `lib/Chalk/Target/LLVM/Builder/Calls.pm` (102,585 B), the reviewer's.

Median of 5 (fastest–slowest), and MB allocated per run:

| Input | bytes | mode off (Tokenize) | merged | fixed fork-and-rejoin | on-demand (plain-path readings) | on-demand (readings on every path) |
|---|---|---|---|---|---|---|
| chalk (244 files) | 2,743,676 | 161.145ms (152.879ms–174.581ms); 69.0 MB | 6.079141s (5.805845s–6.842979s); 14051.4 MB | 894.872ms (866.447ms–946.667ms); 444.2 MB | 974.951ms (959.013ms–1.113213s); 576.2 MB | 952.065ms (938.4ms–957.327ms); 576.7 MB |
| T1 (1508 files) | 3,122,595 | 270.011ms (243.831ms–284.907ms); 96.8 MB | 1.980342s (1.943463s–2.318007s); 2772.5 MB | 1.366155s (1.271932s–1.530362s); 557.3 MB | 1.385872s (1.216044s–1.438304s); 739.8 MB | 1.215976s (1.209145s–1.274606s); 744.5 MB |
| perl.git t/ (620 files) | 3,923,439 | 302.577ms (268.051ms–309.154ms); 109.0 MB | 5.525748s (4.873958s–6.1571s); 12112.2 MB | 1.503671s (1.47112s–1.723637s); 796.9 MB | 1.508503s (1.496403s–1.682839s); 980.1 MB | 1.545739s (1.511921s–1.681137s); 1009.0 MB |
| edit5k.pl | 105,705 | 15.144ms (11.249ms–19.482ms); 6.5 MB | 679.413ms (643.026ms–768.65ms); 1113.4 MB | 164.73ms (156.552ms–186.6ms); 90.1 MB | 237.846ms (233.549ms–250.883ms); 162.6 MB | 244.429ms (235.339ms–251.83ms); 162.6 MB |
| std5k.pl | 104,886 | 18.697ms (14.898ms–20.196ms); 6.4 MB | 44.469ms (40.319ms–52.963ms); 18.5 MB | 39.169ms (33.266ms–40.013ms); 13.1 MB | 100.684ms (86.472ms–102.475ms); 67.9 MB | 92.74ms (90.936ms–101.204ms); 67.9 MB |
| Builder/Calls.pm (100 KB, 0 points) | 102,585 | 9.241ms (9.007ms–10.917ms); 5.0 MB | 1.032805s (1.009234s–1.055386s); 2209.8 MB | 111.492ms (106.991ms–126.016ms); 49.8 MB | 108.404ms (99.376ms–118.277ms); 58.5 MB | 110.016ms (95.389ms–113.961ms); 58.5 MB |
| synthetic 1,000 points | 17,000 | 3.484ms (2.364ms–4.971ms); 1.8 MB | 3.752289s (3.569569s–3.856567s); 3367.6 MB | 33.717ms (32.57ms–37.983ms); 22.4 MB | 29.847ms (28.569ms–31.213ms); 21.5 MB | 34.308ms (28.101ms–36.153ms); 21.5 MB |
| synthetic 3,000 points | 51,000 | 12.382ms (7.214ms–16.173ms); 6.4 MB | 31.745394s (31.327334s–33.568277s); 31255.5 MB | 100.566ms (92.829ms–102.525ms); 69.6 MB | 93.175ms (89.669ms–96.504ms); 66.3 MB | 90.997ms (83.927ms–95.988ms); 66.3 MB |

Load (1-, 5-, 15-minute) before and after each input: chalk 1.20 → 2.01, T1 2.01 → 2.86, perl.git 1.18 → 1.31, edit5k.pl 1.31 → 1.44, std5k.pl 1.44 → 1.44, Calls.pm 1.44 → 1.53, synthetic 1,000 1.53 → 1.62, synthetic 3,000 1.62 → 1.36 (1-minute figures; 15-minute between 2.2 and 3.6).

The on-demand memo, from one run per input. Requests are steps lexed, each (byte, state) once. Hits are paths that reached a (byte, state key) another path had reached, merged and not lexed again; the hit rate is hits ÷ (requests + hits). Peak live is the most nodes awaiting their step at once, which is all the memo holds. Closed is paths closed at 128 tokens off the plain path:

| Input | readings asked | requests | candidates | clones | hits | hit rate | compares | closed | peak live | key mean / max |
|---|---|---|---|---|---|---|---|---|---|---|
| chalk (244 files) | plain path | 535,604 | 12,926 | 47,711 | 25,852 | 0.0460 | 81,562 | 0 | 3 | 1428 B / 4970 B |
| chalk (244 files) | every path | 535,604 | 12,926 | 48,080 | 25,852 | 0.0460 | 81,562 | 0 | 3 | 1428 B / 4970 B |
| T1 (1508 files) | plain path | 885,450 | 24,971 | 95,435 | 49,982 | 0.0534 | 140,345 | 0 | 5 | 704 B / 3040 B |
| T1 (1508 files) | every path | 886,290 | 25,363 | 96,193 | 50,766 | 0.0542 | 142,509 | 0 | 9 | 704 B / 3040 B |
| perl.git t/ (620 files) | plain path | 1,006,766 | 29,816 | 98,969 | 59,624 | 0.0559 | 181,022 | 11 | 6 | 801 B / 4545 B |
| perl.git t/ (620 files) | every path | 1,011,266 | 30,566 | 102,467 | 61,125 | 0.0570 | 199,413 | 18 | 60 | 788 B / 4545 B |
| edit5k.pl | plain path | 39,250 | 422 | 5,401 | 844 | 0.0211 | 2,953 | 0 | 3 | 10524 B / 20660 B |
| edit5k.pl | every path | 39,250 | 422 | 5,401 | 844 | 0.0211 | 2,953 | 0 | 3 | 10524 B / 20660 B |
| std5k.pl | plain path | 42,176 | 1 | 4,906 | 2 | 0.0000 | 5 | 0 | 3 | 17432 B / 17445 B |
| std5k.pl | every path | 42,176 | 1 | 4,906 | 2 | 0.0000 | 5 | 0 | 3 | 17432 B / 17445 B |
| Builder/Calls.pm (100 KB, 0 points) | plain path | 33,888 | 1,170 | 2,317 | 2,340 | 0.0646 | 7,302 | 0 | 3 | 2541 B / 4177 B |
| Builder/Calls.pm (100 KB, 0 points) | every path | 33,888 | 1,170 | 2,317 | 2,340 | 0.0646 | 7,302 | 0 | 3 | 2541 B / 4177 B |
| synthetic 1,000 points | plain path | 27,000 | 1,000 | 1,000 | 2,000 | 0.0690 | 15,000 | 0 | 3 | 575 B / 608 B |
| synthetic 1,000 points | every path | 27,000 | 1,000 | 1,000 | 2,000 | 0.0690 | 15,000 | 0 | 3 | 575 B / 608 B |
| synthetic 3,000 points | plain path | 81,000 | 3,000 | 3,000 | 6,000 | 0.0690 | 45,000 | 0 | 3 | 575 B / 608 B |
| synthetic 3,000 points | every path | 81,000 | 3,000 | 3,000 | 6,000 | 0.0690 | 45,000 | 0 | 3 | 575 B / 608 B |

**Reading the figures.**

- **Both fixes remove the blow-ups.** On the 100 KB file with no points, merged takes 1.03 s, fixed 111 ms and
  on-demand 108 ms. On the synthetic files, merged takes 3.75 s and 31.7 s, fixed 34 ms and 101 ms, and on-demand
  30 ms and 93 ms. Both scale linearly in points, about 31 µs a point.
  - The bea2 reviewer measured merged at 6.0 s and 46.5 s under a concurrent `make test`. Here it is 3.75 s and
    31.7 s on a quiet machine.
- **Per corpus, the two arms are within about 15% of each other:**
  - chalk: fixed 0.89 s, on-demand 0.95–0.97 s;
  - T1: 1.37 s against 1.22–1.39 s;
  - perl.git: 1.50 s against 1.51–1.55 s.

  Both are about 4–6× mode off (0.16, 0.27 and 0.30 s). Merged is slower than either by 1.4× (T1) to about 300× (synthetic 3,000).
- **Where each arm loses.**
  - Fixed loses inside large blocks with points. There the rejoin verification walks to the next depth-0 statement
    boundary.
  - On-demand loses where the state is large. Its clones copy `subs`, and its clone gate is loose: std5k.pl 101 ms
    against fixed 39 ms, with one candidate and 4,906 clones of a 17 KB state; edit5k.pl 238 ms against 165 ms.
- **Readings asked on every path** cost nothing measurable on these corpora: the nested on-demand column is within
  noise of the plain-path one.
- **Allocation.** Both arms allocate 6–12× mode off. The merged mode allocates 30 GB per run on the 3,000-point file:
  the copied histories.

**The slowest files, per arm.** Fastest of 3 runs each, from `TestSpikePerFile` on the final prototype (quiet: load
1.31; ranked by fixed):

| File | bytes | points | merged | fixed | on-demand (every path) |
|---|---|---|---|---|---|
| T1 `code_too_large.t` | 495,148 | 0 | 99 ms | 122 ms | 125 ms |
| perl.git `re/pat.t` | 96,364 | 9 | 321 ms | 119 ms | 42 ms |
| perl.git `op/signatures.t` | 54,303 | 1 | 461 ms | 108 ms | 125 ms |
| chalk `Builder/Calls.pm` | 102,585 | 0 | 562 ms | 79 ms | 98 ms |

The first `sameToBoundary`, which compared the whole run at every common byte, took 2.78 s on `re/pat.t`. The table
above is the incremental version. The first timing run (`01a2-timing-run1.log`) used the first version: its perl.git
figure for fixed was 4.60 s.

**Against G7's 100 ms.** Lexing alone, with either arm, is about 80–125 ms on the largest files, against about 10 ms
mode off. So the branching lex on its own takes most or all of G7's budget on a 100 KB file, before recognition. The
bea2 review's question to perigrin, whether bebf carries a cost criterion or the branching lattice is built only
offline, stands under either arm.

## What bebf would build under each arm

bebf ("Build the chart's branching lattice from the lexer's mode, behind a chart option") keeps all of its acceptance
criteria under either arm:

- perl's segmentation is a path at every census point;
- the branching lattice accepts what the linear one does;
- with the option off, the lattice is `lex.Linear`;
- a file with no points gives a linear lattice;
- the ratchet holds.

be50 and be66 already read a `lex.Lattice`, so their work carries over either way.

**Fixed fork-and-rejoin.**

- bebf first lands the two fixes in `internal/lexer` (`ForkShared`, `sameToBoundary`). That is bea2's code, outside
  bebf's listed paths, so it needs a scope ruling or a lexer issue ahead of bebf.
- bebf then builds the lattice as `BranchLattice` does: plain lattice, plus each `Point`'s readings spliced in as
  regions, with `lex.Rejoin`'s bound.
- bebf also takes be81's node fix (a region ends on its own offset).
- Unrejoined branches stay closed at 128 tokens.

**On demand.**

- The lexer gains a step-from-key entry: `OnDemand`, or a `StepFrom(state, window) → (tokens, state)` that the chart
  drives. Its key is (byte, State, window), with `keyWindow` as a lexer-owned function next to the scanners whose
  reads it must cover.
- bebf builds the `lex.Lattice` directly from the memo's nodes and edges, keeping each significant token's own end
  offset.
- `lex.Rejoin`, `Point`, `Branch`, `Fork` and the rejoin verification are not used on this path. bea2's `Cursor.Branch`
  stays as the census's instrument (`TestBranchModeCensusCounts`, the census tool), or is retired later.
- A "point" becomes a lattice node with more than one distinct out-edge. Parallel edges with equal tokens (a reading
  that lexes as the default) merge at the next node, and must be deduplicated so that a file with no points gives
  exactly `lex.Linear` (`TestChartLatticeOptionOnNoPointsIsLinear`).
- Interleaving with the recognizer stays optional. The batch lattice already removes the fork and rejoin costs, and
  the recognizer's API does not change.

**Issues of chart-consumer-api-a that change.**

| Issue | Fixed fork-and-rejoin | On demand |
|---|---|---|
| `bebf` build the lattice | + land the two lexer fixes (a scope ruling: `internal/lexer`), + be81's own-offset regions | lattice from the memo; the lexer's `OnDemand`/`StepFrom` and `keyWindow` land in `internal/lexer` (same scope ruling); dedupe parallel equal edges |
| `bed5` the fix-up | decides `Point`s by declaration | decides the out-edges of a node by their reading. The edge carries the reading, so it is the same lookup applied per edge; points are found by out-degree, not by a list |
| `bef8` keep both and mark | unchanged | unchanged |
| `bf19` branching checks (`tdt-branch-*`) | counts `Point`s | counts nodes with diverging out-edges; same keys |
| `be81` linear-only readers | unchanged (its node fix is the arm's cost above) | its node fix is not needed in the lattice; the trivia-offset condition above is |
| G7 re-time (`01a27252`) | carries the arm's cost (table) | carries the arm's cost (table) |
| README rewrite (`01a24d84`, A's docs) | describes fork-and-rejoin | describes the memo and its key |
| `bea2` (merged) | its `Branch`/`follow` change in place | untouched; becomes the census instrument |

## Risks

- **The key must cover every lookbehind read, now and later.** A scanner that starts reading a fifth token back, or a
  new unbounded walk, silently makes on-demand merge falsely, and nothing verifies a merge. Fork-and-rejoin carries
  the same obligation for its rejoin window but backs it with verification. A guard for on-demand would be a test
  that holds, over the corpora, on-demand's lattice equal to a verified fork-and-rejoin run. That is
  `TestSpikeArmsAgree`'s shape.
- **Key cost grows with declared subs.** The measured key reaches 17–21 KB on edit5k.pl and std5k.pl. The prototype
  pays it in clones and `reflect.DeepEqual`, and it shows: on std5k.pl, which has one candidate, the clone gate
  (`mayBeCandidate`) still copied the state 4,906 times. A production memo needs the declaration sets interned. The
  gate should also check the word is not a keyword before cloning: 47,711 clones for 12,926 candidates on chalk.
- **Typed mode** keys the whole history inside an open `[`, so it never merges there. That is unmeasured: the census
  is untyped.
- **Nested readings on every path** grew the work little on these corpora: perl.git peak live nodes 6 → 60, closed
  paths 11 → 18. A file with many points inside one unrejoined branch is unbounded except by the 128-token close.
  A recognizer pruning dead items would bound it further, but the spike did not wire one.
- **Fixed fork-and-rejoin's verification is bounded only by the next depth-0 statement boundary.** Inside one large
  block (perl.git `re/pat.t` is mostly inside one), that boundary is far. The first version of `sameToBoundary`, which
  compared the whole run at every common byte, made `re/pat.t` 2.78 s against merged's 0.35 s. Made incremental, it
  is 0.12 s, still about 3× on-demand's 0.04 s on that file.
- **Unchecked: the recognizer side.** Timing here is lexing and lattice building only. Recognition over the branching
  lattice was timed by the census, at 0.99–1.10× linear in aggregate, and is the same for either arm.

## Recommendation

**The spike's recommendation, not a ruling.**

**On-demand lexing for bebf, with two conditions.** The case:

1. **Correctness is a tie, with one difference in kind.**
   - Both arms give perl 5.42.0's reading at all 275 census points.
   - Fixed fork-and-rejoin equals the merged mode exactly.
   - On-demand equals it but for three rejoins, each one shared token later.

   The difference in kind: fork-and-rejoin can verify a rejoin and on-demand cannot. On-demand's soundness rests on
   the key covering every lookbehind read, and the spike shows what failure looks like: a false merge on bea2's
   fixture the moment the `x`-run part is dropped.
2. **Time is a tie on the corpora.**
   - Within about 15% per corpus, both about 5× mode off, and both about 9–300× faster than the merged mode on the
     reviewer's inputs.
   - Each loses where its own structure costs: fixed in the boundary walk inside large blocks (`re/pat.t`: 119 ms
     against 42 ms), on-demand in copying large states (std5k.pl: 101 ms against 39 ms).
   - On-demand's loss is from a loose clone gate and an un-interned `subs` map. Both are measured avoidable work,
     though the spike did not build or measure the fix. Fixed's loss is the distance to a depth-0 statement boundary,
     a property of the input.
3. **On-demand removes code and a defect class from bebf.**
   - No `Point`, no `follow`, no rejoin search, no verification lex.
   - No splicing of regions into a plain lattice. That splicing is where be81's shared-node defect lives, and under
     on-demand the "one symbol over one byte span" property holds by construction.
   - The fix-up and the branching checks read out-edges by reading, not a list of points. That is the same lookup.

The conditions, each a step in bebf if perigrin takes this arm:

- **A guard for the key.** A test that holds the on-demand lattice equal, over the three corpora, to a verified
  fork-and-rejoin run (`TestSpikeArmsAgree`'s shape, with the three late rejoins recorded). It must fail on bea2's
  `x`-run fixture with the extension removed, as the spike's does. It is the only thing that would catch a scanner
  later reading further back than `keyWindow` covers.
- **The key's declaration sets interned, and the clone gate tightened,** before G7 is re-timed. Until both are
  measured, std5k.pl and edit5k.pl stay 1.4–2.6× slower than fixed.

Under either arm, lexing alone with branching costs about 80–125 ms on the largest corpus files. **The open question
to perigrin from bea2's review still has to be answered before bebf:** does the branching lattice carry a G7 cost
criterion, or is it only ever built offline?

If perigrin prefers verification to construction, fixed fork-and-rejoin is a sound choice at the same cost on the
corpora. It must take be81's own-offset fix in `BranchLattice`, and both lexer fixes land in `internal/lexer` ahead of
bebf.
