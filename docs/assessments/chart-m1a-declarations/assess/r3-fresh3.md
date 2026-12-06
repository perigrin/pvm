# M1a assess, round 3: fresh reader 3 (prefix G)

**Recommendation: accept.** Revision assessed: `8f4504fa` (design revision 3).

No blocking row. The repair settles K6 = F1: the rule is ruled, it is stated in the three places that conflicted, and perl 5.42.0 behaves as the rule says. Revision 3 introduces one wording clash (G1) and nothing false. Six new residuals (G1 to G6). I promote nothing.

I read the subject, the rulings and the code cold before any earlier report. I did not read the other round-3 reports. Nothing was edited; perl one-liners ran in `/tmp/claude-0/-home-user/f57559af-f6d7-50b1-b4d1-2c3218e70a25/scratchpad/g/` (kept). Perl is 5.42.0.

## The three axes, cold

**1. Codebase.** Every claim I checked holds in the tree at `8f4504fa` (code unchanged since `f1c03773`):

- `internal/chart/cmd/ratchet/oracle.go` builds `forest.Scope{Imports: parse.Imports(rd), LibraryOperators: parse.LibraryOperators(rd)}`.
- 55 `.tpm` files; statement heads are `sub` 2,920, `multi` 381, `package` 55, `our` 27, and no other.
- `lexer` state holds `subs` and `constSubs` (`internal/lexer/lexer.go`), filled from the file's own declarations (`proto.go`).
- `CORE.tpm`: `&`, `|`, `^`, `<<`, `>>`, `..`, `...` are bare `:infix`; `,` and `++`/`--` are declared; `==` carries `:assoc(chain_na)`.
- `grammar`, `lex` and `forest` are the chart packages that import `internal/parse`.
- `make chart-tables` runs `internal/chart/grammar/cmd/gen` and writes `grammar/testdata/tables`.
- The "File-wide for now" shortcut is in `forest/resolve.go` and README "Resolve".
- §4.2's four perl readings reproduce with `perl -MO=Deparse,-p -e '<decl> $x = foo / 25 ; # /; 1'`: undeclared `('foo' / 25)`, `sub foo();` `(&foo() / 25)`, `sub foo;` and `sub foo($);` a pattern.

**2. Architecture.** Each quoted ruling matches `rulings.md` word for word, including the three made in round 2. The umbrella's M1 row, its §4.2 ("Declarations must reach the lexer as well") and G7 row agree with the design. `forest.Scope` stays caller-supplied, as README "Resolve" requires ("the forest loads no module").

**3. Direction.** Right first step, scoped by ruling, with a countable exit. The exit's one soft spot is which losses the bar forgives (G1, G2).

## Task 1: does the repair settle K6 = F1?

**Yes.**

| Part of the conflict | Revision 3 | Check |
|---|---|---|
| §5.5 gave a position only to `use` | A fact applies from the end of the statement or `BEGIN` block that brings it in at compile time | Matches the ruling's text. perl: `BEGIN { require "./t.pl" } $x = foo / 25 ; # /; 1` reads a pattern; inside the block after the `require`, `foo / 25` is still division, so "the end of the block" is right |
| §4.2 paused only at `use` | The pause falls at the same place | Ruling: "and the pause falls there" |
| A run-time `require` had no rule | It gives nothing | perl: `require "./t.pl"; $x = foo / 25 ; ...` reads `('foo' / 25)` |
| §3 could neither close nor stop | The bar is re-based on those sites, each listed | Ruled. K measured about 108 sites and F measured none, so the clause is needed and may not fire |

Two further observations support the rule's "statement" half: a `use` nested in a bare block, and one inside a `do {}` earlier in the same statement, each take effect at the `use` statement's own end, not the enclosing block's.

**What revision 3 introduces:** G1 (the anti-goal now contradicts §3's new bullet), G2 (the re-base names one of the causes position creates), G3 (the `BEGIN` predicate). §4.3's new text is accurate on what exists; G6 notes its tense.

## Task 2: promotions

None. Rows I looked at hardest, and why each stays residual:

- **K4 = A2** (`CORE.tpm` edits panic RD unless RD's reader changes). §5.3's sentence is a requirement, not a claim. Still unsettled in revision 3; settle before refinement.
- **F4** (the lexer's hand-kept `niladic`, `unidor`, `blockTaking` in `internal/lexer/keyword.go` against the anti-goal). Confirmed present. The anti-goal's scope is wording; one sentence fixes it.
- **K5** (`Checkpoint`/`Resume` cannot express the pause). `atCheckpoint` needs `len(l.brackets) == 0`; a `use` inside a block takes effect at its own `;` on perl 5.42.0, at depth 1. The design still cites the two functions as the mechanism. Builder's work under §8, but refinement should size it as new lexer API.
- **A4** (what a `BEGIN` block is resolved from mid-lex). Sharper now: RD's `noteBeginEffects` reads a parsed block (`*Node`), and under option A no tree exists at the pause. An implementation question.
- **F2, F3 = D17, K12 = F5 = D16, A11**: unchanged by revision 3, still wording or scope.

## Findings

### G1. RESIDUAL (new in revision 3). §6 against §3: the first anti-goal contradicts the re-base

- **Where:** §3, "it is re-based on those sites, each listed"; §6, "`oracle-exact` below the RD-scope figure at M1a's close".
- **Grounds:** if the re-base fires, M1a closes below the RD-scope figure, which the anti-goal forbids without exception.
- **Remedy:** "`oracle-exact` below §3's bar at M1a's close".

### G2. RESIDUAL (settle before refinement). §3: the re-base and the stop rule cover one of the losses position can cause

- **Where:** §3, bullets 4 and 5; §5.5.
- **Evidence:** RD's scope is file-wide. Positional scope withholds a fact in two more places than a run-time `require`: before the statement that brings it in, and inside a `BEGIN` block after its own `require` (observed above: division there). `BEGIN { require './test.pl'; set_up_inc(...) }` is the common shape in perl.git `t`. K's round-2 "Not checked" says this loss cannot be measured without the loader.
- **Grounds:** D15 asked for "a site whose answer changes because of position is judged against perl and listed". Revision 3 applies that to run-time `require` only, and the stop rule still names only a refused module (D9). If the bar falls for the other two causes, the design has no rule, the state K6 was raised for. Unmeasured, so residual.
- **Remedy:** word bullet 4 by cause, "because RD's file-wide scope gave a fact where perl's compile order has none", or add D9's general stop. Widening the re-base past the ruling's words needs perigrin.

### G3. RESIDUAL. §5.5: "a `BEGIN` block whose body requires a file" over-reads a guarded `require`

- **Evidence:** perl 5.42.0, `BEGIN { require "./t.pl" if $ENV{NOPE} } $x = foo / 25 ; # /; 1` reads `('foo' / 25)`: the facts depend on a branch taken at compile time.
- **Grounds:** the rule as written gives the facts unconditionally. This is the ruling's "Kegler" edge, whose answer is the marked default, and the mark is M2's. `oracle-wrong` 0 guards it, but the rule should not promise a fact here.
- **Remedy:** one clause: a `require` or `import` under a condition or an `eval` in a `BEGIN` block is unknown, not given, and each such site is listed.

### G4. RESIDUAL. §5.5: a fact's position includes the package in force

- **Evidence:** perl 5.42.0, `package P; use M::A; package Q; $x = foo / 25 ; ...` with `M::A` exporting `foo` reads division: `Q` has no `foo`. The lexer's `subs` is keyed by qualified name (`qualify`, `internal/lexer/proto.go`); resolve looks up the bare word first (`r.scope.Imports[word]`, `forest/resolve.go`).
- **Grounds:** an import keyed by bare name reaches resolve in `Q` and not the lexer, which is the third anti-goal.
- **Remedy:** say the chart's import records its package with its position.

### G5. RESIDUAL. §5.3: the `<=>` clause misstates its class

- **Evidence:** `CORE.tpm` line 997 is `sub <=> :infix(ORDERING) :equiv(==)`; line 1011 is `sub ~~ :infix(EQUALITY)`. §5.3 reads as if both carry `EQUALITY`.
- **Grounds:** it bears on the edit: `cmp` shares `ORDERING` and is also `NCEQOP` in perly.y, so the fact belongs to the class, as K4 notes.
- **Remedy:** "`~~` gives `EQUALITY`, `<=>` gives `ORDERING` with `:equiv(==)`; both inherit `chain_na`".

### G6. RESIDUAL. §4.3: two present-tense clauses describe work not yet in the tree

- **Evidence:** `grammar` has `WriteTables` and no function that loads the committed files into `*grammar.Tables`; every caller goes through `Generate`. `tables-drift` is a ratchet measure over the table files only; nothing checks what `recognize.New` derives.
- **Grounds:** "Both are held to the build by a drift check" and "reading the committed tables takes about 9 ms" read as existing. The loader, the embedded form of the judgement and its drift check are new work inside G7's budget.
- **Remedy:** say so, so refinement sizes them.

## Not checked

- `make test`, the ratchet, the 8,524 figure and every timing (4.87 s, 1.79 s, 9 ms, 18 ms); I rely on K's and F's runs.
- Whether G2's two causes cost any site; no loader exists to measure it.
- The `.tpm` grammar on the engine, the RD panics in K4, chalk, RFC 0001's text.
- The umbrella beyond its M1 row, §4.2, G7 and §7's non-goals.
- `use if`, XS prototypes and `%EXPORT_TAGS` in the chart's loader.
