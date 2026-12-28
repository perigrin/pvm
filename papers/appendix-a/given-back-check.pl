#!/usr/bin/perl
# ABOUTME: Which builtins and operators give the variable they were given, and which write it.
# ABOUTME: "Type Inference by Flow Analysis" lists them; every function perl documents is called or named as not called.
use v5.44;
use utf8;
use warnings FATAL => "all";
use Pod::Functions ();
binmode STDOUT, ':encoding(UTF-8)';

# Each line is a call on $x, @a, %h or $r. The loop below writes through what the
# call gives; if the variable changes, the call gave the variable itself.
my @call = grep { /\S/ } split /\n/, <<'CALLS';
$x
+$x
($x, 1)[0]
($x) x 2
@a[0]
%a[0]
@h{a}
%h{a}
@a
%h
do { $x }
$x = 5
$x += 0
$x .= ''
$x ||= 1
$x //= 1
++$x
--$x
1 ? $x : 0
$x || 0
$x // 0
1 && $x
$x++
$x--
-$x
!$x
~$x
not $x
\$x
[$x]
"$x"
$x . ''
$x + 0
$x | 0
$x << 0
$x x 2
$x == 5
$x <=> 1
$x lt 1
$x cmp 1
$x isa X
$x xor 0
1 .. $x
$x =~ /(5)/
$x =~ s/5/6/r
$x =~ s/5/6/
$x =~ tr/5/6/r
$x =~ tr/5/6/
<$x>
$h{$x}
$a[$x]
eval { $x }
eval '$x'
(sub { $x })->()
(sub { return $x })->()
(sub :lvalue { $x })->()
map { $_ } $x
-e $x
abs $x
all { 1 } $x
any { 1 } $x
atan2 $x, 1
bless $r
chmod $x, '/none/x'
chomp $x
chop $x
chr $x
cos $x
crypt $x, 'ab'
defined $x
delete $a[0]
delete $h{a}
delete @h{a}
each %h
each @a
evalbytes '$x'
exists $h{$x}
exp $x
fc $x
formline $x
glob $x
gmtime $x
grep { 1 } $x
hex $x
index $x, 5
int $x
join ',', $x
keys %h
keys @a
lc $x
lcfirst $x
length $x
localtime $x
log $x
lstat $x
mkdir "/none/$x"
my $y = $x
oct $x
open my $fh, '<', $x
open my $fh, '<', \$x
opendir my $dh, $x
ord $x
pack 'a', $x
pop @a
pos $x
prototype $x
push @a, $x
quotemeta $x
rand $x
read STDIN, $x, 0
sysread STDIN, $x, 0
readlink $x
ref $x
rename $x, '/none/x'
reverse $x, 1
scalar reverse $x
rindex $x, 5
rmdir $x
scalar($x)
shift @a
sin $x
sort $x
splice @a, 0, 1
split //, $x
sprintf '%s', $x
sqrt $x
srand $x
stat $x
state $q = $x
study $x
substr $x, 0, 1
substr $x, 0, 1, 'z'
tied $x
times
uc $x
ucfirst $x
umask
undef $x
unlink $x
unpack 'a', $x
unshift @a, $x
utime $x, $x, '/none/x'
values %h
values @a
vec $x, 0, 8
wantarray
CALLS

my %row;
for my $call (@call) {
    my $look = $call =~ /[\@%]a\b|\$a\[0/ ? '${ $was[0] }' : $call =~ /[%\@]h|\$h\{a/ ? '${ $was[1] }' : $call =~ /\$r/ ? '$r' : '$x';
    my $init = $call =~ /chomp/ ? '"5\n"' : 5;
    my $run  = sub ($body) {
        local ( $@, $!, $_ );
        no strict; no warnings;
        use feature qw(keyword_any keyword_all evalbytes); no warnings;
        return scalar eval "no strict; no warnings; use feature qw(keyword_any keyword_all);
            my \$x = $init; my \@a = (5); my \%h = (a => 5); my \$r = \\my \$in; my \@was = (\\\$a[0], \\\$h{a});
            my \$had = $look; $body; $look eq \$had ? 0 : 1";
    };
    # Writing to a read-only result dies, and it is then no variable of ours.
    my $writes = $run->("my \@got = ($call)");
    my $gives  = $run->("for ($call) { eval { \$_ = 'mark' } }");
    die "cannot run: $call" unless defined $writes && defined $gives;
    push $row{ $writes ? 'writes' : $gives ? 'gives' : 'new' }->@*, $call;
}
# A write hides whether the variable is given too, so ask those in another way.
my %both = map { $_ => 1 } grep {
    my $c = $_;
    no strict; no warnings;
    ( eval "no strict; no warnings; my \$x = 5; my \$same; for ($c) { \$same ||= \\\$_ == \\\$x } \$same" ) // 0;
} $row{writes}->@*;

say "=== gives the variable itself ===";
say "  $_" for $row{gives}->@*, grep { $both{$_} } $row{writes}->@*;
say "\n=== writes the variable ===";
say "  $_" for $row{writes}->@*;
say "\n=== gives a new value, and writes nothing ===";
say "  $_" for $row{new}->@*;

say "\n=== documented functions that this script does not call ===";
my $called = join "\n", @call;
my @not = grep { !/\W/ ? $called !~ /\b\Q$_\E\b/ : 0 } sort keys %Pod::Functions::Type;
my $line = ' ';
for (@not) { if ( length "$line $_" > 78 ) { say $line; $line = ' ' } $line .= " $_" }
say $line;
