# crochet:chain-review: chart-string-token-class, round 2

You took part in round 1. Both reports are here; read both:
- `/tmp/claude-0/-home-user/f57559af-f6d7-50b1-b4d1-2c3218e70a25/scratchpad/stc-cr/r1-alignment.md` (A, blocking 2, residual 4);
- `/tmp/claude-0/-home-user/f57559af-f6d7-50b1-b4d1-2c3218e70a25/scratchpad/stc-cr/r1-pushback.md` (P, blocking 0, residual 5).

## What changed in the chain since round 1

Re-read both issues with `git zhi issue show <id> --format json` from `/home/user/pvm`. The orchestrator repaired the chain:
- **A1** (BLOCKING): `01a2200c-112e`'s criterion 02 now says no string, heredoc or readline token is both THING and FUNC. It names the ten spellings the test lexes, and each is checked against toke.c's rule from step 1. The test name is unchanged.
- **A2** (BLOCKING): `01a2481e`'s key criterion now runs the ratchet. Both the measured keys and the committed baseline must equal `a5085fb0`'s 27 answer keys.
- **A3 / P3**: `tdt-aligned` is back among the frozen keys. Criterion 06 now asserts 23 frozen keys, and criterion 07 has three movers. The Rework text is corrected: `oracle-exact-chart`'s `ge` is this issue's own choice, not an inherited gate.
- **P1**: criterion 07 requires `terminals-per-token` to strictly fall (`lt`).
- **A4**: `01a2481e`'s PASS greps are anchored.
- **A5 / P5**: step 3 tells the worker to replace class keys one for one, and to stop and report a key that would be unseen rather than list it in `unseen-reviewed.txt`.
- **P4**: `01a2200c-112e` is relabelled `model:opus`.
- **P2**: no criterion change. `01a2481e` now says the criteria pin only that the named tests pass, and that the review gate repeats step 2's mutation (postmortem change 4).
- **A6**: `01a2481e`'s premise run is done.

## Premise runs of the changed criteria (at `6b135fb7`)

- `112e` 06 is green.
- `112e` 07 is red: "terminals-per-token did not move as required (lt): 1.243 to 1.243". That is by design, since the split has not happened. On a baseline whose `terminals-per-token` was lowered to 1.100, it went green.
- `01a2481e`'s measured key criterion is green (ratchet run, about 8 min).
- `git zhi verify chart-string-token-class --dry-run` still extracts 13 commands.

## This round

The rules and classification from round 1's brief (`brief-r1.md` in the same directory) still hold.
1. Read every row in both round-1 reports, not only your own. For each, say whether the repair settles it.
2. You may **promote** any row, yours or the other lens's, to BLOCKING, with grounds.
3. Only the raiser of a row may **demote** or withdraw it.
4. Raise anything new that the repairs introduced.

Write the report to the path your dispatch names. Your final reply is only the path and one line: "blocking: N; residual: M".
