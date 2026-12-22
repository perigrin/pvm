# Consumer-API amendment: every feature is known before a gated word is read

**Status:** proposed, 2026-12-22.

**Amends:** `2026-12-13-chart-consumer-api-design.md`, accepted at `d261df6d`. The sentences of §5.2a, §5.3, §8 and §9 listed in §4 below change; nothing else does. `2026-12-14-chart-compile-time-state-amendment.md` and `2026-12-21-chart-m1a-fixup-compile-order-amendment.md` stand as they are.

**Rulings.** perigrin's, recorded in `docs/assessments/chart-precedence-v2/rulings.md` (perigrin/pvm#851 adds the first):
- 2026-12-22, on issue 01a29c69-c161: "Nothing should be maybe on, we should know what pragmas are in effect by the time we see a say or any other gated construct".
- 2026-12-21: "Re-parse is fine (Recommended)".
- Still in force: "Build it as if Unread brings nothing".

Everything below that is not quoted from perigrin is the orchestrator's proposal.

## 1. What the design says now

A `use` the lexer cannot read leaves each feature "maybe". While `isa` or `say` is "maybe", the token table gives the word its keyword's readings and a plain word's together, and `resolve` settles which holds after recognition. So a rule applied before recognition cannot ask whether the feature is on. In `use Carp; print say $x -1;`, perl 5.42.0 has `say` off and reads `print(say ($x - 1))`, a subtraction on the filehandle `say`; a rule that trusts a "maybe" `say` loses that reading.

## 2. What it becomes

- **A feature is on or off when a token is classed.** The loader gives `Map` each hint call it has read, with the byte the call applies from: the end of its `use` or `no`, or the `}` of its `BEGIN` block. A hint ends with its enclosing block, as in perl.
- **The loader learns hints in compile order.** Its first read of a file knows only what the file itself says. When a statement it compiles changes a feature, it classes the same raw tokens again. It re-reads the file only where a token's class changed. The text is not lexed again.
- **A hint the loader cannot know is absent, with a gap at its source.** This includes a call made in only some readings of a module, which counted as on until now, and a feature list that is not literal (`use feature @f`), which left no gap until now.
- **`resolve` no longer settles features.** It drops the readings a known feature excludes, as it does for a declaration.

A trial on perl 5.42.0's core modules, the T1 corpus and perl.git's `t/` (files up to 150 KB) found no file that needed another parse, and no file whose verdict changed.

## 3. What this does not settle: signatures

Whether `sub f (...)` holds a signature or a prototype is decided in `internal/lexer`, for the whole file, from `use VERSION` and the feature names written in it. A module that turns signatures on or off never reaches that decision, and re-classing tokens cannot change it. The feature itself is known like any other. Until perigrin rules on whether the lexer may be told, `resolve` keeps the reading of the `sub` that fits the token the lexer produced. So after a module turns signatures on, `sub f ($x) {}` still parses, with its parentheses held as a prototype. On perl 5.42.0, `{ use v5.36; } sub f ($$) {}` compiles, and the chart refuses it, as it did before.

## 4. Replacement text

Each replaced text, as accepted, then what the design now says.

- **§5.2a, "Hints and exports are scoped differently, as in perl", third to fifth sentences.** Was: "The lexer marks a hint it cannot read as "maybe", as `featuresAfter` does today; after loading, the module's hint tags settle each "maybe" in `resolve`, over the same span. Nothing is injected into the lexer mid-lex and nothing is re-lexed (M1a §4.2). "Maybe" runs both ways: a hint that may turn a feature off is marked "maybe" as one that may turn it on is, and while a feature is "maybe" the lexer emits both readings of every token it decides by that feature (`isa` and `class` included), so the shortcut that decides them from `On` alone (`internal/chart/lex/lex.go`) is lifted in A." Now: "Every feature is on or off when a token is classed: the loader gives `Map` each hint call with the byte it applies from, and where a statement changes a feature it classes the same raw tokens again, re-reading the file only where a class changed. A hint the loader cannot know is absent, with its gap at the source. Nothing is re-lexed (M1a §4.2). Whether a `sub`'s parentheses hold a signature stays the lexer's decision (`2026-12-22-chart-features-known-amendment.md` §3)."
- **§5.2a, "Each case is answered by what perl does".** Was: "A `maybe` a `BEGIN` block leaves follows the same rules." Now: "A `BEGIN` block's hint calls apply from its `}`, and follow the same rules."
- **§5.3, row A.** Was: "§5.2a's import tags, settling hints in `resolve`". Now: "§5.2a's import tags, applying hints as tokens are classed".
- **§8, "The chart's `resolve` stays".** Was: "Every `fs.Maybe` a `use` leaves is settled there: by the loader's tags, or as absent where the loader could not detect the fact (§5.2)." Now: "Every feature is already known there, from the loader's tags, or as absent where the loader could not detect the fact (§5.2)."
- **§9, seventh bullet.** Was: "How `resolve` receives a module's hint tags from the loader after loading (§5.2a)." Now: "How `Map` receives a module's hint tags from the loader (§5.2a)."

## 5. What it costs

A file is refused where perl accepts it when a gated word depends on a feature the loader could not read. `use M; say "x"` is one, where `M` turns `say` on in a way the loader cannot read; the gap at the `use` says why. Until now the chart kept both readings there, and also accepted lines perl refuses, such as `use Carp; say "x";`.
