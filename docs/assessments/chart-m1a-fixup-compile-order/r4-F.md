# Round 4, participant F: M1a §4.2 row C amendment, revision 4

**Recommendation:** accept. I release F-N1, raise no new finding, and promote no residual.

**Revision read:** `docs/plans/2026-12-21-chart-m1a-fixup-compile-order-amendment.md` at commit `373d30ea`, blob `b845be1f`, in `/home/user/pvm/.claude/worktrees/asm`. I read the subject first and the diff (`assess-fixup-r4.diff`) last. The diff changes only the Status line and §5's row C cell, bullets 1 and 2, and §8's fourth bullet, which matches what I found in the live file.

## F-N1: §8's fourth bullet. Released.

A note on bias: I set this bar, so I may lean toward finding it met.

- **What else the fix had to reach.** The bullet sits under "The order of issues, provided …", so its replacement must state an order of issues rather than an order of events at run time. The replacement must also agree with:
  - §2's "The fix-up applies resolve's lookup";
  - the ruling "A decision with no forest";
  - row C's cell, which in revision 3 said "only the decided path is parsed".
- **Check.** The text now reads "…tables before the scope swap, and the fix-up lands before `forest.Parse` decides each point by default."
  - This is an order of issues: (b), the fix-up, before (d), the default flip. The chain has it that way: b553 blocks b761, which blocks b932.
  - It no longer claims that any forest stage runs after a decision.
  - Row C's cell now says the fix-up reads "the parse of the path decided so far, and the path is re-parsed when a decision changes it". That agrees with §2 and the no-forest ruling, and it answers my F4, which D, A and G promoted.

## Revision 4's new text, checked

**"Was:" quotes.** Each matches the accepted M1a text word for word:
- bullet 1 matches line 77 whole;
- bullet 2's second sentence matches line 78 with the parenthetical elided;
- §8's fourth bullet matches the end of line 151;
- row C's cell is unchanged from §1, which matches line 68.

**Row C's "Now:".** True. It matches §2's mechanism and issue b's loop: the fix-up starts from the plain path, decides points in byte order, and re-parses only when a decision changes the path. "One branch is kept per point" is the result, not the work done.

**Bullet 1's "Now:".** True and consistent.
- "Among the readings the lexer emits" puts the claim on the lattice, where it holds whatever the forest keeps. The anti-goal "Perl's reading missing from the token stream" still holds.
- "wherever the loader has read what perl compiled before the point" is §3's own condition. So the limit is lifted only where §3 says perl's branch is given, and §3's heredoc exception no longer contradicts it.
- Kegler's case is the umbrella's defining example of compile-time code that rewrites the symbol table (umbrella line 113), so it is rightly sent to bullet 2.

**Bullet 2's "Now:".** True. It cites `2026-12-14-chart-compile-time-state-amendment.md`, and that citation is sound on two counts:
- That amendment is accepted, at round 7 on revision 8 (`5917614a`), so the accepted M1a cites a decision in force.
- Its §3.3 gives every placement, which closes the gaps in revision 3's two-item list (A-N1 kept; L-N6):
  - an unknown write in the analysed file gives its gap at the write;
  - a module's gap goes at the analysed file's `use` or `no`;
  - a package opened by a load gives its gap at the `use`, `no`, `BEGIN` or `class` statement that led to the load;
  - a package perl fills at start-up gives its gap at the read.

  The last case is a gap at the read rather than at a statement that brought something in. "Its source, where … places it" defers to that rule, so the sentence does not claim more than the cited rule says.

**§8's fourth bullet.** See F-N1 above.

**Unchanged text.** I re-read §2, §3 (the three exceptions, the four differences and the consumer sentence), §4, the Rulings block and the Amends line.
- Each still holds. I confirmed differences 3 and 4 on perl 5.42.0 in round 2, and the consumer sentence in round 3.
- M1a's Amended-by line names every changed text. Its "bullets 1, 2 and 4" means bullet 2's second sentence. That is G4, residual wording, and I agree.

## Residuals

I read every row and promote none.
- G2, P-N6, L-N5, L-N6 and P-N7 are implementation or wording matters. P-N6 and L-N5 are already routed to (c) or to a new issue.
- My own F4 is now held by D (D-N4), A (A-N5) and G (G1), and revision 4 answers it.
- I have no open row of my own to demote.

## Probes

- `sed -n 149p docs/plans/2026-12-14-chart-compile-time-state-amendment.md`: the open-package placement rule.
- `head -3` of the same file: "Status: accepted, 2026-12-14 … revision 8 (`5917614a`)".
- `sed -n 76,79p` and `sed -n 151p` of the M1a design: the quoted lines.
