# Confirmation round (r9), participant C (codebase lens): chart-consumer-api

**Read:** only `git diff 779af97f ac3e083b -- docs/plans/`, with greps of the subject at `ac3e083b` to check what the diff had to reach. Checked against the code and perl 5.42.0.

**Recommendation: accept.** I release N13 and hold nothing. I raise no blocking finding. I do have one residual with a consequence that perigrin may want to see (N17).

**Bias declared.** I set N13's bar, so I am inclined to find it met.

## N13 (§8 against §5.2): released

**What the fix had to change.**
- §8's "and `infer` chooses".
- §5.2a's "Those keep both readings and reach `infer`".
- The anti-goal on silent choice.
- Any passage that still sends a `use`-brought unknown to `infer`.

**Where each landed.**
- **§8.** It now says: "Every `fs.Maybe` a `use` leaves is settled there: by the loader's tags, or as absent where the loader could not detect the fact (§5.2)."
- **§5.2a.** It now says: "What the loader cannot say is taken as absent … `resolve` settles every 'maybe' … as if that source brings nothing undetected".
- **The anti-goal.** It adds "never for a fact a `use` brings".
- **§5.2.** It and §8 now agree.
- **Remaining "reach `infer`" wording.** A grep of the subject finds none for facts.

N13's bar is met.

N15 (one G8 diagnostic per site versus one at the `use`) also falls away. No reading now rests on an undetected fact, so no sites are "unsettled together".

## L1: qualified names: checked, sound

- **The perl claim.** "`Foo::Bar->new` deparses to `'Foo::Bar'->new` before `sub Foo::Bar` is loaded and to `Foo::Bar()->new` after". On perl 5.42.0, `perl -MO=Deparse -e 'Foo::Bar->new'` gives `'Foo::Bar'->new;`, and `-e 'sub Foo::Bar{} Foo::Bar->new'` gives `Foo::Bar()->new;`. The claim holds.
- **The shortcut.** It exists as the design describes, at `internal/chart/forest/resolve.go:366-370`: "a qualified name neither the file nor its imports declare keeps every reading; upgrade when parse exports the subs each loaded package defines". The "every sub it defines, in any package" that the diff assigns to the loader is exactly that upgrade.
- **What the loader has today.** It already reads each declared sub's prototype into `Facts.Protos` (`internal/chart/load/exports.go:18-24`). What it lacks is those subs reaching `forest.Scope`. Today only `Decls`, the imported names, do (`internal/chart/cmd/ratchet/scope.go`, `chartScope`).
- **N16.** This answers N16 in direction. The text names A ("A lifts …") as the milestone that does it.

## Taken as absent: checked against the code

The ruling is perigrin's. What follows is evidence on its consequence, not a challenge to it.

- **Unread imports of subs are already absent today.** `chartScope` copies `res.Decls` and `res.Operators` into the scope and drops `res.Unread` entirely (`scope.go`). A word whose import was unread is therefore "undeclared" to `resolve`, not "unknown" (`resolve.go:352-376`). The chart is already measured this way: `oracle-wrong 0` and `oracle-exact-chart 8524` (`baseline.txt:40-41`). For subs, the ruling describes current behaviour, and that behaviour is consistent with G1 on the oracle corpora.
- **What actually changes:**
  - **Features.** `mayBeOn` keeps both readings after an unreadable `use` today (`lex.go:451-454`; `resolve.go:439-455`). After A, `resolve` settles them as absent.
  - **Imports with a known name and an unknown prototype.** `resolve.go:363-364` returns `unknown` today, keeping every reading. After A, the prototype is taken as absent, so the word reads as a sub with no prototype.
  - **The new extensions.** These are the orchestrator's reading: an untaggable `import`, a run-time argument, a string `eval`, a call through a variable, a source filter.

### N17. Residual, for perigrin if it materialises: G1 and "taken as absent" can conflict on features
- **The conflict.** G1 says "perl's reading is always among the forest's readings" and gates `oracle-wrong` at 0. Taking an unreadable module's feature as absent removes perl's reading wherever that module did turn the feature on, for example `use Mojo::Base -signatures` with Mojo not on the loader's path.
- **Why it isn't blocking.** For subs the same rule already holds `oracle-wrong` at 0. For features, the corpora's exposure is unmeasured. So I can't show that the two parts contradict in practice, and a builder is not misdirected today.
- **What happens if it does.** If A's start-of-milestone measurement finds a WRONG site caused by taking a feature as absent, the builder faces two incompatible instructions. Either G1 grades such sites separately, as G1a does `infer`'s picks, or the rule yields there. That decision is perigrin's.
- **What A's measurement should report.** Count the WRONG sites whose cause is a diagnostic-at-the-`use`. The ratchet already prints unread causes for non-EXACT sites (`oracle.go:352-356`).

### N18. Residual: name the unknown-prototype case in §5.2a's list
§5.2a's list doesn't name the case of an import with a known name and an unknown prototype: XS subs without a `.tpm`, `resolve.go:138` "an XS sub's shape". §5.2's general sentence covers it ("What the loader cannot detect is taken as absent"), so a builder won't go wrong. Still, it is the case most likely to change a parse, because it turns a named unary into a list operator. A's refinement should list it.

## Other residuals still open

- **N14.** The cost of "type errors too" still cites the full 2,275 chalk sites, and the diff didn't touch it.
- **N2.** The caching clause in the header is still there.
- **N10, N11.** These stay with A's refinement.

## What I did not examine

- Anything outside the diff, beyond greps.
- How often the oracle corpora hit a feature that only an unreadable module turns on (N17).
- perl's side of the extended "absent" cases. That is P's lens.
