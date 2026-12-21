# Round 5, participant D (direction): M1a §4.2 row C amendment

**Recommendation:** accept.

**Read:** `docs/plans/2026-12-21-chart-m1a-fixup-compile-order-amendment.md` at revision 5, commit 847c843b (blob b494d783), on branch `docs/assess-m1a-fixup`. I read the subject first and the diff last. The diff touches only the status line and the Now text of §5's bullet 1, as the brief says.

## Releases

**D-N5 (residual, mine) is released.** I asked for bullet 1 to point to the exceptions in the amendment's §3, because once the amendment is applied the bullet sits in M1a, which has no such list.

Before checking whether the fix landed, I asked what else it would have to do:
- The pointer has to name the file, because M1a has a §3 of its own.
- It has to cover all three exceptions, not only unknowable facts. The three are: a fact taken as absent, heredoc bodies, and the no-forest gap.
- It must not contradict the next bullet, which handles unknowable declarations.

The pointer now reads "except where `2026-12-21-chart-m1a-fixup-compile-order-amendment.md` §3 says it does not". That names the file and covers §3's whole list. The pointer and the next bullet overlap on unknowable facts, which §3 also lists. They give the same disposition there, so the overlap does not contradict anything. My bar is met. I asked for this change, so I may be inclined to find it met. I checked the pointer against §3's text, not only against my own wording.

I hold no blocking finding.

## New findings

**D-N7, residual (wording).** After the insertion, "…except where … §3 says it does not, which lifts the umbrella §4.2's stated limit for those sites" lets "which" read as if the exception lifts the limit. Only the main clause makes sense as the thing that lifts it, so the sentence is not false. A semicolon before "which", or "This lifts…", would remove the ambiguity.

No new blocking finding.

## Promotions

None. Nothing in the ledger changed since round 4 except A-N6, which is A's to score.

## Findings, round 5

| id | class | status |
|---|---|---|
| D-N5 | residual | released |
| D-N6 | residual | open (wording) |
| D-N7 | residual | open (wording) |
| D2–D6 | residual | open |
