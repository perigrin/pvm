# M1a assess, round 4: fresh reader 4 (prefix H)

**Recommendation: accept.** Revision assessed: `64420d21` (revision 4). Blocking: 0. Residual: 8, of which H1, H2 and H3 should be settled before refinement.

I read the subject and the spike cold, formed the view below, and only then skimmed the round-3 finding rows. I hold no earlier rows.

The direction in §4.2 is sound. Every factual claim I tested holds. What is missing is definition: what "perl's undeclared reading" is per construct, where "undeclared" ends and "unknowable" begins, and how a marked site counts against §3's bar. None of those turns the direction; each is a sentence or a table the design or the README owes before the lexer emits a branch.

## Test-first answers

**1. Is the spike sound enough for a decision?** Yes, for the three things the decision rests on.

- Rarity: 259 sites in 1,337,093 tokens, 36 of 2,372 files, chalk 0 (`spike/step1.txt.gz`). The design's figures match the raw output.
- `recognize` accepts a branching lattice: `TestRecognizeToyLatticeRejoin` is in the tree at `64420d21`, and the spike's aggregates accept the same files branched as linear (1506/1506, 617/617; `step3.txt`).
- Cost: T1 forked files 1.09, perl.git forked files 1.14 (`step3b.txt`), which is the design's "9 to 14%". Single files run higher: `coreamp.t` 1.26, `lexsub.t` 1.35, `current_sub.t` 1.69, `reg_eval_scope.t` 5.1. The noise floor is about 12% (chalk, with no forks, reads 1.12 and 0.91).

It is not evidence for three things the design then leans on; see H1, H5 and H6. The spike's toggle is "an undeclared word has an empty prototype", which is perl's undeclared reading for five of the six constructs and not for `{`.

**2. Can "keep perl's undeclared reading" be stated as a rule perl follows?** For five constructs yes, as one rule. For `{` it needs a feature. Measured on perl 5.42.0 with `perl -MO=Deparse,-p -e`:

| After `foo` | undeclared | `sub foo;` or `sub foo($);` | `sub foo();` |
|---|---|---|---|
| `/ 25 ; # /` | division | pattern | division |
| `& bar`, `&bar` | bitwise and | `&bar` call | bitwise and |
| `% bar`, `%bar` | modulus | hash `%bar` | modulus |
| `< 3 > 2` | less-than | refused (`<...>` readline) | less-than |
| `<<EOF` | shift, then `'EOF'` | heredoc | shift |
| `{ 1 }` | **block** (indirect object) with `feature 'indirect'`; **refused** under `no feature 'indirect'` or `use v5.36` | anonymous hash | **refused** |

So "undeclared" equals "declared `()`" for `/ & % < <<`, and differs for `{`. A `(&…)` prototype is a fourth case the table does not show (`{` is a block). See H1.

**3. Does revision 4 contradict the umbrella or a ruling without saying so?** No ruling is contradicted: "Adopt branching + fix-up" supersedes ruling A and "Keep A" in terms, and "As perl compiles" and "positional" carry over unchanged. Three places in the umbrella and README are touched and not named; see H7. None is a conflict the direction cannot survive.

## The three axes

**Codebase.** Aligned. Checked at `64420d21`:

- `internal/lexer/expect.go`, `Word` case: falls through to `XTerm` for a user word that is not niladic, a phaser or a declared name. The spike's mode 1 (non-empty prototype) changing nothing confirms it.
- 55 `.tpm` files; `sub` 2,920, `multi sub` 381, `package` 55, `our` 27. Exact.
- `oracle.go:69` builds `forest.Scope` from `parse.Imports(rd)` and `parse.LibraryOperators(rd)`.
- `TestForestLinearLatticesOnly` (`forest/forest_test.go:650`) and README "Linear lattices only" exist as cited.
- README "Class keys are set ids": where edges with different sets leave one node, the lookahead is their union. This is why `recognize` needs no change to accept, and it is the subject of H4.
- `2026-10-30-chart-parser-v2-design.md` is not in the tree, as §7 says.

**Architecture.** Aligned with the rulings. The umbrella's §4.2 limit is lifted by a ruling and the design says so. The README has two invariants conditioned on linearity that §4.2 does not list (H4).

**Direction.** Right move. Option C removes the two weaknesses the round-3 residuals kept circling: mid-lex state injection (K5, A4) and a lexer that must choose where nothing can be known. It costs a lattice-aware forest, which the README already records as the upgrade path of a `shortcut:`. The exit is checkable except for how marked sites count (H3).

## Findings

### H1. RESIDUAL (settle before refinement). §4.2: "the reading perl gives an undeclared word" is four cases, and one needs a feature

- **Evidence:** the table above. `foo { 1 }` undeclared is an indirect-object block under `feature 'indirect'` and a syntax error without it; `sub foo();` refuses it; `sub foo;` reads an anonymous hash.
- **Grounds:** §4.2 gives one example (`/`) and generalises. The spike's toggle treats undeclared as empty-prototype, so for the 51 `{` sites its second branch is not perl's undeclared reading. The fix-up's key is at least: undeclared, `()`, `(&…)`, other; and for `{` the `indirect` feature in force at the position.
- **Remedy:** a per-construct table in the README, each cell measured on a named perl, before the lexer emits a branch. Say that features are positional facts the fix-up reads.

### H2. RESIDUAL (settle before refinement). §4.2, §6: where "no declaration in force" ends and "cannot be known" begins

- **Evidence:** RD's loader already records modules whose names it cannot list: `moduleFacts.opaque` and `.dynamic` (`internal/parse/exports.go:80-90`), passed to `noteImportKnowledge` (`use.go:429`). §4.2 names two unknowable cases only (an XS sub with no `.tpm`, symbol-table rewrites).
- **Grounds:** revision 4 flips the default for an unknown word from term to operator. Today's term default is right by luck where a name is declared out of sight: 122 of the 259 sites are `is &my…(…)` in `op/coreamp.t`, where `is` comes from `BEGIN { require './test.pl' }`. After a `use` of an opaque or dynamic module, an unknown word is not "undeclared"; deciding it as such is the silent choice the third anti-goal forbids. `oracle-wrong` 0 would catch it on the corpora, not elsewhere.
- **Remedy:** one sentence: a word is undeclared only if every import in force at its position is fully known; otherwise the site keeps both and is marked.

### H3. RESIDUAL (settle before refinement). §3: how a marked two-branch site counts against the bar

- **Grounds:** §3 compares `oracle-exact` with the RD-scope figure. A site that keeps both branches has two readings. §3 does not say whether it is exact, a loss, or in the umbrella's separate "assumed" bucket (umbrella §4.2, "Grading"). Sites that score exact today by the lexer's lucky default (H2) can become marked, and §3's only re-base is for run-time `require`.
- **Remedy:** state the grading in §3, and send a bar that falls only by marked sites to perigrin with the list, as the refused-module case already does.

### H4. RESIDUAL. §4.2 "What follows": the recognizer's reduce side and set 1626 are missing from the list of what linearity guards

- **Evidence:** README "Class keys are set ids" (lookahead at a fork is the union of the leaving edges' sets); "The reduce side" (a completion is kept where any terminal of the lookahead allows it); "The set-1626 observers" ("Reaching set 1626 is a design §7 stop … holds on linear lattices … a branching lattice … is outside it"). Set 1626 is `{HASHBRACK, PERLY_BRACE_OPEN}`, exactly the `{` branch's union.
- **What I checked:** a scratch test over the tables at `64420d21` (worktree removed) listed, for `BITANDOP`, `MULOP`, `SHIFTOP`, `CHRELOP`, `NCRELOP`, `HASHBRACK`, `PERLY_AMPERSAND` and `PERLY_PERCENT_SIGN`, every terminal in a shared FOLLOW with a different reduce verdict (`prectab.ReduceDiffers`). Against term-starting terminals the only differences are `PERLY_BRACE_OPEN` and `PERLY_BRACKET_OPEN`, both through `indirob ::= scalar`. A branch point follows a word, not a scalar, so that rule is not complete at a fork. On this reading the six constructs' unions are safe.
- **Grounds:** the spike's "needed no change" is about acceptance, and `NoLookahead` changes no acceptance, so acceptance says nothing about judged precedence. The safety above is a static argument by me, not a test in the tree.
- **Remedy:** add the recognizer's lookahead union and the set-1626 claim to §4.2's list; extend `TestFeasibilityNarrowedMixedSets` to the fork unions the lexer can emit. Also the slipper clause in "Linear lattices only" ("keep a `;`'s completions apart").

### H5. RESIDUAL. §4.2, §8: "after every module is loaded" is not strictly orderable; nesting and rejoin are unstated

- **Grounds:** a `use`, a `sub` declaration or a feature pragma can sit inside a branch span (spans reach 73 tokens; a heredoc body read as code is the plain case), so which modules load depends on a branch the modules decide. The fix-up has to run in source order, interleaved with loading, and treat a declaration on an undecided branch as unknowable. A second name-dependent point inside a span nests; the spike built one fork per region from two whole-file lexes and did not measure nesting. One perl.git site never rejoined (`noresync=1`, `step1.txt.gz`), which neither the report nor the design mentions.
- **Remedy:** say "in compile order" in place of "after every module is loaded"; say whether branches nest; say what a branch that reaches end of file is.

### H6. RESIDUAL. §4.2: the branch set comes from one toggle on three corpora, not from toke.c

- **Evidence (perl 5.42.0):** undeclared against `sub foo;`: `foo *bar` multiply / glob; `foo .5` concatenation / number; `foo x 3` repetition / refused; `foo // 2` defined-or / empty pattern; `foo -e "a"` refused / file test; `foo [1]` refused / anonymous array; `foo <$fh>` refused / readline.
- **Grounds:** "They are `&`, `{`, `<<`, `/`, `<` and `%`" is true of what the spike saw. The fourth anti-goal ("perl's reading missing from the token stream at a point whose segmentation a declaration decides") binds the full set. The spike's own "biggest risk" says the same.
- **Remedy:** derive the set from every place toke.c reads `PL_expect` after a word; list each construct as branched, same segmentation, or excluded with its reason.

### H7. RESIDUAL. §4.2: three touched texts are not named

- Umbrella §4.2, "Declarations must reach the lexer as well as resolve": superseded in mechanism (nothing is injected into the lexer). Not said.
- Umbrella §7 non-goal "Interleaved lexing (§4.3)": revision 4 is not interleaved lexing, but the README ties a branching lattice to it twice ("when interleaved lexing branches"; "a branching lattice, which interleaved lexing would make"). One sentence saying the lexer still runs up front and asks the parser nothing avoids the misreading.
- Umbrella option 1 says an undecidable site "takes the reading toke.c gives without the fact and marks the site". M1a keeps both. That agrees with the umbrella's "the forest keeps every reading there" and leaves the choice to M2; say so.
- A module that changes lexing by enabling a feature or keyword in its caller (`use experimental`, a keyword plugin) is not a "name". Say whether such facts stay with the lexer's own pragma reading or are out of scope.

### H8. RESIDUAL. §8: size

M1a now carries a lattice-aware `forest.build`, `Narrow`, resolve, `ChartRefusal` and readings count beside the `.tpm` parser, the generated tables, the loader and the embedded tables. The spike read these stages and measured none of them. §8's ordering puts the forest work first, which is right. Whether it is its own milestone is perigrin's call; chain-review should size it.

## Earlier rows

I have none. For the round-3 rows the brief names, as a reader and not the raiser: K5, A4 and the mid-lex half of F7 are moot under option C, since nothing pauses or injects. D19 = A12, G3, G4 and F6 stand, since §5.5's position rule is unchanged and the fix-up now reads it. K4 = A2, F4, K13, G1 and G2 are untouched by revision 4. G4 (a fact's position includes the package) matters more now: the fix-up decides by it.

## Not checked

- The lexer on `foo / 25` directly; I relied on `expect.go` and the spike's mode results.
- H4 for the terminals a pattern, heredoc or readline starts with by name; the argument covers them only because the differing lists hold no term-starting terminal but `{` and `[`.
- Any forest stage on a branching lattice; Leo and allocations on one.
- §4.3's timings, G7's reachability, the §5.2 differential and §5.3's `CORE.tpm` edits (round-1 to round-3 subjects, unchanged in revision 4).
- perl on the spike's 259 sites one by one; I ran perl on constructed cases only.
- `make test` was not run; nothing in the repository was changed.
