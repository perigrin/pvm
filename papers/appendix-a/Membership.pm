# ABOUTME: The formal paper's coercions, observational equivalence and membership tests, as perl code.
# ABOUTME: Shared by paper-oracle.t (fixed witnesses) and flow.t (the values of the flow cases).
package Membership;
use v5.44;
use utf8;
use warnings FATAL => "all";
use Scalar::Util ();
use overload ();
use Exporter "import";
our @EXPORT = qw(
    coerce to_str to_num to_bool to_glob observe equiv
    is_str num_contracts is_num is_int is_undef is_true is_false is_boolean is_dualvar is_glob
    referent_is_tied is_ref_of is_blessed_ref lattice_subtype cut holds
    $PARENTS %MEMBER
);

# ---------------------------------------------------------------------------
# Layer 0: the coercion judgment  v ⇓^T (u, d)
#
# The oracle runs under fatal warnings, the strictest semantics a given perl
# offers. A coercion perl reports as lossy (a "numeric" or "uninitialized"
# warning) therefore REFUSES: it dies and has no result. Each coercion
# returns its result u, undef when refused, and the flag d, true when refused.
# ---------------------------------------------------------------------------
sub coerce ($code) {
    my $u = eval { $code->() };
    return defined $@ && $@ ne q() ? ( undef, 1 ) : ( $u, 0 );
}

sub to_str  ($v) { coerce( sub { "$v" } ) }
sub to_num  ($v) { coerce( sub { 0 + $v } ) }
sub to_bool ($v) { coerce( sub { !!$v } ) }

# ⇓^Glob is `*{}` under strict refs: the identity on a glob, the glob a
# globref points at, and an error for anything else (a name is a symbolic
# reference, which strict refs refuses). A refusal is a result, recorded as
# such.
sub to_glob ($v) {
    my $g = eval { use strict "refs"; my $x = *{$v}; "$x" };
    return defined $g ? ( $g, 0 ) : ( undef, 1 );
}

# ---------------------------------------------------------------------------
# Layer 2: [Observational-Equivalence-Scalar]
#
# Two values are equivalent when every coercion gives the same outcome: the
# same result, or a refusal on both sides. Numeric results are compared as the 15 digits perl
# prints a float with. So the relation is reflexive on NaN (NaN == NaN is false,
# "NaN" eq "NaN" true), and 1e16/7 is equivalent to its own string, which perl
# reads back as an integer.
# ---------------------------------------------------------------------------
sub num_form ($n) { defined $n ? sprintf( '%.15g', $n ) : undef }

sub observe ($v) {
    my ( $s, $sd ) = to_str($v);
    my ( $n, $nd ) = to_num($v);
    my ( $b, $bd ) = to_bool($v);
    my ( $g, $gd ) = to_glob($v);
    return join "\0", map { $_ // q((refused)) } $s, $sd, num_form($n), $nd, ( $b ? 1 : 0 ), $bd, $g, $gd;
}

sub equiv ($x, $y) { observe($x) eq observe($y) }

# ---------------------------------------------------------------------------
# Membership, as the paper defines it: the values the conversion leaves alone,
# then the contracts of the type's operations.
# ---------------------------------------------------------------------------

# Str: v ⇓^Str s, and s ≡ v. Str's operations (eq, ., length)
# have no contract a value that round-trips can fail.
sub is_str ($v) { my ( $s, $refused ) = to_str($v); !$refused && equiv( $s, $v ) }

# Num: v ⇓^Num n, and n ≡ v, for either way perl writes n; then the
# contracts of ==, - and +.
sub num_contracts ($v) {
    no warnings;
    return $v == $v && ( $v - $v ) == 0 && ( $v + 1 ) == ( 1 + $v );
}
sub is_num ($v) {
    return false unless is_str($v);
    my ( $n, $r1 ) = to_num($v);
    return false if $r1;
    # A whole float prints in two ways, 2.17e+15 and 2170000000000000: one number.
    return !!( grep { equiv( $_, $v ) } "$n", num_form($n) ) && num_contracts($v);
}

# Int: a Num that is whole to 15 digits, as â¡ compares numbers.
sub is_int ($v) {
    return false unless is_num($v);
    my ( $n, $r ) = to_num($v);
    return false if $r;
    $n = 0 + num_form($n);    # the number perl prints: (0.1 + 0.2) * 10 is 3
    return int($n) == $n;
}

# The three values arithmetic gives that are no numbers.
sub is_inf ($v) { equiv( $v, 9**9**9 ) || equiv( $v, -9**9**9 ) }
sub is_nan ($v) { equiv( $v, 9**9**9 - 9**9**9 ) }

sub is_undef ($v) { equiv( $v, undef ) }

# ---------------------------------------------------------------------------
# Boolean, True and False: value types decided by ≡.
#
#   True    := {v ∈ Scalar | v ≡ true}
#   False   := {v ∈ Scalar | v ≡ false}
#   Boolean := {v ∈ Scalar | !!v ≡ v} = True ∪ False
#   DualVar := {v ∈ Scalar \ Ref | v ⇓^Str s ⇓^Num m, v ⇓^Num n, m ≢ n}
# ---------------------------------------------------------------------------
sub is_true    ($v) { equiv( $v, true ) }
sub is_false   ($v) { equiv( $v, false ) }
sub is_boolean ($v) { my ($b) = to_bool($v); equiv( $b, $v ) }

# The numeric leg differs from the numeric reading of the string leg,
# diagnostics included.
sub num_reading ($v) { my ( $n, $refused ) = to_num($v); return ( num_form($n), $refused ) }
sub is_dualvar ($v) {
    return false if ref $v ne q();
    my ($s) = to_str($v);
    return join( "\0", map { $_ // q((refused)) } num_reading($s) ) ne join( "\0", map { $_ // q((refused)) } num_reading($v) );
}

# ---------------------------------------------------------------------------
# Glob: a value a scalar can hold, separated from its own name by ⇓^Glob.
#
#   Glob := {v ∈ Scalar | v ⇓^Glob g ∧ g ≡ v}
# ---------------------------------------------------------------------------
sub is_glob ($v) {
    my $g = eval { use strict "refs"; *{$v} };
    return defined $g && equiv( $g, $v );
}

# ---------------------------------------------------------------------------
# Ref[T]: dereference v as a T and take a reference again; v is
# in Ref[T] when that returns v itself and the referent is a T (not a tied
# container). A dereference overload is a coercion into T, not membership:
# it returns a different reference.
#
#   Ref[T]          := {v ∈ Ref | v ⇓^T u ⇓^Ref w ∧ w ≡ v ∧ u ∈ T}
#   Blessed[Ref]    := {v ∈ Ref | the builtin ⇓^Str of v names a class}
#   Blessed[Ref[T]] := Ref[T] ∩ Blessed[Ref]
# ---------------------------------------------------------------------------

my %ROUND_TRIP = (
    Scalar => sub ($v) { \${$v} },
    Array  => sub ($v) { \@{$v} },
    Hash   => sub ($v) { \%{$v} },
    Code   => sub ($v) { \&{$v} },
    Glob   => sub ($v) { \*{$v} },
);

sub referent_is_tied ( $v, $t ) {
    return defined tied ${$v} if $t eq 'Scalar';
    return defined tied @{$v} if $t eq 'Array';
    return defined tied %{$v} if $t eq 'Hash';
    return false;
}

sub is_ref_of ( $v, $t ) {
    return false unless ref $v ne q();
    my $back = eval { $ROUND_TRIP{$t}->($v) };
    return false unless defined $back;
    return false unless Scalar::Util::refaddr($back) == Scalar::Util::refaddr($v);
    return !referent_is_tied( $v, $t );
}

# The builtin string coercion is overload::StrVal: what "$v" gives when no
# "" overload intervenes (an overload is a coercion, not the value). A
# blessed reference stringifies as CLASS=TYPE(0x...), an unblessed one as
# TYPE(0x...).
sub is_blessed_ref ($v) {
    ref $v ne '' && overload::StrVal($v) =~ /\A.+=[A-Z]+\(0x[0-9a-f]+\)\z/;
}

# The paper's Complete Type Hierarchy: each type and its immediate supertypes.
our $PARENTS = do( ( __FILE__ =~ m{^/} ? q() : q(./) ) . ( __FILE__ =~ s{[^/]+\z}{lattice.pl}r ) ) or die "lattice.pl: $@ $!";

sub lattice_subtype ( $x, $y ) {
    return true if $x eq $y || $x eq 'None' || $y eq 'Unknown';
    return false if $y eq 'None' || $x eq 'Unknown';
    my @todo = ( $PARENTS->{$x} // [] )->@*;
    my %seen;
    while ( defined( my $p = shift @todo ) ) {
        return true if $p eq $y;
        push @todo, ( $PARENTS->{$p} // [] )->@* unless $seen{$p}++;
    }
    return false;
}

sub version_separated ($v) {
    my $parse = sub ($s) { my $o = eval { version->parse($s) }; defined $o ? $o->stringify : '' };
    return $parse->($v) ne $parse->( "" . $v );
}
sub reftype_is ( $v, $t ) { ( Scalar::Util::reftype($v) // '' ) eq $t }

our %MEMBER = (
    Scalar    => sub ($v) { true },
    Undef     => \&is_undef,
    Str       => \&is_str,
    Num       => \&is_num,
    Int       => \&is_int,
    Inf       => \&is_inf,
    NaN       => \&is_nan,
    VString   => sub ($v) { is_str($v) && version_separated($v) },
    DualVar   => \&is_dualvar,
    Boolean   => \&is_boolean,
    True      => \&is_true,
    False     => \&is_false,
    Glob      => \&is_glob,
    Ref       => sub ($v) { ref $v ne '' },
    ScalarRef => sub ($v) { is_ref_of( $v, 'Scalar' ) },
    LValueRef => sub ($v) { is_ref_of( $v, 'Scalar' ) && reftype_is( $v, 'LVALUE' ) },
    GlobRef   => sub ($v) { is_ref_of( $v, 'Glob' ) },
    ArrayRef  => sub ($v) { is_ref_of( $v, 'Array' ) },
    HashRef   => sub ($v) { is_ref_of( $v, 'Hash' ) },
    CodeRef   => sub ($v) { is_ref_of( $v, 'Code' ) },
    'Ref[Regexp]' => sub ($v) { ref $v ne '' && reftype_is( $v, 'REGEXP' ) },
    'Ref[IO]'     => sub ($v) { ref $v ne '' && reftype_is( $v, 'IO' ) },
    'Ref[Format]' => sub ($v) { ref $v ne '' && reftype_is( $v, 'FORMAT' ) },
    'Blessed[Ref]' => \&is_blessed_ref,
);
$MEMBER{'Blessed[LValueRef]'} = sub ($v) { $MEMBER{LValueRef}->($v) && is_blessed_ref($v) };
$MEMBER{"Blessed[Ref[$_->[0]]]"} = do { my $t = $_->[1]; sub ($v) { $MEMBER{$t}->($v) && is_blessed_ref($v) } }
    for [ Scalar => 'ScalarRef' ], [ Glob => 'GlobRef' ], [ Array => 'ArrayRef' ], [ Hash => 'HashRef' ],
        [ Code => 'CodeRef' ], [ Format => 'Ref[Format]' ];
$MEMBER{Regex}  = sub ($v) { $MEMBER{'Ref[Regexp]'}->($v) && is_blessed_ref($v) };
$MEMBER{Object} = sub ($v) {
    is_blessed_ref($v) && !grep { $MEMBER{$_}->($v) } qw(ScalarRef ArrayRef HashRef CodeRef Ref[Regexp] Ref[IO] Ref[Format]);
};

# Cuts "A | List[B, C]" at the top level only.
sub cut ( $sep, $text ) {
    my ( $depth, @part ) = ( 0, '' );
    for my $c ( split //, $text ) {
        $depth += $c eq '[' ? 1 : $c eq ']' ? -1 : 0;
        if ( $c eq $sep && !$depth ) { push @part, ''; next }
        $part[-1] .= $c;
    }
    return grep { length } map { s/\A\s+|\s+\z//gr } @part;
}

# Is every value of @v in $type? A list type has one type to a position; "T..." covers the rest.
sub holds ( $type, @v ) {
    return !!grep { holds( $_, @v ) } cut( '|', $type ) if cut( '|', $type ) > 1;
    if ( $type =~ /\AList\[(.*)\]\z/s ) {
        my @want = cut( ',', $1 );
        my $rest = @want && $want[-1] =~ s/\s*\.\.\.\z// ? pop @want : undef;
        my $least = grep { !/\?\z/ } @want;
        s/\?\z// for @want;
        return !!0 if @v < $least || ( @v > @want && !defined $rest );
        return !grep { !holds( $want[$_] // $rest, $v[$_] ) } 0 .. $#v;
    }
    my $member = $MEMBER{$type} // die "no such type: $type\n";
    return @v == 1 && !!$member->( $v[0] );
}

1;
