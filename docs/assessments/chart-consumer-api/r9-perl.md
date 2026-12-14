# Confirmation round (round 9), participant P (perl semantics and direction)

**Read:** only `git diff 779af97f ac3e083b -- docs/plans/`, as asked, and the lines of the subject at `ac3e083b` that the diff makes relevant: G1 (line 57) and §7 (line 183).

**Recommendation: modify, by one sentence.**

- I release P20.
- The perl claims in the diff hold on 5.42.0.
- The diff creates one new contradiction (P23): G1 and §7 still promise perl's reading is always in the forest, which "taken as absent" now gives up by design.

P23 follows from perigrin's ruling, not from a mistake in applying it. The fix is to say so in G1 and §7, and the exemption's shape may want his nod.

All observations below are on **perl 5.42.0** (`/opt/perl-5.42.0/bin/perl`). Probe modules are in `/tmp/claude-0/-home-user/f57559af-f6d7-50b1-b4d1-2c3218e70a25/scratchpad/assess-cca/perl/lib/My/`. `FB.pm`, `FBT.pm` and `FBG.pm` are new.

## P20: released

**My bar.** §8 said "`infer` chooses" where `resolve` cannot tell, which contradicted §5.2's "`infer` never chooses a fact". The type-error bullet also did not exclude readings resting on an undetected fact.

**What else the fix had to change.** Every place that left a fact-dependent reading for `infer` had to change. That is §8, §5.2a's "maybe" bullet ("keep both readings and reach `infer`"), and the anti-goal.

**The fix.** All three changed:

- §8: "Every `fs.Maybe` a `use` leaves is settled there: by the loader's tags, or as absent".
- §5.2a: "What the loader cannot say is taken as absent … `resolve` settles every 'maybe'".
- The anti-goal: "never for a fact a `use` brings, which is detected or taken as absent".

The new §5.2 says "No reading rests on an undetected fact". The type-error bullet therefore no longer reaches such readings, because none survive `resolve`. The contradiction is gone.

## The perl claims in the diff

### "`Foo::Bar->new` deparses to `'Foo::Bar'->new` before `sub Foo::Bar` is loaded and to `Foo::Bar()->new` after"

The probe was `my $a = Foo::Bar->new; use M (); my $b = Foo::Bar->new;`:

| `M` | Before the `use` | After the `use` |
|---|---|---|
| `My::FB` (`sub Foo::Bar {…}` in package `My::FB`) | `'Foo::Bar'->new` | `Foo::Bar()->new` |
| `My::FBT` (loads `My::FB` with `()`, defines nothing itself) | `'Foo::Bar'->new` | `Foo::Bar()->new` |
| `My::FBG` (`*Foo::Bar = sub {…}` in its body) | `'Foo::Bar'->new` | `Foo::Bar()->new` |

The claim is true. "Every sub it defines, in any package" must also be read:

- **transitively**, through the modules it loads (`My::FBT`);
- **including literal glob assignments in its body** (`My::FBG`), not only `sub` declarations;
- **positionally**, from the `use` (the "before" column).

That is a how-question for A (R-P24).

### The "taken as absent" list

- **A string `eval` at run time.** Taken as absent, this is in fact perl's behaviour: `eval q{use feature "say"}; say "x";` is a syntax error at `say`.
- **A string `eval` inside `BEGIN`.** This does bring facts: `BEGIN { eval q{require feature; feature->import("say")} } say "x";` gives `syntax OK`. Taking it as absent drops perl's reading. That falls under the ruling, with its diagnostic.
- **The rest** (an unreadable module, an untaggable `import`, a computed argument, a call through a variable, a source filter): perl may bring facts the loader cannot see. "Taken as absent" can then remove perl's reading, which is what the ruling accepts ("one reading is nonexistent").

## New finding

### P23 (blocking, two parts contradict; one-sentence fix): G1 and §7 still promise perl's reading is always in the forest

The diff did not touch these two lines:

- **G1:** "`oracle-wrong` is 0 throughout over the forest: perl's reading is always among the forest's readings".
- **§7:** "Earlier rulings bind: perl's parse is the arbiter and must be among the readings".

After the diff, where a `use` brings a fact the loader cannot detect, the forest is "built as if that `use` brings nothing undetected". Where the fact was real, perl's reading is not in the forest, which is what "one reading is nonexistent" accepts.

At an oracle site that rests on such a fact, `oracle-wrong` rises. Today the loader leaves an unread import's words with both readings (WIDER, "what is not read is unread, never guessed", `load.go`). The diff turns those into WRONG, and G1 gates 0 "at any point".

This is reachable on today's corpora. The oracle facts were recorded with perl's own `@INC` (`t1.txt`: `PERL5LIB: (empty)`). The chart's loader searches only the file's directory, the ratchet's roots and the embedded `.tpm`s (`ratchet/oracle.go:226`). A module perl read and the loader cannot therefore becomes absent.

A builder who implements the ruling then sees G1 red, with every way out forbidden. The only "fix" left is to keep both readings, which is what the ruling forbids.

**Fix:** state in G1 (and in §7's gloss) that a site resting on a fact the loader could not detect is listed with its source and is not counted in `oracle-wrong`, as M1a's `rebased-sites.txt` already does for run-time `require`. Alternatively, ask perigrin whether his new ruling narrows the earlier "must be among the readings". The size is unmeasured; measure it at A's start with R2/K-R2.

## Residuals

- **R-P24:** "every sub it defines" must be read transitively, include literal glob assignments, and apply from the `use`. Probed above. This is for A's refinement.
- **R-P21 (round 8):** now partly answered. The diagnostic sits "at its source", which covers `BEGIN` and `no`, not only `use`. I release the part about subs in other packages, which L1 answers.
- **R-P22 (round 8):** the G8 volume concern is mooted. Sites no longer rest on undetected facts, so they produce no G8 diagnostics. The diagnostic at the source is the only one.

## What I did not examine

- Anything outside this diff, beyond G1 and §7.
- How many oracle sites P23 actually turns from WIDER to WRONG. That needs the ratchet, which the brief forbids on this machine.
