# Verdict reading for chart-prune-at-recognition

This is the reading that decides the milestone's exit, taken on perigrin's ruling of 2026-12-05, "Aggregate and forest stage (Recommended)". It runs decision section 6.6's protocol, interleaved B A B A B A in one quiet session, by `drive.sh`. This directory keeps every run's raw output and meta, copied unedited. The population is the ratchet's aggregate.

| | |
|---|---|
| **Before** | `2992548e0379c34658745a1da09df6989e6feeda`, pu at refinement |
| **After** | `f8c5c431c2a60b8c9c0c5ebc502409366d5f1ae9`, pu with every code issue of the milestone merged |

`T1_CORPUS=/opt/corpora/PerlOnJava/src/test/resources/unit make test` passed on the after commit before the runs, with 0 FAIL.

Each run waited for `load1` to drop below 1.0 and recorded the value it saw as the first line of its `.stderr`. The values were 0.81 to 0.98, on 4 cores, and every run exited 0. Each side's ratchet binary was built once, before the runs. The driver's quiet wait has a deadline and refuses to read a session that is not quiet; none gave up.

## The exit keys

The exit: on both keys, the median of the three after runs is below the minimum of the three before runs.

| Run | State | speed-ratio-aggregate-longlived | speed-stage-forest-aggregate-longlived |
|---|---|---|---|
| 1 | before | 3.2657 | 1.1576 |
| 2 | after | 2.7416 | 0.6847 |
| 3 | before | 3.2069 | 1.1591 |
| 4 | after | 2.8043 | 0.6872 |
| 5 | before | 3.2934 | 1.1088 |
| 6 | after | 2.7258 | 0.6621 |

| Key | Before-minimum | After-median |
|---|---|---|
| speed-ratio-aggregate-longlived | 3.2069 | 2.7416 |
| speed-stage-forest-aggregate-longlived | 1.1088 | 0.6847 |

Both after-medians are below their before-minimums.

## The F4 keys

These show the prune's own cost in `complete`, which a long-lived recognizer's cache mostly hides. They are reported, not gated.

| Key | Before (runs 1, 3, 5) | After (runs 2, 4, 6) |
|---|---|---|
| speed-ratio-aggregate-perfile (cache off) | 3.3283, 3.3502, 3.3422 | 2.8849, 2.9651, 2.8691 |
| speed-stage-recognize-aggregate-longlived | 0.9784, 0.9240, 0.9829 | 0.9644, 0.9433, 0.9621 |

## readings-total

Reported for perigrin to read; there is no stop on it. The before side, at `2992548e`, predates the key, so the value given for it is the baseline's at the commit that added the key, `b193f9dc`.

| | readings-total |
|---|---|
| Before (baseline at `b193f9dc`) | 633017 |
| After (all three after runs) | 633019 |

## The 27 answer keys

All 27 answer keys are identical across the six runs. `oracle-wrong` is 0 in every after run. `items-per-token` moved from 4.408 to 4.399 and `set-reuse` is 0.694 on both sides; neither is an answer key.

## Allocation and GC keys

These are reported, not gated.

| Key | Before | After |
|---|---|---|
| alloc-per-token-chart | 2.949 | 2.895 |
| alloc-per-token-rd | 2.077 | 2.077 |
| alloc-per-token-recognize | 0.946 | 0.919 |
| alloc-per-token-forest | 0.078 | 0.062 |
| gc-cpu-share-chart | 0.1330, 0.1364, 0.1325 | 0.1387, 0.1365, 0.1374 |
| gc-cpu-share-rd | 0.1171, 0.1235, 0.1276 | 0.1178, 0.1278, 0.1220 |

exit: met
