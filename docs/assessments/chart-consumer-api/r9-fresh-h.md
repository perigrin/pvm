# Confirmation round, participant H: chart-consumer-api

**Revision read:** `ac3e083b`. I read `git diff 779af97f ac3e083b -- docs/plans/` and the ledger's Round 8 section.

## Recommendation: modify

I release H2. I raise one new blocking finding, H3, which this diff introduces.

## H2: released

- §8's `resolve` bullet now says every `fs.Maybe` is settled in `resolve`, by the loader's tags or as absent. That agrees with §5.2.
- The anti-goal adds "never for a fact a `use` brings".
- No sentence left in the design has `infer` choosing a fact.

## L1's answer: checked

The loader now tags every sub a module defines, in any package. The design's perl claim holds on 5.42.0:
- `Foo::Bar->new` deparses to `'Foo::Bar'->new`;
- after `sub Foo::Bar {}`, it deparses to `Foo::Bar()->new`.

## Blocking

### H3: "taken as absent" makes the gated `oracle-wrong` 0 unreachable where the loader cannot read or tag a module perl did load (§5.2, §5.2a, §8 against G1 and the anti-goal)

**What the diff says.** What the loader cannot detect is taken as absent, and the forest is built "as if that `use` brings nothing undetected". §5.2a extends this, as the orchestrator's reading, to:
- an `import` the loader cannot tag;
- run-time arguments;
- string `eval`;
- calls through a variable;
- source filters.

**What is unchanged.** G1 gates `oracle-wrong` at 0 over the forest. The anti-goal forbids `oracle-wrong` above 0 "at any point".

**Why the two conflict.**
- In the oracle corpora, perl compiled every graded file, so perl did load each module and saw what it brought.
- When the chart's loader cannot read or tag such a module, the forest is now built without that module's fact. Wherever the fact changes the reading, perl's reading is no longer in the forest, so the site grades as wrong. Examples of such a fact:
  - an exported sub making `foo $x` a call;
  - a sub defined in another package making `Foo::Bar->new` a call;
  - a feature the module turned on.
- Today `oracle-wrong` is 0 only because the loader's `Unread` result means "a word after Pos cannot be known" (`internal/chart/load/load.go`). `resolve` then keeps every reading of such a word, and `featuresAfter` marks features "maybe".
- The ratchet already traces lost sites to these gaps: `lostCause` in `internal/chart/cmd/ratchet/oracle.go` lists "unread", "refused" and "skipped BEGIN" causes, and `oracle-grade` prints an `unreadable` count. So these gaps occur in the corpora today.

**Consequence if it ships.** A builder who implements the ruling faithfully turns those sites into `oracle-wrong` and fails G1 and the anti-goal. The only ways back to green are:
- re-introducing "keep both", which the ruling forbids;
- widening the loader until it misses nothing, which is unbounded for string `eval`, source filters and computed arguments.

Neither is a choice the builder may make.

**Fix (the author's, perhaps perigrin's).** Make G1 and the anti-goal state how a site whose perl reading rests on a fact taken as absent is counted. One natural form, using the mechanism the ratchet already has:
- such a site is graded apart, as a loader gap;
- it is listed with the `use` diagnostic that caused it, traced by `lostCause`;
- `oracle-wrong` stays 0 over every other site.

This is a consequence of perigrin's ruling, so it may need his word. I raise it as a conflict the ruling creates, not as a defect in the ruling.

## Residual

- **H-R14.** Taking an untaggable `import` as absent reverses today's "maybe" for modules that `psc` users rely on and the loader cannot tag fully, such as flag-driven importers. A's start should measure how many chalk and T1 sites change reading because of it. The extension beyond an unreadable module is the orchestrator's reading of the ruling, and that figure is what perigrin would need to confirm it.

## What I did not examine

- Anything outside the diff.
- I did not measure how many oracle sites rest on unread or untaggable imports.
