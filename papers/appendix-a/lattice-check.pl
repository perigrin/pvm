# ABOUTME: Mechanical lattice checker for the paper's Complete Type Hierarchy.
# ABOUTME: Verifies join/meet totality, leastness/greatestness, identities, absorption; cross-checks SoN::IR::Stamp.
use v5.42.0;
use utf8;

# ---------------------------------------------------------------------------
# The paper's hierarchy, transcribed from 2-perl-types-formal.md
# "## Complete Type Hierarchy". Single-parent tree; None is DERIVED bottom.
# ---------------------------------------------------------------------------
my %PARENT = (
    List      => 'Unknown',
    Void      => 'List',
    Scalar    => 'List',
    Array     => 'List',
    Hash      => 'List',
    Undef     => 'Scalar',
    Str       => 'Scalar',
    Boolean   => 'Scalar',
    Num       => 'Str',
    Int       => 'Num',
    VString   => 'Str',
    DualVar   => 'Scalar',
    Ref       => 'Scalar',
    ScalarRef => 'Ref',
    LValueRef => 'ScalarRef',
    ArrayRef  => 'Ref',
    HashRef   => 'Ref',
    CodeRef   => 'Ref',
    GlobRef   => 'Ref',
    'Ref[Regexp]' => 'Ref',
    'Ref[Format]' => 'Ref',
    'Blessed[Ref]'         => 'Ref',
    'Blessed[Ref[Scalar]]' => 'Blessed[Ref]',
    'Blessed[Ref[Array]]'  => 'Blessed[Ref]',
    'Blessed[Ref[Hash]]'   => 'Blessed[Ref]',
    'Blessed[Ref[Code]]'   => 'Blessed[Ref]',
    'Blessed[Ref[Glob]]'   => 'Blessed[Ref]',
    'Blessed[Ref[IO]]'     => 'Blessed[Ref]',
    'Blessed[Ref[Format]]' => 'Blessed[Ref]',
    Regex     => 'Blessed[Ref]',    # Blessed[Ref[Regexp]]
    Object    => 'Blessed[Ref]',
    Code      => 'Unknown',
    Glob      => 'Unknown',
    IO        => 'Unknown',
    Format    => 'Unknown',
    'Tied[Scalar]' => 'Scalar',
    'Tied[Array]'  => 'Array',
    'Tied[Hash]'   => 'Hash',
    'Tied[IO]'     => 'IO',
);
my @TYPES = (sort(keys %PARENT), 'Unknown', 'None');

# <: is reflexive; None below everything (DERIVED, not enumerated); Unknown above.
sub subtype ($left, $right) {
    return true if $left eq $right;
    return true if $left eq 'None';
    return false if $right eq 'None';
    return true if $right eq 'Unknown';
    return false if $left eq 'Unknown';
    my $c = $left;
    while (defined(my $p = $PARENT{$c})) {
        return true if $p eq $right;
        $c = $p;
    }
    return false;
}

# Join/meet defined SEMANTICALLY (by the definition in the paper), not by
# walking parents: least upper bound / greatest lower bound over @TYPES.
# Returns a list of candidates -- 0 means no bound exists, >1 means no LEAST one.
sub joins ($left, $right) {
    my @ub = grep { subtype($left, $_) && subtype($right, $_) } @TYPES;
    return grep { my $c = $_; !grep { $_ ne $c && subtype($_, $c) } @ub } @ub;
}
sub meets ($left, $right) {
    my @lb = grep { subtype($_, $left) && subtype($_, $right) } @TYPES;
    return grep { my $c = $_; !grep { $_ ne $c && subtype($c, $_) } @lb } @lb;
}

my @fail;
sub fail (@m) { push @fail, join(' ', @m) }

my $pairs = 0;
for my $a (@TYPES) {
    for my $b (@TYPES) {
        $pairs++;
        # 1. join totality + leastness
        my @j = joins($a, $b);
        fail("JOIN $a,$b: no upper bound") if !@j;
        fail("JOIN $a,$b: no LEAST upper bound, minimal ubs = @j") if @j > 1;
        # 2. meet totality + greatestness
        my @m = meets($a, $b);
        fail("MEET $a,$b: no lower bound") if !@m;
        fail("MEET $a,$b: no GREATEST lower bound, maximal lbs = @m") if @m > 1;
        next unless @j == 1 && @m == 1;
        # 4. absorption / consistency with <:
        my $sub = subtype($a, $b);
        fail("ABSORB $a<:$b=$sub but A|B=$j[0] (expected $b)") if $sub != ($j[0] eq $b ? 1 : 0);
        fail("ABSORB $a<:$b=$sub but A&B=$m[0] (expected $a)") if $sub != ($m[0] eq $a ? 1 : 0);
    }
    # 3. identity laws
    my @j = joins($a, 'None');
    my @m = meets($a, 'Unknown');
    fail("IDENT $a|None = @j, expected $a") unless @j == 1 && $j[0] eq $a;
    fail("IDENT $a&Unknown = @m, expected $a") unless @m == 1 && $m[0] eq $a;
}

# 5. the paper's specific claim
my @bi = joins('Boolean', 'Int');
fail("CLAIM Boolean|Int = @bi, paper says Scalar") unless @bi == 1 && $bi[0] eq 'Scalar';

say "PAPER LATTICE: ", scalar(@TYPES), " types, $pairs ordered pairs";
say "Boolean | Int = @bi";
if (@fail) { say "FAIL (", scalar(@fail), "):"; say "  $_" for @fail }
else       { say "PASS: properties 1-5 hold over all $pairs pairs" }

# ---------------------------------------------------------------------------
# Cross-check: SoN::IR::Stamp (the producer). Bottom-defect count.
# ---------------------------------------------------------------------------
say "";
eval { require SoN::IR::Stamp; 1 } or do { say "SoN::IR::Stamp NOT LOADABLE: $@"; exit(@fail ? 1 : 0) };

# Say WHICH file was loaded. `require` takes whatever @INC finds first, and an
# installed copy shadowing a working tree makes this script report on a build
# nobody is editing. Pass -I<repo>/lib to measure the working tree.
say "  loaded: $INC{'SoN/IR/Stamp.pm'}";

# Stamp's %PARENTS is lexical, so the type list cannot be read out of it
# directly. DERIVE it by probing the paper's own types rather than hand-keeping
# a second list: a hand-maintained list silently shrinks the check (it was 19
# types where the producer accepts 27, so barely half the pairs were tested)
# and makes a stale copy invisible, since only the type COUNT would differ.
my @STAMP = grep { eval { SoN::IR::Stamp->new(type => $_); 1 } } @TYPES;

if (@STAMP != @TYPES) {
    my %have = map { $_ => 1 } @STAMP;
    say "  NOTE: not in the producer: ", join(" ", grep { !$have{$_} } @TYPES);
}
my $st = sub ($t) { SoN::IR::Stamp->new(type => $t) };
my $sub_s = sub ($a, $b) { $a eq $b ? true : $st->($a)->is_subtype_of($st->($b)) };

my ($glb_fail, @glb_examples) = (0);
for my $a (@STAMP) {
    for my $b (@STAMP) {
        my $m = SoN::IR::Stamp::meet($st->($a), $st->($b))->type;
        # GLB property: meet must be a lower bound of both, and no other type
        # that is a lower bound of both may be strictly greater than it.
        my $lb = $sub_s->($m, $a) && $sub_s->($m, $b);
        my $greatest = 1;
        for my $c (@STAMP) {
            next if $c eq $m;
            $greatest = 0, last if $sub_s->($c, $a) && $sub_s->($c, $b) && $sub_s->($m, $c);
        }
        next if $lb && $greatest;
        $glb_fail++;
        push @glb_examples, "  $a & $b = $m (" . ($lb ? "not greatest" : "not a lower bound") . ")"
            if @glb_examples < 8;
    }
}
say "SoN::IR::Stamp: ", scalar(@STAMP), " of ", scalar(@TYPES), " paper types, ", scalar(@STAMP)**2, " ordered pairs";
say "  GLB property FAILS for $glb_fail of ", scalar(@STAMP)**2, " pairs";
say $_ for @glb_examples;

exit(@fail ? 1 : 0);
