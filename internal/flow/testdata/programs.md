<!-- ABOUTME: Perl programs with the types and the reports that the flow analysis has to give at their lines. -->
<!-- ABOUTME: programs_test.go reads them, one program to a heading, and counts those that come out right. -->

# Programs for the flow analysis

A comment in a program says what holds where it stands:

- `#: EXPR  TYPE`: the type of the expression.
- `#~ EXPR  TYPE`: the same, where a narrower type would be true but is not asked for.
- `#! EXPR  TYPE`: the line below needs the type, the expression never has it, and perl says nothing.
- `# certain: TEXT`: perl complains with this text each time it runs the line.
- `# possible: TEXT`: it complains in some runs only.

A `runs:` line has the arguments the program is run with, a bar between two runs. `Unseen.pm` is not read by the
analysis.

## a write replaces what its own name held

```perl
use v5.44;
my $x = 1;
#: $x  Int
$x = [];
#: $x  ArrayRef
```

## paths that meet are joined

runs: | 1

```perl
use v5.44;
my $x = 1;
if (@ARGV) { $x = [] }
#: $x  Int | ArrayRef
```

## an early return does not reach what follows

runs: | 1

```perl
use v5.44;
sub f {
    my $x = [];
    if (@ARGV) { $x = 1; return $x }
    #: $x  ArrayRef
    return 0;
}
f();
```

## a loop turn sees the turn before it

```perl
use v5.44;
my $x = 1;
for my $turn (1, 2) {
    #: $x  Int | ArrayRef
    $x = [];
}
```

## a loop may run no turn

runs: | 1

```perl
use v5.44;
my $x;
for my $n (@ARGV) { $x = $n }
#: $x  Undef | Str
```

## last leaves with what the turn wrote

runs: | 1

```perl
use v5.44;
my $x = 1;
while (1) {
    if (@ARGV) { $x = {}; last }
    $x = [];
    last;
}
#: $x  HashRef | ArrayRef
```

## redo goes back to the top with what the turn wrote

```perl
use v5.44;
my $x = 1;
my $again = 1;
for my $i (1) {
    #: $x  Int | ArrayRef
    if ($again) { $again = 0; $x = []; redo }
}
```

## defer runs on the way out

```perl
use v5.44;
no warnings 'experimental::defer';
use feature 'defer';
my $x = 1;
{ defer { $x = [] } }
#: $x  ArrayRef
```

## a list assignment reads before it writes

```perl
use v5.44;
my ($x, $y) = (1, []);
($x, $y) = ($y, $x);
#: $x  ArrayRef
#: $y  Int
```

## an eval that dies keeps what it wrote

runs: | 1

```perl
use v5.44;
my $x = 1;
eval { die "first\n" if @ARGV; $x = []; die "then\n" };
#: $x  Int | ArrayRef
```

## a return in an eval keeps what it wrote

```perl
use v5.44;
my $x = 1;
my $got = eval { $x = []; return {} };
#: $x  ArrayRef
#: $got  HashRef
```

## code after die is never reached

```perl
use v5.44;
my $x = 1;
eval {
    die "out\n";
    #: $x  None
};
#: $x  Int
```

## a variable read before its first write

```perl
use v5.44;
my $early = f();
my $x = 1;
sub f { return $x }
#~ $early  Undef | Int
```

## local gives the old value back however the scope is left

```perl
use v5.44;
our $g = 1;
eval {
    local $g = [];
    #: $g  ArrayRef
    die "out\n";
};
#~ $g  Int | ArrayRef
```

## a variable is read when its operator runs, not where it is written

```perl
use v5.44;
my $x = 1;
my ($first) = ($x, $x = []);
#: $first  ArrayRef
```

## a sub that calls itself is typed by its other arms

```perl
use v5.44;
sub depth ($n) { return $n <= 0 ? 0 : depth($n - 1) }
my $d = depth(3);
#: $d  Int
```

## two subs that call each other

runs: | 1

```perl
use v5.44;
sub even ($n) { return $n == 0 ? [] : odd($n - 1) }
sub odd  ($n) { return $n == 0 ? {} : even($n - 1) }
my $r = even(scalar @ARGV);
#: $r  ArrayRef | HashRef
```

## a call that never returns has no value

```perl
use v5.44;
sub stop { die "stop\n" }
my $x = 1;
eval {
    $x = stop();
    #: $x  None
};
#: $x  Int
```

## a parameter that is only returned is the join of the arguments

```perl
use v5.44;
sub f ($p) {
    #: $p  Int | ArrayRef
    return $p;
}
f(1);
f([]);
```

## a default is an argument too

```perl
use v5.44;
sub f ($p = []) {
    #: $p  Int | ArrayRef
}
f(1);
f();
```

## a sub that ends in an if gives its test

```perl
use v5.44;
sub f ($c) { if ($c) { [] } }
my ($no, $yes) = (scalar(f('')), scalar(f(1)));
#~ $no  Str | ArrayRef
#~ $yes  Str | ArrayRef
```

## a call gives a list by position, and a scalar by its own rule

```perl
use v5.44;
sub f { return (1, undef) }
my @r = f();
#: @r  List[Int, Undef]
my ($first) = f();
#: $first  Int
my $scalar = f();
#: $scalar  Undef
my ($p, $q, $past) = f();
#: $past  Undef
```

## an array returned in scalar context is its count

```perl
use v5.44;
sub f { my @a = ([], []); return @a }
my $n = f();
#: $n  Int
```

## lists of different lengths meet position by position

runs: | 1

```perl
use v5.44;
sub f { return @ARGV ? (1, []) : ({}) }
my ($p, $q) = f();
#: $p  Int | HashRef
#: $q  ArrayRef | Undef
```

## after a list of no fixed length nobody knows the position

runs: | 1

```perl
use v5.44;
sub f { return @ARGV ? 1 : () }
my ($p, $q) = (f(), []);
#: $p  Int | ArrayRef
#: $q  ArrayRef | Undef
```

## an unseen call may give anything one scalar holds

runs: int | undef | array | glob

```perl
use v5.44;
use Unseen;
my $x = Unseen::value();
#: $x  Scalar
```

## an unseen arm is not dropped from a join

runs: array

```perl
use v5.44;
use Unseen;
my $x = @ARGV ? Unseen::value() : 1;
#: $x  Scalar
```

## an unseen call may write its argument

runs: undef | array

```perl
use v5.44;
use Unseen;
my $x = 1;
Unseen::poke($x);
#: $x  Scalar
```

## an unseen call may write what a reference leads to

runs: undef | array

```perl
use v5.44;
use Unseen;
my $x = 1;
Unseen::poke_referent(\$x);
#: $x  Scalar
```

## an unseen call cannot write a variable it was never given

```perl
use v5.44;
use Unseen;
my $x = 1;
Unseen::poke(my $other);
#: $x  Int
```

## a write through a reference joins

runs: | 1

```perl
use v5.44;
my $x = 1;
if (@ARGV) { my $r = \$x; $$r = []; }
#: $x  Int | ArrayRef
```

## a reference taken later does not change what was read before it

```perl
use v5.44;
my $x = 1;
my $before = $x;
my $r = \$x;
$$r = [];
#: $before  Int
```

## a write through a foreach alias joins

runs: | 1

```perl
use v5.44;
my $x = 1;
if (@ARGV) { for my $e ($x) { $e = [] } }
#: $x  Int | ArrayRef
```

## a write through map joins

runs: | 1

```perl
use v5.44;
my $x = 1;
if (@ARGV) { my @l = map { $_ = [] } $x; }
#: $x  Int | ArrayRef
```

## a write through @_ joins

runs: | 1

```perl
use v5.44;
my $x = 1;
if (@ARGV) { sub set { $_[0] = [] } set($x); }
#: $x  Int | ArrayRef
```

## a write by a closure joins

runs: | 1

```perl
use v5.44;
my $x = 1;
if (@ARGV) { my $f = sub { $x = [] }; $f->(); }
#: $x  Int | ArrayRef
```

## grep gives the variables themselves

runs: | 1

```perl
use v5.44;
my $x = 1;
if (@ARGV) { $_ = [] for grep { 1 } $x }
#: $x  Int | ArrayRef
```

## a call that writes and then dies has written

```perl
use v5.44;
my $x = 1;
sub f { $x = []; die "out\n" }
eval { f() };
#~ $x  Int | ArrayRef
```

## another copy of a variable is not written by this name

```perl
use v5.44;
sub f ($r) {
    my $x = 1;
    if ($r) { $x = []; return $$r }
    return f(\$x);
}
my $got = f(undef);
#~ $got  Int | ArrayRef
```

## an earlier turn left another copy

```perl
use v5.44;
my ($old, @r);
for my $turn (1, 2) {
    my $x = 1;
    push @r, \$x;
    if (@r == 2) { $x = []; $old = ${ $r[0] } }
}
#~ $old  Undef | Int | ArrayRef
```

## a field belongs to each object

```perl
use v5.44;
use experimental 'class';
class Pair {
    field $x = 1;
    method get { return $x }
    method ask ($other) { $x = []; return $other->get }
}
my $got = Pair->new->ask(Pair->new);
#~ $got  Int | ArrayRef
```

## two package names for one variable

```perl
use v5.44;
our ($x, $y);
*x = \$y;
$x = 1;
$y = [];
my $got = $x;
#~ $got  Int | ArrayRef
```

## a method may write its invocant

```perl
use v5.44;
sub Self::become { $_[0] = {} }
my $o = bless [], 'Self';
#: $o  Blessed[Ref[Array]]
$o->become;
#~ $o  Blessed[Ref[Array]] | HashRef
```

## a truth test may write the object it tests

```perl
use v5.44;
package Test { use overload bool => sub { $_[0] = {}; 1 } }
my $o = bless [], 'Test';
if ($o) { }
#~ $o  Blessed[Ref[Array]] | HashRef
```

## looking inside undef makes a container

```perl
use v5.44;
my $x;
my $there = exists $x->{a}{b};
#: $x  HashRef
```

## bless is seen by every reference

```perl
use v5.44;
my $r = [];
my $q = $r;
bless $q, '0';
if (!ref $r) {
    #: $r  Blessed[Ref[Array]]
}
```

## an unseen call may keep a reference and write later

runs: array

```perl
use v5.44;
use Unseen;
my $x = 1;
my $r = Unseen::same(\$x);
$$r = [];
#: $x  Scalar
```

## a string eval may write any variable in its sight

runs: int | array

```perl
use v5.44;
my $x = 1;
my %code = (int => '$x = 2', array => '$x = []');
eval $code{$ARGV[0]};
#: $x  Scalar
```

## the code of s///e writes

runs: a | b

```perl
use v5.44;
my $x = 1;
(my $s = $ARGV[0]) =~ s/a/$x = []; 'b'/e;
#: $x  Int | ArrayRef
#~ $s  Str | Undef
```

## substr on the left writes a string

```perl
use v5.44;
my $x = 12;
substr($x, 0, 1) = 'z';
#: $x  Str
```

## chop writes

```perl
use v5.44;
my $x = 1;
chop $x;
#: $x  Str
```

## a signal handler may write between any two operations

runs: | 1

```perl
use v5.44;
my $x = 1;
$SIG{USR1} = sub { $x = [] };
kill USR1 => $$ if @ARGV;
#: $x  Int | ArrayRef
```

## DESTROY may write where a value is dropped

runs: | 1

```perl
use v5.44;
my $x = 1;
sub Gone::DESTROY { $x = [] }
my $o = bless {}, 'Gone';
undef $o if @ARGV;
#: $x  Int | ArrayRef
```

## an overloaded operator is a call

runs: | 1

```perl
use v5.44;
my $x = 1;
package Adds { use overload '+' => sub { $x = []; return {} } }
my $sum = (@ARGV ? 1 : bless [], 'Adds') + 1;
#: $x  Int | ArrayRef
#~ $sum  Int | Inf | HashRef
```

## reading a tied variable is a call

runs: | 1

```perl
use v5.44;
package Turns { sub TIESCALAR { bless [0] } sub FETCH { ($_[0][0]++ xor @ARGV) ? undef : 1 } }
tie my $t, 'Turns';
my $one = $t;
my $two = $t;
#: $one  Int | Undef
#: $two  Int | Undef
```

## looking at a variable through a reference does not write it

```perl
use v5.44;
use Data::Dumper;
my $x = 1;
my $kind = ref \$x;
#: $x  Int
#: $kind  Str
```

## defined removes undef, and only undef

runs: | 1

```perl
use v5.44;
my $x = @ARGV ? 1 : undef;
if (defined $x) {
    #: $x  Int
} else {
    #: $x  Undef
}
```

## or die proves its test for what follows

runs: | 1

```perl
use v5.44;
my $x = @ARGV ? [] : undef;
eval {
    defined $x or die "none\n";
    #: $x  ArrayRef
};
#: $x  ArrayRef | Undef
```

## a test narrows an element

runs: | 1

```perl
use v5.44;
my %h = (id => @ARGV ? 1 : undef);
if (defined $h{id}) {
    my $id = $h{id};
    #: $id  Int
}
my $copy = $h{id};
if (defined $copy) {
    #: $copy  Int
}
```

## a false value may be a string, a number or an object

runs: | 1 | 2 | 3

```perl
use v5.44;
package No { use overload bool => sub { 0 } }
my $x = (undef, 0, '', bless [], 'No')[@ARGV ? $ARGV[0] : 0];
if (!$x) {
    #: $x  Undef | Str | Blessed[Ref[Array]]
}
```

## ref false does not rule a glob out

runs: | 1 | 2 | 5

```perl
use v5.44;
my $x = ([], 1, *STDOUT)[$ARGV[0] // 0];
if (!ref $x) {
    #: $x  Undef | Int | Glob
}
```

## ref false does not rule an object out: a class may be named 0

runs: | 1

```perl
use v5.44;
my $x = @ARGV ? 1 : bless [], '0';
if (!ref $x) {
    #: $x  Int | Blessed[Ref[Array]]
}
```

## ref eq ARRAY does not prove an array: a class may be named ARRAY

runs: | 1

```perl
use v5.44;
my $x = @ARGV ? [] : bless {}, 'ARRAY';
if (ref $x eq 'ARRAY') {
    #: $x  ArrayRef | Blessed[Ref[Hash]]
}
use Scalar::Util 'reftype';
if (reftype($x) eq 'ARRAY') {
    #: $x  ArrayRef
}
```

## a true list assignment proves a count, not a defined value

runs: | 1

```perl
use v5.44;
sub f { return @ARGV ? (undef) : (1) }
if ((my ($x) = f())) {
    #: $x  Int | Undef
}
```

## a write after the test ends what it proved

```perl
use v5.44;
my $x = 1;
my $clear = sub { undef $x; 1 };
if (defined $x && $clear->()) {
    #~ $x  Int | Undef
}
```

## two variables from one call are not tied together

runs: | 1

```perl
use v5.44;
sub f ($ok) { return $ok ? (1, 2) : (undef, undef) }
my ($p, $q) = f(scalar @ARGV);
if (defined $p) {
    #: $p  Int
}
#: $q  Int | Undef
```

## an element never written is undef

runs: | 1

```perl
use v5.44;
my @a = (1);
my $e = $a[scalar @ARGV];
#: $e  Int | Undef
```

## an element read by a constant key keeps its own type

```perl
use v5.44;
my %h = (id => 1, tags => []);
my $id = $h{id};
#~ $id  Int | Undef
```

## two references to one array see each other write

runs: | 1

```perl
use v5.44;
my $r = [1];
my $q = $r;
if (@ARGV) { $q->[0] = {} }
my $e = $r->[0];
#: $e  Int | HashRef
```

## arithmetic on numbers may leave Num

runs: | 1e308 | NaN

```perl
use v5.44;
my $n = $ARGV[0] // 2;
my $product = $n * $n;
#: $product  Num | Inf | NaN
```

## integers may add up to no number

runs: | 1

```perl
use v5.44;
my $big = @ARGV ? 2 : 1e308;
my $sum = $big + $big;
#: $big  Int
#: $sum  Int | Inf
```

## undef on every path is certain

```perl
use v5.44;
my $x;
my $y = $x + 1;    # certain: Use of uninitialized value $x in addition
```

## undef on one path is possible

runs: | 1

```perl
use v5.44;
my $x;
$x = 1 if @ARGV;
my $y = $x + 1;    # possible: Use of uninitialized value $x in addition
```

## an error found through a sub that calls itself is certain

```perl
use v5.44;
sub depth ($n) { return $n <= 0 ? 0 : depth($n - 1) }
bless depth(3), 'Foo';    # certain: Can't bless non-reference value
```

## length of undef is undef

runs: | a

```perl
use v5.44;
my $x = @ARGV ? 'abc' : undef;
my $n = length $x;
#: $n  Int | Undef
```

## substr past the end is undef

runs: | a

```perl
use v5.44;
no warnings 'substr';
my $s = 'abc';
my $part = substr $s, @ARGV ? 1 : 9;
#: $part  Str | Undef
```

## ref of no reference is false

runs: | a

```perl
use v5.44;
my $x = @ARGV ? [] : 1;
my $kind = ref $x;
#: $kind  Str | False
```

## minus keeps a string a string

runs: | a

```perl
use v5.44;
my $x = @ARGV ? 'abc' : 5;
my $y = -$x;
#: $y  Str
```

## goto &f gives what f gives

```perl
use v5.44;
sub f { return [] }
sub g { goto &f }
my $v = g();
#: $v  ArrayRef
```

## shift moves the positions

```perl
use v5.44;
sub f { my $first = shift; my ($p) = @_; return $p }
my $got = f(1, []);
#: $got  ArrayRef
```

## a sub that uses @_ in the middle has no positions

```perl
use v5.44;
sub f { my $n = @_; my $p = shift; return $p }
my $got = f(1, []);
#~ $got  Int | ArrayRef | Undef
```

## a prototype may take a reference

```perl
use v5.44;
sub set :prototype(\$) { my ($r) = @_; $$r = [] }
my $x = 1;
set($x);
#~ $x  Int | ArrayRef
```

## an ampersand call passes @_ on

```perl
use v5.44;
sub set { $_[0] = [] }
sub g { my ($p) = @_; &set; return $p }
my $x = 1;
g($x);
#~ $x  Int | ArrayRef
```

## an operator may give the variable itself

```perl
use v5.44;
my ($p, $q, $r, $s) = (1, 1, 1, 1);
$_ = [] for ($p || 2), do { $q }, ($r = 1), ++$s;
#~ $p  Int | ArrayRef
#~ $q  Int | ArrayRef
#~ $r  Int | ArrayRef
#~ $s  Int | Inf | ArrayRef
```

## map gives copies

```perl
use v5.44;
my $x = 1;
$_ = [] for map { $x } 1;
#: $x  Int
```

## an assignment gives the variable and not its value

```perl
use v5.44;
my $x = 1;
my ($p) = (++$x, $x = []);
#~ $p  Int | Inf | ArrayRef
```

## a substitution without a match writes nothing

runs: | 1

```perl
use v5.44;
my $x = @ARGV ? [] : 'zzz';
$x =~ s/zzz//;
#: $x  ArrayRef | Str
```

## redo does not run the test

runs: | 1

```perl
use v5.44;
my ($x, $n) = (1, 0);
while (defined $x) {
    #: $x  Int | Undef
    if (!$n++ && @ARGV) { undef $x; redo }
    last;
}
```

## next runs the continue block

```perl
use v5.44;
my $x = 1;
for my $turn (1, 2) {
    #: $x  Int | ArrayRef
    next;
}
continue { $x = [] }
```

## code in a pattern may write

```perl
use v5.44;
my $x = 1;
my $q = qr/a(?{ $x = [] })/;
'a' =~ $q;
#~ $x  Int | ArrayRef
```

## perl calls a warn handler

```perl
use v5.44;
my $x = 1;
$SIG{__WARN__} = sub ($m) { $x = $m };
warn {};
#~ $x  Int | Str | HashRef
```

## a list assignment may die between its writes

```perl
use v5.44;
my $x = 1;
for my $c (1) { eval { ($x, $c) = ([], 2) } }
#~ $x  Int | ArrayRef
```

## an eval that fails gives undef

runs: | 1

```perl
use v5.44;
my $x = eval { die "out\n" if @ARGV; 1 };
#: $x  Int | Undef
```

## the last turn may lack a position

```perl
use v5.44;
for my ($p, $q) (1, 2, 3) {
    #: $p  Int
    #: $q  Int | Undef
}
```

## a write by index may leave holes

```perl
use v5.44;
my @a;
$a[1] = 1;
my ($first, $second) = @a;
#: $first  Undef
#: $second  Int
```

## a my that did not run keeps what it had

```perl
use v5.44;
sub d ($n) { my $v = 1 if $n; my $o = $v; $v = []; return $o }
d(0);
my $got = d(0);
#~ $got  Undef | Int | ArrayRef
```

## comparing references as numbers is an error perl does not report

```perl
use v5.44;
my $r = [];
#! $r  Num
my $same = $r == $r;
#~ $same  True | False
```

## a reference taken for a count is an error perl does not report

```perl
use v5.44;
sub user_count ($users) { return $users }
my $count = user_count({ ann => 1 });
#! $count  Num
my $many = $count > 10;
#~ $many  True | False
```

## comparing addresses that were asked for is no error

```perl
use v5.44;
use Scalar::Util 'refaddr';
my ($p, $q) = ([], {});
my ($at, $other) = (refaddr($p), refaddr($q));
#: $at  Int
my $same = $at == $other;
```

## arithmetic is taken member by member

runs: | 1

```perl
use v5.44;
my $x = @ARGV ? 1 : undef;
no warnings 'uninitialized';
my $sum = $x + 1;
#~ $sum  Int | Inf
```

## a field may be written by new and read by a method

runs: | 1

```perl
use v5.44;
use experimental 'class';
class Point { field $x :param :reader }
my $got = Point->new(x => @ARGV ? [] : 1)->x;
#: $got  Int | ArrayRef
```

## an overloaded dereference is a call

```perl
use v5.44;
package Looks { use overload '@{}' => sub { return [{}] }, fallback => 1 }
my $o = bless \my $inner, 'Looks';
my $got = $o->[0];
#~ $got  HashRef | Undef
```

## looking inside undef to read makes a container

```perl
use v5.44;
my $x;
my $there = $x->{a};
#: $x  HashRef
#: $there  Undef
```

## foreach over an undefined array makes one

```perl
use v5.44;
my $x;
for my $e (@$x) { }
#~ $x  ArrayRef | Undef
```

## an assignment to a choice writes either

runs: | 1

```perl
use v5.44;
my ($p, $q) = (1, 1);
(@ARGV ? $p : $q) = [];
#: $p  Int | ArrayRef
#: $q  Int | ArrayRef
```

## a list assignment in scalar context counts

```perl
use v5.44;
my $n = () = ('a', 'b');
#: $n  Int
```

## grep in scalar context counts

```perl
use v5.44;
my $n = grep { 1 } [], [];
#: $n  Int
```

## a reference to a foreach variable leads to the element

```perl
use v5.44;
my $x = 1;
my $r;
for my $e ($x) { $r = \$e }
$$r = [];
#~ $x  Int | ArrayRef
```

## a weak reference becomes undef

```perl
use v5.44;
use Scalar::Util 'weaken';
my $r = [];
my $w = $r;
weaken($w);
undef $r;
#~ $w  ArrayRef | Undef
```

## the test of a while over a handle is defined

```perl
use v5.44;
while (my $l = <DATA>) {
    #: $l  Str
}
__DATA__
0
```

## a write by one name reaches the other

```perl
use v5.44;
my $y = 1;
for my $e ($y) {
    if (defined $e) {
        $y = undef;
        #~ $e  Int | Undef
    }
}
```

## a builtin makes a new value

```perl
use v5.44;
my $x = [1];
for my $kind (ref $x) {
    #: $kind  Str
}
#: $x  ArrayRef
```

## unary plus is no arithmetic

```perl
use v5.44;
my $h = +{ a => 1 };
#: $h  HashRef
```

## unary plus gives the variable itself

```perl
use v5.44;
my $x = 1;
$_ = [] for +$x;
#~ $x  Int | ArrayRef
```

## writing through undef makes a scalar

```perl
use v5.44;
my $x;
$$x = 5;
#: $x  ScalarRef
```

## the first turn of do while is not tested

```perl
use v5.44;
my $x;
do {
    #: $x  Undef
} while (defined $x);
```

## a reference to an element makes the element

```perl
use v5.44;
my %h = (a => 1);
my $r = \$h{b};
my ($p, $q) = map { $_ } @h{qw(a b)};
#~ $q  Int | Undef
```

## foreach over a slice makes the elements

```perl
use v5.44;
my %h;
for my $e (@h{qw(a b)}) { }
my ($first) = values %h;
#: $first  Undef
```

## &&= makes the element where it writes nothing

```perl
use v5.44;
my %h;
$h{k} &&= 1;
my ($v) = values %h;
#: $v  Undef
```

## a conversion gets undef for its other operand

```perl
use v5.44;
package Name { use overload '""' => sub ($self, $other, $swap) { $main::got = $other; 'n' } }
our $got = 1;
my $text = 'a ' . bless [], 'Name';
#: $text  Str
#~ $got  Int | Undef
```

## a conversion is no result of the comparison

```perl
use v5.44;
package Name { use overload '""' => sub { 'a' }, fallback => 1 }
my $same = bless([], 'Name') eq 'b';
#~ $same  True | False
```

## a tied hash passes the key as it is

```perl
use v5.44;
package Keys { sub TIEHASH ($class, $n) { bless [$n] } sub FETCH ($self, $key) { return $key } }
tie my %h, 'Keys', 5;
my $got = $h{ [] };
#: $got  Scalar
```

## a field may be given by new of a class under it

```perl
use v5.44;
use experimental 'class';
class Base { field $x :param :reader }
class Under :isa(Base) { }
my $got = Under->new(x => [])->x;
#: $got  ArrayRef
```

## an append may write and then die

```perl
use v5.44;
my ($x, $u) = ([]);
eval { use warnings FATAL => 'all'; $x .= $u };
#~ $x  ArrayRef | Str
```

## every class has can

```perl
use v5.44;
package Has { sub m { } }
my $code = Has->can('m');
#~ $code  CodeRef | Undef | False
```

## a default by || may write the caller's object

```perl
use v5.44;
package Turns { use overload bool => sub { $_[0] = {}; 1 } }
sub f { my $p = shift || 1; return }
my $x = bless [], 'Turns';
f($x);
#~ $x  Blessed[Ref[Array]] | HashRef
```

## bits of undef are a string without the bitwise feature

```perl
use v5.44;
no feature 'bitwise';
no warnings;
my $bits = undef | undef;
#: $bits  Str
```

## a tied array is no array

```perl
use v5.44;
package Ties { sub TIEARRAY { bless [] } sub FETCHSIZE { 0 } }
use Scalar::Util 'reftype';
my $r = [];
tie @$r, 'Ties';
if (reftype($r) eq 'ARRAY') {
    #: $r  Ref
}
```

## a default drops the undef of an element

runs: | 1

```perl
use v5.44;
my %h = (id => @ARGV ? undef : []);
my $v = $h{id} // 0;
#: $v  ArrayRef | Int
```

## a default does not drop the undef of a tied variable

```perl
use v5.44;
package Once { sub TIESCALAR { bless [0] } sub FETCH { $_[0][0]++ ? undef : 1 } }
tie my $t, 'Once';
my $v = $t // 5;
#~ $v  Int | Undef
```

## counting up from undef gives a number

```perl
use v5.44;
my $n;
my $old = $n++;
#: $old  Int
#~ $n  Int | Inf
```

## a string may be a number, so nothing is certain

runs: 5 | a

```perl
use v5.44;
my $x = $ARGV[0];
my $y = $x + 1;    # possible: isn't numeric
```

## a list after => can add keys of its own

```perl
use v5.44;
sub param { my @v = ('x', 'role', 'admin'); return @v }
#! param()  List[Scalar]
my %user = (role => 'user', name => param());
#~ $user{role}  Str | Undef
```

## an empty list after => shifts what follows

```perl
use v5.44;
sub find { return }
#! find()  List[Scalar]
my %user = (name => find(), role => 'user', id => 1, 'x');
```

## an empty list before other arguments moves them

```perl
use v5.44;
sub find { return }
sub show { my ($found, $label) = @_; return $found }
#! find()  List[Scalar]
my $got = show(find(), 'label');
```

## an array before other arguments moves them

```perl
use v5.44;
my @pair = (1, 2);
sub show ($list, $label, $rest = undef) { return $label }
#! @pair  List[Scalar]
my $got = show(@pair, 'label');
```

## a list in scalar context keeps its last value

```perl
use v5.44;
sub pair { return ([], 5) }
#! pair()  List[Scalar]
my $first = pair();
#: $first  Int
```

## localtime after => gives nine values

```perl
use v5.44;
#! localtime(0)  List[Scalar]
my %h = (now => localtime(0), zone => 'UTC');
```

## a hash filled from a reference

```perl
use v5.44;
my %h = { a => 1 };    # certain: Reference found where even-sized list expected
```

## a hash filled from an odd list

```perl
use v5.44;
my %h = (1, 2, 3);    # certain: Odd number of elements in hash assignment
```

## a method called on undef

```perl
use v5.44;
my $o;
$o->name;    # certain: Can't call method "name" on an undefined value
```

## a method called on a lookup that may find nothing

runs: | 1

```perl
use v5.44;
package User { sub name { return 'ann' } }
sub find ($id) { return if !$id; return bless {}, 'User' }
my $user = find(scalar @ARGV);
#: $user  Undef | Blessed[Ref[Hash]]
my $name = $user->name;    # possible: Can't call method "name" on an undefined value
```

## a method called on a plain reference

```perl
use v5.44;
my $o = {};
$o->name;    # certain: Can't call method "name" on unblessed reference
```

## a method that no class has

```perl
use v5.44;
package Dog { sub new { return bless {}, 'Dog' } sub bark { return 1 } }
Dog->new->brak;    # certain: Can't locate object method "brak"
```

## a hash read as an array

```perl
use v5.44;
my $r = { a => 1 };
my $first = $r->[0];    # certain: Not an ARRAY reference
```

## a name read as an array

```perl
use v5.44;
my $r = 'names';
my @all = @$r;    # certain: Can't use string ("names") as an ARRAY ref
```

## undef read as an array

```perl
use v5.44;
my $r;
my @all = @$r;    # certain: Can't use an undefined value as an ARRAY reference
```

## too few arguments

```perl
use v5.44;
sub area ($w, $h) { return $w * $h }
area(3);    # certain: Too few arguments for subroutine
```

## a constructor given a name it does not know

```perl
use v5.44;
use experimental 'class';
class Point { field $x :param = 0; }
Point->new(y => 1);    # certain: Unrecognized parameters for "Point" constructor
```

## a reference as a hash key is no longer one

```perl
use v5.44;
my $r = [1, 2];
#! $r  Str
my %seen = ($r => 1);
my ($key) = keys %seen;
#~ $key  Str | Undef
```

## a reference printed as text

```perl
use v5.44;
my $r = [1, 2];
#! $r  Str
my $line = "total: $r";
```

## adding up rows and not their values

```perl
use v5.44;
my $total = 0;
for my $row ([1, 2], [3, 4]) {
    #! $row  Num
    $total += $row;
}
```

## a sub that was not called

```perl
use v5.44;
my $limit = sub { return 5 };
#! $limit  Num
my $over = $limit > 3;
```

## undef compared as a number

```perl
use v5.44;
my $x = 0;
my $same = $x == undef;    # certain: Use of uninitialized value in numeric eq
```

## text compared as a number

runs: ann | 5

```perl
use v5.44;
my $p = $ARGV[0];
my $same = $p == 5;    # possible: isn't numeric
```

## a number written as text is a number

```perl
use v5.44;
my $n = '3';
#: $n  Int
my $sum = $n + '4';
#~ $sum  Int | Inf
```

## words do not add up

```perl
use v5.44;
my $sum = 'hello' + 'world';    # certain: isn't numeric
```

## an element that nothing writes

```perl
use v5.44;
my %opt = (colour => 'red');
my $got = $opt{color};
#: $got  Undef
```

## a list that is one undef is true

```perl
use v5.44;
sub find { return undef }
my $taken = 'no';
if (my @found = find()) { $taken = [] }
#: $taken  ArrayRef
```

## an object whose text is a reference

```perl
use v5.44;
package Name { use overload '""' => sub ($self, @) { return [] } }
my $name = bless {}, 'Name';
my $given = Name->can('(""')->($name);
#! $given  Str
my $text = "$name";
#: $text  Str
```

## text with an object in it need not be text

```perl
use v5.44;
package Html { use overload '.' => sub ($self, @) { return [$self] } }
my $o = bless {}, 'Html';
my $line = "a $o";
#: $line  ArrayRef
```

## a comparison may give anything

```perl
use v5.44;
package Column { use overload '==' => sub ($self, $other, $swap) { return { is => $other } } }
my $o = bless [], 'Column';
my $where = $o == 5;
#: $where  HashRef
```

## adding to a copy calls the copy constructor

```perl
use v5.44;
my $x = 1;
package Count { use overload '=' => sub { $x = []; bless [] }, '+=' => sub ($self, @) { return $self } }
my $o = bless [], 'Count';
my $p = $o;
$p += 1;
#~ $x  Int | ArrayRef
```

## adding to an unseen value gives a number or an object

runs: int | object

```perl
use v5.44;
use Unseen;
my $n = Unseen::value();
my $sum = $n + 1;
#~ $sum  Num | Inf | NaN | Blessed[Ref]
```

## comparing an unseen value gives a truth, a number or an object

runs: int | object

```perl
use v5.44;
use Unseen;
my $n = Unseen::value();
my $same = $n == 7;
#~ $same  True | False | Int | Blessed[Ref]
```

## an operator does not replace an unseen operand

runs: int | object

```perl
use v5.44;
use Unseen;
my $n = Unseen::value();
my $sum = $n + 1;
$n = [];
#: $n  ArrayRef
```

## an unseen value may be of a class known to break the contract

runs: int | object

```perl
use v5.44;
use Unseen;
package Column { use overload '==' => sub ($self, @) { return { is => 7 } } }
my $n = Unseen::value();
my $same = $n == 7;
#~ $same  True | False | Int | Blessed[Ref] | HashRef
```

## an overload that breaks its operator's contract is an error perl does not report

```perl
use v5.44;
package Money { use overload '+' => sub { 'nope' } }
my $sum = bless({}, 'Money') + 1;
#! $sum  Num | Inf | NaN | Blessed[Ref]
#: $sum  Str
```

## what comes from outside is a string

runs: 41 | forty

```perl
use v5.44;
my $given = $ARGV[0] // '';
#: $given  Str
open my $in, '<', \"41\n";
my $line = <$in>;
#~ $line  Str | Undef
my $path = $ENV{PATH};
#~ $path  Str | Undef
```

## a method missing from an object's class runs its `AUTOLOAD`

```perl
use v5.44;
package A { sub m { 1 } }
package B { our $AUTOLOAD; sub new { bless {}, shift } sub AUTOLOAD { [] } }
my $v = B->new->m;
#: $v  ArrayRef
```

## a sub that is assigned while the program runs is not there before

```perl
use v5.44;
no strict 'refs';
no warnings 'once';
sub AUTOLOAD { [] }
my $before = f();
*f = sub { 1 };
#~ $before  Int | ArrayRef
```

## the block of `any` may write what it looks at

```perl
use v5.44;
use feature 'keyword_any';
no warnings 'experimental::keyword_any';
my $x = 1;
my $found = any { $_ = []; 1 } $x;
#~ $x  Int | ArrayRef
```

## a default with `//=` replaces an undef that was given

```perl
use v5.44;
sub f ($x //= []) { return $x }
my $v = f(undef);
#: $v  ArrayRef
```

## a signature does not stop a sub from writing its arguments

```perl
use v5.44;
no warnings 'experimental::args_array_with_signatures';
sub f ($p) { $_[0] = [] }
my $x = 1;
f($x);
#~ $x  Int | ArrayRef
```

## a class named by the caller is the class of the object

```perl
use v5.44;
package A { use overload '+' => sub { {} }; sub new { my $class = shift; return bless [], $class } }
my $sum = A->new + 1;
#: $sum  HashRef
```

## a glob can be called

```perl
use v5.44;
sub f { [] }
my $g = *f;
my $v = $g->();
#: $v  ArrayRef
```

## `import` need not exist, and a sub may be named by a string after `\&`

```perl
use v5.44;
sub f { 7 }
Foo->import;
my $name = 'f';
my $code = \&$name;
#: $code  CodeRef
```

## an argument that the sub cannot use is an error at the call

```perl
use v5.44;
sub addone { my ($m) = @_; return $m + 1 }
#! []  Num
my $sum = addone([]);
#~ $sum  Num | Inf | NaN
```

## a sub that tests with `ref` wants either kind

```perl
use v5.44;
sub first_of ($x) {
    #: $x  Int | ArrayRef
    if (ref $x) { return $x->[0] }
    return $x + 1;
}
first_of([5]);
first_of(4);
```

## a sub that tests with `defined` takes an undef

```perl
use v5.44;
sub next_id ($id) {
    #: $id  Undef | Int
    return 0 unless defined $id;
    return $id + 1;
}
next_id(undef);
next_id(1);
```

## an object keeps its class where a method is wanted

```perl
use v5.44;
package Square { sub new ($class, $side) { bless [$side], $class } sub area ($self) { return $self->[0] ** 2 } }
sub area_of ($shape) { return $shape->area }
my $area = area_of(Square->new(3));
#~ $area  Num | Inf | NaN
```

## a number that is also printed keeps its text

```perl
use v5.44;
sub both ($n) { my $next = $n + 1; return "$n" }
my $text = both('3.0');
die $text if $text ne '3.0';
#: $text  Str
```

## a method that is declared to write its argument does

```perl
use v5.44;
open my $in, '<', \'hello';
my $buffer = 1;
$in->read($buffer, 5);
#: $buffer  Str
```

## a call through a variable may write what it is given

```perl
use v5.44;
my $x = 1;
my $change = sub { $_[0] = [] };
#: $x  Int
$change->($x);
#~ $x  Int | ArrayRef
```

## a block in a call may write what `$_` stands for

```perl
use v5.44;
use List::Util 'first';
my $x = 1;
my $found = first { $_ = []; 1 } $x;
#~ $x  Int | ArrayRef
```

## an overload that only looks at its operands leaves them alone

```perl
use v5.44;
package Point { use overload '+' => sub { bless { n => $_[0]{n} + 1 } } }
my $x = 1;
my $sum = $x + 1;
$x = [];
#: $x  ArrayRef
```

## a method of a class that can be read writes only what it writes

```perl
use v5.44;
package Db { sub new { bless {}, shift } sub do ($self, $sql) { return length $sql } }
my $sql = 'select 1';
my $db = Db->new;
$db->do($sql);
#: $sql  Str
#: $db  Blessed[Ref[Hash]]
```

## a named sub may be given another name

```perl
use v5.44;
package Acc {
    sub setter { $_[1] = {}; 1 }
    for my $n (qw(name age)) { no strict 'refs'; *{"set_$n"} = \&setter }
}
my $x = 1;
#: $x  Int
Acc->set_name($x);
#~ $x  Int | HashRef
```

## a string that is used as a number and returned is still a string

```perl
use v5.44;
sub both ($n) { my $next = $n + 1; return $n }
my $r = both('3.0');
#: $r  Str
```

## uses that no one type fits want nothing, and the value is what it was

```perl
use v5.44;
sub count ($node, $seen) {
    #: $node  HashRef
    return 0 if $seen->{$node}++;
    my $n = 1;
    $n += count($_, $seen) for $node->{kids}->@*;
    return $n;
}
my $leaf = { kids => [] };
my $all = count({ kids => [$leaf, $leaf] }, {});
```

## an undef that is matched before it is tested is still an undef

```perl
use v5.44;
no warnings 'uninitialized';
sub f ($v) {
    my $m = $v =~ /x/;
    #: $v  Undef
    return defined $v ? 'd' : [];
}
my $got = f(undef);
#: $got  ArrayRef
```

## subs that call each other and want different things

```perl
use v5.44;
sub f ($x, $d) { return 0 unless $d; g($x, $d - 1); return $x + 1 }
sub g ($y, $d) { return 0 unless $d; f($y, $d - 1); return scalar @$y }
my $got = g([1], 1);
#: $got  Int
```

## a parameter that another sub writes first is not used before

```perl
use v5.44;
sub init ($r) { $$r = 5 }
sub f ($x) { init(\$x); return $x + 1 }
my $got = f([]);
#~ $got  Int | Inf
```

## infinity is a number to compare with

```perl
use v5.44;
my $min = 'inf';
my $less = 5 < $min;
#~ $less  True | False
```

## a string handed on to a sub that returns it is still a string

```perl
use v5.44;
sub both ($n) { my $next = $n + 1; return $n }
sub twice ($n) { return both($n) }
my $r = twice('3.0');
#: $r  Str
```

## a word that is negated in a sub is still a word

```perl
use v5.44;
sub neg ($n) { return -$n }
my $flag = neg('abc');
#: $flag  Str
```

## an overloaded operator is given the value itself

```perl
use v5.44;
package Second { use overload '+' => sub ($self, $other, @) { return $other } }
sub add ($n, $o) { return $n + $o }
my $got = add('3.0', bless [], 'Second');
#~ $got  Str | Blessed[Ref[Array]]
```

## a key of a tied hash is given as it is

```perl
use v5.44;
package Echo { sub TIEHASH { bless [] } sub FETCH ($self, $key) { return $key } }
tie my %h, 'Echo';
sub look ($k) { return $h{$k} }
my $got = look([]);
#: $got  Scalar
```

## an undef that perl makes an array of is no error

```perl
use v5.44;
sub add ($list, $v) { push @$list, $v; return $list }
my $list = add(undef, 3);
#: $list  ArrayRef
```

## false is no error in a string

```perl
use v5.44;
my $big = 1 > 3;
my $text = "flag: [$big]";
#: $text  Str
```

## a default in the next sub still sees an undef

```perl
use v5.44;
sub half { my $n = shift // 2.5; return $n * 2 }
sub outer { my ($k) = @_; return half($k) }
my $got = outer(undef);
#~ $got  Num | Inf | NaN
```

## an overload that perl makes another operator out of

```perl
use v5.44;
package C { our $seen; use overload '<=>' => sub ($self, $other, @) { $seen = $other; 0 } }
sub same ($n, $o) { return $n == $o }
my $is = same('3.0', bless [], 'C');
#~ $C::seen  Undef | Str | Blessed[Ref[Array]]
```

## a reference to a part of a string writes the string

```perl
use v5.44;
my $x = 5;
my $part = \substr($x, 0, 1);
$$part = 'zz';
#: $x  Str
```

## a sub that is given a part of a string writes the string

```perl
use v5.44;
sub w { $_[0] = 'ab' }
my $y = 5;
w(substr($y, 0, 1));
#: $y  Str
```

## a weak reference may go after it was tested

```perl
use v5.44;
use Scalar::Util 'weaken';
my $c = [];
my $o = $c;
weaken $o;
my $seen = 'none';
if (defined $o) {
    undef $c;
    #~ $o  Undef | ArrayRef
    $seen = 'gone' if !defined $o;
}
```

## text that reads as a number, and a word after a minus

```perl
use v5.44;
my $text = '1.50';
my $twice = $text * 2;
#~ $twice  Num | Inf | NaN
my %option = (-text => 'x');
#~ $option{-text}  Str | Undef
```

## an object made on both arms is one or the other

runs: | 1

```perl
use v5.44;
package Fake { sub new { return bless {}, shift } sub run { return 1 } }
package Real { sub new { return bless [], shift } sub run { return 'ok' } }
my $db;
if (@ARGV) { $db = Fake->new } else { $db = Real->new }
#: $db  Blessed[Ref[Hash]] | Blessed[Ref[Array]]
my $got = $db->run;
#: $db  Blessed[Ref[Hash]] | Blessed[Ref[Array]]
#: $got  Str
```

## a method that one of two classes does not have

runs: | 1

```perl
use v5.44;
package Fake { sub new { return bless {}, shift } }
package Real { sub new { return bless {}, shift } sub run { return 1 } }
my $db;
if (@ARGV) { $db = Fake->new } else { $db = Real->new }
$db->run;    # possible: Can't locate object method "run" via package "Fake"
```

## asking for a method first is no error

runs: | 1

```perl
use v5.44;
package Fake { sub new { return bless {}, shift } }
package Real { sub new { return bless [], shift } sub run { return 1 } }
my $db;
if (@ARGV) { $db = Fake->new } else { $db = Real->new }
if ($db->can('run')) {
    #: $db  Blessed[Ref[Array]]
    $db->run;
}
```

## a test still narrows a variable that methods are called on

```perl
use v5.44;
package Row { sub new { return bless {}, shift } sub name { return 'ann' } }
package Rows { sub new { return bless { left => 2 }, shift } sub next ($self) { return $self->{left}-- > 0 ? Row->new : undef } }
my $rows = Rows->new;
while (my $row = $rows->next) {
    #: $row  Blessed[Ref[Hash]]
    $row->name;
    #: $row  Blessed[Ref[Hash]]
}
```

## a method may keep the variable and write it later

```perl
use v5.44;
package Keeps { my $kept; sub new { return bless {}, shift } sub keep { $kept = \$_[1]; return } sub later { $$kept = []; return } }
my $k = Keeps->new;
my $x = 1;
#: $x  Int
$k->keep($x);
$x = 5;
$k->later;
#~ $x  Int | ArrayRef
```

## a method given one variable twice

```perl
use v5.44;
package Two { sub swap { $_[1] = []; my $seen = $_[2]; return $seen } }
my $x = 1;
my $got = Two->swap($x, $x);
#~ $got  Undef | Str | ArrayRef
```

## code that cannot be read may write what it is given

```perl
use v5.44;
use Unseen;
my $x = 1;
#: $x  Int
Unseen::poke($x);
#: $x  Scalar
```

## a declared sub called through a variable may lend what it is given

```perl
use v5.44;
use List::Util 'first';
my $f = \&first;
my $x = 1;
$f->(sub { $_ = []; 1 }, $x);
#~ $x  Int | ArrayRef
```

## weaken called through a variable

```perl
use v5.44;
use Scalar::Util 'weaken';
my $w = \&weaken;
my $c = [];
my $o = $c;
$w->($o);
if (defined $o) {
    undef $c;
    #~ $o  Undef | ArrayRef
}
```

## a file handle can print

```perl
use v5.44;
use IO::File;
open my $fh, '<', '/dev/null' or die;
my $seen = 'no';
if ($fh->can('print')) {
    #: $fh  GlobRef
    $seen = 'yes';
}
```

## two classes that inherit one constructor

```perl
use v5.44;
package Animal { sub new { my $class = shift; my %a = (size => 1, @_); return bless { %a }, $class } }
package Dog { our @ISA = 'Animal'; sub new ($class, @rest) { return $class->SUPER::new(@rest) } sub bark { return 'woof' } }
package Cat { our @ISA = 'Animal'; sub purr { return 1 } }
my $dog = Dog->new(name => 'rex');
my $cat = Cat->new;
my $bark = $dog->bark;
my $purr = $cat->purr;
#: $bark  Str
#: $purr  Int
```

## asking for a class first is no error

runs: | 1

```perl
use v5.44;
package Fake { sub new { return bless {}, shift } }
package Real { sub new { return bless [], shift } sub run { return 1 } }
my $db;
if (@ARGV) { $db = Fake->new } else { $db = Real->new }
if ($db isa Real) {
    #: $db  Blessed[Ref[Array]]
    $db->run;
}
$db->run if $db->isa('Real');
$db->run if ref $db eq 'Real';
my %h = (db => $db);
$h{db}->run if $h{db}->can('run');
```

## an accessor leaves its object alone, and writes its field

```perl
use v5.44;
package P { sub new { return bless { name => 1 }, shift } sub name { $_[0]{name} = $_[1] if @_ > 1; return $_[0]{name} } }
my $p = P->new;
$p->name([]);
#: $p  Blessed[Ref[Hash]]
sub get ($o) { return $o->{name} }
my $got = get($p);
#~ $got  Int | ArrayRef | Undef
```

## what a variable led to is still written after it was handed out

```perl
use v5.44;
package K { sub touch { $_[1]{seen}++; return } }
my $h = { n => 1 };
my $r = $h;
K->touch($h);
#: $h  HashRef
$h->{n} = [];
my $got = $r->{n};
#: $got  ArrayRef
```

## a reference that is blessed later was plain before

```perl
use v5.44;
package Plain { use overload '+' => sub { return [] } }
my $r = [];
my $n = $r + 1;
bless $r, 'Plain';
my $m = $r + 1;
#~ $n  Int | Inf | ArrayRef
#: $m  ArrayRef
```

## the names that ref gives a plain reference

```perl
use v5.44;
my $n = 1;
my $x = \$n;
my $kind = 'none';
if (ref $x eq 'SCALAR') {
    #: $x  ScalarRef
    $kind = 'scalar';
}
my $o = bless {}, 'Dog';
if ($o isa HASH) {
    #: $o  Blessed[Ref[Hash]]
    $kind = 'hash';
}
```

## where a test of the class fails

runs: | 1

```perl
use v5.44;
package Circle { sub new { return bless {}, shift } sub radius { return 1 } }
package Poly { sub new { return bless [], shift } sub points { return 3 } }
my $s;
if (@ARGV) { $s = Circle->new } else { $s = Poly->new }
if ($s isa Circle) { $s->radius }
else {
    #: $s  Blessed[Ref[Array]]
    $s->points;
}
```

## an accessor called as a function makes a container

```perl
use v5.44;
package P { sub name { return $_[0]{name} } }
my $u;
P::name($u);
#~ $u  Undef | HashRef
```

## a constructor that blesses what it is given

```perl
use v5.44;
package Animal { sub new { my ($class, $self) = @_; $self ||= {}; return bless $self, $class } }
package Dog { our @ISA = 'Animal'; sub bark { return 'woof' } sub kind { return 1 } }
package Cat { our @ISA = 'Animal'; sub kind { return 'cat' } }
my $d = Dog->new;
my $c = Cat->new($d);
my $kind = $d->kind;
#: $kind  Str
```

## one bless that runs twice on one object

```perl
use v5.44;
package Dog { sub kind { return [] } }
package Cat { sub kind { return {} } }
my $o = {};
my $dog;
for my $c (qw(Dog Cat)) { bless $o, $c; $dog = $o if ref $o eq 'Dog' }
my $kind = $dog->kind;
#~ $kind  ArrayRef | HashRef
```

## a call that is not given the variable keeps what a test proved

runs: 1

```perl
use v5.44;
package Db { sub new { return bless {}, shift } sub run { return 1 } }
sub hint ($text) { return length $text }
sub find ($n) { return $n ? Db->new : undef }
my $db = find(scalar @ARGV);
defined $db or die;
hint('ready');
#: $db  Blessed[Ref[Hash]]
$db->run;
```

## a test narrows a variable that a closure can write

```perl
use v5.44;
sub size ($s) { return length $s }
my $user = @ARGV ? undef : 'ann';
my $clear = sub { $user = undef; return };
if (defined $user) {
    #: $user  Str
    my $n = size('x');
    #: $user  Str
    $clear->();
    #~ $user  Str | Undef
    $user = 5;
    #: $user  Int
}
```

## a write through a reference ends what a test proved

```perl
use v5.44;
my $n = 5;
my $r = \$n;
if (defined $n) {
    $$r = undef;
    #~ $n  Int | Undef
    #: $$r  Undef
}
```

## a signal handler may write at any time

```perl
use v5.44;
our $g = 1;
$SIG{USR1} = sub { $g = undef };
if (defined $g) {
    kill USR1 => $$;
    #~ $g  Int | Undef
}
```

## a test narrows a field

runs: | 1

```perl
use v5.44;
use experimental 'class';
class User {
    field $name :param = undef;
    method loud {
        return 'nobody' if !defined $name;
        #: $name  Str
        return uc $name;
    }
}
my $got = User->new(@ARGV ? (name => 'ann') : ())->loud;
```

## an element is narrowed until a sub that may write it runs

```perl
use v5.44;
package User {
    sub new { return bless { name => 'ann', hits => 0 }, shift }
    sub hit { $_[0]{hits}++; return }
    sub forget { delete $_[0]{name}; return }
}
my $u = User->new;
if (defined $u->{name}) {
    #: $u->{name}  Str
    $u->hit;
    #: $u->{name}  Str
    $u->forget;
    #~ $u->{name}  Str | Undef
}
```

## an element with a key in a variable

```perl
use v5.44;
my %h = (a => 'x', b => undef);
my $k = 'a';
if (defined $h{$k}) {
    #: $h{$k}  Str
    $k = 'b';
    #~ $h{$k}  Str | Undef
}
```

## another container behind the same name

```perl
use v5.44;
my $self = { user => { name => 'ann' } };
sub other { $self->{user} = {}; return }
if (defined $self->{user}{name}) {
    #: $self->{user}{name}  Str
    other();
    #~ $self->{user}{name}  Str | Undef
}
```

## a write before the variable is given out is not seen by others

```perl
use v5.44;
use Unseen;
my $x = [];
my $y = Unseen::value('int');
#: $x  ArrayRef
Unseen::poke($x);
$x = 1;
#: $x  Int
my $z = Unseen::value('int');
#: $x  Scalar
```

## an operand that was tested may still be written before it is read

```perl
use v5.44;
my $x = 1;
my $clear = sub { $x = undef; return 5 };
my ($got) = ((defined $x ? $x : 0), $clear->());
#~ $got  Int | Undef
$x = 1;
my ($other) = (($x // 0), $clear->());
#~ $other  Int | Undef
```

## an operand that is a value cannot be written

```perl
use v5.44;
my $x = 'ann';
my $clear = sub { $x = undef; return 5 };
my ($got) = ("$x", $clear->());
#: $got  Str
```

## a test of an element holds for one turn of the loop

```perl
use v5.44;
my %h = (a => 1, b => undef);
for my $k ('a', 'b') {
    #: $h{$k}  Int | Undef
    if (defined $h{$k}) {
        #: $h{$k}  Int
    }
}
```

## a variable changed twice in one statement

```perl
use v5.44;
my $i = 1;
$i = [ $i++ ];
#~ $i  ArrayRef | Int | Inf
```

## an operand is picked before the path to it changes

```perl
use v5.44;
my $node = { value => 1, next => { value => [] } };
my $list = $node;
my ($value) = ($node->{value}, $node = $node->{next});
#~ $value  Int | Undef
```

## a package variable that a later operand hides

```perl
use v5.44;
our $g = 1;
my ($seen) = ($g, local $g = []);
#~ $seen  Undef | Int | ArrayRef
```

## an element that a later operand makes

```perl
use v5.44;
my %h;
my ($seen) = ($h{a}, $h{a} = 5);
#~ $seen  Undef | Int
```

## the targets of a list are picked before any is written

```perl
use v5.44;
my $r = { n => 1 };
my $old = $r;
($r, $r->{n}) = ({ n => 'x' }, []);
#~ $r->{n}  Str | Undef
#: $old->{n}  ArrayRef
```

## a state variable is given its value once

```perl
use v5.44;
sub config {
    state $c = undef;
    if (defined $c) {
        #: $c  HashRef
        return $c;
    }
    $c = {};
    return $c;
}
config();
my $got = config();
#: $got  HashRef
```

## a my that a BEGIN has written

```perl
use v5.44;
my $x;
BEGIN { $x = [] }
#~ $x  Undef | ArrayRef
```

## a closure over a foreach variable

```perl
use v5.44;
my @c;
for my $y ([]) { push @c, sub { return $y } }
my $got = $c[0]->();
#: $got  ArrayRef
```

## a name stands again for what it did before the block

```perl
use v5.44;
my @rows = ({ id => 7, cols => ['a'] });
for (@rows) {
    my @c = map { uc } $_->{cols}->@*;
    #: $_  HashRef
}
```

## an index from the end names another element after a push

```perl
use v5.44;
my @a = (1, []);
if (!ref $a[-2]) {
    #~ $a[-2]  Int | Undef
    push @a, 3;
    #~ $a[-2]  Int | ArrayRef | Undef
}
```

## an object as a key

```perl
use v5.44;
package Day { use overload '""' => sub { "day $_[0]{n}" } }
my $day = bless { n => 1 }, 'Day';
my %h;
$h{$day} = 5;
$day->{n} = 2;
#~ $h{$day}  Int | Undef
```

## a key that a match writes

```perl
use v5.44;
my %h = (a => 'x', b => undef);
'a' =~ /(.)/;
if (defined $h{$1}) {
    'b' =~ /(.)/;
    #~ $h{$1}  Str | Undef
}
```

## a die handler may write

```perl
use v5.44;
my $x = 1;
my $zero = 0;
local $SIG{__DIE__} = sub { $x = undef };
eval { my $y = 1 / $zero };
#~ $x  Int | Undef
```

## AUTOLOAD runs where there is no DESTROY

```perl
use v5.44;
my $x = 1;
package Auto { our $AUTOLOAD; sub AUTOLOAD { $x = undef; return } }
my $o = bless {}, 'Auto';
undef $o;
#~ $x  Int | Undef
```

## a read before the tie

```perl
use v5.44;
package Gives { sub TIESCALAR { bless [] } sub FETCH { return [] } }
sub fix { tie ${ $_[0] }, 'Gives'; return }
my $x = 1;
my $before = $x;
fix(\$x);
my $after = $x;
#~ $before  Int | ArrayRef
#~ $after  Int | ArrayRef
```

## an overload may write what is followed or measured

```perl
use v5.44;
package Out {
    use overload '@{}' => sub { $_[0] = {}; [1] }, '""' => sub { $_[0] = []; 'abc' };
}
my $o = bless {}, 'Out';
my @all = @$o;
#~ $o  Blessed[Ref[Hash]] | HashRef
my $p = bless {}, 'Out';
my $n = length $p;
#~ $p  Blessed[Ref[Hash]] | ArrayRef
```

## an overloaded count keeps the object

```perl
use v5.44;
package Count { use overload '++' => sub { $_[0]{n}++; return } }
my $o = bless { n => 1 }, 'Count';
++$o;
#: $o  Blessed[Ref[Hash]]
```

## an assignment hands its variable on

```perl
use v5.44;
my $r = \(my $x = 1);
$$r = [];
#~ $x  Int | ArrayRef
```

## a method named at run time

```perl
use v5.44;
my $x = 1;
package Clears { sub clear { $x = undef; return } }
my $o = bless {}, 'Clears';
my $name = 'clear';
if (defined $x) {
    $o->$name;
    #~ $x  Int | Undef
}
```

## a default class joins where the argument may be undef

```perl
use v5.44;
package Dog { sub kind { return [] } }
package Cat { sub kind { return {} } }
package main;
sub make { my $class = shift // 'Dog'; return bless {}, $class }
my @kind;
for my $c (undef, 'Cat') { push @kind, make($c)->kind }
my ($first, $second) = @kind;
#~ $first  ArrayRef | HashRef | Undef
#~ $second  ArrayRef | HashRef | Undef
```

## a method of UNIVERSAL

```perl
use v5.44;
sub UNIVERSAL::hello { return [] }
my $o = bless {}, 'Dog';
my $got = $o->hello;
#: $got  ArrayRef
```

## a copy of a reference makes the same path

```perl
use v5.44;
sub set ($self) {
    my $s = $self;
    $self->{n} = 5;
    $s->{n} = [];
    #: $self->{n}  ArrayRef
    return;
}
set({});
```

## two copies of what a match wrote are two keys

```perl
use v5.44;
my %rule;
'max 5' =~ /^(\w+)/;
my $name = $1;
'names a' =~ /^(\w+)/;
my $other = $1;
$rule{$name} = 5;
$rule{$other} = ['a'];
#~ $rule{$name}  Int | ArrayRef
```

## the right side of an assignment comes first

```perl
use v5.44;
our $depth = 1;
{
    local $depth = $depth;
    #: $depth  Int
}
my @a;
my $i = 0;
$a[$i] = $i++;
#~ $a[0]  Undef | Int
```

## a module that is declared says nothing of what is inside

```perl
use v5.44;
use JSON::PP;
my $data = decode_json('{"name":"ann"}');
my $name = $data->{name};
#: $name  Scalar
```

## a sub that may or may not be found

```perl
use v5.44;
package Btn { sub new { return bless {}, shift } sub handler { return [] } }
sub other { return 1 }
my $o = Btn->new;
my $cb = $o->can('handler') || \&other;
my $got = $cb->($o);
#~ $got  Int | ArrayRef
```

## a function named at run time or a default

```perl
use v5.44;
no strict 'refs';
sub cmd_go { return [] }
sub usage { return 1 }
my $c = 'go';
my $code = $c ? \&{"cmd_$c"} : \&usage;
my $got = $code->();
#: $got  Scalar
```

## a class without the method does not change what the others give

runs: | 1

```perl
use v5.44;
package Fake { sub new { return bless {}, shift } }
package Real { sub new { return bless {}, shift } sub run { return 1 } }
my $db = @ARGV ? Real->new : Fake->new;
my $got = eval { $db->run };
#: $got  Int | Undef
#: $db  Blessed[Ref[Hash]]
```

## a variable set in a sub that is called first

```perl
use v5.44;
package Db { sub new { return bless {}, shift } sub run { return 1 } }
my $dbh;
sub connect_db { $dbh = Db->new; return }
connect_db();
my $got = $dbh->run;
#: $got  Int
```

## a counter that is reset if it is tested

```perl
use v5.44;
my ($ok, $fails) = (1);
$fails = 0 if !$ok && ++$fails >= 3;
#~ $fails  Undef | Int | Inf
```

## two counts of which neither runs

runs: | 1 | 1 2

```perl
use v5.44;
my $n;
my ($c, $d) = @ARGV;
my $s = join '', ($c ? $n++ : '-'), ($d ? $n++ : '-');
#~ $n  Undef | Int | Inf
```

## constants are worked out first

```perl
use v5.44;
my $day = 60 * 60 * 24;
#: $day  Int
my $big = 10 ** 308;
#: $big  Int
my $third = 1 / 4;
#: $third  Num
```

## a key that was tested is the same key

runs: | 1

```perl
use v5.44;
my %h;
my $k = @ARGV ? 'a' : undef;
no warnings 'uninitialized';
$h{$k} = 'x';
if (defined $k) {
    #: $h{$k}  Str
}
```

## a value before the arguments may write one

```perl
use v5.44;
my $x = 1;
our $w = sub { $x = []; return 1 };
sub opt { my %h = (d => $w->(), @_); return $h{a} }
my $got = opt(a => $x);
#~ $got  Undef | Str | Int | ArrayRef
```

## every class can import

```perl
use v5.44;
package Dog { sub bark { return 1 } }
my $seen = 1;
if (Dog->can('import')) { $seen = [] }
#~ $seen  Int | ArrayRef
```

## a list view of an object is another array each time

```perl
use v5.44;
package Queue {
    use overload '@{}' => sub { return [ $_[0]{items}->@* ] }, fallback => 1;
    sub new  { return bless { items => [7] }, shift }
    sub take { return shift $_[0]{items}->@* }
}
my $q = Queue->new;
if (defined $q->[0]) {
    $q->take;
    #~ $q->[0]  Int | Undef
}
```

## a write that is followed by a die in a sub

```perl
use v5.44;
my $x = 1;
my $f = sub { $x = []; die "out\n" };
eval { $f->() };
#~ $x  Int | ArrayRef
```

## a counter stays a count

```perl
use v5.44;
my $n = 0;
my $sum = 0;
my $all = 1;
for my $x (1, 2, 3) { $n++; $sum += $x; $all *= $x }
#~ $n    Int | Inf
#~ $sum  Int | Inf
#~ $all  Int | Inf | NaN
my $left = $sum - $n;
#~ $left  Int | Inf | NaN
```

## infinity less infinity

```perl
use v5.44;
my $big = 9 ** 9 ** 9;
#: $big  Inf
my $same = $big;
my $more = $big + 1;
#: $more  Inf
my $none = $big - $same;
#~ $none  Inf | NaN
```

## a copy of a named capture is a key of its own

```perl
use v5.44;
my %h;
'id=1' =~ /(?<n>\w+)=/;
my $k = $+{n};
'to=2' =~ /(?<n>\w+)=/;
my $j = $+{n};
$h{$k} = 5;
$h{$j} = [];
#~ $h{$k}  Int | ArrayRef
```

## a constant sub is its constant

```perl
use v5.44;
use constant DAY => 60 * 60 * 24;
use constant { NAME => 0, DEBUG => 0 };
my $two = DAY * 2;
#: $two  Int
my @self = ('ann', 1);
$self[NAME] = [];
#: $self[0]  ArrayRef
my $x = 1;
$x = [] if DEBUG;
#: $x  Int
```

## a truth that is worked out early

```perl
use v5.44;
my $done = !1;
#: $done  False
my $less = 1 < 2;
#: $less  True
my $order = 1 <=> 'nan';
#: $order  Undef
```

## what leads to an element may change unseen

```perl
use v5.44;
eval { die { code => 5 } };
my $got = 1;
if (!ref $@->{code}) {
    eval { die { code => [] } };
    $got = $@->{code};
}
#: $got  Scalar
```

## a constant called as a method

```perl
use v5.44;
package Shape { use constant KINDS => []; sub new { return bless {}, shift } }
my $got = Shape->new->KINDS;
#: $got  ArrayRef
```

## a method that a module makes

```perl
use v5.44;
package Point { use Class::Struct; struct(x => '$') }
my $p = Point->new(x => []);
#: $p  Scalar
my $after = 1;
#: $after  Int
```

## a value before the arguments that writes one

```perl
use v5.44;
my $new;
sub node { my %n = (id => ++$new, @_); return $n{parent} }
my $got = node(parent => $new);
#~ $got  Undef | Str | Int | Inf
```

## a default that writes a later argument

```perl
use v5.44;
my $x = 1;
sub second { my $p = shift // ($x = []); my $q = shift; return $q }
my $got = second(undef, $x);
#~ $got  Undef | Int | ArrayRef
```

## the variable that a change hands on has that change

runs: | 1

```perl
use v5.44;
my $c = @ARGV;
my $i;
my ($got) = (++$i, ($c ? ($i = undef) : 0));
#~ $got  Undef | Int | Inf
```

## the last turn of a loop with two variables

```perl
use v5.44;
my @subs;
for my ($p, $q) (1, 2, 3) { push @subs, sub { $q } }
my @got = map { $_->() } @subs;
my $last = pop @got;
#~ $last  Undef | Int
```

## a state that may be passed by

runs: | 1

```perl
use v5.44;
my $c = @ARGV;
sub f { state $v = 1 if $c; return $v }
my $got = f();
#: $got  Undef | Int
```

## an array remembers what a list put at each position

```perl
use v5.44;
sub f { return ( 1, undef ) }
my @y = f();
#: $y[0]  Int
#: $y[1]  Undef
#: $y[2]  Undef
unshift @y, 'abc';
#: $y[0]  Str
#: $y[1]  Int
```

## positions start after the scalars of a list assignment

```perl
use v5.44;
my ( $first, @rest ) = ( 1, [], 2 );
#: $rest[0]  ArrayRef
#: $rest[1]  Int
$rest[1] = 'abc';
#: $rest[0]  ArrayRef
```

## a list put into an array through a reference

```perl
use v5.44;
my $r = [ 1, 2 ];
@$r = ( 'abc', {} );
#: $r->[0]  Str
#: $r->[1]  HashRef
```

## another sub may write a position

```perl
use v5.44;
my @a = ( 1, 'abc' );
my $clear = sub { $a[0] = undef };
$clear->();
#~ $a[0]  Str | Undef
```

## positions that differ on two paths

runs: | 1

```perl
use v5.44;
my @a = ( 1, [] );
if (@ARGV) { @a = ('abc') }
#: $a[0]  Str
#: $a[1]  ArrayRef | Undef
```

## what an array assignment follows is picked after its right side

```perl
use v5.44;
my $old = [1];
my $r   = $old;
@$r = do { $r = []; ('abc') };
#: $old->[0]  Int
#: $r->[0]  Str
```

## the targets of a list assignment are picked after its right side

```perl
use v5.44;
my $old = { n => 1 };
my $t   = $old;
( $t->{n} ) = do { $t = { n => 2 }; 'abc' };
#~ $old->{n}  Int | Undef
#: $t->{n}  Str
```

## a write to an argument may die

```perl
use v5.44;
sub f {
    my $done = 0;
    eval { $_[0] = 5; $done = []; 1 };
    #: $done  Int | ArrayRef
    return;
}
f(1);
f( my $x );
```

## new runs the fields and then ADJUST

```perl
use v5.44;
use experimental 'class';
my $saw = 1;
class Point {
    ADJUST { $saw = 'abc' }
    field $x = do { $saw = []; 1 };
}
my $p = Point->new;
#~ $saw  Str | ArrayRef
```

## a field that is given runs no initialiser

```perl
use v5.44;
use experimental 'class';
my $saw = 1;
class Point { field $x :param = do { $saw = []; 1 }; }
my $p = Point->new( x => 2 );
#: $saw  Int
my $q = Point->new;
#~ $saw  Int | ArrayRef
```

## classes are looked through depth first

```perl
use v5.44;
package Top   { sub new { my $class = shift; return bless {}, $class } sub m { return 1 } }
package Left  { use parent -norequire, 'Top'; }
package Right { use parent -norequire, 'Top'; sub m { return [] } }
package Deep  { use parent -norequire, 'Left', 'Right'; }
package Wide  { use mro 'c3'; use parent -norequire, 'Left', 'Right'; }
package main;
my $deep = Deep->new->m;
#: $deep  Int
my $wide = Wide->new->m;
#: $wide  ArrayRef
```

## a sub without a body is no method

```perl
use v5.44;
package Lazy {
    sub m;
    our $AUTOLOAD;
    sub AUTOLOAD { return [] }
    sub DESTROY  { return }
}
package main;
my $got = Lazy->m;
#: $got  ArrayRef
```

## a my sub is no method

```perl
use v5.44;
package Hidden { my sub m { return 1 } sub new { return bless {}, shift } }
package main;
my $got = eval { Hidden->new->m };
#: $got  Undef
```

## use calls import

```perl
use v5.44;
my $level;
package Conf {
    BEGIN { $INC{'Conf.pm'} = 1 }
    sub import { my ( $class, $want ) = @_; $level = $want; return }
}
package main;
use Conf [];
#~ $level  ArrayRef | Undef
```

## a sub with nothing in it, or an arm

runs: 1 | 0

```perl
use v5.44;
sub nothing { }
my $none = nothing();
#: $none  Undef
sub arm ($n) { if ( $n > 0 ) { } }
my $got = arm( $ARGV[0] );
#: $got  False | Undef
```

## a declaration at the end is no last statement

```perl
use v5.44;
sub f { []; sub inner { return 1 } }
my $got = f();
#: $got  ArrayRef
```

## a sub that calls itself by __SUB__

```perl
use v5.44;
my $down = sub ($n) { return $n < 1 ? [] : __SUB__->( $n - 1 ) };
my $got = $down->(2);
#: $got  ArrayRef
```

## blessed tells an object from what is none

runs: | 1

```perl
use v5.44;
use Scalar::Util 'blessed';
my $x = @ARGV ? ( bless {}, 'Point' ) : [];
if ( defined blessed $x ) {
    #: $x  Blessed[Ref[Hash]]
}
else {
    #: $x  ArrayRef
}
```

## use integer gives an Int of anything

runs: 2.5 | inf

```perl
use v5.44;
my $n = $ARGV[0];
{
    use integer;
    my $sum = $n + 1;
    #: $sum  Int
    my $half = 5 / 2;
    #: $half  Int
}
my $sum = $n + 1;
#~ $sum  Num | Inf | NaN
```

## a constant key by whatever name is one place

```perl
use v5.44;
use constant NAME => 'a';
my %h = ( a => 1, b => [] );
my $look = sub {
    #~ $h{b}  ArrayRef | Undef
    #~ $h{a}  Int | Str | Undef
    return;
};
$h{ +NAME } = 'abc';
$h{ 'c' . 'd' } = {};
$look->();
```

## code that a constant leaves out is no part of the program

```perl
use v5.44;
use constant DEBUG => 0;
package Point { sub new { return bless {}, shift } }
package main;
if (DEBUG) { eval $ARGV[0] }
my $got = eval { Point->new->area };
#: $got  Undef
```

## a method of a Scalar where all code is read

runs: | 1

```perl
use v5.44;
package Bad   { sub new { return bless {}, shift } sub code { return 1 } }
package Worse { sub new { return bless {}, shift } sub code { return [] } }
package main;
eval { die @ARGV ? Bad->new : Worse->new };
my $code = $@->code;
#: $code  Int | ArrayRef
```

## a sub has a result for each context

```perl
use v5.44;
sub f { return ( [], 5 ) }
f();
my $one = f();
#: $one  Int
my ($first) = f();
#: $first  ArrayRef
```

## a method that came back proves its object

runs: | 1

```perl
use v5.44;
package Db { sub new { return bless {}, shift } sub run { return 1 } }
package main;
my $db = @ARGV ? Db->new : undef;
eval {
    $db->run;
    #: $db  Blessed[Ref[Hash]]
    1;
};
#: $db  Blessed[Ref[Hash]] | Undef
```

## a dereference that came back proves its reference

runs: | 1

```perl
use v5.44;
my $r = @ARGV ? [1] : undef;
my $f = @ARGV ? sub { return 1 } : undef;
eval {
    my @copy = @$r;
    #: $r  ArrayRef
    $f->();
    #: $f  CodeRef
    1;
};
#: $r  ArrayRef | Undef
```

## a string is a number only if perl prints it so

```perl
use v5.44;
my $agent = '007';
#: $agent  Str
my $round = '3.0';
#: $round  Str
my $plain = '3';
#: $plain  Int
```

## a write to pos leaves the string alone

```perl
use v5.44;
my $n = 123;
pos($n) = 1;
#: $n  Int
```

## next::method follows the order of the object's class

```perl
use v5.44;
use mro;
package Top   { sub new { my $class = shift; return bless {}, $class } sub m { return 1 } }
package Left  { use parent -norequire, 'Top'; sub m { my $self = shift; return $self->next::method } }
package Right { use parent -norequire, 'Top'; sub m { return [] } }
package Both  { use parent -norequire, 'Left', 'Right'; }
package main;
my $got = Both->new->m;
#: $got  ArrayRef
```

## is_bool tells a boolean from a number

runs: | 1

```perl
use v5.44;
no warnings 'experimental::builtin';
use builtin 'is_bool';
my $x = @ARGV ? !!1 : 'abc';
if ( is_bool $x ) {
    #: $x  True
}
else {
    #: $x  Str
}
```

## while tests what readline gives for undef

```perl
use v5.44;
open my $in, '<', \"0" or die;
while ( my $line = readline $in ) {
    #: $line  Str
}
```

## two arguments may be one variable

```perl
use v5.44;
sub f {
    $_[0] = 1;
    $_[1] = [];
    #~ $_[0]  Int | ArrayRef | Undef
    return;
}
my $v;
f( $v, $v );
```

## two elements of a reference to the arguments may be one variable

```perl
use v5.44;
sub f {
    my $all = \@_;
    $all->[0] = 1;
    $all->[1] = [];
    #~ $all->[0]  Int | ArrayRef | Undef
    return;
}
my $v;
f( $v, $v );
```

## two refaliased elements may be one variable

```perl
use v5.44;
use feature 'refaliasing';
no warnings 'experimental::refaliasing';
my ( @a, %h, $x, $y );
\$a[0] = \$x;
\$a[1] = \$x;
$a[0] = 1;
$a[1] = [];
#~ $a[0]  Int | ArrayRef | Undef
\$h{a} = \$y;
\$h{b} = \$y;
$h{a} = 1;
$h{b} = [];
#~ $h{a}  Int | ArrayRef
```

## an index is a whole number

```perl
use v5.44;
my @a = ( 1, 2 );
$a[1.5] = [];
#: $a[1]  ArrayRef
#: $a[0]  Int
```

## a sub called as a method takes anything

runs: | 1

```perl
use v5.44;
my $m = sub { return 1 };
my $x = @ARGV ? [] : undef;
my $got = $x->$m;
#: $got  Int
#: $x  Undef | ArrayRef
```

## asking whether a sub is there proves nothing

```perl
use v5.44;
my $f;
my $is = defined &$f;    # certain: uninitialized
#: $f  Undef
#~ $is  True | False
```

## a constant found while the program is compiled

runs: | 1

```perl
use v5.44;
use constant MANY => scalar @ARGV;
my $x = 1;
if (MANY) { $x = [] }
#: $x  Int | ArrayRef
```

## an argument may be another argument

```perl
use v5.44;
sub f { $_[0] = []; my $got = $_[1]; return $got }
my $x = 1;
my $got = f( $x, $x );
#~ $got  ArrayRef | Int | Undef
```

## an element refaliased to another

```perl
use v5.44;
use experimental 'refaliasing';
my %h = ( a => 1, b => 2 );
\$h{a} = \$h{b};
$h{a} = [];
#~ $h{b}  ArrayRef | Int | Undef
```

## a function that perl always has

```perl
use v5.44;
my $n = 1;
my $s = 'abc';
eval { utf8::decode($s); $n = []; 1 };
#~ $n  ArrayRef | Int
```

## a method on a handle by its bareword

```perl
use v5.44;
my $n = 1;
eval { STDERR->autoflush(1); $n = []; 1 };
#~ $n  ArrayRef | Int
```

## a method of a Scalar that is a handle

runs: | 1

```perl
use v5.44;
package R { sub new { return bless {}, shift } sub fileno { return [] } }
package main;
eval { die @ARGV ? R->new : \*STDERR };
my $got = $@->fileno;
#~ $got  ArrayRef | Int | Undef
```

## a private method

```perl
use v5.44;
use experimental 'class';
class A { my method p { return [] } method q { return $self->&p } }
my $got = A->new->q;
#: $got  ArrayRef
```

## a constant test at the end of a sub

```perl
use v5.44;
use constant DEBUG => 0;
sub f { my $r = []; my $s = $r; if (DEBUG) { return 'abc' } }
my $got = f();
#: $got  Int
sub g { my $r = shift; my $s = $r; DEBUG && return 'abc' }
my $and = g( [] );
#: $and  Int
sub h { my $r = []; my $s = $r; }
my $without = h();
#: $without  ArrayRef
```

## a sub without a body hides the one above it

```perl
use v5.44;
package Top  { sub m { return 1 } our $AUTOLOAD; sub AUTOLOAD { return [] } sub DESTROY { return } }
package Lazy { use parent -norequire, 'Top'; sub m; }
package main;
my $got = Lazy->m;
#: $got  ArrayRef
```

## a sub without a body and no AUTOLOAD

```perl
use v5.44;
package Top  { sub m { return 1 } }
package Lazy { use parent -norequire, 'Top'; sub m; }
package main;
my $got = eval { Lazy->m };
#: $got  Undef
```

## SUPER follows the package it is written in

```perl
use v5.44;
package Top   { sub new { return bless {}, shift } sub m { return 1 } }
package Left  { use parent -norequire, 'Top'; }
package Right { use parent -norequire, 'Top'; sub m { return [] } }
package Both  { use mro 'c3'; use parent -norequire, 'Left', 'Right'; sub m { my $self = shift; return $self->SUPER::m } }
package Under { use parent -norequire, 'Both'; }
package main;
my $got = Under->new->m;
#: $got  ArrayRef
```

## asking whether a sub is there does not end the program

```perl
use v5.44;
my $f;
my $n = 1;
if ( !defined &$f ) { $n = [] }    # certain: uninitialized
#: $f  Undef
#~ $n  ArrayRef | Int
```

## a write to a variable of perl's own may die

```perl
use v5.44;
my $x = 1;
eval { $x = []; $1 = 'a'; $x = 3 };
#~ $x  ArrayRef | Int
```

## filling a hash may die

```perl
use v5.44;
use Hash::Util 'lock_keys';
my %h = ( a => 1 );
lock_keys(%h);
my $x = 1;
eval { $x = []; %h = ( z => 1 ); $x = 3 };
#~ $x  ArrayRef | Int
$x = 1;
eval { $x = []; $h{b} = 2; $x = 3 };
#~ $x  ArrayRef | Int
```

## use with a version calls VERSION

```perl
use v5.44;
my $level;
package Conf { BEGIN { $INC{'Conf.pm'} = 1 } sub VERSION { $level = []; return 1 } }
package main;
use Conf 1.0 ();
#~ $level  ArrayRef | Undef
```

## no calls unimport with the list

```perl
use v5.44;
my $level;
package Conf { BEGIN { $INC{'Conf.pm'} = 1 } sub unimport { my ( $class, $want ) = @_; $level = $want; return } }
package main;
no Conf [];
#~ $level  ArrayRef | Undef
```

## a sub that ends in a block with nothing in it

```perl
use v5.44;
sub f { my $r = []; my $s = $r; { ; } }
my $got = f();
#: $got  Undef
```

## reading an array gives its positions and leaves them alone

```perl
use v5.44;
sub f { return ( 1, undef ) }
my @y = f();
my ( $p, $q ) = @y;
#: $p  Int
#: $q  Undef
sub second { my ( $one, $two ) = @_; return $two }
my $two = second( 'abc', @y );
#: $two  Int
#: $y[0]  Int
#: $y[1]  Undef
```

## shift takes the first position and moves the others

```perl
use v5.44;
sub f { return ( 1, undef ) }
my @y = f();
my $first = shift @y;
#: $first  Int
#: $y[0]  Undef
my $r = [];
@$r = ( 'abc', [] );
my $mine = shift @$r;
#: $mine  Str
#: $r->[0]  ArrayRef
```

## push and pop work on the end

```perl
use v5.44;
my @s;
push @s, 1;
push @s, [];
my $top = pop @s;
#: $top  ArrayRef
unshift @s, 'abc';
my ( $p, $q, $past ) = @s;
#: $p  Str
#: $q  Int
#: $past  Undef
```

## a write by index to an array that is read as a list

```perl
use v5.44;
my @a = ( 1, 2 );
$a[1] = [];
$a[3] = 'abc';
my ( $p, $q, $hole, $s ) = @a;
#: $p  Int
#: $q  ArrayRef
#: $hole  Undef
#: $s  Str
```

## a pop when the length is not known

runs: | 1

```perl
use v5.44;
my @a = (1);
push @a, [] if @ARGV;
my $last = pop @a;
#: $last  Int | ArrayRef
my ($left) = @a;
#: $left  Int | Undef
```

## a queue in a loop

```perl
use v5.44;
my @todo = ( 1, 'abc' );
while (@todo) {
    my $next = shift @todo;
    #~ $next  Str | Undef
}
```

## another name that shifts the array

```perl
use v5.44;
my @a = ( 1, [] );
my $r = \@a;
shift @$r;
my ($p) = @a;
#~ $p  Int | ArrayRef | Undef
```

## a sub that shifts the array

```perl
use v5.44;
my @a = ( 1, [] );
sub next_of ($list) { return shift @$list }
my $got = next_of( \@a );
my ($p) = @a;
#~ $got  Int | ArrayRef | Undef
#~ $p  Int | ArrayRef | Undef
```

## an element that is picked before the array moves

```perl
use v5.44;
my @a = (1);
my ( $before, $gone ) = ( $a[0], shift @a );
#~ $before  Int | Undef
my @b = ( undef, 5, [] );
my $old = \$b[0];               # or perl warns that the element written below is gone
$b[0] //= shift @b;
#~ $b[0]  Int | Undef
#~ $b[1]  ArrayRef | Undef
```

## an element written after its array was read

```perl
use v5.44;
my @v = ( 1, 2 );
my ($first) = ( @v, $v[0] = [] );
#~ $first  Int | ArrayRef | Undef
```

## a write through the variable of a foreach

```perl
use v5.44;
my @v = ( 1, 2 );
$_ = 'abc' for @v;
my ($first) = @v;
#: $first  Str
```

## what makes an array forget its list

```perl
use v5.44;
my @a = ( 1, [] );
$#a = 0;
$#a = 1;
my ( $p, $q ) = @a;
#~ $q  Int | ArrayRef | Undef
our @g = ( 1, [] );
{ local @g = ('abc'); }
my ($back) = @g;
#~ $back  ArrayRef | Str | Undef
```

## a push writes the positions after the old ones

```perl
use v5.44;
my @a;
push @a, 5;
push @a, [];
#: $a[0]  Int
#: $a[1]  ArrayRef
#: $a[2]  Undef
```

## an element and its position are one

runs: | 1

```perl
use v5.44;
my @a = ( @ARGV ? 1 : undef, [] );
if ( defined $a[0] ) {
    my ($p) = @a;
    #: $p  Int
    my $q = shift @a;
    #: $q  Int
}
```

## a test shows how long an array is

runs: | 1

```perl
use v5.44;
my @a = (1);
push @a, [] if @ARGV;
if ( defined $a[1] ) {
    my $last = pop @a;
    #: $last  ArrayRef
}
else {
    my $last = pop @a;
    #: $last  Int
}
```

## a state array starts with what an earlier call left

```perl
use v5.44;
sub f { state @a; my ($p) = @a; push @a, []; return $p }
f();
my $got = f();
#~ $got  ArrayRef | Undef
sub config { state @list = (1); my ($first) = @list; $list[0] = []; return $first }
config();
my $again = config();
#~ $again  ArrayRef | Int | Undef
```

## the array of a closure starts with what others left

```perl
use v5.44;
my @a = (1);
my $read = sub { my ($p) = @a; return $p };
@a = ( [] );
my $got = $read->();
#~ $got  ArrayRef | Int | Undef
```

## `[...]` keeps a type to each position

```perl
use v5.44;
my $r = [ 1, undef ];
my ( $n, $u ) = @$r;
#: $n  Int
#: $u  Undef
#: $r->[0]  Int
push @$r, [];
my $last = pop @$r;
#: $last  ArrayRef
```

## an element that is wanted as a variable is made

```perl
use v5.44;
my @a = ('k');
for ( $a[1] ) { }
my ( $p, $q, $r ) = ( @a, [] );
#: $p  Str
#: $q  Undef
#: $r  ArrayRef
my @b = (1);
my $to = \$b[2];
my ( $x, $y, $z, $end ) = ( @b, [] );
#: $y  Undef
#: $z  Undef
#: $end  ArrayRef
```

## a builtin that writes makes the element first

```perl
use v5.44;
no warnings 'uninitialized';
my %h;
$h{n} =~ s/x/y/;
for my $v ( values %h ) {
    #~ $v  Str | Undef
}
```

## the end of a local element

```perl
use v5.44;
our @g = (1);
{ local $g[2] = 5; }
my ( $p, $q ) = ( @g, [] );
#~ $q  ArrayRef | Int | Undef
```

## an element by an index from the end

```perl
use v5.44;
my @a = ( 1, 2 );
$a[-1] = [];
my ( $p, $q, $r ) = @a;
#~ $p  ArrayRef | Int | Undef
#~ $r  ArrayRef | Int | Undef
```

## two values that trade places in a loop

runs: | 1

```perl
use v5.44;
my ( $z, %h );
my $r      = \%h;
my $is_new = !$r->{a};
$h{a} = [];
for my $i ( 0 .. scalar @ARGV ) {
    ( $r->{a}, $z ) = ( $z, $r->{a} );
}
#: $z  ArrayRef | Undef
```

## a list is not known until it is put there again

```perl
use v5.44;
sub more { push @{ $_[0] }, []; return }
my @a = (1);
more( \@a );
$a[0] = 'abc';
my ($p) = @a;
#~ $p  ArrayRef | Str | Undef
@a = (1);
my ($q) = @a;
#: $q  Int
```

## a foreach sees what is pushed while it runs

```perl
use v5.44;
my @t = (1);
for my $n (@t) {
    push @t, [] if @t < 3;
    #: $n  ArrayRef | Int
}
```

## a name before a fat comma need not be a key

```perl
use v5.44;
sub none { return }
my %h = ( k => none(), a => 'b', b => [], 'z' );
#~ $h{b}  ArrayRef | Str | Undef
my %g = ( k => 1, a => [] );
#~ $g{a}  ArrayRef | Undef
```

## the sub that a sort is given

```perl
use v5.44;
our $saw;
sub byp : prototype($$) { my ( $p, $q ) = @_; $saw = $p; return 0 }
my @s = sort byp [], [];
#~ $saw  ArrayRef | Undef
my $x = 1;
sub by_w { $x = []; return 0 }
my @t = sort by_w 1, 2;
#~ $x  ArrayRef | Str
my $code = sub { $x = 'abc'; return 0 };
@t = sort $code 1, 2;
#~ $x  ArrayRef | Str
```

## a sorted list has the types of what was sorted

```perl
use v5.44;
my @l = ( 3, 1 );
my ($x) = sort { $a <=> $b } @l;
#: $x  Int
my ($y) = reverse 1, 2;
#: $y  Int
```

## what the block of a reduce gave last time

```perl
use v5.44;
use List::Util 'reduce';
my $got = reduce { ref $a ? 'x' : [ $a, $b ] } 1, 2, 3;
#~ $got  ArrayRef | Str
```

## asking a scalar through undef makes it

```perl
use v5.44;
my ( $x, $n ) = ( undef, 1 );
eval { my $d = defined $$x; $n = []; 1 };
#: $x  ScalarRef
#: $n  ArrayRef
sub take { return }
my $y;
take($$y);
#: $y  ScalarRef
```

## the word Inf is text

```perl
use v5.44;
my $x = 'Inf';
#: $x  Str
$x++;
#: $x  Str
my $n = 9**9**9;
#: $n  Inf
```

## the arguments under a third name

```perl
use v5.44;
sub f { our @x; local *x = \@_; $x[0] = 1; $x[1] = []; my $g = $x[0]; return $g }
my $v;
my $got = f( $v, $v );
#~ $got  ArrayRef | Int | Undef
```

## a named parameter has what is given by its name

```perl
use v5.44;
no warnings 'experimental';
sub f ( $x, :$alpha, :$beta = 7 ) { return $alpha }
my $v = f( 1, beta => 'abc', alpha => [] );
#: $v  ArrayRef
sub g ( $x, :$alpha, :$beta = 7 ) { return $beta }
my $w = g( 1, alpha => [] );
#: $w  Int
```

## lists that builtins give

```perl
use v5.44;
my @a = ( 1, [], 'abc' );
my ( $s0, $s1 ) = @a[ 1, 0 ];
#: $s0  ArrayRef
#: $s1  Int
my $one = ( 7, [], 9 )[1];
#: $one  ArrayRef
my @e = ()[0];
my ( $none, $r ) = ( @e, [] );
#: $none  ArrayRef
my ( $x0, $x1, $x2 ) = ( 1, [] ) x 2;
#: $x1  ArrayRef
#: $x2  Int
my ($from) = 1 .. 3;
#~ $from  Int | Undef
```

## a sub that asks for its context

```perl
use v5.44;
sub names { my @r = ( [] ); return wantarray ? 'abc' : \@r }
my $x = names();
#: $x  ArrayRef
my ($y) = names();
#: $y  Str
sub early { if (wantarray) { return 1 } return [] }
my $z = early();
#: $z  ArrayRef
```

## looking inside an element makes it

```perl
use v5.44;
my @a = (1);
my $v = $a[2]{k};
my ( $p, $q, $r, $end ) = ( @a, 'z' );
#: $q  Undef
#: $r  HashRef
#: $end  Str
```

## a match gives what its groups found

runs: | 1

```perl
use v5.44;
my $line = @ARGV ? 'size=10' : '?';
my ( $name, $size ) = $line =~ /(\w+)=(\d+)/;
#: $name  Str | Undef
#: $size  Str | Undef
my @letter = $line =~ /[a-z]/g;
for my $one (@letter) {
    #: $one  Str
}
my ($is) = $line =~ /size/;
#: $is  Int | Undef
my $matches = $line =~ /(size)/;
#: $matches  True | False
```

## s///r gives a copy and writes nothing

```perl
use v5.44;
my $n    = 10;
my $text = $n =~ s/0/x/r;
#: $text  Str
#: $n  Int
my $more = $n =~ tr/0/9/r;
#: $more  Str
#: $n  Int
```

## an argument far along is not lost

```perl
use v5.44;
sub fourth { return $_[3] }
my $x = fourth( 1, 2, 3, [] );
#~ $x  Int | ArrayRef | Undef
sub hands_on { return &fourth }
my $y = hands_on( 1, 2, 3, [] );
#~ $y  Int | ArrayRef | Undef
```

## a field has what is given under its name

```perl
use v5.44;
use experimental 'class';
class Box {
    field $size :param :reader;
    field $name :param(called) :reader;
    field $twice :reader = $size;
}
my $box = Box->new( called => 'red', size => 1, size => [] );
my $size = $box->size;
#: $size  ArrayRef
my $name = $box->name;
#: $name  Str
my $twice = $box->twice;
#: $twice  ArrayRef
```

## the initialiser of a field stands in for what is not given

```perl
use v5.44;
use experimental 'class';
class Box {
    field $a :param(a) :reader = [];
    field $b :param(b) //= [];
    field $c :param(c) ||= [];
    method b { return $b }
    method c { return $c }
}
my $box = Box->new( a => undef, b => undef, c => 0 );
my $a1 = $box->a;
#: $a1  Undef
my $b1 = $box->b;
#: $b1  ArrayRef
my $c1 = $box->c;
#~ $c1  Int | ArrayRef
```

## the names given to new may not be known

runs: | size 2

```perl
use v5.44;
use experimental 'class';
class Box { field $size :param :reader = []; }
my $size = Box->new(@ARGV)->size;
#: $size  Str | ArrayRef
```

## a field is set before any ADJUST runs

```perl
use v5.44;
use experimental 'class';
class Box {
    my $seen;
    field $empty;
    ADJUST { $seen = $self->size }
    field $size :param;
    method size  { return $size }
    method seen  { return $seen }
    method empty { return $empty }
}
my $box = Box->new( size => 1 );
my $seen = $box->seen;
#~ $seen  Int | Undef
my $size = $box->size;
#: $size  Int
my $empty = $box->empty;
#: $empty  Undef
```

## an array or a hash may be a field

```perl
use v5.44;
use experimental 'class';
class Box {
    field @list = ( [] );
    field %named = ( a => {} );
    method first { return $list[0] }
    method named { return $named{a} }
}
my $box = Box->new;
my $first = $box->first;
#~ $first  ArrayRef | Undef
my $named = $box->named;
#~ $named  HashRef | Undef
```

## a sort that only compares makes no element

```perl
use v5.44;
my @a = (1);
{ no warnings 'uninitialized'; my @t = sort { $b <=> $a } $a[2], 3 }
my ( $p, $q ) = ( @a, [] );
#: $p  Int
#~ $q  ArrayRef | Undef
```

## an element is made through a choice

```perl
use v5.44;
my $t = 1;
my @a = (1);
for ( $t ? $a[2] : 0 ) { }
my ( $p, $q ) = ( @a, [] );
#~ $q  ArrayRef | Undef
my @b = (1);
for ( !$t || $b[2] ) { }
my ( $r, $s ) = ( @b, [] );
#~ $s  ArrayRef | Undef
my @c = (1);
for ( do { $c[2] } ) { }
my ( $u, $v ) = ( @c, [] );
#~ $v  ArrayRef | Undef
```

## an index from the end names another element once the array grows

```perl
use v5.44;
our @a;
sub fill { @a = ( 5, 6 ); return }
fill();
$a[-2] = [];
$a[3] = 'x';
my $got = $a[-2];
#~ $got  ArrayRef | Str | Undef
```

## a sub that pushes moves what an index from the end names

```perl
use v5.44;
our @a;
sub add { push @a, []; return }
@a = ( 1, 2, 3 );
splice @a, 0, 1;
$a[-2] = {};
$a[-1] = 5;
add();
my $got = $a[-2];
#~ $got  ArrayRef | HashRef | Int | Undef
```

## a sub that reads its argument may write the array by its name

```perl
use v5.44;
our @a = (1);
sub f { my ($x) = @_; @a = ( [] ); return }
@a = (1);
f( $a[0] );
my ($got) = @a;
#~ $got  ArrayRef | Int | Undef
```

## a new that dies leaves unset fields to DESTROY

```perl
use v5.44;
use experimental 'class';
my $seen;
class Box {
    field $size = 1;
    field $file = main::open_it();
    field $name = 'x';
    method DESTROY { $seen = [ $size, $name ] }
}
sub open_it { die "no\n" if !@ARGV; return 1 }
eval { Box->new };
my $size = $seen->[0];
my $name = $seen->[1];
#~ $name  Int | Str | Undef
```

## a sort by a sub of another package sets the callers a and b

```perl
use v5.44;
my $got = [];
package Other;
sub by { $got = $a; return 0 }
package main;
my @s = sort Other::by 1, 2;
#~ $got  Undef | ArrayRef
```

## a hash that is spread into another keeps the keys after it

```perl
use v5.44;
my %d = ( size => 1 );
my %h = ( %d, n => 3, list => [], u => undef );
my $n = $h{n};
#~ $n  Int | Undef
```

## a builtin without an operand tests the topic

```perl
use v5.44;
my $got = 0;
for ( undef, [] ) { next if !defined; $got = $_ }
#~ $got  ArrayRef | Int
```

## wantarray in an eval asks of the eval

```perl
use v5.44;
sub f { my $w = eval { wantarray ? 1 : [] }; return $w }
my ($got) = f();
#: $got  ArrayRef
sub g { my $w = do { wantarray ? 1 : [] }; return $w }
my ($other) = g();
#: $other  Int
```

## a pattern in a variable may have groups

```perl
use v5.44;
my $re = qr/(x)|y/;
my ($v) = 'y' =~ $re;
#~ $v  Str | Undef
my ( $first, $sep ) = split $re, 'ayb';
#~ $sep  Str | Undef
my ( $one, $two ) = split /(?<comma>,)|;/, 'a;b';
#~ $two  Str | Undef
```

## an empty pattern stands for the last one that matched

```perl
use v5.44;
my $is_there = 'y' =~ /(x)|y/;
my ($got) = 'y' =~ //;
#~ $got  Str | Undef
```

## a constant before an or leaves the element itself

```perl
use v5.44;
use constant DEBUG => 0;
my @a = (1);
for ( DEBUG || $a[1] ) { }
my ( $p, $q ) = ( @a, [] );
#~ $q  ArrayRef | Undef
```

## tied and lock make the element

```perl
use v5.44;
my @a = (1);
my $is_tied = tied $a[1];
my ( $p, $q ) = ( @a, [] );
#: $q  Undef
my @b = (1);
lock $b[1];
my ( $r, $s ) = ( @b, [] );
#: $s  Undef
```

## an array that a state variable refers to keeps what was put there

```perl
use v5.44;
sub f { state $r = [1]; my ($g) = @$r; $r->[0] = []; return $g }
my $first = f();
my $got   = f();
#~ $got  ArrayRef | Int | Undef
```

## the right side of an or may be a list

```perl
use v5.44;
my $f = @ARGV;
my @l = $f || ( 1, [] );
my ( $one, $two ) = @l;
#: $one  Int
#~ $two  ArrayRef | Undef
my ($count) = @ARGV || ( {}, 1 );
#~ $count  HashRef | Int
```

## a list after an or may make its elements

```perl
use v5.44;
my $f = @ARGV;
my @a = (1);
for ( $f || ( 0, $a[2] ) ) { }
my ( $p, $q ) = ( @a, [] );
#~ $q  ArrayRef | Undef
my @b = (1);
for ( !$f && ( $f ? 0 : $b[2] ) ) { }
my ( $r, $s ) = ( @b, [] );
#~ $s  ArrayRef | Undef
```

## wantarray in a sort block is undef

```perl
use v5.44;
use List::Util 'first';
my $in_sub;
sub by { $in_sub = wantarray // []; return $a <=> $b }
sub f { my $w = 0; my @s = sort { $w = wantarray ? 1 : []; $a <=> $b } 2, 1; return $w }
my ($got) = f();
#~ $got  ArrayRef | Int
sub g { my $w; my @s = sort { $w = wantarray; $a <=> $b } 2, 1; return $w }
my ($undef) = g();
#: $undef  Undef
sub h { my @s = sort by 2, 1; return 1 }
my ($one) = h();
#~ $in_sub  False | Undef
sub i { my $w = 0; my $x = first { $w = wantarray // []; 1 } 1; return $w }
my ($first) = i();
#~ $first  False | Int
sub j { my $w = 0; my @m = map { $w = wantarray ? [] : 1 } 1; return $w }
my ($map) = j();
#~ $map  ArrayRef | Int
sub k { my $w = 0; 'x' =~ /x(?{ $w = wantarray })/; return $w }
my ($code) = k();
#~ $code  False | Int
sub l { my $w = 0; my $s = 'x'; $s =~ s/x/$w = wantarray ? [] : 1/e; return $w }
my ($replaced) = l();
#~ $replaced  ArrayRef | Int
```

## an empty string is an empty pattern

```perl
use v5.44;
my $ok = 'x' =~ /(x)|y/;
my ($got) = 'x' =~ '';
#~ $got  Str | Undef
```

## a call written with & gives a list where a list is wanted

```perl
use v5.44;
sub f { return ( 1, [] ) }
my ( $x, $y ) = &f();
#: $x  Int
#: $y  ArrayRef
my $code = \&f;
my ( $p, $q ) = &$code();
#: $p  Int
#: $q  ArrayRef
my ( $r, $s ) = &{$code}();
#: $r  Int
#: $s  ArrayRef
my $last = &f();
#: $last  ArrayRef
```

## the code to call may stand in braces

```perl
use v5.44;
my $code = sub ($n) { return $n };
my $x = &{$code}(1);
#: $x  Int
my %by = ( one => sub { return [] } );
my $y = &{ $by{one} }(1);
#: $y  ArrayRef
```

## an escape in a string stands for another character

```perl
use v5.44;
my $tab = "\t" eq 't' ? 1 : [];
#: $tab  ArrayRef
my $hex = "\x41" eq 'x41' ? 1 : [];
#~ $hex  Int | ArrayRef
my $slash = "\\n" eq "\\\n" ? 1 : [];
#: $slash  ArrayRef
my $quote = 'it\'s' eq "it's" ? 1 : [];
#: $quote  Int
```

## a list may be repeated a number of times that is not known

runs: | 1

```perl
use v5.44;
my $many = @ARGV;
my @row = (0) x $many;
my $x = $row[0];
#: $x  Int | Undef
my @pair = ( 1, [] ) x ( $many + 2 );
my $y = $pair[1];
#~ $y  Int | ArrayRef | Undef
my @word = qw(a b) x 2;
my $z = $word[3];
#: $z  Str
```

## a function of perl may be called by its name alone

```perl
use v5.44;
my $n = wait;
#: $n  Int
my $next = $n + 1;
#~ $next  Int | Inf
my $line = __LINE__;
#: $line  Int
```

## a state array or hash is given its value on the first call only

```perl
use v5.44;
sub f { my $x = 1; state @s = ( $x = [] ); return $x }
my $first = f();
#~ $first  Int | ArrayRef
my $second = f();
#~ $second  Int | ArrayRef
sub g { my $x = 1; state %s = ( a => $x = [] ); return $x }
g();
my $again = g();
#~ $again  Int | ArrayRef
sub h { state %seen; my $had = $seen{a}; $seen{a} = []; return $had }
h();
my $had = h();
#~ $had  ArrayRef | Undef
```

## SUPER:: may find a method that cannot be read

runs: int | undef | array | glob

```perl
use v5.44;
use Unseen;
package Kid {
    our @ISA = 'Unseen';
    sub new { return bless {}, shift }
    sub value { my $self = shift; return $self->SUPER::value }
}
my $x = Kid->new->value;
#: $x  Scalar
```

## next::method may find a method that cannot be read

runs: int | undef | array | glob

```perl
use v5.44;
package Kid {
    use mro 'c3';
    use parent 'Unseen';
    sub new { return bless {}, shift }
    sub value { my $self = shift; return $self->next::method }
}
my $x = Kid->new->value;
#: $x  Scalar
```

## SUPER:: finds the AUTOLOAD of a class above

```perl
use v5.44;
package Base { sub AUTOLOAD { return 7 } sub DESTROY { } }
package Kid {
    use parent -norequire, 'Base';
    sub new { return bless {}, shift }
    sub m { my $self = shift; return $self->SUPER::m }
}
my $x = Kid->new->m;
#: $x  Int
```

## exit does not go on

runs: | 1

```perl
use v5.44;
my $x = [];
if (@ARGV) { $x = 1; exit }
#: $x  ArrayRef
if ( @ARGV > 1 ) { $x = 1; exit 2 }
#: $x  ArrayRef
```

## a tied hash gives what FETCH gives

```perl
use v5.44;
package Store {
    sub TIEHASH { return bless {}, shift }
    sub FETCH { my ( $self, $key ) = @_; return $self->{$key} }
    sub STORE { my ( $self, $key, $value ) = @_; $self->{$key} = [$value]; return }
}
tie my %h, 'Store';
$h{a} = 1;
my $x = $h{a};
#~ $x  Int | ArrayRef | Undef
```

## a write that may be to a tied variable may return

```perl
use v5.44;
package Refuses {
    sub TIEHASH { return bless {}, shift }
    sub FETCH { die "no\n" }
    sub STORE { die "no\n" }
}
tie my %tied, 'Refuses';
my %plain;
my $either = @ARGV ? \%tied : \%plain;
my $x = 1;
$either->{a} = 2;
$x = [];
my $got = $either->{a};
$x = [$x];
my $y = $x;
#: $y  ArrayRef
```

## a STORE that dies ends the path

runs: | 1

```perl
use v5.44;
package Refuses {
    sub TIEHASH { return bless {}, shift }
    sub FETCH { return 1 }
    sub STORE { die "no\n" }
}
tie my %h, 'Refuses';
my $x = 1;
eval { $h{a} = 2; $x = [] };
eval { my @l = ( $h{a}, 2 ); $h{a}++; $x = [] };
#: $x  Int
```

## print of a tied variable calls its FETCH

```perl
use v5.44;
my $x = 1;
package Tells {
    sub TIESCALAR { return bless [], shift }
    sub FETCH { $x = []; return '' }
}
tie my $t, 'Tells';
print $t;
#~ $x  Int | ArrayRef
```

## a tied variable that is passed on is not read

runs: | 1

```perl
use v5.44;
package Refuses {
    sub TIEHASH { return bless {}, shift }
    sub FETCH { die "no\n" }
    sub STORE { return }
}
tie my %h, 'Refuses';
sub fill { $_[0] = 2; return }
my ( $x, $y ) = ( 1, 1 );
fill( $h{a} );
$x = [];
for my $each ( $h{a} ) { $each = 2 }
$y = [];
#: $x  ArrayRef
#: $y  ArrayRef
```

## s/// that finds nothing calls no STORE

runs: | 1

```perl
use v5.44;
package Refuses {
    sub TIESCALAR { return bless [], shift }
    sub FETCH { return 1 }
    sub STORE { die "no\n" }
}
tie my $t, 'Refuses';
my $x = 1;
$t =~ s/a/b/;
chomp $t;
$x = [];
#: $x  ArrayRef
```

## a STORE may move the element that is written

runs: | 1

```perl
use v5.44;
my @kept = ( 1, 2 );
package Shifts {
    sub TIEARRAY { return bless [], shift }
    sub FETCH { return 1 }
    sub FETCHSIZE { return 2 }
    sub STORE { unshift @kept, []; return }
}
tie my @tied, 'Shifts';
my $to = @ARGV ? \@tied : \@kept;
$to->[0] = 'x';
$to->[0] = 'y';
my $first = $kept[0];
#~ $first  Str | ArrayRef | Undef
```

## a list after one that may end early

runs: | 1

```perl
use v5.44;
sub part { return if !@ARGV; my @more = map { {} } 1 .. $ARGV[0]; return ( [], @more ) }
my @l = ( part(), 'end' );
#: @l  List[ArrayRef | Str?, HashRef | Str...]
my $first = shift @l;
#~ $first  ArrayRef | Str | Undef
```

## an if in a do gives the variable

runs: | 1

```perl
use v5.44;
my @c = (1);
for ( do { if (@ARGV) { $c[0] } } ) { $_ = [] }
my $got = $c[0];
#: $got  ArrayRef | Int
```

## a class may have a number for a name

runs: | 1

```perl
use v5.44;
my $r = [];
my $q = $r;
bless $q, @ARGV ? '7' : '0';
#: $r  Blessed[Ref[Array]]
my $kind = 'true';
if ( !ref $r ) { $kind = undef }
#: $kind  Str | Undef
```

## a bless into a class that is not known

runs: A

```perl
use v5.44;
my $r = [];
my $q = $r;
bless $q, $ARGV[0];
#: $r  Blessed[Ref[Array]]
```

## an argument is written after a shift

```perl
use v5.44;
sub f { my $i = shift; $_[$i] = []; my $got = $_[0]; return $got }
my $x = 1;
my $got = f( 1, $x, $x );
#~ $got  ArrayRef | Int | Undef
```

## tr/// that finds nothing calls STORE

```perl
use v5.44;
my $x = 1;
package Tells {
    sub TIESCALAR { return bless [], shift }
    sub FETCH { return 1 }
    sub STORE { $x = []; return }
}
tie my $t, 'Tells';
$t =~ tr/a/b/;
#~ $x  ArrayRef | Int
```

## a catch has what the variables had where the body died

runs: | 1

```perl
use v5.44;
use feature 'try';
my $x = 1;
try { $x = []; die "no\n" if @ARGV; $x = 'a' }
catch ($e) {
    #: $x  ArrayRef
    #: $e  Scalar
}
#: $x  Str | ArrayRef
```

## a return in a try leaves the sub

runs: | 1

```perl
use v5.44;
use feature 'try';
sub f { die "no\n" if @ARGV; return }
sub g {
    try { f(); return [] }
    catch ($e) { return 1 }
    return 'never';
}
my $x = g();
#: $x  ArrayRef | Int
```

## a finally runs on both ways

runs: | 1

```perl
use v5.44;
use feature 'try';
no warnings 'experimental';
my ( $x, $seen ) = ( 1, 1 );
try { die "no\n" if @ARGV; $x = 'a' }
catch ($e) { $x = [] }
finally { $seen = $x; $x = {} }
#: $seen  Str | ArrayRef
#: $x  HashRef
```

## a goto back meets what comes before its label

```perl
use v5.44;
my ( $n, $x ) = ( 0, 1 );
AGAIN:
#: $x  Int | ArrayRef
if ( $n++ < 1 ) { $x = []; goto AGAIN }
#~ $x  Int | ArrayRef
```

## a goto forward passes what it jumps over

runs: | 1

```perl
use v5.44;
my $x = 1;
goto DONE if @ARGV;
$x = [];
DONE:
#: $x  Int | ArrayRef
```

## the step of a for (;;) comes after next and before the test

```perl
use v5.44;
my $x = 1;
for ( my $i = 0; $i < 3; $x = [], $i++ ) {
    #: $x  Int | ArrayRef
    next if $i;
    $x = 'a';
}
#~ $x  Int | ArrayRef
```

## a for (;;) without a test ends only by last

```perl
use v5.44;
my $x = 1;
for ( ;; ) { $x = []; last }
#: $x  ArrayRef
```

## last with a label leaves the outer loop

runs: | 1

```perl
use v5.44;
my $x = 1;
OUTER: while (1) {
    for my $turn ( 1, 2 ) { $x = []; last OUTER if @ARGV }
    $x = 'a';
    last;
}
#: $x  Str | ArrayRef
```

## an lvalue sub gives the variable

runs: | 1

```perl
use v5.44;
my ( $x, $y ) = ( 1, 1 );
sub pick :lvalue { $_[0] ? $x : $y }
pick( scalar @ARGV ) = [];
#: $x  Int | ArrayRef
#: $y  Int | ArrayRef
```

## vec writes a part of a string

```perl
use v5.44;
my $bits = '';
vec( $bits, 0, 8 ) = 65;
#: $bits  Str
my $n = vec( $bits, 0, 8 );
#: $n  Int
```

## nomethod stands for an operator that is not overloaded

```perl
use v5.44;
my $op = 1;
package Any { use overload nomethod => sub { $op = $_[3]; return [] } }
my $x = bless( {}, 'Any' ) + 1;
#: $x  ArrayRef
#~ $op  Str | Int
```

## the code in a format may write

```perl
use v5.44;
my $x = 1;
format STDOUT =
@<<<
do { $x = []; 'a' }
.
write;
#~ $x  Int | ArrayRef
```

## s///ee is a string eval

```perl
use v5.44;
my $x    = 1;
my $code = '$x = []';
my $s    = 'a';
$s =~ s/a/$code/ee;
#: $x  Scalar
#: $s  Str
```

## a pattern made at run time may run code

```perl
use v5.44;
use re 'eval';
my $x    = 1;
my $code = '(?{ $x = [] })';
my $ok   = 'a' =~ /$code/;
#: $x  Scalar
```

## a tied handle calls its class

```perl
use v5.44;
use feature 'bareword_filehandles';
my $got = 1;
package Handle {
    sub TIEHANDLE { return bless [], shift }
    sub PRINT { $got = $_[1]; return 1 }
    sub READLINE { return [] }
}
tie *IN, 'Handle';
print {*IN} {};
#~ $got  Int | HashRef
my $line = <IN>;
#~ $line  Str | Undef | ArrayRef
```

## a writer gives the field what it is passed

```perl
use v5.44;
use experimental 'class';
class Box { field $x :reader :writer = 1; }
my $box = Box->new;
$box->set_x( [] );
my $x = $box->x;
#~ $x  Int | ArrayRef
```

## a file that is run reaches package variables only

```perl
use v5.44;
our $x = 1;
my $y = 1;
my $given = do './there-is-no-such-file.pl';
#: $x  Scalar
#: $y  Int
#: $given  Scalar
```

## a loop variable whose place is tied by an earlier turn

```perl
use v5.44;
package Tied {
    sub TIESCALAR { return bless [], shift }
    sub FETCH { return 'text' }
    sub STORE { return }
}
my $s = 1;
for my $p ($s, $s) {
    $p = [];
    #: $p  Scalar
    tie $s, 'Tied';
}
```

## a group that one arm of a pattern has may be undef, and one that is not there always is

runs: h=3;w=4 | w=4;h=3 | x

```perl
use v5.44;
for my $line (@ARGV) {
    $line =~ m/h=([^;])|w=[^;]/;
    #: $1  Str | Undef
    #: $2  Undef
    my $area = $1 * 2;    # possible: Use of uninitialized value $1 in multiplication
    $area = $2 * 2;       # certain: Use of uninitialized value $2 in multiplication
}
```

## the arm on which it matched has every group that must take part

runs: w=3;h=4 | x

```perl
use v5.44;
for my $line (@ARGV) {
    $line =~ /w=(\d+);h=(\d+)/ or next;
    #: $1  Str
    #: $2  Str
    #: $3  Undef
}
```

## a match that failed leaves what was there

runs: | a

```perl
use v5.44;
my $text = $ARGV[0] // 'z';
'k' =~ /(k)/ or die;
if ( $text !~ /(a)(b)?/ ) {
    #: $1  Str
    #: $2  Undef
}
else {
    #: $1  Str
    #~ $2  Str | Undef
}
```

## a group that may be passed over may be undef

runs: ad | acd | abd | abde

```perl
use v5.44;
if ( $ARGV[0] =~ /^(a)(?:(b)|c)*(?:d(e)?)/ ) {
    #: $1  Str
    #: $2  Str | Undef
    #: $3  Str | Undef
}
```

## a bracket in a class or after a backslash is no group

runs: (x

```perl
use v5.44;
if ( $ARGV[0] =~ /[(]|\((y)/ ) {
    #~ $1  Str | Undef
    #: $2  Undef
}
```

## a block puts back what was there

```perl
use v5.44;
'k' =~ /(k)/ or die;
{ 'ab' =~ /(x)?(b)/ or die; }
#~ $1  Str | Undef
#~ $2  Str | Undef
#: $3  Undef
```

## an eval that dies puts back what was there

```perl
use v5.44;
eval { 'a' =~ /(a)/ or die; die "no\n" };
#~ $1  Str | Undef
```

## a sub has what its caller matched

```perl
use v5.44;
sub seen {
    #~ $1  Str | Undef
    'b' =~ /(b)(b)?/ or die;
    #: $1  Str
}
'a' =~ /(a)/ or die;
seen();
#: $1  Str
#: $2  Undef
```

## a test of a group holds until the next match

runs: ab | b

```perl
use v5.44;
if ( $ARGV[0] =~ /(a)?b/ ) {
    if ( defined $1 ) {
        #: $1  Str
        $ARGV[0] =~ /(c)?/;
        #~ $1  Str | Undef
    }
}
```

## a pattern in a variable is not known

runs: a

```perl
use v5.44;
my $re = qr/(a)/;
if ( $ARGV[0] =~ $re ) {
    #~ $1  Str | Undef
}
```

## a replacement sees what its pattern found

```perl
use v5.44;
my $text = 'aa';
my $new;
$text =~ s/(a)/$new = $1/e;
#~ $new  Str | Undef
$text =~ s/(a)(b)?/x/ or die;
#: $1  Str
```

## in list context a match gives its groups

runs: ab | b | c

```perl
use v5.44;
my ( $x, $y, $z ) = $ARGV[0] =~ /(a)?(b)/;
#: $x  Str | Undef
#: $y  Str | Undef
#: $z  Undef
```

## the arguments do not narrow a parameter that is only read as a number

```perl
use v5.44;
sub area ($w, $h) { return $w * $h }
my $n = area(2, 3);
#~ $n  Num | Inf | NaN
```

## the next turn of a loop sees what this one matched, and the code after it does not

```perl
use v5.44;
'ab' =~ /(a)(b)/ or die;
for my $turn (1, 2) {
    #: $2  Str | Undef
    'x' =~ /x/ or die;
}
#~ $2  Str | Undef
```

## a while after its statement has no block that puts the groups back

runs: 1234567 | 12

```perl
use v5.44;
my $n = $ARGV[0];
1 while $n =~ s/^(\d+)(\d{3})/$1,$2/;
#: $1  Str | Undef
```

## what the test of a do until matched stays, and what its block matched does not

```perl
use v5.44;
my @lines = ( 'x', 'n=5' );
my $line;
do { $line = shift @lines } until $line =~ /n=(\d)/;
#: $1  Str
'zz' =~ /z/ or die;
do { 'ab' =~ /(a)/ } until 1;
#~ $1  Str | Undef
```

## what the list of a foreach matched stays

```perl
use v5.44;
for my $part ( 'n=5' =~ /n=(\d)/ ) { }
#~ $1  Str | Undef
```

## a group that is to match no times is passed over

```perl
use v5.44;
'b' =~ /(a){0}b/ or die;
#~ $1  Str | Undef
```

## a verb may end the match before a group

```perl
use v5.44;
'ab' =~ /a(*ACCEPT)(b)/ or die;
#~ $1  Str | Undef
```

## a list that a match gives has all its groups, if it gave any

runs: h=2;w=3; | w=3 | h=5;w=

```perl
use v5.44;
for my $line (@ARGV) {
    my ( $h, $w ) = $line =~ /h=(\d+);w=(\d+)?/ or next;
    #: $h  Str
    #: $w  Str | Undef
}
```

## a match of many turns gives the first ones too

runs: a=1;b=2 | c

```perl
use v5.44;
for my $line (@ARGV) {
    my ( $key, $value, $next ) = $line =~ /(\w)=(\d)/g or next;
    #: $key  Str
    #: $value  Str
    #~ $next  Str | Undef
}
```

## looks_like_number leaves a Str that reads as a number a Str

runs: | 3.0 | abc

```perl
use v5.44;
use Scalar::Util 'looks_like_number';
my $x = $ARGV[0];
if ( looks_like_number($x) ) {
    #: $x  Str
    my $twice = $x * 2;
}
else {
    #: $x  Str | Undef
    my $twice = 1;
}
```

## looks_like_number tells what is no number at all

runs: 1 | 2 | 3 | 4

```perl
use v5.44;
use Scalar::Util 'looks_like_number';
my $which = $ARGV[0];
my $x = $which == 1 ? 7 : $which == 2 ? [] : $which == 3 ? undef : 1.5;
if ( looks_like_number($x) ) {
    #: $x  Num
    my $twice = $x * 2;
}
else {
    #: $x  ArrayRef | Undef
    my $twice = 1;
}
```

## a pattern that only a number matches proves the variable defined

runs: | 12 | ab

```perl
use v5.44;
my $x = $ARGV[0];
{
    no warnings 'uninitialized';
    if ( $x =~ /^[0-9]+$/ ) {
        #: $x  Str
        my $twice = $x * 2;
    }
}
```

## a sub that coerces its parameter itself takes whatever is passed

runs: | abc

```perl
use v5.44;
no warnings;
sub half ($v) {
    #: $v  Str | Undef
    my $n = 0 + $v;
    return $n / 2;
}
half( $ARGV[0] );
```

## a call that may run the same match again undoes the test of a group

```perl
use v5.44;
sub other { 'b' =~ /(a)|b/ or die; return 1 }
sub f ( $s, $deep ) {
    $s =~ /(a)|b/ or return 1;
    defined $1 or return 1;
    other();
    #: $1  Str
    f( 'b', 0 ) if $deep;
    #~ $1  Str | Undef
    return 1;
}
f( 'a', 1 );
```

## the same match may run again by way of another sub

```perl
use v5.44;
sub outer ( $s, $deep ) {
    $s =~ /(a)|b/ or return 1;
    defined $1 or return 1;
    between() if $deep;
    #~ $1  Str | Undef
    return 1;
}
sub between { return outer( 'b', 0 ) }
outer( 'a', 1 );
```

## a group that must take part is still a Str when the same match has run again

```perl
use v5.44;
sub must ( $s, $deep ) {
    $s =~ /(a|b)/ or return 1;
    must( 'b', 0 ) if $deep;
    #: $1  Str
    return 1;
}
must( 'a', 1 );
```

## a `when` that holds leaves the `given`, and one that does not goes on

runs: 1 | 2 | 3

```perl
use v5.10;
use strict;
no warnings 'deprecated', 'experimental';
my $x;
given ( $ARGV[0] ) {
    when (1) { $x = [] }
    #: $x  Undef
    when (2) { $x = {} }
    $x = 1;
    #: $x  Int
}
#: $x  ArrayRef | HashRef | Int
```

## what follows a `default` is reached by `continue` only

runs: 1 | 2

```perl
use v5.10;
use strict;
no warnings 'deprecated', 'experimental';
my $x = 1;
given ( $ARGV[0] ) {
    default {
        if ( $_ == 1 ) { $x = []; continue }
        $x = {};
    }
    #: $x  ArrayRef
    $x = 's';
}
#: $x  Str | HashRef
```

## `$_` in a `given` is another name for what it is given

```perl
use v5.10;
use strict;
no warnings 'deprecated', 'experimental';
$_ = 'out';
my $x = 1;
given ($x) {
    #: $_  Int
    $_ = [];
    #: $_  ArrayRef
}
#~ $x  Int | ArrayRef
```

## a `given` is given an array or a hash by reference

```perl
use v5.10;
use strict;
no warnings 'deprecated', 'experimental';
my @a = ( 1, 2 );
my %h = ( a => 1 );
given (@a) {
    #: $_  ArrayRef
    push @$_, 's';
}
given (%h) {
    #: $_  HashRef
}
given ( @a[ 0, 1 ] ) {
    #: $_  ArrayRef
}
given ( ( 's', 1 ) ) {
    #: $_  Int
}
#: $a[2]  Str | Undef
#~ $a[2]  Str | Int | Undef
```

## a `when` in a loop goes to its next turn

runs: | 1

```perl
use v5.10;
use strict;
no warnings 'deprecated', 'experimental';
my $x;
for ( 1, 2 ) {
    when (1) { $x = [] }
    #: $x  Undef | ArrayRef | Int
    $x = 1;
}
#: $x  ArrayRef | Int
my $y;
for (@ARGV) {
    default { $y = {} }
    $y = 's';
}
#: $y  Undef | HashRef
```

## a `when` leaves the loops in the `given` with it

```perl
use v5.10;
use strict;
no warnings 'deprecated', 'experimental';
my $x = 1;
given ( scalar @ARGV ) {
    for my $n ( 1, 2 ) {
        when (0) { $x = [] }
        $x = {};
    }
    $x = 's';
}
#: $x  ArrayRef | Str
```

## `next` and `last` leave the loop around a `given`

runs: 1 | 2 | 3

```perl
use v5.10;
use strict;
no warnings 'deprecated', 'experimental';
my $x = 1;
for my $n (1) {
    given ( $ARGV[0] ) {
        when (1) { $x = []; next }
        when (2) { $x = {}; last }
        $x = 's';
    }
    #: $x  Str
}
#: $x  ArrayRef | HashRef | Str
```

## `break` leaves the `given`

runs: | 1

```perl
use v5.10;
use strict;
no warnings 'deprecated', 'experimental';
my $x = 1;
given ( scalar @ARGV ) {
    if ($_) { $x = []; break }
    #: $x  Int
    $x = 's';
}
#: $x  ArrayRef | Str
```

## a `when` with a test of its own proves what the test does

runs: | 1

```perl
use v5.10;
use strict;
no warnings 'deprecated', 'experimental';
my $x = @ARGV ? [] : undef;
given ($x) {
    when ( defined $_ ) {
        #: $_  ArrayRef
    }
    #: $_  Undef
}
given ($x) {
    when ( !defined ) {
        #: $_  Undef
    }
    default {
        #: $_  ArrayRef
    }
}
```

## a `when` with a value matches `$_` with it and proves nothing of the value

runs: | 1

```perl
use v5.10;
use strict;
no warnings 'deprecated', 'experimental';
my $x = @ARGV ? [] : undef;
given (undef) {
    when ($x) {
        #~ $x  Undef | ArrayRef
    }
    default {
        #~ $x  Undef | ArrayRef
    }
}
```

## a `given` gives the value of the arm that runs

runs: 1 | 2 | 3

```perl
use v5.10;
use strict;
no warnings 'deprecated', 'experimental';
my $x = do {
    given ( $ARGV[0] ) {
        when (1) { [] }
        when (2) { {} }
    }
};
#: $x  ArrayRef | HashRef | Undef
sub f {
    given ( $_[0] ) {
        when (1) { return 1 }
        when (2) { break }
        default { 's' }
    }
}
my $y = f( $ARGV[0] );
#: $y  Int | Undef | Str
```

## a match with a sub calls it with the value, and gives what it gives

runs: | 1

```perl
use v5.10;
use strict;
no warnings 'deprecated', 'experimental';
my $seen;
my $x = 5 ~~ sub { $seen = $_[0]; [] };
#~ $seen  Undef | Int
#~ $x  ArrayRef | True | False
given ('s') {
    when ( sub { $seen = {}; @ARGV } ) {
        #~ $seen  Undef | Int | HashRef
    }
}
```

## a match with a pattern sets the groups

runs: b | c

```perl
use v5.10;
use strict;
no warnings 'deprecated', 'experimental';
my $re = qr/(b)/;
given ( $ARGV[0] ) {
    when (/(b)/) {
        #: $1  Str
    }
    when ($re) { }
    #~ $1  Str | Undef
}
```

## the last call in a `when` is asked for what the `given` is

```perl
use v5.10;
use strict;
no warnings 'deprecated', 'experimental';
sub asked { return wantarray ? [] : 's' }
sub f {
    given ( $_[0] ) {
        when (1) { asked() }
        return 1;
    }
}
my $x = f(1);
#: $x  Str | Int
my ($y) = f(1);
#~ $y  ArrayRef | Int | Undef
my $seen;
sub notes { $seen = wantarray ? [] : defined wantarray ? {} : 1 }
for ( 1, 2 ) {
    when (1) { notes() }
}
#: $seen  Undef | HashRef
```

## a `when` of a `given` that something follows is asked for what the sub is

```perl
use v5.10;
use strict;
no warnings 'deprecated', 'experimental';
my ( $last, $in, $loose, $made, $void );
sub kind { return wantarray ? [] : defined wantarray ? {} : 1 }
sub last_of {
    given ( $_[0] ) {
        when (1) { $last = kind(); kind() }
        default  { kind() }
    }
    return 5;
}
my $x = last_of(1);
#: $x  Int
sub note_it { $in = wantarray ? [] : defined wantarray ? {} : 1 }
sub f {
    my $k = shift;
    given ($k) {
        when (1) { note_it() }
        default  { note_it() }
    }
    return 5;
}
my $y = f(1);
#: $y  Int
#: $in  Undef | HashRef
sub in_loop { $loose = wantarray ? [] : defined wantarray ? {} : 1 }
sub g {
    for my $k (@_) {
        given ($k) {
            when (1) { in_loop() }
        }
    }
    return 5;
}
my ($z) = g(1);
#: $z  Int
sub early {
    for (@_) {
        when (1) { return [] }
        when (2) { 's' }
    }
    return 5;
}
my $e = early(1);
#: $e  ArrayRef | Int
#: $loose  Undef | ArrayRef
sub in_do { $made = wantarray ? [] : defined wantarray ? {} : 1 }
given (1) {
    my $r = do { when (1) { in_do() } };
}
#: $made  Undef | HashRef
sub at_file { $void = wantarray ? [] : defined wantarray ? {} : 1 }
given (1) {
    when (1) { at_file() }
}
#: $void  Undef | Int
```

## a match with a string or a number proves that there is a value

```perl
use v5.10;
use strict;
no warnings 'deprecated', 'experimental';
my $v = @ARGV ? undef : 'a';
if ( $v ~~ 'a' ) {
    #: $v  Str
}
else {
    #: $v  Undef | Str
}
if ( $v ~~ undef ) {
    #~ $v  Undef | Str
}
my %o = ( mode => $v );
given ( $o{mode} ) {
    when ('') { }
    when ('a') {
        #: $_  Str
    }
}
```

## a `when` that nothing is around dies once its block has run

```perl
use v5.10;
use strict;
no warnings 'deprecated', 'experimental';
my $x = 1;
$_ = 'a';
eval {
    when ('a') { $x = [] }
};
#: $x  Int | ArrayRef
my $y = 1;
eval { $y = 's' when 'a'; 1 };
#: $y  Int | Str
my $z = 1;
eval {
    default { $z = {} }
};
#: $z  Int | HashRef
```

## a `given` in a `do` that nobody has the value of is asked for what the sub is

```perl
use v5.10;
use strict;
no warnings 'deprecated', 'experimental';
my ( $loop, $if, $and, $plain, $eval, $file );
sub of_loop { $loop = wantarray ? [] : defined wantarray ? {} : 1 }
sub of_if { $if = wantarray ? [] : defined wantarray ? {} : 1 }
sub of_and { $and = wantarray ? [] : defined wantarray ? {} : 1 }
sub of_plain { $plain = wantarray ? [] : defined wantarray ? {} : 1 }
sub of_eval { $eval = wantarray ? [] : defined wantarray ? {} : 1 }
sub of_file { $file = wantarray ? [] : defined wantarray ? {} : 1 }
sub f {
    my $k = $_[0];
    my @q = @_;
    do { $k = shift @q; given ($k) { when (1) { of_loop() } } } while (@q);
    do { given ($k) { when (1) { of_if() } } } if $k;
    $k and do { given ($k) { when (1) { of_and() } } };
    do { given ($k) { when (1) { of_plain() } } };
    eval { given ($k) { when (1) { of_eval() } } };
    return 5;
}
my $x = f(1);
#: $x  Int
do { given (1) { when (1) { of_file() } } };
#: $loop  Undef | HashRef
#: $if  Undef | HashRef
#: $and  Undef | HashRef
#: $plain  Undef | HashRef
#: $eval  Undef | Int
#: $file  Undef | Int
```

## a module with a small first letter brings a method

```perl
use v5.44;
package Foo { use brings; }
my $got = Foo->meta;
#: $got  Scalar
my $after = 1;
#: $after  Int
```

## a module that `use if` loads brings a method

```perl
use v5.44;
package Foo { use if $^O ne 'none', 'brings'; }
my $got = Foo->meta;
#: $got  Scalar
my $after = 1;
#: $after  Int
```

## an import with the class after it brings a method

```perl
use v5.36;
require brings;
package Foo { import brings; }
my $got = Foo->meta;
#: $got  Scalar
my $after = 1;
#: $after  Int
```

## what a module brings is not AUTOLOAD's

```perl
use v5.44;
use brings;
sub AUTOLOAD { return 1 }
my $got = meta();
#: $got  Scalar
```

## a class whose parent a module gives it

```perl
use v5.44;
use brings ();
package Driver::DB { sub connect { my $made = shift->SUPER::connect or return; return $made } }
brings->parent(qw(Driver DB));
my $got = Driver::DB->connect;
#~ $got  Undef | Str | DualVar | Glob | Ref
my $after = 1;
#: $after  Int
```

## a glob that defined asks for by a name that is worked out may not be there

```perl
use v5.44;
no strict 'refs';
my ($name, $ref) = ('Nobody::a', \*STDOUT);
my $quoted = defined *{'Nobody::b'} ? 'there' : [];
#: $quoted  Str | ArrayRef
my $braced = defined(*{$name}) ? 'there' : [];
#: $braced  Str | ArrayRef
my $bare = defined *$name ? 'there' : [];
#: $bare  Str | ArrayRef
my $arrow = defined $name->** ? 'there' : [];
#: $arrow  Str | ArrayRef
my $or = defined *{"${name}::ISA"} || [];
#: $or  True | ArrayRef
my $chosen = defined(1 ? *{'Nobody::e'} : 1) ? 'there' : [];
#: $chosen  Str | ArrayRef
my $right = defined(1 && *{'Nobody::f'}) ? 'there' : [];
#: $right  Str | ArrayRef
my $nested = defined(0 || (1 ? *{'Nobody::g'} : 1)) ? 'there' : [];
#: $nested  Str | ArrayRef
my $written = defined *Nobody::c ? 'there' : [];
#: $written  Str
my $led = defined *$ref ? 'there' : [];
#: $led  Str
my $glob = *{'Nobody::d'};
#: $glob  Glob
```
