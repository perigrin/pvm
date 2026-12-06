# chain-review round 1: pushback (plan-quality lens), `chart-string-token-class`

**Verdict: findings, none blocking.** Blocking: 0. Residual: 5.

I read everything at `origin/pu` (`6b135fb7`; `a5085fb0` is its ancestor). I read the chain with `git zhi milestone show`, `issue list --all` and `issue show` for both issues. I read the ratchet's key code (`compare.go`, `tdt.go`, `verdicts.go`, `oracle.go`, `main.go` `measurePrecedence`, `internal/chart/precedence.go` `CountPrecedence`) and the token classes in `perly.go`. I ran `01a2481e`'s three cheap criteria in a scratch worktree, which I have since removed. I did not rerun any heavy command, and relied on the recorded premise run for `01a2200c-112e`.

## Check by check

1. **Sizing.** Two issues. `112e` is large but must stay atomic, because tables, goldens and tests land together and `tables-drift` is frozen. See P4 on its model label.
2. **QA.** Both issues have negative scenarios.
3. **Dependencies.** The graph is a DAG: `01a2481e` blocks `112e`, and `112e` is also blocked by `01a243c1-8390`, which is done in another milestone. Nothing is a bottleneck. The edge is related work: both are forest-moving or prune-adjacent.
4. **Critical chain.** It is two issues long, with no parallelism to gain.
5. **Testability.** Every criterion names an observable outcome: an exit code, or failure text.
6. **Executability.** The dry run extracted 13 spans for 13 checkbox lines (9 + 4), so no line yields zero spans and no line has two spans. Nothing is a placeholder.
7. **Run against the tree.**
   - `112e`: the recorded premise run has 01 and 02 red because their tests are absent, and 03 to 09 green. All seven green ones are regression guards. Criteria 06 and 07 were mutation-tested red.
   - `01a2481e`, run by me at `6b135fb7`:
     - `TestPruneKeepsLeoAdvancedItem`: red (exit 1, the test does not exist).
     - `TestPruneKeepsBranchSetAdvancedItem`: red (exit 1, the test does not exist).
     - Negative "answer keys do not move": green (exit 0). This is a regression guard. It is not vacuous: the `a5085fb0` side yields 27 keys, so a missing commit would make it red, not green.
     - `make test`: the same command as `112e`'s 09, recorded green.
8. **Cheapest path.** See P1 and P2.

## Findings

### P1: RESIDUAL. `01a2200c-112e`: no corpus-measured criterion requires the split to happen

**Evidence.**
- Criteria 03 to 09 are green on the unchanged tree, per the premise run.
- Criterion 07 permits every mover to stay where it is: `le` and `ge` both allow no change.
- So the only criteria that detect the work are 01 and 02. Both are tests the worker writes and names. The cheapest path to green is two passing tests with those names and no lexer or grammar change.
- `terminals-per-token` is `terminals/tokens` over the non-perl.git files (`verdicts.go` `measureVerdicts`). Every constant `"…"`, heredoc and readline token today carries both THING and FUNC (`perly.go` rows 1214/1216/1217 and 1504/1508/1509). The split drops one terminal from each such token, so the ratio must strictly fall.

**Action.** In criterion 07, change `terminals-per-token:le` to a strict fall (`lt`). The corpus then witnesses the split, and the cheapest path to green becomes the work itself. Its ratchet gate (`mayNotRiseWhenComplete`) is unaffected.

### P2: RESIDUAL. `01a2481e`: the toy criteria are green for any test with the right name

**Evidence.**
- Both positive criteria only grep `--- PASS: <name> (`.
- The issue's substance is "fails when each is lost" (title, and postmortem change 4). That lives only in step 2's mutation, which is recorded in the PR body, not in a criterion.
- An empty `func TestPruneKeepsLeoAdvancedItem(t *testing.T) {}` greens it.

**Action.**
- Leave it as is, and have the review gate repeat the mutation, as postmortem change 4 already requires "at the gate". Or add a criterion that runs the test against a mutated copy of the tree.
- At minimum, name in the Records that the review gate owns this check.

The wording point I considered (the PASS grep is unanchored, unlike `112e`'s) does not matter here. "Anchor the pattern (Recommended)" was about `grep -c` counts, and a subtest line cannot match `<name> (`.

### P3: RESIDUAL. `01a2200c-112e`: the Rework text says each mover is "under its ratchet direction". That is false for `oracle-exact-chart`, and `tdt-aligned` cannot move

**Evidence.**
- `compare.go` gates `tdt-aligned` (`mayNotFall`), and `terminals-per-token` and `tdt-unseen` (`mayNotRiseWhenComplete`).
- `oracle-exact-chart` is in no gate map: `oracle.go` `measureOracle` sets it, and `Compare` never checks it. So criterion 07's `ge` is a new constraint the issue imposes, not one it inherits.
- `tdt-aligned` is `aligned/total` over `lexer.Tokenize(f.Src)` tokens against the fixture pairs (`tdt.go` `tdtKeys`). The token table `tt` feeds only `tdt-mismatch` and `tdt-unseen`, never `aligned` or `total`. A token-class split cannot move it, because the issue changes `internal/chart/lex` and grammar, not `internal/lexer`.

**Action.** Reword the Rework bullet:
- `oracle-exact-chart` gets `ge` by this issue's choice (see the open question for why that is safe);
- `tdt-aligned` goes back on the frozen list, making 23 frozen keys and three movers. That restores a free regression guard.

### P4: RESIDUAL. `01a2200c-112e` is labelled `model:sonnet`

**Evidence.** `docs/ARCHITECTURE.md` reserves `sonnet` for "contained, fully specified work". Step 1 asks the worker to derive the THING/FUNC rule from toke.c for four token families, and the issue asks it to judge which ratchet moves are legitimate. That is judgment, and an error in it shows up as a `tdt-mismatch` stop or a lost reading.

**Action.** Relabel it `model:opus`, or say in the issue why `sonnet` suffices.

### P5: RESIDUAL. `01a2200c-112e`: a finer split can add `tdt-unseen` keys the gate will not allow

**Evidence.**
- `tdt-unseen` counts distinct `(terminal, keyText)` pairs that no fixture token exercises (`tdt.go`). `unseen-reviewed.txt` lowers `tdt-unseen-unlisted` but not `tdt-unseen`.
- Today the Quote `"`, HeredocOpen and Readline THING/FUNC keys are all seen: none of them is in `unseen-reviewed.txt`.
- If the lexer splits a form more finely than the fixtures cover (for example a glob `<*.c>` FUNC key, or `<<~'E'`), the new key is unseen. `tdt-unseen` then rises, and both criterion 07 and the ratchet gate stop the issue.

**Action.** Add a line to the "Change the lexer" step: replace each existing key one for one rather than adding keys. Where a new key would be unseen, stop and report it rather than listing it in `unseen-reviewed.txt`.

## The open question: is each added mover legitimate?

Grounded in the code that computes each key:

| Key | Computed in | Can a token-class split move it? | Direction | Verdict |
|---|---|---|---|---|
| `terminals-per-token` | `verdicts.go` `measureVerdicts`: Σ terminal-set sizes / tokens | **Yes, and it must fall.** Constant and interpolating string/heredoc/readline tokens each lose one terminal. | `le` matches `mayNotRiseWhenComplete` | Keep as a mover, and make the criterion strict (`lt`) (P1). |
| `tdt-unseen` | `tdt.go` `tdtKeys`: class keys no fixture token exercises | **Yes.** The split rewrites the `Prefix` part of the THING/FUNC Quote, HeredocOpen and Readline keys, so the key set changes. | `le` matches the gate | Keep. It can fall, and a rise is a real stop (P5). |
| `tdt-aligned` | `tdt.go`: aligned/total over raw `lexer.Tokenize` tokens and fixtures | **No.** It never reads the token table. | `ge` matches `mayNotFall` | It should stay **frozen** (P3). Listing it is harmless loosening, not a stop. |
| `oracle-exact-chart` | `oracle.go` `measureOracle`: the chart's EXACT sites against perl's facts | **Yes.** Removing the wrong-class alternative can turn WIDER sites EXACT. | `ge` is **not** a ratchet gate; the issue invents it | Keep it as a mover. `ge` is safe: removing alternatives cannot widen an answer, and an EXACT site becoming WRONG or NO-ANSWER would already show in the frozen `oracle-wrong` or refusal keys. Correct the stated rationale (P3). |

**No key is missing.** I checked each of the 22 frozen keys:
- **Fixture- or tables-only keys:**
  - `precedence-covered` (`mayNotFall`) comes from `precedenceCoverage(dir)`, the fixture only. The split cannot move it, so freezing it is right.
  - `ledger-*` and `tables-drift` do not depend on token classes.
- **Acceptance keys** (`chart-beats-rd`, `chart-accepted-perl-refused`, `rd-accepted-*`, `superset-*`, `superset-recognized`): the Context's language check says the split changes the CST, not the accepted language, so these must hold.
- **Defect detectors:**
  - `tdt-mismatch` stays 0 only if the lexer rule agrees with toke.c's fixture types. It is the strongest check that the rule is right.
  - `lex-unmapped`, `precedence-disagree`, `oracle-wrong` and `collapse-over-limit` are gated, and a rise in any of them would be a defect.
- **Original list:** `readings-collapsed`, `readings-total`, `items-per-token` and `set-reuse` are already excluded. "The digests" are goldens, not ratchet keys.

So no legitimate move hits a stop, apart from the narrow `tdt-unseen` case in P5.
