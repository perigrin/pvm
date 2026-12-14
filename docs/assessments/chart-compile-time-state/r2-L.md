**Recommendation: modify** — revision 104d1300

Participant L (loader codebase), round 2. I read revision 3 at `104d1300` (`git diff c47575d4 104d1300`), perigrin's ruling "Rule now, model later (Recommended)" (the last entry in `rulings.md`), the loader on origin/pu (`c6909bfa`) and eb32's branch (`fbe43440`, read only). I re-ran §1.1's three perl claims on 5.42.0, and all three hold. The ruled direction fits the loader: the rule is a classification change in the statement reader that `mayDefine` already sits inside, not a restructure. One new false claim blocks. It is a one-sentence fix.

## Round-1 findings

**L1 (blocking): released.** Revision 3, §3.4: "What does not change: `Facts`, `ModuleFacts`, and the meaning of `Opaque` and `Dynamic`. … Wherever the rule causes this, a line appears or changes in `TestLoaderMatchesRDModuleFacts`'s `rd-differences.txt`. Each such line follows the existing protocol." The ruling keeps module-wide `Dynamic` and `Opaque` until C. The exported surface and the RD differential are now kept by name, and changes to them have a stated protocol. One caveat goes to N1 below: newly setting `Dynamic` is not purely additive.

**L2 (blocking): released.** §3.1: "In compile-time code, each statement is one of three things: Evaluated … Known to leave the state unchanged … named on a list in the loader, an allow-list … Neither. Anything else is an unknown write." The list in §3.1 includes "any sub that code calls which the loader reads", and §3.2 puts "an unread helper or an unrecognised statement" under Unbounded. That is the closed-world rule I asked for. The goal row "A test can check this with a statement kind the reader does not know" makes it testable.

**L3 (residual, size of the restructure): released, mooted by the ruling.** §2 approach 3: "Round 1 found it touches about 3,288 of the loader's 3,790 non-test lines … perigrin's ruling defers it to a later amendment."

**L4 (residual, "replaces rather than adds a layer", G7): released.** The claim is gone with the state model, and so is the "Speed" bullet. Classifying each compile-time statement adds a branch where `stmtReader.read` and `stmtReader.expression` already fall through to `mayDefine`. That is no new pass and no new structure. G7 stays judged at re-time as ruled.

**L5 (residual, tags are effects, not hint state): released, mooted.** There is no state to hold hints any more. §3.2's "the hints in force from that point are unknown" is a write to the hint scope, which is correctly distinct from a module's `tags`.

**L6 (residual, "every blocking finding"): released.** §1.3: "Several of the blocking findings in A's review gates are this default at work … Other blocking findings had different causes: … Fixes of other kinds: wording, `Q'R`, nested quotes, and phasers recorded as subs. This amendment addresses only the first kind."

**L7 (residual, eb70 and ebd4 are not loader issues): released.** §2 approach 1 no longer names them, and §4 lands the rule in eb47 alone.

**L8 (residual, the `read` map is not `%INC`): released, mooted.** The table is gone.

**L9 (residual, "does not change what the loader detects"): released.** §3.4: "What changes is detection." The `ProjectIndex` mention is gone.

## New findings on revision 3

### N1: blocking. §3.4, "No existing diagnostic is removed."

**Claim.** §3.4: "Statements that wrote nothing before now give gaps. These are diagnostics `psc` gains … No existing diagnostic is removed." §3.4 also says a module becomes `Dynamic` when "an unknown write reaches its own packages".

**Code.** On origin/pu, `session.use` (`exports.go`) reports a name the module does not export only when the module is not `Dynamic`:

```go
if !quiet && !facts.Dynamic {
	for _, name := range refused {
		unread(name, fmt.Sprintf("%s does not export %s, so it is not imported", u.module, name))
	}
}
```

Every module the rule newly makes `Dynamic` therefore loses those "does not export X, so it is not imported" `Unread` entries at each of its uses. They are replaced by the single module-wide "may define subs in its caller" gap. That replacement is correct: an open package may well define `X`. But it removes existing diagnostics, and eb47's builder will meet it as a red test that §3.4 says cannot happen.

**Consequence if it ships.** The amendment's change contract is false, and the stop rule ("A line that changes for any other reason is a stop to perigrin") fires on expected behaviour.

**Fix.** Replace the sentence with one that says where the rule newly makes a module `Dynamic`, its uses' "does not export" refusals give way to the module-wide gap, as they already do for a dynamic module today.

### N2: residual. §3.1, §3.2 and §6: `class` declarations put almost all of chalk under the unbounded case.

**Evidence.**
- 201 of chalk's 224 `lib/**/*.pm` files contain a `class` statement (`grep -rlE '^\s*class '`).
- The loader skips `bare_statement_class_declaration`, `bare_statement_class_definition` and `bare_statement_field_declaration` as statements that do not run. They are in the kind list in `stmtReader.read` (`begin.go`) and in eb32's statement list, ahead of `mayDefine`.
- On perl 5.42.0, `class C { field $x :reader; method m {1} }` defines `C::m`, `C::new` and `C::x` at compile time (`BEGIN { say join ",", sort grep { defined &{"C::$_"} } keys %C:: }` prints `m,new,x`).

So today these are silent absent facts, the §1.3 shape that eb32 leaves. Under §3.1 they fall under "Neither". Under §3.2 an "unrecognised statement" is unbounded: every package opens, hints become unknown, and nearly every chalk module turns `Dynamic`, including the G7 module `Chalk::IR::Node::Negate`.

**Suggestion.** Readings do not move, since the gaps are taken as absent, but the diagnostics and `rd-differences.txt` would flood. eb47 should evaluate `class`, `method`, `field … :reader` and `class`'s implicit `new`, each bounded to its package. §6's count should name `class` beside Moo's `has`. This is for the issue, not the amendment.

### N3: residual. §3.2 against the anti-goals: recorded names in an open package.

§3.2 makes only *unrecorded* names unknown in an open package: "A name read from a closed package that the loader has not recorded is absent … The same name read from an open package is unknown." A name already recorded keeps its fact after an unbounded write, even though a string `eval` can redefine it, prototype included. That is a reasonable choice, and it keeps every existing `Decl`, so G1 is safe. But the anti-goal "An unknown that reaches a read as a fact" reads as forbidding it. Say in §3.2 that an unbounded write does not unseat recorded entries, and why, so a builder does not "fix" it into removing imports. That would change readings and would be a G1 risk.

### N4: residual. §1.2's location of `forestReader`.

§1.2: "`forestReader` in `internal/chart/load/begin.go`." The type is declared in `forest.go` (`type forestReader struct`). Its statement-reading methods, `stmtReader` and `mayDefine`, are in `begin.go`. The description of `mayDefine` as a deny-list matches the code: a string `eval`, `do FILE`, `*{`, a `require`, or an `->import` that is not its statement's own.

## Verdict

modify. Fix N1's one sentence. N2 to N4 go to the ledger.
