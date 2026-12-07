# M1a assess, round 1: architecture (prefix A)

**Recommendation: modify.** Revision assessed: `f1c03773` (design revision 1).

One blocking finding (A1), narrow, with a one-line repair. Eight residuals; A2, A3 and A4 should be settled before refinement decomposes. Nothing found shows the direction is wrong.

## The three axes

### 1. Codebase (only what the architecture lens touched)

- 55 `.tpm` files: confirmed (`git ls-tree -r f1c03773 -- internal/parse/declarations | grep -c '\.tpm$'` = 55).
- Chart packages importing `internal/parse` outside tests: `grammar` (`coreshapes.go`, `plugop.go`), `lex` (`lex.go`), `forest` (`facts.go`, `resolve.go`), `cmd/ratchet`. §5.4's list (`grammar`, `lex`, `forest`) matches.
- `grammar.Generate` is called only by `cmd/ratchet` (`main.go`, `oracle.go`). Nothing in `psc` touches the chart, and no loader for the committed tables exists (`TablesDrift` only compares directories).
- `forest.Parse(tab, src, scope)` takes source bytes and lexes inside (`builtStream`). See A4.
- `resolve.go` carries the invariant word for word: "the forest never loads a module".
- RD already anchors grammar-only levels relative to `CORE.tpm` operators by name (`internal/parse/operators.go`: `{name: "?", tighter: "=", looser: ".."}`, `ShapeUnary`, `ShapeList`), so §5.3's anchoring call copies an existing practice. But see A1 for two tokens on its list.

### 2. Architecture

- **Rulings quoted.** All seven quotes match `rulings.md` verbatim: "Nope that looks right I think", "Can we start with declarations only and do all of Perl + Types later?", "A", "Strict bar", "100ms", "Add the facts to CORE.tpm (Recommended)", "Make a new parser based on the existing chart parser to parse the tpm files".
- **Umbrella (rev 5).** Consistent on: declared facts only feed a parse; a module with no `.tpm` parsed for declarations in `use` order; nothing cached by default; grammar keywords and stubs; file tests as `:prefix`; `any`/`all` derived; sync test against perly.y and perl. Deviations: A1 (grammar-kept precedence list widened), A5 (RD's typed mode not replaced in M1).
- **Umbrella minute's residuals.** Answered: F5/A12/A13/K15 (which lexer; `lexer.Resume` route), G1 (start-up row), F7/D12 (two readers plus a differential over the 55 files), F8 (dialect extent, confirmed by perigrin), K9 (`CORE.tpm` carries RFC classes), D7/D11/K14 (M1 split), K12 (governing design not in tree), A9 (where grammar-kept lines meet `CORE.tpm` levels, but see A1). Not answered: A8 (positional declarations against "File-wide for now"), see A3.
- **Precedence V2.** Untouched: no item fact, no recognizer change. "Narrow before recognition" is kept for library infix words (§5.4).
- **README invariants.** "The forest never loads a module" and caller-supplied `Scope`: kept in words (§5.5), but the current API makes it non-trivial (A4). "Imports are read file-wide": not mentioned (A3). Isolation §11: paths outside `internal/chart` not listed (A6). "Not built: interleaved lexing": pause-at-`use` does not ask the parser what it expects, so umbrella §4.3 is not reopened.
- **RFC 0001.** The declarations-subset amendment is covered by a ruling. A second amendment is needed and not listed (A2).
- **"(my call)" items.** G7's proxy measure, the opt-in lexer input, embedded tables, the §5.2 differential, the loader's reach and its use of `internal/parse` helpers, and library infix words as imports are all the author's to make. The §5.3 anchoring call is the author's except for `,` and `++`/`--` (A1). Three calls are unmarked (A5, A9).

### 3. Direction

Right first step, and the ordering in §8 (`.tpm` parser and differential, then tables, then scope swap) follows the bootstrap constraint. The exit is checkable. No direction finding from this lens.

## Findings

### A1. BLOCKING. §5.3: `,` and `++`/`--` are on the grammar-kept list, but `CORE.tpm` declares them

- **Where:** §5.3, second paragraph: "The precedence tokens that stay in the grammar (`?:`, the list-operator and `,` levels, named unary, `->`, `++`/`--`, `PREC_LOW`) are each anchored in the grammar … so the derived order has one source per token (my call)."
- **Evidence:** `CORE.tpm` at `f1c03773`:
  - line 1098: `multi sub , :infix :looser(=) :assoc(left) …`
  - line 1141: `sub ++ :prefix :tighter(**) :assoc(nonassoc) …`, with `--` and the postfix forms `:equiv(++)` on 1142 to 1144.
  - No `sub ?` or `sub ->` exists; those, the list-operator level, named unary and `PREC_LOW` are genuinely undeclared.
- **Grounds:** For `,` and `++`/`--` the level would have two sources, `CORE.tpm`'s relation and the grammar's anchor, so "one source per token" is false for them. It conflicts with:
  - the ruling "I want CORE.tpm to be the source of truth";
  - umbrella §6, which keeps in the grammar only tokens "which `CORE.tpm` does not declare" (`PREC_LOW`, `%prec` placeholders, brackets, `->`, `?:`);
  - M1a's own anti-goal, "A hand-kept builtin, operator or precedence table surviving next to `CORE.tpm`".
  The "(my call)" marker covers the anchoring method, not widening the umbrella's set over declared operators.
- **Remedy:** Drop `,` and `++`/`--` from the list; they derive from `CORE.tpm` like any operator. If the author means perly.y's level-mates that `CORE.tpm` lacks (`POSTJOIN` beside `++`), name those instead.

### A2. RESIDUAL (settle before refinement). §5.3, §7: the non-chaining fact cannot be added as the ruling's option spells it

- **Where:** §5.3 "`CORE.tpm` gains the facts in its own terms"; §7's single RFC amendment.
- **Evidence:** In a scratch worktree at `f1c03773`, adding `:assoc(nonassoc)` to line 997 (`sub <=> :infix(ORDERING) :equiv(==)`) and calling `parse.ParseWithLoader` panics: `parse: declarations/CORE.tpm: == states :assoc(chain_na) and <=> :assoc(nonassoc), in one level` (`internal/parse/operators.go`, the per-level check). RFC 0001 states the rule: "`:equiv(OP)` puts it in that operator's level, whose associativity it takes" and "A level states it once". RD knows today which operators chain from a hand-kept spelling map, `cmpClasses` (`internal/parse/chain.go`).
- **Grounds:** The design's own sentence is safe, since it does not name the spelling. But the ruling record's "to:" text does (`:assoc(nonassoc)` on `~~` and `<=>`), and those are the option's words, not perigrin's. As spelled, the edit breaks RD outright. The fact needs one of: a change to RD's level rule in `operators.go` plus a second RFC 0001 amendment; or another spelling, such as deriving non-chaining from the `ORDERING` class. `cmp` (also `ORDERING`, also `NCEQOP` in perl) is not named in either text. `~~` has class `EQUALITY`, so a class rule alone does not cover it.
- **Remedy:** Say in §5.3 that the spelling is open and that RD's level rule and RFC 0001's "A level states it once" may need to change; add the RFC line to §7; name `cmp`.

### A3. RESIDUAL (settle before refinement; may need perigrin). §4.2, §5.5, §6: positional lexer against file-wide `Scope`

- **Where:** §4.2 rejects option B because "a name imported on line 200 would change line 10"; §5.5 "`forest.Scope` keeps its role"; anti-goal "An import that reaches resolve but not the lexer, or the lexer but not resolve".
- **Evidence:** README, "Parity limits": "Imports are read file-wide (perigrin, 2026-11-10, "File-wide for now"): a call written before its `use` reads as imported", pinned by `TestResolveImportsAreFileWide`. `resolve.go`: "`parse.Imports` keeps one entry per name with no position". Umbrella non-goal: "Changing the file-wide imports shortcut … unless it costs `oracle-exact`". Umbrella minute residual A8 is this question and is not answered.
- **Grounds:** Under A the lexer learns an import at its `use`; resolve knows it for the whole file. At a call written before its `use`, the import reaches resolve but not the lexer, which is the anti-goal's first clause read per site. The design never mentions the shortcut. Either `Scope` gains positions (a change to a ruled shortcut that the umbrella lists as a non-goal), or the anti-goal is scoped to sites after the `use`.
- **Remedy:** State which. If positions are added, ask perigrin whether "File-wide for now" lifts; if not, reword the anti-goal and keep the pinned test.

### A4. RESIDUAL (settle before refinement). §5.5, §8: who lexes, and from what a `use` is resolved

- **Where:** §5.5 "the caller supplies it and the forest never loads a module"; §4.2 "resolved once, and the same facts feed the lexer and `forest.Scope`"; §4.2 "One pass".
- **Evidence:** `forest.Parse(tab, src, scope)` takes bytes and lexes inside (`forest.go`: `Parse` → `ParseWith` → `parseStream` → `builtStream`). `Scope.Imports` has no positions.
- **Grounds:** With this API the three claims cannot all hold. If the forest lexes, the pause at each `use` happens inside the forest, and resolving it there is the forest loading a module (by callback or otherwise). If the caller lexes with pauses and then calls `forest.Parse(src)`, the file is lexed twice and the second lex needs the imports by position. Keeping the invariant and one pass means the forest's entry point takes a lexed stream, which is an API change §5.5 and §8 do not mention. Also unstated: a `use` is resolved mid-lex, before any tree of the importing file exists, so its import list (`qw(...)`, `:DEFAULT`, `use if`, `use constant`) is read from tokens or a sub-parse of the one statement, not from the chart's tree as RD's `use.go` reads RD's.
- **Remedy:** One sentence in §5.5 on the entry point's shape, and one in §5.4 on what a `use` is resolved from. The mechanism can stay the builder's.

### A5. RESIDUAL. §5.4, §2 G6: RD keeping its reader until M6 narrows the umbrella's M1 row, unmarked

- **Where:** §5.4 "RD keeps its own `.tpm` reader and loader until M6".
- **Evidence:** Umbrella §5, M1 row: "the `.tpm` parser (below) replaces RD's typed mode".
- **Grounds:** After M1a, and after M1b as described, `psc` still reads `.tpm` through RD. This is defensible (RD needs imports while it runs, and the cycle argument holds while the chart imports `internal/parse`), but it is the author's call and it changes an accepted row. It is not marked "(my call)" and the umbrella row is not named.
- **Remedy:** Mark it and name the row it narrows.

### A6. RESIDUAL. §7: paths outside `internal/chart` are not listed for README Isolation §11

- **Evidence:** README: "a chart issue changes only `internal/chart/` unless perigrin rules another path in for it". Ruled in by the M1a rulings: `internal/lexer` ("A" names `lexer.Checkpoint`, `lexer.Resume`) and `CORE.tpm`. Not ruled in: `internal/parse/declarations.go` (`embedded` is unexported, so §5.4's "embedded `.tpm` files" helper needs a new export), `internal/parse/operators.go` if A2 goes that way, RD goldens, `Makefile` and CI if the drift check moves (A7).
- **Remedy:** List the paths in §7 so refinement can put them to perigrin once.

### A7. RESIDUAL. §4.3: `tables-drift` does not gate anything

- **Evidence:** `TablesDrift` is called only from `cmd/ratchet/main.go`. README, "Mainline": "`make test` never runs the ratchet"; its CI job is advisory and "errors (exit 2) on every run … so it observes nothing".
- **Grounds:** Once tables derive from `CORE.tpm`, an edit to a file under `internal/parse` stales the embedded tables, and "held to the build by the existing `tables-drift` check" names a check no commit or CI run enforces. That is acceptable while only the ratchet reads the tables and not once `psc` does (M1b). Separately, §4.3's "`psc` loads them at start-up" and the anti-goal "`grammar.Generate` on `psc`'s start-up path" are vacuous in M1a: `psc` does not run the chart, and only the ratchet calls `Generate`.
- **Remedy:** Say the drift check moves into `make test` (or name where it gates), and word §4.3 and the anti-goal about the chart's entry point.

### A8. RESIDUAL. §2 G7: say M1a does not meet G7

- **Grounds:** The ruling's measure is "a one-shot `psc check`". M1a's proxy (the chart path alone, my call) is a fair call and stricter in one respect (uncached transitive imports). But the row reads as moved by M1a. M1a can only show the chart path fits inside the bound; `lower`, `infer` and `psc`'s own start are outside it until M1b.
- **Remedy:** One clause: G7 is judged at M1b; M1a bounds the chart's share.

### A9. RESIDUAL. Wording and unmarked calls

- §4.1 "**permanently**": the ruling record says `CORE.tpm` "stays within the declarations subset"; "permanently" is the author's and unmarked.
- §7 attributes "`internal/chart/README.md` … changes first in each PR" to `CLAUDE.md`. `CLAUDE.md` at `f1c03773` says only that such markdown is test data; the umbrella's §8 does not say "first" either. Cite the real source or mark it.
- §3, last paragraph: the hand-kept tables are replaced "only if the ratchet's verdicts are unchanged" apart from differences perl settles. No stop is stated for the other case, while the anti-goal forbids a hand-kept table surviving. Say it is a stop that goes to perigrin.

## Not checked

`make test`, the ratchet, any timing, G7's feasibility, the lexer opt-in's effect on RD's tokens and `State.Equal`, the `.tpm` grammar on the engine, the statement-form line counts (2,920 / 381 / 55 / 27), `oracle.go`'s `forest.Scope{…}` line, perl's behaviour on any version, chalk, and the governing design (not in the tree). The only command run beyond `git show`/`git grep` was the A2 experiment (one `go test -run` in a scratch worktree, since removed).
