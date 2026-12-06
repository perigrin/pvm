# crochet:chain-review: chart-string-token-class, round 3

Round 2's reports are in the same directory:
- `r2-alignment.md`: pass; it holds P2 as residual;
- `r2-pushback.md`: P2 withdrawn; P6 BLOCKING, new; P7 RESIDUAL, new.

## Repairs since round 2

- **P6.** `01a2481e`'s key criterion now runs exactly the command of `01a2200c-112e`'s criterion 04: the measured non-timing keys must equal the committed baseline's. It no longer compares with `a5085fb0`, so it stays true after `112e` re-baselines. The issue's note now says that leaving `baseline.txt` untouched is a review check of its diff, and gives the command. `112e`'s own `a5085fb0` comparisons stay as they are: `112e` is the chain's last issue, so no later issue moves the baseline under them. That command was green at `6b135fb7` in the premise run (455 s). The dry run still extracts 13 commands, 9 and 4.
- **P7.** It will be recorded in the milestone Records with the gate's result: issue close and milestone close pass `--timeout 1800`. That is the value used throughout `chart-prune-at-recognition`, whose close also ran the ratchet and `make test`.

## This round

The same rules apply: read every open row; you may promote any row with grounds; only the raiser demotes or withdraws; raise anything new that the repairs introduced. Re-read `01a2481e` with `git zhi issue show 01a2481e --format json`.

Write the report to the path your dispatch names. Your final reply is only the path and one line: "blocking: N; residual: M".
