#!/usr/bin/perl
# ABOUTME: Executable specification of the coercion judgment `v ⇓^T u`.
# ABOUTME: Each rule is RUN against perl; the table is measured, not asserted.
use v5.44;
use utf8;
use warnings FATAL => "all";
use Scalar::Util qw(dualvar);

binmode STDOUT, ':encoding(UTF-8)';

# ---------------------------------------------------------------------------
# The value space: one representative per lattice member we can construct.
# `undef` in the third slot means "cannot be constructed as a plain value".
# ---------------------------------------------------------------------------
my @s = ( "hello" );
my @a = ( 10, 20, 30 );
my %h = ( k => 'v' );
open my $io, '<', $0 or die;

format SOME_FORMAT =
.

my @VALUES = (
    [ 'Undef',     undef                        ],
    [ 'Boolean(T)',!!1                          ],
    [ 'Boolean(F)',!!0                          ],
    [ 'Int',       42                           ],
    [ 'Num',       3.5                          ],
    [ 'Str',       "hello"                      ],
    [ 'VString',   v1.2.3                       ],
    [ 'DualVar',   dualvar( 42, "hello" )       ],
    [ 'ScalarRef', \$s[0]                       ],
    [ 'LValueRef', \substr( $s[0], 0, 2 )       ],
    [ 'ArrayRef',  \@a                          ],
    [ 'HashRef',   \%h                          ],
    [ 'CodeRef',   sub { 7 }                    ],
    [ 'GlobRef',   \*STDOUT                     ],
    [ 'Object',    bless( {}, 'Some::Class' )   ],
    [ 'Regex',     qr/a(b)c/                    ],
    [ 'Glob',      *STDOUT                      ],
    [ 'IO',        *STDOUT{IO}                  ],
    [ 'Format',    *SOME_FORMAT{FORMAT}         ],
);

# ---------------------------------------------------------------------------
# The coercion targets we can actually apply to a single value.
# Arity coercions (List/Void/Array=>Scalar) are separate: they need an
# expression, not a value, so they get their own section below.
# ---------------------------------------------------------------------------
# Each coercion is compiled twice: under this file's fatal warnings, where a
# lossy coercion is REFUSED, and with warnings non-fatal, where it yields the
# u of (u, ⚠) and warns. The two must agree on which coercions are lossy.
my %COERCE = (
    Str     => sub { "$_[0]" },
    Num     => sub { 0 + $_[0] },
    Boolean => sub { $_[0] ? !!1 : !!0 },
    Int     => sub { int( 0 + $_[0] ) },
);
my %COERCE_NONFATAL = do {
    use warnings NONFATAL => "all";
    (
        Str     => sub { "$_[0]" },
        Num     => sub { 0 + $_[0] },
        Boolean => sub { $_[0] ? !!1 : !!0 },
        Int     => sub { int( 0 + $_[0] ) },
    );
};

# Returns the rendered u, followed by " ⚠" when the coercion is refused.
sub measure ( $t, $v ) {
    my $refused = !eval { $COERCE{$t}->($v); 1 };
    my $warned  = 0;
    my $u = do {
        local $SIG{__WARN__} = sub { $warned = 1 };
        $COERCE_NONFATAL{$t}->($v);
    };
    die "$t: fatal and non-fatal runs disagree" if $refused != $warned;
    # For Boolean show the MARKED value, not its stringification: !!0
    # stringifies to '' which is indistinguishable from the empty string.
    my $shown = $t eq 'Boolean' ? ( $u ? 'true' : 'false' ) : stable($u);
    return $refused ? "$shown ⚠" : $shown;
}

# Render a result so the table is STABLE across runs and readable.
#   - addresses (hex or the bare integer form) collapse to a marker
#   - unprintable bytes are escaped, so a vstring shows its content
sub stable ($x) {
    return 'undef' unless defined $x;
    my $s = "$x";

    # A bare address from numifying a reference: a large integer that
    # matches this process's actual refaddrs. Collapse it.
    if ( $s =~ /^\d{9,}$/ ) { return '<addr>' }

    $s =~ s/0x[0-9a-f]+/0xADDR/g;

    # Escape anything unprintable so vstrings and control chars are visible.
    if ( $s =~ /[^\x20-\x7e]/ ) {
        my $esc = join '', map {
            my $c = $_;
            ( $c =~ /[\x20-\x7e]/ ) ? $c : sprintf( '\\x%02x', ord $c )
        } split //, $s;
        $s = $esc;
    }

    $s = substr( $s, 0, 33 ) . '..' if length $s > 35;
    return $s eq '' ? "''" : $s;
}

say "# Appendix A — the coercion judgment, MEASURED against perl $^V";
say "#";
say "# Each row is one rule of `v ⇓^T (u, d)`, measured under";
say "# `use warnings FATAL => 'all'`. A cell marked ⚠ is REFUSED there; the";
say "# value shown is the u perl produces with warnings non-fatal. The result";
say "# column is what perl actually produced, not what the rule expected.";
say "";

printf "%-11s | %-28s | %-12s | %-12s | %s\n",
    'SOURCE', '⇓^Str', '⇓^Num', '⇓^Int', '⇓^Boolean';
printf "%s\n", '-' x 84;

for my $pair (@VALUES) {
    my ( $name, $v ) = @$pair;
    my @out;
    for my $t (qw(Str Num Int Boolean)) {
        push @out, measure( $t, $v );
    }
    printf "%-11s | %-28s | %-12s | %-12s | %s\n", $name, @out;
}

# ---------------------------------------------------------------------------
say "";
say "# Arity coercions. These take an EXPRESSION, not a value, so they are";
say "# stated separately. Measured earlier in this work: List and Array";
say "# differ under ⇓^Scalar, which a single rule would have hidden.";
say "";

sub nothing { return }
sub listof  { return ( 1, 2, 3 ) }

# DISCRIMINATING data: `(7,8,9)` has last element 9 and count 3, so a rule
# that confuses "last element" with "count" cannot pass both rows.
sub listof9 { return ( 7, 8, 9 ) }
my @a9 = ( 7, 8, 9 );

printf "%-26s | %-20s | %s\n", 'EXPRESSION', '⇓^List', '⇓^Scalar';
printf "%s\n", '-' x 72;
my @arity = (
    [ 'return            (Void)',  sub { [ nothing() ] }, sub { scalar( nothing() ) } ],
    [ 'return (1,2,3)    (List)',  sub { [ listof() ]  }, sub { scalar( listof() )  } ],
    [ '@a               (Array)',  sub { [ @a ]        }, sub { scalar(@a)          } ],
    [ 'return (7,8,9)    (List)',  sub { [ listof9() ] }, sub { scalar( listof9() ) } ],
    [ '@a9              (Array)',  sub { [ @a9 ]       }, sub { scalar(@a9)         } ],
    [ '%h                (Hash)',  sub { [ %h ]        }, sub { scalar(%h)          } ],
    [ '42              (Scalar)',  sub { [ 42 ]        }, sub { scalar(42)          } ],
    [ 'undef            (Scalar)', sub { [ undef ]     }, sub { scalar(undef)       } ],
);
for my $r (@arity) {
    my ( $label, $l, $sc ) = @$r;
    printf "%-26s | %-20s | %s\n", $label,
        '(' . join( ',', map { stable($_) } $l->()->@* ) . ')',
        stable( $sc->() );
}

# ---------------------------------------------------------------------------
# Code, and the two types with no plain-value form.
#
# Code (the CV in a glob's CODE slot) cannot be placed in a scalar as a Code:
# `*name{CODE}` hands back a CODE REFERENCE, so what the main table would
# measure is CodeRef, not Code. Probe it explicitly rather than assume.
# ---------------------------------------------------------------------------
say "";
say "# Code / Glob-slot probes. Recorded so the appendix can distinguish a";
say "# measured cell from an unreachable one.";
say "";

sub some_sub { 7 }
my $code_slot = *some_sub{CODE};
printf "%-34s | %s\n", '*some_sub{CODE} ref()', ref($code_slot) // 'undef';
printf "%-34s | %s\n", '*some_sub{CODE} ⇓^Str', stable("$code_slot");
printf "%-34s | %s\n", '*SOME_FORMAT{FORMAT} ref()',
    ref( *SOME_FORMAT{FORMAT} ) // 'undef';

close $io;
