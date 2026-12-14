# Second confirmation round, participant J

**Read:** `git diff ac3e083b e3dd4f0a -- docs/plans/`.

## Recommendation: modify

I release J11, and J-R15 is answered. The new "what does perl do?" bullet in §5.2a makes "perl cannot locate the module" refuse the whole file. But it gives the loader no way to tell perl's "Can't locate" from its own failure to find a module. On chalk's own `script/`, which G1 requires to be accepted, the difference decides whether 14 of 20 files are refused.

## J11: released

G5 now allows a golden to change "where a `use` gains §5.2a's diagnostic (perl's "Can't locate", or a loader gap)". That covers both the new loader-gap diagnostic and the new refusal, so `lib_baseline.txt` may change, with its reason.

## J-R15: answered

"G1 holds unchanged; a gap A cannot close that costs an oracle site is a stop to perigrin, as M1a treats a refused module." That is the disposition I asked for.

## Checked and true on perl 5.42.0

- An imported `frob` with no prototype: `frob "bad", 2` deparses to `frob('bad', 2)`.
- An undeclared `croak "bad"`: "String found where operator expected (Do you need to predeclare "croak"?)", then a syntax error.

## Blocking

### J12. "A module perl cannot locate" is not something the loader can observe, and the literal reading refuses chalk `script/` files that perl compiles

- **Section:** §5.2a, the "Each case is answered by what perl does" bullet; §5.2's first bullet; G1 ("Every file of chalk's `lib/` and `script/` is accepted").
- **Defect:** the bullet splits a module the loader does not find into two cases with opposite outcomes:
  - "A module perl cannot locate … the loader, searching perl's own `@INC`, reports that error there and the file is refused as perl refuses it";
  - "Where the loader fails to detect what perl would … that is the loader's gap": the source is taken as absent, with a diagnostic, and the file is kept.

  Which case applies depends on perl's `@INC` at compile time. That `@INC` depends on things the loader does not model and the design does not mention: `use lib` (a quiet pragma the loader skips, `internal/chart/load/exports.go`), paths relative to the process's working directory, `FindBin`, `-I`, and `PERL5LIB`. `psc check` itself says "@INC is PERL5LIB alone" when it has no resolved perl (`internal/psc/check_command.go`). A builder who reads "searching perl's own `@INC`" as "the roots `psc` searches" will refuse every file in which the loader does not find a module. That includes files perl compiles.
- **Evidence:** chalk `script/probe-ir.pl` has `use lib 'lib'; use lib 't/bootstrap/lib'; … use TestPipeline …`. From chalk's root, `perl -c script/probe-ir.pl` gives "syntax OK". From `/tmp`, the same command fails with "Can't locate Chalk/MOP.pm in @INC". I searched `chalk/lib` and perl's own `@INC` with `load.Load`, using a throwaway probe in a scratch copy of the tree. **14 of chalk's 20 `script/` files** leave a module "not found" (`TestPipeline`, `TestXSHelpers`, `Chalk::CodeGen::Harness::T2Case`, which live under `chalk/t/…/lib` and are reached through a relative `use lib`). Under the literal reading, all 14 are refused, and G1's "every file of chalk's … `script/` is accepted" fails at A. Under the other reading they are loader gaps and are accepted. Only the author can say which reading is meant.
- **Fix (author's decision, one or two sentences):** say how the loader stands in for perl's `@INC`. For example: the roots `psc` searches, plus `use lib` (and `FindBin`) modelled relative to the file's directory or a stated project root. Then say that a module not found under that model is perl's "Can't locate" (refused) only where the model is complete for that file. Otherwise, for example after a `use lib` it cannot evaluate, it is a loader gap. Either way, chalk's `script/` has to come out accepted, or G1 has to say how such a file is treated.

## Residuals

| id | section | finding | goes to |
|---|---|---|---|
| J-R17 | §5.2a, §5.3 (between A and B) | Refusing a whole file for a module that cannot be located also refuses it for a `psc` user whose dependencies are not installed. Until B, that file gets no other diagnostic. This is perl's behaviour, as ruled, but it is a large usability cost, the F14 cost in a new form. Measure it on chalk and T1 at A's start. | perigrin, after measurement |
| J-R18 | §5.2a | "A string `eval` at run time brings nothing, as in perl" follows a list that names "a string `eval` or `BEGIN` block" as a loader gap. Say "a string `eval` run at compile time (in `BEGIN`)" in the gap list, so the two clauses cannot be read as overlapping. | refinement (wording) |

J-R1 to J-R12, J-R14 and J-R16 stand as recorded.

## Not examined

Everything outside this diff. I did not check T1 or the oracle corpora for the same `use lib` pattern.
