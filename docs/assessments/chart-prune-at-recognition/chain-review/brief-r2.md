# crochet:chain-review: chart-prune-at-recognition, round 2 brief

The round-1 brief, `brief-r1.md` in this directory, still applies. That covers its rules, its blocking test and its report format.

## What changed since round 1

Round 1 raised two blocking findings. Both concerned how the sequencing ruling ("Prune first") was carried.

- **AL1 (alignment):** nothing in the chain enforced the order.
- **PB1 (pushback):** issue 8390 carried the ruling as a step, and that step had two criteria keyed on the issue id `01a2200c-112e`.

The repair made only these changes:

1. Added a dependency edge: `01a243c1-8390` now blocks `01a2200c-112e`. Check it with `git zhi issue show 01a2200c-112e --format json | jq .blocked_by`.
2. Appended the sequencing note to `01a2200c-112e`'s body now, at refinement. Its original body was kept byte for byte, checked with `cmp`.
3. Changed `01a243c1-8390`:
   - its sequencing step became a one-line pointer to the edge;
   - the SQE step and the two criteria keyed on the issue id were removed;
   - the `git zhi issue show 01a2200c-112e` command was removed from its context.

   `git zhi verify --dry-run` now extracts 102 commands, down from 104.
4. In the milestone body:
   - the D5 and F2 rows in Records now name the edge and the note;
   - a "chain-review round 1 repair" bullet was added at the end of Records.

The residuals were not answered in the chain: AL2 to AL7, and PB2 to PB11.

The round-1 reports are `r1-alignment.md` and `r1-pushback.md` in this directory.

## This round

1. **Check whether the repair answers your round-1 blocking finding.** If it does, release it. Only the participant who raised a finding can release it.
2. **Read every residual row in both reports**, not only your own. Promote any row you judge to be blocking, and give your grounds and evidence.
3. **Raise anything new**, classified the same way.
4. **Give your verdict:** pass, or findings.

Write your report to the path your dispatch names. If writing the file is refused, put the full report in your reply instead. Your final reply is only the path, followed by one line: "blocking held: N; promoted: …; new: …".
