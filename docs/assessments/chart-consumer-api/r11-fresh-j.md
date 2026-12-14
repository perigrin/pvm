# Round 11 (third confirmation), participant J

**Read:** `git diff e3dd4f0a 7034dc0d -- docs/plans/` only (one paragraph of §5.2a).

## Recommendation: accept

## J12: released

The loader now searches `@INC` "as perl would have it for this invocation": `psc`'s roots, then `use lib` and `BEGIN { unshift @INC, ... }` earlier in the file, then the resolved perl's default. "Can't locate" applies only "when neither holds and the loader knows that whole `@INC`". Otherwise a miss is a loader gap. That is the distinction I asked for, and the fallback is safe: wherever the loader is unsure, a file is kept, never refused. chalk `script/probe-ir.pl`'s `use lib 't/bootstrap/lib'` is a literal argument. For an invocation from chalk's root, which is where `perl -c` gives "syntax OK", the loader finds `TestPipeline`. From elsewhere, perl's own answer is also "Can't locate" (observed from `/tmp`). Both outcomes are now what perl does for that invocation.

J-R18 is answered ("a string `eval` run at compile time").

## Checked on perl 5.42.0

`perl -Mstrict -c -e 'my $x; foo(1); Foo->new; foo $x;'` gives "syntax OK". This bears out "`foo(1)`, `Foo->new` and `foo $x` compile undeclared".

## New blocking findings

None.

## Residuals

| id | finding | goes to |
|---|---|---|
| J-R19 | A relative `use lib` path resolves against the invocation's working directory. Say so, and run G1's chalk measurement from chalk's root, or the 14 `script/` files that reach `t/…/lib` this way will measure as refused. | A's refinement |
| J-R20 | `psc`'s roots include the file's directory and "the project's `lib`", which perl's `@INC` does not have (no `.` since 5.26). They only add places to look, so they never refuse a file perl compiles. They can, though, miss a "Can't locate" that perl reports. Define "the project" and record the looseness. | A's refinement |

Earlier residuals stand as recorded.
