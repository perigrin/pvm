**Recommendation: modify** — revision 104d1300

Participant D (direction), round 2. Read:
- revision 3 at 104d1300, and its diff from c47575d4;
- perigrin's ruling "The amendment's direction after round 1" (the last entry in rulings.md, "Rule now, model later (Recommended)");
- `internal/chart/load/hints.go` at origin/pu c6909bfa (`hintsOf`, `tagger.gap`).

The direction is now ruled, and revision 3 states the ruling correctly: the rule now, open/closed per package, folded into eb47, `Dynamic`/`Opaque` kept until C. I argue no other direction. One new blocking finding remains, and it is a one-sentence fix.

## Round-1 findings

**D1 — released.** §1.2 now names the cause: "A statement it does not recognise is skipped… That makes it a deny-list: unrecognised code is assumed to be harmless." §1.3 separates the evaluator bugs from it: "**Statements the reader recognised but evaluated wrongly:** eb21's `$flag` guard, and eb32's `*a1 = *nosuch`", and says "This amendment addresses only the first kind."

**D2 — released.** §3.1 is now the allow-list rule I asked for: "**Evaluated.** … **Known to leave the state unchanged.** Such forms are named on a list in the loader, an allow-list… **Neither.** Anything else is an unknown write". §5's first goal makes it testable: "A test can check this with a statement kind the reader does not know." The cost I raised is now §6's first question. That is acceptable as an open question, but see N2 on how it is framed.

**D3 — released.** The contradiction is gone. §3.2 says "A package backed by a `.tpm` is open", and §5 has "A qualified name read from an open package that the loader has not recorded gives a gap. This includes a `.tpm` package." The revision also labels this honestly as "the orchestrator's proposal, extending 'Gap until RD retires (Recommended)' from hints to definitions; that ruling covered hints only."

**D4 — released, mooted by the ruling.** Approach 2 is the default-gap rule in eb47, which is what I proposed. On the differential, §2 records "A test-only check comparing the loader with perl over T1 and chalk was offered alongside approaches 2 and 3. It was not chosen." perigrin chose not to take it.

My round-1 residuals (D5 to D9) stay in the ledger as residuals. D5 (the chalk analogy), D6 (the case for a state) and D7 (timing) are mooted by the ruling deferring the model. D8 (gap residual, wrong fact blocking) is unaffected. D9's first half is answered by §3.4: "Detection does change, and §3.4 says how."

## New findings on revision 3

### N1 — blocking — §3.2 and §3.3: an unknown hint write can be read as turning known hints off

**Claim.** §3.2: an unbounded write means "the hints in force from that point are unknown". §3.3: "When a read reaches an unknown, the result is a loader gap… The name is then taken as absent: 'Build it as if Unread brings nothing'… A read never turns an unknown into a fact."

**The problem.** §3.3 says what happens to a *name* read as unknown. It does not say what happens to a *hint*. For a name, "absent" and "the unread code brought nothing" coincide. For a hint they differ:
- Take `sub import { strict->import; warnings->import; $class->_setup(@_) }` with `_setup` unread. Is strict, which was known on before the unbounded write, now "unknown, taken as absent", meaning off? Or does it stay on, because the unread call "brings nothing"?
- The ruling means the second: "Build it as if Unread brings nothing", which is that the source brings nothing *undetected*.
- The merged loader does the second today. `hintsOf` returns the tagged hints (`hs`) and the gaps side by side, and `useHints` applies the hints and adds each gap as `Unread` at the `use`.

Read literally, revision 3 lets eb47 implement the first. That would drop hints eb21 now detects correctly: strict and warnings, or a feature such as `say`, which decides readings. The result is a wrong fact of exactly the kind the amendment exists to stop, and a regression in merged behaviour.

**Fix.** Add one sentence to §3.3: an unknown write to hints is taken as writing nothing. Hints known before it stay in force, and the gap sits at the `use`, `no` or `BEGIN`, as today.

### N2 — residual — §6 first bullet: the count is framed on G1, but the cost lands elsewhere

§6 asks how many uses the rule turns into gaps, to decide "whether eb47's criteria need gaps the oracle corpora would feel under G1". Under §3.3 a gap is taken as absent, and absent is what the loader already assumes for every statement it passes over today. For names, the rule changes no reading, so G1 cannot feel it. N1's fix keeps the same true for hints.

The cost lands on diagnostics instead. §3.2's unbounded case opens "every package from that point… including packages no statement has named yet". One accessor generator in any transitively loaded module therefore opens `main`. Every read that then reaches an unrecorded name gives a gap. That cost shows up in three places:
- `psc`'s diagnostic count and G5's goldens;
- the existing issue that measures whether a loader gap costs an oracle site;
- the oracle corpora themselves, where it is a ratio of gaps to readings, not a G1 change.

**Suggestion.** Frame the count as gap diagnostics per file over chalk and T1, and say whether gaps from one `use` are reported once at that `use` or once per read site. §3.3 says "reported when a read reaches them" and does not say which.

### N3 — residual — the `.tpm`-open proposal is not ruled

The ruling's option text covers per-package open/closed status. It does not cover `.tpm` packages being open. The revision labels this as the orchestrator's extension, which is honest. Assessment can accept it as the orchestrator's call. It belongs in the minute as one, because it turns every unrecorded qualified name in a `.tpm` package (`Carp::caller_info` and others) into a diagnostic, not merely an absence. §6's second bullet (whether a `.tpm` can declare its package closed) is the remedy, and it can wait.

## Direction check

Revision 3 is the cheap move: a rule on the existing loader, with no restructure, no G7 exposure from moving about 3,300 lines, and no new issue ahead of eb47. It changes the failure mode. A statement the reader does not know becomes a gap, never a silent fact, and the review evidence shows silent facts were the costly kind. That serves agent-delivered work: a reviewer's constructed input now lands as a gap unless the evaluator misreads it, so blocking findings become real bugs. With N1 fixed, I would accept.
