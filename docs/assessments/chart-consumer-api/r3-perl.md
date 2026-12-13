# Round 3, participant P (perl semantics and direction)

**Revision read:** `docs/plans/2026-12-13-chart-consumer-api-design.md` at `43449354`, read with `git show 43449354:…`. The branch head `8de941e7` adds only the ledger. I read the subject first, then the diff `4e6aca8f..43449354`, then the ledger's Round 2 section, then perigrin's rulings on `origin/docs/rulings-assess-r2`.

**Recommendation: modify.** Two blocking findings remain, each fixed by a one-token or one-line edit:

- **P11, narrowed.** The new text names `use v5.36` as importing the builtin bundle. On 5.42.0, `v5.36` and `v5.38` import nothing; the bundle starts at `v5.39`.
- **P16, new.** §9 still leaves to the builder "how the lexer gets a module's hint tags from the loader at a `use`". §5.2a now says nothing is injected into the lexer.

Everything else I held is released.

**On my bias.** I set the bars for P8, P11, P12 and P13 and am inclined to find them met. To offset that, for each I state what else the fix would have had to change before checking the fix itself.

All perl observations are on **perl 5.42.0** (`/opt/perl-5.42.0/bin/perl`). Probe modules are in `/tmp/claude-0/-home-user/f57559af-f6d7-50b1-b4d1-2c3218e70a25/scratchpad/assess-cca/perl/lib/My/`. `My::Off.pm` and `My::Isa.pm` are new this round.

---

## Findings I held

### P11: still held, narrowed to one false version

**What else the fix had to change.** A three-way scope needed four things:

1. A rule for lexical exports.
2. Their end at `}` stated as a requirement, since `resolve` today pins the opposite (`TestResolveLexicalImportEndLimit`).
3. No package binding.
4. The correct list of what is lexical.

The text does 1, 2 and 3: "ends with its block and is bound to no package … a lexical export's declaration ends with its block". On 4 it is wrong.

**Re-run on 5.42.0.** The script `use vN; my $x = true; print "[$x]\n"` gives:

| N | Result |
|---|---|
| 5.36 | `Bareword "true" not allowed while "strict subs" in use` |
| 5.38 | `Bareword "true" not allowed while "strict subs" in use` |
| 5.39 | `[1]` |
| 5.40 | `[1]` |
| 5.42 | `[1]` |

Two more probes confirm the rest of the paragraph:

- `{ use v5.40; } no strict; my $x = true;` prints `[true]`: the bundle ends with its block.
- `use v5.40; package Other; my $x = true;` prints `[1]`: the bundle is bound to no package.

The loader already has this right: `internal/chart/load/builtins.go`, `builtinBundle`, "`use v5.39` and later import the same 13".

So the subject now says something false about perl. Followed literally, a builder would declare `true`, `blessed` and the rest after `use v5.36` and `use v5.38`. `resolve` would then drop the `BAREWORD` reading, which is perl's. That is a forest `oracle-wrong` under G1.

**Fix:** "`use v5.39` and later".

The rest of the paragraph I re-proved and release:

- The package export outlives the block and is bound to its package (round 2's probes, unchanged).
- `builtin::export_lexically` ends at `}` and is not package-bound (`My::Lex`, round 2).

### P12: released

perigrin ruled "Keep, report the misses". G1 is now the forest only, and G1a reports `infer`'s wrong picks, ungated, from A.

**What else the fix had to change:**

- The anti-goal had to narrow to the forest. It did: "`oracle-wrong` above 0 over the forest".
- §5.2's cost paragraph had to point at G1a. It does.
- §8's CST paragraph had to stop claiming the CST is perl's. It does: "may differ from perl's where G1a counts a miss", under perigrin's "Yes, it's our best reading".
- A milestone had to deliver G1a. A does, and lists G1 and G1a.

I found no contradiction left between §3, §5.2 and §6.

### P13: released

The maybe list now opens with "a module it cannot find or read, an `import` it cannot tag". The lexer still marks every feature "maybe" after a `use` it cannot read, so the forest keeps both readings until tags settle them. The loader's `notFound` case and C9's unread `import` now fall on the maybe side.

That release covers the "on" direction only. The "off" direction is a new residual, P18.

### P8: released

The cost paragraph now gives the measured size: "2,275 sites in 163 of 224 chalk files, which §5.2a's tags barely reduce". It records perigrin's ruling made at that size. The unsupported "small residue" is gone.

"Barely reduce" is still a prediction. §5.2a keeps the measurement at A's start, and perigrin ruled knowing the size, so I accept it.

---

## New findings

### P16 (blocking, two parts contradict; one-line fix): §9 still hands the lexer the loader's tags

§5.2a now says the lexer only marks "maybe", tags settle it in `resolve`, and "Nothing is injected into the lexer mid-lex and nothing is re-lexed (M1a §4.2)". §9, unchanged, still lists among things left to the builder: "How the lexer gets a module's hint tags from the loader at a `use`".

That bullet offers exactly the option §5.2a and A2 now exclude, and that M1a §4.2 forbids. A builder reading §9 is invited to inject tags mid-lex. This is the brief's "part written before a later change that the change silently contradicts".

**Fix:** "How `resolve` gets a module's hint tags from the loader", or delete the bullet.

### P17 (residual, for perigrin or refinement): where strict-subs is reported at a node with several readings

§5.2 now says a strict-subs error "is perl's own compile error, so `infer` reports it and does not use it to prefer another reading". Perl reports it only when perl's reading *is* the bareword. Observed: `use strict; my $y = bar; sub bar {1}` gives the error, while `sub bar {1} my $y = bar;` compiles.

At a node whose readings are `BAREWORD` and `FUNC0SUB`, after an import the loader cannot read, perl's reading is unknown. Reporting "Bareword not allowed" there is a false error whenever the import did export the name.

Read literally, "`infer` reports it" applies to any reading that produces the error. The likely intent is to report it where the bareword reading is the one kept, and otherwise to fold it into the G8 diagnostic.

Chalk has 613 `BAREWORD|FUNC0SUB` nodes under `use 5.42.0`, so strict is on, and these are the population at risk. This does not overturn the ruling; it sets the ruling's scope at a multi-reading node.

### P18 (residual): settling in `resolve` needs both lexings under "maybe", in both directions

§5.2a's mechanism works only where the forest already holds perl's reading. Observed on 5.42.0, there are three gaps.

**An import that turns a feature off.**

- `My::Off::import` calls `feature->unimport('signatures')`.
- `use v5.36; use My::Off; sub f ($$) { 1 }` deparses to `sub f ($$)`, a prototype, so signatures are off.
- `mayBeOn` marks only features known off as maybe (`Features.mayBeOn`, `lex.go`). Signatures, on from `v5.36`, get no maybe, so `resolve` drops the prototype reading, which is perl's.

**`no Module`.**

- `My::Off::unimport` calls `feature->import('try')`.
- `no My::Off; try { 1 } catch ($e) { 2 }` compiles. Without the `no`, it is a syntax error.
- `featuresAfter` does nothing for `no` of a non-pragma (its `use && … !quietPragmas` case), so nothing is maybe and the tag has nothing to settle.

**Hints the lexer itself decides.**

- `My::Isa::import` calls `feature->import("isa")`.
- `use My::Isa; print $o isa Foo;` deparses to `($o isa 'Foo')`.
- The lexer reads `isa` with `On` only (`plainIsa`, its own recorded shortcut). Under "maybe" the operator reading is never lexed, so no tag in `resolve` can recover it.
- `class`'s stash registration for typed `my` is lexer-gated the same way (`stashes.note`).

All three are rare in chalk and T1, which is why they stay residual. Each is an edge case of a stated mechanism, not a false statement. Refinement should state that "maybe" holds in both directions and that lexer-gated features yield both lexings under "maybe".

---

## Ledger residuals: promotion review

I read every row of the Round 2 residual table.

- **R1, N2, F6** (the header): not promoted, as refinement.
- **R3, R4, F5:** not promoted. They concern §5.1 and the chain.
- **F3:** not promoted. It is a latency-gating question outside my lens.
- **R-P15:** not promoted. "Before the site" counting earlier-compiled files is an edge case.
- **R2, N3, P10, F4:** answered. On P10, see P17 for the remaining scope question.

## Re-read of unchanged paragraphs

- **§8, "The chart's `resolve` stays":** still consistent. `resolve` now also applies tags, and "where `resolve` cannot tell … keeps both" still holds.
- **§5.2a's first bullet:** "records … each hint call its `import` makes" does not name a module's `unimport`, which a `no` statement calls. This belongs to P18.
- **§5.2, "None left":** "tie" is still undefined when some readings fail on a declaration and others on a type error. This is now harmless: ties are survivors, G8 applies, and §8 calls it a diagnostic.
- **The header "Rulings" line:** it does not cite #773, which carries this round's rulings (F6, refinement).

## What I did not re-examine

- §5.1, §5.3's editor text, §5.4, G2 to G7, and the "Supersedes in part" list.
- I did not run the chart, the loader or the oracle. P18's consequences are inferred from `lex.go` and `resolve.go`, not measured.
- P17's count of 613 is the evidence file's chalk figure, not a measurement of which of those nodes strict would flag.
