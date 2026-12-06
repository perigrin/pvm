# crochet:review r1, quality lens (prefix Q)

Subject: `git diff 67a74bec b938783f` in `/home/user/pvm/.claude/worktrees/s-review`.
Taxonomy: paad:agentic-review's, applied inline.

**No blocking findings.** Four residual findings, all low cost.

## What was checked

- **toke.c rule, against `/opt/corpora/perl5/toke.c` at 94e5086608.** I read `S_sublex_start`, `yyl_sglquote`, `yyl_dblquote`, `KEY_q`, `KEY_qq`, `KEY_qx`, `S_scan_heredoc` and `S_scan_inputsymbol`, then compared them with `lex.prefix`, `constantDoubleQuote`, `constantHeredoc`, `parse.IsReadlineTerm` and `refPrefix`.
  - `yyl_dblquote` matches. It breaks to `OP_STRINGIFY` on `$`, `@`, `\` or a non-invariant byte. `scan_str` drops `\` only before the delimiter and copies `\\` through, so the first `\` of any pair returns false before a `\"` can be misread.
  - `S_scan_heredoc` matches. The `'` path applies after `~` and leading spaces. The `\` path is tested on `s`, not `peek`, so `<< \E` is not constant, and the code agrees.
  - `S_scan_inputsymbol` matches. `<$>` is a glob, `<$fh >` and `<${fh}>` are globs, and `<<>>` is `OP_NULL`.
- **Extra edge cases, probed** in a throwaway worktree, since removed. I added a temporary test calling both `prefix` and `refPrefix` on:
  - `` <<~\E ``, `<<''`, `<<""`, `<< "E"`;
  - `"\\\""`, `"a\\"`, `"\""`;
  - `<a:b>`, `<$::fh>`, `<1>`, `<${fh}>`, `<$fh{x}>`.

  All agree with toke.c, and the test passed. perl 5.42 (`perl -MO=Concise`) confirms that `<1>`, `<$::fh>` and `<a:b>` are readline, and that `` <<~\E `` is a const.
- **Prefix consumers.** These are the only readers of the Prefix byte in chart code:
  - `grammar/tokens.go` (the letter test for IdentQuote, and Array);
  - the `perly.go` classes;
  - `cmd/ratchet/tdt.go`.

  `'` is not a letter, and no class other than the THING one keys on Prefix `'` or `"`. `Neighbour` carries no prefix, so neighbour keys do not move. The heredoc and readline FUNC classes now require Prefix 0, which those kinds always had before this change.
- **Tests can fail.**
  - `TestStringTokenHasOneClass` fatals when there is no token at offset 5 (`terminalsAt`).
  - `TestQuotePrefixFollowsToke` checks both sides.
  - `refPrefix` also feeds the corpus-wide intern agreement (`intern_test.go:329`).
  - The gate recorded mutation runs for both PRs.
- **Set-1626 observers after renumbering.** `newPairObserver` finds the set by its members (`HASHBRACK`, `PERLY_BRACE_OPEN`) and its rule, not by id 1626. The renumbering to 1624 therefore does not blind them.
- **Numbers.**
  - Baseline diff: exactly 5 non-timing keys moved, and all are on 112e's allowed list. `terminals-per-token`, `items-per-token`, `readings-*` fell, and `set-reuse` went from 0.694 to 0.695. `tdt-unseen` and `oracle-exact-chart` did not move.
  - Runner criteria 04, 06 and 07 (`stc-exec/112e-run/*.cmd`) test these literally, and all exit 0.
  - The tree of 5e86e3ce, where the runner ran, differs from b938783f only in the comment in `setdigest_test.go`.
  - Extras are 3 files / 4 in-tree and 0 on perl.git, matching the PR (`112e-diff-after.txt`, `112e-twins-after.txt`).
- **Milestone stops.** None was hit. `oracle-wrong` is frozen at 0 by criterion 06. The forest differentials pass with no skip (criterion 08), and refused-where changes only the reason of two files that stay refused.
- **Commit hygiene.**
  - Every non-merge commit (523e073a, 742d6e9f, af88d216, 5e86e3ce, d17e1f6d) has `Implements: <full id>` in a trailer block that `git interpret-trailers --parse` reads.
  - None has `Co-Authored-By` or a model id. "Opus" appears only as a family name in the PR-merge bodies.
  - The two merges (07df8bb1, b938783f) are perigrin's PR merges. They carry `Implements` in prose only, and GitHub's hard wrap breaks their tables. This is not the delivery's fault, so it is recorded as an observation, not a finding.

## Findings

### Q1: RESIDUAL. "Set 1626" names now refer to set 1624

- **Where:**
  - `internal/chart/cmd/ratchet/set1626_test.go`: `TestSet1626NeverReachedCorpus` and its log and error text ("tokens carrying set 1626", "set 1626 reached");
  - `precedence_perlgit_test.go`: `TestSet1626NeverReachedPerlGit`;
  - `internal/chart/README.md`: the "The set-1626 observers" bullet and lines 3445 to 3458.
- **Evidence:** `TestFeasibilityNarrowedMixedSets` and the README now say "set 1624 (1626 when the set-1626 observers were named)". The observers find the set by its members, so they still work. Their names and messages, however, give an id that no longer exists.
- **Grounds:** An id baked into a name decays silently on every table change. This change proves it. A reader of a failing "set 1626 reached" message would look at the wrong set.
- **Remedy:** In a follow-up, name the observers and their messages by members, for example "the {HASHBRACK, PERLY_BRACE_OPEN} set" or "the indirob set".

### Q2: RESIDUAL. `refPrefix`'s readline side restates `IsReadlineTerm`, shortcut included

- **Where:** `internal/chart/lex/intern_test.go`, `refReadline`.
- **Evidence:** `[\pL\p{Nd}_:]` is `unicode.IsLetter`/`IsDigit` plus `_` and `:`, which is exactly the loop in `parse.IsReadlineTerm`. That loop is the known non-ASCII-without-`use utf8` shortcut that `lex.prefix`'s `shortcut:` comment names.
- **Grounds:** On readline, the "independent" side encodes the same approximation, so it cannot catch that limit. Separately, `` <<~\E `` is in neither table, although both implementations handle it (probe above).
- **Remedy:** Leave it as it is. When the shortcut is upgraded, write the reference from `parse_ident`'s rule rather than from `IsReadlineTerm`. Add `` <<~\E `` to `quotePrefixes`.

### Q3: RESIDUAL. The `<Foo'Bar>` limit is not in the code's `shortcut:` comment, though the PR says it is

- **Where:**
  - `internal/chart/lex/lex.go`, the comment on `prefix`;
  - the #717 body: "It is filed for the `shortcut:` comment".
- **Evidence:**
  - `grep -rn "Foo'Bar" internal/chart` finds nothing about readline.
  - The `shortcut:` comment on `prefix` names only non-ASCII names.
  - The limit is recorded only in the milestone body (line 61).
- **Grounds:** The limit itself is already known and is not re-raised. What is new is that the delivery's account of where it is recorded is wrong. The code carries no marker, so `ponytail-debt` and grep-based ledgers will not list it.
- **Remedy:** Extend the `shortcut:` comment with `<Foo'Bar>`. perl reads it as readline while `apostrophe_as_package_separator` is on, which is the default. Upgrade when a file reads a handle that way.

### Q4: RESIDUAL. The no-precedence golden was regenerated from the code it pins

- **Where:** `internal/chart/recognize/testdata/set-digest-noprecedence.golden` and `setDigestNoPrecedencePath`.
- **Evidence:** The golden exists so that "nothing else pins" the referees' sets (F3-4), and no flag rewrites it. Because this change moves the token table under it, it was rewritten by hand to the new output. The new comment says so honestly, and `accepted 458` holds in all five modes.
- **Grounds:** For this change, the golden pinned nothing independently. The evidence that the no-precedence sets are still right comes from the forest and precedence differentials (criterion 08), not from the golden. That is acceptable, but a later reader should know the golden is a snapshot of af88d216's output, not e3432c0f's.
- **Remedy:** None needed now. The postmortem may want to note that any token-table change forces a hand rewrite of this "never regenerated" golden, and to say what evidence is required when that happens.

## Not re-raised (known)

`<Foo'Bar>` classed FUNC; `checkPinned`'s unused `pinnedLHS`; `pinLattice` repeating the lattice pattern.

What I skipped: I did not rerun `make test`, the ratchet or the differentials, and relied on the runner logs. I reviewed the 80k-line `tokens.txt` only through criterion 03 (regenerate, then `git diff --quiet`).
