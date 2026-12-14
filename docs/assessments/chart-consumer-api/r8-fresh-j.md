# Round 8, participant J

**Revision read:** `779af97f`. I compared it with `52a18bb4` (`git diff 52a18bb4 779af97f -- docs/plans/`) and read the ledger's Round 7 section.

## Recommendation: modify

I release J9. K1's answer, the new first bullet of §5.2, leaves an older sentence in §8 that says the opposite. A builder who reads §8 would build per-site choosing, which is the thing perigrin just ruled out. The fix is one clause.

## J9: released

G5 now says that the known-miss list governs the infer ratchet, `TestCheckCommandOnLoweredTree`, `TestLSPDiagnosticsMatchGolden` and the `calls/imported_block.pl` pin. Each test skips a listed miss and fails if that miss starts matching. Those are the tests I named, and every one of them reads the perl-recorded goldens with no `matching.txt` filter. With that, a G1a miss that changes a diagnostic has a path that is allowed: the golden stays as perl wrote it, the fixture is listed, and `make test` stays green. Because each test also fails when a listed miss starts to match, the list cannot hide a fix. The list's home and format are left to refinement (R12a/J-R9), which is right.

## Blocking

### J10. §8 still has `infer` choose where a feature is "maybe", against §5.2's new "`infer` never chooses a fact"

- **Section:** §8, the bullet "The chart's `resolve` stays", against §5.2's first bullet.
- **Evidence at 779af97f:**
  - §5.2: "**`infer` never chooses a fact.** … Where the loader cannot detect a fact (§5.2a's "maybe" list), that is reported as a diagnostic at the `use`, and the sites resting on it are unsettled together, as one unknown; neither a type error nor any other site picks a value for it." This is perigrin's ruling: "we aren't guessing we need to parse the use line and detect the facts it brings".
  - §8: "Where `resolve` cannot tell (`fs.Maybe`: a feature an import may have turned on), it keeps both, and **`infer` chooses**."

  `fs.Maybe` after loading is exactly a fact the loader could not detect. One section says `infer` chooses there; the other says nothing picks a value. Read from §8, a builder applies §5.2's per-node rule-out at each such site, which includes type errors. That is the per-node behaviour K1 showed perl cannot produce: one site settled "on", another "off", from a single unknown `use`. perigrin rejected that framing ("Neither seems correct").
- **Fix:** in §8, replace "it keeps both, and `infer` chooses" with: "it keeps both; the sites resting on that fact are unsettled together, as §5.2 says, and `infer` does not choose between them."

  For the same edit, two more sentences restate the old frame:
  - §5.2a, "maybe" bullet: "Those keep both readings and reach `infer`." Adding "unsettled together (§5.2)" would close it.
  - §5.2, "The cost of "type errors too"": "It arises wherever declarations leave more than one reading: … 2,275 sites". Under the new bullet, type errors no longer choose at sites that rest on an undetected `use` fact, so the cost applies only to multi-reading sites that rest on no such fact, for example J-R1's `()`-sub readings and J-R2's `sub` names. This one is not blocking, because it states a cost rather than an instruction, and K-R3 already covers its wording. It is worth fixing in the same commit.

## Residuals

| id | section | finding | goes to |
|---|---|---|---|
| J-R12 | §5.2 vs G8 | The text does not say whether a site resting on an undetected fact also gets G8's per-site diagnostic, or only the one at the `use`. It also does not say what such a site is typed as: the join of its readings, or opaque. "One unknown" suggests one diagnostic at the `use` that names its dependent sites. | A's refinement |
| J-R13 | §5.2, "whether a name is a sub" | Settling this in `resolve` means lifting today's shortcut for qualified names (`resolve.go` `lookup`: "a module's subs are seen only through the names it imports, so a qualified name … keeps every reading"). Chalk's largest kind, 812 `Foo::Bar->new` sites, rests on it. The loader has to report each loaded package's defined subs, not only its exports. | A's refinement |
| J-R14 | §5.2, F14 | After an unreadable `use`, every signatured sub rests on one undetected fact ("maybe off"). The whole file's subs then become one unknown. That is now a diagnostic at the `use` rather than G8 noise, but analysis of every such file is weakened. This is F14's cost under the new frame, and should be measured with it. | perigrin, after measurement (with F14) |

J-R1 to J-R8, J-R10 and J-R11 stand as recorded.

## Not examined

I ran no tests. I did not re-read §5.1's marks against the new "unsettled together" state.
