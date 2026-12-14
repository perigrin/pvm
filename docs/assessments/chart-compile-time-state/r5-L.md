**Recommendation: accept** — revision d4a3d190

Participant L (loader codebase), round 5. I read revision 6 at `d4a3d190` (`git diff 9e747318 d4a3d190`), the ledger through round 4, and the loader on origin/pu (`0e7904a1`, which has eb32).

I re-ran each of revision 6's new perl claims on 5.42.0, and each holds:

| Input | perl 5.42.0 |
|---|---|
| `class Kid :isa(IsaBase) {} IsaBase::ib 1, 2;`, with `IsaBase.pm` defining `ib` | `syntax OK` |
| `class K2 :isa(NoSuchBase) {}` | `Can't locate NoSuchBase.pm in @INC` |
| `my $x :Foo; ma 1, 2;`, with a `MODIFY_SCALAR_ATTRIBUTES` that defines `ma` | "Number found where operator expected … near "ma 1"" |
| the same with `our $x :Foo` | `syntax OK` |
| `use warnings; BEGIN { $SIG{__WARN__} = sub { *main::h = sub {1} } } my $x; my $x; h 1, 2;` | `syntax OK` |

Under this round's bar, nothing I can find would make a builder build something wrong against perl or leave them unable to proceed.

## My open findings

**L-R4-1 (blocking): released.** §3.3 now reads: "That gap is the definition gap eb32 added ("M may define a sub that is not read: …"), which already reaches the analysed file's `use` for writes in modules loaded through others, and it names the writes. Where the module is also `Dynamic`, the module-wide `Dynamic` line §3.4 keeps stays beside it at a direct `use`. That line is an existing diagnostic, not the write's gap, and is not counted as one." Goal 1 now adds "not counting the module-wide `Dynamic` line". This is what pu does: `Facts.subGaps` given by `session.define`, plus the `Dynamic` line from `session.use`. No existing diagnostic has to go.

**L-R4-2 (residual, `.tpm`-load rule breadth): kept, for §6's count.** Revision 6 does not touch it, and it is a gap count.

**L-R3-2 (residual, `resolve` needs new inputs): kept, for eb70.** Revision 6 does not touch it.

**L-N2 (residual, `class`): kept, narrowed.** Revision 6 brings `class … :isa(BASE)` under the rule and onto eb47's list ("a `class` declaration's `:isa(BASE)`"). Today the loader skips the class, class-definition and field-declaration statement kinds, so a builder adds that load. The rest of L-N2 is still open for eb47's text: `method`, `field … :reader` and the implicit `new` defining subs in the class's package.

**L-N4 (residual): kept.** §1.2 still reads "`forestReader` in `internal/chart/load/begin.go`".

## New findings on revision 6 (both residual)

### L-R5-1: residual. §3.2's `DESTROY` exception is wider than perl needs

§3.2: "`DESTROY` and `%SIG` handlers are the exception … A write of any sub to one of them is therefore an unbounded unknown write at the write itself, whether or not the loader reads the sub."

For `%SIG{__WARN__}` and `__DIE__` that is right. Any compile-time warning reaches them, and the re-run above shows it. For `DESTROY` it is broader than perl. perl calls a `DESTROY` at compile time only when an object blessed into that package is freed during compilation. That object must have been created by compile-time code, which the rule already classifies as evaluated or unknown. A plain `sub DESTROY {…}` in a module that creates no object at compile time cannot run during the compile.

As written, every source-read module declaring `DESTROY` becomes unbounded, and so `Dynamic` with every package open. On perl 5.42.0's own library that is 57 modules (`grep -rlE '^\s*sub\s+DESTROY\b' /opt/perl-5.42.0/lib/5.42.0`), including `IO::Handle`, `IO::Dir`, `Data::Dumper` and `Config`; chalk has none. This is conservative, a gap rather than a wrong fact, so it does not block. Narrowing `DESTROY` to "unbounded where compile-time code may have created an object of that package" would remove the gaps without missing a case. This belongs in eb47's text or §6's count.

### L-R5-2: residual. §3.3's "one gap together" against eb32's per-write lines

§3.3: "Unknown writes in a module's compile-time code … give one gap together … and it names the writes."

eb32's `session.define` gives one `Unread` per entry in `Facts.subGaps`. A module with two unread writes therefore gives two lines at the `use` today, each "M may define a sub that is not read: …". A goal-1 test with two writes in one module would count two. Either eb47 joins them into one line naming both, which is a wording change to eb32's diagnostics that its tests may pin, or the goal counts one per write in a module as well. This is eb47's choice and changes nothing the amendment decides.

## Verdict

accept. No blocking finding remains from me. L-N2, L-N4, L-R3-2, L-R4-2, L-R5-1 and L-R5-2 go to the ledger for eb47, eb70 and §6's count.
