# M1a assess, round 3: architecture (prefix A)

**Recommendation: accept.** Revision assessed: `8f4504fa` (design revision 3).

No blocking finding held or raised. Ten residuals: nine carried (A2, A4 to A11; A10 narrowed), one new (A12). A2 and A4 remain "settle before refinement".

Evidence this round is the diff `39ba09a6..8f4504fa` and the round-2 reports. No command beyond `git diff` and reading was run.

## 1. K6 = F1 and its repair

**Settled, from this lens.**

- The three new rulings are quoted verbatim where the design uses them: "As perl compiles (Recommended)" (§3, §5.5), "Keep A (pause at each use)" (§4.2), and "We can do an offline pass to embed the G7 tables rather than doing it at startup … ultimately it would be done during compilation" (§4.3). Each matches `rulings.md` at `8f4504fa`.
- Option A's words were "each `use`". Pausing at a `BEGIN` block's end goes beyond them, as F1 said, but the option perigrin chose for the `require` question includes "and the pause falls there", so the extension is ruled and not the author's.
- §5.5 now gives every compile-time source a position and gives a run-time `require` none. §4.2's pause and §6's anti-goal ("at any position in the file") follow the same rule, so the bar and the anti-goal no longer contradict for `BEGIN { require … }`.
- §3's re-basing clause is the ruled consequence of "Strict bar" meeting "As perl compiles". It is confined to run-time `require`s and each site is listed, so it does not loosen the bar elsewhere.
- This matches the umbrella's §4.2: the file being parsed sees "only what is declared before each point, as toke.c sees it".

**What revision 3 introduces:** A12 below. It also changes three of my residuals:

- **A8 and A7, in part.** §4.3 is now ruling-based and names both start-up costs (K3, D5). But §6's anti-goal still names only "`grammar.Generate` on `psc`'s start-up path", narrower than §4.3's "Start-up loads data and computes nothing from the grammar". And "held to the build by a drift check" still names no gate: the one that exists is a ratchet key, outside `make test`.
- **A10, narrowed.** `BEGIN` and run-time `require` are answered. What is left is K12 = F5 = D16's second half: whether lifting "File-wide for now" also ends the library-operator shortcut past a block's `}` and past `no`, and the three `resolve.go` shortcuts F5 lists. §5.5 still cites only "Resolve".
- **A4, sharper.** The pause must now read a `BEGIN` block's effects mid-lex, before any tree of the file exists, as well as a `use`'s import list. Option A's row still says "One pass" and still names `lexer.Checkpoint` and `lexer.Resume`, which K5 shows cannot express the pause. The forest's entry point and what a pause is resolved from remain unstated.

## 2. Promotions

None. I considered two.

- **A2 = K4** (each `CORE.tpm` edit the generator needs panics RD unless RD's reader changes). Three participants now ask for it before refinement. It is still a missing sentence about scope, not a false claim or a wrong direction.
- **F4 with A11** (the anti-goals as worded are tripped at M1a's close). "A hand-kept builtin, operator or precedence table surviving next to `CORE.tpm`" names no package. `internal/lexer/keyword.go` (F4), and RD's own `classAnchors` and `cmpClasses`, survive M1a by design, since RD runs until M6. Read literally M1a fails an anti-goal by construction. Unlike D1 and K6, no behaviour differs and the intent is plain from §5.3 (the lists in `grammar/perly.go`), so I leave it residual and add RD's tables to F4's evidence. One sentence scoping the anti-goal to the chart's grammar tables answers it.

## 3. New finding

### A12. RESIDUAL. §5.5: "a run-time `require` gives nothing" needs scoping to the file being compiled

- **Where:** §5.5, "a `BEGIN` block whose body requires a file or calls `import`" and "A run-time `require` gives nothing, as perl's compiler sees it".
- **Grounds:** The rule is right for the file whose compile is in question. It is not right inside a file loaded at compile time. When perl reaches the end of `BEGIN { require './test.pl' }`, or of a `use M`, the loaded file has been compiled and run, so its own top-level `require`s, `import` calls and glob assignments have all taken effect. K8 lists what RD reads of this (`noteBeginEffects`, glob aliases, a module's own `import`, inherited `import`). A loader that applied "run-time `require` gives nothing" inside loaded modules would know less than perl does at the pause, and the bar would fall for a reason §3's re-basing clause does not cover. Likewise §5.5's `BEGIN` clause names two effects (requiring a file, calling `import`); a `BEGIN` block that assigns a glob or declares a sub is a third and fourth.
- **Remedy:** Word the rule as "in the file being parsed, a statement outside `BEGIN` that runs only at run time gives nothing; a file loaded at compile time has run in full by the end of the statement that loaded it". Leave which effects the loader reads to §5.4's "any fact it does not reach is listed".

## 4. Residuals carried

| Row | State at revision 3 |
|---|---|
| A2 (settle before refinement) | Unchanged. See §2. |
| A4 (settle before refinement) | Sharper. See §1. |
| A5 | Unchanged: RD's typed mode is not replaced in M1, unmarked against the umbrella's M1 row. |
| A6 | Unchanged: paths outside `internal/chart` for README Isolation §11 are not listed. |
| A7 | Reduced: the drift check's gate and the anti-goal's wording. See §1. |
| A8 | Unchanged: M1a bounds the chart's share of G7 and does not meet it. |
| A9 | Unchanged: "permanently" unmarked; "changes first" attributed to `CLAUDE.md`; no stop stated if the table swap moves verdicts. |
| A10 | Narrowed to the library-operator and dependent shortcuts. See §1. |
| A11 | Unchanged, and F3 = D17 adds a second case: an import with an unknown prototype reaches resolve and cannot reach the lexer. |

## 5. The three axes at revision 3

1. **Codebase.** Nothing new from this lens; the repair changes no claim about the code except §4.3's two timings, which are K's measurements.
2. **Architecture.** No conflict with the umbrella, V2, the README's invariants or any ruling. Eleven quotes of perigrin match `rulings.md` verbatim. "The forest never loads a module" and the caller-supplied `Scope` are kept in words; A4 is how they are kept in the API.
3. **Direction.** Unchanged: right first step, with the exit now ruled for the one case where the bar and perl's compile order could part.

## Not checked

Everything listed in rounds 1 and 2. In addition: perl's behaviour for a glob assigned or a sub declared in a `BEGIN` block, and for a loaded module's top-level `require`, was reasoned from perl's compile model and not measured on any version.
