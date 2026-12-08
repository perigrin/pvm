# M1a assess, round 4: fresh reader 3 (prefix G)

**Recommendation: accept.** Revision assessed: `64420d21` (design revision 4).

No blocking row. The new §4.2 is ruled ("Adopt branching + fix-up"), agrees with the code it cites, and says openly which umbrella limit it lifts. The spike supports the direction but not its per-construct counts: its toggle is not perl's rule for `{` (G11). Six new residuals (G11 to G16), two of them to settle before refinement. Of my six earlier rows, five stand and one changes.

New rows start at G11 so they do not read as the goal rows G1 to G7.

I did not read the other round-4 reports. Nothing was edited. Perl one-liners ran in `/tmp/claude-0/-home-user/f57559af-f6d7-50b1-b4d1-2c3218e70a25/scratchpad/g/` on perl 5.42.0.

## The brief's three tests

### Is the spike sound enough for a decision?

**For the direction, yes. For the counts, no.**

- **Holds.** `recognize` accepts a branching lattice: `TestRecognizeToyLatticeRejoin` is in the tree (`internal/chart/recognize/lattice_test.go`). The forest stages are linear-only: `TestForestLinearLatticesOnly`, and README "Linear lattices only" is a marked shortcut whose stated upgrade is this one. The design's arithmetic matches the report: 259 in 1,337,093 is 0.19 per thousand; 36 of 2,372 files; 194 of 228.
- **Does not hold.** The toggle is "an undeclared word has an empty prototype". For `{` that is not what perl turns on (G11), so the 51 `{` sites measure the wrong flip. The report's own list leaves out `foo (`, `-bar`, print handles and indirect objects, and perl was run on no site.
- **Not measured at all.** Any forest stage on a branching stream. Section 3's costs are recognition only (G15).

Rarity is an order-of-magnitude claim and survives a toggle that is off by a construct. So the decision can stand on it, with the counts re-derived at the first issue as §4.2 already says.

### Can "keep perl's undeclared reading" be stated as a rule perl follows, per construct?

**Yes for five; `{` needs its own rule.** `perl -MO=Deparse,-p -e '<decl> $x = foo <op> …'`, 5.42.0:

| Construct | Undeclared | `sub foo();` | `sub foo;` or `($)` | `sub foo(&@);` |
|---|---|---|---|---|
| `foo & bar` | bitwise-and | bitwise-and | `&bar` call | `&bar` call (type error) |
| `foo << 2` / `foo <<EOT` | shift | shift | heredoc | heredoc |
| `foo / 25 ; # /` | division | division | pattern | pattern |
| `foo < 3 > 2` | less-than | less-than | glob | glob |
| `foo % 5` | modulus | modulus | `%5` hash | `%5` hash |
| `foo { a => 1 }` | **block** (indirect object) | **syntax error** | anonymous hash | **block** (anonymous sub) |

For the first five rows, undeclared reads as the empty prototype does, and the rule is one line. For `{`, undeclared and `()` differ, and the split among declared subs is on the prototype's first `&`, not on empty against non-empty.

### Does revision 4 contradict the umbrella or a ruling without saying so?

**No contradiction it hides.**

- Umbrella §4.2's limit ("the forest holds one segmentation only, so perl's parse may be absent"): lifted, and §4.2 says so. A later decision lifting it by perigrin's ruling is in order, as with "File-wide for now".
- Umbrella §4.3 (interleaved lexing, not chosen): untouched. The lexer still does not ask the parser what it expects, and `recognize` is unchanged.
- Umbrella §4.2, "for the file being parsed, only what is declared before each point": the positional fix-up agrees.
- Rulings: A and "Keep A" are recorded as superseded in `rulings.md`, and the new ruling is quoted exactly.
- Two unmarked edges, both wording: the lift covers name-decided sites only (G16), and the mark now arrives in M1a (G13).

## Findings

### G11. RESIDUAL (settle before refinement). §4.2: the rule is stated for `/` only, and `{` does not follow it

- **Where:** "Whether a name is declared, and whether its prototype is empty, decides segmentation in toke.c"; the construct list; "the fix-up keeps the reading perl gives an undeclared word".
- **Evidence:** the table above. `spike/step2.txt`'s `{` sites are `reduce { … }`, `first { … }`, `none { … }`: imports with a `(&@)` prototype, read as a block today, and as a block by perl whether declared or not.
- **Grounds:** the fix-up needs, per construct, which fact selects which branch. For `{` the fact is "undeclared, or prototype begins `&`". A fix-up built on "empty or not" would pick the hash for `sub foo($)` correctly and have no branch for `()`. Not blocking: the direction holds, and both of perl's accepted readings (block, hash) are the two branches the design names.
- **Remedy:** put the per-construct table in §4.2 with its perl version. Enumerate the branch points from toke.c's name-dependent decisions, including those the spike excluded, not from a lexer diff.

### G12. RESIDUAL (settle before refinement). §4.2 against §3: the default flips, and the bar has no rule for what that costs

- **Evidence:** today an unknown word is followed by a term on purpose (`internal/lexer/keyword.go`, "the hedge M0 chose"). Spike step 2, empty scope: the operator branch dies at 34 of 228 points and today's branch at none. So on these corpora the term reading is usually the live one, because the names are in fact imported.
- **Grounds:** revision 4 makes the operator reading the default. It is then right exactly where the loader's facts are complete. Where they are not, one of two things happens:
  - the loader knows it does not know (RD's `symbolsOpen` case): the site keeps both branches and is marked, and a site with two readings is not `oracle-exact`;
  - the loader misses a fact silently: the fix-up picks a reading perl does not have, which is the first anti-goal and may be `oracle-wrong`.

  §3 re-bases only for run-time `require` and stops only for a refused module. A fall from marked sites has no rule. This widens G2.
- **Remedy:** say how a marked site is graded in M1a, and give §3 one general stop: any cause that leaves the bar unmet goes to perigrin with the sites listed.

### G13. RESIDUAL. §4.2, §6: the mark arrives in M1a, and the non-goal says choosing is M2's

- **Where:** "keeps both branches and is marked, as the umbrella's marked default says"; non-goal "Choosing one reading (M2)".
- **Grounds:** the fix-up chooses a reading at every decided branch point, and the mark is introduced a milestone early. The umbrella's §8 leaves the mark's representation open and makes Kegler's case a test of "exactly one marked site". None of this conflicts; the design should say what M1a's mark is (a listed site is enough) and that M2 still owns the default.
- **Remedy:** one sentence in §4.2, and reword the non-goal to "choosing among readings no declaration decides".

### G14. RESIDUAL. §4.2: two deciders, and declarations inside a branch

- **Evidence:** the lexer writes the file's own `sub NAME` and `use constant` into `subs` and `constSubs` as it goes (`internal/lexer/proto.go`) and decides by them.
- **Grounds:** "Nothing is injected into the lexer's state mid-lex" is true of imports only. Unsaid:
  - whether a file's own declaration still decides in the lexer or also goes through the branch;
  - what happens to a `sub` or `use` that exists in one branch only (a heredoc body that the shift reading lexes as code). The fix-up must run in source order so that a discarded branch's declarations are discarded with it.
- **Remedy:** say own declarations take the same route, or name the exception; say the fix-up decides in source order.

### G15. RESIDUAL. §4.2, §8: the larger half of the new work is unmeasured

- **Evidence:** spike report, "Blocking the rest (read, not measured)": `forest.build`, resolve, `Narrow`, `ChartRefusal`, the readings count. Section 3 times `recognize` only. Nested branch points inside a 73-token span multiply, and no bound is stated. `lexer.Checkpoints` and `State.Equal` have no meaning inside a branch region, which the editor path (G3, M5) will need.
- **Grounds:** sizing, so residual. M1a now carries the `.tpm` parser, the tables, the loader, positional scope, embedded tables, a branching lexer mode, five forest stages on a lattice, the fix-up and the mark. §8's order (forest stages before the lexer emits a branch) is right.
- **Remedy:** refinement sizes the forest stages as their own group with a cost measure, states a bound on live branches, and leaves checkpoints in branching mode to M5 by name.

### G16. RESIDUAL. §4.2: two sentences claim slightly more than their source

- "Files that branch cost 9 to 14% more": 1.09 is the whole perl.git aggregate; the forked files are 1.14 and `op/coreamp.t` 1.26.
- "Lifts the umbrella §4.2's stated limit for lexer-fixed sites": only for sites a declaration decides. Segmentation the lexer fixes by position stays fixed.

## My earlier rows

| Row | Status | Note |
|---|---|---|
| G1 (anti-goal 1 against §3's re-base) | **Stands** | Text unchanged in revision 4 |
| G2 (re-base and stop cover one positional loss) | **Stands, wider** | See G12 |
| G3 (guarded `require` in `BEGIN`) | **Changes** | §4.2 now has the answer: unknowable keeps both and is marked. §5.5's predicate is still unconditional; it should point there |
| G4 (position includes the package) | **Stands** | Now also the fix-up's concern: "the declaration in force at its position" must mean in that package |
| G5 (`<=>` is `ORDERING`) | **Stands** | Untouched |
| G6 (§4.3 tense) | **Stands** | Untouched |

## Others' rows revision 4 bears on (notes only; the raisers decide)

- **K5** (`Checkpoint`/`Resume` cannot express the pause): moot, nothing pauses.
- **A4** (what a `use` or `BEGIN` block is resolved from mid-lex): largely moot. The chart's tree exists before the fix-up, so the loader can read a `BEGIN` block as RD's `noteBeginEffects` does.
- **F2** (the lexer's default is the opposite of perl's): answered by the design, at the cost in G12.
- **F3 = D17** (an import with an unknown prototype): answered, keeps both and is marked.
- **A11 = D16** (infix words against the old anti-goal): moot, the anti-goal is replaced.
- **D3** (the bar does not measure the lexer change): changes form, the bar now needs a count of branch points decided, kept and marked.
- **K4 = A2, F4, K12 = F5**: untouched by revision 4.

## Promotions

None.

## Not checked

- `make test`, the ratchet, and the spike's runs: I read `report.md`, `step2.txt` and the head of `spike.diff`, and re-ran nothing.
- Perl's reading at any spike site; only the six toy constructs above.
- `foo (`, `-bar`, `foo *bar`, print handles and indirect objects under each declaration state.
- Whether marked sites or the flipped default cost any `oracle-exact` site (G12); no loader or fix-up exists.
- The other participants' round-3 and round-4 reports.
