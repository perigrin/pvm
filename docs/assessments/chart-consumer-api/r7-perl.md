# Round 7, participant P (perl semantics and direction)

**Revision read:** `docs/plans/2026-12-13-chart-consumer-api-design.md` at `52a18bb4`. I read `git diff 3b5ec2f2 52a18bb4 -- docs/plans/`, which changes only G5. I also read `internal/infer/testdata/lowered/matching.txt` and `internal/infer/golden_test.go`, and checked the oracle corpus lists.

**Recommendation: accept.** I raise no blocking finding and one residual.

## G5's new clause against my lens

The new clause reads: "A G1a miss never edits a golden that records perl's answer (`internal/infer/testdata/lowered`, whose goldens are written from what perl does): the fixture leaves `matching.txt` and is listed as a known miss with its reason."

This strengthens "perl as arbiter".

- A golden written from what perl does stays perl's answer. The comment at `golden_test.go:30` says "A new fixture's golden is written by hand, from what perl does".
- `infer`'s divergence is recorded as a listed, reasoned miss. The golden is not rewritten to `infer`'s pick.
- This matches "Keep, report the misses". It also keeps the ratchet's direction: `matching.txt` "only grows" (`golden_test.go:129`), and the clause makes a listed miss its one exception.

Goldens that record what `psc` reports keep G5's earlier rule. They change with their reason in the same commit.

I found no defect that would make a builder build the wrong thing.

## Residual

### P19: G1a's definition does not reach the `lowered` fixtures, so the clause names a case G1a cannot produce

G1a grades `infer`'s pick "at every oracle site where the forest holds more than one reading". The oracle's in-tree list, `internal/chart/testdata/oracle/in-tree.txt`, has 826 entries under `internal/chart/testdata` and one under `internal/psc/testdata`. It has none under `internal/infer/testdata/lowered`.

By G1a's own definition, therefore, no `lowered` fixture can produce "a G1a miss". Read strictly, the new clause has no cases. A divergence on a `lowered` fixture would then fit none of G5's reasons, and would count as a regression to fix in `infer`. That would be stricter than "Keep, report the misses" for those fixtures.

The intent is plain, and a builder would most likely read "a G1a miss" as "`infer`'s pick is not perl's", judged by the fixture's perl-written golden. So this does not change what gets built. A's refinement should still choose one of two ways to make it hold:

- (a) count a mismatch against a perl-written golden as a G1a miss, with the golden as the oracle; or
- (b) add the `lowered` fixtures to the oracle corpus.

This joins the ledger's G5-oracle row.

## What I did not re-examine

- Everything outside G5. G5 makes no new claim about perl's behaviour, so I ran no perl probe.
- How `TestLoweredGoldenRatchet` survives `lower`'s deletion, which is C's lens (C8).
- The oracle's in-tree facts are headed as recorded on perl 5.45.0 (blead), not 5.42.0. That does not bear on this clause, and I did not pursue it.
