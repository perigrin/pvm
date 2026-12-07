# chain-review round 3: fresh reader (F), resumed

**What I read**
- The tree at worktree HEAD `e2cd8588`.
- The live chain, through `git zhi milestone show … --format json`, `git zhi issue list --milestone … --all --format json` and `git zhi issue show` for the issues the repair touched. The newest `updated` stamp is 2026-12-07T00:29:48Z, on B7, B1, B6, A17, O1, C4 and F5.
- `dryrun-*-r3.txt`.
- All round-1 and round-2 reports.
- `r1-repair.diff`, and `r2-repair.diff` last, after my own checks.

**Method.** For each repair I predicted what else it would have to change, then hunted for what it broke. I am biased toward finding my own bar met. Each release below rests on a command I re-ran, not on the repair table.

## Recommendation: modify

Both of my round-2 blocking findings are settled and released. The L20/P16 repair introduced one new blocking defect, an ordering defect (F17). It is a one-edge or one-step fix.

## My round-2 blocking findings

### F1 (O1 Isolation guard): settled, released

**Predicted.** The guard must:
- be green on today's README;
- stay green after O1's one-sentence edit, wherever the wrap falls;
- go red if the default is loosened;
- keep its quoting intact inside `sh -c`.

**Re-run** of the live criterion (`awk "/^\*\*Isolation/,/^\$/" … | tr "\n" " " | grep -q "unless perigrin rules another path in"`), in a scratch copy of the README:

| Case | Exit |
|---|---|
| Base README | 0 |
| A sentence naming `CORE.tpm` and `expect.go` added after the w3 sentence | 0 |
| "unless perigrin" changed to "unless anyone" | 1 |

**What the repair could have broken.** Nothing found. The other three O1 criteria are unchanged, and they read the same `awk` range.

### F2 (B1 census stop): settled, released

**Predicted.** The repair must change the criterion, the Context, and `TestBranchCensusRecord`'s spec of `census.txt` together. It must also leave the per-corpus positive-rate negative coherent.

**Re-run.**
- The Context states the stop on the aggregate over the three corpora and gives its basis: 287 sites in 1,337,093 tokens. That matches K18's figure.
- The spec adds one `aggregate-rate` line.
- I bracketed the criterion's awk on constructed `census.txt` files:

| `census.txt` holds | Exit | Meaning |
|---|---|---|
| `aggregate-rate 0.31` | 0 | inside the range |
| `aggregate-rate 0.42` | 0 | at the bound, inclusive |
| `aggregate-rate 0.45` | 1 | over the range |
| no aggregate line | 1 | missing |
| two aggregate lines | 1 | duplicated |

- The corrected 1.14 now reads as perl.git's forked files, and the aggregates read 1.03 and 1.09.
- No other body applies 0.42 per corpus. The only remaining "1.14" sits in the copied minute, which is accurate.

**What it broke.** Nothing found. The positive-rate negative still keys on the per-corpus `rate` lines, which the spec keeps.

## New blocking

### F17. BLOCKING — branching B6 (`01a24d84-bebf`), declarations A17 (`01a24d84-be15`): the L20/P16 repair puts edits to `cmd/g7` in an issue that can run before `cmd/g7` exists

**Evidence.**
- A17 creates the binary. Its paths say: "`internal/chart/cmd/g7/main.go` (new)".
- `ls internal/chart/cmd/` shows only `ratchet`.
- B6 now lists `internal/chart/cmd/g7/main.go` and `main_test.go`. It adds the step "`cmd/g7` prints `branching=on` or `branching=off` from the options it passes to the entry point". Its criterion is `go test ./internal/chart/cmd/g7 -run "^TestG7ReportsBranchingOption$"`.
- B6 depends only on B4 and B5, from the live `blocked_by`. Their ancestry is B3 → B2 → B1 → O1, plus B5 → B1 and O1. None of it reaches A17.
- A17 sits behind A1, A9 and A15, deep in the declarations track.
- The branching body says steps 1 to 4, B6 among them, "run in parallel with it from the start". So B6 is normally ready long before `cmd/g7` exists.

**Bracket.**
- **Pass case:** A17 happens to land before B6 is dispatched.
- **Fail case:** B6 runs first, which is the planned order.
  - The package does not exist, so the criterion cannot pass.
  - The step strands, or the builder writes a stub `cmd/g7`. A stub cannot be the real binary, which needs A9's embedded tables and A11/A15's loader scope, and A17 must later overwrite it.
  - Either way, A17's new sentence "Here it prints `branching=off`: the chart has no branching option yet" becomes false.

**Why blocking:** a step that strands work when followed literally, and a criterion that cannot pass at its own issue's commit in the planned order.

**Action.** Either is enough:
- Move the `cmd/g7` step and `TestG7ReportsBranchingOption` from B6 to B7. B7 already waits for C2, which waits for A17. B7 is also the issue that turns the option on.
- Or add the edge A17 → B6. B6's float is large, since B7 waits for C4 anyway, so the critical chain does not lengthen.

Whichever is chosen, A17 should say "until the lattice-option issue lands" rather than "no branching option yet".

## Other repairs, re-checked

- **L19 (`TestFixupLibraryInfixWord` removed).**
  - The name now appears in no issue or milestone body (`grep -c` gives 0).
  - B7's Context says `TestFixupPerConstructRule` covers the `:infix` row, and that no branch point arises if the census disposes it as not branched.
  - B1 still carries the row.
  - Coherent. See F18 for what the removal leaves.
- **P6 (`--timeout 900`).**
  - `git zhi milestone edit --help` confirms `--timeout` is per criterion for the `--state complete` gate.
  - The live bodies quote `--state complete --timeout 900` three times in issues (B7, C4, F5) and twice in the branching body.
  - 900 s exceeds the recorded 341 s for `make test` and 455 s for the ratchet.
  - Coherent.
- **L20/P16.** This repair fixes the "nothing reports `branching=on`" defect for the case where A17 lands before B6. It introduces F17 otherwise.
- **Dry runs (r3).** 194 rows in declarations and 124 in branching. Declarations still has 11 `unverifiable:` rows and branching 1. B6's new criterion appears at row 62 of branching.

## Residual rows: my own, and the promotion check

**Mine from round 2.** I re-grepped the live bodies, and all still stand:
- F3 (= P14): A15 is silent on the oracle-mode subject names.
- F4: the RFC 0001 "those levels have no class" passage, A6's trigger, and `TestCOREEachOperatorOneClass`.
- F5: how the RD-scope conversion maps `PrototypeKnown: false`.
- F6 (≈ P9): the tdt branch keys skip perl.git.
- F7: the `n < 3` count, still six occurrences.
- F8 (= P12): the 40 ms test runs in `make test`.
- F9: B7 does not say what the fix-up keeps at `{` with `()`, or without `indirect`.
- F10: B7's "not loaded" claim against A12's build-then-load split.
- F11: A11's "non-empty facts on both sides".
- F12: O1's "not asked here", and B4's `precedence.go`.
- F13: the `git grep` guards match comments.
- F14 (= P8, L15): the vacuous `psc` grep.
- F15 (≈ P7): `oracle-bar-lost` is not in `mayNotRise`.
- F16 (= L21, P18): completion before B7 is prose only.

**Others' residuals: none promoted.** I read L6–L18, L21, L22, P6–P15, P17 and P18. The three closest calls:

| Row | Why it stays residual |
|---|---|
| L10, P15 and my F5 together | G12 with A15 makes F1's `bar-lost 0` stop predictable. The stop is designed in and goes to perigrin. Sizing it early, in B1's census, is a plan improvement, not a defect. |
| P13 / L6 (no backstop that every "Command named by its issue" line was replaced) | Every line has an owner. The gap is a missing check, not a false claim. |
| L7 (no gate on `load`/`tpm` calling RD's parser) | G6's grep covers the packages the decision names. A listed RD-parser call in `load` would still be caught by A16's list for review. |

## New residual

- **F18. RESIDUAL — B7 after the L19 repair: nothing tests the position half for a library `:infix` word.**
  - `TestFixupPerConstructRule` is driven by declaration state. If the census marks the `:infix` row as branched, nothing tests "decides from its import onward and not before" (§5.4, §5.5) for that word.
  - A13's positional tests cover resolve but not the fix-up.
  - If the row is branched, add a row-conditional position case to `TestFixupPerConstructRule`.

## Not re-examined

- No tests, ratchet or `make` were run, per the brief.
- Issue bodies the r2 diff does not touch, beyond the greps above.
- The coverage enumeration.
- A2/A5's counts, beyond round 2.
- The construct table and the perl readings are still taken as written.
- I did not recount K18's 287 sites per corpus. The F2 repair makes that unnecessary.
