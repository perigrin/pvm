# Round 9 (confirmation), participant L

**Read:** `git diff 779af97f ac3e083b -- docs/plans/` only, plus the ledger's Round 8 lines on perigrin's ruling. I probed the chart and perl 5.42.0 once each, read-only. The probe was a `go run -overlay` driver over `forest.Parse`, kept in the scratchpad; nothing in the repository was written.

**Recommendation: modify.** I release L1. I raise one blocking finding, L2, which comes from the new "taken as absent" text. It is a consequence of a ruling, so it goes to perigrin rather than being mine to fix.

## L1: released

§5.2a now tags "every sub it defines, in any package" and cites the 5.42.0 deparse. A lifts `resolve`'s shortcut for qualified names. That is the fix I asked for. The 812-site population is now settled in `resolve` rather than chosen by `infer`.

## Blocking

### L2: "taken as absent" refuses the whole file, which the design describes as a diagnostic at the `use`

**Sections:** §5.2 ("What the loader cannot detect is taken as absent … and the `use` gets a diagnostic saying what could not be read") and §5.2a ("Each gets a diagnostic at its source, and `resolve` settles every 'maybe' … as if that source brings nothing undetected").

**The defect.** The text says the consequence of an undetected fact is one diagnostic at its source. For a sub an unreadable module exports, the consequence is that the chart refuses the file. If the export is taken as absent, its name is undeclared at the call site, and perl gives no reading at all for an undeclared word in list-operator position followed by a term. `resolve` then leaves no derivation. In perigrin's words, the absent reading is not the "existent" one: it does not exist either.

**Evidence** (chart at the worktree, empty `Scope` standing for "brings nothing"):

| source | chart |
|---|---|
| `croak "bad";` | refused, `scope`, byte 0 |
| `use Carp; croak "bad";` with Carp's export absent | refused, `scope`, byte 10 |
| `use Unread; frob "bad";` | refused, `scope`, byte 12 |
| `use Carp; croak "bad";` with `croak` imported, prototype unknown (today's handling of an Unread import) | accepted |

perl 5.42.0 agrees that nothing-imported is a compile error: `perl -c -e 'croak "bad";'` gives `String found where operator expected (Do you need to predeclare "croak"?) … syntax error`.

**Consequence if it ships as written.**
- Any file that calls an unreadable module's export as a list operator is refused at that call, and that covers every non-core module a `psc` user has not installed.
- Under §5.3 ("`psc check` reports the refusal and no other diagnostic for that file") the file loses all of its analysis, not one diagnostic at the `use`. That holds before B, and after B it becomes whatever recovery makes of the site.
- The builder will build the ruling faithfully, then find that the outcome contradicts the sentence describing it. On their own they cannot choose between refusing the file and keeping the name as a sub of unknown shape, which is what the loader does know: a `use` brought some import it could not read.
- The same holds wherever the orchestrator extended the rule beyond an unreadable module: an untaggable `import`, `feature->import(@list)`, a string `eval` or a source filter that brings a sub or a feature some later syntax needs.

**Fix (author and perigrin).** Take the consequence to perigrin with the probe above. Then write one of these into §5.2:
- **(a) Refusal is accepted.** "Where a site parses only with an undetected fact, the chart refuses the file there (`scope`); `psc` reports that refusal and the `use`'s diagnostic." Name the cost beside "Keep, report the misses".
- **(b) An unread name is a sub of unknown shape.** "An undetected *export* is taken as a sub of unknown prototype, not as absent; an undetected *hint* is taken as absent." This is today's handling, and the chart accepts it.

Either is one sentence. As written, the text promises a diagnostic and delivers a refused file.

## Residuals

| id | section | residual | goes to |
|---|---|---|---|
| L-R5 | G1, §6 | Taking an undetected fact as absent removes perl's reading from the forest wherever the loader is wrong (a string `eval` that does define a sub). G1's "perl's reading is always among the forest's readings" and the anti-goal "`oracle-wrong` above 0 … at any point" no longer hold by construction. They now hold only if no oracle site rests on an undetected fact. `rebased-sites.txt` is empty today, so this may be 0. Measure at A's start; if it is not 0, it is J-R3's question for perigrin. | A's first measurement |
| L-R6 | §5.2a | "Applying this beyond an unreadable module is the orchestrator's reading of the ruling." It is marked as a call, which is honest. L2's consequence is wider under it. | perigrin, with L2 |
| L-R1, L-R2, L-R3 | | L-R1 (agreeing unsettled sites) is overtaken: no site is unsettled now. L-R2 (a `use` diagnostic that G5 does not name) stands. L-R3 (subs defined by `require`, `do FILE` or a glob assigned in `BEGIN`, which no `use` brings) stands. | as before |

## What I did not examine

- Anything outside the diff.
- Whether chalk or the conformance corpus has a site that needs an undetected export. The oracle was not run.
