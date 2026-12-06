# chart-string-token-class chain export

`milestone.json` and `issues.json` hold the output of two commands:
- `git zhi milestone show chart-string-token-class --format json`
- `git zhi issue list --milestone chart-string-token-class --all --format json`

This export was taken on 2026-12-06, at close:
- both issues are `done`;
- the milestone is `completed`, and its verify gate passed 13 of 13 criteria;
- crochet:review passed at round 2 (`../review/`);
- the postmortem is in `docs/postmortems/chart-string-token-class.md` and is attached to the milestone.

The export taken after crochet:chain-review (`../chain-review/`) is in git history.

The milestone has two issues:
- `01a2481e` pins the prune's Leo and branch-set `advanced = true` paths. It was filed by crochet:review of `chart-prune-at-recognition` as finding Q1.
- `01a2200c-112e` makes the lexer classify string, heredoc and readline tokens by toke.c's rule (perigrin, 2026-11-28, option B). Its criteria were reworked against the prune milestone's baseline, `a5085fb0`, as perigrin's 2026-12-05 sequencing ruling ("Prune first (Recommended)") required, and then repaired by chain-review.

The chain itself, `refs/zhi/*`, cannot be pushed from these sessions. These files are the durable copy.
