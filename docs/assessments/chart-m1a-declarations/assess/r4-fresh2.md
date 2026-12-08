# M1a assess, round 4: fresh reader 2 (prefix F)

**Recommendation: accept.** Revision assessed: `64420d21` (design revision 4).

Nothing is blocking. The new §4.2 is ruled, it conflicts with no ruling still in force, and no sentence in it is false against the code, the spike or perl 5.42.0. It leaves ten residuals: six new (F8 to F13) and four carried (F4 to F7, with F7 changed). I withdraw F2 and F3, which revision 4 answers. F8, F9 and F12 should be settled before refinement.

I read the diff `8f4504fa..64420d21`, the new ruling, the spike's report, its lexer diff and its step-2 and step-3 output. The only commands I ran were perl 5.42.0 one-liners (`perl -MO=Deparse,-p`). I did not re-run the spike.

## The three test-first questions

### 1. Is the spike's evidence sound enough for a decision?

Yes for the decision, with limits the design should carry.

- **The toggle is well defined.** `spikeCandidate` (spike diff, `internal/lexer/lexer.go`) flips an undeclared, non-keyword word in term position to "operator follows". That is the one fact today's lexer lacks, so the count of 259 is a fair measure of what an empty-scope lexer gets wrong or cannot know.
- **Recognition ran on real files.** Step 3 recognised branched streams over whole corpora and accepted the same files as the linear run (617 of 620 in perl.git both ways). So "`recognize.Recognize` accepts a branching token stream already" rests on more than the toy test.
- **Three limits bear on the design's wording**, all residual:
  - The six constructs are what the corpora contain, not what toke.c can branch on (F10).
  - Perl was not run on any site, so the "undeclared reading" was assumed. I ran it (F8).
  - The forks came from two whole-file lexes, so a branch inside another branch's span was never built (F10).

### 2. Can "keep perl's undeclared reading" be stated as a rule perl follows?

Yes, but it is two rules, and one depends on a feature. On perl 5.42.0, with `foo` undeclared:

| After `foo` | perl reads | Evidence |
|---|---|---|
| `/ 25` | division | `('foo' / 25)` |
| `& 1` | bitwise and | `('foo' & 1)` |
| `% 3` | modulus | `('foo' % 3)` |
| `< 3` | less-than | `('foo' < 3)` |
| `<< 2`, `<<EOT`, `<<"EOT"` | shift, never a heredoc | `('foo' << 'EOT')` |
| `*bar`, `.5`, `// 1`, `-1`, `? 1 : 2` | the operator | "Ambiguous use of * resolved as operator *"; `'foo5'`; `'foo'` |
| `{ 1 }`, default features | a **block** (indirect-object method call) | `(foo { 1 })` |
| `{ 1 }`, under `use v5.36` | a syntax error near `foo {` | the `indirect` feature is off |
| `$x`, default features | a method call on `$x` | `$x->foo` |

So the rule is "an operator follows", except before `{` and `$`, where the `indirect` feature decides. For five of the design's six constructs the fix-up corrects today's lexer. For `{` (51 of the 259 sites) today's lexer already reads perl's block. See F8.

### 3. Does revision 4 contradict the umbrella or a ruling without saying so?

No contradiction; one dependency is not named.

- **Rulings.** The new ruling is quoted word for word and says what it supersedes. "Lift file-wide: positional", "As perl compiles" and the G7 ruling are untouched and still fit.
- **Umbrella §4.2.** The design names the limit it lifts (the lexer-fixed site, Kegler's case). The umbrella's "Declarations must reach the lexer as well as resolve" is now met by other means, which is consistent with its intent.
- **Umbrella §4.3.** Branching is not interleaved lexing: the lexer does not ask the parser what it expects, and the recognizer is unchanged.
- **README.** The design names "Linear lattices only". The README has a second claim that excludes branching lattices by name, and the design does not mention it (F12).

## The three axes at revision 4

1. **Codebase.** The claims check out. `expect.go`'s Word case returns `XTerm` for an undeclared word (my round-2 token dump shows the same). `TestForestLinearLatticesOnly` and README "Linear lattices only" exist as cited. The spike's figures are quoted correctly, apart from one cost sentence (F13).
2. **Architecture.** It agrees with every ruling. See question 3.
3. **Direction.** Branching answers what the pause could not: perl's reading is present where a declaration is unknowable. It also answers A4, since `use` statements and `BEGIN` blocks can be read from the forest before any module loads. The cost is that M1a now changes four forest stages, and the exit bar does not measure the new part (F9).

## New findings

### F8. RESIDUAL (settle before refinement). §4.2, §6: the undeclared rule is per construct, and for `{` it depends on a feature

- **Where.** §4.2, "the fix-up keeps the reading perl gives an undeclared word, which corrects today's lexer at those points"; §6, "decided other than by the declaration in force at its position".
- **Evidence.** The table under question 2.
- **Grounds.** The sentence is true as a principle and the design never states the rule. Two consequences are missing:
  - The fix-up needs the features in force at the position, as well as the declarations.
  - "Corrects today's lexer" does not hold for `{`, where today's reading is perl's.

  The anti-goal as worded forbids deciding by `indirect`.
- **Remedy.** Put the rule in §4.2 with the perl version. Word the anti-goal "by the declaration and features in force". Add a port test per row of the table.

### F9. RESIDUAL (settle before refinement). §3, §6: the exit does not measure branching, and a site kept both ways can lower `oracle-exact`

- **Evidence.**
  - §3's bar is reached today with a lexer that knows no import. D3 said this in round 1 about the pause, and it holds for branching.
  - The two new anti-goals have no check: the spike ran perl on no site.
  - §4.2 keeps both branches where a declaration is unknowable. Today's lexer guesses a term there, and some of those sites are exact. With both kept, both parse at 85% of points, so such a site can move from exact to wider.
- **Grounds.** §3 re-bases only for a run-time `require`. If `oracle-exact` falls because a marked site now holds two readings, the design has no rule. That is the state K6 was raised for. It is unmeasured, so it is residual.
- **Remedy.**
  - Add an exit line: every branch site in the corpora is graded against perl, and the kept branch is perl's.
  - Add a rule for marked sites: counted in their own bucket, as the umbrella's "Grading" says, and not against the bar.

### F10. RESIDUAL. §4.2: the branch set is given by observation, not by rule

- **Evidence.**
  - §4.2: "They are `&` … `{` … `<<`, `/`, `<` and `%`". These are the kinds the corpora held under one toggle.
  - The perl table shows `*`, `.5` and `//` are also read by what the name is.
  - The spike's own "Not checked" list adds indirect objects, `foo (`, `-bar`, `foo ?` and print handles.
  - Its forks came from two whole-file lexes, so a branch point inside another's span (up to 73 tokens; 90 sites in `op/coreamp.t`) was never built.
- **Grounds.** The anti-goal "Perl's reading missing from the token stream at a point whose segmentation a declaration decides" is categorical. A list of six cannot meet it.
- **Remedy.** Define the set by rule. The lexer forks its expect state after any word whose declaration it does not hold. Each fork runs until the two states are `State.Equal`, which the lexer already has. Nested forks then follow from the rule, and refinement measures their cost.

### F11. RESIDUAL. §4.2, §5.5: a `use` can sit inside a branch

- **Evidence.** In `foo / 25; use M; 1 / 2;` the pattern branch swallows the `use`. The set of `use` statements then depends on which branch is kept, and that depends on declarations.
- **Grounds.** "After every module is loaded, a fix-up pass applies each declaration" reads as load everything, then decide. Decided that way, a `use` that exists only on a dead branch would supply facts. It is well founded only if branch points are decided in position order, each from the declarations before it.
- **Remedy.** One clause: the fix-up runs in position order, and a declaration on a branch that is not kept does not apply. Say whether a module named only on a dead branch is loaded and listed.

### F12. RESIDUAL (settle before refinement). §4.2, §7: what else rests on linear lattices, and whether this belongs in M1a's chain

- **Evidence.** README, precedence section: "The claim that set 1626 is never reached holds on linear lattices, the only kind production builds … a branching lattice … is outside it", and "Reaching set 1626 is a design §7 stop". Tree nodes carry `From` and `To` as token indices, which the oracle facts, `ChartRefusal` and the ratchet's `tdt` alignment read. The spike changed none of `forest.build`, resolve or `Narrow`.
- **Grounds.**
  - The design names one README invariant and not the precedence claim that excludes branching lattices in terms.
  - M1a had seven deliverables (D10). It now also reworks four forest stages, and the bar can be met without them (F9).
- **Remedy.** Name the set-1626 claim and say how it is re-established on a branching stream. Let refinement cut the branching work as its own tail of the chain, with F9's exit line as its check. A note for M4 and M5: checkpoint convergence must hold per branch.

### F13. RESIDUAL. §4.2: the cost sentence understates single files

- **Evidence.** `spike/step3b.txt`: the forked-file aggregates are 1.09 (T1) and 1.14 (perl.git). Single files are 1.17 to 1.69, `fcntl_accmode.t` is 3.9 and the heredoc file 5.1. Only `recognize` was timed.
- **Remedy.** Say "forked files cost 9 to 14% more in aggregate, single files up to 5×, recognition only".

## My earlier rows

| Row | State at revision 4 |
|---|---|
| **F1** | Released in round 3. The position rule is kept in §5.5 and now serves the fix-up. |
| **F2** | **Withdrawn.** §4.2 now states the lexer's default and corrects it. What remains is F8. |
| **F3** | **Withdrawn.** An unknown declaration keeps both branches and is marked. What remains is F9's second bullet. |
| **F4** | **Stands** (settle before refinement). The lexer's hand-written builtin tables are still inside the second anti-goal's wording. |
| **F5** | **Stands.** Which README passages and pinned tests change when "File-wide for now" lifts is still not listed. |
| **F6** | **Stands.** The size of the run-time `require` re-base is still a regex estimate. |
| **F7** | **Changes.** The "read mid-lex" half is moot: the forest exists before loading. The half about which `BEGIN` forms are read stands, with G3's guarded `require`. |

Other participants' rows that revision 4 touches:

- **Moot:** K5 (the pause needs new `Checkpoint` API), A11 and D16 (the old third anti-goal's wording), and most of A4.
- **Stands in a new form:** D3 (the bar does not measure the lexer change), now F9.
- **Stands:** G4 (a fact's position includes its package); the fix-up needs it as resolve does.
- **Stands:** A2 = K4, untouched; settle before refinement.

## Not checked

- The spike itself: I did not re-run any step or rebuild its lexer change.
- Whether `forest.build`, `Narrow`, resolve and `ChartRefusal` can take a branching stream. Nobody has tried.
- Whether set 1626 can be reached on a branching stream.
- How many of the 259 sites have an unknowable declaration, which sizes F9.
- Perl's reading at any of the 259 corpus sites. My table uses constructed one-liners.
- `make test`, the ratchet, any timing, and everything listed as not checked in my earlier reports.
