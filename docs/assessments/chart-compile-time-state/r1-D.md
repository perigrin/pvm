**Recommendation: modify** — revision c47575d4

Participant D (direction, the skeptic), round 1. Read: the amendment and the design it amends at c47575d4; rulings.md (entries 412 to 425); `internal/chart/load` at c47575d4 (`begin.go`'s `stmtReader.statement`, `expression`, `mayDefine`; `exports.go`; `forest.go`); PRs #780, #781 (merged) and #783 (open, eb32); issue eb47's body (`docs/assessments/chart-consumer-api/chain/issues.json`); chalk b425f55 `lib/Chalk/MOP.pm`, `lib/Chalk/MOP/Class.pm` and where `symbols_unknown` is filled (`lib/Chalk/IR/Analysis.pm`, `declare_symbols`). I did not see the review-gate records for eadc, eb21 or eb32, so I take §1.3's table on the subject's word.

## The case against, in one paragraph

The loader does not state wrong facts because it keeps records instead of a state. It states them because its statement reader **allows by default**. `stmtReader.statement` passes any statement kind it does not list to `mayDefine`, and `mayDefine` is a **denylist** of three patterns, then two more (`a string eval`, `a do FILE`, `a computed glob`, `a require not its statement's own`, `an import not its statement's own`). Anything else returns `""` and is passed over silently. Most of §1.3's rows are statements that fell through this way. The amendment's §3.2 replaces this with another enumerated list of five things that "write unknown". It does not decide what happens to an effect the evaluator does not *recognise as an effect*, and that is the failure mode. The cheap fix is to flip the default: any statement run at compile time that the reader does not classify as effect-free is a gap. That fix needs no state model. It fits in eb47, whose title already says "give every undetectable fact a loader-gap diagnostic". The state model has merits of its own (D6), but the amendment does not justify it with the argument it gives, and as written it would not deliver the property it claims.

## Findings

### D1 — blocking — §1.2, §1.3: the diagnosis names the wrong cause

**Claim.** "Each piece is a record of what the loader's scanner recognised, not a model of the state perl changes. A route the scanner does not recognise changes nothing, so it produces neither a fact nor a gap." §1.3: every blocking finding "has this one shape".

**What the code shows.** The second sentence is true, but it is a property of the reader's default, not of how the result is stored. `statement` returns `nil, "", -1` for an unlisted kind unless `mayDefine` matches. `expression` does the same for an unlisted head. A record-keeping loader with a default of "gap" would have produced a gap on most of §1.3's rows. A state-keeping loader with today's default would still produce nothing on them. Storage and default are independent of each other.

**Not every row is an unmodelled route at all:**
- eb21's `my ($c,$flag)=@_; if ($flag eq '-s')` → "say **on**" is a route the loader *did* model and evaluated wrongly.
- eb32's `*a1 = *nosuch` → "`M::a1` defined" is the same.

Those are evaluator bugs. A state model has more evaluator, so it gives more surface for them, not less (§3.1: entries "built up through statements the loader evaluates"). eb21's Moose.tpm row is the declared-versus-seeded question, and perigrin already ruled it ("Gap until RD retires").

**Consequence if it ships.** A's refinement builds a restructuring issue aimed at the wrong lever. The reviews then keep finding the same class of finding: a statement shape the new evaluator does not list, landing as "nothing".

### D2 — blocking — §2 approach 2, §3.2: "unknown by default" is asserted, not specified

**Claim.** §2: "A route the loader does not model then lands as unknown by default instead of as nothing." §3.2: "Every `BEGIN`-time effect the loader evaluates is a write… An effect the loader cannot evaluate writes unknown", followed by five listed kinds.

**The problem.** A route the loader does not model is one it does not *see* as an effect. It never reaches the "cannot evaluate" branch, so §3.2's list cannot catch it. §3.2 has exactly the shape of today's `mayDefine`. For "unknown by default" to hold, the decision must say that the classifier is an **allowlist**: every statement run at compile time (a `BEGIN` body, a loaded module's top level, an `import` and the helpers it calls) is either classified effect-free, or evaluated, or writes unknown. Once that rule is stated, it is the whole of the benefit, and it holds on today's records as well as on a state.

**Its cost is unmeasured.** Any method call at a module's top level could define subs: `__PACKAGE__->mk_accessors(...)`, Moo's `has`, `->meta->add_method`. An allowlist makes each such call an unboundable write, which means the whole stash is unknown. For those modules that is today's module-wide `Dynamic` under another name. §6's first bullet half-asks this. The answer decides whether per-entry granularity is worth building, so it belongs before acceptance, not after.

**Consequence if it ships.** The amendment's central goal ("every entry it read was written by an effect the loader evaluated or by a `.tpm`") is not enforced by anything it decides. The anti-goal "an entry treated as known that no evaluated effect … wrote" stays reachable through any statement the evaluator does not list.

### D3 — blocking — §3.1 against §6: absent or unknown for what a `.tpm` does not declare

**§3.1:** "a `.tpm` that declares nothing about an entry is not a statement that the entry is empty. That is perigrin's 'Gap until RD retires (Recommended)' applied generally."

**§6:** "Under §3.1 those names are absent, not unknown: the `.tpm` did not declare them."

These two say opposite things about §3.1. By §3.1's own principle, a `Carp::caller_info` the `.tpm` does not declare is unknown. §6 says §3.1 makes it absent. This is the default semantics of the whole state (what an unwritten entry means), and the subject contradicts itself on it. Whichever is meant, the other has to go. If the answer is "unknown", §6's scope question (every qualified name in a `.tpm` module's package becomes a gap) is decided by §3.1 and is not open.

### D4 — blocking — §2: the cheaper moves are not weighed

§2 offers keep-and-patch, model-the-state, or ask perl. It omits the two moves that address the failure mode directly and cost much less:

1. **Default-gap in the reader (D2's allowlist), folded into eb47.** eb47 already owns "give every undetectable fact a loader-gap diagnostic at its use", and it lists the gaps by enumeration too. Changing it to "every compile-time statement not classified is a gap" is a rule plus a test, not a restructuring.
2. **A loader-versus-perl differential over T1 and chalk.** For each `use`, compare the loader's facts (defined subs per package, exports with prototypes, hints in force) with perl 5.42.0's stash and `%^H`, read by a test-side dump. This finds unmodelled routes mechanically, over the inputs the rulings say matter, instead of by adversarial review. It does not breach "nothing is run": that ruling governs the loader, and the ratchet's oracle already runs perl over the same corpora. A already has "Measure whether a loader gap A cannot close costs an oracle site". That issue measures at the reading level, after `resolve`. A differential at the fact level would catch a wrong fact that has not yet cost a site.

Either move alone answers §1.3 better than a restructuring that keeps an enumerated "cannot evaluate" list. I recommend modify partly because of them, which makes this finding blocking.

**Consequence if it ships.** A pays for a restructuring issue ahead of eb47 for a benefit that the cheaper moves deliver. A has 7 of 44 issues done, is due 2027-01-29, and has G7 already projected at 99.1 to 113.2 ms (rulings 422).

### D5 — residual — §2.1: the chalk analogy is mostly decorative

§2.1 is honest that chalk fills its MOP from what perl compiled. That point carries more weight than the section gives it. Chalk's `symbols_unknown` comes from `declare_symbols($table, $unknown)`, called from `Chalk::IR::Analysis` with what perl's real stash held ("the toolchain made them before the program compiled"). Chalk's unknowns are **observed**. The loader's unknowns would be **predicted**, by an evaluator that has to know it failed. That self-knowledge is the hard part, and chalk offers no model for it.

One chalk property does carry over and is worth naming: `has_symbol` returns `undef` (nothing claimed) when no table was given at all. Silence is unknown, not absent. That is D2's default, and it is the part to borrow. The seal is already §5.2a's "a string `eval` at run time brings nothing". Taking the shape, not the code, is right; the shape that matters is the default.

### D6 — residual — §1.3 last paragraph, §3.1: what the state model does buy

**This is the honest case for the amendment.** It has real evidence, but not the evidence §1.3 leads with:
- **Per package, not per module.** eb32's `N::f2` row is caused by facts being module-scoped and `Dynamic` being emitted only for a direct `use`. One state per load fixes that structurally.
- **Precision of gaps.** The module-wide `Dynamic` "standing in for a more specific gap" twice. A gap that names its stash and its entry can be attributed to the oracle sites it costs. That is what the "loader gap costs an oracle site" stop issue needs.
- **Declared versus seeded**, generalising "Gap until RD retires".

These justify a per-package keyed state with provenance. They do not need a rewrite of eadc's and eb21's merged code before eb47. eb47 is the issue that adds the most new writers, so it can introduce the state for its own writes and move the existing ones beside them.

### D7 — residual — §4: timing and the "no test changes" criterion

A separate pure-restructuring issue before eb47 moves about 5,300 lines across `internal/chart/load`, two merged PRs and one in its third review round (#783). Its gate is "no existing test changes result". The gate is cheap to meet and weak as evidence: the §1.3 routes were exactly the ones no test pinned. §4's regression corpus helps, but only if it lands in the same issue, *before* the move.

**Recommendation on order:**
1. Let eb32 finish as scoped.
2. Put D2's allowlist default and D4's differential into eb47's front.
3. Introduce the per-package state there or after A, measured by the differential's findings.

G7: "no extra cost is expected" is unmeasured, and G7 already sits at the bound. Say that a G7 overrun traced to this change is a stop, as §4's risk bullet does for tests.

### D8 — residual — direction axis: what actually cuts review rounds

What makes agent-delivered loader work converge is a done-condition that is mechanical and bounded. The rulings give one: "Detect more" until no gap costs an oracle site, which is bounded by the corpora. The reviews found routes on constructed inputs, which are unbounded. A state model does not stop a reviewer from constructing the next route the evaluator misreads.

What would cut rounds is a rule like this: a review finding on a constructed input that lands as a **gap** is residual, and one that lands as a **wrong fact** is blocking. With an allowlist default, a constructed input lands as a gap unless the evaluator *misreads* it, so wrong facts become rare and each one is a real bug. That makes the agent's review loop converge. A large mid-milestone restructuring, gated by tests that did not pin the failures, makes it converge less.

### D9 — residual — §3.5 against §5, and §6's widening scope

§3.5 says the amendment does not change what the loader detects. §5's second goal requires the three open gaps (`no M`'s `unimport`, a same-file `%INC` package's hints, `*M'import`) to give perl's fact or a gap. Today they give neither, so detection does change. Say "detection changes only where §5's goals require it".

§6's `.tpm` completeness question is a design question about `.tpm`'s meaning, not about the loader's state. Once D3 is settled it either falls out or needs its own ruling. It should not ride on this amendment.

## What would move me to accept

1. §3.2 states the allowlist default: every compile-time statement not classified effect-free, and not evaluated, writes unknown. §1.2 and §1.3 attribute the failures to the default, and treat the evaluator-bug rows (`$flag`, `*nosuch`) as such.
2. §3.1 and §6 agree on what an undeclared `.tpm` entry is.
3. §2 weighs the default-gap rule and the loader-versus-perl differential, and either adopts them or says why the state is still needed. D6's reasons would serve.
4. §4 folds the restructuring into eb47 rather than adding a pure-refactor issue ahead of it, or says why a separate issue is cheaper. It also puts the regression corpus and the differential before the move.
