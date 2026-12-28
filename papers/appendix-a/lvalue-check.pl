#!/usr/bin/perl
# ABOUTME: Asks whether lvalue position is a fourth context beside scalar, list and void.
# ABOUTME: Measures which operations have an lvalue form; Appendix B.6 cites the answer.
use v5.44;
use utf8;
use warnings FATAL => "all";
binmode STDOUT, ':encoding(UTF-8)';

say "=== is lvalue a CONTEXT, like scalar/list/void? ===";
say "  If so, the same expression should evaluate differently in it.";
say "";

my $s = "hello";
say "  substr(\$s,0,2) as RVALUE : ", substr($s,0,2);
substr($s,0,2) = "XY";
say "  substr(\$s,0,2) as LVALUE : assigns -> \$s is now '$s'";
say "  -> same expression, two behaviours, selected by POSITION.";

say "\n=== which operations have an lvalue form? ===";
my @a = (1,2,3);
my %h = (k => 'v');
my @probe = (
    [ 'substr',   sub { my $x="abcd"; substr($x,0,1)="Z"; $x } ],
    [ 'pos',      sub { my $x="aab"; $x=~/a/g; pos($x)=0; pos($x) } ],
    [ 'local',    sub { our $g = 1; local $g = 2; $g } ],
    [ 'array elem', sub { my @y=(1,2); $y[0]=9; "@y" } ],
    [ 'hash elem',  sub { my %z=(a=>1); $z{a}=9; $z{a} } ],
    [ 'slice',      sub { my @y=(1,2); @y[0,1]=(8,9); "@y" } ],
    [ 'deref',      sub { my $r=\my $t; $$r=7; $t } ],
    [ 'ternary',    sub { my ($p,$q)=(1,2); (1 ? $p : $q) = 5; $p } ],
);
for my $t (@probe) {
    my ($n,$f) = @$t;
    my $r = eval { $f->() };
    printf "  %-12s -> %s\n", $n, ( $@ ? 'DIES: '.(split /\n/,$@)[0] : $r );
}

say "\n=== is it a context, or a different JUDGMENT? ===";
say "  scalar/list/void answer: HOW MANY values does this yield?";
say "  lvalue answers:          is this a LOCATION or a VALUE?";
say "";
say "  Those are different questions. An expression in lvalue position";
say "  does not produce a value at all -- it names a place to store one.";

say "\n=== evidence: can an lvalue expression appear where a value is wanted? ===";
my $t = "abc";
my $val = substr($t,0,1);         # rvalue: a value
say "  rvalue substr yields  : '$val' (a Str)";
say "  lvalue substr yields  : a LOCATION -- there is no value to inspect";
say "  and \\substr(\$t,0,1) reftype = ", reftype(\substr($t,0,1));
