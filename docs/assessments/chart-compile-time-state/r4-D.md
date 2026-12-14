**Recommendation: accept** — revision 9e747318

Participant D (direction), round 4. I read revision 5 at 9e747318 and its diff from f2e62769, and the ledger through round 3. I checked revision 5's new perl claims on 5.42.0. Revision 5 does not change my round-3 accept.

## My open findings

**D-R2 — released.** §3.3 now says: "**One gap per module, at the analysed file's `use`.** … It goes at the `use` or `no` in the analysed file through which the module was loaded, directly or through other modules." §5 adds the `TA`/`TB` route as a goal. That is the fix I proposed.

**D-R1 — kept, residual.** §3.1 still says that a form which "may call user code implicitly … is not on" the allow-list. Revision 5 widens the attribute case to "wherever a sub or variable declaration carries an attribute perl does not define itself". That is correct, and it has the same strict reading as before. The suggestion stands for refinement: treat "may" as relative to what the loader has seen. §5's goal wording, "with a `MODIFY_SCALAR_ATTRIBUTES` in scope", already leans that way.

**D-R3 — kept, residual.** §3.3's exception now also covers "a write to `CORE::GLOBAL::require` that the loader does not read". That is right on perl: `BEGIN { *CORE::GLOBAL::require = sub {1} } use Nonexistent;` gives "syntax OK" on 5.42.0. It widens the practical change slightly. Refinement should still measure how often "Can't locate" becomes a gap.

**D-N2 — kept, residual.** §6's first bullet is unchanged: "The count decides whether eb47's criteria need gaps the oracle corpora would feel under G1." The rule still moves no reading, so the count belongs in diagnostics. See D-R4: revision 5 adds a source to it.

**D8 — kept, residual**, for eb47's review gate, as in round 3.

## New findings on revision 5

### D-R4 — residual — §3.2 and §3.3: packages opened by a `.tpm` load, and how many read-side gaps they give

**Claim.** §3.2: "after the first `use` of a `.tpm`-backed module, every package that evaluated code has not written, and no `.tpm` declares, is open as well." §3.3: for such a package, "If the loader has not recorded that name, the read gives the gap", at that `use`.

**Check on perl 5.42.0.** The rule is warranted:
- `use Scalar::Util (); List::Util::max 1, 2;` gives "syntax OK", while `List::Util::max 1, 2;` alone gives "had compilation errors".
- `use Carp; Exporter::export_to_level 1, 2;` and `use Carp; Carp::caller_info 1, 2;` both give "syntax OK".

**Consequence.** `Carp`, `Exporter`, `List::Util` and `Scalar::Util` are all `.tpm`-backed (`internal/parse/declarations/`). Most real files therefore open every unwritten package near their top. Every unrecorded qualified-name read after that becomes a read-side gap, wherever `resolve` asks whether a qualified name is a sub (eb70's lift of the qualified-name shortcut). §5's first goal bounds the count only for writes ("one per write in the analysed file, one per module"). It does not bound read-side gaps, and §3.3 does not say whether two reads of the same name, or of names in the same package, give one gap or several. No reading moves, since absent is today's answer. The cost is diagnostic volume in `psc` and G5's goldens, which is D-N2's concern with a new and common source.

**Suggestion for refinement.** Give one read-side gap per pair of `use` and opened package (or per name), and count them with §6's count. Not blocking: the rule is right on perl, and the anti-goal holds.

## Verdict

Accept. Revision 5 closes D-R2 and adds routes that are each correct on 5.42.0. It stays within the ruling and introduces no wrong fact without a gap. The open items are about cost and how gaps are counted, and they belong to refinement and eb47.
