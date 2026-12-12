# chart-m1a-declarations: verdict reading on the linear stream

Base: 100d59c8 (`testdata/m1a/bar-rdscope.txt` and that commit's `testdata/ratchet/baseline.txt`). Head: 0557a712,
the commit `testdata/m1a/bar-linear.txt` was measured at, on the linear stream with branching off. Head's figures
come from three `ratchet oracle` runs and one `make chart-ratchet` run, in sequence, nothing interleaved, each with
`T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit` (nproc 4, Xeon @ 2.30GHz). The three oracle runs agree on every
oracle-grade line except `seconds` (46.9 on the third); the ratchet exits 0.

## Bar

| Line | Base | Head |
|---|---|---|
| `bar-lost` | not measured (one scope) | 0 |
| `refused-unlisted` | not measured | 0 |
| `oracle-wrong` | 0 | 0 |
| chart exact, in-tree / T1 / perl.git | 815 / 2153 / 5556 (RD scope) | 815 / 2153 / 5556 (own scope); `chart-rdscope` identical |
| rd exact, in-tree / T1 / perl.git | 809 / 2139 / 5397 | 809 / 2139 / 5397 |

The chart under its own scope grades every site exactly as it does under RD's scope, so no site was re-based and
`rebased-sites.txt` stays empty. The anchor (own-scope exact 8524 against the recorded 8524) holds with nothing
subtracted.

## Answer keys, base against head

| Key | Base | Head | Cause |
|---|---|---|---|
| `oracle-wrong` | 0 | 0 | unchanged |
| `oracle-exact-chart` | 8524 | 8524 | now the own-scope figure; equals the RD-scope figure |
| `oracle-exact-chart-rdscope` | absent | 8524 | new key: RD's scope, the bar's comparison (2b8729ad) |
| `oracle-bar-lost` | absent | 0 | new key, reported not gated (06d24b5f) |
| `loader-refused-unlisted` | absent | 0 | new key (06d24b5f) |
| `oracle-exact-rd` | 8345 | 8345 | unchanged |
| `chart-accepted-perl-refused` | 225 | 223 | two Mojolicious lifecycle tests perl refuses are now refused by the chart too, for scope (2b8729ad) |
| `readings-collapsed` | 100 | 92 | 23 perl.git files change reading counts under the loader's positional imports and library operators; no verdict changes (2b8729ad) |
| `readings-total` | 232577 | 226878 | same cause |
| `tdt-unseen` | 2967 | 2970 | three `CORE::kw =>` keys that CORE.tpm gives and the lexer did not map, listed in unseen-reviewed.txt (2435e8a8) |

Every other non-timing key equals its base value. Head's run equals the committed baseline on every one of these
keys, so no key was re-baselined in this change.

## Timing and allocation keys

Reported as measured, not read against interleaved runs. Base then head: `speed-ratio-aggregate-longlived` 3.4309 to
2.9177; `speed-ratio-aggregate-perfile` 3.3911 to 2.9307; `speed-ratio-std5k-longlived` 3.2028 to 2.2601;
`alloc-per-token-chart` 8.738 to 3.721; `gc-cpu-share-rd` 0.1130 to 0.0818; `lex-overhead` 1.202 to 1.111. The ratchet
never compares timing keys, so the baseline keeps its values. These runs were on a different machine load than the base's and
carry no reading.

## G7

`testdata/m1a/g7-timings.txt` holds two records for lib/Chalk/IR/Node/Negate.pm (chalk b425f55), branching off. Median
wall time from process start to the first parse result: 87.3 ms (2026-12-11), then 81.1 ms (2026-12-12, seven times
77.4 to 86.2). Against the 100 ms bound (rulings.md, G7's bound) both are inside it, with 12.7 and 18.9 ms to spare.
The later record's tpm-file stage is a warm re-read, a lower bound (0.65 ms), so its margin is read from the wall times,
not from the stage figures.

## Unexplained

Nothing. No answer key moved without a recorded cause, and `bar-lost`, `refused-unlisted` and `oracle-wrong` are 0.
