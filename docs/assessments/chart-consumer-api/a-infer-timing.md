# Timings of the editor on the chart

infer edit5k.pl: p50 123 ms, p99 200 ms

That is `infer.AnalyzeNode` alone. Measured 2026-12-26 at f74de2ed6 on `internal/psc/testdata/latency`'s edit5k.pl, 100 runs a figure, with `GOMAXPROCS=1` on a shared 4-CPU 2.3 GHz Xeon under other load. The figures are the middle of three rounds, since the rounds differ:

| ms | p50, three rounds | p99, three rounds |
|---|---|---|
| `BenchmarkLatencyAnalyze`: inference alone | 114, **123**, 139 | 181, **200**, 268 |
| `BenchmarkLatencyOpen`: open the file | 194, **220**, 310 | 288, **379**, 435 |
| `BenchmarkLatencyEdit`: one edit, the whole file analysed | 232, **233**, 276 | 309, **363**, 664 |

A request after fast typing, `BenchmarkLatencyTyping`: 8 edits 60 ms apart, then the wait for the answer, 40 runs a round, `GOMAXPROCS=3`:

| ms | p50, each round | p99, each round |
|---|---|---|
| the old parser (0e6d6774c) | 93, 93 | 110, 117 |
| the chart, old analyses run to their end (544ca947e) | 248, 252 | 332, 376 |
| the chart, old analyses stop after their parse (f74de2ed6) | 179, 190, 197, 201 | 236, 261, 277, 662 |

A parse already running is not stopped partway, so a request may still wait for one of a text since edited.

To repeat: `go test ./internal/psc -run '^$' -bench BenchmarkLatency -benchtime 100x`.
