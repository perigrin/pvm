# Round 4, participant P (perl 5.42.0 semantics)

**Recommendation:** accept. P-N5 is released. I raise no new blocking findings and promote no ledger row.

Revision read: `docs/plans/2026-12-21-chart-m1a-fixup-compile-order-amendment.md` at commit `373d30ea`, blob `b845be1f`, on branch `docs/assess-m1a-fixup`. "Was:" quotes were checked against `64420d21`.

## P-N5: released

**What else the fix had to change.** §8's fourth bullet could not forbid the forest the fix-up reads. The row C cell's "only the decided path is parsed", which is F4 and was promoted as A-N5 and G1, had to stop saying the same thing. And neither could contradict §3's no-forest exception or §2's re-parse.

**Score.**
- Row C's Now reads: "…the fix-up decides each point … reading the parse of the path decided so far, and the path is re-parsed when a decision changes it". That is what the fix-up does: resolve's lookup reads a forest, and the spike's `forest.SpikeLookup(tab, file.Forest, …)` does the same.
- §8's Now reads: "the fix-up lands before `forest.Parse` decides each point by default". That is now an order of issues, (b)/(c) before (d), and no longer an ordering of stages.
- Both now agree with §3's "the file's plain path has no forest" exception.

The bar is met. I set the bar ("before any forest stage reads the decided path"), and revision 4 took a different route that also removes the contradiction, so my bias toward my own wording does not apply here.

## Revision 4's new text, in my lens

- **Bullet 1, Now.** "keeps the reading perl's compile order gives wherever the loader has read what perl compiled before the point". This is §3's own qualifier. It covers the heredoc case, including a point on the marker line decided by code in the body (round 3's h4–h6), and also Kegler's case through bullet 2. It no longer contradicts §3 or bullet 2. Re-run on 5.42.0:
  - Kegler's case gives `whatever(/ 25 ; # /)` for one BEGIN branch and `(&whatever() / 25)` for the other.
  - h4 gives `foo(/ 2; #/)` on the marker line.
- **Bullet 2, Now.** "sits at its source, where `2026-12-14-chart-compile-time-state-amendment.md` places it". That amendment is accepted (round 7, `5917614a`). Its §3.3 places gaps at the write in the analysed file, and at the analysed file's `use`/`no`/`BEGIN`/`class` for a module's writes. That covers what I found in perl: a BEGIN string eval, a glob write in BEGIN, `set_prototype` in BEGIN, and an attribute handler, which perl runs as an implicit `use attributes`. Citing the accepted rule instead of a list removes the enumeration A-N1 and I had each challenged. There is no false claim left.
- **Row C, Now.** "under the declarations and features in force at its byte (§5.5)". Inside a heredoc body that is byte position, not compile order, but §3 names that exception, so the two are consistent.
- **"Was:" quotes.** Unchanged from revision 3 except where noted, and each still matches `64420d21` word for word. That includes bullet 1 whole, bullet 2, both fragments of bullet 4, and §8's fourth bullet.
- **§3.** Unchanged. The three exceptions and the four listed differences still hold against perl 5.42.0, from my probes in rounds 1–3.

## Unchanged paragraphs

§2, §4, §3's consumer sentence and the spike sentence read correctly on their own terms.

## Ledger

I read every row from rounds 1–3.
- **None promoted.** L-N5 (the loader reads no code in a heredoc body) predates the amendment, and §3 names it as an exception; it goes to a new issue. G3 (a nested BEGIN before a point in the same statement, my P4 in another form) is a test for (c).
- **My own rows stay residual:** P2, P3, P4, P-N4, P-N6 and P-N7. P-N7 is largely answered by bullet 1's new qualifier, but §3's wording is unchanged.

| id | class | status |
|---|---|---|
| P-N5 | blocking | released |
| P2, P3, P4, P-N4, P-N6, P-N7 | residual | unchanged |
