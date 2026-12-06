# Round 2, codebase participant (K): "M1a: the chart reads its own declarations"

**Recommendation: modify.** Revision assessed: `39ba09a6` (design revision 2).

All four repairs settle their rows against the code. One residual is promoted: with imports now positional, the design does not say where an import from a `require` or a `BEGIN` block takes effect, and the compile-order reading puts §3's bar out of reach by about 108 sites (K6).

`39ba09a6` changes only `docs/` relative to `f1c03773`, so round 1's measurements stand. The one new run used a scratch worktree at `39ba09a6`, now removed; its test and log are in `/tmp/claude-0/-home-user/f57559af-f6d7-50b1-b4d1-2c3218e70a25/scratchpad/m1a-assess/k-notes/`.

## Round 1's blocking rows

| Row | Settled? | Check | Introduces |
|---|---|---|---|
| K1 | **Yes** | The new §4.2 text matches the perl 5.42.0 table and the lexer's `subs` and `constSubs` fields. | Nothing. |
| K2 | **Yes** | The lexer reads a term after any non-keyword word (`1 plus /2/`, `1 plus -1` measured in round 1), and `barewordOps` is described correctly. | Nothing. |
| A1 | **Yes** | `CORE.tpm` declares `,` (lines 1098–1099) and `++`/`--`, prefix and postfix (1141–1144). It declares no `?:` or `->`. | Nothing. |
| D1 | **Yes, for `use`** | The shortcut is where §5.5 says: `forest/resolve.go`'s `Scope` comment and README lines 113 and 1624. The umbrella's §7 non-goal exists (line 165). | K6 below, and K12. |

## Findings

### K6. BLOCKING (promoted from residual): where an import from `require` or `BEGIN` takes effect is unstated, and one reading breaks §3's bar

- **Where:** §1 ("as perl's compile order would give them"), §4.2 (pause at each `use`), §5.5 ("records the position of its `use`"), against §3 and §5.4 (`require`d files).
- **Evidence, round 1:** RD's scope is worth 5,557 of the 8,524 sites, 4,663 of them in perl.git, where 518 test files bring `test.pl` in by `require`, not `use`.
- **Evidence, new** (scratch `TestAssessKRuntimeRequire`, 21 s): for graded files whose only `require` of `test.pl` is outside a `BEGIN` block, I removed `test.pl`'s subs from RD's imports, which is what perl's compile order knows there.

  | Subject | exact | wider | wrong | no-answer |
  |---|---|---|---|---|
  | chart, RD's scope | 8,524 | 49 | 0 | 31 |
  | chart, run-time `require` gives nothing | 8,416 | 49 | 0 | 139 |

  109 files were affected and 1,403 imports dropped. The file selection is a regex, so 108 is an estimate.
- **Grounds:** revision 2 defines an import's position only for `use`. An import from `require FILE`, or from `BEGIN { require M; M->import }`, has no `use`.
  - Read as perl's compile order (§1), a run-time `require` imports nothing and the chart scores about 108 below the figure §3 says it must reach. §3's stop rule covers only a refused module, so M1a could neither close nor stop.
  - Read as "from the statement's position", the bar holds, but the lexer is given names perl's lexer does not have there, which §1 excludes.

  This is the same kind of conflict as D1: two parts of the subject cannot both hold. The direction survives either reading.
- **Remedy:** one sentence in §5.5 giving the position of every import source (`use`, `no`, a `BEGIN` block's end, a `require`d file). If the compile-order reading is chosen, §3 must say the RD-scope figure is re-based for sites RD's file-wide answer earned, each listed. The choice may be perigrin's.

### K12. RESIDUAL (new): the positional ruling covers where an import starts, not where a library operator stops

- **Where:** §5.5.
- **Evidence:** README line 1796 cites the same "File-wide for now" for a third case: `{ use My::Ops; } 1 plus 2;` and `{ no My::Ops; 1 plus 2; }` are accepted, where perl's `%^H` is lexical. `parse.LibraryOperator` carries `From` and no end.
- **Grounds:** §5.5 lifts "the 2026-11-10 shortcut" and cites one README section. Whether the lexical end of a library operator is lifted too is not said.
- **Remedy:** say it is in or out; if out, the README line stays and is named.

### Residuals carried from round 1, unchanged

K3, K4, K5, K7, K8, K9, K10, K11 stand as written in `r1-codebase.md`. Revision 2 does not touch them. Two notes:

- **K4** (each `CORE.tpm` edit panics RD unless RD's reader changes) overlaps A2. I leave it residual: §5.3's sentence is a requirement on the edits, not a claim, and the remedy is scope, not direction. It should be settled before refinement, since it adds work in `internal/parse` and the shared typed lexer that §5.4 reads as untouched.
- **K3** (`recognize.New` costs 1.79 s cold) overlaps D5 and A8. Residual: the anti-goal is too narrow, not false.

## Not checked

- How many sites change when a call before its `use` stops reading as imported; `parse.Imports` carries no position, so it cannot be simulated without the loader.
- The `BEGIN`-block `require` case under positional imports; only the run-time case was run.
- Everything listed as not checked in round 1.
