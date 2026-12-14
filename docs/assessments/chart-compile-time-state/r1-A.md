**Recommendation: modify** — revision c47575d4

Participant A (architecture and rulings), round 1. Subject read: `docs/plans/2026-12-14-chart-compile-time-state-amendment.md` at `c47575d4` (HEAD of the `cts` worktree, last commit touching the file). Read in full beside it: `docs/plans/2026-12-13-chart-consumer-api-design.md` (accepted at `d261df6d`), every 2026-12 entry of `docs/assessments/chart-precedence-v2/rulings.md`, the minute `docs/assessments/chart-consumer-api.md`, and the two 2026-12-08 amendments for form. Code read where the subject makes claims about it: `internal/chart/load/exports.go`, `begin.go`, `internal/parse/loader_differential_test.go`. One perl claim re-run on perl 5.42.0.

The direction is right. Modelling the compile-time state, with unknown as the default for what the loader does not evaluate, is the structural answer to "Build it as if Unread brings nothing" and "Detect more", and it borrows chalk's shape without running anything. What blocks is narrower: one attribution goes beyond perigrin's words, §3 and §6 contradict each other on two points, §3.5's "what does not change" is not true as written, and the subject does not say what happens to the RD differential that compares the two flags it removes.

Confirmed correct: line 7 quotes perigrin verbatim ("Do we need to pick up some of the compile time MOP from chalk to model application state?"; "Yes, write up the amendment before eb47"), matching rulings.md's last entry, and says he has not ruled on content. §2 item 3's "We don't need to run the code to tag whether feature->import('signatures') was called in the compiling scope" is verbatim (rulings, "Features an imported module turns on"). "Proceed; G7 at re-time" in §4 is verbatim. No anti-goal of the accepted design's §6 is breached by the direction itself.

---

### A1 — BLOCKING — §4 "Order": a direction attributed to perigrin that he did not give

**Claim.** §4: "It lands before eb47, as perigrin directed."

**What he said.** rulings.md, "Perl's compile-time state in the loader": perigrin: "Yes, write up the amendment before eb47". That orders the *write-up* before eb47. It says nothing about when the restructuring *lands*. The same entry calls this "an amendment for perigrin to rule on before eb47 starts", so the order of the restructuring is still unruled.

**Consequence if it ships.** Refinement reads the restructuring issue's place ahead of eb47 as ruled, and the order cannot be questioned without seeming to reopen a ruling. The orchestrator executes the milestone and wrote this sentence. That is the blind spot the brief names.

**Repair.** Either label it as the orchestrator's call ("The orchestrator proposes it lands before eb47; perigrin asked for the write-up before eb47") or move it to the milestone (see A6).

### A2 — BLOCKING — §3.1 against §6: the decision answers two questions one way and then leaves them open

**(a) Whether a `.tpm` stash is complete.**
- §3.1: "a `.tpm` that declares nothing about an entry is not a statement that the entry is empty. That is perigrin's 'Gap until RD retires (Recommended)' applied generally."
- §6, fourth bullet: "Under §3.1 those names are absent, not unknown: the `.tpm` did not declare them."

These cannot both hold. Under §3.1's own rule, a name `Carp.tpm` does not declare is not stated to be empty, so it is *unknown*. §6 reads §3.1 as making it *absent*. Anti-goal 1, "An entry treated as known that no evaluated effect or declaration wrote", turns on which reading is meant: absence is a fact about the stash, and nothing wrote it.

**(b) Where the hint scope is held.**
- §3.1: "It is held here rather than in each module's `tags`."
- §6, second bullet: "Whether the hint scope belongs in this state or stays where eb21 put it."

The decision decides this and also leaves it open.

**(c) The generalisation is not labelled.** "Gap until RD retires (Recommended)" was offered for one case: a shipped `.tpm` `import` with no `:hint`. It was temporary by its own words: "add the `:hint` lines at the cut-over when RD is gone" (rulings, "Hints a shipped `.tpm` cannot yet carry"). Applying it "generally" and permanently, to every entry of every `.tpm` stash, is the orchestrator's extension. Line 7's blanket disclaimer does not cover a sentence that names perigrin's ruling as the authority.

**Consequence if it ships.** The builder can satisfy §3.1 or §6's reading of it, not both. The answer decides whether every qualified call into a `.tpm`-backed package with an undeclared sub becomes a gap. That is a G1 / "Detect more" question, so a stop to perigrin is possible, and it is not an implementation detail.

**Repair.** Before acceptance, answer (a) and (b) in §3 and remove them from §6. Label (c) as the orchestrator's call. If (a) is answered "unknown", say so and say what a `.tpm` writes to declare its stash complete. If it is answered "absent", that is a permanent exception to "Gap until RD retires", and it needs perigrin's ruling.

### A3 — BLOCKING — §3.5 "What does not change" is not true as written

**(a) "What the loader detects."** §2's recommended approach says: "A route the loader does not model then lands as unknown by default instead of as nothing." §3.2 says: "An effect the loader cannot evaluate writes unknown to every entry it may touch." Goal 2 requires §1.3's inputs and the three open gaps to give "perl 5.42.0's fact, or a gap". Each of these changes what the loader detects as a gap. Today those routes produce nothing. That is the point of the amendment. The **Amends:** line repeats the claim: "It does not change what the loader detects."

**(b) The diagnostics consumers see.** Today `Opaque` and `Dynamic` each emit one `Unread` at the `use` eagerly, whether or not anything later reads the names:
- `exports.go`, the `case facts.Opaque:` / `case facts.Dynamic:` arm: "… may define subs in its caller that no list shows …";
- `begin.go`, the same for a `require` in `BEGIN`.

`Dynamic` also suppresses the "does not export X, so it is not imported" diagnostic (`exports.go`, `if !quiet && !facts.Dynamic`).

§3.3 changes the trigger: "A read that reaches an unknown entry is a loader gap at the `use` (or `BEGIN`) that wrote it." The subject does not say whether a gap is reported when an unknown is *written* or only when one is *read*. If only on read, a module with an unevaluable effect whose unknowns nothing reads loses its diagnostic. G5 does not permit that. Its list of allowed changes is "where a `use` *gains* §5.2a's diagnostic". It names no loss. If reported on write, per entry, the number and wording of diagnostics change for every `Dynamic` module.

Either way, `Result.Unread`'s content changes. So "`Result`'s exported shape, so the issues and tests that read it keep their meaning" holds for the shape only, not the meaning.

**(c) "every goal row" unchanged.** The rows' text is unchanged. Whether G1 and G5 still hold under §3.2's rule is what §6's first bullet says is unmeasured.

**Consequence if it ships.** §4's restructuring criterion, "no existing test changes result", and the later per-entry gaps pull in opposite directions. The goldens that record `psc`'s diagnostics change in a way G5 does not list. A reviewer holding §3.5 to its words will block every loader issue that follows.

**Repair.** Say when a gap is reported: at the write, once per effect, at its `use` or `BEGIN`. That keeps today's eager diagnostic and only adds. Then restate §3.5 as "what it detects as *facts* does not shrink; what it reports as gaps grows, under G5's 'gains §5.2a's diagnostic'". Drop "keep their meaning".

### A4 — BLOCKING — Removing `Opaque` and `Dynamic` collides with the RD differential the accepted design keeps until C

**Claim.** §3.2: "This replaces the module-wide `Dynamic` and `Opaque`." Anti-goal 2: "A second table of the same facts kept beside the state."

**The collision.** `internal/parse/loader_differential_test.go` (`TestLoaderMatchesRDModuleFacts`, `…NonEmpty`) calls `load.ModuleFacts` and compares `load.Facts` against RD's `moduleFacts` field by field, including `f.flags(c.Opaque, c.Dynamic, c.Builder, c.LoadsXS)`. It is the only consumer of `load.Facts` outside the package. It sits where it does by ruling ("Move it into internal/parse (Recommended)"). The accepted design's anti-goal says "The existing RD comparisons … retire at C." So the differential stands through A.

The amendment does not say which way this goes, and every option touches an accepted line:
- **Keep per-module `Facts` with both flags.** That is a second table of the same facts (anti-goal 2), and `Dynamic` is not replaced.
- **Rebuild the flags from the state for the test.** The module-wide flag survives as a projection, and the subject should say it is a read, not a store.
- **Change or retire the differential in A.** This edits an RD comparison before C, against the design's §6. It is probably not "RD adapted", but it needs saying and likely a ruling.

**Consequence if it ships.** The first restructuring issue hits this on day one. Its criterion ("no existing test changes result") is unsatisfiable or satisfied only by keeping the table the anti-goal forbids.

**Repair.** Make it one decision sentence. My suggestion: per-module `Facts` remain as a read of the state, computed and not stored, solely for the RD differential until C. Anti-goal 2 then says "stored", not "kept".

### A5 — RESIDUAL — §3.2's "every entry it may touch" has no bound for calls the loader can read

§3.2 lists five effects the loader cannot evaluate. "A helper it cannot read" implies a helper it *can* read is evaluated. That is an abstract interpreter over source, with calls, guards and loops, and the subject says nothing about how far it goes. A plain method call (`__PACKAGE__->setup`, `Moose`'s `init_meta`) may touch any stash, `%INC` and `@INC`. Read soundly, "where it cannot bound what an effect may touch, the whole stash is unknown" becomes the *whole state* for most real modules.

That does not breach a ruling. "Detect more" already makes a gap that costs an oracle site a stop to perigrin, and G7 is judged at re-time. The backstops exist, so this is not blocking. But §6's first bullet ("a count over chalk and T1 would answer it") is a measurement the decision should carry before acceptance, not after. CLAUDE.md says "Measure before optimizing". Recommended: state the evaluator's reach (which calls it follows, and its depth), or state that its reach is §9's and bounded by the J-R14-style count of changed oracle sites.

### A6 — RESIDUAL (a finding that it should move) — Implementation and process detail carried in the decision

A decision says what must become true. The milestone says how. Detail to move to A's refinement or to the issues:
- **§4 "Order"** in its entirety: eadc and eb21 merged, eb32 "finishes as scoped", "A's refinement … adds an issue ahead of eb47", eb47/eb70/ebd4 "re-read".
- **§4 "A regression corpus"**: "becomes a loader test … The perl result is recorded on 5.42.0 beside each". That is an issue's criterion. The decision's goal 2 already states what must become true.
- **§4 "Risk"**: "The restructuring issue's criterion is that no existing test changes result."
- **§3.5's last bullet**: "If a field has to change, that is the builder's call, recorded in the issue."
- **§6 third bullet** (whether eb47 shrinks): a refinement question.
- **§1.2's "added by" column** (issue ids, PR numbers #780 and #781): process. The table is fine as evidence of the *why*; the column is not.

**Consequence.** These freeze at acceptance, and the milestone can then only change them by amending the decision. A1 is one instance of the cost.

### A7 — RESIDUAL — §1.1's counterfactual is misreported

The subject says: "Without the `BEGIN` line, `g 1, 2;` is 'syntax error at -e line 1, near "g 1"'".

Re-run on perl 5.42.0 with the snippet minus its `BEGIN` line: `Can't locate M.pm in @INC … BEGIN failed--compilation aborted at … line 3.` The `use M` fails first, and `g 1, 2` is never reached. The quoted message comes from `g 1, 2;` alone, through `-e` ("Number found where operator expected … syntax error at - line 1, near "g 1""). Also, the statement is two lines after the glob assignment, not three.

The point stands, so this is wording. But the accepted design's §7 requires each claim about perl to be accurate and versioned. Repair: drop both the `BEGIN` line and `use M`, and quote the message for that input.

### A8 — RESIDUAL — Checkability of goals, anti-goals and evidence

- **Goal 1**, "every entry it read was written by an effect the loader evaluated or by a `.tpm` that declared it". As stated this is checkable only by reading code. It becomes checkable if each entry carries its writer, as §3.1's provenance does, and a test asserts no fact without one. Say so.
- **Goal 2** is checkable. Goal 3 is checkable.
- **Anti-goal 2** needs A4's word "stored" to be detectable.
- **Anti-goal 1** depends on A2(a).
- **§1.3's evidence** cites review rounds with no durable record. eb32 is in flight and has no PR. The ruling it rests on ("Perl's compile-time state…") covered eadc and eb21 only, and eb32 was added in revision 2. The eb21 row "Moose.tpm's `import` with no hint stated" was not a scanner route. It was answered by a ruling on `.tpm` reading ("Gap until RD retires"). So "Each was fixed by teaching the scanner one more route" is not true of that row. Cite the PRs or review files, and correct the row's framing.

### A9 — RESIDUAL — The **Amends:** scope is understated

Beyond "how §5.2a's loader holds what it detects" and one §9 row, the subject also:
- replaces §5.2a's "records, on the module, each hint call …" with per-package stashes and a hint scope held in the state;
- places a gap at a `BEGIN` block (§3.3, "at the `use` (or `BEGIN`)"), where §5.2a places every gap diagnostic at the `use`;
- adds the seal (§3.4) as new decided text. It is consistent with "As perl compiles (Recommended)" and §5.2a's run-time `eval` line, but it is new;
- partly decides §9's existing row "How `resolve` receives a module's hint tags from the loader after loading", through §3.3's "read from the state at a position".

None of these conflicts with a ruling. The **Amends:** line should list them, as the tpm-grammar amendment lists each section it replaces.

---

**Summary of blocking:** A1 (order attributed to perigrin beyond his words), A2 (§3.1 and §6 contradict on `.tpm` completeness and on the hint scope; the generalisation of "Gap until RD retires" is unlabelled), A3 (§3.5 false: detection and diagnostics change, and the subject does not say whether a gap is reported on write or on read, against G5's "gains"), A4 (removing `Opaque`/`Dynamic` versus the RD differential kept until C, and anti-goal 2). Each can be repaired in a sentence or two, and none questions the direction.
