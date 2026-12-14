# Second confirmation round (round 10), participant P (perl semantics and direction)

**Read:** only `git diff ac3e083b e3dd4f0a -- docs/plans/`, as asked.

**Recommendation: modify, by one phrase.**

- I release P23.
- The three perl claims hold on 5.42.0 as examples.
- One clause in the new §5.2a generalises from its example to a rule perl does not follow (P25). A builder taking it literally would report compile errors perl does not raise.

All observations below are on **perl 5.42.0** (`/opt/perl-5.42.0/bin/perl`). The probe module `My/Frob.pm` is in `/tmp/claude-0/-home-user/f57559af-f6d7-50b1-b4d1-2c3218e70a25/scratchpad/assess-cca/perl/lib/`.

## P23: released

**My bar.** G1 ("perl's reading is always among the forest's readings", gated at 0) and §7 contradicted "taken as absent". A builder implementing the ruling would fail G1 with no way out.

**What else the fix had to change.** Absent had to stop being a property of the code and become a gap in the loader. The loader had to see what perl sees, through perl's `@INC`. A gap that costs an oracle site needed somewhere to go.

**The fix does all three:**

- §5.2a calls an undetected fact "the loader's gap, not a fact about the code".
- The loader searches perl's own `@INC`.
- "A closes gaps until none costs an oracle site … G1 holds unchanged; a gap A cannot close that costs an oracle site is a stop to perigrin, as M1a treats a refused module."

G1 and §7 now agree with §5.2: perl's reading is in the forest unless a loader gap removes it, and such a gap must be closed or escalated, not tolerated. The WIDER-to-WRONG path I described is now a stop condition rather than a silent G1 failure.

## The three perl claims

**1. A module perl cannot locate.** `perl -c -e 'use No::Such::Mod;'` gives:

```
Can't locate No/Such/Mod.pm in @INC (you may need to install the No::Such::Mod module) (@INC entries checked: …) at -e line 1.
BEGIN failed--compilation aborted at -e line 1.
```

The design's elided quotation matches. "The file is refused as perl refuses it" is faithful: compilation aborts.

**2. An imported sub with no prototype is a list operator.** `My::Frob` is Exporter-based and exports `frob` with no prototype. `use My::Frob; my @r = frob "bad", 2;` deparses to `frob('bad', 2)`. True.

**3. An undeclared `croak "bad"`.** It gives `String found where operator expected (Do you need to predeclare "croak"?) … syntax error`. True.

## Finding

### P25 (blocking, a false general claim a builder would build; one-phrase fix): "a name nothing declares is perl's error"

The new §5.2a reads: "…and a name nothing declares is perl's error (`croak "bad"` undeclared is 'String found where operator expected')".

The example is right, but the rule is not. Perl reads an undeclared name by what follows it, and most such readings compile:

| Undeclared use, on 5.42.0 | Result |
|---|---|
| `foo(1);` | `syntax OK` (a call resolved at run time) |
| `use strict; foo(1);` | `syntax OK` |
| `use v5.36; foo(1);` | `syntax OK` |
| `croak("bad");` | `syntax OK` |
| `my $x; foo $x;` | `syntax OK` (an indirect method call, `$x->foo`, as round 1 showed) |
| `my $v = Foo->new;` | `syntax OK` (a class name; chalk's 812 sites are this kind) |
| `my $v = bar;` | `syntax OK` (a bareword string) |
| `use strict; my $v = bar;` | `Bareword "bar" not allowed` |
| `croak "bad";` | `String found where operator expected` |

Only the last two are perl errors, and they are different errors. The strict one is already covered by the strict-subs ruling.

A builder taking the clause literally would raise a compile error at every undeclared call. That includes AUTOLOAD, subs defined at run time, parenthesised calls to subs defined later, and class names before `->`. Perl accepts all of these, so `psc` would refuse files perl compiles.

**Fix:** reword to "a name nothing declares is read as perl reads an undeclared word, which is an error only where perl's grammar has no reading for it (`croak "bad"` …) or under strict subs".

## Residual

- **R-P26.** "Searching perl's own `@INC`" must include what the file adds to it at compile time before the `use`: `use lib`, and `BEGIN { unshift @INC, … }`. Otherwise a module perl finds becomes a "Can't locate" refusal that perl does not make. `lib` is in the lexer's quiet pragmas, and the loader's handling of it is not shown in this diff.

## What I did not examine

- Anything outside this diff, including the "Supersedes in part" wording on M1a's `bef8` and G5's new clause, beyond reading them. Neither makes a perl claim beyond those checked above.
- How `psc` obtains perl's `@INC` with no perl present, which is C's lens.
