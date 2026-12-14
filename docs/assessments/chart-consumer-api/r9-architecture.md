# Confirmation round (round 9), participant A (architecture lens): chart-consumer-api

**What I read:** `git diff 779af97f ac3e083b -- docs/plans/`, in the worktree `rul-m1b`.

**Recommendation: modify.** I release A18. I raise one blocking finding, A19, which the new ruling creates. Fixing it means editing two sentences: G1's row and the header's M1a line.

## A18: released

My round-8 bar had three parts.

1. **§8 must not let `infer` choose at `fs.Maybe`.** It now says: "Every `fs.Maybe` a `use` leaves is settled there: by the loader's tags, or as absent where the loader could not detect the fact (§5.2)." Met.
2. **The type-error bullet must not reach sites that rest on an undetected fact.** No such sites exist any more: "No reading rests on an undetected fact, so neither a type error nor any site picks a value for one." The scope question has gone away. Met.
3. **G8 and §5.1 must classify the unsettled-together sites.** That third kind of node no longer exists. G8 and §5.1's "none only at a G8 node" stand as written. Met.

The anti-goal now says a fact a `use` brings is "detected or taken as absent", which agrees with all three.

I set this bar, and I release against it.

## L1: checked, nothing raised

The loader now tags every sub a module defines, and A lifts the qualified-name shortcut in `resolve`.

I re-ran the subject's own example on perl 5.42.0:
- `Foo::Bar->new` deparses to `'Foo::Bar'->new`;
- after `sub Foo::Bar {1}`, it deparses to `Foo::Bar()->new`.

The claim is true and names its perl version. This is A's work and does not conflict with anything else in the design.

## A19. Blocking: "taken as absent" against G1's forest gate and the M1a mechanism the header says stands

The diff makes the loader's undetectable cases absent:

- "the forest is built as if that `use` brings nothing undetected";
- "`resolve` settles every 'maybe' the lexer marked there as if that source brings nothing undetected".

That is perigrin's ruling: "Build it as if Unread brings nothing", "We can't 'keep both' since one reading is nonexistent". The orchestrator extended it to string `eval`, computed arguments, calls through a variable and source filters.

Where the undetected source does bring the fact, perl's reading is now removed from the forest. Two parts of the design say this never happens.

### 1. G1 and the anti-goal

- **G1:** "`oracle-wrong` is 0 throughout over the forest: perl's reading is always among the forest's readings."
- **Anti-goal:** "`oracle-wrong` above 0 over the forest at any point."

The oracle corpora contain sources of this kind. `internal/chart/testdata/m1a/loader-unreached.txt` lists those the loader does not reach today. Among them:
- `T1/feature_import_in_begin_eval.t`, line 6: a string eval that imports a feature;
- `T1/imported_core_builtin_override.t`: an import on a computed class;
- `T1/defined_cached_code_ref.t`: an unimport.

At any of these where the fact matters, "absent" turns today's "wider" (both readings kept) into "wrong". G1 then fails by design. This is the shape A15 had: a gate that forbids a cost perigrin's ruling accepts.

### 2. The header's M1a line

The header says: "Its mechanism for imported subs, branching and fix-up, stands."

M1a §4.2 says: "A site whose deciding declaration cannot be known (an XS sub with no `.tpm`, compile-time code that rewrites the symbol table) keeps both branches and is marked."

The open issue `bef8` implements exactly that for "a word after an unread import". M1a's anti-goals forbid "Perl's reading missing from the token stream at a point whose segmentation a declaration decides".

So a builder refining A from the header keeps both readings and marks the site. A builder working from §5.2 takes the fact as absent. The two contradict, and the header does not name the M1a part that changed.

### Fix

- **The header's M1a line:** add "except §4.2's 'keeps both branches and is marked' for a declaration that cannot be known, which is taken as absent with a diagnostic at its source (§5.2)". §5.4 already re-scopes `bef8` at A's refinement.
- **G1 and the anti-goal:** exclude sites whose reading rests on a fact taken as absent. Grade them in their own bucket, each listed with the source's diagnostic, as G1a does for `infer`'s misses. Otherwise the ruling's accepted cost stops the milestone.

Taking the ruling to all of the loader's undetectable cases, not only a module it cannot read, is "the orchestrator's reading" and is marked as such. I make no finding on that extension. A19 holds either way, since a module the loader cannot read is covered by the ruling itself.

## What I did not examine

- Anything outside this diff.
- The ledger's Round 8 section beyond what the coordinator summarised.
- Whether any oracle site on `loader-unreached.txt` actually turns from "wider" to "wrong". I found the mechanism and the listed sources, but did not run the oracle.

I ran no tests. The only commands I ran against perl were the two Deparse one-liners above.
