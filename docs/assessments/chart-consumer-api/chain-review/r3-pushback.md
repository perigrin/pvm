# chain-review r3: pushback (plan quality): chart-consumer-api-a

Participant: pushback, round 3. I re-read ea8d, ecde and eca6 with `git zhi issue show`. `git zhi verify chart-consumer-api-a --dry-run` exits 0, and every command it extracts passes `sh -n` (0 failures). The 6 "unverifiable" lines are still the milestone's prose lines, each owned by an issue as in round 2.

## Recommendation: **pass** (round 2's pass stands)

No blocking finding is held, and the edits add none.

## What changed, checked

- **The ea8d loop (AL9) is gone.** ea8d's criteria now check only its own record: sections, stop lines, a stop evaluated once, commit hashes, `-Ilib`, and docs-only. None of them reads a ruling that an issue ea8d blocks would record, so the cycle is gone.
- **ecde's per-stop loop replaces round 2's weak check (R2-1 released).** I ran my own fixtures, separately from the fixer's:

  | Fixture | Exit |
  |---|---|
  | Every stop `none`, parenpos ruling recorded | 0 |
  | parenpos ruling missing | 1 |
  | K-R2 at `perigrin`, only R2's heading recorded | 1 |
  | K-R2 and R-P21 at `perigrin`, each with its own heading and quote | 0 |
  | `a-loader-gaps.md` missing | 1 |

  `grep -qhx "stop $k: perigrin"` is an exact-line match, so `R2` cannot match `K-R2`. The loop covers both records, including R-P21.
- **The parenpos ruling.** eca6's Context names the heading exactly, as one bullet line (`A: parenpos_test.go without lower` … `perigrin: "…"`). ecde requires that line unconditionally, which is right: the disposition always goes to perigrin, because both options touch RD's tests.

## Residual

- **R3-1:** eca6 has no criterion for its own parenpos ruling. Only ecde checks it, at the end of the chain. eca6 does force a disposition (`! git grep -n "internal/lower" -- "*.go"` cannot pass while `parenpos_test.go` imports `lower`), but nothing checks at eca6's close that the disposition was ruled rather than chosen.
  - **Suggested:** add to eca6 `sh -c 'grep -qE "A: parenpos_test.go without lower.*perigrin: \"" docs/assessments/chart-precedence-v2/rulings.md'`. It does not block, because ecde and the completion verify catch the gap before the milestone closes.
- Earlier residuals stand as recorded and are not promoted: PB4, PB5, PB9 to PB15, R2-2.

## Not checked

I did not run `make test`, the ratchet, `g7.sh`, the chalk scripts, or any `go test` criterion. I re-read only ea8d, ecde and eca6.
