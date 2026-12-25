# ABOUTME: Records how many values perl 5.42.0 passes for one argument written each way: `&cnt(FORM)`.
# ABOUTME: Run as `perl flattened_args.pl > flattened_args.txt`; TestAmperCallCountsOneValue reads the result.
no strict;
sub cnt { scalar @_ }
our @a = (1, 2);
our %h = (a => 1, b => 2);
our $x = { a => 1, b => 2 };
our $l = [1, 2];
our $re = qr/(.)(.)/;
sub two { (1, 2) }
@ARGV = ($0);    # what <<>> reads
while (my $form = <DATA>) {
    chomp $form;
    my $n = eval "no strict; &cnt($form)";
    die "$form: $@" if $@;
    print "$n\t$form\n";
}
__DATA__
1
"a"
"a$x"
$x
$a[0]
$h{a}
$x->{a}
$$l[0]
$#a
$#$l
*STDIN
\$x
\@a
\&two
\my @m
[1, 2]
{ a => 1 }
sub { 1 }
-$x
!$x
not @a
$x . 1
1 + 2
@a . 1
"a" x 2
"ab" !~ /(.)(.)/
(my $t = "a") =~ s/a/b/
(my $u = "a") =~ tr/a/b/
$x ? 1 : 2
@a or 1
$n = @a
$n .= "a"
$n++
my $v
my $w = 1
(1)
undef
length("a")
scalar(@a)
lc "A"
shift @{[1, 2]}
@a
%h
@$l
@{$l}
%$x
$l->@*
@a[0, 1]
@h{"a", "b"}
%h{"a", "b"}
@$x{"a", "b"}
(1, 2)
()
(1, 2)[0, 1]
qw(a b)[0, 1]
qw(a b)
two()
&two
main->two
(\&two)->()
do { (1, 2) }
eval { (1, 2) }
eval "1, 2"
1 .. 2
(1, 2) x 2
qw(a b) x 2
"ab" =~ /(.)(.)/
"ab" =~ $re
"ab" =~ "(.)(.)"
$x ? @a : 1
$x && @a
my ($o, $p)
my @q
my @r = (1, 2)
my ($s, $z) = (1, 2)
local @a = (1, 2)
(my $d, my $e) = (1, 2)
\(@a)
\(1, 2)
\@a[0, 1]
\my ($f, $g)
map { $_ } @a
grep { $_ } @a
sort @a
reverse @a
keys %h
split //, "ab"
splice(@{[1, 2, 3]}, 0, 2)
delete @{{%h}}{"a", "b"}
glob("{a,b}")
<{a,b}>
<<>>
