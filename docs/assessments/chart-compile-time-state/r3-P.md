**Recommendation: accept** — revision f2e62769

Participant P (perl semantics), round 3. I read the subject at `f2e62769`, compared it with `104d1300`, and read the ledger through round 2 in `docs/assessments/chart-compile-time-state.md`. Every perl result below was observed on perl 5.42.0 (`$]` = 5.042000). Scratch files are in `/tmp/claude-0/-home-user/f57559af-f6d7-50b1-b4d1-2c3218e70a25/scratchpad/assess-cts/P/`.

Revision 4 answers my last blocking finding. Every new perl claim it makes holds on 5.42.0. I have no blocking findings. Two new residuals are recorded below.

## My open findings

**P-N1 (blocking): released.** §3.2's unbounded case now reads: "may write anything perl's compile-time state holds. From that point: every package is open …; names already recorded may have been redefined or deleted; the hints in force may have changed; `@INC`, `%INC` and the lexically scoped names may have changed." That covers all three of the omissions I raised.

My proposed fix was to make recorded names unknown. The revision instead keeps them and gives the gap at the write. §3.3: "One gap per unknown write, at the write … names already recorded keep their facts … A wrong fact the unknown write might have caused is covered by that write's gap." The anti-goal now says "A fact that an unknown write may have changed, read with no gap given for that write". That meets the concern behind P-N1, which was a changed fact read with no gap, and it is "Build it as if Unread brings nothing" applied consistently. It also avoids the chart refusing `f 1, 2` that F-B3 pointed out. The "Can't locate" case is answered in §3.3 ("After an unknown write to `@INC` or `%INC`, a module the loader cannot locate is a loader gap at its `use`, not a "Can't locate" refusal"). It is also checked in §5's goal `BEGIN { eval q{unshift @INC, "lib"} } use Foo;`, which on 5.42.0 compiles when the path holds the module.

**P-R1 (residual): released.** §3.1: "A form that may call user code implicitly, such as one of the five cases above, is not on it." §3.1 also now defines compile-time code as "any code perl runs while compiling the file", and the five implicit cases are listed as examples.

**P6 (residual, `import` read through `@ISA`/`UNIVERSAL`): kept, ledger only.** The rule does not reach it. `BEGIN { @H::ISA = ("Exporter"); @H::EXPORT = ("g") }` is a write the loader can evaluate. The wrong fact comes from the read: looking for `import` only in `H::`, the loader finds none, and on 5.42.0 `use H; g 1, 2` deparses as `g(1, 2)`. That read rule belongs to eb47's or a later issue, not to this subject.

**P7 (residual, `local` in `BEGIN`): kept, ledger only.** This is a statement the loader may recognise but evaluate wrongly, which is the kind of finding §1.3 places outside this amendment.

**P9 (residual, `@INC` code-ref hooks): kept, ledger only.** Under the rule, an `@INC` edit whose value is a code ref has to be "recognised but not fully evaluated", not evaluated as a path. That is eb47's issue.

## Revision 4's perl claims, checked

§3.1 says each of five implicit cases "defines a sub that changes a later parse" on 5.42.0. All five hold. Without the definition, `az 1, 2` and the like are "Number found where operator expected".

| case | input | Deparse of the later call |
|---|---|---|
| attribute handler | `sub MODIFY_CODE_ATTRIBUTES { *main::az = sub {1}; () } sub q1 :Foo {1} az 1, 2;` | `az(1, 2);` |
| `DESTROY` at a `BEGIN` block's scope end | `sub D::DESTROY { *main::dz = sub {1} } BEGIN { my $o = bless {}, "D"; } dz 1, 2;` | `dz(1, 2);` |
| end of a `%^H` scope | `sub E::DESTROY { *main::ez = sub {1} } { BEGIN { $^H \|= 0x20000; $^H{x} = bless {}, "E" } } ez 1, 2;` | `ez(1, 2);` |
| `overload::constant` | `BEGIN { require overload; overload::constant(integer => sub { *main::cz = sub {1}; $_[1] }) } my $n = 5; … cz 1, 2;` | `cz(1, 2);` |
| a tied value | `sub T::TIESCALAR {…} sub T::STORE { *main::tz = sub {1} } BEGIN { tie my $t, "T"; $t = 1 } tz 1, 2;` | `tz(1, 2);` |

§3.2: "`*{"M::$x"}` with `$x = "X::y"` defines `M::X::y`". This holds: `defined &M::X::y` is true.

A `use` or `no` statement's argument list is compile-time code. This holds: `BEGIN { print "block\n"; use if (print("use\n")), "strict" }` prints `use` first (round 1).

## New findings

### P-N2. RESIDUAL. §3.2: "package separator" has to include the apostrophe

On 5.42.0, `'` is still a package separator, both in source and in a symbolic name:

```
$ perl -MO=Deparse -e "A'q();"
A::q();
$ perl -e 'BEGIN { my $x = q{X'"'"'y}; *{"M::$x"} = sub {1} } print join(",", sort keys %M::), "\n"'
X::
```

So `*{"M::$x"}` is confined to `M` only when `$x` is known to hold neither `::` nor `'`. A builder who reads "package separator" as `::` alone would confine a write that reaches `M::X`. Separately, the prefix `main::` is the root (`*{"main::$x"}` with `$x = "Foo::bar"` defines `Foo::bar`). The separator test covers that already, because `$x` then holds `::`. This is one word for eb47's issue, not for the subject.

### P-N3. RESIDUAL. Implicit code can run between statements, not only inside them

A `$SIG{__WARN__}` handler (or `__DIE__`) installed in a `BEGIN` runs when perl warns while compiling a later statement, outside any `BEGIN`:

```
$ perl -MO=Deparse -e 'BEGIN { $SIG{__WARN__} = sub { *main::wz = sub {1} } } use warnings;
    my $s = "abc" =~ /a{,}+/; my %h = (1); wz 1, 2;'
… wz(1, 2);
```

The rule already catches this, as long as a store to `%SIG` (or to any magic variable) is never allow-listed: the `BEGIN` is then an unknown write and gives its gap. That condition belongs with P-R1's in eb47's allow-list criteria, and the corpus should include this input.

## Verdict

**Accept.** No blocking findings from the perl-semantics lens. The open residuals are P6, P7, P9, P-N2 and P-N3, all for the ledger and eb47.
