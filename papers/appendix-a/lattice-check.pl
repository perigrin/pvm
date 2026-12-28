# ABOUTME: Mechanical lattice checker for the paper's Complete Type Hierarchy (read from lattice.pl).
# ABOUTME: Verifies join/meet totality, leastness/greatestness, identities and absorption.
use v5.44;
use utf8;
use warnings FATAL => "all";

# ---------------------------------------------------------------------------
# The paper's hierarchy, from lattice.pl beside this script: each type and
# its immediate supertypes. It is a DAG (True and False have two parents
# each, as does every Blessed[Ref[T]]); None is the DERIVED bottom.
# ---------------------------------------------------------------------------
use FindBin;
use lib $FindBin::Bin;
use Membership qw(lattice_subtype $PARENTS);
my @TYPES = (sort(keys $PARENTS->%*), 'Unknown', 'None');

# Join/meet defined SEMANTICALLY (by the definition in the paper), not by
# walking parents: least upper bound / greatest lower bound over @TYPES.
# Returns a list of candidates -- 0 means no bound exists, >1 means no LEAST one.
sub joins ($left, $right) {
    my @ub = grep { lattice_subtype($left, $_) && lattice_subtype($right, $_) } @TYPES;
    return grep { my $c = $_; !grep { $_ ne $c && lattice_subtype($_, $c) } @ub } @ub;
}
sub meets ($left, $right) {
    my @lb = grep { lattice_subtype($_, $left) && lattice_subtype($_, $right) } @TYPES;
    return grep { my $c = $_; !grep { $_ ne $c && lattice_subtype($c, $_) } @lb } @lb;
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
        my $sub = lattice_subtype($a, $b);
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
for my $claim ([qw(Boolean Int True)], [qw(Boolean Str True)], [qw(Boolean DualVar False)], [qw(True False None)], [qw(HashRef Blessed[Ref] Blessed[Ref[Hash]])], [qw(GlobRef Blessed[Ref] Blessed[Ref[Glob]])]) {
    my ($x, $y, $want) = $claim->@*;
    my @m = meets($x, $y);
    fail("CLAIM $x&$y = @m, paper says $want") unless @m == 1 && $m[0] eq $want;
}

say "PAPER LATTICE: ", scalar(@TYPES), " types, $pairs ordered pairs";
say "Boolean | Int = @bi";
if (@fail) { say "FAIL (", scalar(@fail), "):"; say "  $_" for @fail }
else       { say "PASS: properties 1-5 hold over all $pairs pairs" }

exit(@fail ? 1 : 0);
