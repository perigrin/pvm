<!-- ABOUTME: The style of psc fmt, as pairs of a program before and after; TestStyle holds psc to each. -->
<!-- ABOUTME: Read it as the description of the style: one section for each rule, and one for each thing left alone. -->

# The style of `psc fmt`

Each section has a program before and after formatting. An "after" formats to itself. So that they can be seen, `→` is a
tab, and `·` a blank at the end of a line.

# Blocks

## Four columns to a level, no tabs

```perl before
sub total {
→my $sum = 0;
  for my $n (@_) {
→  $sum += $n;
  }
      return $sum;
}
```

```perl after
sub total {
    my $sum = 0;
    for my $n (@_) {
        $sum += $n;
    }
    return $sum;
}
```

## The brace stands on the line of its keyword

```perl before
sub first_line
{
    if ($x)
    {
        go();
    }
    my @new = map
    {
        $_ + 1;
    } @old;
}
```

```perl after
sub first_line {
    if ($x) {
        go();
    }
    my @new = map {
        $_ + 1;
    } @old;
}
```

## Below a condition of several lines, it stands on its own

```perl before
while ($line = next_line() and
       $line ne '') {
    go($line);
}
if (
    $x
) { stop(); }
```

```perl after
while ($line = next_line() and
    $line ne '')
{
    go($line);
}
if (
    $x
) { stop(); }
```

## A sub's brace follows its signature, however long that is

```perl before
use v5.36;
sub area (
  $width,
  $height = 1
)
{
    return $width * $height;
}
```

```perl after
use v5.36;
sub area (
    $width,
    $height = 1
) {
    return $width * $height;
}
```

## `else`, `elsif` and `continue` start a line

```perl before
if ($x) {
    go();
} elsif ($y) {
    stop();
} else {
    wait_here();
}
while ($x) {
    go();
} continue {
    $x--;
}
```

```perl after
if ($x) {
    go();
}
elsif ($y) {
    stop();
}
else {
    wait_here();
}
while ($x) {
    go();
}
continue {
    $x--;
}
```

## So do `catch` and `finally`

```perl before
use v5.40;
use experimental 'try';
try {
    go();
} catch ($e) {
    warn $e;
} finally {
    stop();
}
```

```perl after
use v5.40;
use experimental 'try';
try {
    go();
}
catch ($e) {
    warn $e;
}
finally {
    stop();
}
```

## The `while` of a `do` stays beside its brace

```perl before
do {
  go();
}
while ($x);
```

```perl after
do {
    go();
} while ($x);
```

## A block on one line stays on one line

```perl before
sub name {$_[0]{name}}
if ($x) {go()} else {stop()}
my @long = grep {length > 3} @words;
sub nothing { }
```

```perl after
sub name { $_[0]{name} }
if ($x) { go() }
else { stop() }
my @long = grep { length > 3 } @words;
sub nothing {}
```

## A block of several lines has its braces' insides on lines of their own

```perl before
my $go = sub { my $x = shift;
    go($x) };
```

```perl after
my $go = sub {
    my $x = shift;
    go($x)
};
```

## A label stands one level further out than its loop's body

```perl before
sub search {
LINE: for my $line (@lines) {
  next LINE if $line eq '';
}
    FILE:
        for my $file (@files) {
            next FILE;
        }
}
```

```perl after
sub search {
    LINE: for my $line (@lines) {
        next LINE if $line eq '';
    }
    FILE:
    for my $file (@files) {
        next FILE;
    }
}
```

# Lines of one statement

## The author's line ends stay, and what goes on is one level in

```perl before
my $total = $price
          + $tax;
open(my $in, '<', $file)
  || die "Can't open $file: $!";
my $size = $n > 10 ? 'big'
         : $n > 5 ? 'medium'
         : 'small';
$object->first
       ->second;
```

```perl after
my $total = $price
    + $tax;
open(my $in, '<', $file)
    || die "Can't open $file: $!";
my $size = $n > 10 ? 'big'
    : $n > 5 ? 'medium'
    : 'small';
$object->first
    ->second;
```

## What stands in brackets is one level in, and the closing bracket is not

```perl before
my %config = (
  name => 'x',
  list => [
     1,
     2,
     ],
  long =>
    'text',
  );
go($first,
   $second,
   sub {
     stop();
   });
```

```perl after
my %config = (
    name => 'x',
    list => [
        1,
        2,
    ],
    long =>
        'text',
);
go($first,
    $second,
    sub {
        stop();
    });
```

## Brackets that open on one line close on one, if no comment stands between

```perl before
return $self->request('POST', $url, {
    content => $data,
    }
);
go(sub {
    stop();
}

);
go([{
    x => 1
}
]
);
go({
    x => 1
}    # why
);
go(
    {
        x => 1
    }
);
go($x, { x => 1,
    y => 2 }
);
if (go({
    x => 1
})
)
{
    stop();
}
```

```perl after
return $self->request('POST', $url, {
    content => $data,
});
go(sub {
    stop();
});
go([{
    x => 1
}]);
go({
    x => 1
}    # why
);
go(
    {
        x => 1
    }
);
go($x, { x => 1,
    y => 2 }
);
if (go({
    x => 1
})) {
    stop();
}
```

# Inside a line

## A space on both sides of an operator

```perl before
$x=$y+$z*2;
$name.=$first.' '.$last;
$ok=$x==1&&$y ne 'a'||!$z;
$s=~s/a/b/;
$size=$big?10:1;
print "-"x 10;
```

```perl after
$x = $y + $z * 2;
$name .= $first . ' ' . $last;
$ok = $x == 1 && $y ne 'a' || !$z;
$s =~ s/a/b/;
$size = $big ? 10 : 1;
print "-" x 10;
```

## But not of `->`, `++`, `--`, `**` and a short `..`

```perl before
$x -> go;
$i ++;
-- $i;
$n = 2 ** 8;
@n = (1 .. 10);
```

```perl after
$x->go;
$i++;
--$i;
$n = 2**8;
@n = (1..10);
```

## `..` has spaces where a side is more than one token, or a pattern

```perl before
@n = (0..$n-1, 0 .. $#list, 'a' .. 'z');
for (-1..1) { go($_) }
print if /a/../b/;
print if /a/.../b/;
```

```perl after
@n = (0 .. $n - 1, 0..$#list, 'a'..'z');
for (-1 .. 1) { go($_) }
print if /a/ .. /b/;
print if /a/ ... /b/;
```

## Nor after `!`, `\`, `~` and a sign

```perl before
$x = ! $y;
$ref = \ @list;
$bits = ~ $mask;
$less = - $n;
$less = $m - - $n;
```

```perl after
$x    = !$y;
$ref  = \@list;
$bits = ~$mask;
$less = -$n;
$less = $m - -$n;
```

## A space after a comma, none before a comma or a semicolon

```perl before
my @list = (1,2 ,3) ;
for (my $i=0;$i<3;$i++) { go($i) ; }
for (;;) { last }
```

```perl after
my @list = (1, 2, 3);
for (my $i = 0; $i < 3; $i++) { go($i); }
for (;;) { last }
```

## None after a function's name, one after a keyword

```perl before
sub go { return(1) }
join (',', $x);
go ($x);
$x->go ($y);
if($x) { my($y, $z) = @_; }
```

```perl after
sub go { return (1) }
join(',', $x);
go($x);
$x->go($y);
if ($x) { my ($y, $z) = @_; }
```

## None inside `( )` and `[ ]`, one inside the `{ }` of a hash or a short block

```perl before
go( $x, [ 1, 2 ], {a => 1} );
go( );
my $empty = { };
eval {go()};
```

```perl after
go($x, [1, 2], { a => 1 });
go();
my $empty = {};
eval { go() };
```

## None in a simple subscript, one on each side in a complex one

```perl before
$a[ $i ] = $a[$i + 1];
$h{ name } = $h{lc $name};
$h{ 'a b' }[ -1 ] = $h {-x};
my @some = @h{'a', 'b'};
```

```perl after
$a[$i]        = $a[ $i + 1 ];
$h{name}      = $h{ lc $name };
$h{'a b'}[-1] = $h{-x};
my @some = @h{ 'a', 'b' };
```

## The same in what is dereferenced

```perl before
my @all = @{ $list };
my %all = %{$x->{all}};
```

```perl after
my @all = @{$list};
my %all = %{ $x->{all} };
```

## The block around a filehandle, and the bracket after a file test, stay as they are

```perl before
print {$out} "text";
print { $ok?*STDOUT:*STDERR } "text";
go(-e ($file), -d($file));
```

```perl after
print {$out} "text";
print { $ok ? *STDOUT : *STDERR } "text";
go(-e ($file), -d($file));
```

## So does the one after `print` and the like, and after a name that may be more than a function

After `sort`, `f (@x)` sorts by `f`, and `f(@x)` sorts what `f` gives.

```perl before
print (1);
@x = sort f (@y);
@x = sort(f(@y));
@x = sort( f (@y) );
```

```perl after
print (1);
@x = sort f (@y);
@x = sort(f(@y));
@x = sort(f (@y));
```

## One space between a sub's name and its signature

```perl before
use v5.36;
sub add($x, $y=1) { $x + $y }
my $add = sub($x) { $x + 1 };
```

```perl after
use v5.36;
sub add ($x, $y = 1) { $x + $y }
my $add = sub ($x) { $x + 1 };
```

## The same for a prototype, and one on each side of an attribute's colon

```perl before
sub max(\@) { 1 }
sub value:lvalue { $value }
```

```perl after
sub max (\@)       { 1 }
sub value : lvalue { $value }
```

## `=>`, `=` and comments line up over lines that follow each other

A comment stands four blanks after the longest line, or less where that would make a line too long.

```perl before
my %colour = (
  red => 1,
  green => 22,  # not blue
  teal => 3, # nearly
);

my $id = shift;
my $name = shift;
```

```perl after
my %colour = (
    red   => 1,
    green => 22,    # not blue
    teal  => 3,     # nearly
);

my $id   = shift;
my $name = shift;
```

## Only an `=` of a neighbour of the same kind lines up

The same operator, the same word before the variable or none, and a variable or an element of one. A list in brackets does
not take part.

```perl before
my ($self, $first_of_them) = @_;
my $id = $self->id;
my $count = 0;
our $total = 1;
$x = $count;
$longer = 2;
$self->{id} = $id;
$h{a}{name} = $name;
$a[0] = 1;
local $_ = 1;
local $| = 1;
my ($one) = 1;
my ($three) = 3;
```

```perl after
my ($self, $first_of_them) = @_;
my $id    = $self->id;
my $count = 0;
our $total = 1;
$x      = $count;
$longer = 2;
$self->{id} = $id;
$h{a}{name} = $name;
$a[0]       = 1;
local $_ = 1;
local $| = 1;
my ($one) = 1;
my ($three) = 3;
```

## The `{` of subs that take one line each lines up

```perl before
sub test2_ipc { $INST->ipc }
sub test2_has_ipc           { $INST->has_ipc }
sub test2_ipc_disable { $INST->ipc_disable }

sub first { 1 }
my $code = sub { 2 };
sub second { 2 }
sub another {
  3;
}
sub next_one { 4 }
sub last ($x) { 5 }
```

```perl after
sub test2_ipc         { $INST->ipc }
sub test2_has_ipc     { $INST->has_ipc }
sub test2_ipc_disable { $INST->ipc_disable }

sub first { 1 }
my $code = sub { 2 };
sub second { 2 }
sub another {
    3;
}
sub next_one  { 4 }
sub last ($x) { 5 }
```

## A blank line, a line of comment, and an item over several lines end the group

```perl before
my $id = 1;
my $name = 2;

my $x = 3;
# why
my $length = 4;
my $of = go(5,
  6);
my $y = 7; # one
my $size = 8; # two
```

```perl after
my $id   = 1;
my $name = 2;

my $x = 3;
# why
my $length = 4;
my $of = go(5,
    6);
my $y    = 7;    # one
my $size = 8;    # two
```

## So does a line without the operator, or with another, but not one without a comment

```perl before
$id = 1; # one
$total += 2;
$n += 3; # two
go();
$name = 4;
$x = 5;    $y = 6;
```

```perl after
$id = 1;        # one
$total += 2;
$n     += 3;    # two
go();
$name = 4;
$x = 5; $y = 6;
```

## A value broken at an operator, or before it starts, does not end the group in a list

```perl before
my $self = {
    max_redirect => 5,
    verify_SSL   =>
        defined $args{verify_SSL}
        ? $args{verify_SSL}
        : _verify_SSL_default(),
    no_proxy => $ENV{no_proxy},    # why
    x => $first .
        $second,
    headers => {
        %$headers,
    },
    content => 1,
    id => go(
        $x
    ),
    long =>
        go(
            $x
        ),
    y => 2
};
```

```perl after
my $self = {
    max_redirect => 5,
    verify_SSL   =>
        defined $args{verify_SSL}
        ? $args{verify_SSL}
        : _verify_SSL_default(),
    no_proxy     => $ENV{no_proxy},    # why
    x            => $first .
        $second,
    headers => {
        %$headers,
    },
    content => 1,
    id => go(
        $x
    ),
    long =>
        go(
            $x
        ),
    y => 2
};
```

## The first operator of a line that is one item, or one statement, lines up

```perl before
push @pairs, id => [is => 'ro'];
push @pairs, name => [is => 'rw', isa => 'Str'];
my %h = (a => 1,
  one => { x => 1, yy => 2 },
  three => { x => 3 }, four => 4,
  five=>5,
);
```

```perl after
push @pairs, id   => [is => 'ro'];
push @pairs, name => [is => 'rw', isa => 'Str'];
my %h = (a => 1,
    one => { x => 1, yy => 2 },
    three => { x => 3 }, four => 4,
    five => 5,
);
```

## A comment that goes on below the one at the end of a line moves with it, and does not end the group

```perl before
my $id = 1; # the first
            # of them
my $name = 2; # the second
```

```perl after
my $id   = 1;    # the first
                 # of them
my $name = 2;    # the second
```

## A table laid out by hand stays, in a list over several lines

Blanks after a comma, and before a `=>` that does not line up, stay as they are.

```perl before
my @tests = (
  [ '%5s',   'a',   1 ],
  [ '%-10s', 'abc', 22 ],
  [ a   => 1 ],
  [ abc => 2 ],
);
my @one = (1,  2,   3);
go(sub { stop(1,   2) },
  3);
```

```perl after
my @tests = (
    ['%5s',   'a',   1],
    ['%-10s', 'abc', 22],
    [a   => 1],
    [abc => 2],
);
my @one = (1, 2, 3);
go(sub { stop(1, 2) },
    3);
```

## So do items that stand below a first one after several blanks

```perl before
my %size = ( small  => 1,
             big=>2 );
my %colour = (   red => 1,
                 blue=>2,
             );
```

```perl after
my %size = (small => 1,
    big => 2);
my %colour = (   red  => 1,
                 blue => 2,
);
```

## And a choice laid out as a table

It is one where several blanks stand before a `?`, or after a `?` or a `:`. It moves as a whole. The second passage is
Test2::API's.

```perl before
  my $n = $x==1  ? 'one'
        : $x==20 ? 'twenty'
        :          'many';
{
        $want          ? @out    = $code->($ctx, @args) :
        defined($want) ? $out[0] = $code->($ctx, @args) :
                                   $code->($ctx, @args) ;
}
my $m = $x==1 ? 'one'
      : $x==20 ? 'twenty'
      : 'many';
```

```perl after
my $n = $x == 1  ? 'one'
      : $x == 20 ? 'twenty'
      :          'many';
{
    $want          ? @out    = $code->($ctx, @args) :
    defined($want) ? $out[0] = $code->($ctx, @args) :
                               $code->($ctx, @args);
}
my $m = $x == 1 ? 'one'
    : $x == 20 ? 'twenty'
    : 'many';
```

# Blank lines and comments

## At most one blank line in a row, and no blanks at the end of a line

```perl before
go();··


stop();→
# done·
```

```perl after
go();

stop();
# done
```

## A comment on a line of its own is indented as the code below it

```perl before
sub go {
# first
  my $x = 1;
        # then
  if ($x) {
      stop();
      # nothing more
  }
  # otherwise
  else {
    #go();
  }
}
```

```perl after
sub go {
    # first
    my $x = 1;
    # then
    if ($x) {
        stop();
        # nothing more
    }
    # otherwise
    else {
        #go();
    }
}
```

## But one that goes on with the comment at the end of the line above

```perl before
sub go {
  my $x = 1;    # the first,
                # which is one
  # the second
  my $y = 2;
}
```

```perl after
sub go {
    my $x = 1;    # the first,
                  # which is one
    # the second
    my $y = 2;
}
```

## The first line and `# line` stay where they are

```perl before
#!/usr/bin/perl
if ($x) {
# line 12 "file"
    go();
  # line 5 is no directive here
}
```

```perl after
#!/usr/bin/perl
if ($x) {
# line 12 "file"
    go();
  # line 5 is no directive here
}
```

## A comment keeps its place between two tokens

```perl before
if ($x) # why
{
  go();
} # so
else {
  stop();
}
```

```perl after
if ($x)    # why
{
    go();
}    # so
else {
    stop();
}
```

# Never touched

## Strings, patterns and `qw`

```perl before
if ($x) {
  my $s = "a  b
  c";
  $s =~ s{ a } { b }x;
  my @w = qw( a
     b );
}
```

```perl after
if ($x) {
    my $s = "a  b
  c";
    $s =~ s{ a } { b }x;
    my @w = qw( a
     b );
}
```

## Here-documents

```perl before
if ($x) { print <<A; } else { print <<B, 1,2; }
 if($x)
A
 else
B
```

```perl after
if ($x) { print <<A; } else { print <<B, 1, 2; }
 if($x)
A
 else
B
```

## Formats

```perl before
format STDOUT =
@<<<<   @>>>>
$name,  $size
.
write( );
```

```perl after
format STDOUT =
@<<<<   @>>>>
$name,  $size
.
write();
```

## POD

```perl before
sub go {

=head2 go

  Goes( );


=cut


  1;
}
```

```perl after
sub go {

=head2 go

  Goes( );


=cut

    1;
}
```

## What follows `__END__`

```perl before
go( );


__END__
stop( );··


```

```perl after
go();

__END__
stop( );··


```

## What stands between `#<<<` and `#>>>`

```perl before
if ($x) {
#<<<
  my @m = ( 1,  0,
            0,  1 );
#>>>
  go( );
}
```

```perl after
if ($x) {
    #<<<
  my @m = ( 1,  0,
            0,  1 );
#>>>
    go();
}
```

## What has several readings, but not what stands around it

Perl's grammar can read `quote` after `return` as a function, or as a filehandle, as after `print`. So those lines stay,
and move as a whole to their indentation, with spaces for the tabs before a line.

```perl before
sub go {
  if( defined  &other && ! $x ) {
→return quote( $x,
→→$y||1 ) ;
  }
}
```

```perl after
sub go {
    if (defined &other && !$x) {
        return quote( $x,
                $y||1 );
    }
}
```

## Nor a block inside it, where the readings agree on the block

```perl before
sub go {
  return quote( 1,
     sub {
       stop( );
     }, sub { },
     2 );
}
```

```perl after
sub go {
    return quote( 1,
       sub {
           stop();
       }, sub {},
       2 );
}
```

## Whether a blank follows a word psc does not know

```perl before
use Unknown;
my @x = (foo -1, foo - 1, foo-1);
```

```perl after
use Unknown;
my @x = (foo -1, foo - 1, foo-1);
```

## The class of a variable

```perl before
package Dog;
my Dog  $spot=1;
```

```perl after
package Dog;
my Dog  $spot = 1;
```

# Long lines, at 78 characters

Without the setting `line_length` no line is broken. TestLongLines formats these with 78.

## At the outermost brackets: pairs each get a line, and other items fill the lines

```perl before
my $report = build_report($customer, $start_date, $end_date, include_refunds => 1, currency => 'USD');
my @names = ($first_name, $second_name, $third_name, $fourth_name, $fifth_name, $sixth_name, $seventh);
```

```perl after
my $report = build_report(
    $customer, $start_date, $end_date,
    include_refunds => 1,
    currency        => 'USD'
);
my @names = (
    $first_name, $second_name, $third_name, $fourth_name, $fifth_name,
    $sixth_name, $seventh
);
```

## Not at brackets that close before the line gets too long, but at the operator that holds weakest

```perl before
open(my $handle, '<', $configuration_file) or die "Can't read the configuration: $!";
$self->{written} = $self->write_to_the_file($handle) if defined $handle && $self->{open};
```

```perl after
open(my $handle, '<', $configuration_file)
    or die "Can't read the configuration: $!";
$self->{written} = $self->write_to_the_file($handle)
    if defined $handle && $self->{open};
```

## After an operator, and before `and`, `or` and a closing `if`; what follows is one level in

```perl before
my $message = "The first part of a message " . $first . " and the second " . $second . " and a third " . $third;
print STDERR "something went wrong with ", $self->name, " in ", $self->file, " at ", $self->line, "\n";
```

```perl after
my $message =
    "The first part of a message " . $first . " and the second " . $second .
    " and a third " . $third;
print STDERR "something went wrong with ", $self->name, " in ", $self->file,
    " at ", $self->line, "\n";
```

## Not after an operator that stands first on its line

```perl before
my ($first, $second)
  = $self->customers_by_the_first_of_their_names($customer, $other_customer, $name);
```

```perl after
my ($first, $second)
    = $self->customers_by_the_first_of_their_names(
        $customer, $other_customer, $name
    );
```

## Before each `?` and `:` of a choice, and before `->`

```perl before
return $self->{customers_by_name}{$name} ? $self->{customers_by_name}{$name} : $self->{nobody};
my $x = $self->{configuration}->{connection_parameters}->{authentication}->{password_file};
```

```perl after
return $self->{customers_by_name}{$name}
    ? $self->{customers_by_name}{$name}
    : $self->{nobody};
my $x =
    $self->{configuration}->{connection_parameters}->{authentication}
    ->{password_file};
```

## Not before the `while` of a `do { ... }`

```perl before
do { $self->read_a_line; $self->{lines}++ } while $self->{open} && !$self->{at_the_end};
```

```perl after
do {
    $self->read_a_line;
    $self->{lines}++
} while $self->{open} && !$self->{at_the_end};
```

## A block on one line, with a line for each statement

The second passage is Test2::API's.

```perl before
if ($self->is_ready) { $self->start_the_engine; $self->{started} = time; return $self }
sub test2_add_callback_context_release   { $INST->add_context_release_callback(@_) }
```

```perl after
if ($self->is_ready) {
    $self->start_the_engine;
    $self->{started} = time;
    return $self
}
sub test2_add_callback_context_release {
    $INST->add_context_release_callback(@_)
}
```

## Where a condition takes several lines, its `{` stands below

```perl before
if ($self->{customers_by_name}{$name} && $self->{customers_by_number}{$number}) {
  go();
}
```

```perl after
if ($self->{customers_by_name}{$name} &&
    $self->{customers_by_number}{$number})
{
    go();
}
```

## What was broken is looked at again

The first passage is Test2::API's.

```perl before
($pkg, $file, $line, $sub, @other) = caller(--$level) while ($level >= 0 && !$pkg && $depth < 100);
my $result = $self->process({ name => $name, options => { verbose => 1, colour => $colour, width => $terminal_width } }, $input);
```

```perl after
($pkg, $file, $line, $sub, @other) = caller(--$level)
    while ($level >= 0 && !$pkg && $depth < 100);
my $result = $self->process(
    {
        name => $name,
        options => {
            verbose => 1,
            colour  => $colour,
            width   => $terminal_width
        }
    },
    $input
);
```

## Lining up comes last, and stops short of the length

A line that lining up would make too long does not take part, and ends the group. A comment comes nearer first.

```perl before
my %help = (
  h => "help",
  notest => "run a (usually install) command but leave out the tests",
  look => "open a subshell in a distribution's directory",
  install_tested => "install all distributions tested OK",
);
my $first = 1; # one blank is before it, since four would be too many for it
my $second = 2; # short
```

```perl after
my %help = (
    h => "help",
    notest => "run a (usually install) command but leave out the tests",
    look           => "open a subshell in a distribution's directory",
    install_tested => "install all distributions tested OK",
);
my $first  = 1; # one blank is before it, since four would be too many for it
my $second = 2; # short
```

## A line that is too long by its comment alone stays, and so does what cannot be broken

```perl before
my $file = shift; # where the configuration is kept, unless the environment says that it is elsewhere
my @words = qw(alpha beta gamma delta epsilon zeta eta theta iota kappa lambda mu nu xi omicron pi);
print <<A, $self->customer_name, $self->customer_address, $self->customer_number, $self->total;
text
A
```

```perl after
my $file = shift;    # where the configuration is kept, unless the environment says that it is elsewhere
my @words =
    qw(alpha beta gamma delta epsilon zeta eta theta iota kappa lambda mu nu xi omicron pi);
print <<A, $self->customer_name, $self->customer_address, $self->customer_number, $self->total;
text
A
```

## Nor are the brackets of a simple subscript

```perl before
$self->{customers_by_name_and_address}{$name}{$address_of_the_customer}{first}{x};
```

```perl after
$self->{customers_by_name_and_address}{$name}{$address_of_the_customer}{first}{x};
```

## Nor those of a `print (` or `sort (`, where perl warns of one that its line does not close

```perl before
print ("The report of the customer ", $customer_name, " for the year ", $year, "\n");
print("The report of the customer ", $customer_name, " for the year ", $year, "\n");
```

```perl after
print ("The report of the customer ", $customer_name, " for the year ", $year, "\n");
print(
    "The report of the customer ", $customer_name, " for the year ", $year,
    "\n"
);
```

## psc never joins lines

```perl before
go(
  1,
  2
);
```

```perl after
go(
    1,
    2
);
```

## An operator outside goes before brackets, also where these are what is too long

perigrin's examples of 2026-12-29, from Test2::API and HTTP::Tiny.

```perl before
my ($pkg, $file, $line, $sub, @other) = $end_phase ? caller(0) : caller($level);
@_ == 5 || die(q/Usage: $handle->connect($scheme, host, port, the_peer)/ . "\n");
my $te = $response->{headers}{'transfer-encoding'}->first_of_them($level_now);
push @terms, join("=", map { $self->_uri_escape($_) } $key, $value, $another_one);
push @list, { name => $self->{name}, address => $self->{address}, number => $number };
```

```perl after
my ($pkg, $file, $line, $sub, @other) =
    $end_phase ? caller(0) : caller($level);
@_ == 5 ||
    die(q/Usage: $handle->connect($scheme, host, port, the_peer)/ . "\n");
my $te = $response->{headers}{'transfer-encoding'}->first_of_them($level_now);
push @terms,
    join("=", map { $self->_uri_escape($_) } $key, $value, $another_one);
push @list, {
    name    => $self->{name},
    address => $self->{address},
    number  => $number
};
```

## But the brackets of a call before it open first, where it is too long by itself

```perl before
$self->report_the_customers($first_customer, $second_customer, $third_customer) if $x;
```

```perl after
$self->report_the_customers(
    $first_customer, $second_customer, $third_customer
) if $x;
```

## A condition stays closed, and so do brackets around an operator in it

```perl before
if (length $p_authorization && !defined $request->{headers}{'proxy-authorization'}) { go() }
if (!$ok && $err =~ m/Label not found/ || (blessed($err) && $err->isa('Test2::Hub::Interceptor'))) { go() }
return $self->{name} if ($self->{customers_by_name}{$name} && $self->{customers_by_number}{$number});
if ($self->check_the_customer($first_customer, $second_customer, $third_one)) { go() }
```

```perl after
if (length $p_authorization &&
    !defined $request->{headers}{'proxy-authorization'})
{
    go()
}
if (!$ok && $err =~ m/Label not found/ ||
    (blessed($err) && $err->isa('Test2::Hub::Interceptor')))
{
    go()
}
return $self->{name}
    if ($self->{customers_by_name}{$name} &&
        $self->{customers_by_number}{$number});
if ($self->check_the_customer(
    $first_customer, $second_customer, $third_one
)) {
    go()
}
```

## Brackets around nothing but a text that will not fit anyway stay closed

```perl before
die(qq/Line size exceeds the maximum allowed size of the line, $self->{max_line_size}\n/);
$x == 5 || die(q/Usage: $handle->write_request_header(method, request_uri, headers, case)/ . "\n");
$x = Carp::croak(lc("Line size exceeds the maximum allowed size of the line, $self->{max_size}"));
```

```perl after
die(qq/Line size exceeds the maximum allowed size of the line, $self->{max_line_size}\n/);
$x == 5 ||
    die(q/Usage: $handle->write_request_header(method, request_uri, headers, case)/ . "\n");
$x =
    Carp::croak(lc("Line size exceeds the maximum allowed size of the line, $self->{max_size}"));
```

## But any other break that takes something off the line is made

```perl before
@_ == 3 || @_ == 4 || die(q/Usage: $handle->read_content_body(callback, response, [length])/);
print "The line size exceeds the maximum allowed size of the line, $self->{max_line_size}" if $^W;
warn $ok ? "The line size exceeds the maximum allowed size of the line, $self->{max_size}" : $err;
$self->{fh} or die "The line size exceeds the maximum allowed size of the line, $self->{max_line_size}";
go("The line size exceeds the maximum allowed size of the line, $self->{max_line_size}", $first, $second);
```

```perl after
@_ == 3 || @_ == 4 ||
    die(q/Usage: $handle->read_content_body(callback, response, [length])/);
print "The line size exceeds the maximum allowed size of the line, $self->{max_line_size}"
    if $^W;
warn $ok
    ? "The line size exceeds the maximum allowed size of the line, $self->{max_size}"
    : $err;
$self->{fh}
    or die "The line size exceeds the maximum allowed size of the line, $self->{max_line_size}";
go(
    "The line size exceeds the maximum allowed size of the line, $self->{max_line_size}",
    $first, $second
);
```

## A match stays with its pattern

```perl before
if ($self->{line_of_the_file} =~ /^[SMTWF][a-z]+, +(\d\d)-($MoY)-(\d{2,4}) +GMT$/) { go() }
if ($first_customer && $self->{line_of_the_file} !~ /^[SMTWF][a-z]+, +(\d\d) GMT$/) { go() }
if ((substr $line_of_the_file, 0, $start_of_the_rest) =~ /^\|*[blc]\s+((postpone|compile)\s+)?$/) { go() }
```

```perl after
if ($self->{line_of_the_file} =~ /^[SMTWF][a-z]+, +(\d\d)-($MoY)-(\d{2,4}) +GMT$/) {
    go()
}
if ($first_customer &&
    $self->{line_of_the_file} !~ /^[SMTWF][a-z]+, +(\d\d) GMT$/)
{
    go()
}
if ((substr $line_of_the_file, 0, $start_of_the_rest) =~ /^\|*[blc]\s+((postpone|compile)\s+)?$/) {
    go()
}
```

## A variable or a class stays with its first `->`

```perl before
my $date = $xml->findvalue("//*[local-name(.) = 'RDF']/*[local-name(.) = 'channel']/*[local-name(.) = 'date']");
$self->customer_of_the_order->address_of_the_customer->first_line_of_the_address->in_capitals;
```

```perl after
my $date =
    $xml->findvalue("//*[local-name(.) = 'RDF']/*[local-name(.) = 'channel']/*[local-name(.) = 'date']");
$self->customer_of_the_order->address_of_the_customer
    ->first_line_of_the_address->in_capitals;
```

## Each `map`, `grep` and `sort` of a chain gets a line, and so does the list at its end

```perl before
my @r = map { [$_, length $_] } grep { defined $_ && $_ ne "" } sort { $a cmp $b } @input_list_of_words;
return map { [$_, length $_] } grep { defined $_ && $_ ne "" } sort { $a cmp $b } @input_list_of_words;
push @r, map { [$_, length $_] } grep { defined $_ && $_ ne "" } sort { $a cmp $b } @input_words;
go($first, map { [$_, length $_] } grep { defined $_ && $_ ne "" } sort { $a cmp $b } @input_words);
for my $x (map { [$_, length $_] } grep { defined $_ && $_ ne "" } sort { $a cmp $b } keys %h) { go($x) }
my @short = map { [$_, length $_] } grep { defined $_ && $_ ne "" } @input_words;
```

```perl after
my @r =
    map { [$_, length $_] }
    grep { defined $_ && $_ ne "" }
    sort { $a cmp $b }
    @input_list_of_words;
return
    map { [$_, length $_] }
    grep { defined $_ && $_ ne "" }
    sort { $a cmp $b }
    @input_list_of_words;
push @r,
    map { [$_, length $_] }
    grep { defined $_ && $_ ne "" }
    sort { $a cmp $b }
    @input_words;
go(
    $first,
    map { [$_, length $_] }
    grep { defined $_ && $_ ne "" }
    sort { $a cmp $b }
    @input_words
);
for my $x (
    map { [$_, length $_] }
    grep { defined $_ && $_ ne "" }
    sort { $a cmp $b }
    keys %h
) {
    go($x)
}
my @short =
    map { [$_, length $_] } grep { defined $_ && $_ ne "" } @input_words;
```

## The same with expressions and names, and a word before one of them stays with it

```perl before
my @r = map lc($_) . $the_suffix_of_the_word, grep /^the_pattern_of_the_word/, @input_list_of_words;
my @s = reverse sort { $a->{number} <=> $b->{number} } map { $by_name{$_} } sort by_name keys %by_name;
my @t = map { $by_name{$_}{number_of_the_customer} } reverse sort by_the_name_of_the_customer @names, @others;
my @u = sort map { $by_name{$_}{number_of_the_customer} } sort $by_the_name_of_the_customer @names;
```

```perl after
my @r =
    map lc($_) . $the_suffix_of_the_word,
    grep /^the_pattern_of_the_word/,
    @input_list_of_words;
my @s =
    reverse sort { $a->{number} <=> $b->{number} }
    map { $by_name{$_} }
    sort by_name
    keys %by_name;
my @t =
    map { $by_name{$_}{number_of_the_customer} }
    reverse sort by_the_name_of_the_customer
    @names, @others;
my @u =
    sort map { $by_name{$_}{number_of_the_customer} }
    sort $by_the_name_of_the_customer
    @names;
```

## So where what a `grep` calls has several readings: a line may end after a comma of it

```perl before
sub f1 { 1 }
if (grep f1($_, 2), map $_ ? $first_customer : $second_customer, @$things, @others) { 1 }
my @r = map f1($_,  1), grep f1( $_ ), sort { $a <=> $b } @input_words, @other_words_of_the_list;
```

```perl after
sub f1 { 1 }
if (grep f1($_, 2),
    map $_ ? $first_customer : $second_customer,
    @$things, @others)
{
    1
}
my @r =
    map f1($_,  1),
    grep f1( $_ ),
    sort { $a <=> $b }
    @input_words, @other_words_of_the_list;
```

## A block of a chain is opened only where it is too long for its own line

```perl before
my @r = map { [$_, length $_] } grep { defined $_ && $_ ne "" && $_ ne $another_word_of_the_list && length $_ } @words;
```

```perl after
my @r =
    map { [$_, length $_] }
    grep {
        defined $_ && $_ ne "" && $_ ne $another_word_of_the_list && length $_
    }
    @words;
```

## One `map` alone is broken before its list, or else in its block

```perl before
return map { $self->{customers_by_name}{$_}{number_of_the_customer} } @names_of_customers;
return map { $self->{customers_by_name}{$_}{number_of_the_customer} || $self->{number} } @names;
```

```perl after
return map { $self->{customers_by_name}{$_}{number_of_the_customer} }
    @names_of_customers;
return map {
    $self->{customers_by_name}{$_}{number_of_the_customer} || $self->{number}
} @names;
```

## What goes on with a closing `if` on a line of its own is one level further in

```perl before
$self->{written} = 1 if $self->{customers_by_name}{$name} && $self->{customers_by_number}{$number} && $x;
```

```perl after
$self->{written} = 1
    if $self->{customers_by_name}{$name} &&
        $self->{customers_by_number}{$number} && $x;
```

## A table of choices is not broken

```perl before
my $bad = ref($options{reject}) eq 'ARRAY' ? join('|', @{ $options{reject} }, 1)
        : defined($options{reject})        ? $options{reject}
        :                                    '';
```

```perl after
my $bad = ref($options{reject}) eq 'ARRAY' ? join('|', @{ $options{reject} }, 1)
        : defined($options{reject})        ? $options{reject}
        :                                    '';
```

## A sub that lining up would make too long does not take part

```perl before
sub report_the_customers_of_this_year { 1 }
sub first { $_[0]->report_the_customers_of_this_year($_[1]) }
sub second { 2 }
```

```perl after
sub report_the_customers_of_this_year { 1 }
sub first { $_[0]->report_the_customers_of_this_year($_[1]) }
sub second { 2 }
```
