# Confirmation round (round 9), participant K

**Read:** `git diff 779af97f ac3e083b -- docs/plans/` only, with the ledger's Round 8 section for context.

**Recommendation: accept.** K1 stays met, and the diff contains no blocking defect.

## K1: still met

K1 asked that sites resting on one unknown never get answers perl could not give together. The diff meets that by removing the unknown rather than settling it:

- **What the loader cannot detect is taken as absent.** `resolve` settles every `fs.Maybe` a source leaves "as if that source brings nothing undetected", once per source. Every site resting on that fact therefore gets the same answer.
- **The answer is not chosen by inference.** It is not decided by a type error or by another site. §5.2 says so ("No reading rests on an undetected fact"), and so do §8's `resolve` bullet and the new anti-goal clause.
- **My example is decided once.** `use Unread; sub f :prototype($) ($x) {$x} sub g ($;$) {shift}` is built with signatures off. f then has no reading, so the chart refuses f, which is what perl does with signatures off. `use Unread` also gets its diagnostic. No inconsistent combination can be formed.

L1's answer also removes the per-node choice for qualified names that my round-7 residual K-R6 worried about. The loader tags every sub a module defines, and `resolve`'s qualified-name shortcut is lifted. I checked the deparse claim on perl 5.42.0:
- `Foo::Bar->new` gives `'Foo::Bar'->new`;
- `sub Foo::Bar {1} Foo::Bar->new` gives `Foo::Bar()->new`;
- `BEGIN { *Foo::Bar = sub {1} } Foo::Bar->new` also gives `Foo::Bar()->new`, so a glob assigned in `BEGIN` counts too. That case is already in H-R13.

My round-8 residuals K-R4 to K-R7 are moot, as the ledger records.

## Residual (new)

| id | section | residual | goes to |
|---|---|---|---|
| K-R8 | §8 `resolve` bullet; G1 and §6 anti-goal "`oracle-wrong` above 0 … at any point"; §7 "perl's parse … must be among the readings" | **The tension.** Taking an undetected fact as absent can remove perl's own reading wherever the source really does bring the fact: an `import` the loader cannot tag, a computed argument, an XS sub whose prototype is unknown. §8 still says `resolve` removes readings "which perl cannot produce", and G1 says "perl's reading is always among the forest's readings". Those are now true only where every fact was detected.<br>**Why it is not blocking.** The loader already imports nothing from an Opaque module (`importsFrom` returns nil; `exports.go`), and `oracle-wrong` is 0 under that regime today. Every graded oracle file compiles under perl, so its modules exist on disk. That leaves computed hint arguments and untaggable `import`s on the hint side, which are probably rare.<br>**What to do.** Measure at A's start with R2 and J-R3. If `oracle-wrong` moves, the anti-goal and perigrin's "Build it as if Unread brings nothing" collide, and that goes back to perigrin rather than to a re-base in refinement. §8's "which perl cannot produce" could gain "given what the loader detected". | A's start measurement, then perigrin if `oracle-wrong` moves |

K-R1 to K-R3 stand as the ledger records them.

## What I did not examine

- Anything outside this diff.
- Whether the oracle corpora hold any graded file whose features come from an import the loader cannot tag. I did not run the oracle.
