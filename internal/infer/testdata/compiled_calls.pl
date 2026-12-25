# ABOUTME: Records calls of builtins and of subs with a prototype that perl compiles, one for each way to write the arguments.
# ABOUTME: TestNoRefusalOfCompiledCalls holds AnalyzeNode to no call_arity and no ref_scalar_slot on compiled_calls.txt.

use v5.36;
use IPC::Open3;

# Usage: compiled_calls.pl builtin_arity.txt > compiled_calls.txt
#
# Every form below is tried with every builtin and every prototype listed. Of the calls perl 5.42.0 compiles, the first is
# kept for each form and each verdict on plain arguments: the builtin's line of builtin_arity.txt, and for a prototype
# the counts of `$x` perl compiles it with. An output line is a source.
die "perl 5.42.0 only, not $]\n" unless $] == 5.042;

my @builtins = qw(
    atan2 link rename crypt index rindex pipe symlink truncate chdir lc uc length ord chr hex oct abs int sqrt localtime
    gmtime sleep rmdir readlink chroot ref quotemeta binmode seek opendir mkdir utime sprintf join pack unpack substr vec
    waitpid each keys values delete exists defined pop shift splice bless tie tied untie umask exit caller rand srand fileno
    eof close tell getc lock study pos select sysopen read sysread flock ioctl fcntl getppid times wait time wantarray fork
    socket bind connect listen accept shutdown msgrcv semop shmget setpgrp getpgrp getpriority setpriority getpwnam lstat
    stat alarm die reset local ucfirst lcfirst formline chop chomp undef return not prototype scalar eval do require fc);
my @lists = (
    '(1,2)', '(qw(a b))', ' qw(a b)', '((1,2))', '(my ($p,$q))', '(local ($p,$q))', '(@a)', '(@a[0,1])', '(%h)', '(f())',
    '(1,())', '(())', '()', '(1,2,)', '((1),(2))', '(+(1,2))', '(do{1,2})', '(1 ? (1,2) : 3)', '((1) x 2)', '(1..2)',
    '(\(@a))', '(<STDIN>)', '(@{[1,2]})', '((@a))', '(my @z)', '(1,2),3', ' 1, 2', ' $x', ' $x, $y', '($x,$y)',
    '($x,$y,$z)', '($x)', '(F,1)', '(F)', '(\*F,$x)', '($x => $y)', '(sort @a)', '(split //)', '((qw(a b))[0,1])',
    '(*F{IO})', '(STDIN)', '("$x",$y)', '(@$x)', '($x->@*)', '(@a,@b)', '(%$x,1)', '(our ($p,$q))', '(state $u)',
    '((1,2),3)', '((),1)', '{1}' );
my @protos = (
    '$', '$$', '$;$', '', '_', ';$', '&', '&@', '&;@', '*', '*;$', '\@', '\%', '\@\@', '\[$@%]', '\[$@%]$', '+', '++', '+$',
    '@', '%', '$@', '$_', '$$;$$', '\$', '\$;\$', '*@', '**', '\&', '$%', '\@;$', ' $ $ ', '$;', '&$', '&;$' );
my @calls = (
    '(1,2)', '(qw(a b))', ' qw(a b)', '((1,2))', '(my ($p,$q))', '(local ($p,$q))', '(@a)', '(%h)', '(g())', '(1,())',
    '(())', '()', '(1,2,)', '((1),(2))', '(+(1,2))', '(do{1,2})', '(1 ? (1,2) : 3)', ' 1, 2', ' $x, $y', '($x,$y,$z)',
    '($x)', '($x => $y)', '(F)', '(*F)', '(\@a)', '((1,2),3)', '((),1)', '', ' (1),2', ' {1} 2', ' {1}', ' sub {1}, 2',
    '(sub {1})', '(sub {1}, 2)', '(\&g)', '(\&g,1)', '($x or $y)', '(-1)', '(<F>)', '(@a[1,2])', '(new Foo (1), 2)',
    '(new Foo 1, 2)', '->[0]', '(g 1, 2)', '(print 1, 2)', '(print(1), 2)', '(return)', '(1)->x', ' =>', ' 1', ' $x',
    ' -1', ' + 1', ' <F>', ' [1]', ' {a=>1}', ' %h', ' &g', ' *F', ' /x/', ' ? 1 : 2', ' x 3', ' . 1', ' || 1', ' or 1',
    ' = 1', '(my $x)', '($$x, @$x)', '(STDIN, 1)', '(__PACKAGE__)' );

my %arity;
open my $table, '<', $ARGV[0] or die "$ARGV[0]: $!";
while (<$table>) {
    chomp;
    my ( $name, undef, $row ) = split /\t/;
    $arity{$name} = $row;
}
my %seen;
for my $name (@builtins) {
    my $row = $arity{$name} // $name;
    for my $form (@lists) {
        keep( "$row $form", "use feature qw(state fc); my (\@a, \%h, \$x, \$y, \$z, \@b); my \$r = $name$form;" );
    }
}
for my $proto (@protos) {
    my $row = join '', map { compiles( "sub f($proto) {1} my \$x; f(" . join( ', ', ('$x') x $_ ) . ');' ) ? 'y' : 'n' } 0 .. 5;
    keep( "sub $row $_", "sub g; sub f($proto) {1} my (\@a, \%h, \$x, \$y, \$z); f$_;" ) for @calls;
}

# keep prints $src where perl compiles it and no source of its kind is printed yet.
sub keep ( $kind, $src ) {
    say $src if !$seen{$kind} && compiles($src) && ++$seen{$kind};
}

# compiles is whether perl -c compiles $src.
sub compiles ($src) {
    my $pid = open3( my $in, my $out, undef, $^X, '-ce', $src );
    my @said = <$out>;
    waitpid $pid, 0;
    return $? == 0;
}
