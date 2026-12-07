# M1a assess, round 2: fresh reader 2 (prefix F)

**Recommendation: modify.** Revision assessed: `39ba09a6` (design revision 2).

One blocking row: K6, promoted here as F1. The repair for D1 gives an import a position only through its `use`, and most of the bar's sites get their facts from a `BEGIN` block instead. The other three repairs settle their rows. Four new residuals (F2 to F5).

I read the subject, the umbrella, the rulings and the code cold before any round-1 report. Commands ran in a scratch worktree at `39ba09a6`, now removed. Notes, the scratch test and the per-file oracle output are kept in `/tmp/claude-0/-home-user/f57559af-f6d7-50b1-b4d1-2c3218e70a25/scratchpad/m1a-assess/f2-notes/`. Perl is 5.42.0 (`/usr/local/bin/perl`).

## The three axes, cold

**1. Codebase.** The design's checkable claims hold at `39ba09a6`:

- The `.tpm` counts are exact: 55 files; `sub` 2,920, `multi sub` 381, `package` 55, `our` 27; no other statement head.
- The oracle figures reproduce: chart with RD's scope 815 + 2,153 + 5,556 = 8,524 exact, wrong 0 (`go run ./internal/chart/cmd/ratchet oracle`, 23 s).
- `lexer.State` carries `subs` (qualified name to "prototype is empty") and `constSubs`, filled by `noteConstSub` from the file's own declarations (`internal/lexer/proto.go`).
- `CORE.tpm` declares `,` (line 1098) and `++`/`--` (1141 to 1144), and has no `sub ?` or `sub ->`.
- `lexer.BarewordOperators` is `{"=>"}`.
- `forest.Scope` holds `parse.Import` and `parse.LibraryOperator`, with the file-wide `shortcut:` comments the design names.

Two things the design does not say about the lexer are in F2 and F4.

**2. Architecture.** Revision 2 agrees with every ruling I read, including the new one ("Lift file-wide: positional"). It agrees with the umbrella's §4.2, which already says a declaration applies "from the `use` that brings a module's `.tpm` in" and that the file being parsed sees "only what is declared before each point". The conflict left is inside the design: §4.2's pause, §5.5's position rule and §6's anti-goal do not cover facts that arrive without a `use` (F1).

**3. Direction.** It is the right first step. The chart cannot stand alone until it has its own scope: with an empty scope it scores 2,967 exact, wrong 0. The exit is checkable in principle. The largest unknown is the loader's reach into `BEGIN` blocks, and the design does not mention `BEGIN` at all (`grep -c BEGIN` on the design is 0).

## Round 1's blocking rows

| Row | Does the repair settle it? | Does it introduce anything? |
|---|---|---|
| **D1** | **For a `use`, yes.** The ruling covers it, and perl agrees: `my $x = foo / 25; use M; my $y = foo / 25 ; 1 / 2;` with `M` exporting `foo` deparses the first `/` as division and fails on the second as a pattern (5.42.0). **For facts that arrive without a `use`, no**: see F1. | F1 (the position rule names only `use`), F2 (one clause overclaims), F5 (which parts of the shortcut lift). |
| **A1** | **Yes.** `CORE.tpm` lines 1098 and 1141 to 1144 confirm `,` and `++`/`--`; `?:`, `->` and the two word levels are undeclared. The `?:` example matches RD's own anchor (`operators.go`: `{name: "?", tighter: "=", looser: ".."}`). | Nothing. |
| **K1** | **Yes.** My run on 5.42.0 gives the same four readings, and `(;$)` and `(_)` read a pattern too. `subs` and `constSubs` are as described. | F2 (the lexer's default for an undeclared word is not stated), F3 (an import with an unknown prototype has neither fact). |
| **K2** | **Yes.** A scratch `Tokenize` run gives `1 plus /2/` as `Number Word Quote` and `1 plus -1` as `Number Word Operator Number`. The bareword list is `=>` only. | Nothing. |

## Findings

### F1 (= K6, promoted). BLOCKING. §4.2, §5.5, §6: the position rule and the pause name only `use`, and most of the bar's facts come from `BEGIN`

- **Where.**
  - §4.2: "Pause at each `use`".
  - §5.5: "The chart's import records the position of its `use`".
  - §5.4: the loader reaches "`require`d files".
  - §6: "An import that reaches resolve but not the lexer, or the lexer but not resolve, at any position in the file".
- **Evidence.** I added an empty-scope subject and per-file output to `gradeOracle`, then classed each perl.git file by where its `require` of a file sits (regex, so approximate):

  | perl.git files | Files | Exact, RD's scope | Exact, empty scope | Files losing |
  |---|---|---|---|---|
  | Every `require` inside a `BEGIN` block | 431 | 4,613 | 453 | 210 |
  | Some inside `BEGIN`, some at run time | 18 | 563 | 67 | 8 |
  | Every `require` at run time | 113 | 120 | 113 | 1 |
  | No `require` of a file | 58 | 260 | 260 | 0 |

  - Up to 4,656 of the 8,524 sites (55%) sit in files whose facts arrive through `BEGIN { require './test.pl' }`. This is an upper bound: some of those files also `use` modules.
  - Every loss is a whole file: no file loses part of its sites.
  - The one run-time file that loses does so through `use Benchmark`, not its `require`. So a run-time `require` earns nothing on this corpus.
  - `t/test.pl` declares 78 subs: none with an empty prototype, 13 with a non-empty one.
- **Grounds.** This is D1's contradiction again, on the larger group of sites.
  - If those facts count as imports, they reach resolve (the bar needs them) and not the lexer (the pause is at `use`), which is the anti-goal.
  - If they do not count, §5.5 gives them no position. They then apply file-wide, which is the shortcut the ruling lifted, and "reads as perl reads it there" fails for a call before the `BEGIN` block.
  - The ruled option A says "each `use` statement". Pausing at a `BEGIN` block's end and reading its effects mid-lex, before any tree exists, goes beyond those words. So it belongs in the decision and not in refinement.
- **Why promoted.** In round 1 this was a gap between two sections. Revision 2 adds a position rule and "at any position in the file", and both leave these facts out. M1a cannot meet the strict bar and its own anti-goal as written.
- **Remedy.** One sentence in §4.2 and one in §5.5:
  - A fact applies from the end of the statement or `BEGIN` block that brings it in at compile time, and the pause falls there too.
  - A run-time `require` gives nothing, as perl's compile order has it. The table above says this costs no site on perl.git.
  - If extending A past "each `use`" needs perigrin's word, ask once.

### F2. RESIDUAL. §4.2, §5.5: the lexer's default for an undeclared word is the opposite of perl's, and the design reads as if they agree

- **Evidence.** Scratch `Tokenize`: `foo / 25 ; print 1 / 2;` with `foo` undeclared gives `Word[foo] Quote[/ 25 ; print 1 /]`, a pattern. perl 5.42.0 reads division. This is deliberate: `internal/lexer/keyword.go`, at `isNiladic`, says "An unknown word is NOT niladic, and that is the hedge M0 chose". So:
  - Only an empty-prototype import changes the `/` decision (`declaredNiladic`).
  - An import with any other prototype changes only the glob rule (`wordTakesTerm`: `*^R`, `*{`).
- **Grounds.** §5.5 says a call before its `use` "reads as perl reads it there, the same as the lexer under §4.2". For `foo / 25` before its `use`, perl reads division and the lexer reads a pattern. The limit predates M1a, but the clause claims more than the design delivers. K recorded the same lexer behaviour in K1's evidence; the adopted remedy did not carry it over.
- **Remedy.** Say "reads as an undeclared word reads there". State the hedge in §4.2, and say whether it stays. It supports D3: the lexer change can be judged by empty-prototype imports alone.

### F3. RESIDUAL. §4.2: an import whose prototype is unknown has neither of the "two facts"

- **Evidence.** `forest/resolve.go`: `case ok && !im.PrototypeKnown: return sub{}, unknown`, which keeps every reading. K8 counted 811 such imports of 60,126. The lexer holds one segmentation, so it cannot keep both.
- **Grounds.** §4.2 says an import adds "the name, and whether its prototype is empty". For these the second fact does not exist. The umbrella's marked default covers the case, but the mark is M2's. Until then the lexer either enters the name (which moves the glob rule) or leaves it out (the import reaches resolve and not the lexer).
- **Remedy.** One clause: an unknown-prototype import leaves the lexer's default in place, and this is the stated exception to the anti-goal until M2 marks it.

### F4. RESIDUAL (settle before refinement). §5.3, §6: the lexer keeps hand-written builtin tables that the anti-goal's wording covers

- **Evidence.** `internal/lexer/keyword.go` holds `niladic` (the builtins with no argument), `unidor`, `xterm` and `blockTaking`; `lexer.go` holds `handleTakers`. They state facts `CORE.tpm` also states, such as the empty prototype of `time`. §4.2 calls `internal/lexer` "the chart lexer", which survives RD.
- **Grounds.** §5.3 deletes only the lists in `grammar/perly.go`. The anti-goal says "A hand-kept builtin, operator or precedence table surviving next to `CORE.tpm`", with no package named. As worded, M1a closes with it tripped. The lexer also reads `CORE.tpm` in typed mode, so deriving its tables has the same bootstrap question as §4.1.
- **Remedy.** Scope the anti-goal to the chart's grammar tables and name the lexer's tables as a later milestone's, or bring them in. Either is one sentence.

### F5. RESIDUAL. §5.5: say which parts of "File-wide for now" lift

- **Evidence.** The README cites the ruling in three places:
  - "Parity limits", which covers both a call before its `use` and "a library operator applies past the block whose `use` brought it in";
  - "Resolve" (`TestResolveImportsAreFileWide`);
  - "Library operators" (`TestLibraryOperatorsLimits`: `{ use My::Ops; } 1 plus 2;` and `no My::Ops` are accepted "as 'File-wide for now' has imports").

  `resolve.go` has three more shortcuts that give `parse.Imports` being file-wide as their reason: `use subs`, a `use builtin` inside a block, and a file's own sub read before an import of its name.
- **Grounds.** §5.5 cites only `forest/resolve.go` and "Resolve". The ruling is about where an import starts. Whether its end (a block's `}`, a `no`) and the three dependent shortcuts lift too is not said, and each has a pinned test.
- **Remedy.** List the README passages and pinned tests that change, and those that stay with a new reason. Note in the umbrella's minute that its §7 non-goal was lifted by ruling.

## Round 1's residual rows

None is promoted except K6. Notes where round 2 bears on a row:

| Row | Note |
|---|---|
| A2, K4 | Unchanged. Both raisers reproduced the RD panic independently. §5.3 still does not say RD's reader changes in the same commit. Settle before refinement. |
| A3 | Answered by the ruling. |
| A4 | Sharper now. A `BEGIN` block's effects must be read mid-lex as well as a `use`'s import list (F1). |
| K3, D5 | Unchanged. The anti-goal still names only `grammar.Generate`. |
| K5 | Unchanged. K's count that 1,087 of 2,170 `use` boundaries in perl.git `t` are inside a block fits F1. |
| K8 | Its "unknown, not guessed" bullet has a lexer side: F3. |
| D2, D9 | Strengthened by F1's table. The loader's `BEGIN` handling carries about half the bar, and §8 still puts it after the tables swap. |
| D3 | Strengthened by F2. |
| A5 to A9, K7, K9 to K11, D4, D6 to D8, D10 to D14 | Unchanged by revision 2. I found nothing against them and nothing that makes one blocking. |

## Not checked

- `make test`, the full ratchet, and any timing. G7 is untested by me; I rely on K3 and D5.
- The `.tpm` grammar on the engine, and the RD panics in A2 and K4, which I did not re-run.
- Whether positional imports score above or below RD's file-wide scope. No chart loader exists. The run-time `require` row is the only evidence, and its classes come from a regex.
- How many of the 4,656 sites depend on the `BEGIN` `require` alone and not on a `use` in the same file.
- T1's 894 lost sites, which I did not class by cause.
- "About 18 ms for RD's whole start" (§2); K measured 34 ms.
- RFC 0001's text, and chalk.
