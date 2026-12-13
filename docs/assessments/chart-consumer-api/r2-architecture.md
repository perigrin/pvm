# Round 2, participant A (architecture lens): chart-consumer-api

**Revision read.** I read the subject at `4e6aca8f`. The worktree's HEAD is `3a41beef`, which adds only `docs/assessments/chart-consumer-api/ledger.md`; `git diff --stat 4e6aca8f HEAD` touches nothing else, so the subject file is identical at both. I also read the diff `c1bdd2d9..4e6aca8f` and the ledger. I re-read the whole subject, not only the hunks that changed.

**Recommendation: modify.**

**Summary.** I release five of my round 1 blocking findings (A1, A3, A4, A6, A7), one partly overtaken by a new finding (A8). I still hold one, A2, in a narrowed form. I promote one residual (my own A10, renumbered A14), raise one new blocking finding (A15) and promote one of P's (P9). That leaves **4 blocking: A2, A14, A15 and P9.** Each needs about a sentence in the subject, or a ruling from perigrin.

**A note on bias.** I set the bars for A3, A4, A6 and A8. For each, I say below what else the fix would have had to change before I release it. A15 is a consequence of how A8 was answered: I asked for a grade, and the edit made it a gate at 0.

---

## Round 1 blocking findings

### A1 (§5.2a, imported subs ended at the end of the block): released

§5.2a now treats the two kinds of import separately:

- **Hints** (`$^H`, `%^H`) are lexical and end at the enclosing block.
- **Exported subs** are package globs, in force from the `use` onward and not ended by a block. They are resolved by M1a's branching and fix-up.

I re-ran the subject's own example on perl 5.42.0. `perl -MO=Deparse -e '{ use List::Util qw(max); } max 1,2'` prints `&max(1, 2)`, and with `max @l` it prints `&max(@l)`. That matches the claim, and the claim names its perl version.

**What else the fix had to change, and whether it did:**
- The "replaces the file-wide shortcut for subs" sentence is gone.
- §5.3's A row still reads "§5.2a's import tags, applied by the lexer in source order". That is now true of hint tags only, which is consistent. Hint scoping in `lex.Map` already restores at `}` (`internal/chart/lex/lex.go:179-185`), so "to the end of its enclosing block" matches the code it cites.

### A2 (lexer consults the loader at each `use`): held, narrowed, blocking

For subs this is fixed: the M1a line in the header now says branching and fix-up stand, and §5.2a says "the lexer does not consult the loader for them". For hints it is not fixed.

The subject says "the lexer applies a hint tag from the end of the `use` statement … exactly as `featuresAfter` applies `use feature 'signatures'` today". §9 leaves open "How the lexer gets a module's hint tags from the loader at a `use`".

`featuresAfter` is no precedent for this. It reads the statement's own text (`lex.go:497`) and never sees a loaded module. A module's hint tag exists only after the loader has read the module. The loader today builds the file's forest first and then resolves its `use` statements: "Load builds src's forest and resolves its `use` statements … Build(src).Load(dirs...)" (`internal/chart/load/load.go:71-75`). The forest is built through `lex.Map`.

So for `lex.Map` to apply a module's tag at the `use`, one of two things must happen:
- **Pause** the mapping to load the module. That is M1a's option A, superseded.
- **Map the file again** after loading.

M1a §4.2 excludes both in general: "Nothing is injected into the lexer's state mid-lex, and nothing is re-lexed." The header's M1a line keeps only "its mechanism for imported subs" and does not supersede that sentence for hints.

**The fix is one of two:**
- Apply hint tags where features already reach after the chart: `Stream.Features` into `resolve`, with `lex.Map` keeping "maybe" at an unread `use`, as it does today.
- Or name M1a §4.2's sentence as superseded for hints, and take that to perigrin, since he ruled "Adopt branching + fix-up" against exactly this choice.

### A3 ("Supersedes in part" incomplete): released

The list now names G1, G4, G5 and G6, the `infer` non-goal, the cache sentence and the M1a decision. G4 no longer appears as standing. The kept "Grading" paragraph and the new G1 now coexist without contradiction.

Leftovers, all residual (R1 below):
- "Nothing is cached by default only as far as §5.2a reads a module's hint tags" now supersedes nothing, because §5.2a's caching line was deleted.
- "its route (§5)" still reads as superseding §5's "What parses `.tpm`" paragraph, which the 2026-12-08 amendment amends.

### A4 (§5.4: "the rest stand"): released

§5.4 now says that A's refinement disposes of every open issue in both milestones, that none stands by default, and that issues measuring against RD's scope or handing work to M2 or M6 are re-scoped or cancelled with the reason recorded. That states what must become true and leaves the how to the milestone. I release it knowing that I set the bar and that this answers it by deferral.

What it had to change elsewhere: the M1a line in the header ("what it hands to M1b, M2 and M6, which become milestones A to C") now gives `bfb8`'s M2 and M6 hand-offs somewhere to go.

One edge, residual R3: "none stands by default" sits beside the header's "branching and fix-up stands". The fix-up issue `bed5` should be named as standing, so that A's refinement cannot cancel the mechanism the header keeps.

### A6 (G1's floor below the chart's own figure): released

G1 and §8 now set the floor at the chart's own `oracle-exact` at acceptance, 8,524 on today's baseline (`baseline.txt`: `oracle-exact-chart 8524`). It is no longer met before any work is done.

What it had to change elsewhere: the branching milestone's floor was relative (`bar-lost` per site against RD's scope). An absolute floor interacts with `bef8`, which grades a marked site "not exact". See R2.

### A7 (anti-goal cited a "note" §5.2 does not give): released

The anti-goal now reads "by `infer` other than by §5.2's rules (a declared fact, or a type error one reading has and another lacks, as ruled)". That matches §5.2 and the ruling "Type errors too". The change exposes the gap in P9 (promoted below), because §5.2's rules do not choose in one of their own cases.

### A8 (nothing grades `infer`'s choice against perl): released, overtaken by A15

G1 now grades the reading `infer` keeps at every multi-reading oracle site. That answers the finding as I raised it. How it answers it creates A15.

---

## New or promoted blocking findings

### A14 (promoted from my residual A10): §6's anti-goal "RD … compared against after this decision" contradicts the subject's own §5.3 and header

The subject now says in two places that RD comparisons continue past this decision:
- **§5.3, milestone C:** "The ratchet's RD subject and comparisons retired."
- **The header:** M1a's "RD-scope comparisons, which retire with RD".

Both mean the comparisons run until C. `make test` runs the RD differentials through A and B, for example `TestLoaderMatchesRDModuleFacts` in `internal/parse` and the `.tpm` differential. The ratchet's `rd` and `chart-rdscope` subjects also run until C.

So, read literally, the anti-goal fails every day from acceptance until C, by the subject's own plan. That is two parts that contradict, and a criterion that cannot pass.

In round 1 I called this wording. With C's row and the header line, it is now a contradiction inside the subject, which is why I promote it.

**The fix:** "no new comparison against RD; the existing ones retire at C".

### A15 (new): G1's gate on `infer`'s reading contradicts §5.2's accepted cost of "type errors too"

- **G1:** "`oracle-wrong` is 0 throughout, and it covers the reading `infer` keeps".
- **The anti-goal:** "`oracle-wrong` above 0 at any point".
- **§5.2:** "A genuine bug in the user's code can make `infer` prefer a reading perl would not take … This is accepted by ruling".

Wherever that accepted case falls on an oracle site, G1 fails and the anti-goal fires. The trade perigrin accepted therefore stops the milestone.

The exposure is wider than "a genuine bug". A type error that `infer` reports wrongly, through its own imprecision, rules out perl's reading in the same way. The oracle corpora (`perl.git t/`, T1) are full of deliberately odd code, and `infer` has never run on them.

**The fix** has to decide which way the conflict goes:
- grade `infer`'s pick in a reported bucket of its own, not in `oracle-wrong`;
- or say that a site where a type error chose against perl is a defect, which would narrow "Type errors too" and is perigrin's to rule.

The second option is how I raised A8 in round 1: a reported count, not a gate.

### P9 (promoted): when no reading survives and the tied readings disagree, there is no diagnostic

§5.2's "None left" case says only: "the analysis continues on the readings that tie, and the type errors are reported as they would be with one reading". It does not say what happens when the tied readings disagree on the analysis.

- G8 fires only when "the surviving readings disagree", and here none survive.
- So a site `infer` cannot settle passes without a diagnostic, against perigrin's "Report things we can't infer as a diagnostic".
- If `infer` keeps one of the tied readings, that is a choice not made by §5.2's rules, which the anti-goal as amended by A7 forbids.

**The fix:** the "none left" case applies the same rule as "more than one left": tied readings that disagree get a G8 diagnostic and the join type.

---

## The ledger's residual rows

I read every row. I promote **P9** (above) and my own **A10** (as A14). I promote no others:

| Rows | Why I do not promote |
|---|---|
| A5, A11, A12, A13 | A11 is answered. A12 is now partly placed by the header ("M6 … become milestones A to C"). The rest are refinement work. |
| A9 | Correctly routed to perigrin. It now interacts with A15: both ask whether a CST or a kept reading that differs from perl's is acceptable. |
| C5–C13 | How A is built, its sizing and its measurement. C12, more tests skipped between A and B, understates §5.3's stated regression, but the ruling "Move psc at A" accepts that regression. |
| P5–P7 | How A is built. P7 (the `indirect` and `bareword_filehandles` hints) bears on A2's fix: whichever layer applies hint tags must carry these too. |
| P8 | The claim that "§5.2a makes [it] a small residue" credits the import tags. Chalk's largest kind (812 sites, `Class->new`) is decided by whether a sub exists, which is a declaration settled through `resolve`, not by an import tag. The sentence is mis-attributed and unmeasured. Its only role is to justify the "no extra note" call, and §5.2a already measures the width at A's start. I would reword it to "expected small; measured at A's start". I defer to P on promoting it. |
| P10 | perigrin's call, correctly routed. |

---

## New residuals

- **R1 (header).** The "Nothing is cached … only as far as §5.2a reads a module's hint tags" clause now supersedes nothing. "its route (§5)" should read "§5's milestone table", so that "What parses `.tpm`" and its accepted amendment are not swept in.
- **R2 (G1).** G1 does not say whether a multi-reading site graded by `infer`'s pick counts toward `oracle-exact`. If it does not, `bef8`'s rule that a marked site is "not exact" can put the absolute 8,524 floor out of reach by design. A's refinement needs the answer.
- **R3 (§5.4).** Name the fix-up issue (`bed5`) as standing, so that "none stands by default" cannot cancel the mechanism the header keeps.
- **R4 (§5.1 against §8).** §5.1 still says the editor keeps a CST between keystrokes and that incremental reparse "reuses one". After the C1 edit, the editor's diff compares parses, not CSTs, and a reparse would reuse the chart, not `infer`'s record. §8's case for two types, "the CST's ability to outlive its forest", now rests only on keeping the previous analysis. The reasoning still holds, but the sentence in §5.1 is stale.

---

## What I did not re-examine

- §2's tables and the evidence file, which are C's.
- §5.1's API shape.
- The `make test` RD differentials, which I named from round 1's reading rather than re-listing.
- The cancelled `01a24dbb-*` issues still listed as blockers.
- Whether `featuresAfter` covers every hint P7 names.

I ran no tests. The only perl I ran was the two Deparse one-liners in A1, on perl 5.42.0.
