#!/usr/bin/perl
# ABOUTME: Measures the contracts of every operation Appendix B states a rule for.
# ABOUTME: Each row is run against perl; Operations(T) is closed by what is here.
use 5.42.0;
use utf8;
no warnings qw(numeric uninitialized);
binmode STDOUT, ':encoding(UTF-8)';

say "# Operations(T) contract measurements, perl $^V";
say "# Every operation Appendix B states a rule for appears here.";
say "";

# ---------------------------------------------------------------------------
# Operations(Num): the arithmetic and numeric-comparison operators.
# A contract holds when the operation behaves AS that operation on the value.
# ---------------------------------------------------------------------------
my @NUMVALS = (
    [ 'Int 42',   42        ],
    [ 'Num 3.5',  3.5       ],
    [ '"42"',     "42"      ],
    [ 'NaN',      "NaN" + 0 ],
    [ 'Inf',      "Inf" + 0 ],
);

say "## Operations(Num) — contract per value";
printf "%-10s | %-9s | %-9s | %-9s | %-9s | %s\n",
    'VALUE', 'v==v', 'v-v==0', 'v+0==v', 'v*1==v', 'v/1==v';
printf "%s\n", '-' x 74;
for my $p (@NUMVALS) {
    my ( $n, $v ) = @$p;
    my @r = (
        ( $v == $v      ? 'ok' : 'VIOLATED' ),
        ( ( $v - $v ) == 0 ? 'ok' : 'VIOLATED' ),
        ( ( $v + 0 ) == $v  ? 'ok' : 'VIOLATED' ),
        ( ( $v * 1 ) == $v  ? 'ok' : 'VIOLATED' ),
        ( eval { ( $v / 1 ) == $v } ? 'ok' : 'VIOLATED' ),
    );
    printf "%-10s | %-9s | %-9s | %-9s | %-9s | %s\n", $n, @r;
}

say "";
say "## Operations(Num) — ordering, which must be a total order on members";
printf "%-10s | %-12s | %-12s | %s\n", 'VALUE', 'v<v false', 'v<=v true', 'trichotomy';
printf "%s\n", '-' x 56;
for my $p (@NUMVALS) {
    my ( $n, $v ) = @$p;
    my $tri = ( ( $v < 1 ) + ( $v == 1 ) + ( $v > 1 ) ) == 1 ? 'ok' : 'VIOLATED';
    printf "%-10s | %-12s | %-12s | %s\n", $n,
        ( !( $v < $v ) ? 'ok' : 'VIOLATED' ),
        ( ( $v <= $v ) ? 'ok' : 'VIOLATED' ), $tri;
}

# ---------------------------------------------------------------------------
# Operations(Str)
# ---------------------------------------------------------------------------
my @STRVALS = (
    [ '"hello"',  "hello" ],
    [ '""',       ""      ],
    [ '"42"',     "42"    ],
    [ 'Num 3.5',  3.5     ],
);

say "";
say "## Operations(Str) — contract per value";
printf "%-10s | %-10s | %-11s | %-12s | %s\n",
    'VALUE', 'v eq v', 'v.""eq v', 'len(a.b)', 'substr id';
printf "%s\n", '-' x 62;
for my $p (@STRVALS) {
    my ( $n, $v ) = @$p;
    my $lenhom = length( $v . "xy" ) == length($v) + 2 ? 'ok' : 'VIOLATED';
    my $subid  = substr( $v, 0, length $v ) eq $v      ? 'ok' : 'VIOLATED';
    printf "%-10s | %-10s | %-11s | %-12s | %s\n", $n,
        ( $v eq $v ? 'ok' : 'VIOLATED' ),
        ( ( $v . "" ) eq $v ? 'ok' : 'VIOLATED' ),
        $lenhom, $subid;
}

say "";
say "## Operations(Str) — ordering";
printf "  'a' lt 'b'      : %s\n", ( 'a' lt 'b' ? 'ok' : 'VIOLATED' );
printf "  'b' gt 'a'      : %s\n", ( 'b' gt 'a' ? 'ok' : 'VIOLATED' );
printf "  'a' le 'a'      : %s\n", ( 'a' le 'a' ? 'ok' : 'VIOLATED' );
printf "  'a' ne 'b'      : %s\n", ( 'a' ne 'b' ? 'ok' : 'VIOLATED' );

# ---------------------------------------------------------------------------
say "";
say "## The two operations flagged as SUSPECT by the Appendix A/C scoping";
printf "  substr as LVALUE mutates its target:\n";
my $s = "hello";
substr( $s, 0, 2 ) = "XY";
printf "    after substr(\$s,0,2)='XY', \$s = '%s'  -> NOT T-determined\n", $s;
printf "  division by zero:\n";
my $died = !eval { my $x = 1 / 0; 1 };
printf "    1/0 %s  -> partial, so `/` is not total on Num\n",
    ( $died ? 'DIES' : 'returns' );
