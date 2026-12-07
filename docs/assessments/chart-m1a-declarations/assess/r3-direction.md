# M1a assessment, round 3 — direction (prefix D)

**Recommendation: accept.** Revision assessed: `8f4504fa` (design revision 3).

The repair settles K6 = F1, and with it my D15, which I release. I promote nothing. Revision 3 raises two small residuals (D18, D19). Residuals standing from me: D2 to D14, D16, D17, D18, D19.

## Round 2's blocking row

**K6 = F1: settled.**

- §5.5 now gives a position to each compile-time source: the end of a `use` or `no` statement, or of a `BEGIN` block that requires a file or calls `import`. A run-time `require` gives nothing. perigrin: "As perl compiles (Recommended)".
- §4.2's option A pauses at the same places, so the lexer and resolve share one rule.
- §3 says what happens to the bar: re-based on the run-time-`require` sites, each listed. K measured that fall at about 108 sites over 109 files, so the clause has a known size.
- This is the remedy I asked for under D15 (a position per import source; a rule in §3 for sites that move because of position). **D15 is released.**

**What the repair introduces:** D18 and D19 below. Neither blocks.

**The G7 repair (§4.3)** answers D5's first half: what `recognize.New` derives (1.67 s here, 1.79 s in K3) is now built offline with the tables. D5's second half stands: the module, machine and command that decide the 100 ms are still not fixed. D10 is a little stronger, since M1a now builds two embedded artefacts and their drift checks for a path nothing in production runs until M1b.

## Promotions

None. One I weighed:

- **F4** (the lexer's `niladic`, `unidor`, `xterm`, `blockTaking` and `handleTakers` are hand-kept builtin tables; §6's anti-goal names no package). I confirmed the five tables at `8f4504fa` (`internal/lexer/keyword.go`, `lexer.go`). As worded the anti-goal is tripped at M1a's close. I leave it residual because §1 and §5.3 make the intended reach plain (the lists in `grammar/perly.go`), so the direction and the facts are right and one sentence fixes it. I support settling it before refinement, because no milestone in the umbrella owns the lexer's tables.

This is the third anti-goal that trips as written (D16 = A11 for infix words, F3 = D17 for unknown prototypes, F4). Refinement should reword §6's anti-goals in one pass.

## New findings

### D18 — RESIDUAL — §3: a re-based site should say why the chart cannot answer what perl answers

- **Evidence.** K's round-2 table: with run-time `require`s giving nothing, exact falls from 8,524 to 8,416 and no-answer rises from 31 to 139. The sites do not become wider; they become unanswered.
- **Grounds.** At those sites perl itself parsed without the fact. A chart that knows what perl knew and gives no answer has a gap of its own, or the oracle's facts were taken after run time. "Re-based, each listed" lets either pass unexamined, and the umbrella has no row for `no-answer` (its residual G5).
- **Remedy.** Each listed site carries its bucket and its cause, and the list is handed to M2 rather than closed. Nobody has looked at why these are no-answer; I did not either.

### D19 — RESIDUAL — §5.5: "a run-time `require` gives nothing" needs its subject

- **Evidence.** 28 perl.git test files require `./charset_tools.pl` beside `./test.pl`; modules commonly `require` at their own top level.
- **Grounds.** A loaded module's top-level statements have run by the end of the `use` or `BEGIN` block that loads it. So its run-time `require` is compile time for the file that uses it. The sentence is true of the file being parsed and false of a module being loaded.
- **Remedy.** "In the file being parsed, a run-time `require` gives nothing; a loaded module's own top-level code has run by the end of the statement that loads it." The `BEGIN` forms §5.5 does not name (a glob alias, `use subs`) are already under K8 and A10.

## Residuals carried

D2 to D14 as in `r1-direction.md`; D16 and D17 as in `r2-direction.md`. Those I would settle before refinement decomposes: D2 with D3 (order; judge the lexer change alone), D4 with D6 (the bar per site, by a named command), and D9 (a stop rule for causes other than a refused module; §3 now has a second special case and still no general one).

## The three axes at revision 3

1. **Codebase.** The repaired sentences match the code and K's measurements. Nothing new found.
2. **Architecture.** Three rulings were added and the design quotes each where it applies. No conflict with a ruling remains that I can find.
3. **Direction.** Right first step. The exit is now consistent; it is still not checkable by one command (D6 to D8), which is refinement's work.

## Not checked

Everything in round 1's list still applies. This round I ran one `git grep` for the lexer tables and one grep of perl.git's `t/` for `charset_tools.pl`. I did not reproduce K's 8,416 figure, and I did not investigate why the re-based sites are no-answer.
