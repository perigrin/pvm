# M1a and consumer-API amendment: a file is lexed again where a module turns signatures or class on or off

**Status:** accepted, 2026-12-23, by perigrin directly ("Yes, lex again (Recommended)"), with the replacement sentences in §2.

**Amends:** `2026-12-21-chart-m1a-fixup-compile-order-amendment.md`, accepted at `847c843b`: the last sentence of §2's first bullet. `2026-12-22-chart-features-known-amendment.md`, accepted on `8e1d9690`: the last sentence of §2's second bullet, and in §4 the last two sentences of the first replacement text. `2026-12-06-chart-m1a-declarations-design.md`, accepted at `64420d21`: the last bullet of §4.2. §2 below gives each replaced text and its replacement. Nothing else in them changes.

**Rulings.** perigrin's, recorded verbatim in `docs/assessments/chart-precedence-v2/rulings.md` (chart-consumer-api-a, issues 01a29ff4 and 01a2a01c-833e):
- 2026-12-22, on signatures a module turns on: "Allow a lexer hook (Recommended)".
- 2026-12-23, on the class feature: "Yes, one hook for both (Recommended)".
- 2026-12-23, on lexing the file again: "Yes, lex again (Recommended)".

Everything below that is not quoted from perigrin is the orchestrator's proposal.

## 1. Why

Signatures and class are the two features `internal/lexer` reads by: whether `sub f (...)` holds a signature or a prototype, and whether `class NAME` opens a package. It decided both for the whole file, from the names written in it. So on perl 5.42.0 `use v5.36; no Sg; sub f ($$) {}` compiles, where `Sg` turns signatures off, and `{ use v5.36; } sub f ($$) {}` does too, and the chart refused both. Classing the same tokens again cannot mend that, because the tokens are wrong.

The loader learns what a module does only after the lexer has gone past its `use`. Stopping the lexer at every `use` would cost each file a parse per `use`.

## 2. Replacement text

The replacement is the same in each place, in the words perigrin approved: "Where a module or a `BEGIN` block turns signatures or the class feature on or off, the loader tells the lexer, and the file is lexed again with that change. For every other feature nothing is lexed again."

- **`2026-12-21-chart-m1a-fixup-compile-order-amendment.md` §2, first bullet, last sentence.** Was: "Nothing is injected into the lexer and nothing is re-lexed."
- **`2026-12-22-chart-features-known-amendment.md` §2, second bullet, last sentence.** Was: "The text is not lexed again."
- **`2026-12-22-chart-features-known-amendment.md` §4, first bullet, last two sentences.** Was: "Nothing is re-lexed (M1a §4.2). Whether a `sub`'s parentheses hold a signature stays the lexer's decision until its hook lands (`2026-12-22-chart-features-known-amendment.md` §3)."
- **`2026-12-06-chart-m1a-declarations-design.md` §4.2, last bullet.** Was: "Nothing is injected into the lexer's state mid-lex, and nothing is re-lexed."

## 3. How

- **The hook.** A lex the chart starts carries an object the lexer asks, at the end of each `use` or `no` statement and at each `}`, which of the two features is on from there. The answer reads the file's own statement as `Map` does, then the loader's hints for that byte. The lexer ends a feature with its block, on each path of the lattice.
- **What stays shared.** Recursive descent never sets the hook, and a test holds its tokens unchanged. The hook is in `internal/lexer/proto.go`, with its fields and call in `lexer.go`, a line in `checkpoint.go` that copies its scopes, and a line in `ondemand.go`'s `sameKey` that compares them.
- **Lexing again.** The loader stops at the statement whose hint changes one of the two features. The file is lexed from byte 0 with the hint known, decisions before that byte are kept, and those after it are made again. A statement the chart reads itself, as `use feature "signatures"`, needs no second lex.

## 4. What it costs

One more lex and one more parse of the file for each such statement of a module or a `BEGIN` block. Each reading follows one more resolved statement, so the readings end.
