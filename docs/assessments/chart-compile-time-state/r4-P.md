**Recommendation: modify** — revision 9e747318

Participant P (perl semantics), round 4. I read the subject at `9e747318`, compared it with `f2e62769`, and read the ledger through round 3. Every perl result below was observed on perl 5.42.0. The loader was read at origin/pu (`c6909bfa`). Scratch files are in `/tmp/claude-0/-home-user/f57559af-f6d7-50b1-b4d1-2c3218e70a25/scratchpad/assess-cts/P/`.

I accepted revision 4 in round 3. Revision 5 changes that by one sentence: its new claim about attribute handlers is false for `my` and `state` variables on 5.42.0 (P-N4 below). That is a one-line fix. Every other new perl claim in revision 5 holds.

## My open findings

**P6 (residual, `import` read through `@ISA`/`UNIVERSAL`): kept, ledger only.** Revision 5 names these in §3.2 ("Names perl calls later … `UNIVERSAL::import` and `UNIVERSAL::unimport`; an `import` or `unimport` reached through `@ISA`"). The rule there is about *writing* those names with an unread sub. My finding is about the *read*: with `BEGIN { @H::ISA = ("Exporter"); @H::EXPORT = ("g") }`, every write is evaluated, and `use H; g 1, 2` still deparses as `g(1, 2)`, because the import is `Exporter::import` reached through `@ISA`. That belongs in eb47's corpus. It is not a change to the subject.

**P7 (residual, `local` in `BEGIN`): released.** The loader at origin/pu already handles it. `assignedGlobs` skips a glob after `local` ("A glob made local is restored, so it is none"), and the effect reader returns nothing for a statement headed by `local` ("perl restores a local glob when the BEGIN block ends"). That matches 5.42.0 (`BEGIN { local *main::f = sub {1} } f 1, 2;` is a syntax error).

**P9 (residual, `@INC` code-ref hooks): kept, ledger only.** Nothing in revision 5 addresses it. An `@INC` edit whose value is a code ref must be "recognised but not fully evaluated", not searched as a path.

**P-N2 (residual, the apostrophe as package separator): kept, ledger only.** §3.2 still says "known to hold no package separator". On 5.42.0, `A'q()` deparses as `A::q()`, and `*{"M::$x"}` with `$x = "X'y"` writes into `M::X`. eb47's confinement test needs both `::` and `'`.

**P-N3 (residual, a `%SIG` handler running mid-compile): released.** §3.2 now lists "a `%SIG` handler" among the "Names perl calls later … A write to one of these names, with a sub the loader does not read, installs an unread helper. Each later call perl makes to it is an unbounded unknown write at that call."

## Revision 5's perl claims, checked

| claim | 5.42.0 |
|---|---|
| `BEGIN { *CORE::GLOBAL::require = sub {1} } use Nonexistent;` compiles | `-e syntax OK` |
| `use TA; h 1, 2;`, where `TA.pm` is `use TB;` and `TB.pm` is `eval q{*main::h = sub {1}}`, compiles | deparses `h(1, 2);`. Alone, `h 1, 2` is "Number found where operator expected" |
| `use Scalar::Util (); List::Util::max 1, 2;` compiles; `List::Util::max 1, 2;` alone is a syntax error | `&List::Util::max(1, 2);`; alone, "Number found where operator expected (Do you need to predeclare "List::Util::max"?)" |
| `our $x :Foo;` with a `MODIFY_SCALAR_ATTRIBUTES` in scope changes a later parse | `sub MODIFY_SCALAR_ATTRIBUTES { *main::oa = sub {1}; () } our $x :Foo; oa 1, 2;` deparses `oa(1, 2);` |
| `use M LIST` does not fall back to `AUTOLOAD` for `import`, so `AUTOLOAD` is rightly absent from "Names perl calls later" | `AL.pm` with only `sub AUTOLOAD { *main::alz = … }`: `use AL qw(x); alz 1, 2;` warns "Attempt to call undefined import method", and `alz 1, 2` is a syntax error |

## New findings

### P-N4. BLOCKING (a one-line fix). §3.1: a `my` or `state` variable's attribute handler is called at run time

**Claim.** §3.1: an attribute handler is "called wherever a sub or variable declaration carries an attribute perl does not define itself. It is called in the analysed file as well as in a module, so that declaration is compile-time code wherever it appears". The list is introduced with "On perl 5.42.0, each of these defines a sub that changes a later parse".

**Evidence.** On 5.42.0 the handler runs at compile time for named subs, anonymous subs, lexical subs and `our` variables, and at run time for `my` and `state` variables:

```
$ perl -e 'use feature "state"; sub MODIFY_SCALAR_ATTRIBUTES { print "scalar $_[2]\n"; () }
    sub MODIFY_CODE_ATTRIBUTES { print "code $_[2]\n"; () } INIT { print "-- run starts\n" }
    state $s :State; my $m :My; my $c = sub :Anon {1}; my sub ls :Lex {1}; our $o :Our; sub named :Named {1}'
code Anon
code Lex
scalar Our
code Named
-- run starts
scalar State
scalar My
$ perl -c -e 'sub MODIFY_SCALAR_ATTRIBUTES { *main::ma = sub {1}; () } my $x :Foo; ma 1, 2;'
Number found where operator expected (Do you need to predeclare "ma"?) at -e line 1, near "ma 1"
```

**Consequence if it ships.** The subject states a perl fact that 5.42.0 contradicts, against accepted §7. A builder following it makes every `my $x :Shared` or similar with a user-defined handler an unbounded unknown write. In a module that makes the module `Dynamic`, which turns its "does not export" diagnostics into the module-wide gap and changes `rd-differences.txt` lines (§3.4) for no perl reason. In the analysed file it gives a gap where perl writes nothing.

**Fix.** "called wherever a sub (named, anonymous or lexical) or an `our` variable carries an attribute perl does not define itself; a `my` or `state` variable's handler runs at run time and is not compile-time code."

### P-R2. RESIDUAL. §3.2: `*f = $x` does not always declare `f`

§3.2's example says "`BEGIN { *f = $x }` declares `f` with an unknown prototype". This is what the loader does today: `require` in `begin.go` declares each assigned glob with its prototype unknown and adds an `Unread` entry. On 5.42.0, though, whether `f` becomes a sub at all depends on `$x`:

```
$ perl -c -e 'BEGIN { my $x = \1; *f = $x } f 1, 2;'
Number found where operator expected (Do you need to predeclare "f"?)
$ perl -MO=Deparse -e 'sub g($) {1} BEGIN { my $x = "g"; *f = $x } print f 1, 2;'
print &f(1), 2;                # a string aliases the whole glob: f takes g's ($)
```

Recording `f` as a sub is a choice made under the write's gap, which §3.3 allows ("A wrong fact the unknown write might have caused is covered by that write's gap"). It is not perl's fact. The example would read more accurately as "may declare `f`, with an unknown prototype". Wording only; this does not block.

### P-R3. RESIDUAL. §3.2: after any `.tpm` use, unrecorded qualified class names give gaps

Under "every package that evaluated code has not written, and no `.tpm` declares, is open", a `Foo::Bar->new` after any `.tpm`-backed `use` reaches an open package `Foo` and gives a gap (§3.3's last paragraph). That is correct by perl: `Scalar::Util` really does create `List::Util`. But class names before `->new` are among the commonest multi-reading sites (§2 of the accepted design: 812 in chalk, mostly class names). This is one more input to §6's first open question, the count of gaps over chalk and T1. It is not a perl error.

## Verdict

**Modify.** One blocking finding, P-N4, needs a one-line fix to §3.1. With that fix I would accept. Released: P7 and P-N3. Kept as residuals for the ledger and eb47: P6, P9, P-N2, P-R2 and P-R3.
