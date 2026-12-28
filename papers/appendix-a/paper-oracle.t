#!/usr/bin/perl
# ABOUTME: Proves the formal paper's membership claims against perl itself, the oracle.
# ABOUTME: Each section matches one definition in 2-perl-types-formal.md; any mismatch fails.
use v5.44;
use utf8;
use warnings FATAL => "all";

# Recorded before any module loads: version::parse is built into the interpreter.
my $VERSION_PARSE_IS_BUILTIN;
BEGIN { $VERSION_PARSE_IS_BUILTIN = defined &version::parse && !exists $INC{"version.pm"} }
use Test::More;
use FindBin;
use lib $FindBin::Bin;
use Membership;

binmode Test::More->builder->$_, ':encoding(UTF-8)' for qw(output failure_output todo_output);

# A native class, for the Object witness.
use experimental "class";
class Oracle::Point { field $x = 1; method x { $x } }

# The rule as it stood without diagnostics: eq, == and boolean only.
sub equiv_without_diagnostics ($x, $y) {
    no warnings;
    return "$x" eq "$y" && ( 0 + $x ) == ( 0 + $y ) && !!$x == !!$y;
}

subtest 'Observational equivalence: diagnostics are part of the judgment [[equiv-42]] [[equiv-42-coercions]] [[equiv-diagnostics-matter]] [[equiv-nan-reflexive]] [[false-is-dualvar]]' => sub {
    use Scalar::Util qw(dualvar);
    no warnings 'once';

    ok equiv( 42, "42" ),   '42 ≡ "42": no coercion separates them';
    ok equiv( true, 1 ),    'true ≡ 1';
    ok equiv( true, "1" ),  'true ≡ "1"';
    ok equiv( 1.0, 1 ),     '1.0 ≡ 1';
    ok equiv( "NaN", "NaN" ), '"NaN" ≡ "NaN": the relation is reflexive';

    ok !equiv( false, "" ),    'false ≢ "": 0+"" is refused, 0+false is 0';
    ok !equiv( undef, "" ),    'undef ≢ "": ⇓^Str refuses undef, not ""';
    ok !equiv( false, 0 ),     'false ≢ 0: they stringify differently';
    ok !equiv( 0, "" ),        '0 ≢ ""';
    ok !equiv( dualvar( 42, "hello" ), "hello" ), 'dualvar(42,"hello") ≢ "hello"';
    ok !equiv( dualvar( 42, "hello" ), 42 ),      'dualvar(42,"hello") ≢ 42';

    # Why the diagnostics are needed: without them the rule identifies
    # values that the paper's lattice separates.
    ok equiv_without_diagnostics( false, "" ),
        'without diagnostics, false and "" are identified';
    ok equiv_without_diagnostics( undef, "" ),
        'without diagnostics, undef and "" are identified';
    ok !equiv_without_diagnostics( "NaN", "NaN" ),
        'without string comparison of numbers, "NaN" is not equivalent to itself';
    my $q = 1e16 / 7;
    ok( ( 0 + $q ) ne ( 0 + "$q" ), '1e16/7 and its string print differently as numbers' );
    ok equiv( $q, "$q" ) && $MEMBER{Num}->($q) && !$MEMBER{DualVar}->($q), 'yet they are equivalent, and 1e16/7 is a Num';
    my ($big, $minus) = (2170000000000000, -1);
    my ($fresh, $used) = ($big / $minus, $big / $minus);
    my $sum = $used + 0;
    isnt "$used", "$fresh", 'a whole float prints otherwise once it is used as a number';
    ok $MEMBER{Int}->( $big / $minus ), 'and it is an Int all the same';
    ok $MEMBER{Int}->( 2**53 / 1 - 924 ), 'as is one perl prints with an exponent';
    ok !equiv( 9223372036854775807, 9223372036854775806 ), 'integers that differ in the 19th digit are not equivalent';
};

subtest 'Observers: a stand-in is admissible only when an operation backs it [[refaddr-collapses]] [[observer-table]] [[require-separates]] [[observer-stand-ins]] [[true-is-one]]' => sub {
    use Scalar::Util qw(isvstring refaddr);
    use builtin qw(created_as_number created_as_string is_bool);
    no warnings 'experimental::builtin';
    use File::Temp qw(tempdir);

    # version::parse lives in the interpreter (universal.c): no file is loaded.
    ok $VERSION_PARSE_IS_BUILTIN, 'version::parse is available without loading version.pm';
    my $parse = sub ($v) { my $o = eval { version->parse($v) }; defined $o ? $o->stringify : undef };

    # VString: the V magic is read by an admissible operation.
    ok v49.50 eq "12", 'v49.50 and "12" are the same string';
    ok equiv( v49.50, "12" ), 'and no coercion separates them';
    isnt $parse->(v49.50), $parse->("12"), 'version::parse separates them: v49.50 vs 12';
    is $parse->("\x01\x02\x03"), undef, 'a plain string of the same bytes as v1.2.3 is not a version';
    is $parse->(v1.2.3), 'v1.2.3', 'v1.2.3 parses as the version it was written as';

    # The stand-in: isvstring(v) iff version::parse separates v from a copy
    # built by concatenation, which keeps the bytes and drops the mark.
    my @strings = (
        [ 'v1.2.3',         v1.2.3 ],  [ 'v49.50', v49.50 ], [ '"\x01\x02\x03"', "\x01\x02\x03" ],
        [ '"12"',           "12" ],    [ '"1.2.3"', "1.2.3" ], [ '"v1.2.3"', "v1.2.3" ],
        [ '"hello"',        "hello" ], [ '42', 42 ],         [ '""', "" ],
    );
    for (@strings) {
        my ( $name, $s ) = @$_;
        my $separated = ( $parse->($s) // '' ) ne ( $parse->( "" . $s ) // '' );
        is !!isvstring($s), !!$separated, "isvstring stands in for version::parse on $name";
    }
    ok( ( ref \( my $copy = v1.2.3 ) ) eq 'VSTRING', 'the mark survives copying' );

    # created_as_*: no admissible operation reads it.
    ok created_as_number(42) && created_as_string("42"), '42 and "42" carry different marks';
    ok equiv( 42, "42" ), 'no coercion separates them';
    is $parse->(42), $parse->("42"), 'version::parse does not separate them';

    # require does read the mark, and it is not T-determined: its result
    # depends on the filesystem, the store σ the T-determined clause excludes.
    my $num = 42;
    my $str = "42";
    like( ( eval { require $num; 1 } ? '' : $@ ), qr/^Perl v42\.0\.0 required/,
        'require 42 (a number) is a version check' );
    like( ( eval { require $str; 1 } ? '' : $@ ), qr/^Can't locate 42 in \@INC/,
        'require "42" (a string) looks for a file' );
    my $dir = tempdir( CLEANUP => 1 );
    open my $fh, '>', "$dir/42" or die "$dir/42: $!";
    print {$fh} "1;\n";
    close $fh;
    {
        local @INC = ( $dir, @INC );
        delete local $INC{42};
        ok eval { require $str; 1 }, 'with a file named 42 on @INC, require "42" succeeds: it reads σ';
    }

    # is_bool: no admissible operation separates true from 1.
    ok is_bool(true) && !is_bool(1), 'true and 1 carry different marks';
    ok equiv( true, 1 ), 'no coercion separates them';
    is $parse->(true), $parse->(1), 'version::parse does not separate them';

    # defined: stands in for "both ⇓^Str and ⇓^Num report the value lossy".
    for ( [ 'undef', undef ], [ '""', "" ], [ '0', 0 ], [ 'false', false ], [ '"hello"', "hello" ], [ '[]', [] ] ) {
        my ( $name, $v ) = @$_;
        my $both_refuse = ( to_str($v) )[1] && ( to_num($v) )[1];
        is !!defined($v), !$both_refuse, "defined stands in for the coercion refusals on $name";
    }

    # Object: reftype OBJECT stands in for "every dereference dies, method
    # dispatch does not".
    {
        my $o = Oracle::Point->new;
        is Scalar::Util::reftype($o), 'OBJECT', 'a class instance has reftype OBJECT';
        ok !eval { my $s = $$o; 1 },        'scalar dereference of an Object dies';
        ok !eval { my @a = @$o; 1 },        'array dereference of an Object dies';
        ok !eval { my %h = %$o; 1 },        'hash dereference of an Object dies';
        ok !eval { $o->(); 1 },             'code dereference of an Object dies';
        ok eval { $o->can('x'); 1 },        'method dispatch on an Object works';
    }

    # refaddr: separates every allocation, so it backs no type.
    my ( $p, $q ) = ( [1], [1] );
    isnt refaddr($p), refaddr($q), 'refaddr separates two equal arrays';
};

# The scalar witnesses, and the verdict the paper's lattice requires.
#                                    Str Num Int Undef
my @SCALARS = (
    [ 'true',                 true,                     1, 1, 1, 0 ],
    [ 'false',                false,                    0, 0, 0, 0 ],
    [ '1',                    1,                        1, 1, 1, 0 ],
    [ '"1"',                  "1",                      1, 1, 1, 0 ],
    [ '0',                    0,                        1, 1, 1, 0 ],
    [ '""',                   "",                       1, 0, 0, 0 ],
    [ 'undef',                undef,                    0, 0, 0, 1 ],
    [ '42',                   42,                       1, 1, 1, 0 ],
    [ '"42"',                 "42",                     1, 1, 1, 0 ],
    [ '-7',                   -7,                       1, 1, 1, 0 ],
    [ '3.14',                 3.14,                     1, 1, 0, 0 ],
    [ '"3.14"',               "3.14",                   1, 1, 0, 0 ],
    [ '"1.0"',                "1.0",                    1, 0, 0, 0 ],
    [ '"hello"',              "hello",                  1, 0, 0, 0 ],
    [ '"0 but true"',         "0 but true",             1, 0, 0, 0 ],
    [ '"NaN"',                "NaN",                    1, 0, 0, 0 ],
    [ '"Inf"',                "Inf",                    1, 0, 0, 0 ],
    [ 'v1.2.3',               v1.2.3,                   1, 0, 0, 0 ],
    [ 'dualvar(42,"hello")',  Scalar::Util::dualvar( 42, "hello" ), 0, 0, 0, 0 ],
    [ '[]',                   [],                       0, 0, 0, 0 ],
    [ '{}',                   {},                       0, 0, 0, 0 ],
);

subtest 'Str, Num, Int and Undef are decided by operations alone [[scalar-type-examples]] [[str-exclusions]] [[int-num-str-chain]] [[refs-not-str]]' => sub {
    for (@SCALARS) {
        my ( $name, $v, $str, $num, $int, $undef ) = @$_;
        is !!is_str($v),   !!$str,   sprintf '%-22s %s Str',   $name, $str   ? '∈' : '∉';
        is !!is_num($v),   !!$num,   sprintf '%-22s %s Num',   $name, $num   ? '∈' : '∉';
        is !!is_int($v),   !!$int,   sprintf '%-22s %s Int',   $name, $int   ? '∈' : '∉';
        is !!is_undef($v), !!$undef, sprintf '%-22s %s Undef', $name, $undef ? '∈' : '∉';
    }

    is scalar(@SCALARS), 21, 'the verdicts are checked on 21 witnesses [[twenty-one-witnesses]]';

    # Int <: Num <: Str, on every witness.
    for (@SCALARS) {
        my ( $name, $v ) = @$_;
        ok !is_int($v) || is_num($v), "$name: Int ⊆ Num";
        ok !is_num($v) || is_str($v), "$name: Num ⊆ Str";
        ok !( is_undef($v) && is_str($v) ), "$name: Undef ∩ Str = ∅";
    }

    # The table under the definitions: which part of ≡ excludes each value.
    is_deeply [ ( to_str(undef) )[1], ( to_num(undef) )[1] ], [ 1, 1 ], '⇓^Str and ⇓^Num both refuse undef';
    is_deeply [ ( to_str("") )[1], ( to_num("") )[1] ], [ 0, 1 ],       'only ⇓^Num refuses ""';
    is_deeply [ ( to_num(false) )[1], ( to_num("") )[1] ], [ 0, 1 ],    '0 + false is accepted; 0 + "" is refused';
    is_deeply [ to_num( Scalar::Util::dualvar( 42, "hello" ) ) ], [ 42, 0 ], 'the DualVar numifies to 42';
    is_deeply [ to_num("hello") ], [ undef, 1 ],                 'its string is refused by ⇓^Num';
    my $ref = [];
    ok( ( to_num($ref) )[0] == Scalar::Util::refaddr($ref) && !( to_num($ref) )[1], 'a reference numifies to its address' );
    is_deeply [ to_num("$ref") ], [ undef, 1 ],                  'its string is refused by ⇓^Num';

    # Which component excludes each failing value.
    ok !num_contracts("NaN"),  '"NaN" fails the contracts: NaN != NaN';
    ok !num_contracts("Inf"),  '"Inf" fails the contracts: Inf - Inf is not 0';
    ok num_contracts( Scalar::Util::dualvar( 42, "hello" ) ),
        'dualvar(42,"hello") passes every numeric contract: syntactic preservation excludes it';
    ok num_contracts("0 but true"), '"0 but true" passes the contracts too; the round trip excludes it';
};

my @BOOLEANS = (
    #  name                 value                                    True False DualVar
    [ 'true',               true,                                    1, 0, 0 ],
    [ '!!1',                !!1,                                     1, 0, 0 ],
    [ '1',                  1,                                       1, 0, 0 ],
    [ '"1"',                "1",                                     1, 0, 0 ],
    [ '1.0',                1.0,                                     1, 0, 0 ],
    [ 'dualvar(1,"1")',     Scalar::Util::dualvar( 1, "1" ),         1, 0, 0 ],
    [ 'false',              false,                                   0, 1, 1 ],
    [ '!!0',                !!0,                                     0, 1, 1 ],
    [ 'not 1',              !1,                                      0, 1, 1 ],
    [ '0 == 1',             0 == 1,                                  0, 1, 1 ],
    [ 'dualvar(0,"")',      Scalar::Util::dualvar( 0, "" ),          0, 1, 1 ],
    [ '0',                  0,                                       0, 0, 0 ],
    [ '""',                 "",                                      0, 0, 0 ],
    [ '"0"',                "0",                                     0, 0, 0 ],
    [ 'undef',              undef,                                   0, 0, 0 ],
    [ '2',                  2,                                       0, 0, 0 ],
    [ '"hello"',            "hello",                                 0, 0, 0 ],
    [ 'dualvar(42,"hello")', Scalar::Util::dualvar( 42, "hello" ),   0, 0, 1 ],
    [ 'dualvar(0,"x")',     Scalar::Util::dualvar( 0, "x" ),         0, 0, 1 ],
    [ '[]',                 [],                                      0, 0, 0 ],
);

subtest 'Boolean is True ∪ False, decided by ≡ [[false-not-str]] [[boolean-classes]] [[false-is-dualvar]] [[boolean-edges]] [[example-boolean]]' => sub {
    for (@BOOLEANS) {
        my ( $name, $v, $t, $f, $d ) = @$_;
        is !!is_true($v),    !!$t, sprintf '%-20s %s True',    $name, $t ? '∈' : '∉';
        is !!is_false($v),   !!$f, sprintf '%-20s %s False',   $name, $f ? '∈' : '∉';
        is !!is_dualvar($v), !!$d, sprintf '%-20s %s DualVar', $name, $d ? '∈' : '∉';
        is !!is_boolean($v), !!( $t || $f ),
            sprintf '%-20s %s Boolean (the fixed points of ⇓^Boolean)', $name, ( $t || $f ) ? '∈' : '∉';
    }

    # The edges these definitions force, checked on every witness.
    for ( @BOOLEANS, @SCALARS ) {
        my ( $name, $v ) = @$_;
        ok !is_true($v)  || is_int($v),     "$name: True ⊆ Int";
        ok !is_false($v) || is_dualvar($v), "$name: False ⊆ DualVar";
        ok !( is_true($v) && is_false($v) ), "$name: True ∩ False = ∅";
        ok !( is_dualvar($v) && is_str($v) ), "$name: DualVar ∩ Str = ∅";
    }

    # The coercion rules for ⇓^Boolean (Appendix A).
    for ( [ "0", 0 ], [ q("0"), "0" ], [ q(""), "" ], [ "undef", undef ] ) {
        ok equiv( ( to_bool( $_->[1] ) )[0], false ), "!!$_->[0] is false";
    }
    for ( [ "2", 2 ], [ q("hello"), "hello" ], [ "[]", [] ], [ q("0.0"), "0.0" ] ) {
        ok equiv( ( to_bool( $_->[1] ) )[0], true ), "!!$_->[0] is true";
    }

    # The witnesses for the overlaps that make the lattice a DAG.
    ok is_boolean(true) && is_int(true),       'true ∈ Boolean ∩ Int';
    ok is_boolean(1) && is_int(1),             '1 ∈ Boolean ∩ Int';
    ok is_boolean(false) && is_dualvar(false), 'false ∈ Boolean ∩ DualVar';
    ok !is_str(false),                         'false ∉ Str, so Boolean ⊄ Str';
    ok !is_boolean(2) && is_int(2),            '2 ∈ Int \ Boolean, so Int ⊄ Boolean';
};

# ---------------------------------------------------------------------------
# Tied[C]: a tie replaces the container's operations with user code, so a
# tied container is not a C. Running code is behaviour.
# ---------------------------------------------------------------------------
package Oracle::Yada {
    sub TIESCALAR ($class) { bless {}, $class }
    sub FETCH ($self) { ... }
    sub STORE ( $self, $v ) { ... }
}
package Oracle::LyingArray {
    sub TIEARRAY ($class) { bless { a => [] }, $class }
    sub FETCH ( $self, $i ) { "LIE($i)" }
    sub STORE ( $self, $i, $v ) { $self->{a}[$i] = $v }
    sub FETCHSIZE ($self) { 99 }
    sub STORESIZE ( $self, $n ) { $#{ $self->{a} } = $n - 1 }
    sub CLEAR ($self) { @{ $self->{a} } = () }
    sub EXTEND { }
}
our $FETCHES = 0;
package Oracle::HonestScalar {
    sub TIESCALAR ( $class, $v ) { bless \$v, $class }
    sub FETCH ($self) { $main::FETCHES++; $$self }
    sub STORE ( $self, $v ) { $$self = $v }
}

subtest 'Tied[C] is a sibling of C, not a subtype [[tied-reftype]] [[dishonest-tie]] [[honest-tie]] [[tie-storage-observers]] [[defined-tied]] [[tie-fetchsize]] [[tie-vs-bless]]' => sub {
    use B ();

    # A dishonest tie fails C's operations.
    tie my $yada, 'Oracle::Yada';
    ok !eval { my $copy = $yada; 1 }, 'a tied scalar whose FETCH is ... cannot be read';
    like $@, qr/\AUnimplemented/, 'it dies "Unimplemented"';
    my $plain;
    ok eval { my $copy = $plain; 1 }, 'an untied scalar can';

    tie my @lying, 'Oracle::LyingArray';
    @lying = ( 1, 2, 3 );
    is scalar(@lying), 99,      'scalar(@tied) is what FETCHSIZE says: 99 for three stores';
    is $lying[0], 'LIE(0)',     '$tied[0] runs FETCH, not an array read';
    my @plain = ( 1, 2, 3 );
    is scalar(@plain), 3,       'scalar(@plain) is the element count';

    # The structural observers say Array regardless: they are not stand-ins.
    is B::class( B::svref_2object( \@lying ) ), 'AV',     'B::class of the tied array is AV';
    is Scalar::Util::reftype( \@lying ), 'ARRAY',         'reftype of a ref to it is ARRAY';

    # An honest tie gives the right results and still runs code the program
    # can observe: reading it changes $FETCHES, reading a plain scalar does not.
    tie my $honest, 'Oracle::HonestScalar', 42;
    my $plain42 = 42;
    local $FETCHES = 0;
    my $r1 = $honest;
    is $r1, 42,       'an honest tie returns the stored value';
    is $FETCHES, 1,   'and reading it ran FETCH, a change to program state';
    my $r2 = $plain42;
    is $FETCHES, 1,   'reading the untied scalar ran nothing';
    ok equiv( $r1, $r2 ), 'the values read are equivalent; the operations that read them are not';

    # defined tied stands in for "this container's operations dispatch to
    # user code".
    for ( [ 'tied scalar', \$honest, 1 ], [ 'plain scalar', \$plain42, 0 ] ) {
        my ( $name, $ref, $tied ) = @$_;
        local $FETCHES = 0;
        my $read = $$ref;
        is !!defined( tied $$ref ), !!$FETCHES, "defined tied agrees with dispatch on the $name";
    }
    untie $honest;
    local $FETCHES = 0;
    my $after = $honest;
    is $FETCHES, 0, 'after untie, reading runs no code';
    ok !defined tied($honest), 'and defined tied is false';
};

sub equiv_without_glob ( $x, $y ) {
    join( "\0", map { $_ // q((refused)) } to_str($x), to_num($x), to_bool($x) ) eq join( "\0", map { $_ // q((refused)) } to_str($y), to_num($y), to_bool($y) );
}

subtest 'Glob is a Scalar, and not a Str [[equiv-glob]] [[glob-is-scalar]] [[glob-not-str]]' => sub {
    use B ();
    my $c = *STDOUT;

    # A scalar holds the glob itself: not a reference, not a name.
    is ref($c), '', 'my $c = *STDOUT holds no reference';
    is Scalar::Util::reftype($c), undef, 'reftype $c is undef';
    is B::class( B::svref_2object( \$c ) ), 'GV', 'the scalar\'s own body is a glob';
    ok Scalar::Util::refaddr( *{$c}{IO} ) == Scalar::Util::refaddr( *STDOUT{IO} ), 'it shares STDOUT\'s IO slot';
    my $buf = '';
    {
        local *STDOUT;
        open STDOUT, '>', \$buf or die;
        my $d = *STDOUT;
        print {$d} 'through the copy';
        close STDOUT;
    }
    is $buf, 'through the copy', 'print {$c} writes to the glob\'s handle';

    # Stored and retrieved with its identity: Glob ⊆ Scalar.
    my $copy = $c;
    ok equiv( $copy, $c ) && Scalar::Util::refaddr( *{$copy}{IO} ) == Scalar::Util::refaddr( *STDOUT{IO} ),
        'copied through another scalar, it is still the same glob';

    # Glob ∉ Str: without ⇓^Glob the glob and its name are equivalent.
    my $name = "$c";
    is $name, '*main::STDOUT', 'a glob stringifies to its name';
    ok equiv_without_glob( $c, $name ), 'Str, Num and Boolean coercions do not separate it from that string';
    ok !equiv( $c, $name ), 'with ⇓^Glob they are separated';
    ok !eval { use strict "refs"; my $x = *{$name}; 1 }, '*{"*main::STDOUT"} is refused under strict refs';
    ok !is_str($c), 'so a glob is not a Str';

    # The numeric coercion of globs (Coercion Judgments).
    is_deeply [ to_num(*STDOUT) ], [ undef, 1 ], q(0 + *STDOUT is refused);
    is_deeply [ to_num("*main::STDOUT") ], [ undef, 1 ], q(0 + "*main::STDOUT" is refused too);
    is_deeply [ to_num("hello") ], [ undef, 1 ], q(the "hello" path);
    ok( ( to_num( \*STDOUT ) )[0] == Scalar::Util::refaddr( \*STDOUT ), q(0 + \*STDOUT is its address) );

    # A ref to a glob passes the Scalar round trip.
    my $r = \*STDOUT;
    is "${\ ${$r} }", '*main::STDOUT', '${\*STDOUT} is the glob';
    ok Scalar::Util::refaddr( \${$r} ) == Scalar::Util::refaddr($r), q(\${\*STDOUT} round-trips: Ref[Glob] ⊆ Ref[Scalar]);

    for ( [ 'my $c = *STDOUT', $c, 1 ], [ '*STDOUT', *STDOUT, 1 ], [ '\*STDOUT', \*STDOUT, 0 ],
          [ '"*main::STDOUT"', "*main::STDOUT", 0 ], [ '"STDOUT"', "STDOUT", 0 ], [ '42', 42, 0 ], [ 'undef', undef, 0 ] ) {
        my ( $n, $v, $want ) = @$_;
        is !!is_glob($v), !!$want, sprintf '%-18s %s Glob', $n, $want ? '∈' : '∉';
    }

    # ⇓^Glob refuses every non-glob scalar alike, so it changes no verdict
    # elsewhere: the Str, Num, Int, Undef and Boolean sections run with it.
    for ( @SCALARS, @BOOLEANS ) {
        my ( $n, $v ) = @$_;
        next if ref $v;
        ok( ( to_glob($v) )[1], "⇓^Glob refuses $n" );
    }
};

# ---------------------------------------------------------------------------
# Ref[T], as Membership.pm defines it. A dereference overload is a coercion into T, not membership.
# ---------------------------------------------------------------------------
package Oracle::Fakes { use overload '@{}' => sub { [ 7, 8, 9 ] }, fallback => 1; }
package Oracle::Keeps { use overload '@{}' => sub { $_[0]{arr} }, fallback => 1; }
package Oracle::Lies  { use overload '@{}' => sub { die "no\n" }, fallback => 1; }
package Oracle::K     { sub m1 { 1 } }

my %REFTYPE = ( Scalar => 'SCALAR', Array => 'ARRAY', Hash => 'HASH', Code => 'CODE', Glob => 'GLOB' );
my %DEREF_OVERLOAD = ( Scalar => '${}', Array => '@{}', Hash => '%{}', Code => '&{}', Glob => '*{}' );

my $tied_ref = do { tie my @t, 'Oracle::LyingArray'; \@t };
my $lexical_fh = do { open my $fh, '<', $0 or die "$0: $!"; $fh };
my @REFS = (
    #  name                           value                                   Scalar Array Hash Code Glob Blessed
    [ '[1,2]',                        [ 1, 2 ],                               0, 1, 0, 0, 0, 0 ],
    [ 'bless [1,2], K',               bless( [ 1, 2 ], 'Oracle::K' ),         0, 1, 0, 0, 0, 1 ],
    [ '{a=>1}',                       { a => 1 },                             0, 0, 1, 0, 0, 0 ],
    [ 'bless {a=>1}, K',              bless( { a => 1 }, 'Oracle::K' ),       0, 0, 1, 0, 0, 1 ],
    [ '\my $s',                       \my $s,                                 1, 0, 0, 0, 0, 0 ],
    [ 'bless \my $t, K',              bless( \my $t, 'Oracle::K' ),           1, 0, 0, 0, 0, 1 ],
    [ 'sub {}',                       sub { 7 },                              0, 0, 0, 1, 0, 0 ],
    [ 'bless sub {}, K',              bless( sub { 7 }, 'Oracle::K' ),        0, 0, 0, 1, 0, 1 ],
    [ '\*STDOUT',                     \*STDOUT,                               1, 0, 0, 0, 1, 0 ],
    [ 'open my $fh',                  $lexical_fh,                            1, 0, 0, 0, 1, 0 ],
    [ 'Fakes over \my $o',            bless( \my $o, 'Oracle::Fakes' ),       1, 0, 0, 0, 0, 1 ],
    [ 'Keeps {arr=>[1]}',             bless( { arr => [1] }, 'Oracle::Keeps' ), 0, 0, 1, 0, 0, 1 ],
    [ 'Lies over [1]',                bless( [1], 'Oracle::Lies' ),           0, 0, 0, 0, 0, 1 ],
    [ 'Object (class instance)',      Oracle::Point->new,                     0, 0, 0, 0, 0, 1 ],
    [ '\@tied',                       $tied_ref,                              0, 0, 0, 0, 0, 0 ],
);

subtest 'Ref[T] by the round trip; overloads are coercions [[ref-round-trip]] [[blessed-in-ref-t]] [[deref-overload]] [[blessed-by-string]] [[ref-glob-nesting]] [[reftype-stand-in]] [[blessed-hashref]] [[arrayref-stand-in]]' => sub {
    my @kinds = qw(Scalar Array Hash Code Glob);
    for (@REFS) {
        my ( $name, $v, @want ) = @$_;
        my $blessed = pop @want;
        for my $i ( 0 .. $#kinds ) {
            is !!is_ref_of( $v, $kinds[$i] ), !!$want[$i],
                sprintf '%-24s %s Ref[%s]', $name, $want[$i] ? '∈' : '∉', $kinds[$i];
        }
        is !!is_blessed_ref($v), !!$blessed, sprintf '%-24s %s Blessed[Ref]', $name, $blessed ? '∈' : '∉';

        # Ref[T] types are pairwise disjoint on every witness, apart from the
        # nesting Ref[Glob] ⊆ Ref[Scalar] that Glob ⊆ Scalar gives.
        my @in = grep { is_ref_of( $v, $_ ) } @kinds;
        @in = grep { $_ ne 'Scalar' } @in if is_ref_of( $v, 'Glob' );
        ok @in <= 1, "$name is in at most one Ref[T], up to Ref[Glob] ⊆ Ref[Scalar]";
        ok !is_ref_of( $v, 'Glob' ) || is_ref_of( $v, 'Scalar' ), "$name: Ref[Glob] ⊆ Ref[Scalar]";

        # The stand-ins: reftype names T (or a glob, for Scalar), no
        # T-dereference overload, the referent is not tied. defined blessed
        # stands in for the class in the string coercion.
        for my $k (@kinds) {
            my $rt = Scalar::Util::reftype($v) // '';
            my $stand_in = ( $rt eq $REFTYPE{$k} || ( $k eq 'Scalar' && $rt eq 'GLOB' ) )
                && !overload::Method( $v, $DEREF_OVERLOAD{$k} )
                && !referent_is_tied( $v, $k );
            is !!$stand_in, !!is_ref_of( $v, $k ), "$name: the reftype stand-in agrees for Ref[$k]";
        }
        is !!defined( Scalar::Util::blessed($v) ), !!is_blessed_ref($v),
            "$name: defined blessed agrees with the string coercion";
    }

    # Why the overloaded witnesses fail: each step of the round trip.
    my $fakes = bless \my $f, 'Oracle::Fakes';
    is "@$fakes", '7 8 9', 'Fakes: @{} yields an array (a coercion into Array)';
    isnt Scalar::Util::refaddr( \@$fakes ), Scalar::Util::refaddr($fakes), 'but \@{$fakes} is a different reference';
    push @$fakes, 99;
    is "@$fakes", '7 8 9', 'and a push through it is lost';

    my $keeps = bless { arr => [1] }, 'Oracle::Keeps';
    push @$keeps, 2;
    is "@$keeps", '1 2', 'Keeps: a push through @{} persists (semantic fulfilment holds)';
    isnt Scalar::Util::refaddr( \@$keeps ), Scalar::Util::refaddr($keeps),
        'but \@{$keeps} is a different reference (syntactic preservation fails)';

    ok !eval { my $l = bless [1], q(Oracle::Lies); my @x = @$l; 1 }, 'Lies: @{} dies';

    # String coercion separates blessed from unblessed. Method dispatch does
    # not: a handle dispatches through its IO slot without being blessed.
    ok eval { my $r = \*STDOUT; $r->can(q(can)); 1 }, 'a method call on the unblessed \*STDOUT works';
    is Scalar::Util::blessed( *STDOUT{IO} ), 'IO::File', 'it dispatches through *STDOUT{IO}, which is blessed';
    ok !is_blessed_ref( \*STDOUT ), 'yet \*STDOUT itself is not blessed';
    ok !eval { [1]->m1; 1 }, 'a method call on an unblessed array reference dies';

    open my $u,  '<', $0 or die "$0: $!";
    open my $bb, '<', $0 or die "$0: $!";
    bless $bb, 'IO::File';
    like "$u",  qr/\AGLOB\(0x/,           'an unblessed handle stringifies as GLOB(...)';
    like "$bb", qr/\AIO::File=GLOB\(0x/,  'the same kind of handle blessed into IO::File names its class';
    ok defined readline($u) && defined readline($bb), 'readline works on both';
    ok eval { $u->can('can'); $bb->can('can'); 1 }, 'method dispatch works on both';
    ok( ( 0 + $u ) == Scalar::Util::refaddr($u) && ( 0 + $bb ) == Scalar::Util::refaddr($bb),
        'both numify to their address' );

    # Every way reftype reports a Scalar referent passes the Scalar round trip.
    my $str = "hello";
    for ( [ '\\\\1 (REF)', \\1, q(REF) ], [ q(\v1.2.3 (VSTRING)), \v1.2.3, q(VSTRING) ],
          [ q(\substr (LVALUE)), \substr( $str, 0, 2 ), q(LVALUE) ], [ q(\1 (SCALAR)), \1, q(SCALAR) ] ) {
        my ( $n, $r, $rt ) = @$_;
        is Scalar::Util::reftype($r), $rt, "$n: reftype is $rt";
        ok is_ref_of( $r, q(Scalar) ), "$n is in Ref[Scalar]";
    }

    # Regexp and IO have no dereference operator; their referents' own
    # operations work through blessed references.
    my $qr = qr/a(b)c/;
    is Scalar::Util::reftype($qr), q(REGEXP), q(qr// has reftype REGEXP);
    ok is_blessed_ref($qr), q(and is blessed);
    ok( ( "xabcx" =~ $qr ) && $1 eq q(b), q(and matches) );
    my $io = *{$lexical_fh}{IO};
    is Scalar::Util::reftype($io), q(IO), q(*{$fh}{IO} has reftype IO);
    ok is_blessed_ref($io), q(and is blessed);
    ok defined readline($io), q(and readline works through it);

    # Blessed[Ref[T]] := Ref[T] ∩ Blessed[Ref]: the blessed array ref
    # passes the same round trip as the unblessed one.
    my $b = bless [ 1, 2 ], 'Oracle::K';
    ok is_ref_of( $b, 'Array' ) && is_blessed_ref($b), 'bless [1,2] is in Ref[Array] ∩ Blessed[Ref]';
    is_deeply [ do { my $h = bless { a => 1 }, q(Oracle::K); sort keys %$h } ], ['a'],
        'every hash operation works on a blessed hash';
};

# ---------------------------------------------------------------------------
# The hierarchy against perl. lattice.pl is the paper's Complete Type
# Hierarchy; here every type under Scalar is given its membership test, and
# perl decides each witness. Four things must hold, or the test fails:
#
#   1. every type is inhabited by some witness;
#   2. every edge A <: B holds on every witness;
#   3. every NON-edge has a witness in A \ B (else the lattice claims a
#      distinction perl does not make);
#   4. every witness in A ∩ B is in meet(A, B).
# ---------------------------------------------------------------------------

format ORACLE_FORMAT =
.
my @LATTICE_WITNESSES = (
    ( map { [ $_->[0], $_->[1] ] } @SCALARS, @BOOLEANS, @REFS ),
    [ '9**9**9',                  9**9**9 ],
    [ '-9**9**9',                 -9**9**9 ],
    [ '1e16/7',                   1e16 / 7 ],
    [ 'my $c = *STDOUT',          do { my $c = *STDOUT; $c } ],
    [ '\\\\1',                    \\1 ],
    [ '\v1.2.3',                  \v1.2.3 ],
    [ '\substr',                  do { my $s = "hello"; \substr( $s, 0, 2 ) } ],
    [ 'bless \substr, K',         do { my $s = "hello"; bless \substr( $s, 0, 2 ), 'Oracle::K' } ],
    [ q(bless \*FOO, K),           do { no warnings q(once); bless( \*ORACLE_FOO, q(Oracle::K) ) } ],
    [ 'qr/x/',                    qr/x/ ],
    [ '\(my $re = ${qr/x/})',     do { my $re = ${ qr/x/ }; \$re } ],
    [ '*STDOUT{IO}',              *STDOUT{IO} ],
    [ '*F{FORMAT}',               *ORACLE_FORMAT{FORMAT} ],
    [ 'bless *F{FORMAT}, K',      do { format ORACLE_FORMAT2 =
.
        bless *ORACLE_FORMAT2{FORMAT}, 'Oracle::K' } ],
);

subtest 'The hierarchy holds in perl: edges, non-edges, meets [[hierarchy-checked]] [[meets-checked]]' => sub {
    my @types = sort grep { lattice_subtype( $_, 'Scalar' ) } keys $PARENTS->%*, 'Scalar';
    my @missing = grep { !$MEMBER{$_} } @types;
    is_deeply \@missing, [], 'every type under Scalar has a membership test';

    my %in;    # type => [ witness names ]
    for my $t (@types) {
        $in{$t} = { map { $_->[0] => 1 } grep { $MEMBER{$t}->( $_->[1] ) } @LATTICE_WITNESSES };
    }

    # The Regex section's claims about references to patterns.
    my $re = ${ qr/a(b)c/ };
    ok !is_blessed_ref( \$re ), q(a reference to a copied pattern is unblessed [[regex-referent]]);
    ok( ( "xabcx" =~ ${ \$re } ), q(and matches) );
    ok is_blessed_ref( \${ qr/x/ } ), q(\${ qr/x/ } is blessed: the blessing is on the referent);
    ok is_ref_of( qr/x/, q(Scalar) ), q(qr// passes the Scalar round trip);

    # 1. Inhabited.
    ok scalar( keys $in{$_}->%* ), "$_ is inhabited" for @types;

    # 2. Edges hold on every witness.
    for my $a (@types) {
        for my $b ( grep { $_ ne $a && lattice_subtype( $a, $_ ) } @types ) {
            my @bad = grep { !$in{$b}{$_} } sort keys $in{$a}->%*;
            ok !@bad, "$a <: $b" . ( @bad ? " fails on: @bad" : '' );
        }
    }

    # 3. Non-edges have a witness.
    for my $a (@types) {
        for my $b ( grep { !lattice_subtype( $a, $_ ) } @types ) {
            my @w = grep { !$in{$b}{$_} } sort keys $in{$a}->%*;
            ok scalar(@w), "$a ⊄ $b" . ( @w ? " (witness: $w[0])" : ': no witness in perl' );
        }
    }

    # 4. Meets contain every common witness.
    for my $i ( 0 .. $#types ) {
        for my $j ( $i + 1 .. $#types ) {
            my ( $a, $b ) = @types[ $i, $j ];
            my @lb = grep { lattice_subtype( $_, $a ) && lattice_subtype( $_, $b ) } @types, 'None';
            my ($meet) = grep { my $c = $_; !grep { $_ ne $c && lattice_subtype( $c, $_ ) } @lb } @lb;
            my @common = grep { $in{$b}{$_} } sort keys $in{$a}->%*;
            my @lost = $meet eq 'None' ? @common : grep { !$in{$meet}{$_} } @common;
            ok !@lost, "$a ⊓ $b = $meet" . ( @lost ? " loses: @lost" : '' );
        }
    }
};

# ---------------------------------------------------------------------------
# The paper's other inline measurements, repeated under this file's pragmas.
#
# Where the paper also states what perl produces with warnings NON-fatal (the
# u of (u, ⚠)), nonfatal() measures that: its closures are compiled where
# warnings are on but not fatal, and it returns the result and the warnings.
# ---------------------------------------------------------------------------
sub refused ($code) { !eval { $code->(); 1 } }
sub dies ($code) { eval { $code->(); 1 } ? q() : $@ }

sub nonfatal ($code) {
    my @w;
    local $SIG{__WARN__} = sub { push @w, $_[0] =~ s/ at .*\z//sr };
    my $r = $code->();
    return ( $r, \@w );
}

subtest 'Inline measurements: srand, the DualVar, Roman numerals, 0 + a ref [[srand-undef]] [[example-dualvar-copy]] [[example-dualvar-contracts]] [[roman-refused]] [[roman-numerals]] [[ref-numify-plain]]' => sub {
    # Arity: srand(undef) passes a value, srand() passes nothing.
    ok refused( sub { srand(undef) } ), 'srand(undef) is refused';
    ok !refused( sub { srand() } ),     'srand() is accepted';
    {
        use warnings NONFATAL => 'all';
        my ( $seed, $w ) = nonfatal( sub { srand(undef) } );
        is $seed, '18446744073709551615', 'non-fatal, srand(undef) seeds with 18446744073709551615';
        is_deeply $w, [ 'Use of uninitialized value in srand', 'Integer overflow in srand' ],
            'and warns uninitialized, then integer overflow';
    }

    # The DualVar keeps both legs through a copy, and passes Num's contracts.
    my $dv = Scalar::Util::dualvar( 42, 'hello' );
    my $copy = $dv;
    is_deeply [ 0 + $copy, "$copy" ], [ 42, 'hello' ], 'a copy of dualvar(42,"hello") is still 42 and "hello"';
    is_deeply [ ( $dv == $dv ? 1 : 0 ), $dv - $dv, $dv + 1, 1 + $dv ], [ 1, 0, 43, 43 ],
        '$dv == $dv, $dv - $dv is 0, $dv + 1 is 43 and commutes';

    # Roman numerals: refused under fatal warnings; the table's values are
    # the non-fatal u.
    for my $expr ( '"IV" == "V"', '"IV" == "IV"', '"IV" - "IV"', '"IV" + "V"' ) {
        ok refused( sub { eval "$expr; 1" or die $@ } ), "$expr is refused";
    }
    {
        use warnings NONFATAL => 'all';
        my %u = map { my $e = $_; $e => ( nonfatal( sub { eval $e } ) )[0] }
            '"IV" == "V"', '"IV" == "IV"', '"IV" - "IV"', '"IV" + "V"', '("IV"+"V") == ("V"+"IV")';
        is_deeply \%u, {
            '"IV" == "V"'              => 1,
            '"IV" == "IV"'             => 1,
            '"IV" - "IV"'              => 0,
            '"IV" + "V"'               => 0,
            '("IV"+"V") == ("V"+"IV")' => 1,
        }, 'non-fatal, the Roman numeral table holds as printed';
    }

    # 0 + a reference is a bare address, accepted, for arrays and hashes alike.
    for my $r ( [ 1, 2, 3 ], { a => 1 } ) {
        my $n;
        ok !refused( sub { $n = 0 + $r } ), '0 + ' . Scalar::Util::reftype($r) . ' ref is accepted';
        like $n, qr/\A[0-9]+\z/, 'and is a plain integer';
    }
};

# ---------------------------------------------------------------------------
# Appendix A's generated tables. Each script measures perl under the same
# pragmas as this file; its committed output must be what it prints now.
# ---------------------------------------------------------------------------
sub slurp_utf8 ($path) {
    open my $fh, '<:encoding(UTF-8)', $path or die "$path: $!";
    local $/;
    return scalar <$fh>;
}

subtest '[Coerce-Str]: s ⇓^Num is refused exactly when s does not look like a number [[looks-like-number]]' => sub {
    for my $s ( '42', ' 42 ', "42\n", '-3.5e2', '.5', 'Inf', '-inf', 'NaN', '0 but true', '0x10', '42abc',
        'abc', '', ' ', '1_000', '+1', '01' )
    {
        my $refused = refused( sub { 0 + $s } );
        is !!$refused, !Scalar::Util::looks_like_number($s), sprintf( '"%s" %s', $s =~ s/\n/\\n/r,
            $refused ? 'is refused' : 'is accepted' );
    }
};

subtest 'lattice-check.pl: the lattice laws hold [[lattice-laws]] [[lattice-meets]] [[boolean-int-join]]' => sub {
    my $out = qx{$^X "$FindBin::Bin/lattice-check.pl"};
    is $?, 0, 'lattice-check.pl exits cleanly';
    like $out, qr/^PASS: properties 1-5 hold over all 2116 pairs$/m, 'and passes on all 2116 pairs';
};

subtest 'Claims: what a dereference and a method call accept [[deref-wants]]' => sub {
    package Oracle::Has { sub new { return bless {}, shift } sub m { return 1 } }
    my %value = (
        Undef => undef, Str => 'zork', Class => 'Oracle::Has', Int => 5, Glob => *STDOUT, GlobRef => \*STDOUT,
        ScalarRef => \my $inner, ArrayRef => [], HashRef => {}, CodeRef => sub { 1 }, Regex => qr/a/,
        Object => Oracle::Has->new, IO => *STDOUT{IO},
    );
    my %fits = (
        '@$x'        => 'ArrayRef Glob',
        '$x->[0]'    => 'ArrayRef Glob Undef',
        'push @$x, 1' => 'ArrayRef Glob Undef',
        '%$x'        => 'Glob HashRef Object',
        '$x->{k}'    => 'Glob HashRef Object Undef',
        '$$x'        => 'Glob GlobRef Regex ScalarRef',
        '&$x'        => 'CodeRef',
        '$x->()'     => 'CodeRef',
        '*$x'        => 'Glob GlobRef IO',
        '$x->m'      => 'Class Object',
        '$x->can(1)' => 'Class Glob GlobRef IO Int Object Regex Str',
    );
    for my $op ( sort keys %fits ) {
        my @ok = grep { my $x = $value{$_}; no warnings; eval "my \@l = do { $op }; 1" } sort keys %value;
        is "@ok", $fits{$op}, "$op accepts $fits{$op}";
    }
};

subtest 'Appendix A tables are what their scripts measure now [[appendix-a-measured]]' => sub {
    for ( [ 'coercion-spec.pl', 'measured-table.txt' ], [ 'context-dispatch-check.pl', 'context-dispatch-table.txt' ],
        [ 'opsrules-check.pl', 'opsrules-table.txt' ], [ 'lvalue-check.pl', 'lvalue-table.txt' ],
        [ 'given-back-check.pl', 'given-back-table.txt' ],
        [ 'overload-return-check.pl', 'overload-return-table.txt' ],
        [ 'magic-taint-check.pl', 'magic-taint-table.txt', '-T' ] ) {
        my ( $script, $table, @flags ) = @$_;
        my $out = do {
            open my $p, '-|:encoding(UTF-8)', $^X, @flags, "$FindBin::Bin/$script" or die "$script: $!";
            local $/;
            scalar <$p>;
        };
        is $?, 0, "$script exits cleanly";
        is $out, slurp_utf8("$FindBin::Bin/$table"), "$table is $script\x27s output";
    }
};

# ---------------------------------------------------------------------------
# Inline claims, section by section, as the paper states them.
# ---------------------------------------------------------------------------
class Oracle::G { field $x = 1; }

subtest 'Claims: the coercion rules of §Coercion [[coerce-num-rules]] [[coerce-str-rules]] [[coerce-glob-rules]]' => sub {
    is_deeply [ to_num("42") ], [ 42, 0 ], '"42" ⇓^Num (42, ·)';
    is_deeply [ to_num("hello") ], [ undef, 1 ], '"hello" ⇓^Num is refused';
    { use warnings NONFATAL => 'all';
      my ( $u, $w ) = nonfatal( sub { 0 + "hello" } );
      is $u, 0, 'non-fatal, "hello" numifies to 0'; }
    my $r = [];
    like( ( to_num($r) )[0], qr/\A[0-9]+\z/, 'ref(v) ⇓^Num addr, accepted' );
    ok !refused( sub { 0 + \*STDOUT } ), '0 + \*STDOUT is accepted';
    is_deeply [ to_num(*STDOUT) ], [ undef, 1 ], '*name ⇓^Num is refused';
    { use warnings NONFATAL => 'all';
      my ( $u, $w ) = nonfatal( sub { 0 + *STDOUT } );
      is $u, 0, 'non-fatal, 0 + *STDOUT is 0';
      is_deeply $w, [ 'Argument "*main::STDOUT" isn\'t numeric in addition (+)' ],
          'warning as "hello" does, naming the glob'; }
    is_deeply [ to_str(42) ], [ '42', 0 ], '42 ⇓^Str "42"';
    like( ( to_str($r) )[0], qr/\AARRAY\(0x[0-9a-f]+\)\z/, 'ref(v) ⇓^Str "TYPE(addr)"' );
    is( ( to_glob(*STDOUT) )[0], '*main::STDOUT', '*name ⇓^Glob *name' );
    is( ( to_glob(\*STDOUT) )[0], '*main::STDOUT', '\*name ⇓^Glob *name' );
    ok( ( to_glob('STDOUT') )[1], 'a string ⇓^Glob is refused' );
    ok( ( to_glob($_) )[1], 'and so is ' . ( ref || 'undef' ) ) for undef, [], \\*STDOUT;
    my $io = *STDOUT{IO};
    my ( $g, $again ) = map { \*{$io} } 1, 2;
    is *{$g}{IO}, $io, 'an IO ⇓^Glob a glob that holds it';
    isnt $g, $again, 'a new one each time';
    is( ( to_glob( Oracle::GlobOver->new ) )[0], '*main::STDOUT', 'an object with *{} gives what the method returns' );
};

subtest 'Claims: bless and Object [[bless-table]] [[object-opaque]]' => sub {
    my $h = bless {}, 'Oracle::X';
    is reftype($h), 'HASH', 'bless {}, X is a blessed HASH';
    bless $h, 'Oracle::Y';
    is_deeply [ ref $h, reftype $h ], [ 'Oracle::Y', 'HASH' ], 'reblessed; still a HASH';
    my $q = bless qr/x/, 'Oracle::Bar';
    is reftype($q), 'REGEXP', 'bless qr/x/, Bar keeps reftype REGEXP';
    ok( ( 'x' =~ $q ), 'and still matches' );
    my $o = Oracle::G->new;
    is reftype($o), 'OBJECT', 'a class instance has reftype OBJECT';
    like dies( sub { bless $o, 'Oracle::Bar' } ), qr/\ACan't bless an object reference/,
        'bless $o dies: "Can\'t bless an object reference"';
    like dies( sub { bless {}, 'Oracle::G' } ), qr/\AAttempt to bless into a class/,
        'bless {}, G dies: "Attempt to bless into a class"';
    like dies( sub { my $x = ${$o} } ), qr/\ANot a SCALAR reference/,
        'dereferencing an Object dies: "Not a SCALAR reference"';
    is blessed($o), 'Oracle::G', 'blessed reports its class';
};

subtest 'Claims: IO handles [[io-blessed]] [[io-slot-blessed]] [[lexical-fh]] [[io-not-str]]' => sub {
    require IO::File;
    my $f = IO::File->new( $0, 'r' );
    is_deeply [ blessed($f), reftype($f) ], [ 'IO::File', 'GLOB' ], 'IO::File->new is a blessed GLOB';
    open my $fh, '<', $0 or die;
    is_deeply [ ref($fh), reftype($fh), defined blessed($fh) ? 1 : 0 ], [ 'GLOB', 'GLOB', 0 ],
        'open my $fh: ref GLOB, reftype GLOB, not blessed';
    my $io = *{$fh}{IO};
    is_deeply [ blessed($io), reftype($io) ], [ 'IO::File', 'IO' ], '*{$fh}{IO} is a blessed IO';
    ok defined( readline $io ), 'readline works through it';
    like "${\ *STDOUT{IO} }", qr/\AIO::File=IO\(0x[0-9a-f]+\)\z/, '*STDOUT{IO} stringifies IO::File=IO(0x...)';
    my $bare = qx{$^X -e 'print ref(*STDOUT{IO}), " ", exists \$INC{"IO/File.pm"} ? "loaded" : "not loaded"'};
    is $bare, 'IO::File not loaded', 'perl blesses IO references with IO::File not loaded';
    like "$fh", qr/\AGLOB\(0x[0-9a-f]+\)\z/, 'a lexical handle stringifies GLOB(0x...)';
    ok 0 + *STDOUT{IO} == refaddr( *STDOUT{IO} ), 'an IO numifies to its address';
    isnt "${\ *STDOUT{IO} }", "${\ *STDERR{IO} }", 'and its string differs from another IO only by that address';
};

subtest q(Claims: an arm nobody can type is not dropped from a join [[undetermined-arm]]) => sub {
    my $unseen = sub { [ 1, 2 ] };
    my $pick   = sub ($known) { $known ? 1 : $unseen->() };
    ok $MEMBER{Int}->( $pick->(true) ),       q(the known arm gives an Int);
    ok !$MEMBER{Int}->( $pick->(false) ),     q(the other gives a value outside Int, so Int alone is false of the merge);
    ok $MEMBER{Scalar}->( $pick->($_) ), q(Scalar holds what either arm gives) for true, false;
};

subtest 'What a float loses changes no type [[float-loss-is-no-type]] [[length-undef]]' => sub {
    my ($tenth, $fifth, $big) = (0.1, 0.2, 2);
    my $sum = $tenth + $fifth;
    ok $sum != 0.3, '0.1 + 0.2 is not the float 0.3';
    ok $MEMBER{Num}->($sum) && !$MEMBER{Int}->($sum) && !$MEMBER{DualVar}->($sum), 'and is a Num all the same';
    ok equiv( $sum, "$sum" ), 'equivalent to its string';
    for my $whole ( $sum * 10, 1.1 * 1.1 * 100, 19.99 * 100 ) {
        ok $whole != sprintf( '%.15g', $whole ), "$whole is not exact as a float";
        ok $MEMBER{Int}->($whole), 'and is an Int all the same';
    }
    is int( 19.99 * 100 ), 1998, 'int truncates the float';
    like "${\ ( $big**62 ) }", qr{e\+}, '2**62 prints with an exponent';
    ok $MEMBER{Int}->( $big**62 ), 'and is an Int';
    {
        use bigrat;
        ok 0.1 + 0.2 == 0.3, 'as ratios the sum is 0.3';
    }
    my ($len, $warned) = nonfatal( sub { my $u; length $u } );
    ok !defined $len && !@$warned, 'length of undef is undef and does not warn';
};

subtest 'Arithmetic gives what Inf and NaN are there for [[arithmetic-results]]' => sub {
    no warnings;
    srand 1;
    my @edge = ( 0, 1, -1, 2**53, 2**63, 2**64, 9223372036854775807, 1e308, -1e308 );
    my %operand = (
        Int => sub { rand() < .3 ? $edge[ rand @edge ] : int( ( rand() - .5 ) * 10**int rand 300 ) },
        Num => sub { rand() < .3 ? $edge[ rand @edge ] : ( rand() - .5 ) * 10**( int( rand 600 ) - 300 ) },
    );
    my %op = (
        '+' => sub { $_[0] + $_[1] }, '-' => sub { $_[0] - $_[1] }, '*' => sub { $_[0] * $_[1] },
        '/' => sub { $_[0] / $_[1] }, '**' => sub { $_[0]**$_[1] },
    );
    for ( [ '+', 'Int', 'Int' ], [ '-', 'Int', 'Int' ], [ '*', 'Int', 'Int' ], [ '+', 'Num', 'Num' ],
        [ '-', 'Num', 'Num' ], [ '*', 'Num', 'Num' ], [ '/', 'Num', 'Num' ], [ '**', 'Num', 'Num', 'NaN' ] ) {
        my ( $op, $in, @out ) = ( @$_, 'Inf' );
        my @bad;
        for ( 1 .. 500 ) {
            my ( $x, $y ) = ( $operand{$in}->(), $operand{$in}->() );
            next if $op eq '/' && !$y;
            my $v = $op{$op}->( $x, $y );
            push @bad, "$x $op $y = $v" unless grep { $MEMBER{$_}->($v) } @out;
        }
        is_deeply \@bad, [], "$in $op $in is " . join '|', @out;
    }
};

subtest 'Claims: Regex [[regex-observers]] [[regex-referent]] [[regex-wraps]] [[int-round-trip]] [[concat-new-str]]' => sub {
    my $qr = qr/x/;
    is_deeply [ ref $qr, blessed $qr, reftype $qr ], [ 'Regexp', 'Regexp', 'REGEXP' ],
        'qr//: ref Regexp, blessed Regexp, reftype REGEXP';
    ok $qr->can('can'), '$qr->can resolves via UNIVERSAL';
    my $f = bless qr/x/, 'Oracle::Foo';
    ok( reftype($f) eq 'REGEXP' && re::is_regexp($f) && 'x' =~ $f, 'reblessed into Foo: REGEXP, a pattern, matches' );
    my $fake = bless {}, 'Regexp';
    ok( ref($fake) eq 'Regexp' && !re::is_regexp($fake), 'bless {}, Regexp has ref Regexp and is not a pattern' );
    my $p = qr/a(b)c/i;
    my $s = "$p";
    is $s, '(?^ui:a(b)c)', '"$qr" is (?^ui:a(b)c)';
    my $back = qr/$s/;
    is "$back", '(?^u:(?^ui:a(b)c))', 'qr/$s/ wraps it, not restores it';
    is_deeply [ map { [ $_ =~ $p ] } qw(abc ABC xbx) ], [ map { [ $_ =~ $back ] } qw(abc ABC xbx) ],
        'the rebuilt pattern matches the same strings with the same captures';
    is_deeply [ to_str(1) ], [ '1', 0 ], '1 ⇓^Str "1"';
    is int("1"), 1, '"1" ⇓^Int 1';
    is 1 . 'hello', '1hello', '1 . "hello" is "1hello"';
};

subtest 'Claims: VString [[vstring-bytes]] [[vstring-not-num]] [[vstring-compare]] [[vstring-bytes-num]]' => sub {
    ok v1.2.3 eq "\x01\x02\x03", 'v1.2.3 eq "\x01\x02\x03"';
    require B;
    my ( $v, $p ) = ( v1.2.3, "\x01\x02\x03" );
    is_deeply [ B::class( B::svref_2object( \$v ) ), B::class( B::svref_2object( \$p ) ) ], [ 'PVMG', 'PV' ],
        'v1.2.3 is a PVMG, the plain string a PV';
    my $mg = B::svref_2object( \$v )->MAGIC;
    is $mg->TYPE, 'V', 'with V magic';
    is_deeply [ "${\ version->parse(v49.50) }", "${\ version->parse('12') }" ], [ 'v49.50', '12' ],
        'version->parse reads v49.50 and "12" differently';
    ok v49.50 eq '12', 'though v49.50 eq "12"';
    is_deeply [ to_num(v1.2.3) ], [ undef, 1 ], 'v1.2.3 ⇓^Num is refused';
    is_deeply [ to_num("1.2.3") ], [ undef, 1 ], '"1.2.3" ⇓^Num is refused';
    {
        use warnings NONFATAL => 'all';
        is_deeply [ map { ( nonfatal($_) )[0] } sub { v1.2.3 + 0 }, sub { "1.2.3" + 0 },
            sub { v1.2.3 <=> v1.2.4 } ], [ 0, 1.2, 0 ],
            'non-fatal: v1.2.3 + 0 is 0, "1.2.3" + 0 is 1.2, v1.2.3 <=> v1.2.4 is 0';
    }
    ok refused( sub { v1.2.3 <=> v1.2.4 } ), 'v1.2.3 <=> v1.2.4 is refused';
    is v1.2.3 cmp v1.2.4, -1, 'v1.2.3 cmp v1.2.4 is -1';
    is_deeply [ to_num(v49.50) ], [ 12, 0 ], 'a v-string whose characters are digits numifies: v49.50 ⇓^Num (12, ·)';
    is v49 <=> v50, -1, 'and <=> orders such v-strings: v49 <=> v50 is -1';
    {
        use warnings NONFATAL => 'all';
        is_deeply [ map { ( nonfatal($_) )[0] } sub { v47.9 <=> v1.2 }, sub { v49.1.2 + 0 } ], [ 0, 1 ],
            'non-fatal: v47.9 <=> v1.2 is 0; v49.1.2 numifies to 1, its leading digit';
    }
};

format ORACLE_FMT =
.

sub oracle_two_paths {
    if    (wantarray)         { return ( 'a', 'b', 'c' ) }
    elsif ( defined wantarray ) { return 'SCALAR-PATH' }
    else                      { return 'VOID-PATH' }
}
sub oracle_ret_void { return }
sub oracle_ret_42   { return 42 }
sub oracle_ret_list { return ( 1, 2, 3 ) }
sub oracle_one      { return 1 }

subtest 'Claims: Format, the glob slots, Void and context [[format-ref]] [[glob-slots]] [[two-paths]] [[context-coercion-table]] [[scalar-list-identity]] [[reverse-dispatch]]' => sub {
    require B;
    is ref( *ORACLE_FMT{FORMAT} ), 'FORMAT', 'ref(*NAME{FORMAT}) is FORMAT';
    is B::class( B::svref_2object( *ORACLE_FMT{FORMAT} ) ), 'FM', 'internally an FM';
    our ( $slots, @slots, %slots );
    sub slots { }
    my @have = grep { defined *slots{$_} } qw(SCALAR ARRAY HASH CODE GLOB);
    is_deeply \@have, [qw(SCALAR ARRAY HASH CODE GLOB)], 'a glob has SCALAR, ARRAY, HASH, CODE and GLOB slots';
    ok defined *STDOUT{IO} && defined *ORACLE_FMT{FORMAT}, 'and IO and FORMAT slots';

    my @l = qw(abc def);
    my @list   = reverse @l;
    my $scalar = reverse @l;
    is_deeply [ \@list, $scalar ], [ [qw(def abc)], 'fedcba' ], 'reverse: (def,abc) in list context, "fedcba" in scalar';
    my @tp = oracle_two_paths();
    my $tp = oracle_two_paths();
    is_deeply [ \@tp, $tp ], [ [qw(a b c)], 'SCALAR-PATH' ], 'two_paths: (a,b,c) in list context, SCALAR-PATH in scalar';

    my @v = oracle_ret_void(); my $v = oracle_ret_void();
    my @f = oracle_ret_42();   my $f = oracle_ret_42();
    my @t = oracle_ret_list(); my $t = oracle_ret_list();
    my @a = ( 10, 20, 30 );    my $n = @a;
    is_deeply [ \@v, $v, \@f, $f, \@t, $t, [@a], $n ],
        [ [], undef, [42], 42, [ 1, 2, 3 ], 3, [ 10, 20, 30 ], 3 ],
        'return, return 42, return (1,2,3), @a under ⇓^List and ⇓^Scalar';
    my @one = ( oracle_one() );
    is scalar(@one), 1, 'my @f = (one()) has 1 element';
};

subtest 'Claims: srand(@empty) [[srand-empty]]' => sub {
    my @empty;
    is srand(@empty), '0 but true', 'srand(@empty) seeds with 0, as "0 but true"';
    is srand(0), '0 but true', 'exactly as srand(0) does';
};

subtest 'Claims: LValueRef and REF [[lvalue-pvlv]] [[ref-depth]] [[ref-readonly]] [[substr-lvalue]]' => sub {
    require B;
    my $s  = 'hello';
    my $lv = \substr( $s, 0, 2 );
    is B::class( B::svref_2object($lv) ), 'PVLV', '\substr(...) is a PVLV';
    $$lv = 'XY';
    is $s, 'XYllo', '$$lv = "XY" replaces the slice';
    my @r = ( \1, \\1, \\\1 );
    is_deeply [ map { ref } @r ], [qw(SCALAR REF REF)], 'ref: SCALAR, REF, REF';
    ok !( grep { refused( sub { my $x = ${$_} } ) } @r ), '$$r works on all three';
    is_deeply [ map { refused( my $c = sub { ${$_} = 5 } ) ? 'dies' : 'assigns' } @r ],
        [ 'dies', 'assigns', 'assigns' ], 'assignment through \1 dies: the literal is read-only';
    like dies( sub { my $r = \1; $$r = 5 } ), qr/\AModification of a read-only value attempted/, 'with that message';
    my $t = 'hello';
    substr( $t, 0, 2 ) = 'XY';
    is $t, 'XYllo', 'substr($s,0,2) = "XY" mutates $s to "XYllo"';
    my $x = 1;
    my @w = ( \$x, \\$x, \\\$x );
    is_deeply [ map { refused( sub { ${$_} = 5 } ) ? 'dies' : 'assigns' } @w ], [ ('assigns') x 3 ],
        'with a variable referent, assignment through all three works';
};

package Oracle::Money {
    use overload '""' => sub { sprintf '$%.2f', $_[0]{v} }, '0+' => sub { $_[0]{v} }, fallback => 1;
    sub new ( $class, $v ) { bless { v => $v }, $class }
}
package Oracle::NumOnlyFb1   { use overload '0+' => sub { 5 }, fallback => 1;     sub new { bless {}, shift } }
package Oracle::NumOnlyDflt  { use overload '0+' => sub { 5 };                    sub new { bless {}, shift } }
package Oracle::NumOnlyFb0   { use overload '0+' => sub { 5 }, fallback => 0;     sub new { bless {}, shift } }
package Oracle::StrOnly   { use overload '""' => sub { '7' };                    sub new { bless {}, shift } }
package Oracle::BoolOnly  { use overload 'bool' => sub { 1 };                    sub new { bless {}, shift } }
package Oracle::PlusOnly  { use overload '+' => sub { 7 };                       sub new { bless {}, shift } }
package Oracle::EqOnly    { use overload '==' => sub { 1 };                      sub new { bless {}, shift } }
package Oracle::DerefOnly { use overload '@{}' => sub { [1] };                   sub new { bless {}, shift } }
package Oracle::PlusFb1   { use overload '+' => sub { 7 }, fallback => 1;        sub new { bless {}, shift } }
package Oracle::QrOnly    { use overload 'qr' => sub { qr/b/ };                  sub new { bless {}, shift } }
package Oracle::QrAndStr  { use overload 'qr' => sub { qr/b/ }, '""' => sub { 'z' }; sub new { bless {}, shift } }
package Oracle::GlobOver  { use overload '*{}' => sub { \*STDOUT };              sub new { bless {}, shift } }
package Oracle::OnlyOp {
    use overload '+' => sub { Oracle::OnlyOp->new( $_[0]{v} + $_[1] ) },
                 '""' => sub { "OnlyOp($_[0]{v})" }, fallback => 1;
    sub new ( $class, $v ) { bless { v => $v }, $class }
}
package Oracle::Chaos {
    use overload '+' => sub { {} }, '-' => sub { 'not a number at all' }, '*' => sub { undef },
                 '<=>' => sub { 42 }, '==' => sub { 'yes' };
    sub new { bless {}, shift }
}
package Oracle::TH {
    sub TIEHANDLE ($class) { bless { reads => 0 }, $class }
    sub READLINE ($self) { $self->{reads}++; "from READLINE\n" }
}
package Oracle::TieH   { sub TIEHASH ($class) { bless {}, $class } sub FETCH { 'F' } sub STORE { } }
package Oracle::RetHash { sub TIEHASH { {} } }
package Oracle::RetStr  { sub TIEHASH { 'a string' } }
package Oracle::NoFetch { sub TIEHASH ($class) { bless {}, $class } }
class Oracle::MetaC {
    method TIEHASH { $self }
    method FETCH ($k) { 'F' }
}
class Oracle::Plain { }
package Oracle::RetObj { sub TIEHASH { Oracle::Plain->new } }

package main;

subtest 'Claims: overloading [[money-contracts]] [[money-not-num]] [[fallback-one-way]] [[onlyop-stringifies]] [[chaos-accepted]] [[fallback-zero]]' => sub {
    my $m = Oracle::Money->new(5);
    is_deeply [ $m + 1, $m <=> 3, 0 + $m ], [ 6, 1, 5 ], 'Money: $m + 1, $m <=> 3 and 0 + $m behave as numbers';
    ok !defined blessed( 0 + $m ), '0 + $m is a plain number: the object is gone';

    is Oracle::NumOnlyFb1->new() + 1, 6, '0+ only, fallback 1: $a + 1 is 6, synthesized';
    like dies( sub { Oracle::NumOnlyDflt->new() + 1 } ), qr/no method found/, '0+ only, fallback default: $c + 1 dies, "no method found"';
    like dies( sub { Oracle::NumOnlyFb0->new() + 1 } ), qr/no method found/, '0+ only, fallback 0: $c + 1 dies, "no method found"';
    like dies( sub { 0 + Oracle::NumOnlyFb0->new() } ), qr/no method found/, 'and so does 0 + $m';

    my $ob = Oracle::OnlyOp->new(5);
    my $sum = 0 + $ob;
    is_deeply [ blessed($sum), "$sum" ], [ 'Oracle::OnlyOp', 'OnlyOp(5)' ], '+ and "" only: 0 + $b is OnlyOp(5), still blessed';
    ok refused( sub { $ob < 10 } ), '$b < 10 is refused';
    {
        use warnings NONFATAL => 'all';
        my ( $lt, $w ) = nonfatal( sub { $ob < 10 } );
        ok $lt, 'non-fatal, $b < 10 is true';
        is_deeply $w, [ 'Argument "OnlyOp(5)" isn\'t numeric in numeric lt (<)' ], 'reached by stringifying';
    }

    my $c = Oracle::Chaos->new;
    is ref( $c + 1 ), 'HASH', 'Chaos: $c + 1 is accepted, a HASH reference';
    is $c - 1, 'not a number at all', '$c - 1 is accepted';
    ok !defined( $c * 1 ), '$c * 1 is accepted, undef';
    is $c <=> 1, 42, '$c <=> 1 is accepted, 42';
    is $c == 1, 'yes', '$c == 1 is accepted, "yes"';
    my @s = sort { $a <=> $b } map { Oracle::Chaos->new } 1 .. 3;
    is scalar(@s), 3, 'sort with that <=> completes';
};

subtest 'Claims: tie [[tie-constructors]] [[tie-handle]] [[tie-prototype]] [[tie-meta-object]] [[tied-not-blessed]]' => sub {
    require B;
    tie my @t, 'Oracle::LyingArray';
    is_deeply [ B::class( B::svref_2object( \@t ) ), reftype( \@t ) ], [ 'AV', 'ARRAY' ],
        'a tied array is an AV with reftype ARRAY';
    is prototype('CORE::tie'), '\[$@%*]$@', 'tie\'s prototype is \[$@%*]$@';
    like( ( eval 'sub oracle_f {} tie &oracle_f, "Oracle::TieH"; 1' ? '' : $@ ),
        qr/\ACan't modify non-lvalue subroutine call of &main::oracle_f in tie/, 'tie &f is a compile error' );

    no strict 'refs';
    our ( $ORACLE_TFH, @ORACLE_TFH );
    tie *ORACLE_TFH, 'Oracle::TH';
    my @io_magic = map { $_->TYPE } B::svref_2object( *ORACLE_TFH{IO} )->MAGIC;
    is_deeply \@io_magic, ['q'], 'B::MAGIC on *FH{IO} is q';
    my $gv = B::svref_2object( \*ORACLE_TFH );
    ok !( $gv->can('MAGIC') && grep { $_->TYPE eq 'q' } $gv->MAGIC ), 'the glob carries no tie magic';
    is blessed( tied *ORACLE_TFH ), 'Oracle::TH', 'tied(*FH) is the TH object';
    ok !defined( tied $ORACLE_TFH ) && !defined( tied @ORACLE_TFH ), 'tied($FH) and tied(@FH) are undef';
    is scalar( readline *ORACLE_TFH ), "from READLINE\n", 'readline *FH runs READLINE';
    ok !eval 'my $l = <ORACLE_TFH>; 1', '<FH>, a bareword handle, does not compile under use v5.44';
    open my $fh, '<', $0 or die;
    tie *$fh, 'Oracle::TH';
    is_deeply [ map { $_->TYPE } B::svref_2object( *{$fh}{IO} )->MAGIC ], ['q'], 'tie *$fh ties its IO the same way';

    tie my %h1, 'Oracle::TieH';
    tie my %h2, 'Oracle::TieH';
    isnt refaddr( tied %h1 ), refaddr( tied %h2 ), 'two hashes tied to one class: two meta-objects';
    my $meta = Oracle::MetaC->new;
    my %h3;
    tie %h3, $meta;
    is refaddr( tied %h3 ), refaddr($meta), 'tie %h, $obj with a method TIEHASH returning $self ties to $obj';
    like dies( sub { tie my %h4, 'Oracle::MetaC' } ), qr/\ACannot invoke method "TIEHASH" on a non-instance/,
        'tie %h, C with C a class dies: "Cannot invoke method "TIEHASH" on a non-instance"';
    tie my %h5, 'Oracle::RetObj';
    is reftype( tied %h5 ), 'OBJECT', 'a TIEHASH returning a class instance ties; tied %h is an Object';
    for my $cls (qw(Oracle::RetHash Oracle::RetStr)) {
        my %h;
        ok !refused( sub { tie %h, $cls } ), "$cls: tie succeeds";
        $h{k} = 'v';
        ok !defined( tied %h ) && $h{k} eq 'v', "$cls: but does not tie; stores go to the hash";
    }
    tie my %h6, 'Oracle::NoFetch';
    like dies( sub { my $x = $h6{k} } ), qr/\ACan't locate object method "FETCH"/, 'without FETCH, tie succeeds and the first read dies';
    ok !defined blessed( \%h1 ), 'blessed \%h is undef for a tied hash';
};

subtest 'Claims: truthiness and the class named "0" [[blessed-zero]] [[defined-predicate]] [[package-zero]]' => sub {
    no strict 'refs';
    my $plain = bless {}, '0';
    ok !!$plain, 'before any overload, a reference blessed into "0" is true';
    is blessed($plain), '0', 'while blessed returns the string "0", which is false';
    ok $MEMBER{ArrayRef}->( bless [], '0' ), 'and a reference blessed into "0" is still an ArrayRef';
    *{'0::TIEHASH'} = sub ($class) { bless {}, $class };
    *{'0::FETCH'}   = sub { 'F' };
    overload::OVERLOAD( '0', bool => sub { 0 }, fallback => 1 );
    tie my %h, '0';
    my $o = tied %h;
    is_deeply [ map { $_ ? 1 : 0 } $o, blessed($o), ref($o) ], [ 0, 0, 0 ], 'if ($o), if (blessed $o), if (ref $o): false';
    ok !( tied %h ), 'if (tied %h): false';
    is $h{k}, 'F', 'though %h is tied and FETCH runs';
    ok( ( defined $o && defined blessed($o) && ref($o) ne '' && defined tied %h ), 'the defined forms are all true' );
    ok !eval 'package 0; 1', 'package 0; is a syntax error';
};

subtest 'Claims: taint without -T, "0 but true", refaddr [[zero-but-true]] [[taint-flag]] [[taint-open-flag]] [[refaddr-two-ones]]' => sub {
    ok !${^TAINT}, 'this file runs without -T';
    ok !Scalar::Util::tainted( $ENV{PATH} ), 'tainted($ENV{PATH}) is false outside taint mode';
    require File::Temp;
    my $dir = File::Temp::tempdir( CLEANUP => 1 );
    my $f   = "$dir/g" . substr( $ENV{HOME} // $0, 0, 0 );
    ok !refused( sub { open my $fh, '>', $f or die $!; close $fh } ), 'and open \'>\' on the same file name is permitted';
    ok Scalar::Util::isvstring(v1.2.3) && blessed( bless {}, 'K' ) eq 'K', 'isvstring and blessed answer as under -T';

    ok !refused( sub { 0 == '0 but true' } ), '"0 but true" numifies without a refusal';
    ok 0 == '0 but true', '0 == "0 but true": equal';
    ok 0 ne '0 but true', 'eq: they differ';
    ok !0 && !!'0 but true', 'boolean: 0 is false, "0 but true" is TRUE';

    my ( $x, $y ) = ( 1, 1 );
    isnt refaddr( \$x ), refaddr( \$y ), 'two scalars both holding 1 have different refaddrs';
};

# Returns its arguments as a LIST (a slice), not as an array: in scalar
# context a slice yields its last element, an array its count.
sub oracle_list_of (@v) { return @v[ 0 .. $#v ] }

subtest 'Claims: Scalar <: List, and ArrayRef\'s degenerate tests [[scalar-list-round-trip]] [[list-ops-on-42]] [[list-not-scalar]] [[deref-reads-heap]] [[ref-string-round-trip]]' => sub {
    my %w = ( Int => 42, Str => 'hello', Num => 3.5, Undef => undef,
        ScalarRef => \1, ArrayRef => [1], HashRef => {}, CodeRef => sub { }, GlobRef => \*STDOUT );
    for my $k ( sort keys %w ) {
        my $v = $w{$k};
        my @l = ($v);
        my $back = oracle_list_of(@l);
        my $same = ref $v ? refaddr($back) == refaddr($v) : equiv( $back, $v );
        ok $same && @l == 1, "$k: v ⇓^List (v) ⇓^Scalar v";
    }
    my ($x) = (42);
    my $count = () = (42);
    my $iter = 0;
    $iter++ for (42);
    is_deeply [ $x, $count, $iter, (42)[0] ], [ 42, 1, 1, 42 ],
        'on 42: list assignment 42, count 1, one iteration, slice 42';
    my $s = oracle_list_of( 7, 8, 9 );
    my @back = ($s);
    is_deeply [ $s, \@back ], [ 9, [9] ], '(7,8,9) ⇓^Scalar 9 ⇓^List (9): the last element, not the list';

    my $ref = [ 1, 2, 3 ];
    my $addr = 0 + $ref;
    push @$ref, 4;
    is_deeply [ 0 + $ref == $addr ? 1 : 0, [@$ref] ], [ 1, [ 1, 2, 3, 4 ] ],
        'push @$ref, 4: same address, and the deref result changes';
    my $str = "$ref";
    like $str, qr/\AARRAY\(0x[0-9a-f]+\)\z/, '"$ref" is ARRAY(0x...)';
    like dies( sub { my @b = @{$str} } ), qr/\ACan't use string \("ARRAY\(0x[0-9a-f]+\)"\) as an ARRAY ref while "strict refs" in use/,
        'under strict refs, dereferencing that string is refused';
    my @b = do { no strict 'refs'; @{$str} };
    is scalar(@b), 0, 'without strict refs, it yields zero elements';
};

sub oracle_num_of_arg { 0 + $_[0] }
sub oracle_num_of_arg_nf { use warnings NONFATAL => 'all'; 0 + $_[0] }

subtest 'Claims: Appendix A inline rules [[falsity-string]] [[ref-family]] [[blessed-regex-str]] [[regex-nests]] [[glob-numifies-zero]]' => sub {
    my %falsity = ( '0' => 0, '0.0' => 1, '00' => 1, '' => 0, ' ' => 1 );
    for my $s ( sort keys %falsity ) {
        is( ( to_bool($s) )[0] ? 1 : 0, $falsity{$s}, "\"$s\" ⇓^Boolean " . ( $falsity{$s} ? 'true' : 'false' ) );
    }
    is_deeply [ map { [ to_num($_) ] } '0', '0.0', '00' ], [ [ 0, 0 ], [ 0, 0 ], [ 0, 0 ] ], '"0", "0.0", "00" ⇓^Num (0, ·)';
    is_deeply [ map { ( to_num($_) )[1] } '', ' ' ], [ 1, 1 ], '"" and " " ⇓^Num are refused';
    {
        use warnings NONFATAL => 'all';
        is_deeply [ map { my $s = $_; ( nonfatal( sub { 0 + $s } ) )[0] } '', ' ' ], [ 0, 0 ], 'non-fatal, both are 0';
    }

    my $x = 1;
    my $str = 'abc';
    my %fam = (
        SCALAR => \$x, LVALUE => \substr( $str, 0, 1 ), ARRAY => [], HASH => {}, CODE => sub { }, GLOB => \*STDOUT,
    );
    for my $tag ( sort keys %fam ) {
        my $r = $fam{$tag};
        my ( $s, $n, $i, $b ) = ( ( to_str($r) )[0], ( to_num($r) )[0], int( 0 + $r ), ( to_bool($r) )[0] );
        ok $s =~ /\A\Q$tag\E\(0x([0-9a-f]+)\)\z/ && $1 eq sprintf( q(%x), $n ) && $i == $n && $b,
            "[Coerce-Ref] for $tag: \"$tag(0xa)\", a, a, true";
    }
    my $o = bless {}, 'Some::Class';
    ok "$o" =~ /\ASome::Class=HASH\(0x([0-9a-f]+)\)\z/ && $1 eq sprintf( q(%x), 0 + $o ) && !!$o,
        'bless({},Some::Class) ⇓^Str "Some::Class=HASH(0x…)", ⇓^Num its address, ⇓^Boolean true';
    my $q = qr/a(b)c/;
    is "$q", '(?^u:a(b)c)', 'qr/a(b)c/ ⇓^Str "(?^u:a(b)c)"';
    ok 0 + $q == refaddr($q) && !!$q, 'and ⇓^Num its address, ⇓^Boolean true';
    my $s = "$q";
    my $re = qr/$s/;
    is "$re", '(?^u:(?^u:a(b)c))', 'recompiling "$q" nests it: (?^u:(?^u:a(b)c))';
    is_deeply [ map { [ $_ =~ $re ] } qw(abc xabcx ac) ], [ map { [ $_ =~ $q ] } qw(abc xabcx ac) ], 'and matches identically';

    my $copy = *STDOUT;
    my @paths = (
        [ '0 + *STDOUT',          sub { 0 + *STDOUT } ],
        [ 'int(*STDOUT)',         sub { int(*STDOUT) } ],
        [ 'a copy in a lexical',  sub { 0 + $copy } ],
        [ 'an alias through @_',  sub { oracle_num_of_arg(*STDOUT) } ],
    );
    ok refused( $_->[1] ), "$_->[0] is refused" for @paths;
    {
        use warnings NONFATAL => 'all';
        my @nf = ( sub { 0 + *STDOUT }, sub { int(*STDOUT) }, sub { 0 + $copy }, sub { oracle_num_of_arg_nf(*STDOUT) } );
        is_deeply [ map { ( nonfatal($_) )[0] } @nf ], [ 0, 0, 0, 0 ], 'non-fatal, all four give 0';
    }
};

subtest 'Claims: Implementation Notes coercion rules [[true-coerces]] [[impl-boolean]] [[impl-str]] [[impl-num]] [[impl-int]]' => sub {
    is_deeply [ map { $_ ? 1 : 0 } Scalar::Util::dualvar( 5, '' ), Scalar::Util::dualvar( 0, 'x' ) ], [ 0, 1 ], 'a DualVar ⇓^Boolean by its string';
    ok refused( sub { 'hello' == 'goodbye' } ), '"hello" == "goodbye" is refused';
    is_deeply [ map { ( to_str($_) )[0] } true, false ], [ '1', '' ], 'Booleans ⇓^Str "1" or ""';
    is_deeply [ map { ( to_num($_) )[0] } true, false ], [ 1, 0 ], 'Booleans ⇓^Num 1 or 0';
    is_deeply [ to_num('3.14') ], [ 3.14, 0 ], '"3.14" ⇓^Num 3.14';
    is_deeply [ ( to_str(undef) )[1], ( to_num(undef) )[1] ], [ 1, 1 ], 'undef ⇓^Str and ⇓^Num are refused';
    is_deeply [ int(3.14), int(-2.7) ], [ 3, -2 ], 'Int truncates toward zero: 3.14 → 3, -2.7 → -2';
    is_deeply [ map { ( to_bool($_) )[0] ? 1 : 0 } 0, '0', '', undef ], [ 0, 0, 0, 0 ], '0, "0", "", undef ⇓^Boolean false';
    ok equiv( !!'1', true ) && equiv( !!Scalar::Util::dualvar( 0, '' ), false ),
        'members of Boolean ⇓^Boolean the canonical member of their class';
    ok !!'hello' && !![] && !!2, 'all other values ⇓^Boolean true';
    is_deeply [ map { ( to_str($_) )[0] } 42, 3.14 ], [ '42', '3.14' ], 'numbers ⇓^Str their decimal representation';
    my $m = Oracle::Money->new(5);
    is_deeply [ "$m", 0 + $m ], [ '$5.00', 5 ], 'an object with overloads ⇓^Str and ⇓^Num through them';
    like( ( to_str( {} ) )[0], qr/\AHASH\(0x[0-9a-f]+\)\z/, 'without one, the reference format' );
    ok( ( to_num( [] ) )[0] > 0, 'and ⇓^Num the address' );
    is_deeply [ to_str(qr/a.b/) ], [ '(?^u:a.b)', 0 ], 'a Regex ⇓^Str its pattern text';
    ok 'axb' =~ "${\ qr/a.b/ }", 'which recompiles to a pattern matching the same strings';
    is_deeply [ to_str(*STDOUT) ], [ '*main::STDOUT', 0 ], 'a Glob ⇓^Str its name';
    ok( ( to_num($_) )[1], "$_ ⇓^Num is refused" ) for '3abc', *STDOUT;
    { use warnings NONFATAL => 'all';
      is_deeply [ map { my $v = $_; ( nonfatal( sub { 0 + $v } ) )[0] } '3abc', *STDOUT ], [ 3, 0 ], 'non-fatal, 3 and 0'; }
    is_deeply [ map { to_num($_) } ' 12 ', '1e1000' ], [ 12, 0, 'Inf', 0 ], '" 12 " ⇓^Num 12 and "1e1000" ⇓^Num Inf';
    my $inf = 9**9**9;
    is int($inf), 'Inf', 'int returns Inf';
    ok refused( sub { chr $inf } ) && refused( sub { my @x = 1 .. $inf } ), 'chr and .. refuse it';
    ok refused( sub { chr( $inf - $inf ) } ), 'chr refuses NaN';
    is -1 | 0, 18446744073709551615, '-1 | 0 reads the bits as unsigned';
    { use integer; is 18446744073709551615 | 0, -1, 'and as signed under use integer'; }
};

subtest 'Claims: Implementation Notes, coercion to Regex [[impl-regex]]' => sub {
    my $empty = '';
    ok 'xyz' =~ $empty, 'with no successful match before it, "" matches anything';
    my $matches = sub ( $s, $p ) { $s =~ $p ? 1 : 0 };
    my $q = qr/a.b/;
    is qr/$q/ . q(), "$q", 'a Regex ⇓^Regex itself';
    is $matches->( 'axb', 'a.b' ), 1, 'a string on the right of =~ is a pattern';
    is_deeply [ split $_, 'a,b' ], [ 'a', 'b' ], 'and in the first argument of split' for my $comma = ',';
    is $matches->( 'xaxbx', 'xa.bx' ), 1, 'and inside a pattern';
    like dies( sub { $matches->( 'a', 'a(' ) } ), qr/\AUnmatched \( in regex/, '"a(" is refused';
    is_deeply [ map { $matches->( $_, 1.5 ) } '1.5', '1x5', '15' ], [ 1, 1, 0 ], 'the dot in 1.5 matches any character';
    is $matches->( '1', true ), 1, 'true ⇓^Regex through "1"';
    like dies( sub { $matches->( 'a', undef ) } ), qr/\AUse of uninitialized value/, 'undef is refused';
    {
        use warnings NONFATAL => 'all';
        my ( $u, $w ) = nonfatal( sub { my $p; 'abc' =~ $p ? 1 : 0 } );
        is $u, 1, 'non-fatal, undef is the empty pattern';
        is scalar(@$w), 1, 'with a warning';
    }
    my $r = [];
    my $inside = "$r" =~ s/[()]//gr;
    is_deeply [ map { $matches->( $_, $r ) } "$r", $inside ], [ 0, 1 ], 'a reference: the parentheses group';
    is_deeply [ map { $matches->( $_, Oracle::QrOnly->new ) } 'b', 'z' ],   [ 1, 0 ], 'an object with qr';
    is_deeply [ map { $matches->( $_, Oracle::QrAndStr->new ) } 'b', 'z' ], [ 1, 0 ], 'qr is asked for before ""';
    is_deeply [ map { $matches->( $_, Oracle::StrOnly->new ) } '7', 'z' ],  [ 1, 0 ], 'without qr, through Str';
    ok 'abc' =~ /b/ && 'xyz' !~ $empty, 'after a successful match, "" is that pattern again';
};

subtest 'Claims: Appendix A, the rules beyond the table [[coerce-beyond-table]]' => sub {
    my $q = qr/a.b/;
    is ref( qr/$q/ ), 'Regexp', 'a Regex ⇓^Regex a Regex';
    is qr/${\ 'a.b' }/, $q, 'and a string the pattern it spells';
    is qr/${\ 42 }/, '(?^u:42)', 'a number goes through Str';
    my ( $u, $v );
    push @$_, 1 for $u, $v;
    my $made = "$u";
    push @$u, 2;
    is "$u", $made, '[Vivify] stores the reference: the next dereference finds it';
    isnt "$v", $made, 'and each undef gets a new one';
    my %h;
    my $read = $h{a}{b};
    is ref $h{a}, 'HASH', 'also in an element that held nothing';
    ok refused( sub { my $o = Oracle::DerefOnly->new; "$o" } ), 'a dereference stands in for no other conversion';
    ok refused( sub { my $o = Oracle::QrOnly->new; "$o" } ), 'and neither does qr';
    ok refused( sub { my $o = Oracle::StrOnly->new; my @x = @$o } ), 'nor "" for a dereference';
};

subtest 'Claims: Implementation Notes, autovivification [[impl-autoviv]]' => sub {
    my %viv = (
        'push @$u, 1'       => [ ARRAY  => sub { push $_[0]->@*, 1 } ],
        '$u->{a}{b}, read'  => [ HASH   => sub { my $x = $_[0]->{a}{b} } ],
        '$u->[0], read'     => [ ARRAY  => sub { my $x = $_[0]->[0] } ],
        '$$u = 1'           => [ SCALAR => sub { $_[0]->$* = 1 } ],
        'open $u'           => [ GLOB   => sub { open $_[0], '<', $0 or die $! } ],
    );
    for my $e ( sort keys %viv ) {
        my $u;
        $viv{$e}[1]->($u);
        is ref $u, $viv{$e}[0], "$e: $viv{$e}[0]";
    }
    my $u;
    like dies( sub { my @x = @$u } ), qr/\ACan't use an undefined value as an ARRAY reference/, 'my @x = @$u is refused';
    ok !defined $u, 'and leaves $u undef';
    like dies( sub { my @x = @{ +{} } } ), qr/\ANot an ARRAY reference/, '@{+{}} is refused';
    my $name = 'x';
    like dies( sub { my @x = @$name } ), qr/\ACan't use string \("x"\) as an ARRAY ref/, 'a string is refused under strict refs';
};

subtest 'Claims: Implementation Notes, coercion to a file handle [[impl-handle]]' => sub {
    my $print = sub ($h) { print {$h} '' };
    for ( [ '*STDOUT', *STDOUT ], [ '\*STDOUT', \*STDOUT ], [ '*STDOUT{IO}', *STDOUT{IO} ], [ 'an object with *{}', Oracle::GlobOver->new ] ) {
        my ( $n, $h ) = @$_;
        is_deeply [ fileno($h), $print->($h) ], [ 1, 1 ], "$n reaches the IO";
    }
    open my $obj, '<', $0 or die $!;
    bless $obj, 'Oracle::Handle';
    ok defined fileno($obj) && defined( my $line = <$obj> ), 'an object without *{} is the reference it is';
    my $name = 'STDOUT';
    is_deeply [ fileno($name), binmode($name) ? 1 : 0 ], [ 1, 1 ], 'fileno and binmode take a name, under strict refs';
    { use feature 'bareword_filehandles'; no warnings 'once'; open ORACLE_NAMED, '<', $0 or die $!; }
    my $named = 'ORACLE_NAMED';
    ok defined( my $first = <$named> ), 'and so does <$name>';
    like dies( sub { $print->($name) } ), qr/\ACan't use string \("STDOUT"\) as a symbol ref/, 'print {$name} is refused';
    ok refused( sub { fileno( $_->[1] ) } ) && refused( sub { $print->( $_->[1] ) } ), "$_->[0] is refused"
        for [ undef => undef ], [ '[]' => [] ], [ '{}' => {} ];
};

subtest 'Claims: Implementation Notes, objects with overloads [[impl-overload]]' => sub {
    my %get = ( Str => sub ($o) { lc $o }, Num => sub ($o) { ord chr $o }, Boolean => sub ($o) { $o ? 1 : 0 } );
    my $all = sub ($o) { [ map { my $c = $get{$_}; my $u = eval { $c->($o) }; $u // 'refused' } qw(Str Num Boolean) ] };
    is_deeply $all->( Oracle::StrOnly->new ),    [ 7, 7, 1 ], 'only "" serves all three';
    is_deeply $all->( Oracle::NumOnlyDflt->new ), [ 5, 5, 1 ], 'only 0+ serves all three';
    is_deeply $all->( Oracle::BoolOnly->new ),   [ 1, 1, 1 ], 'only bool serves all three';
    is_deeply $all->( Oracle::NumOnlyFb0->new ), [ 'refused', 5, 'refused' ], 'fallback => 0: only the one declared';
    is_deeply $all->( $_->new ), [ ('refused') x 3 ], "$_: no conversion, all refused"
        for qw(Oracle::PlusOnly Oracle::EqOnly Oracle::DerefOnly);
    for my $o ( Oracle::PlusFb1->new, bless {}, 'Oracle::Bare' ) {
        my $a = refaddr $o;
        is_deeply $all->($o), [ lc overload::StrVal($o), $a, 1 ], ref($o) . ': as the reference it is';
    }
    my $s = Oracle::StrOnly->new;
    like dies( $_->[1] ), qr/\AOperation "\Q$_->[0]\E": no method found/, "$_->[0] is refused on an object with only \"\""
        for [ '+' => sub { $s + 1 } ], [ eq => sub { $s eq '7' } ], [ sqrt => sub { sqrt $s } ];
    is_deeply [ $s . 'z', $s x 2, int $s ], [ '7z', '77', 7 ], '., x and int use the conversion';
    is Oracle::NumOnlyFb1->new + 1, 6, 'with fallback => 1, + does too';
};

subtest 'Claims: Implementation Notes, operators that look at the value [[impl-value-dispatch]]' => sub {
    is_deeply [ map { -$_ } 'foo', '_a', '-foo', '+foo', '10', '-10' ], [ '-foo', '-_a', '+foo', '-foo', -10, 10 ], 'unary -';
    is_deeply [ map { -$_ } '+1.0', '-1.0' ], [ '-1.0', 1 ], 'a leading + makes it a Str even in a number';
    ok refused( sub { my $x = '3abc'; -$x } ), 'and otherwise Num: "3abc" is refused';
    my $inc = sub ($x) { $x++; $x };
    is_deeply [ map { $inc->($_) } 'az', 'Zz9', 'zz', '9', '' ], [ 'ba', 'AAa0', 'aaa', 10, 1 ], '++';
    ok refused( sub { $inc->('a-b') } ), 'and otherwise Num: "a-b" is refused';
    my $range = sub ( $x, $y ) { join ' ', $x .. $y };
    is $range->( 'aa', 'ad' ), 'aa ab ac ad', '"aa".."ad" counts strings';
    is $range->( '01', '03' ), '01 02 03', 'and so does "01".."03"';
    is $range->( '2', 'x' ), '2 3 4 5 6 7 8 9', 'and "2".."x"';
    is $range->( '1.5', '3' ), '1 2 3', '"1.5".."3" counts Ints';
    is $range->( '0', '-1' ), '', 'and so does "0" alone';
    is $range->( '08', 10 ), '8 9 10', 'and so does "08"..10';
    ok refused( sub { $range->( 'a', 3 ) } ), '"a"..3 asks for an Int, and is refused';
    my ( $x, $y ) = ( '12', '3' );
    is_deeply [ $x | $y, $x |. $y ], [ 15, '32' ], 'with bitwise, | asks for Int and |. for Str';
    {
        no feature 'bitwise';
        my ( $s, $t ) = ( '12', '3' );
        is_deeply [ $s | $t, $s | 3 ], [ '32', 15 ], 'without it, two strings are ored as strings';
        my $used = 0 + $s;
        is $s | $t, 15, 'unless one has been used as a number';
    }
};

# ---------------------------------------------------------------------------
# Claims in the motivation, the membership sections and the worked examples
# that no section above measured.
# ---------------------------------------------------------------------------
subtest 'Claims: motivation, the membership tests and the worked examples' => sub {
    use builtin qw(is_bool);
    no warnings 'experimental::builtin';

    ok "${\ (0 + '42') }" eq '42' && '42' + 1 == 43 && '42' == 42, '"42" ⇓^Num 42 ⇓^Str "42"; 42 + 1 is 43 [[motivation-42]]';
    ok refused( sub { 0 + 'hello' } ), '"hello" ⇓^Num is refused [[motivation-hello]] [[example-hello]]';
    {
        use warnings NONFATAL => 'all';
        my ( $n, $w ) = nonfatal( sub { 0 + 'hello' } );
        is "$n", '0', 'non-fatal, "hello" numifies to 0, which stringifies "0" [[motivation-hello]] [[example-hello]]';
        is_deeply $w, [ q(Argument "hello" isn't numeric in addition (+)) ], 'with a warning [[motivation-hello]]';
        my ( $eq, $w2 ) = nonfatal( sub { 'hello' == 'goodbye' } );
        ok $eq,
            'non-fatal, "hello" == "goodbye" is true [[motivation-hello-eq]] [[hello-goodbye-nonfatal]] [[hello-goodbye-violates]] [[enforcement-hello]]';
        is scalar(@$w2), 2, 'with a warning for each operand [[hello-goodbye-nonfatal]]';
    }
    ok refused( sub { 'hello' == 'goodbye' } ), 'under fatal warnings it is refused [[enforcement-hello]]';

    my $nan = 0 + 'NaN';
    ok "$nan" eq 'NaN' && is_str('NaN'), '"NaN" ⇓^Num NaN ⇓^Str "NaN": the round trip survives [[nan-round-trip]] [[example-nan]]';
    ok !( $nan == $nan ), 'NaN == NaN is false [[nan-round-trip]] [[example-nan]]';
    is "${\ ($nan - $nan) }", 'NaN', 'NaN - NaN is NaN, not 0 [[nan-round-trip]]';

    ok 42 == 42 && 42 != 43 && 42 + 1 == 43 && is_num('42'), '42 == 42, 42 != 43, 42 + 1 is 43, "42" ∈ Num [[example-42]]';

    ok num_contracts(42), '42 satisfies the three contracts [[contracts-table]]';
    ok !num_contracts('NaN') && !num_contracts('Inf'), 'NaN and Inf do not [[contracts-table]]';
    my $inf = 0 + 'Inf';
    ok $inf == $inf && $inf + 1 == 1 + $inf, 'Inf == Inf holds, and + commutes on it [[contracts-table]] [[inf-reflexive]]';
    is "${\ ($inf - $inf) }", 'NaN', 'Inf - Inf is NaN: only Contract_- fails [[contracts-table]] [[inf-reflexive]]';
    ok !( $nan == $nan ) && "${\ ($nan - $nan) }" eq 'NaN' && !( $nan + 1 == 1 + $nan ), 'NaN fails all three [[contracts-table]]';
    ok num_contracts( Scalar::Util::dualvar( 42, 'hello' ) ) && num_contracts('0 but true'),
        'dualvar(42,"hello") and "0 but true" pass all three [[contracts-table]]';

    {
        use warnings NONFATAL => 'all';
        my %warns = map { my ( $name, $code ) = @$_; $name => scalar( ( nonfatal($code) )[1]->@* ) }
            [ '0 + "hello"', sub { 0 + 'hello' } ], [ '0 + ""', sub { 0 + '' } ], [ '"" . undef', sub { '' . undef } ],
            [ '0 + false', sub { 0 + false } ], [ '0 + "42"', sub { 0 + '42' } ];
        is_deeply \%warns, { '0 + "hello"' => 1, '0 + ""' => 1, '"" . undef' => 1, '0 + false' => 0, '0 + "42"' => 0 },
            '0 + "hello", 0 + "" and "" . undef warn; 0 + false and 0 + "42" do not [[coercion-diagnostics]]';
    }

    my @bad = grep { my ($b) = to_bool( $_->[1] ); !is_boolean($b) || !equiv( ( to_bool($b) )[0], $b ) } @SCALARS, @BOOLEANS;
    is_deeply [ map { $_->[0] } @bad ], [], '!!v ∈ Boolean, and !!(!!v) ≡ !!v, on every witness [[double-bang]]';
    ok is_bool( !!1 ), 'is_bool observes the mark !! leaves [[double-bang]]';

    my $dv = Scalar::Util::dualvar( 42, 'hello' );
    is "${\ (0 + $dv) }", '42', 'the DualVar ⇓^Num 42, which ⇓^Str "42", not "hello" [[example-dualvar-num]]';
    ok refused( sub { 0 + "$dv" } ), 'its string "hello" ⇓^Num is refused [[example-dualvar-str]]';
    ok !is_num($dv) && !is_str($dv), 'so it is in neither Num nor Str [[example-dualvar-num]] [[example-dualvar-str]]';
};

# ---------------------------------------------------------------------------
# What each conversion leaves alone: the table at "Type Membership: Syntactic
# Component". A cell is 1 when the conversion gives the value back.
# ---------------------------------------------------------------------------
subtest 'Each conversion splits the values in two; the set it leaves alone is the type [[conversion-table]] [[conversions-idempotent]] [[lossless-not-by-boolean]] [[types-by-constructor]]' => sub {
    my %convert = (
        Str => \&to_str, Num => \&to_num, Boolean => \&to_bool,
        Int  => sub ($v) { my ( $n, $r ) = to_num($v); $r ? ( undef, 1 ) : ( int( 0 + sprintf '%.15g', $n ), 0 ) },
        Glob => sub ($v) { coerce( sub { my $g = *{$v}; $g } ) },
        ArrayRef => sub ($v) { coerce( sub { \@{$v} } ) },
        HashRef  => sub ($v) { coerce( sub { \%{$v} } ) },
    );
    my @to = qw(Str Num Int Boolean Glob ArrayRef HashRef);

    # u ≡ v, for either way perl writes the number u.
    my $left_alone = sub ( $t, $v ) {
        my ( $u, $refused ) = $convert{$t}->($v);
        return 0 if $refused;
        return ( grep { equiv( $_, $v ) } $u, $t =~ /\A(?:Num|Int)\z/ ? sprintf( '%.15g', $u ) : () ) ? 1 : 0;
    };

    my $dv = Scalar::Util::dualvar( 42, 'hello' );
    #                        Str Num Int Bool Glob Array Hash
    for (
        [ '"hello"', 'hello',  1, 0, 0, 0, 0, 0, 0 ],
        [ '3.14',    3.14,     1, 1, 0, 0, 0, 0, 0 ],
        [ '42',      42,       1, 1, 1, 0, 0, 0, 0 ],
        [ '1',       1,        1, 1, 1, 1, 0, 0, 0 ],
        [ 'false',   false,    0, 0, 0, 1, 0, 0, 0 ],
        [ '*STDOUT', *STDOUT,  0, 0, 0, 0, 1, 0, 0 ],
        [ '[]',      [],       0, 0, 0, 0, 0, 1, 0 ],
        [ '{}',      {},       0, 0, 0, 0, 0, 0, 1 ],
        [ '"NaN"',   'NaN',    1, 1, 1, 0, 0, 0, 0 ],
        [ 'undef',   undef,    0, 0, 0, 0, 0, 0, 0 ],
        [ 'dualvar', $dv,      0, 0, 0, 0, 0, 0, 0 ],
        )
    {
        my ( $name, $v, @want ) = @$_;
        is_deeply [ map { $left_alone->( $_, $v ) } @to ], \@want, "$name: left alone by the conversions the table says";
    }

    # The general rule gives the verdicts of the membership tests.
    my @all = ( @SCALARS, @BOOLEANS, map { [ $_, $_ ] } 1e15 / 7, 1e16 / 7, 2**53, 2**62, 2**64, ( 0.1 + 0.2 ) * 10, 9**9**9 );
    for (@all) {
        my ( $name, $v ) = @$_;
        is !!$left_alone->( 'Str', $v ), !!is_str($v), "$name: Str is what ⇓^Str leaves alone";
        is !!$left_alone->( 'Boolean', $v ), !!is_boolean($v), "$name: Boolean is what ⇓^Boolean leaves alone";
        is !!( $left_alone->( 'Num', $v ) && num_contracts($v) ), !!is_num($v), "$name: Num is what ⇓^Num leaves alone and its contracts keep";
        is !!( is_num($v) && $left_alone->( 'Int', $v ) ), !!is_int($v), "$name: Int is the Nums ⇓^Int leaves alone";
        for my $t (qw(Str Num Int Boolean)) {
            my ( $u, $refused ) = $convert{$t}->($v);
            ok $refused || $left_alone->( $t, $u ), "$name: ⇓^$t leaves alone what it makes";
        }
    }

    ok equiv( !!( 0 + $dv ), !!$dv ), 'dualvar(42,"hello") to Num and then Boolean agrees with straight to Boolean';
    ok !equiv( 0 + $dv, $dv ), 'but the conversion to Num does not give the DualVar back';

    # The functions that reach the types no conversion defines.
    my $errno = do { local $! = 2; my $e = $!; $e };
    my $s = 'hello';
    my %made = (
        Undef => [undef], DualVar => [ $dv, $errno ], True => [ !!1 ], False => [ !!0 ],
        Inf => [ 9**9**9 ], NaN => [ 9**9**9 - 9**9**9 ], VString => [v1.2.3],
        'Blessed[Ref]' => [ bless [], 'K' ], Regex => [qr/x/], LValueRef => [ \substr( $s, 0, 2 ) ],
    );
    for my $t ( sort keys %made ) {
        ok $MEMBER{$t}->($_), "$t has a function to it" for $made{$t}->@*;
    }
};

class Oracle::Account { field $balance = 5; method balance { $balance } }
class Oracle::Other   { method other { 1 } }

subtest 'A type exists when some operation works on it exclusively [[exclusive-operations]] [[class-protects]]' => sub {
    is 0 + '42', 42, '+ converts "42"';
    ok refused( sub { 0 + 'hello' } ), '+ refuses "hello"';
    is 42 . '', '42', '. converts 42';
    ok refused( sub { '' . undef } ), '. refuses undef';
    is_deeply [ (qw(a b c))[1.9], [ qw(a b c) ]->[1.9], 'ab' x 2.9 ], [ 'b', 'b', 'abab' ], 'an index and x convert to an Int';
    ok is_boolean( !$_ ), '! converts, and gives a Boolean' for 0, 'hello', undef, [];

    my %w = ( Scalar => 'hello', ScalarRef => \1, ArrayRef => [], HashRef => {}, CodeRef => sub { 1 },
        Glob => *STDOUT, Regex => qr/x/, Object => Oracle::Account->new );
    my %op = (
        '@{}' => [ sub ($v) { my @x = @{$v} }, qw(ArrayRef Glob) ],
        '%{}' => [ sub ($v) { my %x = %{$v} }, qw(Glob HashRef) ],
        '&{}' => [ sub ($v) { &{$v}() }, qw(CodeRef) ],
        'a method that reads a field' => [ Oracle::Account->can('balance'), qw(Object) ],
    );
    for my $name ( sort keys %op ) {
        my ( $code, @want ) = $op{$name}->@*;
        is_deeply [ grep { my $v = $w{$_}; !refused( sub { $code->($v) } ) } sort keys %w ], \@want, "$name works on @want only";
    }
    { no strict "refs"; *Oracle::has_sub = sub { 7 }; is &{*Oracle::has_sub}(), 7, "&{} takes a glob that has a sub"; }
    ok is_dualvar( Scalar::Util::dualvar( 42, "hello" ) ) && !is_dualvar( Scalar::Util::dualvar( 42, "42" ) ), "dualvar makes a DualVar when the string does not read as the number";
    ok refused( sub { Oracle::Account->can('balance')->( Oracle::Other->new ) } ), 'and refuses an object of another class';

    my $old = bless { balance => 5 }, 'Oracle::Old';
    is $old->{balance}, 5, 'any code can bless a hash into an ordinary class, and read it';
    ok !eval { bless {}, 'Oracle::Account'; 1 }, 'none can bless one into a class';
    like $@, qr/^Attempt to bless into a class/, 'with this message';
    ok !eval { my $x = $w{Object}->{balance}; 1 }, 'nor read an instance as a hash';
    like $@, qr/^Not a HASH reference/, 'with this message';
};

# ---------------------------------------------------------------------------
# Rows the paper restates from a committed table. The table is what its
# script prints now (checked above), so a row here is a measurement of perl.
# ---------------------------------------------------------------------------
sub table_like ( $table, $re, $name ) { like slurp_utf8("$FindBin::Bin/$table"), $re, $name }

subtest 'Claims: rows restated from the committed tables' => sub {
    my $m = 'magic-taint-table.txt';
    for ( [ 'tie my $x', 'q' ], [ 'tie my @a', 'P' ], [ 'tie my %h', 'P' ], [ 'an element of it', 'p' ], [ '%ENV', 'E' ],
        [ '$ENV{PATH}', 'e,t' ], [ '%SIG', 'S' ], [ '$SIG{USR1}', 's' ], [ 'v1.2.3', 'V' ], [ 'tainted $ENV{PATH}', 't' ],
        [ '$s after //g', 'g' ] ) {
        my ( $ex, $mg ) = @$_;
        table_like $m, qr/^\Q$ex\E\s*\| \Q$mg\E$/m, "$ex carries $mg magic [[magic-kinds]]";
    }
    for ( 'tie my $x: read gives FETCH(tied)', 'tie my $x: after a store, read gives FETCH(stored)',
        '$SIG{USR1} = sub {...} installs a handler: yes', 'v1.2.3 reads as its own bytes: yes',
        '$s after //g still reads hello; pos($s) is 3' ) {
        table_like $m, qr/^  \Q$_\E$/m, "$_ [[magic-kinds]]";
    }
    table_like $m, qr/^  \$ENV\{ORACLE_MAGIC\} = 'x' is visible to a child process: yes$/m,
        'a write to %ENV is visible to a child process [[env-child]] [[magic-kinds]]';

    table_like $m, qr/^  0 \+ \(an empty piece of \$ENV\{PATH\} \. '42'\) is 42, tainted: yes$/m,
        'a tainted 42 exists [[taint-orthogonal]]';
    table_like $m, qr{^  a tainted '42' is equivalent to a clean one: yes$}m, 'no coercion tells a tainted "42" from a clean one [[taint-equivalent]]';
    table_like $m, qr/^  the literal 5, tainted: no$/m, 'and a clean 5 [[taint-orthogonal]]';
    ok refused( sub { 0 + $ENV{PATH} } ), '0 + $ENV{PATH} is refused [[taint-orthogonal]]';
    my %prop = (
        '0 + $dnum (a tainted "42")' => 'yes', '"$dirty"' => 'yes', '$dirty . "x"' => 'yes', 'substr($dirty, 0, 1)' => 'yes',
        'length($dirty)' => 'yes', '$arr[0]' => 'yes', '$h{k}' => 'yes', '$$ref' => 'yes', 'the reference \$dirty' => 'no',
        '$dirty eq $clean' => 'no', 'a capture from $dirty' => 'no', '!!$dirty' => 'no', 'a hash key made from $dirty' => 'no',
    );
    for my $e ( sort keys %prop ) {
        table_like $m, qr/^  \Q$e\E\s+tainted: $prop{$e}$/m, "$e: tainted $prop{$e} [[taint-propagation]]";
    }
    for ( 'eq "x"', '== 0', 'bool', 'length', 'substr 0,1', 'concat' ) {
        table_like $m, qr/^  \Q$_\E\s+tainted and laundered agree: yes$/m, "$_: tainted and laundered agree [[taint-separates-equivalent]]";
    }
    table_like $m, qr/^  tainted\(\) separates them: yes$/m, 'only tainted() separates them [[taint-separates-equivalent]]';
    for ( 'length', 'uc', 'substr', 'concat', 'numify', 'regex match', 'sprintf', 'hash key' ) {
        table_like $m, qr/^  \Q$_\E\s+ok$/m, "$_ is not refused on a tainted value [[taint-sinks]]";
    }
    table_like $m,
        qr/^  tainted  system REFUSED; exec REFUSED; open ">" REFUSED; unlink REFUSED; eval STRING REFUSED; mkdir REFUSED$/m,
        'every sink refuses a tainted argument [[taint-sinks]] [[taint-refuses-open]]';
    table_like $m,
        qr/^  clean    system permitted; exec permitted; open ">" permitted; unlink permitted; eval STRING permitted; mkdir permitted$/m,
        'and permits a clean one [[taint-sinks]]';
    table_like $m, qr/^  under -T, a file name built from \$ENV\{HOME\}: tainted YES, open '>' REFUSED: "Insecure dependency"$/m,
        'under -T the file name is tainted and open refuses it [[taint-open-flag]] [[taint-refuses-open]]';
    table_like $m, qr/^tainted \$ENV\{PATH\}\s+\| t$/m, 'under -T, $ENV{PATH} is tainted [[taint-flag]]';
    table_like $m, qr/^  isvstring\(v1\.2\.3\): true; blessed\(bless \{\}, 'K'\): K$/m, 'isvstring and blessed answer as without -T [[taint-flag]]';

    my $t = 'measured-table.txt';
    for (
        [ 'Undef',      q('' ⚠), '0 ⚠', '0 ⚠', 'false' ], [ 'Boolean(T)', '1', '1', '1', 'true' ],
        [ 'Boolean(F)', q(''), '0', '0', 'false' ],      [ 'Int', '42', '42', '42', 'true' ],
        [ 'Num',        '3.5', '3.5', '3', 'true' ],     [ 'Str', 'hello', '0 ⚠', '0 ⚠', 'true' ],
        [ 'VString',    '\x01\x02\x03', '0 ⚠', '0 ⚠', 'true' ], [ 'DualVar', 'hello', '42', '42', 'true' ],
    ) {
        my ( $src, @cells ) = @$_;
        table_like $t, qr/^\Q$src\E\s*\| \Q$cells[0]\E\s*\| \Q$cells[1]\E\s*\| \Q$cells[2]\E\s*\| \Q$cells[3]\E$/m,
            "$src: @cells [[appendix-a-measured]]" . ( $src eq 'Boolean(F)' ? ' [[false-str-empty]]' : '' )
            . ( $src eq 'DualVar' ? ' [[dualvar-independent]]' : '' );
    }
    for ( [ 'ScalarRef', 'SCALAR' ], [ 'LValueRef', 'LVALUE' ], [ 'ArrayRef', 'ARRAY' ], [ 'HashRef', 'HASH' ],
        [ 'CodeRef', 'CODE' ], [ 'GlobRef', 'GLOB' ] ) {
        table_like $t, qr/^$_->[0]\s*\| $_->[1]\(0xADDR\)\s*\| <addr>\s*\| <addr>\s*\| true$/m, "$_->[0] row [[ref-family]]";
    }
    table_like $t, qr/^Object\s*\| Some::Class=HASH\(0xADDR\)\s*\| <addr>\s*\| <addr>\s*\| true$/m, 'blessed row [[blessed-regex-str]]';
    table_like $t, qr/^Regex\s*\| \(\?\^u:a\(b\)c\)\s*\| <addr>\s*\| <addr>\s*\| true$/m, 'Regex row [[blessed-regex-str]]';
    table_like $t, qr/^Glob\s*\| \*main::STDOUT\s*\| 0 ⚠\s*\| 0 ⚠\s*\| true$/m, 'Glob row [[container-rules]]';
    table_like $t, qr/^IO\s*\| IO::File=IO\(0xADDR\)\s*\| <addr>\s*\| <addr>\s*\| true$/m, 'IO row [[container-rules]]';
    table_like $t, qr/^Format\s*\| FORMAT\(0xADDR\)\s*\| <addr>\s*\| <addr>\s*\| true$/m, 'Format row [[container-rules]]';
    table_like $t, qr/^\*some_sub\{CODE\} ref\(\)\s*\| CODE$/m, '*some_sub{CODE} is a CODE reference [[code-unreachable]]';
    table_like $t, qr/^\*some_sub\{CODE\} ⇓\^Str\s*\| CODE\(0xADDR\)$/m, 'which stringifies CODE(0x...) [[code-unreachable]]';
    table_like $t, qr/^\*SOME_FORMAT\{FORMAT\} ref\(\)\s*\| FORMAT$/m, 'a format is reachable as a value [[code-unreachable]]';
    table_like $t, qr/^return \(7,8,9\)\s+\(List\)\s*\| \(7,8,9\)\s*\| 9$/m, 'return (7,8,9): the last element [[list-vs-array-scalar]]';
    table_like $t, qr/^\@a9\s+\(Array\)\s*\| \(7,8,9\)\s*\| 3$/m, '@a9: the count [[list-vs-array-scalar]]';
    table_like $t, qr/^%h\s+\(Hash\)\s*\| \(k,v\)\s*\| 1$/m, 'a one-key hash: 1 [[hash-scalar-count]]';
    {
        my $body = slurp_utf8("$FindBin::Bin/$t");
        my ($values) = $body =~ /^SOURCE .*?\n-+\n(.*?)\n\n/ms;
        my ($arity)  = $body =~ /^EXPRESSION .*?\n-+\n(.*?)\n\n/ms;
        my @v = split /\n/, $values;
        my @a = split /\n/, $arity;
        is_deeply [ scalar(@v), scalar(@a) ], [ 19, 8 ], '19 value sources and 8 arity rows [[measured-cell-counts]]';
        is 4 * @v + 2 * @a, 92, '76 + 16 = 92 measured cells [[measured-cell-counts]] [[measured-cell-total]]';
    }

    my $o = 'overload-return-table.txt';
    table_like $o, qr/^  is it a Str\? YES -- perl stringified the ref$/m, 'a "" handler returning a ref gives a Str [[overload-return]]';
    table_like $o, qr/^  is it a Num\? YES -- the ref numified to its address$/m, 'and 0+ on it gives the address [[overload-return]]';

    my $op = 'opsrules-table.txt';
    my %num = (
        'Int 42'  => [ 'ok, ok, ok, ok', 'ok, ok' ], 'Num 3.5' => [ 'ok, ok, ok, ok', 'ok, ok' ], '"42"' => [ 'ok, ok, ok, ok', 'ok, ok' ],
        'NaN'     => [ 'VIOLATED, VIOLATED, VIOLATED, VIOLATED', 'VIOLATED, VIOLATED' ], 'Inf' => [ 'ok, VIOLATED, ok, ok', 'ok, ok' ],
    );
    my @rows = split /\n/, slurp_utf8("$FindBin::Bin/$op");
    for my $v ( sort keys %num ) {
        my @c1 = ( split /\s*\|\s*/, ( grep { /^\Q$v\E\s*\|/ } @rows )[0] )[ 1 .. 4 ];
        my @c2 = ( split /\s*\|\s*/, ( grep { /^\Q$v\E\s*\|/ } @rows )[1] )[ 2 .. 3 ];
        s/\s+\z// for @c1, @c2;
        is_deeply [ join( ', ', @c1 ), join( ', ', @c2 ) ], $num{$v},
            "$v: v==v, v-v==0, v+0==v, v*1==v; v<=v, trichotomy [[num-contract-table]]";
    }
    for my $v ( '"hello"', '""', '"42"', 'Num 3.5' ) {
        my @c = ( split /\s*\|\s*/, ( grep { /^\Q$v\E\s*\|/ } @rows )[-1] )[ 1 .. 4 ];
        s/\s+\z// for @c;
        is_deeply \@c, [ ('ok') x 4 ], "$v satisfies the four Str contracts [[str-contracts]]";
    }
    table_like $op, qr/^  \Q$_\E\s*: ok$/m, "$_ [[str-contracts]]" for q('a' lt 'b'), q('b' gt 'a'), q('a' le 'a'), q('a' ne 'b');
    table_like $op, qr/^    1\/0 DIES  -> partial, so `\/` is not total on Num$/m, '1/0 dies [[division-partial]]';
    table_like $op, qr/^    after substr\(\$s,0,2\)='XY', \$s = 'XYllo'  -> NOT T-determined$/m, 'substr as an lvalue mutates [[substr-lvalue]]';

    my $c = 'context-dispatch-table.txt';
    for (
        [ 'keys %h', '(a,b)', '2', 'coercion (count)' ], [ 'values %h', '(1,2)', '2', 'coercion (count)' ],
        [ 'grep {1} @a', '(abc,def)', '2', 'coercion (count)' ], [ 'map {$_} @a', '(abc,def)', '2', 'coercion (count)' ],
        [ 'split //,"ab"', '(a,b)', '2', 'coercion (count)' ], [ '@a itself', '(abc,def)', '2', 'coercion (count)' ],
        [ '(7,8,9)', '(7,8,9)', '9', 'coercion (last) ⚠' ], [ 'reverse @a', '(def,abc)', 'fedcba', 'DISPATCH' ],
        [ 'localtime(0)', '(0,0,0,1,0,70,4,0,0)', 'Thu Jan  1 00:..', 'DISPATCH' ],
    ) {
        my ( $e, $l, $s, $verdict ) = @$_;
        table_like $c, qr/^\Q$e\E\s*\| \Q$l\E\s*\| \Q$s\E\s*\| \Q$verdict\E$/m,
            "$e: $l, $s, $verdict " . ( $verdict eq 'DISPATCH' ? '[[dispatch-rows]]' : '[[context-coercion-rows]]' );
    }
    table_like $c, qr/^sort \@a\s*\| \(abc,def\)\s*\| n\/a\s*\| undefined in perl$/m, 'sort has no scalar form [[context-coercion-rows]]';
    table_like $c, qr/^caller\s*\| \(main,.*\| main\s*\| projection \(first\)$/m, 'caller: the package only [[dispatch-rows]]';
    table_like $c, qr/^wantarray sub\s*\| \(1,2,3\)\s*\| SCALAR-PATH\s*\| DISPATCH$/m, 'the wantarray sub dispatches [[wantarray-sub]]';

    my $lv = 'lvalue-table.txt';
    table_like $lv, qr/^  substr\(\$s,0,2\) as RVALUE : he$/m, 'substr as an rvalue yields "he" [[lvalue-forms]]';
    table_like $lv, qr/^  substr\(\$s,0,2\) as LVALUE : assigns -> \$s is now 'XYllo'$/m, 'as an lvalue it assigns [[lvalue-forms]]';
    for ( 'substr', 'pos', 'local', 'array elem', 'hash elem', 'slice', 'deref', 'ternary' ) {
        table_like $lv, qr/^  \Q$_\E\s+-> \S/m, "$_ has an lvalue form [[lvalue-forms]]";
    }
};

subtest 'Claims: Appendix A and B, measured directly' => sub {
    my @a = ( 1, 2 );
    my %h = ( a => 1 );
    is "@a", '1 2', '"@a" joins the elements with $" [[aggregate-interp]]';
    { local $" = '-'; is "@a", '1-2', 'whatever $" is [[aggregate-interp]]'; }
    is "%h", '%h', '"%h" is the literal two characters [[aggregate-interp]]';
    is scalar(%h), 1, 'scalar(%h) of a one-key hash is 1 [[hash-scalar-count]]';

    like dies( sub { my $z = 0; 1 / $z } ), qr/\AIllegal division by zero/, '1/0 dies [[division-partial]]';

    like( ( eval q{ use v5.44; use warnings FATAL => 'all'; my $x = (7,8,9); 1 } ? '' : $@ ),
        qr/\AUseless use of a constant \(7\) in void context/, 'my $x = (7,8,9) is refused at compile time [[comma-compile-warning]]' );
    {
        my @w;
        local $SIG{__WARN__} = sub { push @w, $_[0] };
        my $x = eval q{ use v5.44; use warnings NONFATAL => 'all'; my $x = (7,8,9); $x };
        is $x, 9, 'non-fatal, it is 9 [[comma-compile-warning]]';
        is scalar(@w), 2, 'with a warning for each discarded constant [[comma-compile-warning]]';
    }

    my @l = qw(abc def);
    my @rl = reverse @l;
    my $rs = reverse @l;
    is_deeply [ \@rl, $rs ], [ [qw(def abc)], 'fedcba' ], 'reverse: (def,abc) and "fedcba" [[dispatch-rows]]';
    {
        require POSIX;
        local $ENV{TZ} = 'UTC';
        POSIX::tzset();
        my @lt = localtime(0);
        my $lt = localtime(0);
        is_deeply [ \@lt, $lt ], [ [ 0, 0, 0, 1, 0, 70, 4, 0, 0 ], 'Thu Jan  1 00:00:00 1970' ],
            'localtime(0) under TZ=UTC: a tuple, and a formatted date [[dispatch-rows]]';
    }
    POSIX::tzset();
    my ( $cs, @cl ) = sub { ( scalar caller(0), caller(0) ) }->();
    is_deeply [ $cs, $cl[0] ], [ 'main', 'main' ], 'caller(0) in scalar context is the package only [[dispatch-rows]]';

    is oracle_list_of( 7, 8, 9 ), 9, 'a List ⇓^Scalar its last element [[list-vs-array]]';
    my @a9 = ( 7, 8, 9 );
    is scalar(@a9), 3, 'an Array ⇓^Scalar its count [[list-vs-array]]';
};

done_testing;
