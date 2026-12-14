# Confirmation round (r9), participant F

**Read:** only `git diff 779af97f ac3e083b -- docs/plans/`, as asked. I made targeted greps of the code and ran perl 5.42.0 to check the diff's claims.

**Recommendation: accept.**

**Released:** F17. **Held:** none. **Raised blocking:** none.

## F17: released

My bar was that §8 stop telling a builder that `infer` chooses at an `fs.Maybe` site, and that the one-way "may have turned on" go.

§8 now reads: "Every `fs.Maybe` a `use` leaves is settled there: by the loader's tags, or as absent where the loader could not detect the fact (§5.2)."
- Both parts of my bar are met.
- §5.2a's "keep both readings and reach `infer`" is gone too, which was my optional same-pass fix.
- The anti-goal now adds "never for a fact a `use` brings, which is detected or taken as absent".

§5.2, §5.2a, §6 and §8 now say the same thing.

## Checking the rest of the diff

- **"Taken as absent" (perigrin: "Build it as if Unread brings nothing").**
  - The lexer still marks "maybe" both ways and emits both readings. `resolve` then drops the readings the absent source would have enabled.
  - Nothing is re-lexed, and §5.2a's mechanism is unchanged.
  - My F14 (a G8 diagnostic on every signatured sub after an unreadable module) and F19 (per-site G8 against a diagnostic at the `use`) are both moot: no reading rests on an undetected fact any more.
- **L1, the loader tags every sub a module defines.** The perl claim is true on 5.42.0:

  | Input | Deparses to |
  |---|---|
  | `Foo::Bar->new` alone | `'Foo::Bar'->new` |
  | with `sub Foo::Bar {1}`, or a BEGIN glob assignment, first | `Foo::Bar()->new` |
  | with a `package Foo::Bar` holding only `new` | `'Foo::Bar'->new` |

  The shortcut the diff says A lifts exists: `resolve.go`, "a module's subs are seen only through the names it imports, so a qualified name neither the file …". This is what settles chalk's 812 class-name sites in `resolve`, which agrees with "`infer` never chooses a fact".
- **"Applying this beyond an unreadable module is the orchestrator's reading."** It is labelled as the orchestrator's, as the house rule requires. It is the natural reading of "we can't keep both".

## New residuals (not blocking: none makes a builder build the wrong thing)

- **F21 (consequence of the ruling, for perigrin after measurement):** G1's gloss, "perl's reading is always among the forest's readings", and the anti-goal "`oracle-wrong` above 0 over the forest at any point" are no longer guaranteed by construction.
  - Where an oracle-corpus file `use`s a module the loader cannot find or tag, and that module does enable something the file relies on, perl's reading is now dropped. Before, it was kept as "maybe on".
  - Measure at A's start with the ratchet's `loader-refused-unlisted` and the oracle. If `oracle-wrong` rises, the remedy the direction points to is detecting more (loader roots, tags). Only the genuinely undetectable cases (string `eval`, source filter, computed argument) would need perigrin.
- **F22:** a BEGIN block also leaves `fs.Maybe` (`lex.go`: `BEGIN` sets `mayBeOn`). §8 says only "every `fs.Maybe` a `use` leaves", and §5.2a's list doesn't name BEGIN blocks.
  - A builder will very likely apply the same rule, because `load/begin.go` already reads BEGIN blocks and "a call through a variable" or "string `eval`" covers what it cannot read.
  - A's refinement should say so.
- **F23:** tagging every sub of every loaded module, transitively, adds to G7's 100 ms start-up path. → measure at A.

## What I did not examine

- Anything outside the diff: the ledger's Round 8 rows beyond the coordinator's summary, and the unchanged paragraphs.
- I ran no ratchet, oracle or tests.
