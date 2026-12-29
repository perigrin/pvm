# Flow analysis and type inference: one algorithm for pvm and Chalk

**Status:** the design is approved by perigrin (2026-12-27). [Its assessment](../assessments/flow-analysis-design.md) ended without a fixed point. Both projects have reviewed the spec since, and it is corrected for what they found; [the ledger](../assessments/flow-analysis-design/ledger.md) has each finding.
Nothing is built. This file holds the decisions. The algorithm
itself is in the formal types paper, section "Type Inference by Flow Analysis",
with its tests beside it.

## Goal

perigrin, 2026-12-26:

> the goal here is to generate a single documented flow analysis type inference
> algorithm that both pvm *and* chalk can implement to ensure every value is typed

> and to document that algorithm in the paper

> with a test suite against 5.44

## Rulings

All perigrin's, 2026-12-26 unless dated, in their words.

- On what to check against: "We have tests in the paper's repo for this work
  *too* ... we need to validate what _actually_ happens with perl 5.44 (the
  latest released version as of right now)"
- On the paper: "The paper can be wrong, it's a draft that needs to be proven
  against real world projects which Chalk and psc *are* those real-world projects"
- On what is found wrong: "So let's fix the paper when we find an issue with the
  paper, and file bugs with Chalk and PVM when we find issues with their
  implementations compared to each other and to Perl and the Paper"
- On the approach, of the three below: "Rules on values"
- On speed: "Don't worry about performance, focus on correct ness"

- On whether a variable that other code can reach gets one type for everything
  written to it: "Chalk uses ssi/SSA form so … one type maybe?" (replaced by the rulings of 2026-12-27 below)
- On `$r == $r` over two references being reported, though perl accepts it: "Ultimately
  this is acceptable because this is one of the kinds of bugs we are looking to find"
  (2026-12-27)
- On whether psc reports it by default: "Not by default initially but eventually"
  (2026-12-27, pvm #910)
- On traps: "do a deep dive on the types of issues Perl developers run into … perl
  traps … and make sure our type system covers some or most of those issues"
  (2026-12-27)
- Earlier, on such errors: "callers flattening into scalar parameters are already
  wrong" (2026-12-03); "I'm ok with us being stricter than Perl and failing when we
  know the arity doesn't work" (2026-10-02); "only support things that are
  _specifically_ common bugs" (2026-10-26)
- On overloading: "Overload is a whole in the types a little …" (2026-12-27; read as
  "a hole"); "I think Overload pokes a total hole in the type system" (2026-12-27);
  "We can assume the contract holds unless we know it doesn't" (2026-12-27). The
  contract: an operator gives what it normally gives, or an object, and replaces no
  operand.
- On an overload that breaks it: "So when someone writes "overload '+' => sub { 'nope'
  };" we can throw a fit then for violating the contract" (2026-12-27)
- On input: "We assume input from outside the program is a String" (2026-12-27, pvm
  #911)
- On types written in the code, as `my Num $presents = "a pony"`: "Yeah this will be
  Typed Perl and we will have a much more robust type system" (2026-12-27)
- On this design: "Yes to the whole design" (2026-12-27)
- On `my $x; BEGIN { $x = 5 }`, which this session had called a conflict of perl with perlsub: "I'm not sure the problem here because
  BEGIN executes during compile so $x ends up initialized before the say runs" (2026-12-27)
- On `$a[$i] = $i++`: "Perl also documents it evaluates the RHS before an assignment … so $i is incremented first" (2026-12-27)
- On what this work delivers: "we are just building the spec for the other two projects to use to implement their own
  implementations of the type inference" (2026-12-27)
- On whether an array remembers the type at each position: "Yes probably" (2026-12-27). It follows the ruling of 2026-12-26 that the
  pvm session quotes: "We shouldn't reduce to a single type", with `my @y = f(); # Array[Int,Undef]`. In the spec for the first eight positions, after a list is put into an array
- On whether `[1, undef]` keeps the type at each position: "I think so yes" (2026-12-27, as the pvm session reports it). So the spec gives `[LIST]` a list as it gives `@a = LIST` one
- On whether reading or shifting an array keeps the type at each position: "Reading doesn't mutate the array shifting does" (2026-12-27). So in the spec an array is a
  variable whose type at each version is a list. Reading gives that list, and `shift`, `pop`, `push` and `unshift` write a new version made from the old one
- Reported by the B::SoN session, as rulings for Chalk, and followed here: on a method called on a value of any class, "It's the union of all the return types of all of them"; and
  "the generic return type for everything is List[Scalar]|Void|None" (2026-12-27). So the spec has Void, for a call made for its effect alone
- On fixing the faults of the eighth round and holding the rules to the cases with a throwaway program, in place of a ninth
  round: "Yeah" (2026-12-27)
- On that program afterwards: "I wouldn't call it a throw away program anymore but maybe make it a full on demo/proof of concept", and "Readable rewrite"
  (2026-12-27)
- On giving a `:param` field the type of what is given under its name, before the projects check the spec again: "Yes, fix the field types first" (2026-12-27)
- On whether a parameter's type comes from what callers pass or from how the sub uses
  it: "From how it's used … we want to minimize coercions" (2026-12-27)
- On an argument that is a Str where the sub wants a Num: "Pvm needs to warn on Str too … chalk needs to put a coercion node before
  area …". On why: "Working out the types is so we can float that coercion in the graph", "Or better eliminate it with DCE" (2026-12-29)
- On where that coercion is: "Perl is typed by operators not by values … if nothing uses $w as a Str inside area it shouldn't ever be typed
  as Str inside area and the coercion should happen outside area …" (2026-12-29)
- On whether the arguments narrow such a parameter, as Int for `area(2, 3)`: "No, 2 and 3 are Int but Int :> Num … so $w can keep the type
  Num|Inf|NaN … the type has been determined by the way area() uses it … exactly like how * used it … it propagated up from * … so
  area($1, $2) should either add a coercion node to the graph or throw a type mismatch error since you're trying to put too wide a type
  into area(" (2026-12-29)
- On that rule: "This doesn't just apply to parameters either" (2026-12-29). Then, of variables: "Extend the rule as part of 11"
  (2026-12-29)
- On where a type changes: "there's a bidirectional tension in flow type analysis … types come from what was put in them *until* they encounter a
  need to be coerced to a new type … then they carry that new type" (2026-12-29). So `my $n = $ARGV[0]` is `Str | Undef` until something
  needs a number, and a parameter is a Num because the call is where that need is met
- On where a coercion runs: "we want to coerce as early as possible but not any earlier than that"; "The coercion happens as optimistically as
  necessary based on GCM"; "For psc the placement is where the type violation provides the best information to the developer …" (2026-12-29)
- On what psc says: "This also forgets that Str is wider than Num … line 7: area() wants a Num for $w, but $1 is Str or Undef and there is no type
  guard" (2026-12-29)
- On explicit coercions: "I'd argue that 0+$x shouldn't warn because we are adding the addition identity *to* the supertype to get the subtype …
  same for 1*$x"; "The empty string is the Concat identity value …"; "!!0^^$x I think can simply be shorted to !!$x" (2026-12-29)
- On whether `+` is associative: "This is where I think perl and Perl *should* differ … Perl wants it to be associative but perl models decimals
  with floats as the representation and so you end up inheriting float errors" (2026-12-29)
- On guards: "looks_like_number is effectively a Pi node not a coercion"; "Like defined checks if Maybe[T] and we can assume T after that"; and of one
  coercion inside the guard, with text reads on the original string: "Yep that works for me. It silences the type warnings but is orthogonal to the
  representation question" (2026-12-29)
- On whether `*` gives an Int where both operands are Ints: "The keep vs Drop is a T2 concern … in Perl Int :> Num so they're equivalent …
  if the representations are different in some target then the T2 functor is responsible for figuring out that mapping" (2026-12-29)
- On whether the design may assume that code it cannot read leaves the variables it is
  passed alone, unless a declaration says otherwise: "Yeah", then "I kinda like the older
  stricter rule though", and "Yes" to going back to it (2026-12-27). So such code may
  write what it is passed, unless a declaration covers it
- On a variable that is set to an object on both arms of an `if` and then has a method
  called on it: "We need to narrow as part of the flow analysis … we know $db there is
  *at least* Object[Fake]|Object[Real]", and "we can throw an error if either Fake or
  Real neglects to provide a run method" (2026-12-27)
- On variables that other code can reach: "Chalk needs to narrow all variables I think"
  (2026-12-27)
- On whether elements such as `$self->{name}` are narrowed by the same rule: "Chalk is
  SSA/SSI and IMO everything should be" (2026-12-27). So there is one kind of place, and
  every write, test and call that may write gives it a new version
- On the limits of that: "perl itself isn't SSA though so we may run into some exceptions"
  (2026-12-27). What was found is listed below
- On the two names: "perl and Perl are distinct things perl is the current executable that defines
  Perl the language … part of PVM and Chalk is building tools for teasing apart those
  differences" (2026-12-27)
- On what decides the types where those differ: "Yes" to following the documentation where it
  speaks, perl 5.44 where it is silent, and covering every order only where it says that
  the result is undefined (2026-12-27)
- On `state`: "Are state variables really an exception to SSA?" (2026-12-27). They are not, and
  neither are most of the others, so the list below is now of what a graph has to show
- On which perl: "Everything needs to be verified against perl 5.44 … but CORE.tpm was
  derived from it for pvm/Chalk", and "There isn't a huge delta from 5.42 to 5.44".
  Measured: no line of CORE.tpm fails because of 5.44, but eight declare too narrow a
  result on any perl (pvm #907), and pvm's checks still ask for 5.42.0 (pvm #908)
- On loosening that later: "Leave an issue on chalk to re -explore references and
  SSA lifetimes in the future" (Chalk #753)
- On whether Inf and NaN become types, under Str: "Yes. Eventually I'd like to go
  all the way to TypeScript style value types"
- On what declares the builtins: "Relevant to this discussion is CORE.tpm"
- On numbers: "Don't let float inaccuracy affect the types here …" and "We can
  implement Num as Rat in some environments"
- On numbers, earlier, from their notes: "Num is a Num … when we get to T2 Num might
  be double or i64 or float or whatever T2 decides" (2026-08-29); "Int is analogous
  to the category of integers and Num to the real numbers … and integers *are* a
  subset of real numbers" (2026-08-31); "Chalk can pick the best representation for
  the values no?" (2026-12-07)

## Approaches

| Approach | Trade-off |
|---|---|
| One type to a variable | simplest; every read gets the join of every write, and a test teaches it nothing |
| Walk in program order, loops repeated until nothing changes | pvm walks in this order today, but a loop body only once (pvm #912); a compiler's graph has no single order to walk |
| **Rules on values** (picked) | each read, operation and merge has one rule, and the answer is the smallest set of types that satisfies them all, whatever order the work is done in; both projects must agree on which writes a read can see |

## What follows from the rulings

From "ensure every value is typed": a value that cannot be worked out is Scalar,
or a List, with a reason beside it. `Unknown` is not a result.

Where pvm's parser leaves several readings, all are analyzed to the end before a type
error rules one out, and the analysis then starts again on those that are left. That
keeps the ruling "Type errors too" (2026-12-13), and no reading is dropped on a type
that is not finished.

## Earlier decisions it touches

| Decision | What becomes of it |
|---|---|
| pvm (`paramTypes`) and B::SoN (`_infer_backward`) type a parameter by its use | kept in principle, by the ruling above; both have to change. What does not fit is reported at the call. A value that is also returned, stored, tested or passed on keeps its own type, as in B::SoN, and pvm has to learn that and to use what it finds |
| pvm: a type error rules a reading out (2026-12-13) | kept, on finished types only |
| Chalk's T1 spec, section 3: start from the frontend's types and narrow | changed. The work starts from None and widens. The frontend's type is still evidence: a result that is not within it is a bug, as that section says |
| the same, section 5: a refinement holds only on a value that never leaves value-SSA | changed, by the rulings on `$db` and on SSA/SSI. A place in memory has versions too, and what is read from it is refined up to the next write that may reach it, in a call or not |
| the same, section 10: `Unknown` absorbs a join | no longer needed. What has not been worked out yet is None, and `Unknown` is never a result |
| Chalk D1: "not undef" has a vocabulary of its own, and the lattice is not reparented (2026-08-26) | kept in the graph. The type after a test is the set without Undef, which needs no new parent |
| Chalk: take the producer's engine and adapt it (2026-08-29) | kept. This algorithm says what to adapt it to |

Chalk's spec is amended when Chalk takes up its part.

## Proposed by the design, and approved with it

- Superseded by the rulings on SSA/SSI: that a variable which anything else may reach has
  one type for its whole life.
- `CORE.tpm`, in pvm, declares the builtins and operators for both projects. Today
  B::SoN has an older copy, of which it reads only what a plain `sub` returns, and
  Chalk has tables of its own. The analysis needs six more facts, of which pvm #906
  lists three.
- Chalk and B::SoN get `Inf` and `NaN` as pvm has them (Chalk #754).
- Code that cannot be read does not tie a variable it was given. A reference that
  comes from such code may still lead to a tied array, so `reftype` does not prove
  it an ArrayRef.

## What Perl hides from the graph

Everything can be put in SSA form if the graph shows steps that the source does not. Each was
run on perl 5.44.0. "Perl" means that the documentation says so, "perl" that it is silent and the
executable decides. How the rules treat them is this session's proposal.

| Hidden step | Whose | What the rules do |
|---|---|---|
| `state $x = V` is a write behind an `if` that is true once | Perl | the value meets what an earlier call left |
| a `BEGIN` writes a `my` before the program runs | Perl: the variable is there from compile time, when the `BEGIN` runs | what it wrote joins after `my $x;`, as the next turn of a loop finds Undef there |
| a call is handed the variable, and may write it | Perl | the call gives a new version if a sub it may run writes it |
| an operator, a dereference, a key made from an object, or a read of a tied variable is a call | Perl | as any call; such a key is never narrowed, and what a tied read gives joins |
| a match writes `$1` | Perl | a key in `$1` is never narrowed |
| a signal handler, a `DESTROY` or its `AUTOLOAD`, or a `__WARN__` or `__DIE__` handler writes at almost any point | Perl; for `__DIE__` in an `eval`, documented as a glitch | what it may write is in every version of that place |
| `weaken` lets a reference become undef by itself | Perl | Undef is in every version of it |
| one name is many variables, in recursion and in loops | Perl | through a reference, a place has all that is ever written to it |
| an operand is read when the operator runs: `$x + f()` adds what `f` left in `$x` | Perl for the arguments of a call, which are aliases; perl for other operators | the read comes after the call; `?:`, `//` and their kin give a name for the variable |
| the place of an operand such as `$r->{n}` is picked before the operator runs | Perl, as operands are evaluated from left to right | the operand names that place, whatever is then done to `$r` |
| the right side of `=` is worked out before the left: `local $x = $x` | Perl: perlfunc says under `goto` that the first operand of `=` is its right-hand one | the same order |
| constants are worked out early, and a constant sub is its constant | Perl | they have the type of the result |
| `my $name = $1` copies what a later match changes | Perl | the copy has a version of its own |
| a variable is changed twice in one statement, as in `$i = $i++` | undefined, says perlop | every order is covered, and a checker may report it |
| an operand is freed while its operator waits, and perl may crash | undefined, says perlguts | assumed not to happen |

A sub's writes are joined into one type, whichever sub it was. Code that cannot be read is
assumed not to write from a signal handler or a `DESTROY`, as else nothing it was ever given could be
narrowed again.

## Which traps it covers

72 traps, from perltrap, perlfaq4, Perl::Critic, the 2014 `CGI::param` holes and
experience, each written as a small program and run on perl 5.44.0 and on psc. The
"found" column is the rules applied by hand, since nothing implements them yet. The
list was chosen, not sampled, so the counts say nothing of how often each happens.

| | Traps |
|---|---|
| found as an error, or a possible one | 30 |
| found as something that can never happen | 3 |
| missed, but perl warns | 6 |
| missed, and perl is silent | 33 |

psc today reports 3 of the 72, and 9 with every switch on. Perl is silent about 15
of the 33 that the rules find.

**Found:**

- a method call, a dereference or arithmetic on undef, or on the wrong kind of
  reference; a method that no class has; a sub that was not called;
- a reference used as a number, a string or a hash key; words used as numbers;
- a list where one value belongs: after `=>`, or before other arguments; an empty
  list there; a list cut to its last value; a hash made from a reference;
- the wrong number of arguments;
- a misspelled hash key, and a test that can go only one way.

**Missed, because the value is wrong and its type is right:**

| Family | Examples | What would find it |
|---|---|---|
| a count or a success where a value was meant (9) | `my $first = @names`, `my $id = /(\d+)/`, `my $l = chomp $s` | a rule on what is likely |
| undef, 0, "" and lists tested for truth (4) | `$n || 10`, `while (my $v = shift @a)`, `return undef` into an array | the same, reading the types |
| number against text (5) | `sort` on numbers, `eq` on numbers, `0.1 + 0.2 == 0.3` | the same, for the first two |
| shared or created data (6) | shallow copies, writes through `foreach`, autovivification, `my $x if 0` | a rule on aliases |
| precedence and `=` for `=~` (2) | `my $x = f() or ...` | a syntax check, as Perl::Critic has |
| others (7) | an object of the wrong class, `each` left half done, `$@` holding a reference | for the first, types that hold a string's value |

## How far it has been checked

This section is older than the assessment, whose rounds are in
[its ledger](../assessments/flow-analysis-design/ledger.md). Before it, the rules were checked three times by a reader told to break them, against perl
5.44.0, on 2026-12-26 and 2026-12-27. The findings were 20, then 32, then 17; the
last four serious ones and the rest are corrected, most with a program in the
paper's tests. The rest are changes of wording, or cases no program there covers,
such as `DESTROY` on an object of a subclass. Neither pvm nor Chalk has been held to the
tests yet; a demo, which is kept with the paper beside the tests, has.

## Bugs filed on the way

- pvm #902: `!ref` rules a glob out
- pvm #903: a sub that calls itself has no type
- pvm #904: `!ref` rules out an object of a class named `0`
- pvm #907: eight lines of `CORE.tpm` leave out a value perl gives
- pvm #911: input from outside the program has no type
- pvm #912: a loop body is walked once, which gives a false error
- Chalk #752: the lattice says no scalar can hold a glob

## Not in this design

Types written in the code. They belong to Typed Perl, which is to have a stronger
type system of its own. This design infers the types of Perl as it is written now.

Building it. pvm builds its part after the release in progress, and Chalk its
part in its own plan.
