#!/usr/bin/perl
# ABOUTME: Which builtins DISPATCH on context vs merely coerce their result?
# ABOUTME: A dispatcher's scalar answer is not derivable from its list answer.
use v5.44;
use utf8;
use warnings FATAL => "all";
binmode STDOUT, ':encoding(UTF-8)';

# localtime reads the TZ environment: pin it, so the table is the same on every
# machine.
BEGIN { $ENV{TZ} = 'UTC' }

say "# Context: dispatch or coercion? perl $^V";
say "#";
say "# COERCION: the scalar result is a projection of the list result";
say "#           (its last element, or its count).";
say "# DISPATCH: the scalar result is neither -- a different computation ran.";
say "";

sub ctx { wantarray ? ( 1, 2, 3 ) : 'SCALAR-PATH' }

my @a = qw(abc def);
my %h = ( a => 1, b => 2 );

# Each probe returns (list-context result, scalar-context result).
my @PROBES = (
    [ 'reverse @a',   sub { [ reverse @a ] },        sub { scalar reverse @a } ],
    # sort has NO defined scalar-context behaviour in perl (perlfunc: "the
    # behaviour ... is undefined"), so there is nothing to measure. The old
    # probe here used scalar(()=sort @a), which measures a list-assignment
    # count, not sort -- a different expression entirely.
    [ 'sort @a',      sub { [ sort @a ] },           undef ],
    [ 'keys %h',      sub { [ sort keys %h ] },      sub { scalar keys %h } ],
    [ 'values %h',    sub { [ sort values %h ] },    sub { scalar values %h } ],
    [ 'grep {1} @a',  sub { [ grep {1} @a ] },       sub { scalar( grep {1} @a ) } ],
    [ 'map {$_} @a',  sub { [ map {$_} @a ] },       sub { scalar( map {$_} @a ) } ],
    # split in TRUE scalar context, not scalar(()=split) -- that form measures
    # a list-assignment count (1) rather than split's own scalar result (2).
    [ 'split //,"ab"',sub { [ split //, "ab" ] },    sub { my $x = split //, "ab"; $x } ],
    [ 'localtime(0)', sub { [ localtime(0) ] },      sub { scalar localtime(0) } ],
    # The file name depends on how this script was invoked: replace it.
    [ 'caller',       sub { my @c = caller(0); $c[1] = 'FILE'; [@c] }, sub { scalar caller(0) } ],
    [ '@a itself',    sub { [ @a ] },                sub { scalar @a } ],
    # The comma operator in scalar context. (7,8,9) separates "last" from
    # "count". It discards constants, which warns at COMPILE time, so under
    # fatal warnings it is refused; the string eval measures that refusal.
    [ '(7,8,9)',      sub { [ (7,8,9) ] },           'my $x = (7,8,9); $x' ],
    [ 'wantarray sub', sub { [ ctx() ] },              sub { scalar ctx() } ],
);

printf "%-16s | %-22s | %-16s | %s\n", 'EXPRESSION', 'LIST', 'SCALAR', 'VERDICT';
printf "%s\n", '-' x 80;

for my $p (@PROBES) {
    my ( $label, $lf, $sf ) = @$p;
    my $l = eval { $lf->() } // [];

    # No scalar-context form to measure (perl leaves it undefined).
    if ( !defined $sf ) {
        my $lstr = '(' . join( ',', map { defined $_ ? $_ : 'u' } @$l ) . ')';
        $lstr = substr( $lstr, 0, 20 ) . '..' if length $lstr > 22;
        printf "%-16s | %-22s | %-16s | %s\n", $label, $lstr, 'n/a',
            'undefined in perl';
        next;
    }

    # A string is an expression to compile now: refused (⚠) when it does
    # not compile under fatal warnings, measured non-fatal for its value.
    my ( $sc, $mark ) = ( undef, q() );
    if ( ref $sf ) { $sc = eval { $sf->() } }
    else {
        $mark = eval "$sf; 1" ? q() : q( ⚠);
        use warnings NONFATAL => 'all';
        local $SIG{__WARN__} = sub { };
        $sc = eval $sf;
    }
    $sc = defined $sc ? "$sc" : 'undef';
    $sc = substr( $sc, 0, 14 ) . '..' if length $sc > 16;

    my $n     = scalar @$l;
    my $last  = @$l && defined $l->[-1] ? "$l->[-1]" : '';
    my $first = @$l && defined $l->[0] ? "$l->[0]" : '';
    my $verdict =
        ( "$sc" eq "$n" )     ? 'coercion (count)'
      : ( "$sc" eq "$last" )  ? 'coercion (last)'
      : ( "$sc" eq "$first" ) ? 'projection (first)'
      :                         'DISPATCH';

    my $lstr = '(' . join( ',', map { defined $_ ? $_ : 'u' } @$l ) . ')';
    $lstr = substr( $lstr, 0, 20 ) . '..' if length $lstr > 22;
    printf "%-16s | %-22s | %-16s | %s\n", $label, $lstr, $sc, $verdict . $mark;
}

say "";
say "# A DISPATCH row means: no coercion of the list result yields the";
say "# scalar result, so two rules are needed, selected by context.";
say "# A row marked ⚠ is refused under fatal warnings; its value is measured";
say "# with warnings non-fatal.";
