# Round 1, participant A (architecture and rulings): M1a §4.2 row C amendment

**Recommendation:** modify. The direction stands: it is what perigrin ruled, and it conflicts with neither the consumer-API decision nor its compile-time-state amendment. Two blocking findings are both about scope. "Only §4.2 changes" is false: §1 and §4.2's own heading say "after loading". And "the two bullets under 'What follows'" does not say which bullets are meant, or what replaces them.

**Revision read:** `docs/plans/2026-12-21-chart-m1a-fixup-compile-order-amendment.md` at commit `062b495d` (blob `e5768bf1`), in worktree `/home/user/pvm/.claude/worktrees/asm` at `bd77cb2c` (origin/pu). M1a was read at the same tree. Its accepted text is `64420d21` plus the two 2026-12-08 amendments. The only change `062b495d` makes to M1a is the "Amended by" line.

## Axis 2: architecture (my lens)

### The rulings, checked verbatim against rulings.md

| Subject's citation | rulings.md | Verdict |
|---|---|---|
| "The loader loop after the re-loading spike": "Incremental loader" | line 466, perigrin: "Incremental loader" | verbatim |
| "What \"Incremental loader\" allows": "Re-parse is fine (Recommended)" | line 468 | verbatim |
| "Splitting bed5": "Split into (a)–(d) (Recommended)" | line 469 | verbatim |
| "The all-branches parse and M1a §4.2 row C": "Retire it, amend §4.2 (Recommended)" | line 470 | verbatim |
| "The option as offered: …deleted, and a short amendment to row C lands as a docs PR before the loader issue" | line 470: "(d) deletes the uncalled code and the orchestrator writes a short amendment to §4.2 row C as a docs PR before (c)" | faithful paraphrase, and correctly not presented as a quote |
| "Adopt branching + fix-up (Recommended)" (2026-12-06) | line 346, under "2026-12-06: M1a, declarations" | verbatim, date right |
| "Build it as if Unread brings nothing" | line 417, perigrin, consumer-API assessment round 8 | verbatim; see A6 for what it is said to supersede |

Nothing the orchestrator said is attributed to perigrin. The subject marks everything outside the quotes as the orchestrator's proposal. The subject leans on one ruling without citing it. §2 says the lattice holds "a point inside another reading", which rests on "A branch point inside a non-plain reading" (line 463, "Yes, on bebf's terms (Recommended)"). That is residual.

### Quotes of M1a

§1's quote of row C matches M1a §4.2's table cell character for character. The cell has no closing period, and neither does the quote. §4's quote "With no declaration in force, the fix-up keeps the reading perl gives an undeclared word." matches the first sentence of the second "What follows" bullet. §3's "the branch perl's compile order gives" also matches.

### The consumer-API decision and its compile-time-state amendment

I found no conflict:

- **§5.1.** "The branching work … changes what sits behind the interface, never the interface." This agrees with the subject's claim that `Forest.Root`, `SPPF.Root()` and `Node[N]` never exposed the other branches. Issue (d) makes any change to them a stop to perigrin. The only branch-aware consumer code is `cst/sppf.go`'s `branchSpan` over `Forest.Joins`. It is internal to the view, and (d) removes it.
- **§5.2.** "Build it as if Unread brings nothing" agrees with "one branch kept per point". The subject does not reopen keep-both.
- **§5.2a.**
  - "Nothing is injected into the lexer mid-lex and nothing is re-lexed (M1a §4.2)" is preserved in §2's first bullet.
  - "resolved by M1a's branching and fix-up" stays true.
  - "after loading, the module's hint tags settle each 'maybe' in `resolve`" is not moved. A feature "maybe" is settled per token in `resolve` (`forest/resolve.go`, around the `fs.Maybe` handling at lines 579–599), not as a lattice branch point.
  - "Inference never feeds a parse" is untouched. The decider is `resolve`'s lookup, which consumer-API §8 keeps ("The chart's `resolve` stays"), not `infer`.
- **§5.4.** be50, be66 and be81 change the forest that the SPPF views. Retiring their all-branches paths in (d) is behind the interface, which §5.1 allows.
- **The compile-time-state amendment.** Every fact it adds is positional, so a loader deciding at a byte with its running scope sees the same facts that a full positional scope gives at that byte. That covers unknown writes at their statement, and `Loaded.Opened`, which is a byte (`forest/resolve.go:38-40`). `forest.Scope`'s fields `Imports[].Pos`, `LibraryOperators[].Pos`, `Loaded.Hints[].Pos` and `Loaded.Opened` are all positional. The one exception is RD's `Package ""`/`Local` shortcut, which the loader's scope does not use.

### Links both ways

Both links are written. The subject's "**Amends:**" names M1a at `64420d21`, and the same commit `062b495d` adds the subject to M1a's "**Amended by:**" line (`git show 062b495d -- docs/plans/2026-12-06-chart-m1a-declarations-design.md`). An older, unrelated gap remains: the consumer-API decision "supersedes in part" M1a, but M1a's header has no "superseded in part by" link back. That gap is not the subject's (residual, A9).

## Findings

### A1 (blocking): "Only §4.2 changes" is false. §1 and §4.2's heading say "after loading"

- **Section:** the subject's **Amends:** line ("Only §4.2 changes … So are the other sections").
- **Evidence:**
  - M1a §1, item 3: "the chart's lexer emits every segmentation a name's declaration could decide, so the declarations pick among them **after loading**, at the positions perl's compile order gives them."
  - M1a §4.2's heading: "(decided: a branching token stream, **decided after loading**)". The amendment says points "are decided during loading, in compile order". Both sentences become false, and neither is in row C's cell or in "What follows".
  - M1a §8, third bullet: "how the forest stages index a branching stream". After (d) the forest parses "the one decided path" (subject §2), so this describes the retired all-branches parse. It is a builder-latitude line, so it is weaker, but it is still text the mechanism falsifies outside §4.2.
- **Consequence if it ships:** M1a, read as amended, still says in two places that declarations decide after loading. The amendment says nothing else changes, so a reader has no signal that those lines are stale.
- **Fix:** add §1 item 3, §4.2's heading and §8's third bullet to the Amends scope, with their replacement wording. Alternatively, drop "only" and "so are the other sections".

### A2 (blocking): "the two bullets under 'What follows'" does not say which bullets, and no replacement text is given

- **Section:** the **Amends:** line, and §2.
- **Evidence:** "What follows" has five bullets. At least four of them bear on the mechanism:
  1. "both readings are held and the site is marked". This no longer holds once one branch is kept per point.
  2. "…keeps the reading perl gives an undeclared word" plus "A site whose deciding declaration cannot be known … keeps both branches and is marked". The subject's §4 keeps the first sentence unchanged, so this bullet is at most partly amended.
  3. The opt-in lexer mode. §4 keeps it unchanged.
  4. "`forest.build`, `forest.Narrow`, resolve, `ChartRefusal` … M1a teaches them a branching one". (d) retires that.
  5. "Nothing is injected … nothing is re-lexed". §2 restates this as still true.

  From the subject, a reader cannot tell which two bullets are meant. Bullets 1 and 4 are the most likely, but that is a guess. The subject also gives no replacement text for row C's cell or for those bullets. §2 is a description, not a cell to substitute. The earlier M1a amendments did say: the isa amendment says "The replacement is in §2", and the `.tpm` grammar amendment says "§4.1 whole". `docs/ARCHITECTURE.md` also requires that an archive document stay legible on its own.
- **Consequence if it ships:** M1a §4.2 cannot be read as amended. Each later reader rebuilds which sentences are in force, and two readers can rebuild it differently.
- **Fix:** name the bullets by their opening words. For row C's cell and each named bullet, give either the replacement text or "struck".

### A3 (residual): "The one difference" leaves out a ruled divergence of deciding during loading

- **Section:** §3.
- **Evidence:** rulings.md, "A decision with no forest" (2026-12-21, same issue). On a path with no derivation, `lookup` has no forest, so the decision reads every word as package `main`. "Re-loading does not settle it." perigrin ruled "Known gap, test + issue (Recommended)", and issue 01a2997b ("Read the package in force from the token stream when a branch decision has no forest") tracks it. The case arises from deciding before the decided path has been parsed. It is a limit of the implementation, not of the mechanism, and it never occurs in the corpora, so §3's equivalence argument holds at the level of the mechanism.
- **Consequence:** none for the direction. If other participants find further divergences, "the one difference" becomes a false claim. Its accuracy depends on that, so it should be phrased as "the one difference in outcome perl would see".

### A4 (residual): §3's evidence cites a spike that is not in the tree, and names the wrong loader

- **Section:** §3, last paragraph.
- **Evidence:** "bed5's spike … under today's loader it matched perl 5.42.0 at all 264 points perl reaches." The spike's data exists only in the session scratchpad (`bed5-cmp.tsv`: 275 rows, of which 229 are perl.git and 46 are T1; 264 match; 11 are `not-reached`). M1a's own spike, by contrast, was committed under `docs/assessments/chart-m1a-declarations/spike/`. The spike ran the re-loading loop (rulings.md line 466), not the incremental re-parse this decision adopts. Every key is a top-level corpus file, so no point inside a module was decided.
- **Fix:** cite rulings.md's "The loader loop after the re-loading spike" as the source. Say "the re-loading spike" and "top-level files", and remove "under today's loader".

### A5 (residual): the subject relies on an uncited ruling

The lattice holding "a point inside another reading" (§2) is the subject of "A branch point inside a non-plain reading" ("Yes, on bebf's terms (Recommended)"). Add it to the Rulings list.

### A6 (residual): "already superseded row C's keep-both-and-mark" points at the wrong text

- **Section:** Rulings, last bullet.
- **Evidence:** row C's cell does not say "keep both and mark". That text is the second sentence of the second "What follows" bullet. The consumer-API decision says what it supersedes: "its §4.2 and `bef8`".
- **Fix:** say "§4.2's 'keeps both branches and is marked' ('What follows', second bullet)". This also helps with A2.

### A7 (residual): the recorded reason for C over A no longer separates them

The reason M1a records for C over A is that A "keeps the lexer choosing, so perl's parse can be missing wherever a declaration is unknowable". Since "Build it as if Unread brings nothing", amended C also keeps one branch where a declaration is unknowable. With this amendment, C now decides at A's moment, compile order, with the lattice standing in for lexer pauses. What still distinguishes C from A is architectural: nothing is injected into the lexer, and the decider sees every segmentation. It is not about outcome. The subject's statement that "the reasons C was chosen over them" are unchanged is true of the record, but the decision should not read as asserting that the old reason still holds. This came from the consumer-API ruling, not from this amendment, so it is not blocking. A one-line note would keep the record honest.

### A8 (residual): material that belongs in the issues

The following are mechanism detail at the level of issues (b) to (d), not the decision:
- §2's "The fix-up applies resolve's lookup and the features in force".
- "bebf's all-branches parse".
- The list of consumer-API symbols in §3.

They are not wrong, and (b), (c) and (d) carry them already. The ruled content is compile-order decision, re-parse not reload, and one branch kept, and that is what the decision needs.

### A9 (residual, not the subject's): an older link is missing

M1a has no back-link to the consumer-API decision's "Supersedes in part … `2026-12-06-chart-m1a-declarations-design.md`". It is worth fixing in the same docs PR, since this amendment already edits M1a's header.

## Axes 1 and 3, briefly

- **Codebase.** `session.imports` (`internal/chart/load/begin.go:1448`) does resolve `use` and `BEGIN` blocks in compile order. It handles inner ones before outer ones by sorting on their end bytes, as the subject and the ruling say. The subject's "before it handles a statement that ends past a branch point" is looser than issue (c)'s "any `use` or `BEGIN` that ends past the next branch point". That difference is residual, and (c) is the right place for the precise rule.
- **Direction.** This is the move perigrin ruled four times on 2026-12-21. It conflicts with no accepted decision I checked. The equivalence argument in §3 is sound at the level of the mechanism, because every fact in `forest.Scope` is positional.

Not checked: perl probes of the author's blind spots (mid-statement `BEGIN`, a point inside a module, nested points). Those fall outside this lens and are left to the other participants.
