#!/usr/bin/perl -T
# ABOUTME: Measures which magic types intercept, mark, or carry side state, and how taint propagates.
# ABOUTME: Runs under -T (taint needs it); Tied Containers and Taint in the paper cite this output.
use v5.44;
use utf8;
use warnings FATAL => 'all';
use B ();
use Scalar::Util qw(tainted);
binmode STDOUT, ':encoding(UTF-8)';

say "# Magic and taint, perl $^V, under -T and fatal warnings";
say "";

# The magic types B reports on a scalar or container, sorted and joined.
sub magic_types ($ref) {
    my $sv = B::svref_2object($ref);
    return '-' unless $sv->can('MAGIC');
    my @t = sort map { $_->TYPE } $sv->MAGIC;
    return @t ? join( ',', @t ) : '-';
}

package Oracle::TieS {
    sub TIESCALAR ($class) { bless { v => 'tied' }, $class }
    sub FETCH ($self)      { "FETCH($self->{v})" }
    sub STORE ( $self, $v ) { $self->{v} = $v }
}
package Oracle::TieA {
    sub TIEARRAY ($class) { bless [], $class }
    sub FETCHSIZE ($self) { 0 }
}
package Oracle::TieH {
    sub TIEHASH ($class) { bless {}, $class }
}

say "## Magic on example values";
printf "%-24s | %s\n", 'EXAMPLE', 'B::MAGIC TYPES';
printf "%s\n", '-' x 40;
tie my $ts, 'Oracle::TieS';
tie my @ta, 'Oracle::TieA';
tie my %th, 'Oracle::TieH';
my $path = \$ENV{PATH};
local $SIG{USR1} = sub { };
my $sig = \$SIG{USR1};
my $vs = v1.2.3;
my $dirty = $ENV{PATH};
my $s = 'hello';
$s =~ /l/g;
for (
    [ 'tie my $x',        \$ts ],
    [ 'tie my @a',        \@ta ],
    [ 'tie my %h',        \%th ],
    [ 'an element of it',  \$th{k} ],
    [ '%ENV',             \%ENV ],
    [ '$ENV{PATH}',       $path ],
    [ '%SIG',             \%SIG ],
    [ '$SIG{USR1}',       $sig ],
    [ 'v1.2.3',           \$vs ],
    [ 'tainted $ENV{PATH}', \$dirty ],
    [ '$s after //g',     \$s ],
) {
    printf "%-24s | %s\n", $_->[0], magic_types( $_->[1] );
}

say "";
say "## Which magic intercepts reads and writes";
printf "  tie my \$x: read gives %s\n", $ts;
$ts = 'stored';
printf "  tie my \$x: after a store, read gives %s\n", $ts;
{
    local $ENV{ORACLE_MAGIC} = 'x';
    local $ENV{PATH} = '/bin:/usr/bin';
    my $child = qx{/bin/sh -c 'printf %s "\$ORACLE_MAGIC"'};
    printf "  \$ENV{ORACLE_MAGIC} = 'x' is visible to a child process: %s\n", $child eq 'x' ? 'yes' : 'no';
}
{
    my $installed = ref $SIG{USR1} eq 'CODE';
    printf "  \$SIG{USR1} = sub {...} installs a handler: %s\n", $installed ? 'yes' : 'no';
}
printf "  v1.2.3 reads as its own bytes: %s\n", $vs eq "\x01\x02\x03" ? 'yes' : 'no';
my $copy = $vs;
printf "  a copy of v1.2.3 is still a v-string: %s\n", magic_types( \$copy ) eq 'V' ? 'yes' : 'no';
printf "  \$s after //g still reads %s; pos(\$s) is %d\n", $s, pos($s);

say "";
say "## Taint: orthogonal to the type";
my $num = 0 + ( substr( $ENV{PATH}, 0, 0 ) . '42' );
printf "  0 + (an empty piece of \$ENV{PATH} . '42') is %s, tainted: %s\n", $num, tainted($num) ? 'yes' : 'no';
{
    # Its string, number and Boolean, as the rule for equivalence compares them; both are refused as a glob.
    my @seen = map { join q(|), "$_", 0 + $_, !!$_ } substr( $ENV{PATH}, 0, 0 ) . '42', '42';
    say "  a tainted '42' is equivalent to a clean one: ", $seen[0] eq $seen[1] ? 'yes' : 'no';
}
printf "  the literal 5, tainted: %s\n", tainted(5) ? 'yes' : 'no';

say "";
say "## Taint: what propagates, from \$dirty = \$ENV{PATH}";
my $clean = 'x';
my @arr = ($dirty);
my %h = ( k => $dirty );
my $ref = \$dirty;
my ($cap) = $dirty =~ /\A(.)/s;
my $dnum = substr( $dirty, 0, 0 ) . '42';
for (
    [ '0 + $dnum (a tainted "42")', 0 + $dnum ],
    [ '"$dirty"',                   "$dirty" ],
    [ '$dirty . "x"',               $dirty . 'x' ],
    [ 'substr($dirty, 0, 1)',       substr( $dirty, 0, 1 ) ],
    [ 'length($dirty)',             length($dirty) ],
    [ '$arr[0]',                    $arr[0] ],
    [ '$h{k}',                      $h{k} ],
    [ '$$ref',                      $$ref ],
    [ 'the reference \$dirty',      $ref ],
    [ '$dirty eq $clean',           $dirty eq $clean ],
    [ '!!$dirty',                    !!$dirty ],
    [ 'a hash key made from $dirty', ( keys %{ { $dirty => 1 } } )[0] ],
    [ 'a capture from $dirty',      $cap ],
) {
    printf "  %-28s tainted: %s\n", $_->[0], tainted( $_->[1] ) ? 'yes' : 'no';
}

say "";
say "## Taint separates values that every Str operation identifies";
# Each operation's outcome: its value, or "refused" when it dies.
sub outcome ($code) {
    my $r = eval { $code->() };
    return defined $@ && $@ ne '' ? 'refused' : defined $r ? "$r" : 'undef';
}
{
    my $t = $ENV{PATH};
    my ($laundered) = $t =~ /\A(.*)\z/s;
    for (
        [ 'eq "x"',     sub ($v) { $v eq 'x' ? 1 : 0 } ],
        [ '== 0',       sub ($v) { $v == 0 ? 1 : 0 } ],
        [ 'bool',       sub ($v) { $v ? 1 : 0 } ],
        [ 'length',     sub ($v) { length $v } ],
        [ 'substr 0,1', sub ($v) { substr $v, 0, 1 } ],
        [ 'concat',     sub ($v) { $v . '!' } ],
    ) {
        my ( $name, $op ) = @$_;
        my ( $a, $b ) = ( outcome( sub { $op->($t) } ), outcome( sub { $op->($laundered) } ) );
        printf "  %-12s tainted and laundered agree: %s\n", $name, $a eq $b ? 'yes' : 'NO';
    }
    printf "  tainted() separates them: %s\n", tainted($t) && !tainted($laundered) ? 'yes' : 'no';
}

say "";
say "## Str operations on a tainted value: none is refused";
{
    my $t = substr( $ENV{PATH}, 0, 0 ) . '42';
    my %k;
    for (
        [ 'length',      sub { length $t } ],
        [ 'uc',          sub { uc $t } ],
        [ 'substr',      sub { substr $t, 0, 1 } ],
        [ 'concat',      sub { $t . 'x' } ],
        [ 'numify',      sub { 0 + $t } ],
        [ 'regex match', sub { $t =~ /4/ ? 1 : 0 } ],
        [ 'sprintf',     sub { sprintf '%s', $t } ],
        [ 'hash key',    sub { $k{$t} = 1; 1 } ],
    ) {
        printf "  %-12s %s\n", $_->[0], outcome( $_->[1] ) eq 'refused' ? 'REFUSED' : 'ok';
    }
}

say "";
say "## Sinks: refused for a tainted argument, permitted for a clean one";
{
    require File::Temp;
    my $dir = File::Temp::tempdir( CLEANUP => 1 );
    ($dir) = $dir =~ /\A(.*)\z/s;    # tempdir's answer is clean by construction
    local $ENV{PATH} = '/bin:/usr/bin';
    delete local @ENV{qw(IFS CDPATH ENV BASH_ENV)};
    my $taint = substr( $ENV{HOME} // $0, 0, 0 );
    my %arg = ( clean => '', tainted => $taint );
    for my $kind (qw(tainted clean)) {
        my $x = $arg{$kind};
        my @r;
        for (
            [ 'system',      sub { system( 'true' . $x ) } ],
            [ 'exec',        sub { no warnings 'exec'; exec( "$dir/no-such-program$x" ) } ],
            [ 'open ">"',    sub { open my $fh, '>', "$dir/f$x" or die $!; close $fh } ],
            [ 'unlink',      sub { unlink "$dir/f$x" } ],
            [ 'eval STRING', sub { eval "1$x" // die $@ } ],
            [ 'mkdir',       sub { mkdir "$dir/d$x" or die $!; rmdir "$dir/d$x" } ],
        ) {
            my ( $name, $code ) = @$_;
            my $ok = eval { $code->(); 1 };
            push @r, sprintf '%s %s', $name, !$ok && $@ =~ /\AInsecure/ ? 'REFUSED' : 'permitted';
        }
        printf "  %-8s %s\n", $kind, join '; ', @r;
    }
    my $f = "$dir/g" . $taint;
    my $ok = eval { open my $fh, '>', $f or die $!; close $fh; 1 };
    printf "  under -T, a file name built from \$ENV{HOME}: tainted %s, open '>' %s\n",
        tainted($f) ? 'YES' : 'no', $ok ? 'permitted' : $@ =~ /\AInsecure dependency/ ? 'REFUSED: "Insecure dependency"' : "failed: $@";
}

say "";
say "## Stable discriminators answer the same under -T";
printf "  isvstring(v1.2.3): %s; blessed(bless {}, 'K'): %s\n",
    Scalar::Util::isvstring(v1.2.3) ? 'true' : 'false', Scalar::Util::blessed( bless {}, 'K' );
