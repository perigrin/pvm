# crochet:assess: round 3 brief

The round-1 brief still applies: `brief-r1.md` in this directory, including its blocking test and tools rules.

## Subject

Read the subject at branch `docs/prune-assess-r1-repair`, commit **`9facd5cf`**, in a detached scratch worktree or with `git show`. Fetch the branch first.

## What round 2 held

Round 2 had four participants: codebase, architecture, direction and fresh2.

- **Recommendations:**
  - codebase, architecture and fresh2 recommended **accept**;
  - direction recommended **modify**.
- **Released:** D1, A1 and K1.
- **Promoted to blocking by direction:**
  - **K2.** §3.1's "the only same-set items are predicted ones" is false of the slipper's closure, and the probe sentence beside it was ambiguous.
  - **K7.** §1's "the walk exists only because …" ignored its second job, dropping dead-context alternatives.
- **New findings,** all residual: K8, A10 and F1–F4.

## The edit

`git diff 2cdfc234 9facd5cf` changes exactly two sentences, and nothing else.

- **§1** now says the walk does two jobs. The decision moves the first into recognition and gives up the second, as §5 records.
- **§3.1** scopes "final at completion" to `Chart.Sets`.
  - In a node's own builder, only predicted items have `origin == pos`. The probe that panicked in the same-set prune branch never fired.
  - Other builders, such as the slipper's closure, complete kernel items with `origin == pos`, and none was refused in the corpus run.

All the reports are in this directory: `r1-*.md` and `r2-*.md`.

## This round

1. **If you are direction:** check whether the edit answers K2 and K7, and release each if it does. Only the participant who promoted a finding can release it. Everyone else: say whether you agree that the edit answers them.
2. **Read every residual row** across all reports, and promote any you judge blocking, giving grounds and evidence.
3. **Raise anything new,** classified the same way.
4. **Give your recommendation** and the revision you assessed.

Write the report to the path your dispatch names. If writing the file is refused, put the full report in your reply. Your final reply is only the path and one line: "recommendation: X; blocking held: N; promoted: …; new: …".
