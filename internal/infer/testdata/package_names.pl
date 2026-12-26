# ABOUTME: Records whether perl has a package Foo after each way to write its name, and a sub bar after each import list.
# ABOUTME: TestPackageAndImportNames holds AnalyzeNode's readings and errors to package_names.txt.

use v5.36;
use File::Temp qw(tempdir);

# Usage: package_names.pl > package_names.txt
#
# Each output line is the part, the word perl 5.42.0 reads, and the form, its line breaks written \n. In the part `new` the
# form stands before `new Foo (1)` with a sub new declared: object for Foo->new(1), call for new(Foo(1)). In the part
# `import` it stands before `print bar (1)`, and ZDynP exports each word it is given: call for bar(1), handle for bar.
die "perl 5.42.0 only, not $]\n" unless $] == 5.042;

my $dir = tempdir( CLEANUP => 1 );
open my $pm, '>', "$dir/ZDynP.pm" or die $!;
print $pm 'package ZDynP; sub import { shift; no strict "refs"; for my $n (@_) { *{"main::$n"} = sub { 1 } } } 1;';
close $pm or die $!;

my $part = '';
while ( my $form = <DATA> ) {
    chomp $form;
    if ( $form =~ /^\[(\w+)\]$/ ) { $part = $1; next }
    my $src = $form =~ s/\\n/\n/gr;
    $src = $part eq 'new' ? "sub new { 2 } $src my \$x = new Foo (1);" : "$src print bar (1);";
    open my $deparse, '-|', $^X, "-I$dir", '-MO=Deparse,-p', '-e', "no warnings; $src" or die $!;
    my $out = join '', <$deparse>;
    close $deparse or die "perl refuses: $src\n";
    my $reads =
        $part eq 'new'
      ? $out =~ /'Foo'->new\(1\)/ ? 'object' : $out =~ /new\(Foo\(1\)\)/ ? 'call' : die "neither: $src\n$out"
      : $out =~ /print\(bar\(1\)\)/ ? 'call' : $out =~ /print bar 1|print\(bar 1\)|print \{?bar\}? \(?1/ ? 'handle' : die "neither: $src\n$out";
    say "$part\t$reads\t$form";
}

__DATA__
[new]
select(Foo);
stat(Foo);
readline(Foo);
chdir(Foo);
truncate(Foo, 1);
select(Foo, undef, undef, 0);
open(my $f, ">&", Foo);
"@{[Foo::x()]}";
"@{[close(Foo)]}";
"${ Foo::x }";
"${\ Foo::x()}";
"@{ Foo::x() }";
"$x[Foo::x()]";
"$Foo'x";
"$h{Foo::x}";
"a $x Foo::y";
<$Foo::x>;
s/a/Foo::x()/e;
s/a/close(Foo)/e;
s'a'Foo::x()'e;
s'a'$Foo::x';
qr/(?{ Foo::x() })/;
m'(?{ $Foo::x })';
m'$Foo::x';
qr'$Foo::x';
qx'$Foo::x';
m/a # $Foo::x\n/x;
tr/$Foo::x/a/;
y/$Foo::x/a/;
use subs qw(Foo::x);
use vars ("\$Foo::x");
$_ = <<"E";\n$Foo::x\nE\n
$_ = <<E;\n@{[Foo::x()]}\nE\n
$_ = <<~E;\n  $Foo::x\n  E\n
$_ = <<'E';\n$Foo::x\nE\n
$_ = <<A . <<"B";\nx\nA\n$Foo::x\nB\n
"@{[ <<E ]}";\n$Foo::x\nE\n
$_ = <<E;\nx\nE\n'$Foo::x';
format X =\n@<\n$Foo::x\n.\n
Foo::x;
Foo::->x;
Foo::x->y;
Foo::Bar->new;
lc Foo::x;
sort Foo::x 1, 2;
bless [], Foo::;
use feature 'isa'; $x isa Foo::x;
BEGIN { *{"Foo::x"} = sub { 1 } }
"at $x[tell(Foo)]";
"$h{stat(Foo)}";
"$x[<Foo>]";
"@x{close(Foo)}";
"$#{ close(Foo) }";
"${\<Foo>}";
"$x->[0][tell(Foo)]";
"$^W[close(Foo)]";
"$^W->[close(Foo)]";
qr/$^W{close(Foo)}/;
"$\[close(Foo)]";
"$\{close(Foo)}";
"$ x[close(Foo)]";
s/x/$\[close(Foo)]/;
"\$\[close(Foo)]";
"$\[0]";
"$h{Foo}";
"\$x[tell(Foo)]";
m/$x[tell(Foo)]/;
s/$x[tell(Foo)]/1/;
`$x[tell(Foo)]`;
qq'$Foo::x';
qq'$x[Foo::x()]';
qx'$Foo::x';
s a@{[$Foo::x]}aba;
s a@{[Foo::x()]}aba;
qq z$Foo::xz;
q z$Foo::xz;
$_ = <<"E ";\n$Foo::x\nE \n
$_ = <<"E ";\nx\nE \n'$Foo::x';
[import]
use ZDynP 'bar';
use ZDynP ('bar');
use ZDynP (qw(bar));
use ZDynP q(bar);
use ZDynP qq(bar);
use ZDynP 'foo' => q(bar);
use ZDynP 'b'.'ar';
use ZDynP "b\x61r";
use ZDynP do { 'bar' };
use ZDynP map $_, 'bar';
my @l; BEGIN { @l = 'bar' } use ZDynP @l;
use ZDynP q(foo);
use ZDynP ();
BEGIN { require ZDynP; ZDynP->import(('bar')) }
BEGIN { require ZDynP; ZDynP->import(q(bar)) }
BEGIN { require ZDynP; import ZDynP 'bar' }
BEGIN { require ZDynP; import ZDynP ('bar') }
use if 1, 'ZDynP', q(bar);
