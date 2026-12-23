# Why deciding by default doubled the chart's parse time

Issue 01a29f7d. Measured 2026-12-22 on a 4-CPU 2.10 GHz Xeon, go1.24.4. No product code is changed. Every fix below is a proposal; perigrin has ruled on none of them.

## The answer

perigrin/pvm#843 did not make parsing repeat. It changed the lexer the parse runs. `forest.Parse` used to lex with `lex.Lex`; it now lexes with `lex.LexChoices`, which calls `lexer.(*Cursor).OnDemand`. That builds a lattice of the file with one node per token, and at each word a declaration could read otherwise it lexes on in up to three more states until they merge.

- **It runs almost everywhere and matters almost nowhere.** 1,455 of the aggregate's 2,211 files, holding 97% of its tokens, have such a word and are lexed this way. Only 37 files have a word whose readings really lex differently.
- **The biggest single cost is comparing lexer states.** `sameKey` boxes two copies of the lexer struct and runs `reflect.DeepEqual` on them, 914,179 times a pass. That is 44% of the added CPU time.
- **Re-parsing is not the cause.** 9 of the 2,211 files build a second path, 14 extra builds in all, about 1% of the added time. That agrees with the 11 of 2,372 files measured when re-parsing was ruled fine.

Three changes inside `OnDemand` and one in `lex.Choices.Path`, none of which alters a result, close about 70% of the time gap and 78% of the allocation gap: chart over RD from about 6.2 to 4.2, against 3.3 before #843.

## Reproducing the regression

Three commits: the parent (c5edfda0), #843's merge (df506f93) and pu (73814c42). Every run uses one fixed list of the aggregate's 2,211 files (1,100,443 tokens, 4,851,485 bytes), chosen by the ratchet's own rule, and the ratchet's own `pipelineSide`, `allocsPer` and `rdRunner`.

| | Parent | #843 | pu | pu with `Options{Linear: true}` |
|---|---|---|---|---|
| Allocations per token | 5.578 | 14.330 | 14.328 to 14.331 | 5.578 |
| Bytes allocated per token | 1,246 | 3,203 | 3,202 | 1,245 |
| Chart over RD, median (range) | 3.27 (3.10–3.83) | 6.18 (4.98–7.08) | 6.48 (5.60–6.95) | 3.31 (2.77–3.66) |
| Milliseconds a pass, median (range) | 2,150 (1,940–2,710) | 3,800 (3,540–4,660) | 3,900 (3,700–4,490) | 2,240 (1,960–2,610) |

The first three timing columns are 15 passes each: five rounds of parent, #843, pu, three passes a round, each beside an RD pass. The 1-minute load was 1.29 to 4.15. The last column comes from the ten interleaved rounds under "Proof by experiment" (load 1.43 to 3.13).

Turning deciding off on pu gives the parent's allocations and time. So all of the regression is in what `Linear` skips, and nothing else in #843 or since contributes measurably. It also gives the experiments a control in the same binary.

RD allocates 2.121 per token here and 2.077 in the ratchet's logs. The harness differs there and the cause was not chased; the chart's own figures match the logs.

## Where the time goes

CPU profiles, seconds a pass in the parsing goroutine (parent: 10 passes, load about 2.6; pu: 8 passes, load 2.6 to 3.1):

| Part | Parent | pu | Change |
|---|---|---|---|
| **Lexing**: `lex.Lex`; on pu `lex.LexChoices` and `Choices.Path` | 0.43 | 2.24 | **+1.81** |
| Narrow, recognize, build (`builtFrom`) | 1.37 | 1.30 | −0.07 |
| Resolver built at each point (`fixupResolver`) | 0 | 0.08 | +0.08 |
| Resolve and the readings count (`resolved`) | 0.46 | 0.42 | −0.04 |
| **Total** | **2.26** | **4.05** | **+1.79** |

The re-parses are inside `builtFrom`: 0.02 s. The two negative rows are noise between runs, since that code did not change.

`OnDemand` takes 1.97 of pu's 2.24 s of lexing:

| In `OnDemand` | s a pass |
|---|---|
| `sameKey`: may two paths at one byte merge? | 0.79 |
| Lexing the tokens, on the plain path and off it | 0.60 |
| Storing a node and an edge per token | 0.33 |
| Copying the lexer at each candidate word (`fork`) | 0.08 |
| Heap, pending map and the rest | about 0.17 |

The other 0.27 s is `Choices.Path` (0.23) and the plain lex tried first, `PlainUnlessCandidate` (0.04).

The garbage collector's workers also go from 1.07 to 2.68 CPU-seconds a pass. They run on other cores, so most of that is not in the pass's wall time, and it would show more on a busy machine. The figure includes the collection forced between passes.

### Why half the time was in no measured stage

`speed-stage-lex-aggregate-longlived` times `lex.Lex` and narrowing. Since #843 `forest.Parse` does not call `lex.Lex`. So the stage still reads about 0.67 while the pipeline's real lexing is roughly 2 s of a 4 s pass. In the ratchet logs, the five stages sum to 2.80 of 3.06 in ebd4's last run and 2.75 of 5.83 in b932's.

The same is true of `lex-overhead`, the key held to 1.3 absolutely, and of `gc-cpu-share-chart`. Both measure the plain lex, so neither can see this cost.

The cost had been measured, though not in the pipeline. `docs/assessments/chart-consumer-api/on-demand-lex-spike.md` put its on-demand prototype at about 4 to 6 times `Tokenize` over the corpora.

## Where the allocations go

The gap is 8.75 allocations a token, 9.63 million a pass.

| Source | Evidence |
|---|---|
| One-element slices and boxed integers for each step: `Out`, `pending`, `kept`, the heap | removing them alone saves 5.12 a token |
| `sameKey` boxing two lexers to compare | removing it alone saves 1.68 a token |
| Lexer copies at candidate words, and tokens lexed off the plain path | most of what is left |
| `lex.linearPath` building a lattice and dropping it | 0.05 a token, but 134 MB a pass |
| Resolver built at each point | 0.05 a token |

The heap profile alone understates the first row. Its total for pu is 12.4 million against the runtime's 15.8 million, because Go packs the 8-byte slices several to a block and profiles only the block. The figures above are therefore from the runtime's count, by experiment.

By bytes, `OnDemand` allocates 1,788 of pu's 3,366 MB a pass: 766 in `sameKey`, 339 growing the node list, 251 growing the edge list.

Half the parent's own allocations (2.9 of 5.7 million) are `forest.qualify`, called for every import at every lookup. #843 did not cause that, and it is not in the gap.

## What the readings do

One pass of the aggregate on pu:

| | |
|---|---|
| Lattice nodes | 1,429,605, of which 356,973 (25%) are off the plain path |
| Extra readings started at candidate words | 95,065 |
| Branch points found | 253, in 37 files |
| Paths built for those 37 files | 51, so 14 re-parses, in 9 files |
| `sameKey` calls | 914,179, of which 95,035 say yes |

Most refusals to merge are for brackets, not the expected token: 416,187 pairs differ only in the bracket stack or in it and the open-square count. A reading that opens a different kind of bracket cannot merge until that bracket closes, so its whole contents are lexed twice or more.

## Proof by experiment

Each suspected cost was switched on pu in a throwaway worktree, one at a time and then together:

- **typed**: `sameKey` compares the same fields by type, with nothing boxed.
- **runs**: while the plain path is the only one alive, the tokens up to the next candidate word are one edge, not one each.
- **lean**: the one-element slices come from a pool and the heap holds plain integers.
- **path**: `Choices.Path` builds no lattice it drops, and copies the tokens once.
- **reuse**: one resolver for a path's points instead of one per point.
- **skip**: no readings are started where the next token is a closer, `;`, `,`, `->` or `=>`.

| Variant | Allocations per token | Allocation gap closed | Chart over RD, median (range) | Time gap closed, median (range) |
|---|---|---|---|---|
| default | 14.331 | 0% | 6.27 (4.91–7.34) | 0% |
| typed | 12.649 | 19% | 4.76 (4.39–5.67) | 51% (17–67) |
| runs | 10.474 | 44% | 5.53 (4.86–6.27) | 20% (−6–52) |
| lean | 9.211 | 58% | not timed alone | |
| path | 14.285 | 1% | 5.91 (5.19–7.15) | 7% (−36–41), within noise |
| reuse | 14.281 | 1% | 5.85 (5.16–6.84) | 6% (−25–37), within noise |
| **typed + runs + lean + path** | **7.476** | **78%** | **4.11 (3.55–4.50)** | **70% (35–95)** |
| the same + reuse | 7.425 | 79% | 4.12 (3.65–4.26) | 72% (48–92) |
| linear (the parent's behaviour) | 5.578 | 100% | 3.31 (2.77–3.66) | 100% |

Ten rounds, each running every variant and RD once, starting one variant later each round. The gap closed is worked out within each round. `runs` and `lean` overlap, so their allocation savings do not add up.

A second set of ten rounds, at load 1.40 to 2.41, gave the same answer with less spread: default 6.16 (5.81–6.96), linear 3.29 (3.04–3.76), the four together 4.22 (3.89–4.63), closing 70% (56–76). `skip` alone closed 6% (−5–16), and added to the four it closed 68% (57–80), so it gains nothing in time.

**The variants do not change results.** For each variant and combination in the table, and for `skip` alone, the forest and refusal were deeply equal to the default's on all 2,211 files. The typed comparison was also checked against the shipped one on all 914,179 `sameKey` calls. With typed, runs, lean and path forced on, the existing suites pass unchanged: `internal/lexer`, `internal/chart/lex`, `forest`, `load` and `internal/chart` itself.

## Candidate fixes

| Fix | Where | Gain | Risk |
|---|---|---|---|
| **A. Typed `sameKey`** | `internal/lexer/ondemand.go` | measured: 51% of the time gap | A new `lexer` field left out of the comparison would merge paths wrongly and silently. The throwaway missed eight fields on its first draft. It needs a test that walks the struct's fields and fails on one not listed. |
| **B. One edge per run of plain tokens** | same | measured: 20% of the time gap, 44% of allocations | Small. Nodes no longer sit at every token, so a new reader of the lattice must not assume that. |
| **C. Pooled slices, unboxed heap** | same | measured: 58% of allocations; time not measured alone | Small. |
| **D. `Path` drops the spare lattice** | `internal/chart/lex/branching.go` | measured: 237 bytes a token; time within noise | None seen. |
| **E. One resolver per path** | `internal/chart/forest/fixup.go` | measured: within noise here | Correct only where one scope serves the file, as in `Parse`; the loader's scope changes at each point. A file dense in points would gain more; not measured. |
| **F. Skip readings that cannot matter** | `internal/lexer/ondemand.go` | measured: no time gain beyond A to D | Held only by the corpus, not argued sound. Not worth it. |
| **G. Lex one reading, decided at the word** | lexer, `forest`, `load` | estimated: up to the whole gap, since `Linear` is that limit | A redesign. The decision needs the declarations before the word, which today come from a forest of the whole path. |
| **H. Loader hands its lattice to `Parse`** | `internal/chart/load`, `forest` | not measured, and the ratchet would not show it | A caller that loads and then parses lexes the top-level file on demand twice: `forest.Decide` and `parseDecided` each call `LexChoices`. The ratchet loads outside its timed span. |

## Recommendation

1. **Do A, B, C and D as one change**, with A's field test and the forest-equality check over the corpus. Expected: about 4.2 times RD and 7.5 allocations a token. A to C are in `internal/lexer`, outside `internal/chart`, so the issue must allow that path.
2. **Point the stage key at the lexing `Parse` runs**, so the next change of this kind shows up: `speed-stage-lex-aggregate-longlived` should time `LexChoices` and `Path`. Whether `lex-overhead`'s 1.3 limit should also cover on-demand lexing is perigrin's call, since that limit is his.
3. **Leave E, F and G.** Look at H separately, measured on load and parse together.

## Against issue 01a29ff4

01a29ff4 would settle every feature before a token is classed, so `lex.Map` never sees a "maybe". As filed it changes how tokens are classed, not how they are lexed.

| Fix | Effect of 01a29ff4 |
|---|---|
| A, B, C | None. They are in `internal/lexer`, below the features `Map` tracks, and are needed just as much afterwards. Either can land first. |
| D | Same function, so expect a textual conflict. Worth more if 01a29ff4 makes `Map` run more often, as re-mapping after a hint would. |
| E | Shrinks: 01a29ff4 removes much of `settle`, part of what each resolver rebuild costs. If it makes the scope vary by point inside `Parse`, E stops being correct. |
| F | None. |
| G | Helped: features known in compile order are part of what deciding at the word needs. If 01a29ff4 grew into lexing and deciding together, A, B and C would become moot. Its text does not ask for that. |
| H | Same code (`load/begin.go`'s compiler), so better done after it. |

These effects are read from the issue's text and the code, not measured.

## What remains unexplained

- **The last 30% of the time gap.** A profile of A to D together puts it in tokens still lexed off the plain path, lexer copies at candidate words, the remaining node storage and the point resolvers. No experiment removed those one by one.
- **RD's 2.121 against 2.077** allocations a token.
- **Only the aggregate was measured.** `std5k.pl` also doubled in the ratchet logs (2.10 to 4.44) and was not profiled here. The same code runs on it.

## Commands

The harness, the switches and the equality test are in `chart-decide-cost/experiments.patch`, which applies to 73814c42.

```sh
git worktree add --detach /tmp/cost 73814c42 && cd /tmp/cost
git apply /path/to/docs/assessments/chart-decide-cost/experiments.patch
export T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit PERL5_CORPUS=/opt/corpora/perl5
export DC_LIST=/tmp/agg.txt
go test -c -o /tmp/cost.test ./internal/chart/cmd/ratchet
cd internal/chart/cmd/ratchet

run() { env "$@" /tmp/cost.test -test.run '^TestCost$' -test.v; }
run DC_MODE=list                                       # writes the aggregate's files to DC_LIST
run DC_MODE=alloc DC_VARIANTS=default,linear,typed,runs,lean,path,reuse,runs+typed+lean+path
run DC_MODE=time DC_N=10 DC_VARIANTS=default,linear,typed,runs,reuse,path,runs+typed+lean+path
run DC_MODE=cpu DC_N=8 DC_VARIANTS=default DC_OUT=/tmp/pu.cpu
run DC_MODE=heap DC_VARIANTS=default DC_OUT=/tmp/pu.heap

go tool pprof -top -cum /tmp/cost.test /tmp/pu.cpu
go tool pprof -top -sample_index=alloc_objects -base /tmp/pu.heap.base /tmp/cost.test /tmp/pu.heap

# the results are the default's, and the counts of points, paths and sameKey calls
DC_VARIANTS=typed,runs,lean,path,reuse,skip,runs+typed+lean+path /tmp/cost.test -test.run '^TestSame$' -test.v
```

For the parent and #843, copy `zz_cost_test.go` into the same package at that commit, with a second test file holding `func setVariant(string) {}`. The pu profiles above came from that no-op form on unpatched code.
