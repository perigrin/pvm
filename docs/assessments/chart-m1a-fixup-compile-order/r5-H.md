# Round 5, participant H: M1a fix-up amendment

**Recommendation:** accept. No blocking finding, new or held.

Revision read: `docs/plans/2026-12-21-chart-m1a-fixup-compile-order-amendment.md` at commit `847c843b`, blob `b494d783`. I checked `git diff 373d30ea 847c843b -- docs/plans/`. Only two lines change: the status line, and the "Now:" text for "What follows" bullet 1.

## The change

Bullet 1's Now adds "except where `2026-12-21-chart-m1a-fixup-compile-order-amendment.md` §3 says it does not".

- **The sentence is true.** The amendment's §3 names three places where the mechanism does not give perl's branch:
  1. a deciding fact that cannot be known;
  2. a heredoc body;
  3. a plain path with no forest.

  Bullet 1 previously claimed perl's reading "wherever the loader has read what perl compiled before the point". That was too broad for limits 2 and 3, and the exception now covers them. In round 4 I confirmed the heredoc limit on perl 5.42.0: a BEGIN in a heredoc body declares `foo` before perl lexes the earlier `foo / 25`.
- **It names the file, not "§3".** That is right. Once the text sits in M1a, a bare §3 would point at M1a's §3, "The exit bar".
- **It contradicts nothing.** The first limit is also the subject of "the next bullet applies". The overlap is redundant but consistent: both say that case is decided with the fact taken as absent.
- **The status line** now lists revision 5 as answering A-N6, which is the only change.

## Releases and promotions

I raised no blocking finding in round 4, so I release none. I promote nothing.

## New residuals

- **H4, residual, bullet 1's Now.** The sentence now reads "wherever …, except where … says it does not, which lifts the umbrella §4.2's stated limit for those sites". "which" is two clauses away from what it refers to. Splitting it into two sentences would read more easily. This is wording only; the claim is not wrong.

My round-4 residuals H1 to H3 stand, unchanged.
