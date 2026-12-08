# Round 4, codebase participant (K): "M1a: the chart reads its own declarations"

**Recommendation: accept.** Revision assessed: `64420d21` (design revision 4).

The new §4.2's code claims are true, and the spike's numbers reproduce. Nothing is blocking. Four new residuals go to refinement; one of them (K16, the rule for `{`) should be settled before it. Of my earlier rows, K5 is moot and eight stand.

`64420d21` changes only `docs/` relative to the spike's base `100d59c8`. I applied `spike.diff` to a scratch worktree at `100d59c8` and reran its three steps, then ran one count of my own at `64420d21`. Both worktrees are removed; tests and outputs are in `/tmp/claude-0/-home-user/f57559af-f6d7-50b1-b4d1-2c3218e70a25/scratchpad/m1a-assess/k-notes/`. Perl is 5.42.0.

## The code claims in §4.2

| Claim | Verdict | Evidence |
|---|---|---|
| `internal/lexer` expects a term after any undeclared word | **True** | `expect.go`, Word case: only `isNiladic` or `declaredNiladic` returns `XOperator`; the comment there says "Term is the safer default". Round 1 measured `foo / 25` as a pattern when `foo` is undeclared. |
| Imported constants mis-lex (`fcntl_accmode.t`, `O_RDONLY & O_ACCMODE`) | **True** | Today's lexer gives `&` as `FuncSigil` at all three sites in that file. |
| `recognize.Recognize` accepts a branching stream already | **True** | `TestRecognizeToyLatticeRejoin` is in the tree; `spike.diff` touches only `internal/lexer` and two test files, nothing in `recognize`. |
| `forest.build`, `Narrow`, resolve, `ChartRefusal` and the readings count read one linear stream | **True, and the list is short** | `TestForestLinearLatticesOnly` and README line 2637 ("Linear lattices only") exist. `narrow` writes `l.Edges[k]` as token `k`; `diedAt` and `resolve` take a `*lex.Stream`. See K15 for what else does. |
| An opt-in mode leaves RD's tokens and `State.Equal` as they are | **Holds by construction** | `State` is the whole lexer struct, so a mode flag is zero for RD and compared by `Equal`. |

## The spike's numbers, rerun

| Figure | Report | Rerun |
|---|---|---|
| Branch points, all corpora | 259 in 1,337,093 tokens, 0.19 per thousand | 259, 0.19 |
| By corpus (T1, perl.git, chalk) | 42, 217, 0 | 42, 217, 0 |
| By construct | `&` 122, `{` 51, `<<` 30 | 122, 51, 30 |
| Both branches accept, or survive to resync | 180 + 14 of 228 | 180 + 14 (34 die) |
| Cost, T1 aggregate | 1.03 | 0.98 |
| Cost, perl.git aggregate | 1.09 | 1.10 |
| Cost, perl.git forked files | 1.14 | 1.08 |
| Cost, `re/reg_eval_scope.t` | 5.1 | 5.9 |

The cost runs were three repeats on a shared machine. The evidence is sound for "rare and cheap". It does not show that perl's reading is in one of the two branches; see K16 and K18.

## Does perl follow one rule with no declaration in force?

Checked on perl 5.42.0 with `-MO=Deparse,-p` and `-MO=Concise`:

| Construct | Undeclared `foo` | `sub foo;` or `sub foo($);` | `sub foo();` |
|---|---|---|---|
| `foo & bar` | bitwise-and | call of `&bar` | bitwise-and |
| `foo / 2` | division | pattern | division |
| `foo < 3`, `foo <a>` | less-than (`<a>` is a syntax error) | readline | less-than |
| `foo % 3` | modulo | hash `%3` | modulo |
| `foo << 2`, `foo <<EOT` | shift (the body lines are parsed as code) | heredoc | shift |
| `foo { $_ } 1`, `foo { a => 1 }` | **a block**, the indirect-object form | anonymous hash; a block under `(&@)` | **syntax error** |

So the rule is "the operator reading" for five constructs, where undeclared and `()` agree. For `{` it is not: see K16.

## Against the umbrella and the rulings

No unstated contradiction found. The branches come from the lexer alone and the recognizer is unchanged, so this is not the interleaved lexing the umbrella's §4.3 sets aside. Revision 4 says it lifts the umbrella §4.2's limit. README lines 135 and 2189 describe branches as not built; §4.2 says the README changes first.

## Findings

### K15. RESIDUAL (new): more than five things read a linear stream (§4.2, §8)

- **Evidence:** uses of `*lex.Stream`, `s.Tokens[...]` or `lex.Linear` outside tests: `forest/resolve.go` 23, `forest/facts.go` 14, `forest/forest.go` 6, `lex/lex.go` 5, plus `cmd/ratchet/speed.go`, `tdt.go`, `leo.go` and `precedence.go`.
- **Grounds:** §4.2 names five. Two it omits carry weight:
  - `forest/facts.go:SubjectFacts` is the oracle's answer, the instrument §3's bar is measured with.
  - `lex.Stream` and `lex.Map` are linear themselves. A token's terminal set is looked up from two tokens back and one ahead, so the token before a fork and the two after a rejoin differ by branch. Trivia, heredoc bodies and `Stream.Features` are indexed by token number.
- **Remedy:** refinement lists every reader, `facts.go` and `lex.Map` first.

### K16. RESIDUAL (new, settle before refinement): `{` has three readings, and "undeclared" is not the operator branch there (§4.2)

- **Evidence, perl:** the table above. An undeclared word's `{` opens a block; `()` makes it a syntax error; a declared sub gets a hash unless its prototype starts with `&`.
- **Evidence, lexer** (spike build, mode 0 against mode 2):
  - `foo { $_ } 1;` gives a block today and a non-block in the spike's other branch. Perl's undeclared reading is today's.
  - `foo { a => 1 };` gives a non-block in both, so no branch is emitted. Perl reads a block there for an undeclared word and for `(&@)`. The same tokens come out with `sub foo(&@);` declared in the file.
- **Scale:** a count at `64420d21` of `word {` after an undeclared, non-keyword word in term position found 52 sites in T1, 130 in perl.git `t` and 0 in chalk; the lexer read a block at all 182. So this is as rare as the spike's 51, and the hash-guess case did not occur in these corpora.
- **Grounds:** §4.2 says the fix-up keeps "the reading perl gives an undeclared word, which corrects today's lexer at those points". For `{` today's lexer already has that reading, and the spike's second branch is one perl gives no declaration state. What decides `{` is the prototype's first character, not whether it is empty, and the readings to hold are block and hash.
- **Remedy:** state the rule per construct, as in the table. For `{`: emit block and hash; undeclared keeps the block; a declared sub keeps the block only under a leading `&`.

### K17. RESIDUAL (new): the spike did not fork the lexer, and `State.Equal` alone is not a rejoin test (§8)

- **Evidence:** the spike's forks come from diffing two whole-file lexes and resyncing on three equal tokens. `lex.Rejoin` exists and tests offset plus `State.Equal`, but `State.Clone` drops the tokens already emitted, and scanners read tokens behind the cursor (`significantBefore`, `afterUserWord`, `endsTerm`). `checkpoint.go` says a checkpoint is safe only after a `;` or a block's `}` for that reason.
- **Grounds:** two branches can reach the same byte with equal states and different last tokens, and lex differently from there. A heredoc branch does not rejoin until after the body, which is the 5× case; one perl.git site never resynced.
- **Remedy:** refinement sizes the lexer's forking as new work, with a rejoin test that includes the look-behind, and a bound on branch length.

### K18. RESIDUAL (new): the spike's toggle undercounts slightly and skips some name-dependent points (§4.2)

- **Evidence:** the spike compares kind, span and `OpensBlock`. `lex.Map` also reads `TermFollows` and `LexSub`. Comparing every token field gives 287 sites, not 259 (0.21 per thousand). The toggle also skips a word in a handle slot (`print FOO <<EOT`), which toke.c decides by what `FOO` is.
- **Grounds:** the "rare" claim holds at either count. The anti-goal "perl's reading missing … at a point whose segmentation a declaration decides" needs a definition of those points that the spike does not supply.
- **Remedy:** the first issue defines the branch points from toke.c, and re-measures.

## My earlier rows

| Row | Status under revision 4 |
|---|---|
| K3 | Withdrawn in round 3; §4.3 is unchanged. |
| K4 (`CORE.tpm` edits panic RD unless its reader changes) | **Stands.** Still worth settling before refinement. |
| K5 (the pause needs new API; `Checkpoint`/`Resume` cannot express it) | **Moot.** Nothing pauses. K17 takes its place. |
| K6 (where a `require` takes effect) | Settled in round 3. §5.5's rule and §3's re-base are kept; the estimate of about 108 sites stands. |
| K7 (the fact list and differential omit exports, protos, syntax) | **Stands.** |
| K8 (what RD's loader does that §5.4 omits) | **Stands, and matters more.** The fix-up must know "cannot be known" from "not declared": RD's `opaque`, `dynamic`, `loadsXS` and unresolved modules. A module the loader cannot find must keep both branches, not fall to the undeclared reading. |
| K9 (two engine parts the `.tpm` grammar steps round) | **Stands.** |
| K10 (two scope builders in the ratchet) | **Stands.** |
| K11 (chalk's import set depends on a resolved perl) | **Stands.** |
| K12 (where a library operator stops applying) | **Stands.** |
| K13 (9 ms is the read, not the load) | **Stands.** |

## Not checked

- Perl on the spike's 259 sites themselves; the construct table uses minimal cases.
- Whether the chart accepts the block reading where the lexer guesses a hash.
- Indirect objects, `foo (`, `-bar`, `foo ?`, as the spike lists.
- Memory, and Leo behaviour on branches.
- Everything listed as not checked in rounds 1 to 3.
