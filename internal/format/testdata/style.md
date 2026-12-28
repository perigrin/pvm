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
)
{ stop(); }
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
         : $n > 5  ? 'medium'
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
    : $n > 5  ? 'medium'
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
$x = !$y;
$ref = \@list;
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
$a[$i] = $a[ $i + 1 ];
$h{name} = $h{ lc $name };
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
sub max (\@) { 1 }
sub value : lvalue { $value }
```

## What the author lined up stays lined up

Psc will line these up itself one day (issue 7bef930c). Until then more than one blank before `=>`, `=` or a comment stays.

```perl before
my $id   = shift;    # a number
my $name = shift;    # a string
my %colour = (
  red   => 1,
  green=> 2, # not blue
);
```

```perl after
my $id   = shift;    # a number
my $name = shift;    # a string
my %colour = (
    red   => 1,
    green => 2, # not blue
);
```

## So does a table laid out by hand, in a list over several lines

```perl before
my @tests = (
  [ '%5s',   'a',   1 ],
  [ '%-10s', 'abc', 22 ],
);
my @one = (1,  2,   3);
go(sub { stop(1,   2) },
  3);
```

```perl after
my @tests = (
    ['%5s',   'a',   1],
    ['%-10s', 'abc', 22],
);
my @one = (1, 2, 3);
go(sub { stop(1, 2) },
    3);
```

## And items lined up below the first, and a table of choices

```perl before
my %size = ( small  => 1,
             big=>2 );
my %colour = (   red => 1,
                 blue => [ 2,
                    3 ],
             );
my $n = $x==1  ? 'one'
      : $x==20 ? 'twenty'
      :          'many';
```

```perl after
my %size = (small  => 1,
    big => 2);
my %colour = (   red => 1,
                 blue => [2,
                     3],
);
my $n = $x == 1  ? 'one'
    : $x == 20 ? 'twenty'
    :          'many';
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
if ($x) # why
{
    go();
} # so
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
