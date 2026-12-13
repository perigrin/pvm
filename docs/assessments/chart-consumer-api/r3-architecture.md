# Round 3, participant A (architecture lens): chart-consumer-api

**What I read.** The subject at `43449354`. The branch head is `8de941e7`, which adds only the ledger: `git diff --stat 43449354 HEAD` touches nothing but `ledger.md`. I also read the diff `4e6aca8f..43449354`, the ledger's Round 2 section, and the three new rulings on `origin/docs/rulings-assess-r2` (perigrin/pvm#773). I re-read the whole subject, not only the hunks that changed.

**Recommendation: modify.**

**In short.** I release A14, A15 and P9. I still hold A2, but only on one stale §9 bullet. I raise one new blocking finding, A17: a false claim about `use v5.36`. I promote F5. That makes **3 blocking findings (A2, A17, F5)**, and each is fixed by a single sentence.

**A note on bias.** I set the bars for A14, A15 and P9, so I am inclined to find them met. For each one, I first say what else the fix would have had to change.

---

## My blocking findings

### A2 (hint tags applied by the lexer): held, narrowed to §9, blocking

**What the fix had to change:**
- §5.2a's mechanism;
- §5.3's A row;
- §9's bullet on how the lexer reaches the loader;
- any other sentence saying the lexer applies a module's tags.

**What landed.**
- **§5.2a now matches M1a.** "The lexer marks a hint it cannot read as 'maybe', as `featuresAfter` does today; after loading, the module's hint tags settle each 'maybe' in `resolve` … Nothing is injected into the lexer mid-lex and nothing is re-lexed (M1a §4.2)."
- **§5.3 A changed with it.** It now reads "§5.2a's import tags, settling hints in `resolve`".

**What still contradicts it.** §9 (line 206) still leaves to the builder "How the lexer gets a module's hint tags from the loader at a `use`". That is the superseded mechanism, now presented as an open choice. It contradicts §5.2a. A builder who follows §9 literally would build M1a's option A.

**Fix.** Delete the bullet, or reword it as "How `resolve` receives a module's hint tags after loading."

### A14 (the anti-goal on comparing against RD): released

**What the fix had to change:** the anti-goal, and anything else that quotes the old wording.

**What landed.** The anti-goal now reads "RD extended or adapted after this decision, or a new comparison against it added. The existing RD comparisons … retire at C". That agrees with §5.3 C and with the header line on M1a.

**Leftover.** §8's goldens bullet still quotes the old wording: "they do not breach 'RD compared against'". Its meaning still holds, because goldens are not a new comparison. Residual R5.

### A15 (the gate on `infer`'s choice): released

perigrin's ruling, "Keep, report the misses", decides this. It is his to make.

**What the fix had to change:**
- G1;
- the anti-goal on `oracle-wrong`;
- §5.2's cost paragraph;
- §5.3, so that some milestone delivers the grading.

**What landed:**
- G1 is now "over the forest".
- The new G1a grades `infer`'s picks from milestone A and reports the misses without gating on them.
- The anti-goal now reads "over the forest".
- §5.2 gives the measured size (2,275 sites) and cites the ruling.
- §5.3 lists G1 and G1a under A.

The ruling's words match the PR text verbatim. I found nothing the edit broke.

### P9 (promoted by me; ties when every reading is ruled out): released

**What the fix had to change:** the "none left" case, and §8's "A node whose readings all fail is a diagnostic".

**What landed.** "None left" now treats the tied readings as survivors, so the "more than one left" rule applies: G8 fires when they disagree, and they are joined. §8's bullet is consistent with that: a node is never silent, because its type errors are reported, and G8 fires when the tied readings disagree.

---

## New and promoted blocking findings

### A17 (new): §5.2a misstates which `use VERSION` imports the builtin bundle

§5.2a lists, as a lexical export: "the builtin bundle `use v5.36` and later import".

That is false. I checked on perl 5.42.0:

```
perl -e 'use v5.36; print true ? "t\n" : "f\n";'
# Bareword "true" not allowed while "strict subs" in use
perl -e 'use v5.40; print true ? "t\n" : "f\n";'
# t
```

The builtin version bundle starts at `use v5.40`. The claim also names no perl version, which §7 requires.

**Consequence if it ships.** The loader would declare `true`, `false` and the rest after `use v5.36`. `resolve`, or the fix-up, would then drop perl's reading at sites where perl 5.42.0 sees an undeclared bareword. That is `oracle-wrong` over the forest, the exact thing G1 forbids.

**Fix.** Write "`use v5.40` and later (observed on 5.42.0)".

### F5 (promoted from the ledger): §5.1's interface gives each node one rule and one list of children

§5.1 says every node gives:
- "its **symbol** and **rule**";
- "its **children** as a flat list";
- "its **readings**: … one or more for an SPPF node. A reading is a rule and its children".

An SPPF node with several readings therefore has one rule and one list of children per reading, yet the interface also promises a single "rule" and "children" for the node. Built literally, the SPPF type must return one reading's rule and children: the first one, or one picked by some order. That is a choice made by order, which the anti-goal forbids. It also undercuts perigrin's "The SPPF and the CST should have the same interface/API", because the shared methods would mean different things on the two types.

This is the decision's main deliverable, and the contradiction sits in the text that states it. So by the brief's test it is blocking, not a matter of implementation.

**Fix, one sentence.** A node gives symbol, span, identity, marks and readings; rule and children belong to a reading. On a CST node, the single reading's rule and children can be read directly.

---

## Residual rows in the ledger

I read every row. I promote only **F5**. I reopen **R2**, but as a residual.

**R2, reopened.** The ledger says R2 was "answered by the G1/G1a split". The split actually sharpens it.

- `infer`'s pick no longer counts toward `oracle-exact`.
- The branching fix-up, which the header says "stands", marks sites that no declaration can decide.
- `bef8` keeps both branches at such a site and grades it "not exact".
- G1's floor is absolute: 8,524, measured at acceptance on the linear stream, before the fix-up lands.

So any site that is exact today and becomes marked lowers `oracle-exact` below the floor, by design.

How many sites that is has not been measured. The census found 11 "unknown" points out of 275, and none in chalk. That is why I leave it residual: I cannot show that the criterion cannot pass.

**Recommendation for A's refinement.** Re-base the floor only for sites the fix-up marks, each one listed. This is M1a's run-time-`require` re-base rule applied again.

**The other rows:**
- **R1 and N2** (the stale caching clause, still on line 8) and **F6** (the header points to merged PRs, and #773 is not cited) are wording.
- **R3** (name `bed5` as standing), **R4** (§5.1's "incremental reparse reuses one" CST is still stale) and **R-P15** belong to refinement.
- **F3** (G3 is gated at B, while incremental reparse comes after C) matters only if G3 fails. The accepted design measured a full parse at about 42 ms, within the p50 budget. Residual.

---

## New residuals

- **R5.** §8's goldens bullet still quotes the anti-goal's old wording, "RD compared against".
- **R6.** "Those keep both readings and reach `infer`" (§5.2a's "maybe" bullet) is not true of `isa` today. `lex.Map` reads `isa` only when the feature is on, so where a module may turn `isa` on, the chart refuses what perl accepts (`internal/chart/lex/lex.go:193-195`, a recorded `shortcut:`). Settling "maybe" in `resolve` cannot help a reading that `lex.Map` never emits. A's refinement should lift that shortcut, or §5.2a should name it as a known limit.
- **R7.** §8 no longer gives a reason for two types. The bullet "the CST's ability to outlive its forest" was replaced by the CST-accuracy ruling, while §5.1 still gives the outliving as the reason. The choice of two types stands on perigrin's "3" in any case, so this is wording.

---

## What I did not re-examine

- §2's tables and the evidence file, which belong to C's lens.
- The perl claims P's lens covers, other than `use VERSION` and the `max` export, which I re-ran on 5.42.0.
- Whether the census's 11 unknown points fall on oracle sites (R2).
- §5.3's editor path beyond its wording.

I ran no tests.
