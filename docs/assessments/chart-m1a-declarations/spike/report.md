# Spike: a branching token lattice for the chart

**Verdict: practical with caveats.** `recognize` already accepts a branching lattice; branch points are rare (0.19 per 1,000 tokens); recognition cost is within noise on aggregates. But 85% of tested sites parse both ways, so a branch defers the declaration question rather than deciding it, and `forest.build`, resolve, `Narrow` and `ChartRefusal` read a linear stream only.

## Finding beside the question
Today's lexer expects a term after any undeclared user word (`expect.go`, Word case, `return XTerm`): `foo / 25` with `foo` undeclared lexes as a pattern, where perl 5.42 reads division. Imported constants mis-lex the same way (T1 `fcntl_accmode.t`, `O_RDONLY & O_ACCMODE`). The flip that matters is "undeclared word has an empty prototype" (mode 2); mode 1 (non-empty prototype) changed nothing.

## 1. Branch points (mode 2 vs today; resync = 3 equal tokens)
| corpus | tokens | sites | per 1k | span median/p90/p99/max |
|---|---|---|---|---|
| T1 | 501,858 | 42 | 0.08 | 5/10/30/30 |
| perl.git t/ | 550,041 | 217 | 0.39 | 1/25/54/73 |
| chalk | 285,194 | 0 | 0 | – |
| all | 1,337,093 | 259 | 0.19 | 2/23/54/73 |

Forking files: T1 9/1508, perl.git 27/620, chalk 0/244. Max 90 sites in `op/coreamp.t`. Constructs: `&` sigil/bitand 122, `{` block/hash 51, `<<` heredoc/shift 30, `/` 14, `<` 9, `%` 2.

## 2. Does the wrong branch die fast (228 sites, empty scope)
Both accept the whole file: 180. Both survive past resync: 14. Operator branch dies before resync: 34 (18 within 3 tokens). Today's branch dies first: 0. So 194/228 (85%) need a declaration to decide: `&` 122/122, `{` 50/51, `<<` 18/30, `/` 1/15, `<` 1/8.

## 3. Cost (median of 7, interleaved; noise about ±10%)
| set | forks | linear | branched | ratio |
|---|---|---|---|---|
| chalk 6 largest | 0 | 54.4 ms | 60.8 ms | 1.12 (noise; 0.91 earlier) |
| T1 aggregate | 41 | 230.8 ms | 238.3 ms | 1.03 |
| perl.git aggregate | 206 | 299.4 ms | 326.1 ms | 1.09 |
| perl.git forked files | 206 | 42.6 ms | 48.8 ms | 1.14 |
| `op/coreamp.t` | 90 | 2.55 ms | 3.21 ms | 1.26 |
| `re/reg_eval_scope.t` (heredoc) | 25 | 0.20 ms | 1.03 ms | 5.1 |

`recognize.Recognize` needed no change (`TestRecognizeToyLatticeRejoin`). Blocking the rest (read, not measured): `forest.build` requires edge k from node k to k+1 (`leafAt`, `slipped`, `l.Edges[p]`; `TestForestLinearLatticesOnly`); resolve, `ChartRefusal`/`diedAt`, the readings count read one `lex.Stream`; `forest.Narrow` narrows edge k as token k.

## Not checked
Indirect objects, `foo (`, `-bar`, `foo ?`, print handles; true interleaved forking via `lexer.Checkpoint`/`Resume` (forks came from diffing two whole-file lexes); 30 `}`/heredoc regions not merged into their opening site; perl not run on any site; allocations and Leo; no change to Build, resolve, Narrow or RD. Biggest risk: the toggle's definition missing sites.

Files: `spike.diff` (against `100d59c8`), `spike_lattice_test.go`, `spikeprobe_test.go`, `step1.txt`–`step3b.txt`.
