// ABOUTME: Tests of what is reported of values that do not fit what reads them.
// ABOUTME: Each program was tried with perl 5.42.0 and 5.44.0: an error is what both die of or warn of.

package flow

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/source"
)

func TestReports(t *testing.T) {
	plain, all := Options{}, Options{WarnPossibleUndef: true, WarnPossibleMismatch: true, WarnLossyCoercion: true}
	for _, x := range []struct {
		src  string
		want string // each report as its severity, the text it is at, and what it says
		o    Options
	}{
		// operands
		{`my $u; my $x = $u + 1;`, `error $u: left operand of "+": expected Num, got Undef`, plain},
		{`my $u; my $x = 1 - $u;`, `error $u: right operand of "-": expected Num, got Undef`, plain},
		{`my $u; my $x = -$u;`, `error $u: operand of "-": expected Num, got Undef`, plain},
		{`my $u; my $x = "a $u";`, `error $u: part of a string: expected Str, got Undef`, plain},
		{`my $u; my $x = $u . "a";`, `error $u: left operand of ".": expected Str, got Undef`, plain},
		{`my $u; my $x = $u == 1;`, `warning $u: left operand of "==": expected Num, got Undef`, plain},
		{`my $u; my @x = 1 .. $u;`, `error $u: end of the range: expected Int, got Undef`, plain},
		{`my $u; $u =~ /x/;`, `error $u: left operand of "=~": expected Str, got Undef`, plain},
		{`my $re = undef; my $m = "x" =~ $re;`, `error $re: right operand of "=~": expected Str, got Undef`, plain},
		{`my $re; my $m = "x" =~ /a$re/;`, ``, plain}, // perl warns; the parts of a pattern are not judged yet
		{`my $re = qr/x/; my $m = "x" =~ $re; $m = "x" !~ "y"; my $s = "z"; $m = "x" =~ $s;`, ``, all},
		{`my $x = "abc"; my $y = $x + 1;`, `warning $x: left operand of "+": expected Num, got Str`, plain},
		{`my $x = "abc" * 2;`, `warning "abc": left operand of "*": expected Num, got Str`, plain},
		{`my @l = (1, 2); my $x = "a" . $l[5];`, `error $l[5]: right operand of ".": expected Str, got Undef`, plain},
		{`my $x = @ARGV ? 1 : undef; my $y = $x + 1;`,
			`info $x: left operand of "+": expected Num, got Undef|Int; line 1 gives the undef, on one path of several`, plain},
		{`my $x = @ARGV ? 1 : "hello"; my $y = $x + 1;`, ``, plain},
		{`my $x = @ARGV ? 1 : "hello"; my $y = $x + 1;`,
			`info $x: left operand of "+": expected Num, got Str; line 1 gives the Str, on one path of several`, all},
		// what perl takes without a word
		{`my $u; $u++; my $v; $v .= "a"; my $w; $w += 1; my $x = !$u; my $y = $v // 1; my $z = defined $u;`, ``, all},
		{`my $x = "10" + 1; $x = " 1e3 " * 2; $x = "0 but true" + 5; $x = "inf" + 1; my $y = "3"; $x = $y + 1;`, ``, all},
		{`my $x = \*STDOUT; print $x "a"; my $n = 1 . 2; $n = "a" lt 3; $n = !!1 + 1;`, ``, all},
		{`my $x = -"abc";`, ``, all},
		{`my ($x) = @_; my $r = []; my $n = 0 + $x; $n = $x * 1; my $s = "" . $r; $s = $r . ""; $n = $r + 0; $n = $r / 1;`, ``, all},
		{`my $h = {}; my $x = $h == $h ? 1 : 2;`, "warning $h: lossy coercion of HashRef to Num\nwarning $h: lossy coercion of HashRef to Num", all},
		// arguments
		{`my $u; my $x = lc $u;`, `error $u: call to lc: argument 1 expects Str, got Undef`, plain},
		{`my $u; print "a", $u;`, `error $u: call to print: argument 2 expects Str, got Undef`, plain},
		// known misses: perl warns here too, and CORE.tpm says of these lists only that they are lists
		{`my $u; my $x = join ",", 1, $u; $x = sprintf "%s", $u;`, ``, plain},
		{`my $u; my $x = length $u; open my $fh, "<", "x"; my $y = ref $u;`, ``, plain},
		{`my $x = length [];`, `warning []: lossy coercion of ArrayRef to Undef|Str`, all},
		{`use MIME::Base64; my $x = encode_base64(undef);`, `error undef: call to encode_base64: argument 1 expects Str, got Undef`, plain},
		{`use Scalar::Util 'weaken'; weaken(5);`, `error 5: call to weaken: argument 1 expects Undef|Ref, got Int`, plain},
		{`use Scalar::Util 'weaken'; my $n = 5; weaken($n);`, `error $n: call to weaken: argument 1 expects Undef|Ref, got Int`, plain},
		{`use Scalar::Util 'weaken'; my $r = []; weaken($r); sub reftype { 1 } reftype(1); use Scalar::Util 'blessed'; blessed(undef);`, ``, all},
		{`use Not::There; my $x = lc(undef); print undef;`, "info undef: call to lc: argument 1 expects Str, got Undef, unless Not::There, which is not found, changes that\nerror undef: call to print: argument 1 expects Str, got Undef", plain},
		{`sub lc { 1 } my $x = CORE::lc(undef);`, `error undef: call to lc: argument 1 expects Str, got Undef`, plain},
		{`my $u; close $u; my $v; eof($v); my $w; open $w, "<", "x"; close $w;`,
			"error $u: call to close: argument 1 expects Glob, got Undef\nerror $v: call to eof: argument 1 expects Str|Glob, got Undef", plain},
		{`my $w = @ARGV ? undef : \*STDIN; close $w;`, ``, all},
		// what may be undef by then, or not
		{`my $x; $x = 5; my $c = sub { print $x }; $c->();`, ``, plain},
		{`use NoSuchModule; my $n; sub t { my ($v) = @_; ++$n; print $v ? "a" : "b", "$n" } t(1);`, ``, plain},
		{`my $b; read(STDIN, $b, 5); print $b;`, ``, plain},
		{`my $x = 1; sub f { $x = undef if @ARGV } f(); print $x;`, `info $x: call to print: argument 1 expects Str, got Undef|Int; line 1 gives the undef, on one path of several`, plain},
		// keys
		{`my ($k, %h); my $x = $h{$k};`, `error $k: hash key expects Str, got Undef`, plain},
		{`my ($k, @a); my $x = $a[$k];`, `error $k: array index expects Num, got Undef`, plain},
		{`my %h; my @x = @h{()};`, ``, all},
		// what is looked into
		{`use strict; my $u; my @x = @$u;`, `error $u: Can't use an undefined value as an ARRAY reference`, plain},
		{`use strict; my $u; my $x = $$u;`, `error $u: Can't use an undefined value as a SCALAR reference`, plain},
		{`use strict; my $u; my @x = map { 1 } @$u; my $v; for (@$v) { } my $w; my $l = $#$w; my $q; f(@$q); my $p; push @$p, 1; my $o; my $r = \@$o; sub f { 1 }`, ``, plain},
		{`my $x = 1; my $r = \substr($x, 0, 1); $$r = 2; $r = \(my $y = 1); $$r = 2; my $z = ${\__FILE__};`, ``, all},
		{`use strict; my $u; my @x = @$u[0, 1]; my $v; my $x = $v->[0][1]; my $w; @$w = 1;`, ``, plain},
		{`my $x = {}; my $y = $x->[0];`, `error $x: Not an ARRAY reference: this is a HashRef`, plain},
		{`use strict; my $x = 5; my $y = $x->[0];`, `error $x: Can't use a string as an ARRAY ref while "strict refs" in use: this is an Int`, plain},
		{`my $x = 5; my $y = $x->[0]; use strict;`, ``, plain},
		{`use strict; { no strict 'refs'; my $x = "a"; my $y = @$x; }`, ``, plain},
		// what the file turned off
		{`no warnings; my $u; my $x = $u + 1; $x = "abc" + 1;`, ``, all},
		{`no warnings 'numeric'; my $x = "abc" + 1;`, ``, all},
		{`use strict; no warnings; my $u; my @x = @$u;`, `error $u: Can't use an undefined value as an ARRAY reference`, plain},
		// one fault is one report
		{"my $u;\nmy $x = $u + 1;\n$x = $u * 2; if ($x) { $x = \"$u\" }", `error $u: left operand of "+": expected Num, got Undef`, plain},
		{"my $u;\nif (@ARGV) { $x = $u + 1 } else { $x = $u - 1 }",
			"error $u: left operand of \"+\": expected Num, got Undef\nerror $u: left operand of \"-\": expected Num, got Undef", plain},
		// what is not reached, or may not be so
		{`my $u; if (0) { my $x = $u + 1 }`, ``, plain},
		{`my ($x) = @_; my $y = $x + 1;`, ``, plain},
		{`my ($x) = @_; my $y = $x + 1;`, ``, all}, // of what nothing says what it is
		{`my ($x) = "a" =~ /b(.)?/; my $y = $x . 1;`, `info $x: left operand of ".": expected Str, got Undef|Str; line 1 gives the undef, on one path of several`, plain},
		{`my $x = shift @ARGV; my $y = $x . 1;`, `error $x: left operand of ".": expected Str, got Undef|Str`, Options{WarnPossibleUndef: true}},
		// what a sub of the file reads its parameters as is said at the call
		{`sub f { my ($w, $h) = @_; $w * $h } f(undef, 2); f(1);`,
			"error undef: call to f: argument 1 expects Num, got Undef; line 1 reads it with \"*\"\nerror f(1): call to f: argument 2 is missing; line 1 reads it with \"*\"", plain},
		{`use strict; sub f { my $l = shift; $l->[0] } f("a"); f({}); f([]);`,
			"error \"a\": call to f: argument 1 expects ArrayRef, got Str; line 1 reads it with \"->[0]\"\nerror {}: call to f: argument 1 expects ArrayRef, got HashRef; line 1 reads it with \"->[0]\"", plain},
		{`use strict; sub f { my ($c) = @_; $c->(1) } f([]); f(sub { 1 });`, `error []: call to f: argument 1 expects CodeRef, got ArrayRef; line 1 reads it with "->(1)"`, plain},
		{`sub f { my ($x) = @_; g($x) } sub g { my ($y) = @_; $y + 1 } f(undef);`, `error undef: call to f: argument 1 expects Num, got Undef; line 1 reads it with "+"`, plain},
		{`sub f { my ($x) = @_; "a $x" } f(undef);`, `error undef: call to f: argument 1 expects Str, got Undef; line 1 reads it in a string`, plain},
		{`sub f { my ($x) = @_; my %h; $h{$x} } f(undef);`, `error undef: call to f: argument 1 expects Str, got Undef; line 1 reads it as a hash key`, plain},
		{`sub f { my ($x) = @_; $x + 1 } f("abc"); f("10");`, `warning "abc": call to f: argument 1 expects Num, got Str; line 1 reads it with "+"`, plain},
		{`sub f { my ($x) = @_; $x + 1 } f([]);`, ``, plain},
		{`sub f { my ($x) = @_; $x + 1 } f([]);`, `warning []: lossy coercion of ArrayRef to Num; line 1 reads it with "+"`, all},
		{`sub f { my ($x) = @_; return unless defined $x; $x + 1 } f(undef);`, ``, all},
		{`sub f { my ($x, $y) = @_; return 1 if $y; $x + 1 } f(undef, 0);`,
			`info undef: call to f: argument 1 expects Num, got Undef; line 1 reads it with "+", on one path of several`, plain},
		// a string whose text is not known is said with the option alone, and one that is no number without it too
		{`sub f { my ($x) = @_; $x + 1 } my $s = shift; f(sprintf "%d", 3.5); f(lc $s); f($1) if $s =~ /(\d+)/; f("abc"); f("");`,
			"warning \"abc\": call to f: argument 1 expects Num, got Str; line 1 reads it with \"+\"\nwarning \"\": call to f: argument 1 expects Num, got Str; line 1 reads it with \"+\"", plain},
		{`sub f { my ($x) = @_; $x + 1 } my $s = shift; f(sprintf "%d", 3.5); f(lc $s); f($1) if $s =~ /(\d+)/; f("abc"); f("");`,
			"warning sprintf \"%d\", 3.5: call to f: argument 1 expects Num, got Str; line 1 reads it with \"+\"\nwarning lc $s: call to f: argument 1 expects Num, got Str; line 1 reads it with \"+\"\nwarning $1: call to f: argument 1 expects Num, got Str; line 1 reads it with \"+\"\nwarning \"abc\": call to f: argument 1 expects Num, got Str; line 1 reads it with \"+\"\nwarning \"\": call to f: argument 1 expects Num, got Str; line 1 reads it with \"+\"", Options{WarnPossibleMismatch: true}},
		{`for my $l ("a1", "x") { if (my ($n) = $l =~ /(\d+)/) { my $z = $n + 1 } my ($m) = $l =~ /(\d+)/ or next; my $z = $m + 1 }`, ``, plain},
		{`my $x = "$]" >= 5.008; $x = "$$" + 1; $x = "$^T" + 1; $x = $^V >= v5.10.0;`, ``, plain},
		{`sub f { my %a = @_; $a{n} ? $a{n} + 1 : 0 } f(n => 1); f(); for my $e ("", 5) { next unless $e; my $z = $e * 2 } my $s = ""; $s ? $s + 5 : 0;`, ``, plain},
		{`sub f { my ($x) = @_; no warnings; $x + 1 } f(); sub g { my ($x) = @_; $x + 1 } { no warnings; g() }`,
			"error g(): call to g: argument 1 is missing; line 1 reads it with \"+\"", plain}, // the scope of what reads it counts
		// perl counts from a number, whatever the end is
		{`sub f { my ($x) = @_; $x + 1 } my $h = shift; for my $i (0 .. $h) { f($i) } for my $i ("a" .. $h) { f($i) }`,
			"warning $i: call to f: argument 1 expects Num, got Str; line 1 reads it with \"+\"", Options{WarnPossibleMismatch: true}},
		// a name that is written out is called under strict refs too, and no other text
		{`use strict; sub f { 1 } my $x = "f"->(); $x = ("f" . "g")->(); my $n = "f"; $x = $n->();`,
			"error $n: Can't use a string as a subroutine ref while \"strict refs\" in use: this is a Str", plain},
		// one value repeats the undef, and a list does not: which a caller wants is not known
		// What a call gives, in code that a test in the sub may keep that call from.
		{`sub d { my $k = shift; if ($k eq 'A') { my @d = @{ shift() } } } d('H', {});`,
			`info { shift() }: Not an ARRAY reference: this is a HashRef, on one path of several`, plain},
		{`sub d { my @a = @_; if ($a[0]) { my @d = @{ $a[1] } } } d(0, {});`,
			`info { $a[1] }: Not an ARRAY reference: this is a HashRef, on one path of several`, plain},
		{`package B; sub new { bless {}, 'B' } package main; sub d { my ($k, $o) = @_; if ($k) { $o->m } } d(0, B->new);`,
			`info $o->m: Can't locate object method "m" via package "B", on one path of several`, plain},
		{`sub e { my @a = @_; my @d = @{ $a[0] }; 1 } sub d { my ($k, $x) = @_; e($x) if $k; 1 } d(0, {});`,
			`info { $a[0] }: Not an ARRAY reference: this is a HashRef, on one path of several`, plain},
		{`sub d { my ($k, $x) = @_; my $c = sub { my @d = @$x; 1 }; $c->() if $k; 1 } d(0, {});`,
			`info $x: Not an ARRAY reference: this is a HashRef, on one path of several`, plain},
		{`sub e { my @a = @_; my @d = @{ $a[0] }; 1 } sub d { my @b = @_; e($b[1]); 1 } d(0, {});`,
			`error { $a[0] }: Not an ARRAY reference: this is a HashRef`, plain},
		{`sub d { my $k = shift; my @d = @{ shift() }; 1 } d('H', {});`, `error { shift() }: Not an ARRAY reference: this is a HashRef`, plain},
		{`sub d { my $k = shift; if ($k) { my $r = {}; my @d = @$r } 1 } d(1);`, `error $r: Not an ARRAY reference: this is a HashRef`, plain},
		{`my $c = sub { (undef) x 7 };`, `info (undef): left operand of "x": expected Str, got Undef; line 1 gives the undef, on one path of several`, plain},
		{`sub f { (undef) x 7 } my $x = f();`, "error (undef): left operand of \"x\": expected Str, got Undef\nwarning f(): this keeps the last of 7 values", plain},
		{`sub f { (undef) x 7 } my @x = f(); my $c = sub { my $u; (3, $u + 1) };`, `error $u: left operand of "+": expected Num, got Undef`, plain},
		// an undef on one path is told of where the rest of what may come is known
		{`my $u; $u = 1 if @ARGV; my $x = "a$u"; sub f { my ($p) = @_; my $v; $v = $p if @ARGV; $x = "a$v" }`,
			`info $u: part of a string: expected Str, got Undef|Int; line 1 gives the undef, on one path of several`, plain},
		{`my @t = (1, @ARGV ? undef : 2); my @x = grep { defined && $_ eq "en" } @t; for (grep { defined } @t) { "a$_" } for (grep { !defined } @t) { "a$_" }`,
			`info $_: part of a string: expected Str, got Undef|Int; line 1 gives the undef, on one path of several`, plain},
		{`our $l; sub f { my $x = $l . "a" } f(); my $m; sub g { my $x = $m . "a" } g();`,
			"info $l: left operand of \".\": expected Str, got Undef, unless other code gives $l a value\nerror $m: left operand of \".\": expected Str, got Undef", plain},
		{`sub f { my ($s) = @_; if (ref $s eq "HASH") { $s->{a} } } f(qr/a/);`, ``, plain},
		// a guard holds in a file that has overloads too: no plain value runs one, and `defined` runs none at all
		{`use overload (); my $u = @ARGV ? 1 : undef; my $x = "a$u" if defined $u; if ($u) { $x = 1 + $u } $x = 1 + $u;`,
			`info $u: right operand of "+": expected Num, got Undef|Int; line 1 gives the undef, on one path of several`, plain},
		{"use strict; \"f\\x{1ed9}b\"->(); lc(\"F\")->(); my $s = \"f\"; \"f$s\"->();",
			"error \"f$s\": Can't use a string as a subroutine ref while \"strict refs\" in use: this is a Str", plain},
		// calls that a signature refuses
		{`use v5.36; sub f ($x, $y) { 1 } f(1); f(1, 2); f(1, 2, 3);`,
			"error f(1): Too few arguments for subroutine 'main::f' (got 1; expected 2)\nerror f(1, 2, 3): Too many arguments for subroutine 'main::f' (got 3; expected 2)", plain},
		{`use v5.36; sub f ($x, $y = 5) { 1 } f(); f(1); f(@ARGV); f(1, 2, 3);`,
			"error f(): Too few arguments for subroutine 'main::f' (got 0; expected at least 1)\nerror f(1, 2, 3): Too many arguments for subroutine 'main::f' (got 3; expected at most 2)", plain},
		{`use v5.36; package A; sub f ($x, %h) { 1 } f(1, 2); f(1, a => 2);`, `error f(1, 2): Odd name/value argument for subroutine 'A::f'`, plain},
		{`use v5.36; my $c = sub ($x) { 1 }; $c->(); &$c(1, 2);`,
			"error $c->(): Too few arguments for subroutine 'main::__ANON__' (got 0; expected 1)\nerror &$c(1, 2): Too many arguments for subroutine 'main::__ANON__' (got 2; expected 1)", plain},
		{`use v5.44; no warnings; sub f ($x, :$y) { 1 } f(1); f(1, y => 2, z => 3); f(1, "y"); f(1, y => 1); f(1, $ARGV[0] => 1);`,
			"error f(1): Missing required named parameter 'y' to subroutine 'main::f'\nerror f(1, y => 2, z => 3): Unrecognized named parameter 'z' to subroutine 'main::f'\n" +
				"error f(1, \"y\"): Odd name/value argument for subroutine 'main::f'", plain},
		{`use v5.44; no warnings; sub f (:$a, :$b, :$c, :$d, :$e, :$g) { 1 } f(); sub g (:$x = 1) { 1 } g("a\n" => 1, b => 1, b => 1);`,
			"error f(): Missing required named parameters 'a', 'b', 'c', 'd', 'e', ... to subroutine 'main::f'\nerror g(\"a\\n\" => 1, b => 1, b => 1): Unrecognized named parameters 'a\\n', 'b', 'b' to subroutine 'main::g'", plain},
		// lists of another number of values than their place takes
		{`my %h = (1, 2, 3); my %g = { a => 1 }; my $h = {1}; %g = bless []; my ($y, %q) = (1, 2); %h = (@ARGV, 1); %h = (undef, 1);`,
			"error my %h = (1, 2, 3): Odd number of elements in hash assignment\nerror my %g = { a => 1 }: Reference found where even-sized list expected\n" +
				"error {1}: Odd number of elements in anonymous hash\nerror %g = bless []: Reference found where even-sized list expected\n" +
				"error my ($y, %q) = (1, 2): Odd number of elements in hash assignment\nerror undef: hash key expects Str, got Undef", plain},
		{`no warnings 'misc'; my %h = (1); { use warnings; my %g = (1); }`, `error my %g = (1): Odd number of elements in hash assignment`, plain},
		{`sub p { my @v = (7, 'role', 8); return @v } my %u = (role => 1, name => p()); %u = (name => p(), a => 1, 1); %u = (role => p(), 1);`,
			"warning p(): the value of \"name\" is 3 values here: the others become keys and values of their own\n" +
				"error p(): the value of \"name\" is 3 values here: the others become keys and values of their own\n" +
				"error p(): the value of \"role\" is 3 values here: the others become keys and values of their own", plain},
		{`sub f { return } my %u = (name => f(), role => 1); %u = (a => 1, name => f()); %u = (a => 1, f(), b => 2);`,
			"error f(): the value of \"name\" is an empty list here: the next key becomes its value\nerror %u = (a => 1, name => f()): Odd number of elements in hash assignment", plain},
		{`sub e { return } sub f { my ($x, $y) = @_; [$x, $y] } my @p = (1, 2); f(e(), 1); f(@p, 1); f(1, @p); f(@p); f(@ARGV, 1);`,
			"warning e(): argument 1 of f is an empty list here: the arguments after it move\nwarning @p: argument 1 of f is 2 values here: the arguments after it move", plain},
		{`sub p { return (1, 2) } my $x = p(); my ($y) = p(); sub q1 { my @l = (1, 2); return @l } $x = q1(); sub r { return wantarray ? (1, 2) : 3 } $x = r(); sub s1 { $_[0] ? (1, 2) : 3 } $x = s1(@ARGV);`,
			`warning p(): this keeps the last of 2 values`, plain},
		{`sub p { return (1, 2) } sub q1 { p() } sub r { return p() } my ($x) = q1(); $x = r();`, `warning p(): this keeps the last of 2 values`, plain},
		// what a package variable has at the start, code that reads the file with `do` may give it
		{`$self->{C} = $Config{cc} . " -g"; my $o = $Config{optimize}; $o =~ s/a//; my $x = "a$foo"; &$code;`,
			"info $Config{cc}: left operand of \".\": expected Str, got Undef, unless other code gives %Config a value\ninfo $o: left operand of \"=~\": expected Str, got Undef, unless other code gives %Config a value\ninfo $foo: part of a string: expected Str, got Undef, unless other code gives $foo a value\ninfo $code: Can't use an undefined value as a subroutine reference, unless other code gives $code a value", plain},
		{`our %h = (a => 1); my $x = $h{b} . "a"; our $u = undef; $x = $u . "a"; { local $v; $x = $v . "a" } my %m; $x = $m{b} . "a";`,
			"error $h{b}: left operand of \".\": expected Str, got Undef\nerror $u: left operand of \".\": expected Str, got Undef\nerror $v: left operand of \".\": expected Str, got Undef\nerror $m{b}: left operand of \".\": expected Str, got Undef", plain},
		{`use strict; my $f; my $i = defined &$f; my $g; $i = exists &{$g}; my $h = sub { 1 }; $i = defined &$h; $i = defined &foo; $h = "x"; $i = defined &$h;`,
			"error $f: operand of \"&\": expected CodeRef, got Undef\nerror {$g}: operand of \"&\": expected CodeRef, got Undef", plain},
		{`no warnings; my $f; my $i = defined &$f;`, ``, plain},
		{`use POSIX ':math_h_c99'; sub near { my ($x, $y) = @_; $x - $y } near(M_PI, 1); near(acosh(2), 1); near(floor($ARGV[0]), 1);`, ``, plain},
		{`use POSIX; my $x = floor(2) * 2; sub f { my ($x) = @_; $x + 1 } f(strftime('%Y', gmtime));`, ``, plain},
		{`use Scalar::Util 'dualvar'; sub f { my ($n) = @_; $n + 1 } f(dualvar(5, "five")); f($!);`, ``, plain}, // perl converts it without a word
		{`my ($u, $v); my $r = [1]; my %h = ($u => 1); my $x = { a => 1, $v, 2 }; %h = (@ARGV, $u => 1); %h = (a => $u); { no warnings 'uninitialized'; %h = ($u => 1) } $x = [$u, 1]; %h = ($r => 1);`,
			"error $u: hash key expects Str, got Undef\nerror $v: hash key expects Str, got Undef", plain},
		{`my $r = [1]; my %h = ($r => 1, b => $r);`, "warning $r: lossy coercion of ArrayRef to Str", Options{WarnLossyCoercion: true}},
		// what is written out is meant, and so is a `scalar`
		{`sub g { my ($x, $y) = @_; [$x, $y] } my @a = (1, 2); g(@a[0, 1], 1); g((1, 2), 3); g(qw(a b), 3); g((@a), 3);`,
			`warning (@a): argument 1 of g is 2 values here: the arguments after it move`, plain},
		{`sub p { return (1, 2) } my $x = scalar(p()); $x = scalar p(); print scalar( p() ) + p();`, `warning p(): this keeps the last of 2 values`, plain},
		// what a sub ends with is lowered for each context that a caller may want
		{`use Not::There; sub f { my ($y) = @_; $y + 1 } f(undef); f(lc shift); sub g { my ($z) = @_; return $z * 2 } g(undef);`,
			"error undef: call to f: argument 1 expects Num, got Undef; line 1 reads it with \"+\"\nerror undef: call to g: argument 1 expects Num, got Undef; line 1 reads it with \"*\"", plain},
		{`no warnings 'misc'; my $r = []; my @a; my $x = $a[$r]; sub f { my ($p) = @_; $a[$p] } f([]);`, ``, plain},
		// methods: what they are called on is no argument, and what is wrong with it is said where it is read
		{`package P { sub new { bless {} } sub m { my ($s, $x) = @_; $x + 1 } } P->new->m(undef); P->new->m;`,
			"error undef: call to m: argument 1 expects Num, got Undef; line 1 reads it with \"+\"\nerror P->new->m: call to m: argument 1 is missing; line 1 reads it with \"+\"", plain},
		{`use strict; package P { sub m { my ($s, $y) = @_; $s->{x} } } P->m(1);`, `error $s: Can't use a string as a HASH ref while "strict refs" in use: this is a Str`, plain},
		{`use v5.36; use experimental 'class'; class P { method m($x) { 1 } } P->new->m(1); P->new->m; P->new->m(1, 2);`,
			"error P->new->m: Too few arguments for subroutine 'P::m' (got 0; expected 1)\nerror P->new->m(1, 2): Too many arguments for subroutine 'P::m' (got 2; expected 1)", plain},
		{`use v5.36; package P { sub new { bless {} } sub m($s, $x) { 1 } } P->new->m;`, `error P->new->m: Too few arguments for subroutine 'P::m' (got 1; expected 2)`, plain},
		{`my $o; $o->m;`, `error $o: Can't call method "m" on an undefined value`, plain},
		{`my $o; $o->Foo::m;`, `error $o: Can't call method "m" on an undefined value`, plain},
		{`my $h = {}; $h->{a}->m;`, `error $h->{a}: Can't call method "m" on an undefined value`, plain},
		{`my $v = shift; my $n = fileno(\$v);`, "", plain},                                                                                                                          // of a glob it is one to a handle
		{`my $x = defined *{"A::b"} ? undef : 'a'; my $y = "$x";`, `info $x: part of a string: expected Str, got Undef|Str; line 1 gives the undef, on one path of several`, plain}, // nothing may have the name
		{`my $x = defined *A::b ? undef : 'a'; my $y = "$x";`, `error $x: part of a string: expected Str, got Undef`, plain},
		{`my $r = \*STDOUT; my $x = defined *$r ? undef : 'a'; my $y = "$x";`, `error $x: part of a string: expected Str, got Undef`, plain},
		{`my $c = @ARGV; my $x; $x = 1 if $c; my $y = $x + 1;`, `info $x: left operand of "+": expected Num, got Undef|Int; line 1 gives the undef, on one path of several`, plain},
		{`my $r = [1, undef, 'a']; my ($p, $q, $n) = @$r; my $x = "$n";`, "", plain}, // which element it is, is not told apart
		{`my @r = (undef, 2); my $i = 1 + @ARGV; my $x = "$r[$i]";`, "", plain},
		{`use strict; my (%h, @x); push @{$h{$ARGV[0]}}, 1 if @ARGV; push @x, @{$h{a}} if exists $h{a};`, ``, plain},
		{`use strict; my (%h, @x); $h{a} = undef; push @{$h{$ARGV[0]}}, 1 if @ARGV; push @x, @{$h{a}} if exists $h{a};`,
			`info {$h{a}}: Can't use an undefined value as an ARRAY reference; line 1 gives the undef, on one path of several`, plain},
		{`use strict; my (%h, @x); push @{$h{$ARGV[0]}}, 1 if @ARGV; push @x, @{$h{a}} if exists $h{b};`,
			`info {$h{a}}: Can't use an undefined value as an ARRAY reference; line 1 gives the undef, on one path of several`, plain},
		{`use strict; my (%h, @x); push @{$h{$ARGV[0]}}, 1 if @ARGV; push @x, @{$h{a}} unless exists $h{a};`,
			`info {$h{a}}: Can't use an undefined value as an ARRAY reference; line 1 gives the undef, on one path of several`, plain},
		{`my $h = {a => undef}; $h->{a} = 1 if @ARGV; my $x = "$h->{a}";`, `info $h->{a}: part of a string: expected Str, got Undef|Int; line 1 gives the undef, on one path of several`, plain},
		{`"abc" =~ /(b)|(d)/ or die; my $x = "$2";`, "", plain}, // a match that ran before says which group it has, mostly
		{`"abc" =~ /(b)|(d)/ or die; my $x = "$2";`, `info $2: part of a string: expected Str, got Undef|Str; line 1 gives the undef, on one path of several`, Options{WarnPossibleUndef: true}},
		// nor is what only code that is not read may bring about
		{`BEGIN { use_ok('X') } my $c = shift; my $x; if ($c) { $x = 1 } else { die 'no' } my $y = "$x";`, "", plain},
		{`BEGIN { use_ok('X') } my $c = shift; my $x; if ($c) { $x = 1 } my $y = "$x";`, `info $x: part of a string: expected Str, got Undef|Int; line 1 gives the undef, on one path of several`, plain},
		{`my $f; { g(); $f = sub { 1 } } $f->();`, "", plain},
		{`use Test::More; my $f; SKIP: { skip "a", 1 if @ARGV; $f = "x" } my $y = "$f";`, `info $f: part of a string: expected Str, got Undef|Str; line 1 gives the undef, on one path of several`, plain},
		{`BEGIN { } { local *{$z} = sub {}; my $x = ref(tied $@) . 'a'; } { use overload '""' => sub { '' }; }`, "", plain},
		{`use constant PI => 4 * atan2(1, 1); my $x = 1 + PI;`, "", plain},
		{`my $x = @ARGV ? undef : 'a'; my $n = ord chop($x .= 'ab');`, "", plain},
		{`use Not::There; my $c = shift; my $x; $x = Not::There::f() if $c; my $y = $x + 1;`, "", plain}, // nothing is known of the rest
		{`eval undef; eval 'x'; my $s; eval $s;`, "error undef: call to eval: argument 1 expects Str, got Undef\nerror $s: call to eval: argument 1 expects Str, got Undef", plain},
		{`BEGIN { require './none.pl' } my $x = 'abc'; my $y = substr($x, 3, undef, 'xy');`, `info undef: call to substr: argument 3 expects Num, got Undef, unless ./none.pl, which is not found, changes that`, plain},
		{`BEGIN { *CORE::GLOBAL::ord = sub {1} } my $x = ord(undef);`, "", plain},
		{`use List::Util 'mesh'; my @x = mesh({}, []);`, `error {}: call to mesh: argument 1 expects ArrayRef, got HashRef`, plain},
		{`use List::Util 'first'; my $x = &first([], 1);`, `error []: call to first: argument 1 expects Code, got ArrayRef`, plain},
		{`use List::Util; my $x = &List::Util::first(1, 1);`, `error 1: call to List::Util::first: argument 1 expects Code, got Int`, plain},
		{`my $r = []; my $x = $r->{b} + 1; $x = "$r->{b}[0]";`, `error $r: Not a HASH reference: this is an ArrayRef`, plain},
		{`use feature 'class'; class P { method d { return $self->{x} + 2 } } P->new->d;`, "", plain},
		{`use feature 'isa'; my $u; my $x = $u isa A; $x = [] isa A;`, "", plain},
		{`my $o = {}; $o->isa('A');`, `error $o: Can't call method "isa" on unblessed reference: this is a HashRef`, plain},
		{`my $o = @ARGV ? undef : bless {}; $o->isa('A');`, `info $o: Can't call method "isa" on an undefined value; line 1 gives the undef, on one path of several`, plain},
		{`sub f { my ($o) = @_; $o->m } f(undef);`, `error undef: call to f: argument 1 expects BlessedRef, got Undef; line 1 reads it with "->m"`, plain},
		{`my $o; my $m = sub { 1 }; $o->$m; $o->m if $o; my ($p) = @_; $p->m; my $r = \*STDOUT; $r->flush; my $n = []; bless $n, 'IO::File'; $n->flush;`, ``, plain},
		{`package A { sub new { bless {}, shift } } A->new->m;`, `error A->new->m: Can't locate object method "m" via package "A"`, plain},
		{`use Class::Struct; struct(A => { a => '$' }); package A { sub m { 1 } } A->new->m;`, "", plain},
		{`use Class::Struct A => [a => '$']; package A { sub m { 1 } } A->new->m;`, "", plain},
		{`package A { sub m { 1 } BEGIN { require Class::Struct; Class::Struct::struct(a => '$') } } A->new->m;`, "", plain},
		{`package List::Util { sub m { 1 } } require XSLoader; XSLoader::load('List::Util'); List::Util->sum;`, "", plain},
		{`use Class::Struct; struct(A => { a => '$' }); package A { sub m { 1 } } package B { sub m { 1 } } B->m; B->k;`, `error B->k: Can't locate object method "k" via package "B"`, plain},
		{`use Class::Struct A => [a => '$']; package A { sub m { 1 } } package B { sub m { 1 } } B->m; B->k;`, `error B->k: Can't locate object method "k" via package "B"`, plain},
		{`package A { sub m { 1 } BEGIN { require Class::Struct; Class::Struct::struct(a => '$') } } package B { sub m { 1 } } B->m; B->k;`, `error B->k: Can't locate object method "k" via package "B"`, plain},
		{`package List::Util { sub m { 1 } } require XSLoader; XSLoader::load('List::Util'); package B { sub m { 1 } } B->m; B->k;`, `error B->k: Can't locate object method "k" via package "B"`, plain},
		{`use Class::Struct; struct(A => { a => 'B' }); package A { sub m { 1 } } package B { sub m { 1 } } A->new;`, "", plain},
		{`use Class::Struct; struct(A => { a => 'B' }); package A { sub m { 1 } } package B { sub m { 1 } } A->new; B->k;`, `error B->k: Can't locate object method "k" via package "B"`, plain},
		{`use Class::Struct; struct(A => [a => 'B']); package A { sub m { 1 } } package B { sub m { 1 } } A->new;`, "", plain},
		{`use Class::Struct; struct(A => [a => 'B']); package A { sub m { 1 } } package B { sub m { 1 } } A->new; B->k;`, `error B->k: Can't locate object method "k" via package "B"`, plain},
		{`use Class::Struct; &struct(A => { a => 'B' }); package A { sub m { 1 } } package B { sub m { 1 } } A->new;`, "", plain},
		{`use Class::Struct; &struct(A => { a => 'B' }); package A { sub m { 1 } } package B { sub m { 1 } } A->new; B->k;`, `error B->k: Can't locate object method "k" via package "B"`, plain},
		{`use Class::Struct A => [a => 'B']; package A { sub m { 1 } } package B { sub m { 1 } } A->new;`, "", plain},
		{`use Class::Struct A => [a => 'B']; package A { sub m { 1 } } package B { sub m { 1 } } B->k;`, `error B->k: Can't locate object method "k" via package "B"`, plain},
		{`use Class::Struct A => { a => 'B' }; package A { sub m { 1 } } package B { sub m { 1 } } A->new;`, "", plain},
		{`use Class::Struct A => { a => 'B' }; package A { sub m { 1 } } package B { sub m { 1 } } B->k;`, `error B->k: Can't locate object method "k" via package "B"`, plain},
		{`use Class::Struct 'A', [a => 'B']; package A { sub m { 1 } } package B { sub m { 1 } } A->new;`, "", plain},
		{`use Class::Struct 'A', [a => 'B']; package A { sub m { 1 } } package B { sub m { 1 } } B->k;`, `error B->k: Can't locate object method "k" via package "B"`, plain},
		{`use Class::Struct (A => [a => 'B']); package A { sub m { 1 } } package B { sub m { 1 } } B->k;`, `error B->k: Can't locate object method "k" via package "B"`, plain},
		// a name that is made at run time may be that of any class
		{`use Class::Struct; my $n = 'A'; struct($n, { a => '$' }); package A { sub m { 1 } } package B { sub m { 1 } } A->new;`, "", plain},
		{`use Class::Struct; my $n = ''; struct("A$n", { a => '$' }); package A { sub m { 1 } } package B { sub m { 1 } } A->new;`, "", plain},
		{`use Class::Struct; my @a = ('A', { a => '$' }); struct(@a); package A { sub m { 1 } } package B { sub m { 1 } } A->new;`, "", plain},
		{`use Class::Struct; struct($_, { a => '$' }) for 'A'; package A { sub m { 1 } } package B { sub m { 1 } } A->new;`, "", plain},
		{`use Class::Struct; sub f { struct($_[0], { a => '$' }) } f('A'); package A { sub m { 1 } } package B { sub m { 1 } } A->new;`, "", plain},
		{`use Class::Struct C => [a => '$']; package B { sub m { 1 } } B->k;`, `error B->k: Can't locate object method "k" via package "B"`, plain},
		{`use Class::Struct A::C => [a => 'B']; package A::C { sub m { 1 } } package B { sub m { 1 } } A::C->new;`, "", plain},
		{`use Class::Struct A::C => [a => 'B']; package A::C { sub m { 1 } } package B { sub m { 1 } } B->k;`, `error B->k: Can't locate object method "k" via package "B"`, plain},
		{`use constant N => 'A'; use Class::Struct N, [a => '$']; package A { sub m { 1 } } package B { sub m { 1 } } A->new;`, "", plain},
		{`my $n; BEGIN { $n = 'A' } use Class::Struct $n => [a => '$']; package A { sub m { 1 } } package B { sub m { 1 } } A->new;`, "", plain},
		{`use Class::Struct; struct(@ARGV ? 'A' : 'C', { a => 'B' }); package A { sub m { 1 } } package B { sub m { 1 } } package C { sub m { 1 } } A->new if @ARGV; C->new unless @ARGV;`, "", plain},
		{`use Class::Struct; struct(@ARGV ? 'A' : 'C', { a => 'B' }); package A { sub m { 1 } } package B { sub m { 1 } } package C { sub m { 1 } } B->k;`, `error B->k: Can't locate object method "k" via package "B"`, plain},
		{`use constant N => 'A'; use Class::Struct; struct(N, { a => 'B' }); package A { sub m { 1 } } package B { sub m { 1 } } A->new;`, "", plain},
		{`use constant N => 'A'; use Class::Struct; struct(N, { a => 'B' }); package A { sub m { 1 } } package B { sub m { 1 } } B->k;`, `error B->k: Can't locate object method "k" via package "B"`, plain},
		{`package A { use Class::Struct; sub m { 1 } sub init { struct(a => '$') } } package B { sub m { 1 } } A::init(); A->new;`, "", plain},
		{`package A { use Class::Struct; sub m { 1 } sub init { struct(a => '$') } } package B { sub m { 1 } } A::init(); B->k;`, `error B->k: Can't locate object method "k" via package "B"`, plain},
		{`package List::Util { sub m { 1 } } require DynaLoader; DynaLoader::bootstrap_inherit('List::Util'); package B { sub m { 1 } } List::Util->sum;`, "", plain},
		{`package List::Util { sub m { 1 } } require DynaLoader; DynaLoader::bootstrap_inherit('List::Util'); package B { sub m { 1 } } B->k;`, `error B->k: Can't locate object method "k" via package "B"`, plain},
		{`package A { sub m { 1 } sub f { return DynaLoader::dl_find_symbol_anywhere('A') } } require DynaLoader; A::f(); A->k;`, `error A->k: Can't locate object method "k" via package "A"`, plain}, // which fills none
		{`use Class::Struct; struct('main::A', { a => '$' }); package A { sub m { 1 } } package B { sub m { 1 } } A->new;`, "", plain},
		{`use Class::Struct; struct('main::A', { a => '$' }); package A { sub m { 1 } } package B { sub m { 1 } } B->k;`, `error B->k: Can't locate object method "k" via package "B"`, plain},
		{`use Class::Struct; struct('::A', { a => '$' }); package A { sub m { 1 } } package B { sub m { 1 } } A->new;`, "", plain},
		{`use Class::Struct; struct('::A', { a => '$' }); package A { sub m { 1 } } package B { sub m { 1 } } B->k;`, `error B->k: Can't locate object method "k" via package "B"`, plain},
		{`use Class::Struct; struct(qw(A), { a => '$' }); package A { sub m { 1 } } package B { sub m { 1 } } A->new;`, "", plain},
		{`use Class::Struct; struct(qw(A), { a => '$' }); package A { sub m { 1 } } package B { sub m { 1 } } B->k;`, `error B->k: Can't locate object method "k" via package "B"`, plain},
		{`use Class::Struct "A'C" => [a => '$']; package A::C { sub m { 1 } } A::C->new;`, "", plain},
		{`package XSLoader { sub load { 1 } } package A { sub m { 1 } } XSLoader::load('A'); A->k;`, `error A->k: Can't locate object method "k" via package "A"`, plain}, // the file's own
		// a class that only its @ISA makes
		{`package Base { sub m { 1 } } @Kid::ISA = 'Base'; Kid->m; Kid->zz;`, `error Kid->zz: Can't locate object method "zz" via package "Kid"`, plain},
		{`package Base { sub m { 1 } } push @Kid::ISA, 'Base'; Kid->m; Kid->zz;`, `error Kid->zz: Can't locate object method "zz" via package "Kid"`, plain},
		{`package Base { sub m { 1 } } $Kid::ISA[0] = 'Base'; Kid->m; Kid->zz;`, `error Kid->zz: Can't locate object method "zz" via package "Kid"`, plain},
		{`package Base { sub m { 1 } } @Kid::ISA = 'Base'; sub Kid::k { 1 } Kid->m; Kid->zz;`, `error Kid->zz: Can't locate object method "zz" via package "Kid"`, plain},
		{`package Base { sub m { 1 } } @Kid::ISA = 'Base'; @Sub::ISA = 'Kid'; Sub->m; Sub->zz;`, `error Sub->zz: Can't locate object method "zz" via package "Sub"`, plain},
		{`package Base { sub m { 1 } } @Kid::ISA = 'Base'; bless([], 'Kid')->zz;`, `error bless([], 'Kid')->zz: Can't locate object method "zz" via package "Kid"`, plain},
		{`package Base { sub m { 1 } } @Nope::Gone::ISA = 'Base'; eval { require Nope::Gone }; Nope::Gone->zz;`, "", plain},
		{`package Base { sub m { 1 } } @Nope::Gone::In::ISA = 'Base'; eval { require Nope::Gone }; Nope::Gone::In->zz;`, "", plain},
		{`my ($x) = @Mine::ISA; my $y = "$x";`, `error $x: part of a string: expected Str, got Undef`, plain},
		{`use Test::More; package A { sub m { 1 } } isa_ok('A', 'A'); A->k;`, `error A->k: Can't locate object method "k" via package "A"`, plain},
		{`use Mock; package A { sub m { 1 } } mock 'A' => (add => 1); A->k;`, "", plain},
		{`use Mock; package A { sub m { 1 } } mock({class => 'A'}); A->k;`, "", plain},
		{`package A; Maker->import(constructor => 'new'); package main; A->new;`, "", plain},
		{"my $t = <<'E';\npackage A;\nsub k { 1 }\nE\nrequire B1; A->k;", "", plain}, // the text names a class of another file
		{`use utf8; package A { sub new { bless {}, shift } sub manĝu { 1 } } A->new->manĝu;`, "", plain},
		{`use utf8; use feature 'class'; class Aĉ { method k { 1 } field $ĝ :reader = 1; } my $s = Aĉ->new; $s->k; $s->ĝ;`, "", plain},
		{`package A { sub m { 1 } } A->m; A->k;`, `error A->k: Can't locate object method "k" via package "A"`, plain},
		{`package A { sub new { bless {}, shift } } A->new->can('m'); A->import; my $o = A->new; $o->m if $o->can('m'); undef $o;`, ``, plain},
		{`package B { sub m { 1 } } package A::1 { use parent -norequire, 'B' } A::1->m;`, ``, plain},
		{`package B { sub m { 1 } } package A::1 { use parent -norequire, 'B' } A::1->k;`, `error A::1->k: Can't locate object method "k" via package "A::1"`, plain},
		{`package B { sub m { 1 } } @A::1::ISA = 'B'; package A::1 { sub k { 1 } } A::1->m;`, ``, plain},
		{`use utf8; package B { sub m { 1 } } package Aé { use parent -norequire, 'B' } Aé->m;`, ``, plain},
		{`package B { sub m { 1 } } package A'b { use parent -norequire, 'B' } bless({}, 'A::b')->m;`, ``, plain},
		{`package A'b { sub m { 1 } } A::b->m; A::b->k;`, `error A::b->k: Can't locate object method "k" via package "A::b"`, plain},
		{`use Carp; push @UNIVERSAL::ISA, 'B'; package B { sub m { 1 } } package Foo { sub f { 1 } } Foo->m;`, ``, plain},
		{`package Q { sub m { 1 } } package A::c { sub k { 1 } } @A'c::ISA = 'Q'; A::c->m; A::c->n;`, `error A::c->n: Can't locate object method "n" via package "A::c"`, plain},
		{`use utf8; package B { sub m { 1 } } package Ⅷ { use parent -norequire, 'B'; sub k { 1 } } bless({}, 'Ⅷ')->m;`, ``, plain},
		{`use utf8; package B { sub m { 1 } } package Ⅷ { sub k { 1 } } bless({}, 'Ⅷ')->m;`, `error bless({}, 'Ⅷ')->m: Can't locate object method "m" via package "Ⅷ"`, plain},
		{`use strict; our $u = 1; $main'u = [1]; $u->[0]; our @v = (1); $main'v[0] = [1]; $v[0]->[0];`, ``, plain},
		{`use strict; our $u = [1]; $main'u = 1; $u->[0];`, `error $u: Can't use a string as an ARRAY ref while "strict refs" in use: this is an Int`, plain},
		{`package A { sub m { 1 } } package B { sub m { 1 } } my $m = Mock->new('A'); A->k; B->k;`, `error B->k: Can't locate object method "k" via package "B"`, plain},
		{`package A { sub m { 1 } } open my $f, '<', $0; $f->print('A'); A->k;`, `error A->k: Can't locate object method "k" via package "A"`, plain},
		{`%h = (a => 1); package B { sub m { 1 } } package A'b { use parent -norequire, 'B' } while (my ($k) = each %h) { }`, ``, plain},
		{`package A { sub new { bless {}, shift } sub AUTOLOAD { 1 } } A->new->m;`, ``, plain},
		{`package B { our @ISA = 'C'; sub new { bless {}, shift } } B->new->m;`, ``, plain},
		{`use Not::There; package A { sub new { bless {}, shift } } A->new->m;`, ``, plain},
		{`package A { sub new { bless {}, shift } sub run { $_[0]->m } } package B { our @ISA = 'A'; sub m { 1 } } B->new->run;`, ``, plain},
		{`package A { sub new { bless {}, shift } } package B { sub new { bless {}, shift } sub m { 1 } } my $o = @ARGV ? A->new : B->new; $o->m;`,
			`info $o->m: Can't locate object method "m" via package "A", on one path of several`, plain},
		// the parameters of the constructor that perl makes, which it names in the order of a hash
		{`use v5.36; use experimental 'class'; class P { field $x :param = 0; field $y; } P->new(x => 1); P->new; P->new(y => 1);`,
			`error P->new(y => 1): Unrecognized parameters for "P" constructor: y`, plain},
		{`use v5.36; use experimental 'class'; class P { field $x :param(z); } class Q :isa(P) { field $w :param //= 1; } Q->new(z => 1, w => 2); Q->new(w => 1);`,
			`error Q->new(w => 1): Required parameter 'z' is missing for "P" constructor`, plain},
		{`use v5.36; use experimental 'class'; class P { field $x :param = 1; ADJUST { exit if $x } } P->new(y => 1);`, ``, plain},
		{`use v5.36; use experimental 'class'; class P { field $x :param = 1; } my %h = (y => 1); P->new(%h); P->new('x');`, ``, plain},
		// what an overload gives: perl says nothing of either
		{`package N { use overload '""' => sub { [] }, fallback => 1 } my $n = bless {}, 'N'; my $x = "$n"; $x = $n eq 'a'; $x = lc $n; $x = !$n; $x = ref $n; $x = defined $n;`,
			"warning $n: the overload of `\"\"` in N gives ArrayRef, of which the address is taken\nwarning $n: the overload of `\"\"` in N gives ArrayRef, of which the address is taken\nwarning $n: the overload of `\"\"` in N gives ArrayRef, of which the address is taken", Options{WarnLossyCoercion: true}},
		{`package N { use overload '""' => sub { $_[0]{x} ? [] : 'a' } } my $n = bless {}, 'N'; my $x = "$n";`, ``, all},
		{`package M { use overload '+' => sub { 'nope' }, '-' => sub { 1 }, '.' => sub { 'a' } } my $m = bless {}, 'M'; my $x = 1 + $m; $x = $m - 1; $x = $m . 1;`,
			"warning $m: the overload of `+` in M gives Str, and no number", Options{WarnPossibleMismatch: true}},
		{`package M { use overload '+' => sub { 'nope' }, '""' => sub { [] } } my $m = bless {}, 'M'; my $x = 1 + $m; $x = "$m";`, ``, plain},
		// what is one of several that do not fit is not told as the undef
		{`use strict; sub id { $_[0] } my $q = id(undef); my $x = id('abc')->[0];`,
			`error id('abc'): Can't use an undefined value or a string as an ARRAY reference: this is an Undef|Str`, plain},
		{`use strict; sub g { my $k = shift; return 'a' if $k; [] } my $q = %{ g(1) };`, `error { g(1) }: Can't use a string or another reference as a HASH reference: this is a Str|ArrayRef`, plain},
		{`use strict; sub g { my $k = shift; return if $k; [] } my $q = %{ g(1) };`, `error { g(1) }: Can't use an undefined value or another reference as a HASH reference: this is an Undef|ArrayRef`, plain},
		{`sub id { $_[0] } my $q = id(undef); id([])->m;`, `error id([]): Can't call method "m" on an undefined value or unblessed reference: this is an Undef|ArrayRef`, plain},
		// an element of `@_` is told from the others
		{`use strict; sub f { my $x = $_[0]{a}; 1 } f({}, 5);`, ``, all},
		{`use strict; sub f { my $x = $_[1]{a}; 1 } f(5, {}); f(5, 'a');`,
			`info $_[1]: Can't use a string as a HASH ref while "strict refs" in use: this is an Undef|Str|HashRef; line 1 gives the Str, on one path of several`, all},
		{`use strict; sub f { shift; my $x = $_[0]{a}; 1 } f({}, 5); f({}, {});`,
			`info $_[0]: Can't use a string as a HASH ref while "strict refs" in use: this is an Undef|Int|HashRef; line 1 gives the Int, on one path of several`, all},
		{`use strict; sub f { @_ = reverse @_; my $x = $_[0]{a}; 1 } f({}, 5); f({}, {});`,
			`info $_[0]: Can't use a string as a HASH ref while "strict refs" in use: this is an Undef|Int|HashRef; line 1 gives the Int, on one path of several`, all},
		{`use strict; sub f { splice @_, 0, 1; my $x = $_[0]{a}; 1 } f({}, 5); f({}, {});`,
			`info $_[0]: Can't use a string as a HASH ref while "strict refs" in use: this is an Undef|Int|HashRef; line 1 gives the Int, on one path of several`, all},
		{`use strict; sub f { $_[0] = $_[1]; my $x = $_[0]{a}; 1 } f({}, 5); f({}, {});`,
			`info $_[0]: Can't use a string as a HASH ref while "strict refs" in use: this is an Undef|Int|HashRef; line 1 gives the Int, on one path of several`, all},
		// the `class` of a module has another `new`, and objects of another kind
		{`use Object::Pad; class P { field $x :param = 1; } P->new(y => 1);`, ``, all},
		{`use Object::Pad 0.8; class P { field $x :param; sub BUILDARGS { my $c = shift; return (x => $_[0]) } } P->new(a => 5);`, ``, all},
		{`use Object::Pad; class P { field $x :param :accessor = 1; method m { $x } method n { $self->{y}; $self->[0]; $self->z } } my $p = P->new; $p->x(5)->foo; $p->[0]; $p->{a}; $p->m; $p->m->foo; P->DOES('x'); P->other;`, ``, all},
		{`use Object::Pad; class Counter; field $n :param :accessor = 0; sub twice { my $s = shift; $s->n($s->n * 2); return $s } package main; my $c = Counter->new(n => 3); $c->twice; print $c->n; Counter->META;`, ``, all},
		{`use Object::Pad; class P; field $x :param :mutator; sub BUILDARGS { my $c = shift; return (x => $_[0]) } package main; my $p = P->new(5); $p->x = 7;`, ``, all},
		{`use MooseX::Declare; class P { has x => (is => 'rw'); method m { $self->x } } P->new(x => 1)->m; P->new->{x}; P->meta->name;`, ``, all},
		// what comes after a bare name that perl may know of may be its argument
		{`BEGIN { require "x.pl" } my $u; is +$u, 1; is - $u; sub known { 1 } known + $u;`, ``, plain},
		{`my $u; my $x = is() + $u;`, ``, plain}, // which may give an object with a "+" of its own
		{`my $u; my $x = is() + $u;`, `info $u: right operand of "+": expected Num, got Undef; line 1 gives the undef, on one path of several`, all},
		{`sub known { 1 } my $u; my $x = known() - $u;`, `error $u: right operand of "-": expected Num, got Undef`, plain},
	} {
		a, err := x.o.Analyze("program.pl", []byte(x.src), cache, load.INC{})
		if err != nil {
			t.Errorf("%s: %v", x.src, err)
			continue
		}
		got := ""
		for _, d := range a.Diagnostics {
			got += fmt.Sprintf("\n%s %s: %s", d.Severity, x.src[d.StartByte:d.EndByte], d.Message)
		}
		if got = got[min(1, len(got)):]; got != x.want {
			t.Errorf("%s:\n%s\nwant\n%s", x.src, got, x.want)
		}
	}
}

func TestReportCodes(t *testing.T) {
	for src, want := range map[string]string{
		`my $x = lc(undef);`:                              source.CodeTypeMismatch,
		`use MIME::Base64; my $x = encode_base64(undef);`: source.CodeCoercionMismatch,
		`my $u; my $x = $u + 1;`:                          source.CodeCoercionMismatch,
		`my @l = (1); my $u; my $x = $l[$u];`:             source.CodeTypeMismatch,
		`my $r = []; my $x = $r . "a";`:                   source.CodeLossyCoercion,
	} {
		a, err := Options{WarnLossyCoercion: true}.Analyze("program.pl", []byte(src), load.NewModuleCache(), load.INC{})
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, d := range a.Diagnostics {
			got = append(got, d.Code)
		}
		if len(got) != 1 || got[0] != want {
			t.Errorf("%s: %v, want %s", src, got, want)
		}
	}
}

// TestGuards: the hint is a test that rules out what does not fit, and nothing where none does.
func TestGuards(t *testing.T) {
	all := Options{WarnPossibleUndef: true, WarnPossibleMismatch: true}
	for src, want := range map[string]string{
		`use Scalar::Util "blessed"; my $x = blessed($ARGV[0]); print lc($x);`:                        "Add guard: if (defined($x)) { ... }",
		`use Scalar::Util "blessed"; my $x = blessed($ARGV[0]); print lc($x . "a");`:                  "",
		`use Scalar::Util "weaken"; my $x = @ARGV ? {} : "x"; weaken($x);`:                            "Add guard: if (ref($x)) { ... }",
		`my $x = @ARGV ? {} : \*STDIN; close($x);`:                                                    "",
		`use Scalar::Util "blessed"; sub f { my ($y) = @_; lc $y } my $x = blessed($ARGV[0]); f($x);`: "Add guard: if (defined($x)) { ... }",
		`my $x = undef; print lc($x);`:                                                                "",
	} {
		a, err := all.Analyze("program.pl", []byte(src), cache, load.INC{})
		if err != nil || len(a.Diagnostics) != 1 {
			t.Errorf("%s: %v, %v", src, a.Diagnostics, err)
		} else if got := a.Diagnostics[0].Suggestion; got != want {
			t.Errorf("%s: %q, want %q (%s)", src, got, want, a.Diagnostics[0].Message)
		}
	}
}

// TestErrorsThatPerlReaches: what a sub is given, or finds in a variable of the code around it, is an error only where no run
// that has it may pass by the line that reads it. perl says nothing of the first programs, and something of the others.
func TestErrorsThatPerlReaches(t *testing.T) {
	silent := []string{
		`sub get { my $h = shift; return $h unless @_; my $k = shift; return $h->{$k} } get({a=>1});`,
		`sub f { return $_[0] if @_ < 2; $_[0]+$_[1] } f(1);`,
		`sub f { if (@_) { my $k = shift; $k + 1 } } f();`,
		`sub f { @_ == 2 or return 0; $_[0] + $_[1] } f(1);`,
		`sub f { if ($_[0]) { $_[1]+1 } } f(0);`,
		`sub f { my @a = @_; if (@a > 1) { $a[1] + 1 } } f(1);`,
		`sub f { my %o = @_; if ($o{k}) { $o{x} + 1 } } f(j => 1);`,
		`sub f { my $n = @_; my ($x) = @_[1, 0]; return 1 if $n < 2; $x + 1 } f(1);`,
		`sub f { while (@_) { my $k = shift; my $v = shift; $v + 1 } } f();`,
		`sub d { my ($k,$x)=@_; my $c = sub { $x->foo; 1 }; $c->() if $x; 1 } d(0,undef);`,
		`my %h; sub d { my ($k,$x)=@_; $h{$k} = sub { my @d = @$x; 1 }; 1 } d(0, {});`,
		`sub d { my ($k,$x)=@_; return sub { my @d = @$x; 1 } } my $c = d(0, {});`,
		`sub ck { my ($k) = @_; exit 0 if $k eq "h" } sub f { my ($k,$v)=@_; ck($k); $v+1 } f("h",undef);`,
		`sub ck { my ($k) = @_; die "x" if $k eq "h" } sub f { my ($k,$v)=@_; ck($k); $_[1]+1 } eval { f("h",undef) };`,
		`sub c2 { exit 0 if $_[0] eq "h" } sub ck { c2(@_); 1 } sub f { my ($k,$v)=@_; ck($k); $v+1 } f("h",undef);`,
		`sub ck { exit 0 if $_[0] eq "h" } sub f { ck($_[0]); my @d = @{ $_[1] }; 1 } f("h",{});`,
		`BEGIN { *{"CORE::GLOBAL::exit"} = sub { CORE::exit(0) } } sub f { my ($k,$v)=@_; exit(0) if $k eq "h"; $v+1 } f("h",undef);`,
		`BEGIN { *{"CORE::GLOBAL::exit"} = sub { CORE::exit(0) } } sub ck { exit(0) if $_[0] eq "h" } sub f { my ($k,$v)=@_; ck($k); $v+1 } f("h",undef);`,
		`BEGIN { *CORE::GLOBAL::exit = sub { CORE::exit(0) } } sub f { my ($k,$v)=@_; exit(0) if $k eq "h"; $v+1 } f("h",undef);`,
		`BEGIN { *CORE::GLOBAL::exit = sub { CORE::exit(0) } } sub ck { exit(0) if $_[0] eq "h" } sub f { my ($k,$v)=@_; ck($k); $v+1 } f("h",undef);`,
		`my $u; sub show { $u->foo } show() if defined $u;`,
		`my $o; my $cb = sub { $o->foo }; $cb->() if $o;`,
		`my $u; sub show { my @d = @$u; 1 } $u = {}; show() if ref $u eq "ARRAY";`,
		`my $u; sub show { $u + 1 } show() if defined $u;`,
		`our $u; sub show { $u + 1 } show() if defined $u;`,
		`my %o; sub show { $o{x} + 1 } show() if exists $o{x};`,
		`my $u; my %d = (a => sub { $u->foo }); $d{a}->() if $u;`,
		`my $u; sub b2 { $u->foo } sub a2 { b2() } a2() if $u;`,
		`my %o; sub show { $o{x} + 1 } show() if exists $o{x};`,
		`my @o; sub show { $o[0] + 1 } show() if @o;`,
		`my $o = {}; sub show { $o->{x} + 1 } show() if $o->{x};`,
		`my $o = {}; sub show { my $p = $o; $p->{x} + 1 } show() if $o->{x};`,
		`sub g { my $h = shift; return $h unless @_; my $k = shift; return $h->{$k} } g({});`,
		`sub g { my $h = shift; return $h unless @_; return $h->{+shift} } g({});`,
		`sub f { my ($k, $v) = @_; my %d = (A => sub { $v->foo }, H => sub { 1 }); $d{$k}->() } f('H', undef);`,
		`sub f { my $k = shift; my %d = (A => sub { my @d = @{ $_[0] } }, H => sub { 1 }); $d{$k}->() } f('H');`,
		`sub mk { my ($p) = @_; my $on = sub { $p->foo }; return { on => $on, has => defined $p } } my $r = mk(undef); $r->{on}->() if $r->{has};`,
		`sub e { my @a = @_; my @d = @{ $a[0] }; 1 } sub d { my ($k, $x) = @_; e($x) if $k; 1 } d(0, {});`,
		`my $u; sub has { defined $_[0] } if (has($u)) { $u->foo }`,
		`my $u; sub has { defined $_[0] } has($u) and $u->foo;`,
		`my $u; sub has { defined $_[0] } $u->foo if !has($u) ? 0 : 1;`,
		`my $u; sub has { my ($x) = @_; return defined $x ? 'yes' : 'no' } if (has($u) eq 'yes') { my @a = @$u }`,
		`my $u; sub has { defined $_[0] } unless (has($u)) { exit 0 } my $z = $u + 1;`,
		`my $u; sub has { defined $_[0] } my $ok = has($u); if ($ok) { $u->foo }`,
		`my $u; sub has { defined $_[0] } my $ok; $ok = has($u); exit 0 unless $ok; my $z = $u + 1;`,
		`my $u; sub has { defined $_[0] } my $no = !has($u); $u->foo if !$no;`,
		`my $h = {}; my $ok = exists $h->{x}; if ($ok) { my $z = $h->{x} + 1 }`,
		`my $u; my $ok = defined $u; if ($ok) { $u->foo }`,
		`my $u; my $ok = ref $u; $u->foo if $ok;`,
		`sub has { defined $_[0] } sub f { my ($v) = @_; my $ok = has($v); return 0 unless $ok; $v + 1 } f(undef);`,
		`my $u; sub ck { die "no\n" unless defined $_[0] } eval { ck($u); my $z = $u + 1; 1 };`,
		`my $u; sub ck { exit 0 unless defined $_[0] } ck($u); my $z = $u + 1;`,
		`my %h = (a => 1); delete $h{a}; my $z = exists $h{a} ? $h{a} + 1 : 0;`,
		`my $h = {}; sub has { exists $_[0]{x} } if (has($h)) { my $z = $h->{x} + 1 }`,
		`sub f { my $u; $u = undef; if (has($u)) { $u->foo } 1 } sub has { defined $_[0] } f();`,
		`my $u; sub has { defined $_[0] } while (has($u)) { $u->foo; last }`,
		`sub f { if ($_[0]) { my $z = $_[1] * 2 } 1 } f(0, "abc");`,
		`use Carp; sub ck { croak "bad" unless ref $_[0]; 1 } sub f { my ($v) = @_; eval { ck($v); my $z = $v + 1; 1 } } f(undef);`,
		`use Carp; my $v; sub ck { confess "bad" unless ref $_[0]; 1 } eval { ck($v); my @a = @$v; 1 };`,
		`my $v; sub usage { exit 0 } my $u = \&usage; $u->() unless defined $v; my $z = $v + 1;`,
		`my $v; main->can("done")->() unless defined $v; sub done { exit 0 } my $z = $v + 1;`,
		`use Test::More; my $v; plan skip_all => "x" unless defined $v; my $z = $v + 1;`,
		`use Test::More; sub f { my ($v) = @_; plan(skip_all => "x") unless defined $v; $v + 1 } f(undef);`,
		`use Pod::Usage; my $v; pod2usage(0) unless defined $v; my $z = $v + 1;`,
		`use Pod::Usage; my %o; $o{f} or pod2usage(-exitval => 0); my $z = "a$o{f}";`,
		`use Getopt::Long qw(HelpMessage); my $v; HelpMessage(0) unless defined $v; my $z = $v + 1;`,
		`use Getopt::Long qw(VersionMessage); my $v; VersionMessage(0) unless defined $v; my $z = $v + 1;`,
		`my $v; { no warnings 'exec'; exec "true" unless defined $v; } my $z = $v + 1;`,
		`my $v; if (!defined $v) { exec("true") or die } my $z = $v + 1;`,
		`{ exec "true" }; print STDERR "never";`,
		`my $u; sub has { defined $_[0] } my $ok = has($u); $ok = 0 if $0 eq "no"; if ($ok) { $u->foo }`,
		`use strict; use feature 'switch'; no warnings 'deprecated', 'experimental'; sub it { my $c = wantarray ? "list" : defined(wantarray) ? "scalar" : undef; my $s = "called in $c context"; 1 } sub f { my @q = @_; my $k; do { $k = shift @q; given ($k) { when (1) { it() } } } while (@q); return $k } my $r = f(1);`,
		`my $u; if (!$u) { if (has($u)) { print $u . "1" } } sub has { defined $_[0] } `,
		`my $u; if (!$u) { my $d = defined $u; if ($d) { print $u . "1" } }`,
		`my $ok = 0; my $u; if (defined $u) { $ok = 1 } if ($ok) { print $u . "1" }`,
		`my $u; my $mode = defined $u ? "set" : "unset"; if ($mode eq "set") { print $u . "1" }`,
		`my $u; exit unless has($u); if (!$u) { print "m" . $u } sub has { defined $_[0] }`,
		`my ($u, @err); push @err, "no u" unless defined $u; if (@err) { exit } print $u . "1";`,
		`my ($u, @l); push @l, $u if defined $u; my $n = @l; if ($n) { print $u . "1" }`,
		`my %o = (y => 1); my $has = exists $o{x}; if ($has) { print $o{x} . "1" }`,
		`my ($u, %is); $is{set} = defined $u; if ($is{set}) { print $u . "1" }`,
		`my ($u, @is); $is[0] = 1 if defined $u; if ($is[0]) { print $u . "1" }`,
		`my ($u, %e); $e{u}++ if !defined $u; if (keys %e) { exit } print $u . "1";`,
		`my $u; my $e = []; push @$e, 1 if !defined $u; if (@$e) { exit } print $u . "1";`,
		`my $u; my $s = { err => [] }; push @{ $s->{err} }, 1 if !defined $u; if (@{ $s->{err} }) { exit } print $u . "1";`,
		`my $u; my $s = {}; $s->{ok} = defined $u; my $k = 'ok'; if ($s->{$k}) { print $u . "1" }`,
		`my $u; my $s = {}; my $k = 'ok'; $s->{$k} = defined $u; if ($s->{ok}) { print $u . "1" }`,
		`my $u; my $s = {}; $s->{ok} = defined $u; $s->{also} = $s->{ok}; if ($s->{also}) { print $u . "1" }`,
		`my $u; my %h; $h{ok} = defined $u; my %g = %h; if ($g{ok}) { print $u . "1" }`,
		`my $u; my $s = {}; $s->{ok} = defined $u; my $c = $s; if ($c->{ok}) { print $u . "1" }`,
		`my $u; my $s = bless {}; sub fine { $_[0]{ok} } $s->{ok} = defined $u; if ($s->fine) { print $u . "1" }`,
		`my ($u, @l); $l[1] = defined $u; shift @l; if ($l[0]) { print $u . "1" }`,
		`my $u; my $s = { of => {} }; $s->{of}{set} = defined $u; if ($s->{of}{set}) { print $u . "1" }`,
		`my ($u, $ok); $ok ||= defined $u; if ($ok) { print $u . "1" }`,
		`my ($u, $ok); $ok //= defined $u; if ($ok) { print $u . "1" }`,
		`my ($u, $ok) = (undef, 1); $ok &&= defined $u; if ($ok) { print $u . "1" }`,
		`my ($u, %h); $h{ok} ||= defined $u; if ($h{ok}) { print $u . "1" }`,
		`my ($u, $ok); for my $i (1, 2) { print $u . "1" if $ok; $ok = defined $u }`,
		`my ($u, %st); sub sync { $st{ready} = $st{ok} } $st{ok} = defined $u; sync(); if ($st{ready}) { print $u . "1" }`,
		`my ($u, %st); sub sync { my $h = shift; $h->{ready} = $h->{ok} } $st{ok} = defined $u; sync(\%st); if ($st{ready}) { print $u . "1" }`,
		`my $u; my $s = {}; my $c = $s; $s->{ok} = defined $u; $c->{ready} = $c->{ok}; if ($s->{ready}) { print $u . "1" }`,
		`my $u; my $s = {}; my $c = $s; $c->{ok} = defined $u; if ($s->{ok}) { print $u . "1" }`,
		`my $u; my $s = {}; my $l = [$s]; $s->{ok} = defined $u; $l->[0]{ready} = $l->[0]{ok}; if ($s->{ready}) { print $u . "1" }`,
		`my ($u, %h); $h{ok} = defined $u; my $r = \$h{ready}; $$r = $h{ok}; if ($h{ready}) { print $u . "1" }`,
		`my ($u, %h); my $r = \$h{ready}; $$r = defined $u; if ($h{ready}) { print $u . "1" }`,
		`my ($u, %h); $h{ok} = defined $u; for my $x ($h{ready}) { $x = $h{ok} } if ($h{ready}) { print $u . "1" }`,
		`my ($u, %st); sub sync { my $h = shift; $h->{ready} = $h->{ok} } for (1, 2) { $st{ok} = defined $u; if ($st{ready}) { print $u . "1" } sync(\%st) }`,
		`our %st; sub sync { my $h = shift; $h->{ready} = $h->{ok} } sub f { my $u; $st{ok} = defined $u; if ($st{ready}) { print $u . "1" } sync(\%st) } f(); f();`,
		`my %st; sub sync { my $h = shift; $h->{ready} = $h->{ok} } sub f { my $u; $st{ok} = defined $u; if ($st{ready}) { print $u . "1" } sync(\%st) } f(); f();`,
		`my $st = {}; sub sync { my $h = shift; $h->{ready} = $h->{ok} } sub f { my $u; $st->{ok} = defined $u; if ($st->{ready}) { print $u . "1" } sync($st) } f(); f();`,
		`use feature 'state'; sub sync { my $h = shift; $h->{ready} = $h->{ok} } sub f { state %st; my $u; $st{ok} = defined $u; if ($st{ready}) { print $u . "1" } sync(\%st) } f(); f();`,
		`use feature 'state'; sub sync { my $h = shift; $h->{ready} = $h->{ok} } sub f { state $st = {}; my $u; $st->{ok} = defined $u; if ($st->{ready}) { print $u . "1" } sync($st) } f(); f();`,
		`our %st; sub sync { my $h = shift; $h->{ready} = $h->{ok} } my $f = sub { my $u; $st{ok} = defined $u; if ($st{ready}) { print $u . "1" } my $r = \%st; $r->{ready} = $r->{ok} }; $f->(); $f->();`,
		`my $u; my $s = {}; sub set { $_[0]{ok} = $_[1] } set($s, defined $u); if ($s->{ok}) { print $u . "1" }`,
		`my ($u, $err); $err++ unless defined $u; exit if $err; print $u . "1";`,
		`my $u; for my $n (0, 1) { if (!$u) { print $u . "1" if $n } last unless has($u) } sub has { defined $_[0] }`,
		`my $u; if (!$u) { sub has { defined $_[0] } next1($u); print $u . "1" } sub next1 { exit 0 unless defined $_[0] }`,
		`use strict; use feature 'switch'; no warnings 'deprecated', 'experimental'; sub it { my $c = wantarray ? "list" : defined(wantarray) ? "scalar" : undef; my $s = "called in $c context"; 1 } sub f { my $k = shift; given ($k) { when (1) { it() } default { it() } } return $k } my $r = f(1);`,
		`use feature 'switch'; no warnings 'deprecated', 'experimental'; my %o; given ($o{mode}) { when ("list") { my $s = "list: $_\n" } default { 1 } }`,
		`use feature 'switch'; no warnings 'deprecated', 'experimental'; my $v; if ($v ~~ "a") { my $s = "a$v" } if (!($v ~~ "")) { 1 } else { my $s = "a$v" }`,
		`my $u; sub has { defined $_[0] } $u = undef; my $ok = has($u); if ($ok) { $u->foo }`,
		`my $u; sub has { defined $_[0] } my $ok = has($u); my $also = $ok; if ($also) { $u->foo }`,
		`my $m = q(strict; $v = 5); my $v; eval "require $m"; my $z = $v + 1;`,
	}
	speaks := []string{
		`my $u; sub show { $u->foo } show();`,
		`my $u; sub show { $u + 1 } show();`,
		`my $o; my $cb = sub { $o->foo }; $cb->();`,
		`sub f { $_[0]+$_[1] } f(1);`,
		`sub f { my $k = shift; my $v = shift; $v + 1 } f(1);`,
		`sub f { my ($k) = @_; my $c = sub { $k->foo }; $c->() } f(undef);`,
		`my $u; if ($0) { $u->foo }`,
		`my $u; sub has { defined $_[0] } my $ok = has($u); $ok = 1; if ($ok) { $u->foo }`,
		`my $u = 1; sub has { defined $_[0] } my $ok = has($u); $u = undef; if ($ok) { $u->foo }`,
		`my $u; my $s = {}; $s->{ok} = defined $u; if ($s->{debug}) { 1 } else { $u->foo }`,
		`my ($u, %h); $h{ok} = defined $u; $h{debug} = 1; if ($h{debug}) { $u->foo }`,
		`my $u; my $s = { a => {} }; $s->{a}{ok} = defined $u; $s->{debug} = 1; if ($s->{debug}) { $u->foo }`,
		`my ($u, $k) = (undef, 'x'); my $s = {}; $s->{ok} = defined $u; $s->{$k} = 1; $s->{debug} = 1; if ($s->{debug}) { $u->foo }`,
		`my $u; my $s = {}; $s->{debug} = 1; $s->{c} = 1 if defined $u; if ($s->{debug}) { $u->foo }`,
		`my $u; my $s = bless { debug => 1 }; sub g { 1 } $s->{ok} = defined $u; if ($s->{debug}) { $u->foo } $s->g`,
		`my $u; my $s = { debug => 1 }; $s->{ok} = defined $u; if ($s->{debug}) { $u->foo } my $c = $s; my $r = \$s->{debug}`,
		`my ($u, %h) = (undef, debug => 1); $h{ok} = defined $u; if ($h{debug}) { $u->foo } for my $x ($h{debug}) { $x = 2 }`,
		`our %h; my $u; $h{debug} = 1; $h{ok} = defined $u; if ($h{debug}) { $u->foo } my $r = \%h`,
		`sub g { 1 } sub f { my $s = { debug => 1 }; my $u; $s->{ok} = defined $u; if ($s->{debug}) { my $z = $u . "1" } g($s) } f(); f();`,
		`my $u; my ($s) = ({ debug => 1 }); $s->{ok} = defined $u; if ($s->{debug}) { $u->foo }`,
		`my ($u, @l); push @l, 1; if (@l) { $u->foo }`,
		`my ($u, %h); $h{a} = 1; if ($h{a}) { $u->foo }`,
		`my $u; my $s = {}; $s->{a} = 1; if ($s->{a}) { $u->foo }`,
		`my $u; my $n = $u // 0; if ($n == 0) { $u->foo }`,
		`sub got { return shift } for my $n (0, 1) { my $u = got(undef); if (!$u) { print $u . "1" if $n } my $k = defined $u; 1 if $k }`,
		`my $u; sub has { defined $_[0] } has($u); my $d = has($u); if ($d) { 1 } if (!$u) { my $z = $u . "1" }`,
		`my $u; sub sz { 1 } my $n = sz($u); die "no\n" unless $n == 1; print "bad '$u'" unless defined $u;`,
		`my $u; sub sz { 1 } if (sz($u) == 1) { if ($u) { 1 } else { my $z = $u + 1 } }`,
		`my @l = (1); my $x = $l[5] + 1;`,
		`sub f { my @l = (1); $l[5] + 1 } f(2);`,
		`sub e { my @a = @_; my @d = @{ $a[0] }; 1 } sub d { my @b = @_; e($b[1]); 1 } d(0, {});`,
		`sub id { my @a = @_; $a[0] } if ($0) { my $x = id({}); my @d = @$x }`,
		`my %o; sub show { $o{x} + 1 } show();`,
		`sub d { my ($x) = @_; my $c = sub { $x->foo; 1 }; $c->(); 1 } d(undef) if $0;`,
		`sub f { my ($x) = @_; $x->foo; 1 } f(undef) if $0;`,
		`sub mk { my ($p) = @_; return sub { $p->foo } } mk(undef)->();`,
		`sub mk { my ($p) = @_; return sub { $p->foo } } my $c = mk(undef); $c->();`,
		`sub f { my ($x) = @_; my @r = sort { $x->foo } 2, 1; 1 } f(undef);`,
		`sub f { my ($x) = @_; my @r = map { $x->foo } 2, 1; 1 } f(undef);`,
		`package O; sub new { bless {}, shift } sub m { my ($s, $v) = @_; my @d = @$v; 1 } package main; O->new->m({});`,
		`package O; sub new { bless {}, shift } sub m { my ($s, $v) = @_; my @d = @$v; 1 } package main; my $o = O->new; $o->m({});`,
		`sub a1 { my $v = shift; my @d = @$v; 1 } my %d = (x => \&a1); $d{x}->({});`,
		`sub g { my $v = shift; $v + 1 } sub f { my $v = shift; g($v) } f(undef);`,
		`sub r { my ($c) = @_; $c->(); 1 } sub d { my ($x) = @_; r(sub { my @d = @$x; 1 }); 1 } d({});`,
		`my $u; sub has { defined $_[0] } if (has($u)) { 1 } $u->foo;`,
		`my $u; sub has { defined $_[0] } $u->foo; if (has($u)) { 1 }`,
		`my $u; sub show { my $x = @_; 1 } show($u); $u->foo;`,
		`my $u; sub has { defined $_[0] } my $ok = has($u); if ($0) { $u->foo }`,
		`my $u; sub has { defined $_[0] } my $ok = has($u); $u->foo; if ($ok) { 1 }`,
		`my $u; sub show { my $x = @_; 1 } my $c = $$; show($u); if ($c) { $u->foo }`,
		`my %h = (a => 1); delete $h{a}; my $z = $h{a} + 1; $z = 1 if exists $h{a};`,
		`my ($u, $v); sub has { defined $_[0] } $v = 1; if (has($v)) { $u->foo }`,
		`sub trim { my $m = shift; $m =~ s/^\s+|\s+$//g; return $m } sub f { my ($v) = @_; my $x = trim("m"); return $v + 1 } f(undef);`,
		`sub f { my $z = $_[1] * 2; 1 } f(0, "abc");`,
		`use Carp; sub ck { croak "bad" if ref $_[0]; 1 } my ($v, $w) = (undef, 1); ck($w); my $z = $v + 1;`,
		`my $v; if (defined $v) { 1 } my $z = $v + 1;`,
		`use Test::More; my $v; plan(tests => 1); ok(1); my $z = $v + 1;`,
		`my $v; eval "require Socket; 1" or die; my $z = $v + 1;`,
		`my $v; { no warnings; exec {"/no/such"} "x"; } my $z = $v + 1;`,
		`use strict; no warnings 'exec'; my $r = exec {"/no/such"} "x"; my @a = @$r;`,
	}
	for i, src := range slices.Concat(silent, speaks) {
		src, faulty := "no warnings 'void';\n"+src+"\n", i >= len(silent)
		var said []string
		for _, d := range reported(t, src) {
			if d.Severity != source.Info {
				said = append(said, d.Message)
			}
		}
		if faulty != (len(said) > 0) {
			t.Errorf("%s:\n\tsays %q", src, said)
		}
		for _, perl := range filepath.SplitList(os.Getenv("PVM_FLOW_PERL")) {
			cmd := exec.CommandContext(t.Context(), perl, "-w", "-")
			cmd.Stdin = strings.NewReader(src)
			var said strings.Builder
			cmd.Stderr = &said
			if err := cmd.Run(); faulty != (err != nil || said.Len() > 0) {
				t.Errorf("%s: %v\n%s\t%s", perl, err, src, said.String())
			}
		}
	}
}

// TestAnswersCopied has what keeps an answer copied to and fro, which must not take more work each time.
func TestAnswersCopied(t *testing.T) {
	for name, src := range map[string]string{
		"a pair":       `my $was; my $ok = defined $u; ` + strings.Repeat("$was = $ok; print 1; $ok = $was;\n", 1000) + `print $u . "x" if $ok;`,
		"a swap":       `my ($x, $y); my $ok = defined $u; ` + strings.Repeat("$x = $ok; $ok = $y; $y = $x; $ok = $x;\n", 1000) + `print $u . "x" if $ok;`,
		"many answers": `my ($x, $y); my $ok; ` + strings.Repeat("$ok = 1 unless defined $u; $x = $ok; $y = $x;\n", 1000) + `print $u . "x" if $y;`,
		"many keys":    `my $s = {}; ` + strings.Repeat("$s->{a} = defined $u; $s->{b} = $s->{a}; if ($s->{b}) { print 1 }\n", 200) + `print $u . "x" if $s->{b};`,
		"deep choices": `my $ok = ` + strings.Repeat("(defined $u || ", 60) + "0" + strings.Repeat(")", 60) + `; print $u . "x" if $ok;`,
		"deep operand": `my $ok = defined $u; print(` + strings.Repeat("(", 60) + `$u . "x"` + strings.Repeat(` . "a") . ($ok // "b")`, 60) + `) if $ok;`,
	} {
		t.Run(name, func(t *testing.T) {
			start := time.Now()
			a, err := Options{}.Analyze("t.pl", []byte("my $u; "+src), cache, load.INC{})
			if err != nil || a.GaveUp() {
				t.Fatal(err, a.GaveUp())
			}
			if took := time.Since(start); took > 20*time.Second {
				t.Errorf("took %v", took)
			}
			if len(a.Diagnostics) == 0 { // or nobody asked what guards it
				t.Error("no report")
			}
		})
	}
}

// TestGuardsGrow has files with many reads that may be guarded. Of one twice as long each read has twice as much to look at, so
// that the work is four times as much, and not eight.
func TestGuardsGrow(t *testing.T) {
	lines := func(n int, line func(i int) string) string {
		var b strings.Builder
		for i := range n {
			b.WriteString(line(i))
		}
		return b.String()
	}
	for name, src := range map[string]func(n int) string{
		"copies in reverse": func(n int) string {
			return `my $u; ` + lines(n+1, func(i int) string { return fmt.Sprintf("my $a%d;\n", i) }) + "for (1 .. 9) {\n" +
				lines(n, func(i int) string { return fmt.Sprintf("$a%d = $a%d; print $u . 'x' if $a%d;\n", i, i+1, i) }) + fmt.Sprintf("$a%d = defined $u }", n)
		},
		"elements that are there": func(n int) string {
			return "my %h;\n" + lines(n, func(i int) string { return fmt.Sprintf("if (exists $h{k%d}) { my $z = $h{k%[1]d} + 1 }\n", i) })
		},
	} {
		t.Run(name, func(t *testing.T) {
			work := func(n int) int {
				a, err := Options{}.Analyze("t.pl", []byte(src(n)), cache, load.INC{})
				if err != nil || a.GaveUp() {
					t.Fatal(err, a.GaveUp())
				}
				return a.run.walked
			}
			if once, twice := work(100), work(200); once == 0 || twice > 5*once {
				t.Errorf("%d pieces of work for 100 lines, and %d for 200", once, twice)
			}
		})
	}
}
