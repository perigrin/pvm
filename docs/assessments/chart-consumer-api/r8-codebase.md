# Round 8, participant C (codebase lens): chart-consumer-api

**Revision read:** `docs/plans/2026-12-13-chart-consumer-api-design.md` at `779af97f`, starting from `git diff 52a18bb4 779af97f -- docs/plans/`. I then re-read every paragraph that speaks of `infer` choosing or of "maybe", and checked both answers (J9 and K1) against the code.

**Recommendation: modify.** I hold one new blocking finding, N13. K1's new rule contradicts the unchanged §8 bullet on `resolve`, and a builder reading §8 would let `infer` choose exactly what K1 forbids. It is a one-clause fix. J9 is sound.

## J9 (§3 G5): sound

**What the fix had to reach:** every test that reads the goldens recording perl's answer. A grep for `infer/testdata/lowered` and `"lowered"` across `_test.go` finds exactly these:

- `internal/infer/golden_test.go`, the infer ratchet.
- `internal/psc/check_command_test.go:242`, `TestCheckCommandOnLoweredTree`, which globs every fixture.
- `internal/psc/lsp_inference_test.go:215`, `TestLSPDiagnosticsMatchGolden`, which globs every fixture.
- `internal/psc/check_command_test.go:452-490`, the `calls/imported_block.pl` pin. It reads `matching.txt` at line 460.

**Not affected:** `parse_command_test.go`'s "lowered" hits are about `--tree lowered`, not these goldens.

**Result.** G5 names all four. The two `psc` tests compare *every* fixture, not only the matching ones, so "skips a listed miss" is the change they need, and "fails if it starts matching" mirrors the ratchet. Nothing is missed.

## K1 (§5.2, "`infer` never chooses a fact"): the bullet is sound, but it breaks §8

### What else the fix had to change

Every passage that lets `infer` choose where a `use`-brought fact is unknown:

- **§8, "The chart's `resolve` stays"** (line 195). Unchanged. It still says: "Where `resolve` cannot tell (`fs.Maybe`: a feature an import may have turned on), it keeps both, and **`infer` chooses**."
- **§5.2a, "'Maybe' is left wherever the loader cannot say"** (line 139): "Those keep both readings and reach `infer`." This is compatible: the sites reach `infer` and are unsettled there.
- **§3's headline** "`infer` chooses each reading" and **§1**'s "Inference walks the forest and chooses". These are general statements, and K1 narrows them. I read them as compatible, because a fact is not a reading. They are residual.
- **G8.** It requires a diagnostic at every node where survivors disagree. K1 reports an unknown fact once, at the `use`. This is residual (N15).
- **§5.2, "The cost of 'type errors too'".** Residual (N14).

### N13. Blocking (§8 against §5.2)

**The conflict.**
- §5.2 says "neither a type error nor any other site picks a value for it". Here "it" is a fact the loader cannot detect, the `fs.Maybe` case among them. §5.2 also says the sites resting on that fact "are unsettled together, as one unknown".
- §8 says that at `fs.Maybe` "`infer` chooses".

The two parts contradict, and §8 is the one that tells a builder what `resolve` hands to `infer`.

**Consequence.** A builder reading §8 would let `infer` resolve feature-"maybe" sites per site, through §5.2's type-error rule. That is the guess perigrin's ruling rejects ("we aren't guessing"). Different sites resting on one unknown import could then come out with different answers, which is what "once per fact" forbids.

**Fix.** End §8's sentence with "it keeps both, and the sites resting on that fact are unsettled together (§5.2)", in place of "and `infer` chooses".

### N14. Residual (§5.2, "The cost of 'type errors too'"): its scope is now stale

The paragraph still says the cost "arises wherever declarations leave more than one reading: … 2,275 sites in 163 of 224 chalk files". Under K1, type errors no longer pick at sites resting on a `use`-brought fact. Most of chalk's large kinds rest on one: a lexical export for `true`/`false` (613), or whether a qualified name is a sub (812, class names). So the cost's real scope is smaller than stated. Overstating a cost doesn't make a builder build the wrong thing. Refinement should restate it, and A's measurement should report it.

### N15. Residual (G8 against K1): say whether a site resting on a reported unknown also gets its own G8 diagnostic

K1 reports the unknown once, at the `use`, and leaves its sites "unsettled together". G8, read alone, also requires a diagnostic at each such site. Both can be emitted, but that is the noise F14 warns about: every signatured sub after one unreadable `use`. A's refinement should say which, presumably the one at the `use`, with the sites marked.

### N16. Residual (§5.3 A): "whether a name is a sub" is new `resolve` work that row A doesn't name

**What today's code covers.**
- The loader records each module's declared subs (`Facts.Protos`, "each declared sub's prototype", `internal/chart/load/exports.go:18-24`).
- `resolve` settles words by the imports in `Scope` and by the file's own declarations (`resolve.go:358-394`).
- Chalk's 812 class-name sites (`Foo::Bar->new`, `$x isa Foo::Bar`) and 613 `BAREWORD|FUNC0SUB` sites stay ambiguous today. So `resolve` does not yet settle "whether this qualified name is a sub" from the loaded modules' declarations.

**What K1 now assigns.** That work goes to `resolve` before `infer` runs. Row A lists only "§5.2a's import tags, settling hints in `resolve`". This is a large share of chalk's width moving from `infer` to `resolve`. A's row and A's sizing should name it. The direction is right, so this is residual. I haven't measured how many of the 1,425 sites it settles.

### The provenance K1 requires (residual, folded into N15)

To keep sites that rest on one fact "unsettled together", `resolve` must record which fact each kept-both site rests on. Today it records only what it drops (`r.dead`, `resolve.go`), and nothing ties a surviving pair of readings to the `use` that left them. The text implies this provenance without naming it. It is A's to build.

## Holds and releases

- **Held:** N13 (new, blocking).
- **Released:** nothing of mine was open coming into this round.

## What I did not re-examine

- perl's side of K1, for example whether every "whether a name is a sub" fact really is decided by compile-time loading. That is P's lens.
- Measurement of N16.
- Paragraphs that don't mention `infer` choosing, "maybe", or the golden tests.
