# Confirmation round (round 9), participant G

**Read:** `git diff 779af97f ac3e083b -- docs/plans/`. I also grepped the whole document at `ac3e083b` for "`infer` chooses", "keep(s) both", "reach `infer`" and "Maybe", checked the new perl claim on 5.42.0, and checked the ratchet's loader lists at origin/pu.

## Recommendation: accept

I release G8-1. I raise no new blocking finding.

## G8-1: released

§8's "The chart's `resolve` stays" no longer has `infer` choosing. It now reads: "Every `fs.Maybe` a `use` leaves is settled there: by the loader's tags, or as absent where the loader could not detect the fact (§5.2)". That matches:
- §5.2's "`infer` never chooses a fact … taken as absent";
- §5.2a's last bullet, now "taken as absent";
- the anti-goal, which now forbids a silent choice "for a fact a `use` brings".

A grep finds no remaining "keeps both", "reach `infer`" or "`infer` chooses" for a fact. The goal line's "`infer` chooses each reading" is about readings, which is still right.

The bullet ordering I offered as optional is no longer needed. No reading rests on an undetected fact, so the "several readings left after `resolve`" bullet cannot reach one.

## The rest of the diff: it holds

**"Taken as absent" is consistent with the lexer side.** The lexer still marks an unreadable hint "maybe" and emits both readings, so nothing is re-lexed. `resolve` then settles that "maybe" as absent. This follows M1a §4.2 and §5.2a.

**L1 (every sub a module defines) is true on 5.42.0.**
- `perl -MO=Deparse -e 'Foo::Bar->new'` gives `'Foo::Bar'->new`.
- With `sub Foo::Bar` defined at BEGIN time, it gives `Foo::Bar()->new`, exactly as the diff says.

Tagging every defined sub settles chalk's largest kind, the 812 class-name sites, in `resolve` rather than in `infer`.

## Residual

**G9-R1: "taken as absent" against G1's `oracle-wrong` = 0.** Where the loader cannot detect a fact, the forest is now built without the reading the fact would give, by ruling ("one reading is nonexistent"). On an oracle site, if the undetected fact is real (an `import` the loader cannot tag that does turn a feature on, a computed argument), perl's reading is missing and `oracle-wrong` rises. G1 gates that at 0 throughout, with no listed-exception route.

This is not a wrong build:
- the gate pushes the builder toward better detection, which is the ruling's intent;
- `refused-modules.txt` records that the loader refuses no module over the three oracle corpora today.

But it is unmeasured for imports the loader cannot tag. `skipped-begin.txt` (41 BEGIN blocks the loader skips) is the nearest existing evidence. One gap there: §8 settles every `fs.Maybe` "a `use` leaves", and a BEGIN block's "maybe" is not covered by that wording. A's refinement should:
- measure `oracle-wrong` with "taken as absent" in place at A's start;
- treat any rise as a stop to perigrin, as M1a §3 treats a refused module, never as a listing;
- say whether a BEGIN block's "maybe" is settled as absent too.

## What I did not examine

- I read only the diff, plus greps of the full text.
- I ran no tests and no ratchet.
