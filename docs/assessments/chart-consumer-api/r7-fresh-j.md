# Round 7, participant J

**Revision read:** `52a18bb4`. Only G5 changed from `3b5ec2f2` (`git diff 3b5ec2f2 52a18bb4 -- docs/plans/`).

## Recommendation: modify

The change has one sentence missing. G5 now keeps a G1a miss out of the goldens under `internal/infer/testdata/lowered`, but two `psc` tests read those same goldens for every fixture and do not consult `matching.txt`. Followed literally, the new G5 leaves the builder with no move that is allowed: `make test` stays red. Everything else in the change is true to the code.

## What the change says, and what is true

- "`internal/infer/testdata/lowered`, whose goldens are written from what perl does": **true by the code's own convention.** `internal/infer/golden_test.go` says: "A new fixture's golden is written by hand, from what perl does with the fixture", and "A golden is never edited to make a fixture match".
- "the fixture leaves `matching.txt`": **the infer ratchet allows this.** `TestLoweredGoldenRatchet` fails a fixture that is listed and does not match, and only logs one that is unlisted and does not match ("does not match yet"). Today all 227 fixtures are listed, so every fixture matches.
- "listed as a known miss with its reason": **no such list exists today.** A builds it. Where it lives is A's choice (J-R9).

## Blocking

### J9. G5 vs `make test`: two `psc` tests compare every lowered fixture against its golden

- **Section:** §3 G5, the new sentences; §7 (`make test` passes before every commit).
- **Defect:** G5 says a G1a miss "never edits a golden that records perl's answer (`internal/infer/testdata/lowered`) … the fixture leaves `matching.txt`". Leaving `matching.txt` only quiets `TestLoweredGoldenRatchet`. Two tests in `internal/psc` read the same `.golden` files for **every** fixture, with no `matching.txt` filter, and assert that the `diag` lines are equal:
  - `TestCheckCommandOnLoweredTree` (`internal/psc/check_command_test.go`) globs `../infer/testdata/lowered/*/*.pl`. For each fixture it runs `psc check` and asserts that no golden `diag` line is missing and no extra line is printed.
  - `TestLSPDiagnosticsMatchGolden` (`internal/psc/lsp_inference_test.go`) globs the same fixtures and asserts that the LSP reports exactly the golden's `diag` lines.

  (`TestCheckGoldensUseResolvedParse` also pins `calls/imported_block.pl` to `matching.txt`.)

  So a G1a miss that changes a fixture's diagnostics turns both tests red. G5's other clause, "Goldens that record what `psc` reports change with the reason", gives no way out: these tests have no golden of their own, because they read the perl-recorded one. That leaves the builder three options, each of which builds the wrong thing:
  1. edit the perl-recorded golden, which G5 forbids;
  2. skip or relax the fixture in the `psc` tests, a change G5 does not admit and the anti-workaround rule in `CLAUDE.md` would catch;
  3. commit with `make test` red, which §7 forbids.

  A miss that changes only `sym` lines does not reach these tests. A miss that changes a diagnostic does, and "type errors too" changes diagnostics by construction.
- **Fix (one sentence in G5):** say that the known-miss list governs every test that reads these goldens. A listed fixture is held to its golden in none of them: `TestLoweredGoldenRatchet`, `TestCheckCommandOnLoweredTree`, `TestLSPDiagnosticsMatchGolden`, and `TestCheckGoldensUseResolvedParse`'s pin. Better still, those tests assert what `psc` reports for a listed fixture against the miss as recorded, so a further change is still caught. Either way, the decision has to say it, because refinement cannot relax an exit row (I1).

## Residuals

| id | section | finding | goes to |
|---|---|---|---|
| J-R9 | G5 | The known-miss list does not exist. A has to choose where it lives and its format, for example beside `matching.txt`, with one reason per line. Pair it with the ratchet: a listed fixture that starts to match again should fail until it moves back into `matching.txt`, so the list cannot hide a fix. | A's refinement |
| J-R10 | G5 vs G1a | The lowered fixtures are not oracle corpora (G5-oracle, round 5). So "this mismatch is a G1a miss" is the builder's own judgment: perl's answer is in the golden, but whether the cause is `infer`'s pick or some other defect is not graded. Record in each list entry the reading `infer` kept and the reading perl takes, so the claim can be checked. | A's refinement |
| J-R11 | G5 | "the one way that list may shrink" contradicts the ratchet's own comment, "it only grows" (`golden_test.go`). Update the comment in the same commit. | A's refinement |

J-R1 to J-R8 stand as recorded in the ledger's Round 6 section.

## Not examined

I ran no tests. I did not check whether any goldens outside `testdata/lowered`, such as the psc testdata and e2e check goldens, also read perl-recorded answers.
