# M1a assessment, round 4 — direction (prefix D)

**Recommendation: accept.** Revision assessed: `64420d21` (design revision 4).

Nothing blocks. Branch-then-decide is a sound move and I found no false statement in revision 4. But the acceptance covers the direction only: the spike shows the idea is not absurd, and it does not size the work. Two residuals should be settled before refinement decomposes: D22 (the branching work is separable from the strict bar and makes M1a too large as one chain) and D21 (the first issue should be a census that can stop the work).

Residuals standing from me: 15 carried, 6 new.

## The four questions put to this lens

**1. Is branch-then-decide the right move?** Yes.

- It removes what option A needed from a package RD shares: a stepping entry point, a setter on `State`, and a pause inside blocks (K5). The opt-in mode touches only emission.
- It is the only option of the three that keeps perl's reading where a declaration cannot be known. Under A the lexer still chose.
- `recognize` needs no change, so the recognizer that just stabilised stays closed. That is the umbrella §4.3's reason for declining interleaved lexing, and it does not apply here.
- The README already names the upgrade: "Index the edges by node, and keep a `;`'s completions apart, when interleaved lexing branches" ("Linear lattices only", a shortcut, not a ruling).

**2. Is the evidence enough to decide on?** Enough for the direction, not for the size. See D21.

**3. Does it grow M1a past one milestone?** Yes. See D22.

**4. Is the exit still checkable?** Less than before. §3 is unchanged and has no line for §4.2 at all. See D23.

## What I measured this round

perl 5.42.0, `perl -MO=Deparse,-p -e '<decl> <code>'`, for each construct the spike found.

| Code | undeclared | `sub foo();` | `sub foo;` or `sub foo($);` |
|---|---|---|---|
| `foo & bar;` | bitwise-and | bitwise-and | call with `&bar` |
| `foo << 2;` and `foo <<EOT;` | shift | shift | heredoc |
| `foo / 25 ; # / ; die 1` | division | division | pattern |
| `foo < 3 > 2;` | less-than | less-than | glob (then a syntax error) |
| `my $h = foo { 1 } 2;` | **block** (indirect object) | syntax error | syntax error; `(&@)` reads a block |
| The same under `use v5.36` or `no feature "indirect"` | **syntax error** | | |

So for `&`, `<<`, `/` and `<`, an undeclared word reads as an empty prototype does: an operator follows. For `{` it does not: perl reads a block while the `indirect` feature is on, which is what today's lexer reads, and an operator when it is off.

## The three axes at revision 4

1. **Codebase.** §4.2's claims about the code match what I read: `forest.Build` refuses a branching lattice (`TestForestLinearLatticesOnly`, `forest/forest.go`), and the README states the shortcut. The spike's figures are quoted correctly (36 of 2,372 files; 194 of 228).
2. **Architecture.** The ruling "Adopt branching + fix-up" supersedes A and is quoted. Revision 4 says which umbrella limit it lifts. I found no unstated conflict with a ruling. Two things it does not say are in D25.
3. **Direction.** Right move, too much for one chain, and no exit line of its own.

## New findings

### D20 — RESIDUAL — §4.2: "the reading perl gives an undeclared word" is not one rule

- **Evidence.** The table above. The spike's "the flip that matters is 'undeclared word has an empty prototype'" is false for `{`, which is 51 of its 259 sites.
- **Grounds.** §4.2 says the fix-up "corrects today's lexer at those points". For `{` with `indirect` on, today's lexer already agrees with perl, and the empty-prototype reading would be wrong. The rule also depends on a feature in force, which is positional too.
- **Remedy.** State the rule per construct, with the perl version, as the table does. Say that the features in force at the point are an input to the fix-up.

### D21 — RESIDUAL (settle before refinement) — §4.2: the spike sizes recognition, and nothing else

- **Evidence.** The spike's own "Not checked" list, and what follows from how it forked:
  - Its branch points come from diffing two whole-file lexes, all undeclared words flipped at once. Two name-dependent points inside one span were never generated in mixed form. Spans reach 73 tokens.
  - Rejoin was "3 equal tokens". The lexer's state (pending heredocs, brace stack) can differ behind equal tokens; `State.Equal` exists and was not used.
  - Only the empty-prototype toggle was tried. `foo (`, `-bar`, `foo ?`, print handles and indirect objects were excluded, so 0.19 per thousand is a lower bound.
  - `forest.build`, `Narrow`, resolve and `ChartRefusal` were read, not run. Build is the stage that doubled in the 2026-11-27 profile.
  - perl was not run on any site.
- **Grounds.** The decision's "rare" and "within noise" rest on these. None shows the direction is wrong; each could change its cost.
- **Remedy.** Make the first issue a census with the real toggles and state-equal rejoin, over the same corpora, with perl's segmentation beside each point. Give it a stop: if the count or the forest's cost leaves the range the spike reported, it goes to perigrin before the forest stages are changed.

### D22 — RESIDUAL (settle before refinement) — §2, §4.2, §8: the branching work is separable, and M1a is too large with it

- **Evidence.** Revision 3 carried seven deliverables (D10). Revision 4 drops the pause API and adds: dual emission and rejoin in the lexer, and a branching stream through `forest.build`, `forest.Narrow`, resolve, `ChartRefusal` and the readings count, then the fix-up. Today's 8,524 is reached with a lexer that takes no imports at all (D3), so §3's bar does not need any of this.
- **Grounds.** The part that carries the bar (loader, positional resolve) and the part that reopens five forest stages share no exit line. If the forest work stalls, a finished loader cannot close.
- **Remedy.** Either two chains under one decision, or two decisions: first the `.tpm` parser, loader, positional scope and tables, closing on §3; then branching, closing on D23's measures. perigrin's ruling says M1a "should have" branching, so the split is his to confirm.
- **A smaller form, also his.** A branch's verdict depends only on the name, the position and the declarations in force, never on how either branch parsed. If the loader can run before recognition, decidable points can be pruned on the token stream, and only undecidable ones need a branching forest. §4.2 does not say where the fix-up sits. I did not test whether the file's own `use` statements can be found without a parse.

### D23 — RESIDUAL — §3, §6: the two new anti-goals have no check

- **Evidence.** "A branch point decided other than by the declaration in force" and "perl's reading missing from the token stream" are not in §3, and the ratchet has no key for either.
- **Remedy.** The repository already aligns tokens with perl (`tdt-*`, with `tdt/lexer-rooted.txt` listing where the lexer differs). Use it: a reported count of branch points; at every branch point perl's segmentation equals the kept branch, gated at 0 misses; a count of marked points; and `lexer-rooted.txt` not growing. The ratchet's speed keys already report cost.

### D24 — RESIDUAL — §4.2, §5.5: a declaration inside a branch

- **Grounds.** A `use` or `sub foo()` can sit inside a span that one branch reads as code and the other as a heredoc or pattern. Whether it exists depends on a decision that depends on earlier declarations. "Applies each declaration from its position" does not say the fix-up runs in source order or that a declaration in a losing branch does not apply. This is the order problem option B was rejected for, in a smaller place.
- **Also.** The lexer already acts on the file's own `sub` declarations as it goes. Say whether those keep that route or go through the branch as imports do.
- **Remedy.** Two sentences in §4.2.

### D25 — RESIDUAL — §4.2: two things revision 4 takes on without saying so

- **The mark.** "Keeps both branches and is marked" brings the umbrella's marked default into M1a; the umbrella gives M2 the measuring and leaves the mark's form to the builder. Say M1a keeps both and counts them, and the mark's form is M2's. Say what M1b's `lower` meets at such a site.
- **Other claims that rest on linearity.** The README's set-1626 claim "holds on linear lattices" (line 3459), and the slipper's `;` "is followed only by its `}`". "The README changes first" should name these, not only "Linear lattices only".

## Earlier rows

| Row | Status at revision 4 |
|---|---|
| D2 (order) | Stands. The loader should still come first; D22 extends it |
| D3 (the bar does not measure the lexer change) | Stands, changed: the change is now branching. D23 is its remedy |
| D4, D6, D7, D8 (the bar per site; commands; lists) | Stand |
| D5 (G7's module, machine and command) | Stands |
| D9 (stop rule covers one cause) | Stands; D21 adds a cause |
| D10 (scope) | Stands, stronger; see D22 |
| D11 (what "cached" means) | Stands |
| D12 (what RD's consumers are owed) | Stands, changed: the check is that the opt-in mode off gives identical tokens |
| D13, D14 | Stand |
| D15 | Released in round 3 |
| D16 (infix words against the anti-goal) | **Withdrawn, moot.** The anti-goal and the sentence are both replaced |
| D17 (unknown prototype) | **Withdrawn, answered.** Such a site keeps both branches |
| D18 (why re-based sites are no-answer) | Stands |
| D19 (run-time `require` in a loaded module) | Stands |

From the other reports, as far as they touch my rows: K5 and A4's pause questions are moot; A4's other half (what a `use` is resolved from, and who lexes) stands and bears on D22's smaller form.

## Not checked

Everything in round 1's list still applies. This round I ran only the perl 5.42.0 table above and read the README's two linearity passages. I did not re-run the spike, apply `spike.diff`, or measure any forest stage on a branching stream. I did not test `%`, `foo (`, `-bar` or `foo ?` against perl. I did not test whether a file's `use` statements can be found before recognition.
