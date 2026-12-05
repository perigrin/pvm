# crochet:assess: round 4 brief

The round-1 brief still applies: `brief-r1.md` in this directory, including its blocking test and its tools rules.

## Subject

The subject is branch `docs/prune-assess-r1-repair`, commit **`17fd874e`**. Fetch the branch before you read it.

## How round 3 ended

Five participants reported. Codebase, architecture, direction and fresh2 recommended accept; direction released K2 and K7. fresh3 recommended modify, with one new blocking finding:
- **G1:** §1's new sentence said "the first job moves into recognition", but §3 gives up the rule-168 case. That is the same point codebase raised as residual **K9**.

New residuals: A11, G2 and G3. A10 was merged into F1.

## The edit

`git diff 9facd5cf 17fd874e` changes one clause in §1, and nothing else. The clause now says the first job moves into recognition only where a refused rule leaves a dead item. A rule refused in a state that can still shift stays as an extra alternative (§3), and a dead context's alternative stays as well (§5). Both are a cost under §2.

The reports are in this directory: `r1-*.md`, `r2-*.md` and `r3-*.md`.

## This round

1. **fresh3 only:** check whether the edit answers G1, and release it if it does. Only fresh3 can release G1. Codebase, say whether the edit answers K9. Everyone else, say whether you agree it answers G1.
2. **Read every residual row** across all the reports, and promote any you judge blocking. Give grounds and evidence.
3. **Raise anything new**, classified the same way.
4. **Give your recommendation** and the revision you assessed.

Write your report to the path your dispatch names. If the write is refused, put the full report in your reply. Your final reply is only the path and one line: "recommendation: X; blocking held: N; promoted: …; new: …".
