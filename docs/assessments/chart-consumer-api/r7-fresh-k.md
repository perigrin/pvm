# Round 7, fresh participant K

**Revision read:** `docs/plans/2026-12-13-chart-consumer-api-design.md` at 52a18bb4 (worktree HEAD e4635fa3 changes only the ledger). I also read the brief, the ledger for rounds 1 to 6, and rulings.md (2026-12-06 onward).

**Recommendation: modify.** I raise one blocking finding. It is a missing decision about the unit `infer` chooses over, and it touches §5.1's interface, which A builds first and which §5.1 says later work must not change.

## Blocking

### K1: §5.2 and §5.1 do not say whether `infer` chooses per node or per unknown fact

**Section:** §5.2 ("At a node with several readings …"), G8, and §5.1 (marks).

**The defect.** §5.2 describes the choice node by node. At each multi-reading node, `infer` keeps the readings consistent with declared facts and type errors. G8 then fires per node.

But most of the forest's ambiguity is not local. Each multi-reading node is one projection of an unknown fact shared by many nodes:
- a hint marked "maybe" over its span (§5.2a: the lexer emits both readings of every token that the feature decides);
- whether a name is a sub at a position, which `resolve` marks `unknown` for "an XS sub's shape, a qualified name the file does not declare" (`internal/chart/forest/resolve.go`, the const block above `resolver`). This is the source of §2's 812 chalk sites.

perl fixes each such fact once for its whole span. The forest packs each site separately (§5.1: "the forest's no-pointer layout", one set of readings per node), so it does not record that site 1's "on" reading and site 2's "on" reading stand or fall together.

Built as written, node-local choice gives three things a builder would not intend:

1. **Combinations perl cannot produce.** Observed on perl 5.42.0 and the chart at 52a18bb4 (a `go run -overlay` driver over `forest.Parse` with an empty Scope; nothing was written to the repo):
   - `use Unread; sub f :prototype($) ($x) { $x } sub g ($;$) { shift } 1;` is accepted by the chart (8 readings over 6 statements).
   - perl refuses it under both values of the feature. With signatures off, `syntax error … near ":prototype($) ("` at f. With signatures on, `Illegal character following sigil in a subroutine signature` at g.
   - Each node holds one reading after `resolve`, so `infer` sees nothing to choose, G8 never fires, and `psc` reports a clean file. The forest admits "on at f, off at g", and nothing in the design ever checks the two together.
2. **G8 noise where perl has already decided.**
   - In `use Unread; sub f :prototype($) ($x) { $x } sub h ($x) { $x }` without `strict`, f has only its signature reading. So if the file compiles, signatures are on.
   - h keeps both readings: a signature, or a prototype `($x)` with a global `$x`. They disagree on the analysis, so G8 fires at h.
   - G8 then names "the declaration to add to a `.tpm`" for h, when the deciding fact is a hint that f has already settled.
3. **Inconsistent picks across sites.** "Type errors too" can rule out the sub reading of `Foo` at one site and the bareword reading at another site, with no declaration in between. The CST then records `Foo` as two things that perl treats as one.

**Why it blocks rather than going to refinement:**
- Choosing per fact needs each reading to carry the unknown it rests on (which "maybe" hint, with its `use` position, or which name at which position). That is an interface property.
- §5.1 lists marks only as "a damaged region (M3) and anything else the parse knows it does not know", and says later work "changes what sits behind the interface, never the interface".
- A builds the API first. If the unit is the fact, an API built from today's text has to change later. If the unit is the node, that is a cost perigrin's "Keep, report the misses" was not shown. Its measured size (2,275 sites) counts sites, not unknowns.
- Either way, only the author or perigrin can choose.

**Fix (one sentence, either way):**
- **(a) Per fact.** In §5.2: "Readings that rest on the same unknown, a 'maybe' hint over its span or whether a name is a sub at a position, are chosen together: `infer` keeps only combinations consistent with one value of each unknown, a value no combination survives is ruled out, and G8 names the unknown, not each site." In §5.1's marks: "each reading names the unknown it rests on".
- **(b) Per node.** In §5.2: "Each node is chosen alone, even where several rest on one unknown. Inconsistent combinations are possible, are counted by G1a, and G8 fires per site." Then take that cost to perigrin.

## Residuals

| id | section | residual | goes to |
|---|---|---|---|
| K-R1 | §5.2 | The carve-out from "type errors too" names only strict subs. But `Global symbol "$x" requires explicit package name` (strict vars) and strict refs are also perl's own compile errors, not type errors. In K1's example this decides whether h's traditional reading is ruled out (a silent pick) or survives (G8). By analogy with "No, report it (Recommended)" they should be reported and never used to prefer a reading, but that is unsaid. Observed on 5.42.0: `use strict; sub f ($x) { $x + 1 }` with no signatures gives the strict-vars error. | A's refinement; perigrin if the analogy is doubted |
| K-R2 | §5.2a, G1 | A two-way "maybe" lets the forest accept files that perl refuses under every value of the hint (K1 item 1). After A this raises `chart-accepted-perl-refused`. G1 does not gate that key, so the rise should be measured with R2 at A's start. | A's first measurement |
| K-R3 | §5.2 vs §5.2a | §5.2 asserts that the tags "barely reduce" the 2,275 sites, while §5.2a measures that "at A's start". The assertion comes before its measurement. This is wording only. | refinement |

## What I did not examine

- G2, G3 and B's recovery claims.
- The ratchet and oracle figures (I did not run them).
- The §2 counts beyond the import table, which matches `grep` of production importers of `internal/parse`. `internal/parse/cmd/subject` is parseoracle's subject, as §2 says.
- Whether `infer` today emits any strict-vars diagnostic. It appears not to, since none was found in `internal/infer`, so K-R1 may also be new work.
