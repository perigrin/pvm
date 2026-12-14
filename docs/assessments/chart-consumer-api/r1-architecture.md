# Round 1, participant A (architecture lens): chart-consumer-api

**Revision read:** `docs/plans/2026-12-13-chart-consumer-api-design.md` at `c1bdd2d9` (branch `docs/chart-consumer-api`). The rulings were read from `origin/docs/rulings-import-tags` (`219e5f40`, a superset of origin/pu `f4ed9662`). I also read the accepted umbrella `2026-12-06-chart-replaces-rd-design.md`, the accepted M1a decision `2026-12-06-chart-m1a-declarations-design.md` and its two 2026-12-08 amendments (headers only), and the open chain (`git zhi milestone show chart-m1a-branching`, `git zhi issue list --format json` as `agent:assess-a`). The governing design `2026-10-30-chart-parser-v2-design.md` is not in the tree (M1a §7 says so too), so I could not check against it.

**Recommendation: modify.** The direction holds: every 2026-12-13 ruling is quoted verbatim and applied as worded, and I found no misquote. What fails is the bookkeeping against the decisions in force. §5.2a brings back a mechanism that M1a superseded, and it gets perl's scoping of imported subs wrong. "Supersedes in part" leaves out at least five things the subject changes, and it says G4 stands although §3 changes it. §5.4's "the rest stand" is false for the branching milestone. G1's floor is lower than the floor the branching milestone has to hold. One anti-goal contradicts §5.2 as written.

**Blocking: 7 (A1, A2, A3, A4, A6, A7, A8). Residual: 6.**

---

## Findings

### A1. Blocking. §5.2a: imported subs are scoped to the end of the lexical scope, but perl does not scope them that way

**What the subject says.** "The lexer applies the tags at the `use`, in source order … from the end of that statement to the end of its scope … for subs as well as features (my call: the same tag answers both)."

**What perl 5.42.0 does.** Features are lexical hints, so they do end at the scope's end. An exported sub is a glob assignment into the package, so it outlives the block. I observed this on perl 5.42.0:

```
perl -e '{ use List::Util "max"; } my @l=(1,3); print((max @l), "\n");'   # prints 3: max is still a list op
perl -e '{ use feature "say"; } say "x";'                                 # syntax error: say ended at }
```

**The consequence if it ships.** After the block, the tag would say that `max` is undeclared. `resolve` removes "readings a declaration, import or feature excludes" (§8), and the branching fix-up decides a branch point from the declaration in force. Either one would then drop perl's reading at `max @l`. That breaks the binding ruling that "perl's parse must be among the readings" (the subject's own §7), and it shows up as `oracle-wrong` > 0. M1a §5.5 already places sub imports correctly (positional, by package). This "my call" would undo that. The claim also names no perl version, which §7 requires.

**The fix.** Split the tag. Hint calls (feature, strict, warnings, and hint-set `%^H` keys) last to the end of the scope. Exported subs keep M1a §5.5's positional, per-package rule.

### A2. Blocking. §5.2a and §9: "the lexer applies the tags at the `use`" brings back the option M1a superseded, and M1a is not named

M1a §4.2 recorded "A. Pause at each compile-time import" as "Ruled first … and superseded". perigrin chose "Adopt branching + fix-up (Recommended)" instead. The rulings say this "supersedes 'Keep A (pause at each use)' and ruling A". M1a §4.2 ends: "Nothing is injected into the lexer's state mid-lex, and nothing is re-lexed." The open `chart-m1a-branching` milestone repeats that sentence as a criterion.

The subject asks the lexer to apply tags at each `use` for subs too. §9 then leaves to the builder "How the lexer reaches the loader at each `use` (whether `load.Load` is called per statement or restructured)". That is option A again: the lexer consults the loader at each statement.

- **Features.** Today they are applied in `internal/chart/lex` (`featuresAfter`, `lex.go:497`), after `internal/lexer` has run. Tagging could feed that step, or `resolve`, without pausing anything.
- **Subs.** Sub segmentation is what M1a's branch-and-fix-up exists to decide. Neither "Supersedes in part" nor §5.4 says the fix-up is replaced.
- **The source of the wording.** "The lexer applies them from the `use` onward" in the import-tags ruling entry is the orchestrator's gloss. perigrin's words are "We don't need to run the code to tag whether feature->import('signatures') was called in the compiling scope". The gloss does not override "Adopt branching + fix-up".

**The consequence if it ships.** A's refinement inherits two mechanisms that contradict each other, and the branching criterion "nothing is injected mid-lex" is written against one of them.

**The fix.** Say that a tag reaches lexing the way M1a decides: features through `lex.Map`/`resolve`, and subs through the fix-up. Delete the §9 bullet. Or, if the subject really means to replace the fix-up, name M1a §4.2 as superseded and take it to perigrin.

### A3. Blocking. Header: "Supersedes in part" leaves out things the subject changes, and contradicts §3 on G4

- **G4.** The header says "G2, G3, G4 and G7" stand. §3 G4 changes it: "the alarm moves from 5× RD's time to 5× the chart's time at the cut-over". The two parts contradict.
- **G6.** It is rewritten as "`internal/parse` holds no parser … `lower` is deleted", which is a different row from the accepted one (".tpm files are read by the .tpm parser"). The header does not list it.
- **The accepted §7 non-goal "Rewriting `infer` beyond what reading the chart's tree requires".** The subject rewrites `infer`, dissolves `lower` into it and adds type-error filtering. The non-goal is contradicted but not superseded.
- **The accepted §4.2 sentence "Nothing is cached by default; a cache is a performance question, raised only if module loading is too slow".** The header keeps it, since it falls under "§4.2's 'Two kinds of fact' onward". So do M1a §5.4 ("Nothing is cached") and M1a §6's non-goal "Caching module facts". §5.2a says: "A module is tagged once per run and cached." `load.Load` reads each module once per session today (`session.read`, `load.go:93`). A per-run cache across files is new, it has no ruling, and the branching milestone's conventions send "a cache" to perigrin.
- **"Replaces its route (§5)".** Read literally, this also supersedes §5's "What parses `.tpm`" paragraph, which the accepted `2026-12-08-chart-m1a-tpm-grammar-amendment.md` amends. The subject does not mean that. It should say "§5's milestone table".
- **The M1a decision is not named at all.** The subject changes M1a's §3 bar, whose floor is measured against RD's scope (A4, A6). It drops M2 and M6, to which M1a hands work: §6 "Choosing one reading (M2)", the marked sites "handed to M2", and `parse-calls-m6.txt`. It also overrides M1a §4.2 (A2). Each of these needs a line in "Supersedes in part", with M1a beside the umbrella.

**The consequence if it ships.** The subject's own "Supersedes in part" line is the record of what still binds. As written it leaves G4, G6, the infer non-goal, the cache rule and M1a's bar in force alongside text that contradicts each of them. Refinement and review will judge against the wrong one.

### A4. Blocking. §5.4: "The rest stand" is false for chart-m1a-branching

The milestone has 14 issues: 1 done (the census, `01a24d84-be2e`) and 13 pending, which matches the subject's count. The subject re-scopes only `bf39` and "the `chart-rdscope` row". These others cannot stand as written:

- **The milestone's resolution and its first five criteria** require `oracle-bar-lost 0`, which is "`bar-lost 0` per site against RD's scope in one run". That needs RD running to supply the scope (`chart-rdscope`). The subject's anti-goal says "RD … compared against after this decision".
- **`01a24d84-bf77`** takes a verdict reading "against 100d59c8 and the declarations floor". The floor is `bar-linear.txt`, which includes the RD-scope and `rd` grades, and the criterion requires `bar-lost`.
- **`01a24d84-bfb8`** closes "M1a as a whole … and hand the marked sites to M2". Its criteria include "The milestone body records the marked sites handed to M2", plus "chart-m1a-declarations' Records still carry the M6 hand-off (`parse-calls-m6.txt`)". Under the subject's route, M2 and M6 do not exist.
- **`01a24d84-bef8`** says "M2 still owns choosing a reading and the marked default's form; M1b's `lower` meets both readings". The subject rules both out: `infer` chooses, and `lower` is deleted. The subject turns bef8 into "a mark on the API" but leaves this text in place.
- **`01a24d84-bed5`** (the fix-up) depends on A2: if §5.2a's lexer tagging stands, the fix-up's role changes.

**The consequence if it ships.** Executing the chain as left would either run RD comparisons that the subject forbids, or block on criteria and hand-offs to milestones that no longer exist.

### A5. Residual. §5.4: chart-perly-w4-followups gets one line, but it holds 13 pending issues

The subject disposes only of `01a2678e` ("unaffected"). The other twelve issues are:

- seven `01a21f97-*` issues;
- `01a21f98-a8bf`;
- `01a25e59-de05` (glob) and `01a25e59-df28` (continue). Each has the criterion "RD's lexer and parser tests pass" (`go test ./internal/lexer/ ./internal/parse/`).
- `01a25e81-b865` (`CORE::`);
- `01a2612a-1aa9`, which reads `use subs` in the loader. That is a sub-import declaration of exactly the kind §5.2a's tagging covers, and its criterion runs "the RD differential".

`01a2678e` (K12) being "unaffected" is doubtful. A library operator is turned on by hint keys that its `import` sets. §5.2a tags those hint calls, `->unimport` included, and applies them "to the end of its scope". That is K12's ruled behaviour ("`no` is a positional off", "} isn't the only scope end"). Either A delivers K12 or two mechanisms are built. Each issue needs a disposition, even a one-line one.

### A6. Blocking. §3 G1: the 8,345 floor is below what the branching milestone must hold, and it allows a regression

The committed baseline has `oracle-exact-chart 8524`, `oracle-exact-chart-rdscope 8524` and `oracle-exact-rd 8345`. `bar-linear.txt` records 8,524 as "The floor chart-m1a-branching must not lower". That floor comes from perigrin's "Two milestones, one decision" and the "Strict bar" ruling.

The subject's G1 says chart `oracle-exact` "does not fall below 8,345 … at the cut-over, and does not fall afterwards". That allows a loss of 179 exact sites during A and B, including from §5.2a's new lexer behaviour. It contradicts the intent the header keeps ("nothing that matters gets worse") and M1a's floor, and M1a is not named as superseded (A3).

**The fix.** The floor is the chart's own recorded figure at the decision's base (8,524, or the branching milestone's re-baseline), and it does not fall at any point. That needs no RD comparison.

### A7. Blocking. §6 anti-goal and §5.2: a choice made by "type errors too" is silent, and the anti-goal forbids exactly that

- **The anti-goal:** "A reading chosen silently where the choice changes the analysis: … by `infer` without a G8 diagnostic or §5.2's note."
- **§5.2:** "This is accepted by ruling, with no extra note (my call …)."

So "§5.2's note" does not exist. Consider a reading ruled out because it alone produces a type error. Its analysis differs from the survivor's, since one has a type error and the other has none. That choice therefore "changes the analysis", it is made by `infer`, and no diagnostic is emitted. The anti-goal fails on behaviour the subject designs in.

perigrin ruled "Type errors too". He did not rule "silently": the silence is the orchestrator's call. Either remove the "note" clause from the anti-goal and state the exception, or keep a note. Either way, it should go back to perigrin, who was offered the trade as "a bug in the user's code is reported rather than steering the parse".

### A8. Blocking. §3 and the header: no row grades the reading `psc` acts on against perl, and the kept "Grading" paragraph loses its subject

The header keeps the accepted §4.2 "onward" text, which includes **Grading**: "An assumed site is graded in its own bucket, reported with how many disagree with perl". Under option 1 that graded the chart's choice. The subject moves the choice to `infer`.

G1's `oracle-exact` and `oracle-wrong` grade the forest. In the branching chain, a marked site is "not exact and not wrong". Nothing compares `infer`'s pick, or the CST it produces (§8), with perl's parse. So the cost §5.2 accepts ("a genuine bug … can make `infer` prefer a reading perl would not take") is asserted to be "a small residue" but is never measured. G5 only catches it where a golden happens to cover the site.

With "perl as the arbiter" as the direction, the reading that `psc` analyses needs an oracle row. One way: count the sites where `infer`'s kept reading differs from perl's, reported per population. Otherwise the kept Grading text has no referent.

### A9. Residual, for perigrin. "Type errors too" plus §8's "infer's choices produce the CST" against the 2026-11-28 ruling on the CST

That ruling (in `rulings.md`, "what a difference from RD or V1 means") says: "Even the CST differing isn't bad as long as our CST is more accurate to the actual source." A CST built from a reading that a type error chose, where perl took the other reading, is less accurate to the source. That is the case the ruling excludes.

The later "Type errors too" ruling was offered with that trade spelled out, so it likely governs. The subject should still name the earlier ruling and record that the later one narrows it. One alternative: the CST marks a node settled by a type error, which costs little and keeps the CST honest.

### A10. Residual. §6 anti-goal "RD … compared against after this decision" against differentials that stay until C

`make test` still runs RD differentials, and A and B keep them:

- `TestLoaderMatchesRDModuleFacts`, in `internal/parse`;
- the `.tpm` differential;
- the `builtin::` copy check ("Chart copy until RD goes");
- `derive.go` ("Accept copy until RD goes").

Read literally, the anti-goal fails from the day the decision is accepted. §8's note on goldens shows the intent is "no new comparison". The sentence should say that, and name C as the point where the existing ones retire.

### A11. Residual. §5.2a misstates what it replaces

It "replaces the file-wide imports shortcut (perigrin, earlier: 'File-wide for now')". M1a §5.5 already lifted that shortcut for where a fact starts ("Lift file-wide: positional (Recommended)"). What remains file-wide is only where a library operator ends, which is K12 (`01a2678e`). The sentence should say what is actually still file-wide.

### A12. Residual. M6's inherited obligations have no named home in C

These were ruled "until M6" or "until RD goes":

- the lexer's five hand-kept tables ("List until M6", with the feature.tpm direction);
- `parse-calls-m6.txt`;
- the `builtin::` copy;
- `derive.go`.

The subject keeps the anti-goal "A hand-kept builtin or operator table surviving next to `CORE.tpm`". C's description covers only "RD's helpers moved out … parser deleted". Unless C is named as M6's heir for these, the anti-goal fails at C's close.

### A13. Residual. §3 G5 drops the accepted G5's "recorded skips … re-judged against perl in M6"

A re-keys the refusal codes. Nothing says that RD's recorded skips in the conformance corpus are re-judged against perl. It needs a home, in A or C.

---

## What I did not examine

- The governing design `2026-10-30-chart-parser-v2-design.md`, which is not in the tree.
- The M1a assessment directories (`docs/assessments/chart-m1a-*`), beyond the decision text and the chain.
- The evidence file `evidence-multi-reading-sites.md`, and the §2 code-reader table. Those are the codebase lens's.
- Whether `featuresAfter`'s "every feature maybe on" claim is exact.
- The cancelled `01a24dbb-*` issues still listed in `bed5`'s and `bf39`'s `blocked_by`. Their state was not in the issue list's output.
- §5.1's API shape against the forest's internals.
- Any test runs. The only command I ran against perl was the two one-liners in A1, on perl 5.42.0.
