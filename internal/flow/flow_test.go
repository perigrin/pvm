// ABOUTME: Small programs for what the frame does by itself: strings with code, ways and jumps, tests, constants,
// ABOUTME: readings, and what is not lowered yet. Each asks for types as the programs of testdata do.

package flow

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/source"
)

// holds analyses each program and compares its types with its comments. A string that is known to convert to a number
// without a warning is Str (numeric) there.
func holds(t *testing.T, tests map[string]string) {
	t.Helper()
	for name, src := range tests {
		t.Run(name, func(t *testing.T) {
			src = "use v5.40;\n" + src + "\n"
			var questions []Question
			var want []string
			for _, m := range typeComment.FindAllStringSubmatchIndex(src, -1) {
				w := src[m[6]:m[7]]
				questions = append(questions, Question{Byte: m[2], Expr: src[m[4]:m[5]], List: strings.HasPrefix(w, "List[")})
				want = append(want, w)
			}
			if len(want) == 0 {
				t.Fatal("asks nothing")
			}
			for _, perl := range strings.Fields(strings.ReplaceAll(os.Getenv("PVM_FLOW_PERL"), ":", " ")) {
				probed := typeComment.ReplaceAllStringFunc(src, func(s string) string {
					if m := typeComment.FindStringSubmatch(s); !strings.HasPrefix(m[3], "List[") {
						return "#? " + m[2]
					}
					return ""
				})
				for _, args := range [][]string{nil, {"1"}, {"0"}} {
					if narrow, _ := against(t, perl, probed, args...); len(narrow) > 0 {
						t.Errorf("%s %v:\n%s", perl, args, strings.Join(narrow, "\n"))
					}
				}
			}
			a, err := Analyze("program.pl", []byte(src), cache, load.INC{}, questions...)
			if err != nil {
				t.Fatal(err)
			}
			for i, w := range want {
				got := a.Type(i).String()
				if a.Type(i).Members&(strLeaf|numericLeaf) == numericLeaf {
					got = strings.Replace(got, "Str", "Str (numeric)", 1)
				}
				if got != w {
					t.Errorf("%d: %s is %s, want %s", i, questions[i].Expr, got, w)
				}
			}
		})
	}
}

// TestSteps: what CORE.tpm says of `++` and `--`, before and behind.
func TestSteps(t *testing.T) {
	holds(t, map[string]string{
		"a whole number": "my $x = 1;\nmy $y = $x++;\nmy $z = --$x;\n#: $x  Int | Inf\n#: $y  Int\n#: $z  Int | Inf",
		"a number":       "my $x = 1.5;\nmy $y = $x--;\nmy $z = ++$x;\n#: $x  Num | Inf\n#: $y  Num\n#: $z  Num | Inf",
		"a string":       "my $x = 'az';\nmy $y = $x++;\n#: $x  Str\n#: $y  Str\n$x--;\n#: $x  Num | Inf | NaN",
		"nothing yet":    "my ( $x, $y );\nmy $p = $x++;\nmy $q = $y--;\n#: $x  Int | Inf\n#: $p  Int\n#: $y  Int | Inf\n#: $q  Undef",
		"a boolean":      "my $x = !!@ARGV;\nmy $y = $x++;\n#: $x  Int | Inf\n#: $y  True | False",
		"a glob":         "my $x = *STDOUT;\nmy $y = $x++;\n#: $x  Int | Inf\n#: $y  Glob",
		"an object":      "my $x = bless [];\nmy $y = $x--;\n#: $x  Int | Inf\n#: $y  Blessed[Ref[Array]]",
	})
}

// TestSliceAssigned: a slice with keys that are known takes a value for each, and what follows it the next ones.
func TestSliceAssigned(t *testing.T) {
	holds(t, map[string]string{
		"of a hash":               "my %h = ( a => 'x', b => 'x' );\n@h{qw(a b)} = ( 1, [] );\nmy ( $x, $y ) = ( $h{a}, $h{b} );\n#: $x  Int\n#: $y  ArrayRef",
		"of an array, swapped":    "my @a = ( 5, [] );\n@a[0, 1] = @a[1, 0];\nmy ( $x, $y ) = ( $a[0], $a[1] );\n#: $x  ArrayRef\n#: $y  Int",
		"too few values":          "my %h = ( a => 1, b => 1 );\n@h{qw(a b)} = ('x');\nmy ( $x, $y ) = ( $h{a}, $h{b} );\n#: $x  Str\n#: $y  Undef",
		"before others":           "my ( %h, $x, @r );\n( @h{qw(a b)}, $x, @r ) = ( 1, 'x', [], {} );\nmy ( $y, $z ) = ( $h{b}, $r[0] );\n#: $x  ArrayRef\n#: $y  Str\n#: $z  HashRef",
		"of a reference":          "my $r = {};\n@$r{qw(a b)} = ( 1, [] );\nmy $x = $r->{b};\n#: $x  ArrayRef",
		"one key twice":           "my %h;\n@h{qw(a a)} = ( 1, [] );\nmy $x = $h{a};\n#: $x  ArrayRef",
		"keys that are not known": "my ( %h, $k );\n$k = shift;\n@h{ $k, 'b' } = ( 1, [] );\nmy $x = $h{b};\n#: $x  Undef | Int | ArrayRef",
	})
}

func TestCodeInStrings(t *testing.T) {
	holds(t, map[string]string{
		"a block in a string writes":      "my $x = 1;\nmy $s = \"a @{[ $x = [] ]}\";\n#: $x  ArrayRef\n#: $s  Str",
		"an element in a string makes":    "my $r;\nmy $s = \"$r->{a}[0]\";\n#: $r  HashRef",
		"a here-document writes":          "my $x = 1;\nmy $s = <<A . <<\"B\";\nnone\nA\n@{[ $x = {} ]}\nB\n#: $x  HashRef",
		"a question in one":               "my $x = 1;\nmy $s = <<A;\n@{[ do { $x = [];\n#: $x  ArrayRef | HashRef\n$x = {} } ]}\nA",
		"one that does not interpolate":   "my $x = 1;\nmy $s = <<'A';\n@{[ $x = {} ]}\nA\n#: $x  Int",
		"a pattern may write":             "my $x = 1;\n'a' =~ /a(?{ $x = [] })/;\n#: $x  Int | ArrayRef",
		"an s///e may write":              "my ( $x, $s ) = ( 1, 'a' );\n$s =~ s/a/$x = []/e;\n#: $x  Int | ArrayRef",
		"a quote in the code of a string": "my ( $x, $y ) = ( 1, 1 );\nmy $s = \"@{[ $x = qq(@{[ $y = {} ]}) ]}\";\n#: $x  Str\n#: $y  HashRef",
		"a list in a block is one text":   "sub f { wantarray ? [] : 1 }\nmy $r = \"@{[ f() ]}\";\n#: $r  Str\nmy $e = \"@{[ 1, '' ]}\";\n#: $e  Str\nmy $d = [1, 'a'];\nmy $s = \"@{$d}[0, 1]\";\n#: $s  Str",
		"a postfix slice is a list":       "my $o = { l => ['', ''] };\nmy $x = \"$o->{l}->@[0, 1]\";\n#: $x  Str\nmy $y = $x ? [] : {};\n#: $y  ArrayRef | HashRef",
		"postfix slices of all kinds":     "my $r = { a => '', b => '' };\nmy $x = \"$r->@{qw(a b)}\";\n#: $x  Str\nmy $l = ['', ''];\nmy $y = \"$l->@[0, 1]\";\n#: $y  Str\nmy $z = \"$l->@*\";\n#: $z  Str",
		"a postfix slice of objects":      "package O;\nuse overload '\"\"' => sub { '' };\npackage main;\nmy $l = [bless([], 'O'), bless([], 'O')];\nmy $x = \"$l->@[0, 1]\";\n#: $x  Str",
		"an element is no list":           "my $r = { l => ['a', 'b'] };\nmy $s = \"$r->{l}[0]\";\n#: $s  Str\nmy $h = { a => 1 };\nmy $n = \"$h->{a}\";\n#: $n  Str (numeric)",
		"one variable is its text":        "my $x = 1;\nmy $s = \"$x\";\n#: $s  Str (numeric)",
	})
}

func TestWays(t *testing.T) {
	holds(t, map[string]string{
		"both arms":           "my $x;\nif (@ARGV) { $x = 1 } else { $x = [] }\n#: $x  Int | ArrayRef",
		"a constant test":     "my $x = 1;\nif (0) { $x = [] }\n#: $x  Int",
		"after die":           "my $x = 1;\nif (@ARGV) { $x = []; die }\n#: $x  Int",
		"never":               "my $x = 1;\ndie;\n#: $x  None",
		"next":                "my $x = 1;\nwhile (@ARGV) { if ($ARGV[0]) { $x = []; next } }\n#: $x  Int | ArrayRef",
		"last out of two":     "my $x = 1;\nOUT: while (1) { while (1) { $x = []; last OUT } $x = {} }\n#: $x  ArrayRef",
		"until":               "my $x;\nuntil ($x) { $x = @ARGV ? 1 : undef }\n#: $x  Int",
		"a C-style for":       "my $s = '';\nfor (my $i = 0; $i < 3; $i++) { $s = [] }\n#: $s  Str | ArrayRef",
		"foreach binds":       "my $got;\nfor my $e (1, []) { $got = $e }\n#: $got  Int | ArrayRef",
		"a foreach of none":   "my $x = 1;\nfor my $e (()) { $x = [] }\n#: $x  Int",
		"or":                  "my $x = $ARGV[0] || [];\n#: $x  Str | ArrayRef",
		"defined-or":          "my $x = undef // {};\n#: $x  HashRef",
		"or-assign":           "my $x;\n$x ||= [];\n#: $x  ArrayRef",
		"a chain":             "my $x = 3 < 6 < 5;\n#: $x  False",
		"the value of a do":   "my $x = do { 1; { [] } };\n#: $x  ArrayRef",
		"print to a variable": "open my $out, '>', \\my $x;\n$x = 1;\nmy $y = $x;\nprint {$out} 'a';\n#: $y  Int\n#: $x  Scalar",
		"a statement's test":  "my $x = @ARGV ? undef : 1;\nmy $y = 0;\n$y = $x if defined $x;\n#: $y  Int",
	})
}

func TestConstants(t *testing.T) {
	holds(t, map[string]string{
		"a sum":               "my $x = 1 + 2 * 3;\n#: $x  Int",
		"a quotient":          "my $x = 1 / 4;\n#: $x  Num",
		"by nought":           "my $x = 1 / 0;\n#: $x  Num | Inf",
		"a big one":           "my $x = 9 ** 9 ** 9;\n#: $x  Inf",
		"a text of a big one": "my $x = 1e16 . '';\n#: $x  Str\n$x = 1e20 . '';\n#: $x  Int",
		"joined digits":       "my $x = 1 . 2;\n#: $x  Int",
		"minus a word":        "my $x = -foo;\n#: $x  Str",
		"not":                 "my $x = !1;\n#: $x  False",
	})
}

// TestReadings: where nothing says which reading perl takes, what follows holds for each.
func TestReadings(t *testing.T) {
	src := "my ( $x, $y ) = ( 1, 1 );\nsub ok { 1 }\nsub f { 1 }\nmy $o = ok f [ $x = 'a' ];\n#: $x  Str\n#: $y  Int"
	p, _, err := program("program.pl", []byte(src), cache, load.INC{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if n := len(p.blocks); n < 4 {
		t.Errorf("%d blocks: the readings do not stand side by side", n)
	}
	holds(t, map[string]string{"two": src})
}

func TestLists(t *testing.T) {
	open := func(sure int, at ...Members) Type {
		l := list{sure: sure}
		for _, m := range at {
			l.at = append(l.at, value{Members: m})
		}
		return l.typ()
	}
	nine := inARow(open(8, Int, Int, Int, Int, Int, Int, Int, Int), one(ArrayRef))
	for _, c := range []struct {
		got  Type
		want string
	}{
		{inARow(one(Int), one(Undef)), "List[Int, Undef]"},
		{join(open(2, Int, ArrayRef), open(1, HashRef)), "List[Int | HashRef, ArrayRef?]"},
		{inARow(open(0, Int), one(ArrayRef)), "List[Int | ArrayRef, ArrayRef?]"},
		{inARow(anyList, one(Int)), "List[Scalar...]"},
		{nine, "List[Int, Int, Int, Int, Int, Int, Int, Int, ArrayRef...]"},
		{inARow(one(Int), Type{}), "None"},
	} {
		if got := c.got.String(); got != c.want {
			t.Errorf("got %s, want %s", got, c.want)
		}
	}
}

// TestNotDone: what is not lowered yet has the widest type, and may have written what it names.
func TestNotDone(t *testing.T) {
	holds(t, map[string]string{
		"an eval block":                        "my ( $x, $y ) = ( 1, 1 );\nmy $got = eval { $x = [] };\n#: $x  ArrayRef\n#: $y  Int\n#: $got  ArrayRef",
		"an eval string":                       "my ( $x, $y ) = ( 1, 1 );\neval $ARGV[0];\n#: $x  Scalar\n#: $y  Scalar",
		"an element is there before a default": "my @l = ( 1, 2 );\n$l[3] //= $l[-1];\n#: $l[3]  Undef",
		"an element is there before a sum":     "my @l = ( 1, 'a' );\nmy $x;\n$l[3] .= $x = $l[-1];\n#: $x  Undef",
		"an element with a default":            "my @l = ( $ARGV[0] );\n$l[0] //= 1;\n#: $l[0]  Str",
		"a block for a sub":                    "my ( $x, $y, $z ) = ( 1, 1, 1 );\nsub twice :prototype(&@) { my $c = shift; $c->() for @_ }\ntwice { $x = []; $z = {}; return } 1, 2;\n#: $x  Int | ArrayRef\n#: $y  Int\n#: $z  Int | HashRef",
		"a block for a sub of a module":        "use List::Util 'first';\nmy ( $x, $y, $z ) = ( 1, 1, 1 );\nmy $r = first { $x = $_; $x = []; $y } $z;\n#: $x  Scalar\n#: $y  Int\n#: $z  Scalar",
		"a defer":                              "use feature 'defer';\nmy $x = 1;\n{ defer { $x = [] } $x = 2 }\n#: $x  ArrayRef",
		"a question in it":                     "eval {\n    my $x = 1;\n#: $x  Int\n};",
		"a jump out of it":                     "my $x = 1;\nfor (1) { eval { last }; $x = [] }\n#: $x  Int | ArrayRef",
	})
}

// TestJumps: the ways out of what is no loop of its own, and of code that is not followed.
func TestJumps(t *testing.T) {
	holds(t, map[string]string{
		"last out of a map":           "my $x = 1;\nfor (1) { my @l = map { $x = []; last } 1; $x = {} }\n#: $x  ArrayRef",
		"next out of a grep":          "my $x = 1;\nwhile (@ARGV) { my @l = grep { $x = []; next } 1; $x = {} }\n#: $x  Int | ArrayRef",
		"last out of a map of one":    "my $x = 1;\nfor (1) { my @l = map +( $x = [], last ), 1; $x = {} }\n#: $x  ArrayRef",
		"a label on a modifier for":   "my $x = 1;\nL: do { $x = []; do { last L } } for 1 .. 2;\n#: $x  Int | ArrayRef",
		"a label on a modifier while": "my $x = 1;\nL: do { { $x = []; last L } } while 1;\n#: $x  None",
		"a string that leaves":        "my $x = 1;\nwhile (1) { $x = []; eval 'last'; $x = {} }\n#: $x  Scalar",
		"an s///ee that leaves":       "my ( $x, $s ) = ( 1, 'last' );\nwhile (1) { $s =~ s/(last)/$1/ee }\n#: $x  Scalar",
		"a call that leaves":          "my $x = 1;\nsub f { no warnings; last }\nwhile (1) { $x = []; f(); $x = {} }\n#: $x  ArrayRef",
		"a goto back":                 "my ( $x, $n ) = ( 1, 0 );\nmy $r = \\my $y;\nL: if ($n) { $x = 2; $$r = [];\n#: $x  Int | ArrayRef\n}\n$r = \\$x;\n$n++;\ngoto L if $n < 2;",
		"a goto out of a sub":         "my $x = 1;\nno warnings;\nsub f { $x = []; goto L }\nf();\n$x = {};\nL: my $y = $x;\n#: $y  Undef | Int | ArrayRef",
		"a goto that is computed":     "my $x = 1;\nif ( $ARGV[0] ) { $x = []; goto( ('L')[0] ) }\n$x = {};\nL: my $y = $x;\n#: $y  Undef | Int | ArrayRef | HashRef",
		"a goto to a label":           "my $x = 1;\nif ( $ARGV[0] ) { $x = []; goto L }\n$x = {};\nL: my $y = $x;\n#: $y  ArrayRef | HashRef",
	})
}

// TestDying: what catches a die finds what was written up to each point that may die, and nothing else.
func TestDying(t *testing.T) {
	holds(t, map[string]string{
		"a chomp of undef":        "my ( $n, $z ) = ( undef, 1 );\neval { use warnings FATAL => 'all'; chomp( my $q = $n ); $z = [] };\n#: $z  Int | ArrayRef",
		"a chop of undef":         "my ( $n, $q ) = ( undef, 1 );\neval { use warnings FATAL => 'all'; chop( $q = $n ); $q = 's' };\n#: $q  Undef | Str",
		"a tr of undef":           "my ( $n, $z ) = ( undef, 1 );\neval { use warnings FATAL => 'all'; ( my $q = $n ) =~ tr/a/b/; $z = [] };\n#: $z  Int | ArrayRef",
		"nothing dies":            "my $x = 1;\neval { $x = 'a'; $x = [] };\n#: $x  ArrayRef",
		"between two writes":      "my $x = 1;\neval { $x = 'a'; die if @ARGV; $x = [] };\n#: $x  Str | ArrayRef",
		"it writes and dies":      "my $x = 1;\nsub f { $x = {}; die if @ARGV; $x = 'a' }\neval { $x = []; f() };\n#: $x  Str | ArrayRef | HashRef",
		"one inside another":      "my $x = 1;\neval { eval { $x = 'a'; die }; $x = []; die };\n#: $x  ArrayRef",
		"a reference that is one": "my $x = 1;\nmy $r = [1];\nmy $s = @ARGV ? [1] : 1;\neval { $x = 'a'; my $l = [@$r]; $x = []; $l = [@$s]; $x = {} };\n#: $x  ArrayRef | HashRef",
		"a value that is none":    "my $x = 1;\neval { $x = {}; my $y = ( @ARGV ? 1 : [] )->[0]; $x = [] };\n#: $x  ArrayRef | HashRef",
		"a read-only value":       "my $x = 1;\nfor my $e (1) { eval { $x = []; $e = 2; $x = {} } }\n#: $x  ArrayRef | HashRef",
		"a handler":               "my $x = 1;\nlocal $SIG{ALRM} = sub { die };\neval { $x = {}; $x = []; 1 };\n#: $x  Int | ArrayRef | HashRef",
		"a warning":               "use warnings FATAL => 'all';\nmy $x = 1;\neval { $x = 'a'; my $h = { $ARGV[0] => 1 }; $x = [] };\n#: $x  Str | ArrayRef",
		"a jump to no label":      "my $x = 1;\nno warnings;\neval { $x = 'a'; next if @ARGV; $x = [] };\n#: $x  Str | ArrayRef",
		"a yada":                  "my $x = 1;\neval { $x = 'a'; ...; $x = [] };\n#: $x  Str",
		"asking makes a scalar":   "my ( $x, $y );\nmy $d = defined $$x;\n#: $x  ScalarRef\neval { my $z = $$y };\n#: $y  Undef | ScalarRef",
		"what a call proves":      "my $f = @ARGV ? sub { 1 } : undef;\n$f->( my $x = $f );\n#: $f  CodeRef\n#: $x  Undef | CodeRef",
		"and does not":            "my $f = sub { 1 };\n$f->( $f = undef );\n#: $f  None",
	})
}

// TestLocal: what a package variable had is there again after the scope, whatever way that is left.
func TestLocal(t *testing.T) {
	holds(t, map[string]string{
		"to the end":             "our $g = 1;\n{ local $g = [];\n#: $g  ArrayRef\nlocal $g;\n#: $g  Undef\n}\n#: $g  Int",
		"of itself":              "our $g = 1;\n{ local $g = $g;\n#: $g  Int\n}",
		"by a die":               "our $g = 1;\neval { local $g = []; die if @ARGV; $g = {} };\n#: $g  Int",
		"seen by a sub":          "our $g = 1;\nmy $x;\nsub f { $x = $g }\n{ local $g = []; f() }\n#: $x  Undef | Int | ArrayRef\n#: $g  Int",
		"by last":                "our $g = 1;\n{ local $g = []; last if @ARGV; }\n#: $g  Undef | Int | ArrayRef",
		"by return in an eval":   "our $g = 1;\neval { local $g = []; return };\n#: $g  Undef | Int | ArrayRef",
		"by last out of a call":  "our $g = 1;\nno warnings;\nsub f { last }\n{ local $g = []; f() }\n#: $g  Undef | Int | ArrayRef",
		"only perhaps":           "our $g = 1;\n{ local $g = [] if @ARGV;\n#: $g  Undef | Int | ArrayRef\n}",
		"written by a reference": "our $g = 1;\nmy $r = \\$g;\n{ local $g = 'a'; $$r = [] }\n#: $g  Undef | Str | ArrayRef",
	})
}

// TestCalled: a call runs the subs that it leads to, and no other.
func TestCalled(t *testing.T) {
	holds(t, map[string]string{
		"another":              "my $x = 1;\nsub f { 1 }\nmy $g = sub { $x = [] };\nf();\n#: $x  Int\n$g->();\n#: $x  Int | ArrayRef",
		"by another":           "my $x = 1;\nsub f { g() }\nsub g { $x = [] }\nf();\n#: $x  Int | ArrayRef",
		"one that it is given": "my $x = 1;\nsub f { $_[0]->() }\nf(sub { $x = [] });\n#: $x  Int | ArrayRef",
		"no jump out of it":    "my $x = 1;\nsub f { 1 }\nfor (1) { $x = []; f(); $x = {} }\n#: $x  HashRef",
		"what is pushed":       "my @l = 1;\nfor my $x (@l) { push @l, [] if @l < 3;\n#: $x  Int | ArrayRef\n}",
	})
}

// TestWanted: `wantarray` says what the calls that lead to it ask for, and what a sub gives in one context is not what it
// gives in another.
func TestWanted(t *testing.T) {
	const sub = "my $w;\nsub f { $w = wantarray ? [] : defined(wantarray) ? 1 : 'a'; $w }\n"
	holds(t, map[string]string{
		"a scalar":               sub + "my $x = f();\n#: $x  Int\n#: $w  Undef | Int",
		"a list":                 sub + "my ($x) = f();\n#: $x  ArrayRef",
		"nothing":                sub + "f();\n#: $w  Undef | Str",
		"two calls":              sub + "f();\nmy $x = f();\n#: $x  Str\n#: $w  Undef | Str",
		"the last of a sub":      sub + "sub g { f() }\nmy ($x) = g();\n#: $x  ArrayRef",
		"of either":              "sub f { return wantarray ? [] : 1 }\nsub g { f() }\nmy ($x) = g();\nmy $y = g();\n#: $x  ArrayRef\n#: $y  Int",
		"the last by a variable": "my $f = sub { return wantarray ? [] : 1 };\nsub g { $f->() }\nmy $x = g();\n#: $x  Int",
		"the last is a slice":    "sub f { ( ( $ARGV[0] ? 1 : () ) )[0] }\nmy ( $x, $y ) = ( f(), 'a' );\n#: $x  Undef | Str\n#: $y  Undef | Str",
		"goto":                   sub + "sub g { goto &f }\nmy $x = g();\n#: $x  Int",
		"far inside":             "sub f { return wantarray ? [] : 1 }\nsub g { " + strings.Repeat("return do { 1; ", 6) + "f()" + strings.Repeat(" }", 6) + " }\nmy $x = g();\n#: $x  Scalar",
		"in a loop":              sub + "sub g { for (1) { f() } }\nmy $x = g();\n#: $w  Undef | Str",
		"the last of an eval":    sub + "sub g { eval { f() } }\nmy ($x) = g();\n#: $x  Undef | ArrayRef",
		"in an eval":             "sub f { my $x = eval { wantarray ? [] : 1 }; $x }\nmy ($y) = f();\n#: $y  Int",
		"an eval alone":          "my $x = 1;\nsub f { eval { $x = wantarray // [] }; 1 }\nmy ($y) = f();\n#: $x  Int | ArrayRef",
		"in a sort block":        "my $x = 1;\nsub f { my @l = sort { $x = wantarray // []; 0 } 1, 2; 1 }\nmy ($y) = f();\n#: $x  Int | ArrayRef",
		"one that others call":   "our $x;\nsub f { $x = wantarray ? [] : 1 }\nf();\nnosuch->can('f');\nmy $c = \\&{'f'};\n$c->();\n#: $x  Scalar",
		"one that nobody calls":  "sub f { my $x = wantarray ? [] : 1;\n#: $x  Int | ArrayRef\n}",
		"of the file":            "my $x = wantarray;\n#: $x  Undef | True | False",
	})
}

// TestBlessedLater: that a value is no object holds until another reference to it is blessed.
func TestBlessedLater(t *testing.T) {
	const not = "if ( defined builtin::blessed($r) ) { } else {\n"
	holds(t, map[string]string{
		"a copy":              "my $r = sub { 1 };\n" + not + "my $q = $r;\nbless $r, 'K';\n#: $q  CodeRef | Blessed[Ref[Code]]\n}",
		"what was tested":     "my $r = sub { 1 };\nmy $q = $r;\n" + not + "bless $q, 'K';\n#: $r  CodeRef | Blessed[Ref[Code]]\n}",
		"an element":          "my $r = [];\n" + not + "my $h = [$r];\nbless $r, 'K';\n#: $h->[0]  ArrayRef | Blessed[Ref[Array]]\n}",
		"by outside code":     "use Unread;\nmy $r = [];\nUnread->f( [$r] );\n" + not + "Unread->g;\n#: $r  ArrayRef | Blessed[Ref[Array]]\n}",
		"one reference":       "my $x;\nmy $r = \\$x;\n" + not + "bless \\$x, 'K';\n#: $r  ScalarRef | Blessed[Ref[Scalar]] | Blessed[Ref[Glob]]\n}",
		"where some are tied": "use Tie::Scalar;\nmy $r = $ARGV[0] ? 1 : [];\nmy $q = $r;\n" + not + "bless $q, 'K' if ref $q;\n#: $r  Int | Ref\n}\ntie $ARGV[1]->[0], 'Tie::StdScalar';",
		"never":               "my $r = [];\n" + not + "#: $r  ArrayRef\n}",
		"as it is made":       "my $r = $ARGV[0] ? [] : bless [], 'K';\n" + not + "#: $r  ArrayRef\n}",
	})
}

// TestLeft: a defer and a finally run however their scope is left.
func TestLeft(t *testing.T) {
	const start = "use feature qw(defer try);\nno warnings;\nmy $x = 1;\n"
	const runs = "\n#: $x  Int | ArrayRef"
	holds(t, map[string]string{
		"a return":              start + "sub f { defer { $x = [] } return 5 }\nf();" + runs,
		"by a call":             start + "sub g { $x = [] }\nsub f { defer { g() } return 5 }\nf();" + runs,
		"a return of nothing":   start + "my $f = sub { defer { $x = [] } $x = 'a'; return };\n$f->();\n#: $x  Str | ArrayRef",
		"a finally":             start + "my @log;\nsub f { try { return 1 } catch ($e) { } finally { push @log, 'done' } }\nf();\n#: $log[0]  Undef | Str",
		"a return in a loop":    start + "sub f { defer { $x = [] } for ( 1, 2 ) { return } }\nf();" + runs,
		"a name, by strict":     "use strict; my $m = \"f\"; my $x = exists &$m;\n#: $m  Str\nsub f { 1 } sub g { goto &$m } eval { g() };\n#: $m  Str",
		"a goto to a sub":       start + "my $y;\nsub g { $y = $x }\nsub f { defer { $x = [] } goto &g }\nf();\n#: $x  Scalar\n#: $y  Scalar",
		"what a goto passes on": start + "sub g { $_[0] }\nsub f { defer { $x = [] } goto &g }\nmy $y = f($x);\n#: $y  Scalar",
		"an exit":               start + "sub f { defer { $x = [] } exit }\nf() if $ARGV[0];\nEND {\n#: $x  Undef | Int | ArrayRef\n}",
		"a last in an eval":     start + "for ( 1, 2 ) { defer { $x = [] } eval { last } }\n#: $x  Scalar",
		"a next in an eval":     start + "for ( 1, 2 ) { defer { $x = [] } eval { next } }\n#: $x  Scalar",
		"a return in an eval":   start + "eval { defer { $x = [] } return 1 };\n#: $x  Scalar",
		"a last in a sub":       start + "sub f { last }\nfor ( 1, 2 ) { defer { $x = [] } f() }\n#: $x  Scalar",
		"what was given back":   start + "sub f { my $r = 1; defer { $r = [] } return $r }\nmy $y = f();\n#: $y  Int",
	})
}

// TestGrowing: a foreach over an array and nothing else takes what is put there while it runs.
func TestGrowing(t *testing.T) {
	const later = " }\nmy $z = $q[2];\n#: $z  Undef | ArrayRef"
	holds(t, map[string]string{
		"a push":          "my @q = (1);\nfor my $i (@q) { push @q, [] if @q < 3;" + later,
		"by a reference":  "my @q = (1);\nmy $r = \\@q;\nfor my $i (@$r) { push @q, [] if @q < 3;" + later,
		"an unshift":      "my @q = (1);\nfor my $i (@q) { unshift @q, [] if @q < 3; }\nmy $z = $q[2];\n#: $z  Undef | Int | ArrayRef",
		"in a call":       "my @q = (1);\nsub more { push @q, [] if @q < 3 }\nfor my $i (@q) { more(); }\nmy $z = $q[2];\n#: $z  Undef | Int | ArrayRef",
		"in brackets":     "my @q = (1);\nfor my $i ( (@q) ) { push @q, [] if @q < 3;" + later,
		"of one argument": "my @dirs = shift // 'a';\nfor my $d (@dirs) { push @dirs, \"$d/a\" if @dirs < 6 }\nmy $z = $dirs[3];\n#: $z  Undef | Str",
		"in a hash":       "my $h = { q => [1] };\nfor my $i ( @{ $h->{q} } ) { push @{ $h->{q} }, [] if @{ $h->{q} } < 3 }\nmy $z = $h->{q}[2];\n#: $z  Undef | Int | ArrayRef",
		"in a list":       "my @q = (1);\nmy @e;\nfor my $i ( @q, @e ) { push @q, [] if @q < 3 }\nmy $z = $q[2];\n#: $z  Undef",
		"its arguments":   "my $n = 0;\nsub f { for my $i (@_) { $n++; push @_, 1 if @_ < 4; $n = [] if $n == 3 } }\nf(1);\n#: $n  Int | Inf | ArrayRef",
		"nothing there":   "my @q;\nfor my $i (@q) { push @q, [] }\nmy $z = $q[0];\n#: $z  Undef",
		"two at a time":   "my @q = ( 1, 2 );\nfor my ( $i, $j ) (@q) { push @q, [], [] if @q < 5;" + later,
	})
}

// TestLastOfAValue: what stands last in a block that gives a value is called in the context of that.
func TestLastOfAValue(t *testing.T) {
	const start = "use feature qw(defer try);\nno warnings;\nmy $w = [];\nsub ctx { $w = wantarray; 5 }\n"
	holds(t, map[string]string{
		"a try":                       start + "my $z = do { try { ctx() } catch ($e) { } };\n#: $w  False | ArrayRef\n#: $z  Scalar",
		"a try in a list":             start + "my @z = do { try { ctx() } catch ($e) { } };\n#: $w  True | ArrayRef",
		"a catch":                     start + "my $z = do { try { die } catch ($e) { ctx() } };\n#: $w  False | ArrayRef",
		"a try in a try":              start + "my $z = eval { try { try { ctx() } catch ($e) { } } catch ($e) { } };\n#: $w  False | ArrayRef",
		"a try with a finally":        start + "my $z = do { try { ctx() } catch ($e) { } finally { 1 } };\n#: $w  False | ArrayRef",
		"a finally":                   start + "my $z = do { try { 1 } catch ($e) { } finally { ctx() } };\n#: $w  Undef | ArrayRef",
		"a try in a map":              start + "my @z = map { try { ctx() } catch ($e) { } } 1;\n#: $w  True | ArrayRef",
		"a try in an if":              start + "my $z = do { if ( $ARGV[0] ) { try { ctx() } catch ($e) { } } };\n#: $w  False | ArrayRef",
		"a package":                   start + "my $z = do { package Q { main::ctx() } };\n#: $w  False | ArrayRef",
		"a package, last in a sub":    start + "sub t { package Q { main::ctx() } }\nmy $z = t();\n#: $w  False | ArrayRef",
		"before a sub":                start + "my $z = do { ctx(); sub zz { } };\n#: $w  False | ArrayRef\n#: $z  Int",
		"before a sub, in a list":     start + "my @z = do { ctx(); sub zz { } };\n#: $w  Undef | ArrayRef",
		"before a package, in a list": start + "my @z = do { main::ctx(); package Q; };\n#: $w  True | ArrayRef",
		"before a defer":              start + "my $z = do { ctx(); defer { 1 } };\n#: $w  Undef | ArrayRef",
		"in a loop":                   start + "my $z = do { for (1) { ctx() } };\n#: $w  Undef | ArrayRef",
	})
}

// TestMatchOfAQr: a qr// that something is matched to is a pattern, and not what the match gives.
func TestMatchOfAQr(t *testing.T) {
	holds(t, map[string]string{
		"a truth":     "my $x = $ARGV[0] =~ qr/z/;\n#: $x  True | False",
		"its groups":  "my ($x) = 'ab' =~ qr/(b)/;\n#: $x  Undef | Str",
		"not matched": "my $x = 'ab' !~ qr/b/;\n#: $x  True | False",
		"in an if":    "my $x = 1;\nif ( 'ab' =~ qr/z/i ) { $x = [] }\n#: $x  Int | ArrayRef",
		"its code":    "my $y = 1;\nmy $x = 'ab' =~ qr/a(?{ $y = [] })/;\n#: $x  True | False\n#: $y  Int | ArrayRef",
		"alone":       "my $x = qr/z/;\n#: $x  Regex",
	})
}

// TestPositions: a list keeps its positions, and a hash its keys, where they are known.
func TestPositions(t *testing.T) {
	holds(t, map[string]string{
		"a slice":                   "my @a = ( 1, [], 'abc' );\nmy ( $x, $y ) = @a[ 1, 0 ];\n#: $x  ArrayRef\n#: $y  Int",
		"a slice in a scalar":       "my @a = ( 1, [], 'abc' );\nmy $x = @a[ 0, 1 ];\n#: $x  ArrayRef",
		"a slice of a hash":         "my %h = ( a => 1, b => [] );\nmy ( $x, $y ) = @h{ 'b', 'c' };\n#: $x  Undef | ArrayRef\n#: $y  Undef",
		"a slice by a reference":    "my $r = { a => 1, b => [] };\nmy ( $x, $y ) = ( @$r{qw(b a)}, 1 );\n#: $x  Undef | ArrayRef\n#: $y  Undef | Int",
		"a slice that is written":   "my @a = ( 1, 2, 3 );\n@a[ 0, 1 ] = ( [], {} );\n#: $a[0]  ArrayRef\n#: $a[2]  Int",
		"a slice with a sub's key":  "my @a = ( 1, [] );\nmy ( $x, $y ) = @a[ 0, $ARGV[0] ];\n#: $x  Undef | Int | ArrayRef",
		"of a list":                 "my ( $x, $y, $z ) = ( 1, [], 'a' )[ 1, 0, 7 ];\n#: $x  ArrayRef\n#: $y  Int\n#: $z  Undef",
		"of a list, twice the same": "sub f { my $t = \"a$ARGV[0]\"; $t }\nmy ( $x, $y ) = ( f() )[ 0, 0 ];\n#: $x  Undef | Str\n#: $y  Undef | Str",
		"of a list, from its end":   "my ( $x, $y ) = ( 1, [] )[ -1, 0 ];\n#: $x  Undef | Int | ArrayRef\n#: $y  Int",
		"of an empty list":          "my ( $x, $y ) = ( ()[ 0, 1 ], [] );\n#: $x  ArrayRef\n#: $y  Undef",
		"of one that may be empty":  "my @e = 1;\npop @e if $ARGV[0];\nmy ($x) = ( ( @e, () )[0], [] );\n#: $x  Undef | Int | ArrayRef",
		"reverse":                   "my ( $x, $y, $z ) = reverse 1, [];\n#: $x  Int | ArrayRef\n#: $z  Undef",
		"reverse of nothing":        "$_ = 'a';\nmy ($x) = reverse;\n#: $x  Undef",
		"sort of what may be empty": "my @e = 1;\npop @e if $ARGV[0];\nmy ($x) = sort { $a <=> $b } @e;\n#: $x  Undef | Int",
		"sort of one":               "my $x = 1;\nmy @l = sort { $x = []; 0 } 1;\n#: $x  Int",
		"sort of what may be one":   "my $x = 1;\nmy @l = sort { $x = []; 0 } 1, ( $ARGV[0] ? 2 : () );\n#: $x  Int | ArrayRef",
		"sort that writes":          "my ($x) = sort { $a = []; 0 } $ARGV[0] + 1, 2;\n#: $x  Num | Inf | NaN | ArrayRef",
		"grep":                      "my ($x) = grep { 1 } 1, 2;\n#: $x  Undef | Int",
		"a hash in a hash":          "my %d = ( a => 1 );\nmy %h = ( %d, n => [] );\n#: $h{n}  Undef | Int | ArrayRef\n#: $h{a}  Undef | Int",
		"a hash behind an odd list": "my %d = ( a => 1 );\nmy %h = ( 'k', %d );\n#: $h{k}  Undef | Str",
		"matches of the whole":      "my ($x) = $ARGV[0] =~ /a/g;\n#: $x  Undef | Str\nfor my $e ( $ARGV[0] =~ /a/g ) {\n#: $e  Str\n}",
		"a match without a group":   "my ( $x, $y ) = $ARGV[0] =~ /a/;\n#: $x  Undef | Int\n#: $y  Undef",
		"an array in a pattern":     "my @p = ('(b)');\nmy ($x) = 'ab' =~ /@p/;\n#: $x  Undef | Str",
		"one in braces":             "my @p = ('(b)');\nmy ($x) = 'ab' =~ /@{p}/;\n#: $x  Undef | Str",
		"one of a package":          "our @p = ('(b)');\nmy ($x) = 'ab' =~ /@main::p/;\n#: $x  Undef | Str",
		"one and each match":        "my @p = ('a|(b)');\nmy ($x) = 'ab' =~ /@p/g;\n#: $x  Undef | Str",
		"an array in a string":      "my @p = ('b');\nmy $x = \"@p\";\nmy $y = 'b' =~ s/b/@p/r;\n#: $x  Str\n#: $y  Str",
		"a match with one":          "my ($x) = $ARGV[0] =~ /(a)/;\n#: $x  Undef | Str",
		"matches of a group":        "for my $e ( $ARGV[0] =~ /a|(b)/g ) {\n#: $e  Undef | Str\n}",
		"matches of what is kept":   "my $p = qr/a|(b)/;\nfor my $e ( $ARGV[0] =~ /$p/g ) {\n#: $e  Undef | Str\n}",
		"matches of the last again": "for my $e ( $ARGV[0] =~ //g ) {\n#: $e  Undef | Str\n}",
	})
}

// TestWritten: what a string is that has escapes, and what one has whose pieces an `s///e` replaced.
func TestWritten(t *testing.T) {
	for s, want := range map[string]string{
		`"a\t\n\r\f\b\a\e"`:          "a\t\n\r\f\b\a\x1b",
		`"\x41\x4g\x{7e}\60\0\1018"`: "A\x04g~0\x00A8",
		`"\\n\"\$x\@y\-\ "`:          "\\n\"$x@y- ",
		`'it\'s \\ \n \"'`:           `it's \ \n \"`,
		`q(a\)b\(c\\\x)`:             `a)b(c\\x`,
		`qq'\'a\t'`:                  "'a\t",
		`qq{\}\"}`:                   `}"`,
	} {
		if got, ok := constantString(s); !ok || got != want {
			t.Errorf("%s is %q, %v, want %q", s, got, ok, want)
		}
	}
	for _, s := range []string{`"\x{80}"`, `"\351"`, `"\400"`, `"\c["`, `"\N{U+41}"`, `"\Uab"`, `"\y"`, `"\x"`, `"$x"`, `"a@b"`, "`a`", `"a" . "b"`, "\"\\\u00e9\""} {
		if got, ok := constantString(s); ok {
			t.Errorf("%s is %q, want nothing", s, got)
		}
	}
	holds(t, map[string]string{
		"while the code of an s///e runs": "my $q = \\1;\nmy $p;\n$q =~ s/A/$p = $q; 1/e;\n#: $p  Undef | Str | ScalarRef",
		"by an s///e that dies":           "my $q = \\1;\neval { $q =~ s/A/die/e };\n#: $q  Str | ScalarRef",
		"a zero":                          "my $x = \"\\x30\" ? 1 : [];\n#: $x  ArrayRef",
		"a string":                        "my $x = 'a';\n$x =~ s/a/$x = []; 1/e;\n#: $x  Str",
		"an element":                      "my @a = ('a');\n$a[0] =~ s/a/@a = (); 1/e;\n#: $a[0]  Undef | Str",
		"what does not match":             "my $x = $ARGV[0] ? [] : 'a';\n$x =~ s/a/1/e;\n#: $x  Str | ArrayRef",
		"code that leaves":                "my $x = 'a';\nfor (1) { $x =~ s/a/$x = []; last/e }\n#: $x  Str | ArrayRef",
	})
}

// TestNamed: a parameter that is given by its name.
func TestNamed(t *testing.T) {
	const f = "use v5.44;\nuse feature 'signatures';\nno warnings;\nmy ( $p, $q );\nsub f ( $x, :$a1, :$b1 = 'd' ) { $p = $a1; $q = $b1; 1 }\n"
	holds(t, map[string]string{
		"each by its own":      f + "f( {}, b1 => 1, a1 => [] );\n#: $p  Undef | ArrayRef\n#: $q  Undef | Int",
		"by a name in a value": f + "my $n = 'a1';\nf( {}, b1 => 1, $n => [] );\n#: $p  Undef | ArrayRef",
		"from a list":          f + "my @l = ( {}, 'a1', [] );\nf(@l);\n#: $p  Undef | Str | ArrayRef | HashRef",
		"from a hash":          f + "my %h = ( a1 => [] );\nf( 1, %h );\n#: $p  Undef | ArrayRef",
		"from a hash too soon": f + "my %h = ( 1 => 'a1' );\nf( %h, [] );\n#: $p  Undef | Str | ArrayRef",
		"by another call":      f + "sub g { goto &f }\ng( {}, a1 => [] );\n#: $p  Undef | Str | ArrayRef | HashRef",
		"by both":              f + "sub h ( :$k ) { bless $k, 'K' }\nmy $r = [];\nnosuch(\\&h);\nh( k => $r );\n#: $r  ArrayRef | Blessed[Ref[Array]]",
		"by code unseen":       f + "nosuch(\\&f);\n#: $p  Scalar",
	})
}

// TestOtherNames: a write by another name for a variable, and by code that a call or a pattern runs.
func TestOtherNames(t *testing.T) {
	holds(t, map[string]string{
		"a hash that has another array":    "my $x = {};\nmy $y = $x;\n$y->{a}[1] = 5;\n$x->{a} = [undef, [1.5]];\nmy $z = $y->{a}[1];\n#: $z  Undef | Int | ArrayRef",
		"a key that may be the same":       "my $x = {};\nmy $k = 'a';\n$x->{a} = [1.5];\n$x->{$k} = ['s'];\nmy $z = $x->{a}[0];\n#: $z  Undef | Str",
		"->$*":                             "my $x = 1;\nmy $r = \\$x;\n$r->$* = [];\n#: $x  Int | ArrayRef",
		"foreach over ->$*":                "my $x = 1;\nmy $r = \\$x;\n$_ = [] for $r->$*;\n#: $x  Int | ArrayRef",
		"foreach over reverse":             "my ( $x, $y ) = ( 1, 1 );\nfor ( reverse $x, $y ) { $_ = [] }\n#: $x  Int | ArrayRef",
		"foreach over x":                   "my ( $x, $y, $n ) = ( 1, 1, 2 );\nfor ( ( $x, $y ) x $n ) { $_ = [] }\n#: $x  Int | ArrayRef",
		"a loop variable of a loop":        "my $x = 1;\nmy $r = \\$x;\nfor my $e ($$r) { $e = [] }\n#: $x  Int | ArrayRef",
		"lent by another sub":              "my $x = 1;\nour $r;\nsub f { $r = \\$x }\nf();\n$$r = [];\n#: $x  Int | ArrayRef",
		"lent later in a loop":             "my $x;\nour $r;\nfor (1, 2) { $x = 1; $$r = [];\n#: $x  Int | ArrayRef\n$r = \\$x }",
		"lent before a redo":               "my $x;\nour $r;\n{ $x = 1; $$r = [];\n#: $x  Int | ArrayRef\n$r = \\$x; redo if $ARGV[0] }",
		"a my in parentheses":              "my $r = \\my ( $x, $y );\n$x = 1;\n$$r = [];\n#: $x  Int",
		"what an array holds":              "my $x = 1;\nsub f { $x = 1; $_ = [] for splice @_, 0;\n#: $x  Int | ArrayRef\n}\nf($x);",
		"split":                            "my $x = 1;\nmy $re = qr/(?{ $x = [] })/;\nmy @l = split $re, 'ab';\n#: $x  Int | ArrayRef",
		"split by a pattern in a variable": "my $x = 1;\nmy $p = '(?{ $x = [] })';\nuse re 'eval';\nmy @l = split $p, 'ab';\n#: $x  Scalar",
		"a pattern in a variable":          "my $x = 1;\nmy $p = '(?{ $x = [] })';\nuse re 'eval';\n'a' =~ $p;\n#: $x  Scalar",
		"a sub that writes calls itself":   "my $x = 1;\nsub f { $x = 1; f() if $ARGV[0];\n#: $x  Int | ArrayRef\n$x = [] }",
		"vec":                              "my $x = 1;\nvec( $x, 0, 8 ) = 65;\n#: $x  Str",
		"a sort block writes":              "my ( $x, $y ) = ( 1, 1 );\nmy @l = sort { $a = []; 0 } $x, $y;\n#: $x  Int | ArrayRef",
		"a list assignment reads late":     "my ( $x, %h ) = 1;\n( $h{ do { $x = []; 1 } }, my $y ) = ( 0, $x );\n#: $y  ArrayRef",
		"a pattern kept":                   "my $x = 1;\nmy $re = qr/(?{ $x = [] })/;\nmy $y = $x;\n'a' =~ $re;\n#: $y  Int\n#: $x  Int | ArrayRef",
		"a pattern made at run time":       "my $x = 1;\nmy $p = '(?{ $x = [] })';\nuse re 'eval';\n'a' =~ /$p/;\n#: $x  Scalar",
		"an s/// writes":                   "my $x = [];\n$x =~ s/a/b/;\n#: $x  Str | ArrayRef",
		"an s///ee writes":                 "my ( $x, $s ) = ( 1, 'a' );\n$s =~ s/a/'$x = []'/ee;\n#: $x  Scalar",
		"a sub called early":               "f();\nmy $x = 1;\nsub f {\n#: $x  Undef | Int\n}",
		"a sub that calls itself":          "sub f {\n    my $x = 1;\n    my $g = sub { $x = [] };\n    f() if $ARGV[0];\n    $g->();\n#: $x  Int | ArrayRef\n}",
		"a format writes where it runs":    "my $x = 1;\nformat STDOUT =\n@<<\n$x = [], $x\n.\nmy $y = $x;\nwrite;\n#: $y  Int\n#: $x  Scalar",
		"a turn that ends early":           "my ( $s, $n ) = 1;\nfor my ( $x, $y ) ( 1, 2, 3 ) { ( $s, $y ) = ( 'a', 'b' );\n#: $y  Undef | Str\n}",
		"an element a loop is on":          "my @l = 1;\nfor my $x (@l) { $x = []; $l[0] = 5;\n#: $x  Int | ArrayRef\n}",
		"a package variable a loop is on":  "our $y = 1;\nfor my $x ($y) { $x = []; $y = 5;\n#: $x  Int | ArrayRef\n}",
		"a loop on what another is on":     "my @l = 1;\nfor my $x (@l) { $x = []; $_ = 5 for reverse @l;\n#: $x  Int | ArrayRef\n}",
		"a sub writes what a loop is on":   "my @l = 1;\nmy $f = sub { $l[0] = 5 };\nfor my $x (@l) { $x = []; $f->();\n#: $x  Int | ArrayRef\n}",
		"in a sub in a loop":               "my @l = 1;\nfor my $x (@l) { sub { $x = []; $l[0] = 5;\n#: $x  Int | ArrayRef\n}->() }",
		"a variable or an element":         "my @l = 1;\nmy $x = [];\n( $ARGV[0] ? $x : $l[0] ) = 5;\n#: $x  Int | ArrayRef",
		"an element made a container":      "my @l = 1;\nfor my $x (@l) { $x = undef; $l[0][0] = 5;\n#: $x  Undef | Int | ArrayRef\n}",
		"a glob by two names":              "for my $x (*STDOUT) { for my $y ($x) { $x = 1;\n#: $y  Scalar\n} }",
		"a glob itself":                    "for my $x (*STDOUT) { $x = [];\n#: $x  Scalar\n}",
		"a module's time":                  "use Unread qw(time);\nmy $x = time;\n#: $x  Scalar",
		"a builtin after a module":         "use Unread;\nmy $x = time;\n#: $x  Int",
		"a name written before it is read": "my ( $x, $y ) = ( undef, [] );\nmy ($z) = ( ( $x, 1 )[0], $x = [] );\n#: $z  Undef | ArrayRef\n( ( $x = {} ) ? $y : $y ) = ( $ARGV[0] ? $x : 1 );\n#: $y  Int | ArrayRef | HashRef",
		"a do copies":                      "my ( $x, $y ) = 1;\n( ( $x = undef ) ? $y : $y ) = do { 1; $x };\n#: $y  Undef | Int",
		"a write to one in parentheses":    "my ( $x, $y, $z ) = ( [], [], [] );\n( $ARGV[0] ? $x : $y ) .= 'a';\n($z) x= 3;\n#: $x  Str | ArrayRef\n#: $z  Scalar",
		"a loop over substr":               "my $x = [];\nfor ( substr( $x, 0, 1 ) ) { $_ = {};\n#: $_  Str | HashRef\n}\n#: $x  Str | ArrayRef | HashRef",
		"a loop over vec":                  "my ( $x, $y ) = ( [], 1 );\nfor ( vec( $x, 0, 8 ), $y ) { $_ = 5 }\n#: $x  Str | ArrayRef\n#: $y  Str",
		"a loop over reverse substr":       "my $x = [];\n$_ = 5 for reverse substr( $x, 0, 1 );\n#: $x  Str | ArrayRef",
		"a substr on one side":             "my ( $x, $y ) = ( [], 1 );\n( $ARGV[0] ? substr( $x, 0, 1 ) : $y ) = 5;\n#: $x  Str | ArrayRef",
		"(*{ in a pattern":                 "my $x = 1;\n'a' =~ /a(*{ $x = [] })/;\n#: $x  Int | ArrayRef",
		"(*{ in a pattern kept":            "my $x = 1;\nmy $re = qr/(*{ $x = [] })/;\nmy $y = $x;\n'a' =~ $re;\n#: $y  Int\n#: $x  Int | ArrayRef",
		"code in m''":                      "my $x = 1;\n'a' =~ m'a(?{ $x = [] })';\n#: $x  Int | ArrayRef",
		"a copy of a pattern is blessed":   "my $x = qr/a/;\nmy $y = $x;\nbless $y, 'K';\n#: $x  Blessed[Ref]",
	})
}

// TestImports: what a module that could not be read is asked for may take the place of a builtin.
func TestImports(t *testing.T) {
	all := "my ( $t, $l ) = ( time, length 'a' );\n#: $t  Scalar\n#: $l  Scalar"
	holds(t, map[string]string{
		"several words":      "use Unread qw(time length);\n" + all,
		"a list":             "use Unread ( 'time', 'length' );\n" + all,
		"words in a list":    "use Unread ( qw(time), 'length' );\n" + all,
		"after a version":    "use Unread 1.0 qw(time length);\n" + all,
		"other names":        "use Unread qw(oct other $scalar);\nmy $x = time;\n#: $x  Int",
		"nothing":            "use Unread ();\nmy $x = time;\n#: $x  Int",
		"a tag":              "use Unread ':all';\n" + all,
		"a tag among words":  "use Unread qw(abs :all);\n" + all,
		"an option":          "use Unread 'abs', -foo => [1];\n" + all,
		"substr after all":   "use Unread map { $_ } 'abs';\nmy $s = 'abc';\nfor my $r (substr($s, 1, 1)) {\n$r = undef;\n#: $r  Undef | Str\n}",
		"names worked out":   "use Unread map { $_ } 'abs';\n" + all,
		"one worked out":     "use Unread 'abs', lc 'TIME';\n" + all,
		"in a sub":           "sub f { use Unread qw(time length) }\n" + all,
		"in a gap":           "eval { use Unread qw(time length); 1 };\n" + all,
		"in a phaser":        "BEGIN { eval { use Unread qw(time length); 1 } }\n" + all,
		"no word of its own": "use Unread ':all';\nmy $x = defined $ARGV[0];\n#: $x  True | False",
		"what it takes over": "use Unread ':all';\nmy ( $r, $g, $p, $f, $n ) = ( scalar <STDIN>, scalar <*.c>, scalar `ls`, __FILE__, not 1 );\n#: $r  Scalar\n#: $g  Scalar\n#: $p  Scalar\n#: $f  Scalar\n#: $n  Scalar",
		"CORE:: keeps it":    "use Unread ':all';\nmy $x = CORE::time;\n#: $x  Int",
		"not as a test":      "use Unread ':all';\nmy $x = 1;\nif ( not $x ) {\n#: $x  Scalar\n}",
		"reftype by a tag":   "use Unread ':all';\nuse Scalar::Util;\nmy $x = $ARGV[0] ? 1 : [];\nif ( reftype($x) eq 'ARRAY' ) {\n#: $x  Scalar\n}",
		"one put together":   "use Unread 'ti' . 'me', 'length';\n" + all,
		"use re":             "use re 'eval';\nmy $m;\neval q{$m = 1};\n#: $m  Scalar",
		"for every package":  "BEGIN { no strict 'refs'; *{\"CORE::GLOBAL::time\"} = sub { [] } }\nmy $x = time;\nmy $y = sleep 0;\n#: $x  Scalar\n#: $y  Int",
		"a worked out name":  "BEGIN { no strict 'refs'; my $n = 'time'; *{\"CORE::GLOBAL::$n\"} = sub { [] } }\nmy $x = time;\n#: $x  Scalar",
		"from the same file": "BEGIN { package M; $INC{'M.pm'} = 1; require Exporter; our @ISA = 'Exporter'; our @EXPORT = 'time'; sub time { [] } }\nuse M;\nmy $x = time;\nmy $y = sleep 0;\n#: $x  Scalar\n#: $y  Int",
		"import in BEGIN":    "BEGIN { require Time::gmtime; Time::gmtime->import }\nmy $x = gmtime 0;\n#: $x  Scalar",
		"use if":             "use if $], 'Unread', 'time';\nmy $x = time;\n#: $x  Scalar",
		"a method's name":    "sub C::time { [] }\nmy $x = time;\n#: $x  Int",
		"ref as a test":      "use Unread ':all';\nmy $x = $ARGV[0] ? 1 : [];\nif ( ref $x ) {\n#: $x  Scalar\n}",
		"blessed as a test":  "use Unread qw(reftype);\nuse Scalar::Util;\nmy $x = $ARGV[0] ? 1 : [];\nif ( reftype($x) eq 'ARRAY' ) {\n#: $x  Scalar\n}",
	})
}

// TestInteger: `use integer` holds as far as a `my`, and in a sub inside it.
func TestInteger(t *testing.T) {
	holds(t, map[string]string{
		"holds":         "my $x = $ARGV[0];\nuse integer;\nmy ( $p, $q, $n, $c ) = ( $x + 1, 5 / 2, -$x, $x <=> 1 );\n#: $p  Int\n#: $q  Int\n#: $n  Str\n#: $c  Int",
		"of an object":  "use integer;\nsub f { my ($x) = @_; my $y = $x <=> 1;\n#: $y  Undef | Int | Blessed[Ref]\n}\nf( eval q{1} );",
		"not for all":   "use integer;\nmy ( $p, $q ) = ( 2 ** 0.5, abs 1.5 );\n#: $p  Num | Inf | NaN\n#: $q  Num",
		"in a block":    "{ use integer; }\nmy $x = 5 / 2;\n#: $x  Num",
		"given up":      "use integer;\n{ no integer; my $x = 5 / 2;\n#: $x  Num\n}\nmy $x = 5 / 2;\n#: $x  Int",
		"in a sub":      "use integer;\nsub f { my $x = 5 / 2;\n#: $x  Int\n}\nno integer;",
		"with an equal": "use integer;\nmy $x = 1.5;\n$x /= 2;\n#: $x  Int",
		"compares":      "use integer;\nmy $x = 1.5 < 1.7;\n#: $x  True | False",
	})
}

// TestConstantSubs: a sub that only gives a constant is that, and what it leaves out is no part of the program.
func TestConstantSubs(t *testing.T) {
	holds(t, map[string]string{
		"as an index":       "use constant NAME => 0;\nmy ( @x, %x ) = ( 'a', 1 );\n$x[NAME] = [];\n$x{NAME} = {};\n#: $x[0]  ArrayRef\n#: $x{NAME}  HashRef",
		"one":               "use constant A => 3;\nmy $x = A * 2;\n#: $x  Int",
		"several":           "use constant { A => 1, 'B' => 'b' };\nmy ( $x, $y ) = ( A + 1, B );\n#: $x  Int\n#: $y  Str",
		"of another":        "use constant A => 3;\nuse constant B => A << 2;\nmy $x = B / 4;\n#: $x  Int",
		"a sub":             "sub A :prototype() { 3 }\nsub B :prototype() { A; }\nmy ( $x, $y, $z ) = ( A / 3, B() / 3, main::A + 1 );\n#: $x  Int\n#: $y  Int\n#: $z  Int",
		"of its package":    "package P;\nuse constant A => 0;\npackage main;\nuse constant A => 1;\nmy $x = 1;\n$x = [] if A;\n#: $x  ArrayRef\n$x = 1 if P::A;\n#: $x  ArrayRef",
		"of a block":        "package P { use constant A => 0; }\nmy $x = 1;\n$x = [] if P::A;\n#: $x  Int",
		"in a sub":          "use constant A => 0;\nsub f { my $x = 1;\n$x = [] if A;\n#: $x  Int\n}",
		"left out":          "use constant A => 0;\nmy $x = 1;\nif (A) { $x = [];\n#: $x  None\n} else { $x = 'a' }\n#: $x  Str",
		"or":                "use constant A => 0;\nmy $x = 1;\nA and $x = [];\nA || ( $x = 'a' );\n#: $x  Str\nmy $y = A && $x;\n#: $y  Int",
		"unless":            "my $x = 1;\n$x = [] unless 1;\n#: $x  Int\n$x = 'a' if not 0;\n#: $x  Str",
		"a loop":            "use constant A => 1;\nmy $x = 1;\nwhile (A) { $x = []; last if $ARGV[0] }\n#: $x  ArrayRef",
		"a choice":          "use constant A => 0;\nmy $x = A ? 'a' : 1;\n#: $x  Int",
		"not one, twice":    "use constant A => 0;\nBEGIN { no warnings; *A = sub () { 1 } }\nmy $x = 1;\n$x = [] if A;\n#: $x  Int | ArrayRef",
		"not one, worked":   "use constant A => $ENV{A};\nmy $x = 1;\n$x = [] if A;\n#: $x  Int | ArrayRef",
		"not one, a list":   "use constant A => ( 1, 0 );\nmy $x = 1;\n$x = [] if (A)[1];\n#: $x  Int | ArrayRef",
		"not one, a sub":    "use v5.36;\nsub A () { 0 }\nmy $x = 1;\n$x = [] if A();\n#: $x  Int | ArrayRef",
		"with no number":    "my $x = 1 <=> 'nan';\n#: $x  Undef",
		"and with two":      "my ( $x, $y ) = ( 1 <=> 2, 7 % 4 );\n#: $x  Int\n#: $y  Int",
		"changed twice":     "my ( $x, $y ) = ( 1, 'a' );\n$x = 0 ? 1 : ( $x &&= $x++ );\n#: $y  Str\n$x = 0 || ( $x &&= $x++ );\n#: $y  Str",
		"one that returns":  "sub A :prototype() { return 1 }\nmy $x = 5;\n#: $x  Int",
		"one that exits":    "sub usage :prototype() { print STDERR 'a'; exit 1 }\nfor my $i ( 1, 2 ) { my $x = 'a';\n#: $x  Str\n}\nmy $x = 5;\n#: $x  Int",
		"one that dies":     "sub A :prototype() { die 'a' }\nsub B :prototype() { while (1) { return if $ARGV[0] } }\nmy $x = 5;\n#: $x  Int",
		"one that jumps":    "for my $i ( 1, 2 ) { sub A :prototype() { last } my $x = 5;\n#: $x  Int\n}\nmy $x = 5;\n#: $x  Int",
		"not one, BEGIN":    "use constant A => 0;\nBEGIN { no strict 'refs'; my $n = 'A'; *{\"main::$n\"} = sub () { 1 } }\nmy $x = 1;\n$x = [] if A;\n#: $x  Int | ArrayRef",
		"too big to tell":   "my $x = 1;\n$x = [] if 9007199254740993 != 9007199254740992;\n#: $x  Int | ArrayRef\nmy $y = 1;\n$y = [] if 1000000000000000 . '' eq '1e+15';\n#: $y  Int | ArrayRef",
		"one of two ways":   "my $x = shift;\nsub ok :prototype() { return 0 if !$x; 1 }\nmy $y = 1;\nif (ok) { } else { $y = [] }\n#: $y  Int | ArrayRef",
		"one in a loop":     "sub have :prototype() { for my $d ( 1, 2 ) { return 0 if $d == 2 } 1 }\nmy $y = 1;\n$y = [] if !have;\n#: $y  Int | ArrayRef",
		"one that evals":    "sub have :prototype() { eval { require No::Such; 1 } or return 0; 1 }\nmy $y = 1;\n$y = [] if !have;\n#: $y  Int | ArrayRef",
		"one that writes":   "my $why;\nsub check :prototype() { $why = 'bad'; 0 }\nif ( !check() ) { my $w = $why;\n#: $w  Undef | Str\n}",
		"one with more":     "sub A :prototype() { no warnings; 'x'; 3 }\nmy $x = 1;\n$x = [] if !A;\n#: $x  Int",
		"a my of a test":    "my $x = 'a' if @ARGV;\n@ARGV && ( my $y = 1 );\nmy $f = sub {\n#: $x  Undef | Str\n#: $y  Undef | Int\n};",
		"a my for a list":   "my $x = 1;\nmy $x = 'a' for @ARGV;\n#: $x  Undef\nmy $f = sub {\n#: $x  Undef | Str\n};",
		"a my in a closure": "my $x = 'a' if 0;\n1 || ( my $y = 1 );\nmy $z = 1 if 1;\nmy $f = sub {\n#: $x  Undef\n#: $y  Undef\n#: $z  Undef | Int\n};",
		"a my left out":     "my $x if 0;\n#: $x  Undef",
		"left out, a loop":  "my $x = 1;\nwhile (0) { $x = [] }\n#: $x  Int",
	})
}

// TestObjectConstants: what is written as a number may be an object, and a string too.
func TestObjectConstants(t *testing.T) {
	holds(t, map[string]string{
		"bigint":   "use bigint;\nmy ( $x, $y, $z ) = ( 5, 'a', hex 'ff' );\n#: $x  Scalar\n#: $y  Str\n#: $z  Scalar",
		"by a tag": "use Math::BigFloat ':constant';\nmy $x = 1.5;\n#: $x  Scalar",
		"strings":  "BEGIN { require overload; overload::constant( q => sub { [] } ) }\nmy ( $x, $y ) = ( 'a', \"b$ARGV[0]\" );\n#: $x  Scalar\n#: $y  Scalar",
	})
}

// TestSort: it gives what it is given, in each of its forms.
func TestSort(t *testing.T) {
	names := "my %h = ( ab => 1 );\nmy @a = ( 'x', 'y' );\nsub by { $a cmp $b }\nsub names { @a }\n"
	holds(t, map[string]string{
		"keys":                        names + "for my $k ( sort keys %h ) {\n#: $k  Str\n}\nmy ($x) = sort( keys %h );\n#: $x  Undef | Str",
		"after map":                   names + "my ($x) = sort map { \"q$_\" } 1, 2;\n#: $x  Undef | Str",
		"in reverse":                  names + "my ($x) = reverse sort keys %h;\n#: $x  Undef | Str",
		"by a sub":                    names + "my ($x) = sort by keys %h;\n#: $x  Scalar",
		"by one in a my":              names + "my $by = \\&by;\nmy ($x) = sort $by keys %h;\n#: $x  Scalar",
		"by a block":                  names + "my ($x) = sort { $b cmp $a } keys %h;\n#: $x  Undef | Str",
		"an array":                    names + "my ($x) = sort @a;\n#: $x  Str",
		"a call":                      names + "my ($x) = sort( names() );\n#: $x  Undef | Str\n($x) = sort( names(1), 2 );\n#: $x  Undef | Str\n($x) = sort +names(1);\n#: $x  Undef | Str",
		"by a writer":                 "sub by { $a .= 'x'; $a cmp $b }\nmy ($x) = sort by map { $_ + 1 } 1, 2;\n#: $x  Scalar\n($x) = sort { $a =~ s/1/a/; 0 } map { $_ + 1 } 1, 2;\n#: $x  Undef | Str",
		"by a loop":                   "my ( $p, $q ) = ( 5, 26 );\nmy ($x) = sort { s/\\d//g for $a, $b; $a cmp $b } $p, $q;\n#: $x  Str",
		"by a map":                    "sub by { map { $_ = \"$_ \" } $a, $b; 1 }\nmy ($x) = sort by map { $_ + 1 } 1, 2;\n#: $x  Scalar",
		"by a list":                   "my ($x) = sort { ( $a, $b ) = map { \"$_ \" } $a, $b; $a cmp $b } map { $_ + 1 } 1, 2;\n#: $x  Undef | Str",
		"by a call":                   "sub cut { $_[0] = 'q'; 1 }\nmy ($x) = sort { cut($a) } map { $_ + 1 } 1, 2;\n#: $x  Undef | Str",
		"by the names of the package": "no strict 'refs';\nmy ($x) = sort { $main'a = 'x'; 0 } map { $_ + 1 } 1, 2;\n#: $x  Scalar\n($x) = sort { ${\"a\"} = 'x'; 0 } map { $_ + 1 } 1, 2;\n#: $x  Undef | Str",
		"by the @_ around":            "sub by { $_[0] = 'q'; 0 }\nsub f { my @l = sort by 3, 2;\n#: $_[0]  Undef | Str\n}\nf(1);",
		"$a of a loop":                "sub f { $a = 'x' }\nfor $a ( map { $_ + 1 } 1, 2 ) { f();\n#: $a  Scalar\n}",
		"by fields":                   "my %h;\nmy ($x) = sort { $h{$a} <=> $h{$b} or lc($a) cmp lc $b or $a->[0] <=> $b->[0] } 1, 2;\n#: $x  Int",
		"by a reader":                 "sub by { $a <= $b || $a == $b }\nmy ($x) = sort by 1, 2;\n#: $x  Int",
		"written in turn":             "my $q = 'a';\nfor my $k ( sort $q, 1 ) {\n#: $k  Str | Regex\n$q = qr/a/;\n}\nmy $r = 'a';\nfor my $k ( 1, grep { $_ } $r ) {\n#: $k  Str | ArrayRef\n$r = [];\n}",
		"by, and a star":              names + "my ($x) = sort by *STDOUT, 1;\n#: $x  Scalar",
		"by, and a paren":             names + "my ($x) = sort by ( 3, 1 );\n#: $x  Int",
	})
}

// TestWrittenLater: what is another name for a variable has what that is given before it is read.
func TestWrittenLater(t *testing.T) {
	turn := func(list string) string {
		return "my ( $x, $y ) = ( 1, 2 );\nfor my $e (" + list + ") { my $p = $e;\n#: $p  Int | ArrayRef\n$x = [];\n}"
	}
	holds(t, map[string]string{
		"a list in a list":            turn("0, ( 4, $x )"),
		"a do":                        "my $x = 1;\nfor my $e ( 0, do { $x } ) { my $p = $e;\n#: $p  Int | ArrayRef\n$x = [];\n}",
		"a list repeated":             turn("0, ($x) x 2"),
		"a my":                        "for my $e ( 0, my ( $x, $y ) = ( 1, 2 ) ) { my $p = $e;\n#: $p  Int | ArrayRef\n$x = [];\n}",
		"a my twice":                  "for my $e ( my ( $x, $x ) = ( 1, 'a' ) ) {\n#: $e  Scalar\n}",
		"two at a time":               "my ( $x, $y ) = ( 1, 'a' );\nfor my ( $d, $e ) ( 0, $y, 1, $x ) { my $p = $d;\n#: $p  Int\n$x = [];\n}",
		"undef":                       "my $x = 1;\nmy ($p) = ( undef $x, $x = 'q' );\n#: $p  Str",
		"undef in parentheses":        "my $x = 1;\nmy ($p) = ( undef( ($x) ), $x = 'q' );\n#: $p  Str",
		"undef of a package variable": "our $x = 1;\nmy ($p) = ( undef $x, $x = 'q' );\n#: $p  Undef",
		"undef of a new one":          "my ($p) = ( undef( my $x ), $x = 'q' );\n#: $p  Undef",
		"undef of an element":         "my @x = 1;\nmy ($p) = ( undef $x[0], $x[0] = 'q' );\n#: $p  Undef",
		"a target":                    "my ( $x, $y ) = ( 5, 7 );\n( $y, $x ) = ( 1, ( $y = undef ) );\n#: $x  Undef | Int",
		"in a do":                     "my ( $p, $x, $y ) = ( 1, 'a', 'b' );\n($p) = ( do { ++$x }, sub { $x = $y; 3 }->() );\n#: $p  Str",
		"formline":                    "my ( $x, $y ) = ( [], 7 );\nformline( '^<< @<<', $x, $y );\n#: $x  Str | ArrayRef",
		"a tied read":                 "tie *F, 'T';\nmy $x;\nread F, $x, 1;\n#: $x  Scalar",
	})
}

// TestReads: only a read by itself is the test of a `while` for being defined.
func TestReads(t *testing.T) {
	holds(t, map[string]string{
		"by itself":    "while ( my $x = <STDIN> ) {\n#: $x  Str\n}\nmy $x;\nwhile ( ( $x = CORE::readline(STDIN) ) ) { }\n#: $x  Undef",
		"with //":      "my $x;\nwhile ( $x = <STDIN> // '' ) { }\n#: $x  Str",
		"with &&":      "my $x = [];\nwhile ( $x = <STDIN> && 0 ) { }\n#: $x  Undef | Str",
		"with a match": "$_ = [];\nwhile ( <STDIN> =~ /a/ ) {\n#: $_  Scalar\n}\nmy $x = 5;\n#: $x  Int",
		"with ne":      "my $x = 1;\nwhile ( readline(STDIN) ne 'a' ) { $x = 'a' }\n#: $x  Str",
	})
}

// TestTied: what is done to a handle or a hash that may be tied is a call.
func TestTied(t *testing.T) {
	tied := "tie *F, 'C';\nmy $f = \\*F;\nmy $x;\n"
	holds(t, map[string]string{
		"read":   tied + "$x = <F>;\n#: $x  Scalar\n$x = readline $f;\n#: $x  Scalar\n($x) = <$f>;\n#: $x  Scalar",
		"others": tied + "$x = close F;\n#: $x  Scalar\n$x = print F 1;\n#: $x  Scalar\n$x = eof(F);\n#: $x  Scalar",
		"a hash": "tie my %h, 'C';\nmy $x = %h;\n#: $x  Scalar",
	})
}

// TestReplacedCopy: `s///r` gives what it was given where nothing is replaced, and not a copy.
func TestReplacedCopy(t *testing.T) {
	holds(t, map[string]string{
		"undef":    "my $u;\nmy $x = $u =~ s/a/b/r;\n#: $x  Undef | Str\nmy $y = $u =~ tr/a/b/r;\n#: $y  Str",
		"a number": "my $u = 5;\nmy $x = $u =~ s/a/b/r;\n#: $x  Str",
		"written":  "sub w { $_[0] = [] }\nmy $u = 'c';\nw( $u =~ s/a/b/r );\n#~ $u  Str | ArrayRef\nmy @v = ('c');\n$_ = {} for $v[0] =~ s/a/b/r;\n#: $v[0]  Str | HashRef",
	})
}

// TestProofs: what a test shows of its operand where it holds and where it fails.
func TestProofs(t *testing.T) {
	any := "my $x = $_[0];\n"
	holds(t, map[string]string{
		"isa":             any + "if ( $x isa C ) {\n#: $x  Blessed[Ref]\n} else {\n#: $x  Scalar\n}",
		"ref eq a class":  any + "if ( ref $x eq 'C' ) {\n#: $x  Blessed[Ref]\n} else {\n#: $x  Scalar\n}",
		"ref eq a kind":   any + "if ( ref $x eq 'SCALAR' ) {\n#: $x  Scalar\n}",
		"ref eq nothing":  any + "if ( ref $x eq '' ) {\n#: $x  Scalar\n}",
		"ne":              "my $x = $_[0] ? [] : 1;\nif ( builtin::reftype($x) ne 'ARRAY' ) {\n#: $x  Int\n} else {\n#: $x  ArrayRef\n}",
		"a glob":          "my $x = $_[0] ? *STDOUT : 1;\nif ( builtin::reftype( \\$x ) eq 'GLOB' ) {\n#: $x  Glob\n} else {\n#: $x  Int\n}",
		"unless":          any + "unless ( defined $x ) {\n#: $x  Undef\n}",
		"and, or":         any + "if ( !defined $x || $x isa C ) {\n#: $x  Undef | Blessed[Ref]\n} elsif ( defined $x and !ref $x ) {\n#: $x  Str | False | DualVar | Glob | Blessed[Ref]\n}",
		"nothing":         any + "if ( $x == 1 and $x =~ /1/ and length $x ) {\n#: $x  Scalar\n}",
		"isa of the file": "use v5.36;\nsub A::isa { $_[0] = 5; 1 }\nmy $x = bless [], 'A';\nif ( $x isa A ) {\n#: $x  Int | Blessed[Ref[Array]]\n}",
		"value where not": "my $x = $_[0] ? [] : 0;\nmy $y = do { if ($x) { 'a' } };\n#: $y  Str",
		"value of !":      "my $x = $_[0] ? [] : 0;\nmy $y = do { if ( !$x ) { [] } };\n#: $y  False | ArrayRef",
		"value, unless":   "my $x = $_[0] ? [] : 0;\nmy $y = do { unless ($x) { 'a' } };\n#: $y  Str | ArrayRef",
		"value, defined":  "my $x = $_[0] ? [] : undef;\nmy $y = do { [] if defined $x };\n#: $y  False | ArrayRef",
		"value, a list":   "my $y = do { [] if ( my ($x) = @_ ) };\n#: $y  Int | ArrayRef",
		"value, its own":  "my $x = $_[0] ? {} : 0;\nmy $y = do { ( $x ||= 1 ) unless ref $x };\n#: $y  Scalar",
		"value, constant": "my $y = do { if (0) { [] } };\n#: $y  Int",
		"an operand":      any + "my $y = defined $x && !ref $x && $x;\n#: $y  Str | False | DualVar | Glob | Blessed[Ref]\nmy $z = defined $x || $x;\n#: $z  Undef | True",
		"operands":        "my ( $x, $y ) = ( $_[0] ? [] : undef, $_[1] ? {} : undef );\nmy $z = ( defined $x || defined $y ) && ( $x || $y );\n#: $z  Undef | False | ArrayRef | HashRef",
		"what ref gives":  "my $x = $_[0] ? [] : 'C';\nmy $y = ref $x || $x;\n#: $y  Str",
	})
}

// TestAsks: a sub proves what its module declares, by whatever name it is imported.
func TestAsks(t *testing.T) {
	either := "my $x = $ARGV[0] ? 1 : [];\n"
	holds(t, map[string]string{
		"by its full name":  either + "if ( builtin::reftype($x) ) {\n#: $x  ArrayRef\n}\n#: $x  Int | ArrayRef",
		"imported":          "use Scalar::Util 'reftype';\n" + either + "if ( reftype $x ) {\n#: $x  ArrayRef\n}",
		"lexically":         "use builtin 'reftype';\nno warnings;\n" + either + "if ( reftype $x ) {\n#: $x  ArrayRef\n}",
		"by another module": "use Moose;\nmy $x = $ARGV[0] ? 1 : bless [];\nif ( blessed $x ) {\n#: $x  Blessed[Ref[Array]]\n}",
		"of the file":       "sub reftype { 1 }\n" + either + "if ( reftype($x) ) {\n#: $x  Int | ArrayRef\n}",
		"no module's":       either + "if ( Other::reftype($x) ) {\n#: $x  Scalar\n}",
	})
}

// TestDeclared: what a builtin is declared to give, by its arguments and its context.
func TestDeclared(t *testing.T) {
	holds(t, map[string]string{
		"keys of a hash":      "my %h;\nmy ($x) = keys %h;\nmy $n = keys %h;\n#: $x  Undef | Str\n#: $n  Int",
		"keys of an array":    "my @a;\nmy ($x) = keys @a;\n#: $x  Undef | Int",
		"fields":              "my ($x) = split /,/, 'a';\nmy $n = split /,/, 'a';\n#: $x  Undef | Str\n#: $n  Int",
		"fields' groups":      "my ( undef, $x ) = map { $_ } split /,/, 'a,b';\nmy @l = split /,/, 'a,b';\npush @l, 1;\nfor my $y (@l) {\n#: $y  Str\n}\nfor my $z ( split /(,)|b/, 'abc' ) {\n#: $z  Undef | Str\n}",
		"shifts":              "no feature 'bitwise';\nmy $x = '8';\nmy $y = $x >> 1;\nmy $z = $x & 10;\nmy $w = $x & $x;\n#: $y  Int\n#: $z  Int\n#: $w  Str",
		"a part of a text":    "my $x = substr 'ab', 5;\n#: $x  Undef | Str",
		"keys of a tied one":  "tie my %h, 'T';\nmy ($x) = keys %h;\nmy $y = each %h;\nmy ($z) = each %h;\nmy $n = %h;\n#: $x  Scalar\n#: $y  Scalar\n#: $z  Scalar\n#: $n  Scalar",
		"nothing, many times": "my @x = () x 4;\nmy ($y) = ( qw(a b) x 2, 1 );\n#: $x[0]  Undef\n#: $y  Str",
		"a buffer":            "my $x = [];\nmsgrcv 1, $x, 1, 0, 0;\n#: $x  Str | ArrayRef",
		"a line, and lines":   "my $x = readline STDIN;\nmy @y = readline STDIN;\n#: $x  Undef | Str",
	})
}

// TestReferences: how many references a `\\` gives, and to what.
func TestReferences(t *testing.T) {
	many := "\n#: $h  Undef | ScalarRef | ArrayRef | HashRef | CodeRef\n#: $k  Undef | ScalarRef | ArrayRef | HashRef | CodeRef"
	unseen := "\n#: $h  Undef | ScalarRef | ArrayRef | HashRef | CodeRef | Regex | Blessed[Ref[Scalar]] | Blessed[Ref[Array]] | Blessed[Ref[Hash]] | Blessed[Ref[Code]] | Blessed[Ref[Glob]]\n#: $k  Undef | ScalarRef | ArrayRef | HashRef | CodeRef | Regex | Blessed[Ref[Scalar]] | Blessed[Ref[Array]] | Blessed[Ref[Hash]] | Blessed[Ref[Code]] | Blessed[Ref[Glob]]" // outside code may have blessed what it gives
	holds(t, map[string]string{
		"a call":              "my ( $h, $k ) = \\( f() );" + unseen,
		"a call by itself":    "my ( $h, $k ) = \\f();" + unseen,
		"x":                   "my ( $h, $k ) = \\( ( 1, 2 ) x 2 );" + many,
		"sort":                "my ( $h, $k ) = \\( sort 1, 2 );" + many,
		"a choice":            "my @q;\nmy ( $h, $k ) = \\( $ARGV[0] ? @q : 5 );" + many,
		"a choice, for one":   "my @q;\nmy $x = \\( $ARGV[0] ? @q : 5 );\n#: $x  ScalarRef | ArrayRef | HashRef | CodeRef",
		"a slice":             "my @q;\nmy ( $h, $k ) = \\@q[ 0, 1 ];" + many,
		"a list assignment":   "my @q;\nmy ( $h, $k ) = \\( @q = ( 5, 6 ) );" + many,
		"after another":       "my ( $x, $h, $k ) = \\( 1, f() );\n#: $x  ScalarRef" + unseen,
		"a my in parentheses": "my $x = \\( my ( $z, @w ) );\n#: $x  ArrayRef",
		"names of files":      "my ( $h, $k ) = \\( <*.c> );" + many,
		"one scalar":          "my $x = 1;\nmy ($r) = \\($x);\n#: $r  ScalarRef",
		"a sum":               "my $x = 1;\nmy ($r) = \\( $x + 1 );\n#: $r  ScalarRef",
		"what grep names":     "my ( $x, $y ) = ( 1, 1 );\nmy ( $h, $k ) = \\( grep { 1 } $x, $y );\n$$k = [];\n#: $x  Int | ArrayRef",
	})
}

// TestTwice: a statement that changes a variable more than once.
func TestTwice(t *testing.T) {
	holds(t, map[string]string{
		"a read after it":         "my $x = 1.5;\nmy $y = $x++ + $x++;\n#: $x  Num | Inf",
		"a read before both":      "my ( $x, $y, $z ) = 1;\nmy @l = ( $z = 2, $y = $x, $x++, $x = [] );\n#: $y  Int | Inf | ArrayRef",
		"a read between":          "my ( $x, $y ) = 1;\nmy @l = ( $x++, $y = $x, $x = [] );\n#: $y  Int | Inf | ArrayRef",
		"a sure one is not last":  "my $x = [];\nmy @l = ( $x++, $x = 2, chop $x );\n#: $x  Str",
		"a sure one of another":   "my ( $x, $y ) = ( {}, 1 );\nfor my $e ( $x, $y ) {\nmy @l = ( $ARGV[0] && ( $x++, $x = 2 ), $e = [] );\n#: $x  Int | Inf | ArrayRef | HashRef\n}",
		"with a call that writes": "my $x = 1;\nmy $c = sub { $x = [] };\nmy $y = $x++ + ( $x = 2 ) + ( $c->(), 1 )[1];\n#: $x  Int | Inf | ArrayRef",
		"on one way only":         "my $x = [];\nmy $y = 1;\n$ARGV[0] && ( $x++ + ( $x = 2 ) ), ( $ARGV[1] ? $x : $y ) = 'a';\n#: $x  Str | ArrayRef",
		"a do-while is several":   "my $x = 1;\ndo { $x++; $x = [];\n#: $x  ArrayRef\n} while $ARGV[0];",
	})
}

func TestValues(t *testing.T) {
	holds(t, map[string]string{
		"an import may bless":                  "use Unread qw(f);\nmy $x = [];\nmy $y = $x;\nf($y);\n#: $x  ArrayRef | Blessed[Ref[Array]]",
		"the old of a string":                  "my $s = 'abc';\nmy $id = $s++;\n#: $id  Str",
		"a slice takes what it has keys for":   "my ( %h, $x );\n( @h{'k', 'l'}, $x ) = ( [], 1, {} );\n#: $x  HashRef\n#: $h{k}  ArrayRef",
		"parentheses in a list of targets":     "my ( $x, $y, $z, @l );\n( ($x), ( $y, @l ), $z ) = ( 'a', [], {} );\n#: $x  Str\n#: $y  ArrayRef\n#: $l[0]  HashRef\n#: $z  Undef",
		"local on two":                         "our ( $x, $y );\nlocal ( $x, $y ) = ( 'a', [] );\n#: $x  Undef | Str | ArrayRef",
		"undef of an array":                    "my @l = 1;\nundef @l;\n#: $l[0]  Undef\npush @l, 'a';\n#: $l[1]  Undef\n#: $l[0]  Str",
		"two loops on what is not followed":    "for my $q ( $main::INC[0], 1 ) {\nfor my $s (@main::INC) { $q = 1; $s = {};\n#: $q  Scalar\n}\n}",
		"a hole where an element is put back":  "my @l = 1;\n$l[2] = 'a';\n#: $l[-2]  Undef\n{ local $main::h{k} = 1 }",
		"what is deleted, of two":              "my %h = ( k => 1, l => [] );\nmy $x = ( delete @h{'k', 'l'} )[1];\n#: $x  Undef | Int | ArrayRef",
		"a choice takes no list":               "my ( $x, $y ) = ( 'a', 'b' );\n( $ARGV[0] ? $x : $x ) = @ARGV;\n#: $x  Int",
		"the old of a reference":               "my $s = [];\nmy $o = $s++;\n#: $o  ArrayRef",
		"the old of undef":                     "my $s;\nmy $o = $s++;\n#: $o  Int\n$s = undef;\n$o = $s--;\n#: $o  Undef",
		"ref and two strings":                  "my $x = $ARGV[0] ? 1 : [];\nif ( ref $x eq 'HA' . 'SH' ) {\n#: $x  Int | ArrayRef\n}",
		"a do that ends in a sub":              "my $x = do { 5; sub f {} };\n#: $x  Int",
		"a do that ends in a loop":             "my $x = do { 5; for (()) {} };\n#: $x  Scalar",
		"a do that ends in a for":              "my ( $x, $y ) = 1;\n$y = do { 5; $x++ for 1 };\n#: $y  Scalar",
		"a do that ends in a while":            "my ( $x, $y ) = 1;\n$y = do { 5; $x++ while $x < 3 };\n#: $y  Scalar",
		"references to a list":                 "my @q;\nmy @r = \\( @q, 1 );\nmy ( $a1, $b1 ) = \\( @q, 1 );\n#: $a1  ArrayRef\n#: $b1  ScalarRef",
		"references to an array's":             "my @q;\nmy ($a1) = \\(@q);\n#: $a1  Undef | ScalarRef",
		"a big modulus":                        "my ( $x, $y ) = ( 1.5, $ARGV[0] );\nmy $z = $x % 3;\n#: $z  Int\n$z = $x % $y;\n#: $z  Num | Inf | NaN",
		"a modulus past 64 bits":               "my ( $x, $y ) = ( 1.5, 1e20 );\nmy $z = $x % $y;\n#: $z  Num\n$z = $x % 1e20;\n#: $z  Num",
		"overloads of functions":               "package I { use overload '-X' => sub { [] } }\nmy $o = $ARGV[0] ? bless [], 'I' : 1;\nmy ( $e, $q, $s, $c, $x, $l, $a, $b ) = ( -e $o, sqrt $o, sin $o, cos $o, exp $o, log $o, atan2( $o, 1 ), atan2( 1, $o ) );\n#: $e  Undef | Str | False | DualVar | Glob | ArrayRef\n#: $q  Num | Inf | NaN\n#: $s  Num | Inf | NaN\n#: $c  Num | Inf | NaN\n#: $x  Num | Inf | NaN\n#: $l  Num | Inf | NaN\n#: $a  Num | Inf | NaN\n#: $b  Num | Inf | NaN",
		"exp":                                  "my $x = exp $ARGV[0];\n#: $x  Num | Inf | NaN",
		"a pattern of file names":              "my $x = <*.c>;\n#: $x  Undef | Str",
		"exec":                                 "my $x = exec 'none';\n#: $x  Int",
		"bless of a pattern":                   "my $x = bless qr/x/, 'C';\n#: $x  Blessed[Ref]",
		"chop of False":                        "my $x = !1;\nchop $x;\n#: $x  Str | False",
		"a handle with an overload":            "package I { use overload '<>' => sub { [] } }\nmy $o = bless [], 'I';\nmy $x = <$o>;\n#: $x  ArrayRef",
		"bless of what perl made":              "my $x;\n$x->[0] = 1;\nmy $y = $x;\nbless $y, 'C';\n#: $x  ArrayRef | Blessed[Ref[Array]]",
		"an array that a closure changes":      "my @l = ( 1, undef );\nmy $f = sub { push @l, 1 };\n$f->();\n#: $l[0]  Undef | Int",
		"an array changed by a reference":      "my @l = ( 1, undef );\nf( \\@l );\nsub f { my $r = shift; shift @$r }\n#: $l[0]  Undef | Int",
		"an array written as arguments":        "my @l = ( 1, undef );\nf(@l);\nsub f { g(@_) }\nsub g { $_ = [] for @_ }\n#: $l[0]  Undef | Int | ArrayRef",
		"an array written by a shift":          "my @l = ( 1, undef );\nf(@l);\nsub f { ${ \\shift } = [] }\n#: $l[0]  Undef | Int | ArrayRef",
		"an array that is only read":           "my @l = ( 1, undef );\nf(@l);\nsub f { my ($x) = @_; $x = [] }\n#: $l[0]  Int",
		"a reference that is looked into":      "my $r = [ 1, undef ];\nmy ( $x, $y ) = @$r;\n#: $x  Int\n#: $y  Undef",
		"a list for an array of the package":   "my ( $x, $y ) = ( 1, 2 );\n( $x, $y, @main::l ) = ( 'a', $x, $x );\n#: $x  Str\n#: $y  Undef | Str\n#: $main::l[0]  Undef | Str",
		"an element is there before a default": "my @l = ( 1, 2 );\n$l[3] //= $l[-1];\n#: $l[3]  Undef",
		"an element is there before a sum":     "my @l = ( 1, 'a' );\nmy $x;\n$l[3] .= $x = $l[-1];\n#: $x  Undef",
		"an element with a default":            "my @l = ( $ARGV[0] );\n$l[0] //= 1;\n#: $l[0]  Str",
		"a block for a sub":                    "my ( $x, $y, $z ) = ( 1, 1, 1 );\nsub twice :prototype(&@) { my $c = shift; $c->() for @_ }\ntwice { $x = []; $z = {}; return } 1, 2;\n#: $x  Int | ArrayRef\n#: $y  Int\n#: $z  Int | HashRef",
		"a block for a sub of a module":        "use List::Util 'first';\nmy ( $x, $y, $z ) = ( 1, 1, 1 );\nmy $r = first { $x = $_; $x = []; $y } $z;\n#: $x  Scalar\n#: $y  Int\n#: $z  Scalar",
		"what a state variable leads to":       "use v5.40;\nsub f { state $r = [1]; my $g = $r->[0]; $r->[0] = []; return $g }\nmy $x = f();\n$x = f();\n#: $x  Undef | Int | ArrayRef",
		"an element lent by a loop":            "my @l = 1;\nsub f { $_[0] = 'a' }\nf($_) for @l;\n#: $l[0]  Undef | Str",
		"an element lent by a loop in a loop":  "use Unread 'g';\nmy @l = 1;\nfor my $e (@l) { g($_) for $e }\n#: $l[0]  Scalar",
		"an element lent by a map":             "use Unread 'g';\nmy @l = 1;\nmy @m = map { g($_) } @l;\n#: $l[0]  Scalar",
		"a signature in a string":              "my $x;\nmy $s = \"@{[ $x = sub ( $y, $z = [] ) { $z }->(1) ]}\";\n#: $x  ArrayRef",
		"a signature that may be a prototype":  "use feature 'signatures';\nmy $x;\nmy $s = \"@{[ $x = sub ( $y, $z = [] ) { $z }->(1) ]}\";\n#: $x  Scalar",
		"a default takes no list":              "my ( $x, $y ) = ( 0, 'b' );\nmy @l = ( [], [] );\n( $x ||= $y ) = @l;\n#: $x  Int",
		"a choice that perl makes":             "my ( $x, $y ) = ( 'a', 'b' );\nmy @l;\n( not(1) ? $x : $y ) = @l;\n#: $y  Scalar",
		"a defer":                              "use feature qw(defer try);\nno warnings;\nmy ( $x, $y ) = 1;\n{ defer { $y = $x; $x = [] } $x = 'a' }\n#: $x  ArrayRef\n#: $y  Str",
		"a defer after a die":                  "use feature qw(defer try);\nno warnings;\nmy ( $x, $y ) = 1;\neval { defer { $y = $x } $x = []; die if $ARGV[0]; $x = {} };\n#: $y  ArrayRef | HashRef",
		"two defers":                           "use feature qw(defer try);\nno warnings;\nmy $x = 1;\n{ defer { $x = [] } defer { $x = {} } }\n#: $x  ArrayRef",
		"a defer and a jump":                   "use feature qw(defer try);\nno warnings;\nmy $x = 1;\nfor ( 1, 2 ) { defer { $x = [] } last }\n#: $x  Scalar",
		"a defer in a do":                      "use feature qw(defer try);\nno warnings;\nmy $x = 1;\nmy $y = do { defer { $x = [] } 'a' };\n#: $y  Str\n#: $x  ArrayRef",
		"a defer that names what is hidden":    "use feature qw(defer try);\nno warnings;\nmy $x = 1;\n{ defer { $x = [] } my $x = {}; }\n#: $x  ArrayRef",
		"finally":                              "use feature qw(defer try);\nno warnings;\nmy ( $x, $y ) = 1;\ntry { $x = []; die if $ARGV[0]; $x = {} } catch ($e) { $x = 'a' } finally { $y = $x; $x = 2 }\n#: $x  Int\n#: $y  Str | ArrayRef | HashRef",
		"any":                                  "use feature 'keyword_any';\nno warnings;\nmy ( $x, $y ) = ( 1, 1 );\nmy $r = any { $_ = []; $ARGV[0] } $x, $y;\n#: $x  Int | ArrayRef\n#: $y  Int | ArrayRef\n#: $r  True | False",
		"a shift that may be another":          "use Unread -as => ['x'];\nmy @l = ( 1, 2 );\nsub { my $r = shift; $r->[0] = [] }->( \\@l );\n#: $l[0]  Scalar",
		"a chop that may be another":           "use Unread -as => ['x'];\n$_ = 1.5;\nchop;\nmy $x = $_;\n#: $x  Scalar",
		"another handle":                       "my $x = <$ARGV[0]>;\nmy $h = $ARGV[0];\n$x = <$h>;\n#: $x  Undef | Str",
	})
}

// TestEveryWay writes places in each way there is but by their names, and reads them after.
func TestEveryWay(t *testing.T) {
	holds(t, map[string]string{
		"the variable of a catch":                                                 "my ($x, $y);\ntry { die [] } catch ($e) {\n#: $e  Scalar\n$x = $e;\n}\n#: $x  Scalar\nsub f { try { die 'x' } catch ($e) { return $e } }\n$y = f();\n#: $y  Scalar",
		"a sub writes $_ for a loop":                                              "my @l = ('a');\nsub norm { $_ = {} unless ref }\nnorm() for @l;\n#: $l[0]  Scalar\nmy ($x, $y) = ('a', 'b');\nfor ($x) {\nnorm();\n#: $_  Scalar\n}\n#: $x  Scalar\n#: $y  Str",
		"a sub writes the package variable of a loop":                             "our $i;\nmy $x = 1;\nsub w { $i = [] }\nfor $i ($x) { w() }\n#: $x  Scalar",
		"goto of a value is a call":                                               "my $code = sub { [] };\nsub f { goto $code }\nmy $x = f();\n#: $x  ArrayRef\nsub g { goto \\&f }\n$x = 1;\n$x = g();\n#: $x  ArrayRef",
		"a glob is another name for a variable":                                   "our ($g, @g, %g);\nmy ($x, @x, %x) = 1;\n*g = \\$x;\n$g = [];\n#: $x  Int | ArrayRef\n*g = \\@x;\npush @g, {};\n#: $x[0]  Undef | HashRef\n*g = \\%x;\n$g{k} = 1;\n#: $x{k}  Undef | Int",
		"a string names an array of the package":                                  "no strict 'refs';\nour (@arr, %arr);\nmy $m = 'arr';\npush @$m, [];\n#: $arr[0]  Scalar\n@{\"main::arr\"} = (1);\n#: $arr[0]  Scalar\n${\"${m}\"}{k} = {};\n#: $arr{k}  Scalar",
		"a glob gives its array":                                                  "our @arr = (1);\n*arr{ARRAY}->[0] = [];\n#: $arr[0]  Scalar",
		"a call without a list has the same @_":                                   "sub more { push @_, [] }\nsub f { &more; $_[-1] }\nmy $x = f(1);\n#: $x  Undef | Int | ArrayRef\nsub all { @_ = ({}) }\nsub g { &all; my ($y) = @_; $y }\n$x = g(1);\n#: $x  Undef | Int | HashRef",
		"a prototype may read $_":                                                 "sub same :prototype(_) { $_[0] }\n$_ = [];\nmy $x = same;\n#: $x  Scalar",
		"a tie by another name":                                                   "package T { sub TIESCALAR { bless [] } sub FETCH { [] } sub STORE { } }\nmy ($x, $y, $z, $w) = (1, 1, 1, 1);\nmy $r = \\$x;\ntie $$r, 'T';\n$x = 1;\n#: $x  Scalar\nsub t { tie $_[0], 'T' }\nt($y);\n$y = 1;\n#: $y  Scalar\ntie $_, 'T' for $z;\n$z = 1;\n#: $z  Scalar",
		"references to what a my in parentheses has":                              "my ($r) = \\(my @x);\n#: $r  Undef | ScalarRef",
		"qq with a quote interpolates":                                            "no strict 'refs';\nmy $x;\nmy $s = qq'$x->[0][1]';\n#: $x  ArrayRef",
		"a sub that was undefined may be found by AUTOLOAD":                       "our $AUTOLOAD;\nsub z { 1 }\nsub AUTOLOAD { [] }\nundef &z;\nmy $x = z();\n#: $x  Scalar",
		"the last index by another name":                                          "my @a = (1, 2, []);\n$_ = 0 for $#a;\n#: $a[2]  Scalar\nmy @b = (1, []);\nmy $r = \\$#b;\n$$r = 0;\n#: $b[1]  Scalar",
		"a glob is another name for a variable that has a glob":                   "our ( $w, @w );\nmy $r = *STDOUT;\n*w = \\$r;\n#: $w  Scalar\n$w = 5;\n#: $r  Scalar\n#: $w  Scalar\npush @STDOUT, [];\n#: $w[0]  Scalar",
		"a glob is another name for a variable that has a handle's":               "open my $h, '<', '/dev/null';\nmy $r = $$h;\n*w = \\$r;\n#: $w  Scalar",
		"a reference to what a pattern has":                                       "my $q = qr/a/;\nmy $p = \\$$q;\n#: $p  ScalarRef | Regex | Blessed[Ref[Scalar]] | Blessed[Ref[Glob]]\n$p = \\( $_[0] ? 1 : ${ qr/a/ } );\n#: $p  ScalarRef | ArrayRef | HashRef | CodeRef | Regex | Blessed[Ref[Scalar]] | Blessed[Ref[Array]] | Blessed[Ref[Hash]] | Blessed[Ref[Code]] | Blessed[Ref[Glob]]\nmy $x = 1;\n$p = \\$x;\n#: $p  ScalarRef",
		"a glob for $_":                                                           "my $x = 1;\n{\nlocal *_ = \\$x;\n$_ = [];\n}\n#: $x  Scalar",
		"a missing element as an argument":                                        "sub f { 1 }\nmy @a = (7, 8, 9);\n$a[4] = 5;\nf($a[-2]);\n#: $a[2]  Undef | Int",
		"sort without a block":                                                    "my @l = ([], 1);\nmy @s = sort @l;\n#: $s[0]  Int | ArrayRef\n$_ = {} for sort @l;\n#: $l[0]  ArrayRef | HashRef",
		"a sort sub writes $a":                                                    "sub by { $a = []; 0 }\nmy @l = (1, 2);\nmy @s = sort by @l;\n#: $l[0]  Scalar",
		"chop of every element":                                                   "my @l = (1, 'ab');\nchop(@l);\n#: $l[1]  Str\nmy %h = (a => 1);\nchop(%h);\n#: $h{a}  Undef | Str",
		"a reference to a part of a string":                                       "my $x = 1;\nmy $r = \\vec($x, 0, 8);\n$$r = 65;\n#: $x  Str",
		"a handle for a time":                                                     "sub g { 5 }\nsub H { 5 }\nmy ($x, $y);\n{\nlocal *H;\n$x = g();\n$y = H();\n}\n#: $x  Int\n#: $y  Scalar",
		"an eval whose text gives a sub a body":                                   "sub g { 5 }\neval '*g = sub { [] }';\nmy $x = g();\n#: $x  Scalar",
		"an eval whose text has only calls":                                       "sub g { 5 }\neval 'g(); 1';\nmy $x = g();\n#: $x  Int",
		"a sub that nothing calls":                                                "our $n = 1;\nsub f { my ($x) = @_;\n#: $x  Scalar\n$n = wantarray;\ng($x) }\nsub g { my $y = shift;\n#: $y  Scalar\n1 }\n#: $n  Int",
		"a module's options":                                                      "use Test::More tests => 1;\nmy $x = length 'a';\n#: $x  Int",
		"a glob as a value":                                                       "our ($x, $y, @z) = (1, 1);\n${*x} = [];\n#: $x  Scalar\nmy $g = *z;\npush @$g, [];\n#: $z[0]  Scalar\n#: $y  Int",
		"the names of a package":                                                  "our $x = 1;\n$main::{x} = \\[];\n#: $x  Scalar",
		"%ENV holds strings":                                                      "$ENV{A} = [];\nmy $x = $ENV{A};\n#: $x  Undef | Str | ArrayRef",
		"words before a fat comma":                                                "my @a;\nmy $x = 5;\npush @a => [];\n#: $a[0]  ArrayRef\nmy @b = ($x => [], foo => 1);\n#: $b[0]  Int\n#: $b[2]  Str\nmy $r = [];\nbless $r => 'K';\n#: $r  Blessed[Ref[Array]]\nmy %h = (-k => {});\n#: $h{-k}  Undef | HashRef",
		"grep writes what its list made":                                          "my @m = grep { $_ = [$_]; 1 } split /,/, 'a,b';\n#: $m[0]  Undef | Str | ArrayRef\nmy @n = sort { $a = {}; 0 } split /,/, 'a,b';\n#: $n[0]  Undef | Str | HashRef\nmy @o = grep { ref } map { $_ } 1, [];\n#: $o[0]  Undef | Int | ArrayRef",
		"code in a scalar as a method":                                            "package O { sub new { return bless {}, shift } sub m { return 7 } }\nmy (%s, $y);\nmy $m = sub { my ($o, $k, $v) = @_; $s{$k} = $v };\nmy $o = O->new;\n$o->$m('a', []);\n#: $s{a}  Undef | ArrayRef\n$o->${\\sub { $y = $_[1] }}({});\n#: $y  Undef | HashRef\nmy $name = 'm';\nmy $x = $o->$name;\n#: $x  Scalar",
		"a constant holds code":                                                   "my ($x, $y);\nuse constant CB => sub { $x = $_[0] };\nCB->([]);\n#: $x  Undef | ArrayRef\nuse constant { CD => sub { $y = shift; 1 }, N => 2 };\nCD->({});\n#: $y  Undef | HashRef\nuse constant L => [1];\npush @{+L}, {};\nmy $z = L->[1];\n#: $z  Undef | Int | HashRef",
		"a block for a sub that is not read":                                      "use Unread qw(block_it);\nmy $x = 1;\nmy $e = block_it { $x = []; die 'x' };\n#: $e  Scalar\n#: $x  Int | ArrayRef\nsub f { block_it { return 5 }; return {} }\nmy $z = f();\n#: $z  HashRef | Blessed[Ref[Hash]]\nmy @l = block_it { return [] if $_[0] > 1; 7 } 1;\n#: $l[0]  Scalar",
		"a block that gives the object of a method":                               "package O { sub new { return bless {}, shift } sub mm { return [] } }\nmy $x = 1;\nmy $y = mm { $x = {}; O->new };\n#: $x  Int | HashRef\n#: $y  Scalar",
		"a BEGIN writes elements":                                                 "my %l;\nmy (@m, @n, $s);\nBEGIN { $l{a} = []; $m[0] = {}; my $r = \\@n; $r->[1] = []; my $t = \\$s; $$t = [] }\n#: $l{a}  Undef | ArrayRef\n#: $m[0]  Undef | HashRef\n#: $n[1]  Undef | ArrayRef\n#: $s  Undef | ArrayRef\nmy %own = (a => 1);\nBEGIN { $own{a} = [] }\n#: $own{a}  Undef | Int | ArrayRef",
		"a sub that writes before the my":                                         "f();\nmy %l;\nmy (@m, $s);\nsub f { $l{a} = []; $m[0] = {}; my $r = \\$s; $$r = [] }\n#: $l{a}  Undef | ArrayRef\n#: $m[0]  Undef | HashRef\n#: $s  Undef | ArrayRef",
		"what a handle is made in":                                                "pipe(my ($r, $w));\n#: $r  GlobRef\n#: $w  GlobRef\nmy ($p, $q);\npipe(($p, $q));\n#: $q  GlobRef\nopen(my ($f), '<', '/etc/hostname');\n#: $f  GlobRef | Blessed[Ref[Glob]]\nopendir my ($d), '/';\n#: $d  GlobRef\nmy %h;\npipe($h{r}, $h{w});\n#: $h{w}  GlobRef\nuse Socket;\nsocketpair(my $s, my $t, AF_UNIX, SOCK_STREAM, 0);\n#: $t  GlobRef\nsocket(my ($u), AF_UNIX, SOCK_STREAM, 0);\n#: $u  GlobRef\nmy $e = [1];\npipe($u, $e->[3]);\nmy $hole;\nfor my $x (@$e) { $hole = $x if !$x }\n#: $hole  Undef | Int",
		"qw is repeated as a list":                                                "my @w = qw(a b) x 2;\n#: $w[3]  Str\n#: $w[4]  Undef\nmy $s = qw(a b) x 2;\n#: $s  Str",
		"a pattern is a reference to its text":                                    "my $r = qr/a/;\nmy $x = ${$r};\n#: $x  Scalar\nno strict 'refs';\n'o' =~ /(o)/;\nmy $n = 1;\nmy $y = ${$n};\n#: $y  Scalar",
		"a goto back over a my":                                                   "my $n = 0;\nAGAIN:\nmy $x;\nmy (@a, %h);\n#: $x  Undef | ArrayRef\n#: $a[0]  Undef | HashRef\n#: $h{a}  Undef | ArrayRef\nif (!$n++) { $x = []; @a = ({}); $h{a} = []; goto AGAIN }",
		"a container is made in one of two":                                       "my $h = 5;\nmy $n = keys %{($h = undef) || {}};\n#: $h  Undef | HashRef\nmy $e;\npush @{$e || []}, 1;\n#: $e  Undef | ArrayRef\nmy $d;\npush @{$d ||= []}, 1;\n#: $d  ArrayRef",
		"a backslash between the parts of an s":                                   "my $x = 'a_b';\nmy $s = $x =~ s\\_\\-\\r;\n#: $s  Str\nmy $m = $x =~ m\\a\\;\n#: $m  True | False",
		"what is written to pos":                                                  "my $x = 'abc';\nmy $z;\nfor my $o (pos $x) { $o = '1x'; $z = $o }\n#: $z  Undef | Str\nmy @a = (1, 2);\nfor ($#a) { $_ = '1x'; $z = $_ }\n#: $z  Str",
		"another name for a my":                                                   "use feature 'refaliasing';\nno warnings;\n\\my $x = \\my $y;\n$x = [];\n#: $y  Undef | ArrayRef\nmy @a = (1, 2);\n\\my @b = \\@a;\n$b[0] = {};\n#: $a[0]  Undef | Int | HashRef",
		"keys that are not strings":                                               "package T { sub TIEHASH { return bless [], shift } sub FIRSTKEY { return [] } sub NEXTKEY { return } sub FETCH { return 1 } }\ntie my %h, 'T';\nmy ($k) = keys %h;\n#: $k  Scalar\nmy $r = \\%h;\nmy ($l, $v) = each %$r;\n#: $l  Scalar\nmy %p = (a => 1);\nmy ($m) = %p{[]};\n#: $m  Undef | Str | ArrayRef\nmy ($o) = keys %p;\n#: $o  Undef | Str",
		"a tied variable gets a reference":                                        "my ($x, $y, $z, $w) = (1, 1, 1, 1);\npackage T { sub TIESCALAR { return bless [], shift } sub TIEHASH { return bless [], shift } sub STORE { ${$_[-1]} = [] } sub FETCH { ${$_[1]} = [] if @_ > 1; return 1 } }\ntie my $t, 'T';\n$t = \\$x;\n#: $x  Scalar\ntie my %h, 'T';\n$h{a} = \\$y;\n#: $y  Scalar\nmy $got = $h{\\$z};\n#: $z  Scalar\nmy @got = @h{\\$w};\n#: $w  Scalar",
		"a builtin that gives the variable itself":                                "my ($x, $y, $z) = ([], [], []);\n$_ = 5 for bless($x, 'K');\n#: $x  Int | Blessed[Ref[Array]]\nsub f { $_[0] = 5 }\nf(undef $y);\n#: $y  Undef | Int\nmy %h = (a => []);\n$_ = 5 for delete local $h{a};\n#: $h{a}  Undef | Int | ArrayRef\n${\\bless $z} = 7;\n#: $z  Int | Blessed[Ref[Array]]",
		"a sort in a sort writes its list":                                        "my $q = 1;\nmy @x = sort { $q = (sort { $a = *STDOUT; 0 } split /,/, 'a,b')[0]; 0 } 1, 2;\n#: $q  Scalar\nsub by { $a = []; 0 }\nmy @y = sort by split /,/, 'a,b';\n#: $y[0]  Scalar",
		"an attribute's class":                                                    "package L;\nsub MODIFY_SCALAR_ATTRIBUTES { ${$_[1]} = 5; return }\nsub MODIFY_ARRAY_ATTRIBUTES { $_[1][0] = []; return }\nmy $x :Foo;\n#: $x  Scalar\nmy @l :Foo;\n#: $l[0]  Scalar\nmy $y = 1;\n#: $y  Int",
		"another name for a my in a list":                                         "use feature 'refaliasing';\nno warnings;\nmy @c = (1);\n(\\my $x) = \\my $y;\n$x = 3;\n#: $y  Scalar\n(\\my @b, \\my %h) = (\\@c, {});\n$b[0] = [];\n#: $c[0]  Scalar",
		"a key that is a constant":                                                "my %h = (a => 1);\nmy ($k) = %h{!!0};\n#: $k  Undef | Str | False",
		"a loop variable whose place is tied later":                               "package T { sub TIESCALAR { return bless [] } sub FETCH { return [] } sub STORE { return } }\nmy ($s, @a) = (1, 1, 2);\nfor my $p ($s) {\n\t$p = {};\n\t#: $p  Scalar\n\tfor my $q ($p) {\n\t\t$q = 1;\n\t\t#: $q  Scalar\n\t}\n\ttie $s, 'T';\n}\nfor my $p (@a) {\n\t$p = 1;\n\t#: $p  Scalar\n\ttie $a[1], 'T';\n}\nsub f {\n\tfor my $p ($_[0]) {\n\t\t$p = 1;\n\t\t#: $p  Scalar\n\t}\n}\nf($s);",
		"a tie by a loop variable":                                                "package T { sub TIESCALAR { return bless [] } sub FETCH { return [] } sub STORE { return } }\nmy ($s, @a) = (1, 1);\ntie $_, 'T' for $s, @a;\nfor my $p ($s) {\n\t$p = 1;\n\t#: $p  Scalar\n}\nfor my $p (@a) {\n\t$p = 1;\n\t#: $p  Scalar\n}\n$s = 1;\n#: $s  Scalar",
		"an array that was empty before it was assigned":                          "my ( $s, @t, %h, $r );\n@t = ();\n$s = ( @t = ( 5, 2 ) )[1];\n#: $s  Int\n%h = ();\n( undef, $s ) = ( %h = ( a => [] ) );\n#: $s  Undef | Str | ArrayRef\nsub f { my @u = (); return ( @u = ( 1, {} ) ) }\n( $r, $s ) = f();\n#: $s  HashRef",
		"a block over a list with nothing in it":                                  "sub none { return }\nsub names { my $s = shift; return sort { $a cmp $b } map { $_->{n} } values %{ $s->{n} } }\nmy %h;\nmy ( $f, $x );\n$f = ( grep { $_ > 10 } none() )[0];\nif ( grep { ref } values %h ) { $x = 1 } else { $x = [] }\nmy @n = names( { n => {} } );\nmy $z = 5;\n#~ $f  Undef\n#~ $x  Int | ArrayRef\n#: $z  Int",
		"a block that dies over a list with nothing in it":                        "sub f { my @b = grep { die 'x' } split /,/, shift; return }\nf('');\nmy $z = 5;\n#: $z  Int",
		"a comparison with a name over a list with nothing in it":                 "sub none { return }\nsub by { $a cmp $b }\nmy @s = sort by none();\nmy $z = 5;\n#: $z  Int",
		"a text that is not changed":                                              "my %h = ( a => $ENV{NOPE}, b => [], c => !!0 );\n$h{a} =~ s/x//;\nchomp $h{b};\n$h{c} =~ tr/a/b/;\n#~ $h{a}  Undef | Str\n#~ $h{b}  Undef | Str | ArrayRef\n#~ $h{c}  Undef | Str | False\nmy $r = { n => [ [] ] };\n$r->{n}[0] =~ s/x//;\n#~ $r->{n}[0]  Undef | Str | ArrayRef\nmy $u;\nmy $s = \\$u;\n$$s =~ s/a/b/;\n#~ $$s  Undef | Str\nmy @l = ( [] );\n$l[ $ENV{NOPE} || 0 ] =~ s/x//;\n#~ $l[0]  Undef | Str | ArrayRef\nmy %s = ( a => [] );\nchop( @s{ 'a', 'b' } );\n#~ $s{a}  Undef | Str | ArrayRef",
		"what is read over an element":                                            "my @a = ( [] );\nopen my $f, '<', '/';\nread $f, $a[0], 1;\n#~ $a[0]  Str | ArrayRef",
		"a number of 16 digits as a key":                                          "my %h;\n$h{1234567890123456} = 'x';\nmy %g = ( 1234567890123456 => [] );\n#~ $h{'1234567890123456'}  Undef | Str\n#~ $g{'1234567890123456'}  Undef | ArrayRef",
		"a sub with its package before a comma":                                   "sub K::BAR { return 'bar' }\nmy @l = ( K::BAR => 1 );\nmy %h = ( bar => [] );\nmy ( $x, $y, %g ) = ( K::BAR => $h{K::BAR} );\n%g = ( K::BAR => 1 );\n#~ $y  Undef | ArrayRef\n#~ $g{bar}  Undef | Str",
		"a pipe of two locals":                                                    "our ( $r, $w );\npipe( local ( $r, $w ) );\n#~ $r  Undef | GlobRef\n#~ $w  Undef | GlobRef",
		"a sort of one value":                                                     "my @b = (5);\nmy $x = 1;\nmy @s = sort { $x = []; 0 } @b;\n#: $x  Int\n@s = sort { $x = []; 0 } @b, 6;\n#: $x  ArrayRef",
		"a tr that only counts makes no element":                                  "my @a = ( 1, {} );\nmy $n = $a[2] =~ tr/z//;\n#: $a[-1]  HashRef\n$n = $a[2] =~ tr/a-c/abc/;\n#~ $a[-1]  Undef | Str | HashRef",
		"pos makes the element":                                                   "my @a = ( 1, {} );\nmy $p = pos( $a[2] );\n#: $a[-1]  Undef",
		"a comparison makes the element that it is given":                         "my @a = ( 1, {} );\nmy @s = sort { $a->{x} <=> $b->{x} } $a[2], 1;\n#~ $a[-1]  Undef | Int | HashRef",
		"a write by a copy of the reference":                                      "my $p = { n => 1 };\nmy $q = $p;\n$q->{n} = [];\n#: $p->{n}  ArrayRef\n$p = { n => 'x' };\n$q->{n} = {};\n#: $p->{n}  Undef | Str\n#: $q->{n}  HashRef",
		"a copy of the reference that may be another by now":                      "my $p = { n => 1 };\nmy $q;\nfor my $i ( 1 .. 3 ) {\n#: $p->{n}  Undef | Str | ArrayRef | HashRef\n$q = $p;\n$q->{n} = [];\n#: $p->{n}  ArrayRef\n$p = { n => 'x' } if $i == 2;\n$q->{n} = {};\n#: $q->{n}  HashRef\n}",
		"a copy of an undef leads elsewhere":                                      "my $p;\nmy $q = $p;\n$p->[0] = 1;\n$q->[0] = [];\n#: $p->[0]  Int",
		"the list of a copied reference":                                          "my $p = [1];\nmy $q = $p;\npush @$q, [];\n#: $p->[0]  Int\n#: $p->[1]  ArrayRef\nshift @$p;\n#: $q->[0]  ArrayRef",
		"a copy that a closure changes":                                           "my $p = { n => 1 };\nmy $q = $p;\nmy $f = sub { $q = { n => 'x' } };\n$f->();\n$q->{n} = [];\n#: $p->{n}  Undef | Int | ArrayRef",
		"a prototype that counts":                                                 "sub opt :prototype(;$) { $_[0] }\nmy @a = ( [] );\nmy $r = opt(@a);\n#: $r  Int\nsub got :prototype($) { $_[0] }\n$r = &got(@a);\n#: $r  ArrayRef",
		"a prototype that gives the topic last":                                   "sub two :prototype($_) { $_[1] }\n$_ = [];\nmy $r = two(1);\n#: $r  Scalar",
		"a prototype that may be left without it":                                 "sub two :prototype($;_) { $_[1] }\n$_ = [];\nmy $r = two(1);\n#: $r  Undef",
		"a prototype with one left out before it":                                 "sub two :prototype($;$_) { $_[1] }\n$_ = [];\nmy $r = two(1);\n#: $r  Undef",
		"a call by a reference is a list":                                         "use Scalar::Util ();\nsub c { $_[0] }\nmy $f = sub { return sub { 1 } if c(@ARGV); return };\nmy $q = Scalar::Util::refaddr( sub { return sub { 1 } if c(@ARGV); return }->() );\n#: $q  Undef | Int\n$q = Scalar::Util::refaddr( scalar $f->() );\n#: $q  Undef | Int",
		"a word before its sub":                                                   "no strict;\nmy $x = later;\nsub later { [] }\n#: $x  Scalar",
		"a word and an AUTOLOAD":                                                  "no strict;\nour $AUTOLOAD;\nsub AUTOLOAD { [] }\nmy $x = later || 1;\n#: $x  Str | DualVar | Glob | Ref",
		"a word in a body before its sub":                                         "no strict;\nsub g { my $x = later; $x }\nsub later { [] }\nmy $y = g();\n#: $y  Scalar",
		"a tied handle and an AUTOLOAD":                                           "no strict;\npackage T { sub TIEHANDLE { bless [] } sub EOF { \\1 } }\nour $AUTOLOAD;\nsub AUTOLOAD { [] }\ntie *F, 'T';\nmy $x = eof(F);\n#: $x  Scalar",
		"a prototype that gives the topic":                                        "sub one :prototype(_) { $_[0] }\nmy $r = one 'a';\nfor my $x (1) { $_ = []; }\n$r = one([]);\n#: $r  Str | ArrayRef",
		"a prototype that takes arrays":                                           "sub both :prototype(\\@\\[$@%]) { my ( $p, $q ) = @_; push @$p, {}; return }\nmy ( @a, @b ) = 1;\nboth( @a, @b );\n#: $a[1]  Undef | Int | HashRef",
		"a prototype before it is there":                                          "my @a = ( [] );\nmy $r = &late(@a);\nsub late :prototype($) { $_[0] }\n#: $r  ArrayRef",
		"a sort by a sub that takes its two values":                               "our ( $p, $q );\nsub args :prototype($$) { $p = $_[0]; 0 }\nmy @s = sort args [], [];\n#: $p  Undef | ArrayRef\nmy $by = sub :prototype($$) { $q = $_[0]; 0 };\n@s = sort $by 1, 2;\n#: $q  Undef | Int",
		"a sort by a sub that takes neither":                                      "my $x = 1;\nsub none2 { $x = $_[0]; 0 }\nsub f { my @s = sort none2 [], [] }\nf('a');\n#: $x  Undef | Str",
		"a glob that is called":                                                   "sub f { [] }\nsub g { {} }\nmy $x = *f->();\n#: $x  ArrayRef\nmy $y = ( @ARGV ? *f : *g )->();\n#: $y  ArrayRef | HashRef",
		"a glob that may have another sub":                                        "sub f { [] }\nmy $z = ( @ARGV ? *f : *h )->();\n#: $z  Scalar",
		"the sub that runs":                                                       "my $f = sub ($n) { my @l = map { $n ? __SUB__->(0) : [] } 1; $l[0] };\nmy $x = $f->(1);\n#: $x  Undef | ArrayRef",
		"a reference is another name for a variable by a glob that is worked out": "no strict 'refs';\nour $g = 1;\nmy $x = 1;\n*{\"g\"} = \\$x;\n$g = [];\n#: $g  Scalar",
		"a glob for a time":                                                       "our ( $g, @g ) = 1;\nmy $x = 'a';\n{\nlocal *g = \\$x;\n$g = [];\n#: $x  Str | ArrayRef\n#: $g[0]  Undef\n}\n#: $g  Undef | Str | ArrayRef",
		"a sub by another name":                                                   "sub f { [] }\nno warnings;\n*g = \\&f;\nmy $x = g();\n#: $x  ArrayRef\n*h = sub { $_[0] };\n$x = h('a');\n#: $x  Str",
		"a sub that the package makes up":                                         "no warnings;\nsub AUTOLOAD { [] }\nmy $x = f();\n#: $x  ArrayRef",
		"a refalias of an element":                                                "use experimental 'refaliasing';\nmy ( @a, %h );\nmy $x = 1;\n\\$a[1] = \\$x;\n\\$h{k} = \\$a[1];\n$h{k} = [];\n#: $x  Int | ArrayRef\n$x = 'a';\n#: $a[1]  Undef | Str | ArrayRef",
		"a my under a loop's modifier is cleared":                                 "no strict;\nmy $i = 0;\nmy $a = 1 for 1;\nmy $b = 1 while $i++ < 1;\nmy ( $c, @d ) = ( 1, 2 ) for 1;\nmy $e = 1 until $i++;\n1 while ( my $f = $i++ ) < 3;\ndo { 1 } while ( my $g = $i++ ) < 3;\nmy $h = 1 if $i;\n1 for ( my $j = 5 );\nour $k = 1 for 1;\nmy @r;\npush @r, \\( my $l = 1 ) for 1;\n#: $a  Undef\n#: $b  Undef\n#: $c  Undef\n#: $d[0]  Undef\n#: $e  Undef\n#: $f  Undef\n#: $g  Undef\n#: $h  Undef | Int\n#: $j  Int\n#: $k  Int\n#: $l  Undef\n#: ${ $r[0] }  Scalar",
		"a name that a module may bring takes what follows":                       "no strict;\nuse UnR qw(bar);\nmy $a = !bar - 1;\nmy $b = bar - 1;\nmy $c = 2 + bar + 1 . 'x';\nmy @d = ( bar - 1, 2 );\nmy @e = ( 2, (bar - 1), 3 );\nmy $f = 1 if bar - 1 && 2;\nmy $g = !bar;\nmy $h = !bar() - 1;\nmy $i = 1 ? bar - 1 : 2;\nmy $j = !foo2 == 1;\nmy $k = [ bar *2, 1 ];\n#: $a  Scalar\n#: $b  Scalar\n#: $c  Scalar\n#: $d[1]  Scalar\n#: $e[0]  Int\n#: $f  Undef | Int\n#: $g  True | False\n#: $h  Int | Inf\n#: $i  Scalar\n#: $j  True | False\n#: $k->[1]  Scalar",
		"a refalias of a variable":                                                "use experimental 'refaliasing';\nmy @a = 1;\n\\my $x = \\$a[0];\n$x = [];\n#: $a[0]  Undef | Int | ArrayRef | HashRef\n\\my @b = \\@a;\n$b[0] = {};\n#: $a[0]  Undef | Int | ArrayRef | HashRef",
		"an argument that has a name of its own":                                  "my ( $x, @a ) = ( 1, 1 );\nsub f {\n$x = 1;\n$_[0] = [];\n#: $x  Int | ArrayRef\n}\nsub g {\n$a[0] = 1;\n$_[0] = [];\n#: $a[0]  Int | ArrayRef\n}\nf($x);\ng( $a[0] );",
		"a module's number that is a string":                                      "use POSIX ();\nmy $x = POSIX::access('/', 0);\n#: $x  Undef | Str (numeric)",
		"a dualvar of two that are the same":                                      "use Scalar::Util 'dualvar';\nmy $x = dualvar 5, '5';\n#: $x  Str | DualVar",
		"an address by the sub of builtin":                                        "use Scalar::Util 'refaddr';\nmy ($r, $u) = ([], undef);\nmy $at = refaddr($r);\nmy $no = refaddr($u);\n#: $at  Int\n#: $no  Undef | Int",
		"what a module declares that its sub gives":                               "use Scalar::Util ();\nuse List::Util 'uniq';\nmy ( $r, $u, @a ) = ( [], undef );\nmy $at = Scalar::Util::refaddr($r);\nmy $no = Scalar::Util::refaddr($u);\nmy $of = Scalar::Util::refaddr(@a);\nmy $b = Scalar::Util::blessed $r;\nmy $n = uniq 1, 2;\n#: $at  Int\n#: $no  Undef | Int\n#: $of  Undef | Int\n#: $b  Undef | Str\n#: $n  Int",
		"a sub of a module that the file replaces":                                "use Scalar::Util 'refaddr';\nno warnings;\n*refaddr = sub { [] };\nmy $at = refaddr( [] );\n#: $at  Scalar",
		"what undef gives":                                                        "our $x = 3;\nmy $y = 4;\nmy $s = undef + $y;\nmy ( $t, $u ) = ( undef(*STDOUT), undef *x );\n#: $s  Undef\n#: $t  Undef\n#: $u  Undef",
		"an array after an item that writes":                                      "my ( $p, $q, $s, @b ) = ( 'a', 'x' );\n( $s, @b ) = ( ( $q .= 2 ), $p, 1 );\n#: $b[0]  Str\n#: $b[1]  Str",
		"a list assignment of what a part of it has just written":                 "my ($p, $q) = (5, 1);\n($q, $p) = ([], (undef $q));\n#: $p  Undef | ArrayRef\n($q, $p) = ({}, ($q = 1));\n#: $p  Int | HashRef\nmy @l;\n($q, @l) = ({}, 1, (undef $q));\n#: $l[1]  Undef | HashRef\n($q, my %h) = ([], 'a', (undef $q));\n#: $h{a}  Undef | Str | ArrayRef",
		"a test before a STORE":                                                   "package S { sub TIESCALAR { return bless [] } sub FETCH { return 1 } sub STORE { ${$_[1]} = [] if ref $_[1]; return } }\nmy $s = 0;\nif (!ref $s) {\n\ttie my $t, 'S';\n\t$t = \\$s;\n\t#: $s  Int | ArrayRef\n}",
		"a loop variable over what no tie reaches":                                "my $s = 1;\nfor my $p ($s) {\n\t$p = {};\n\t#: $p  HashRef\n}",
		"a reference that may be to a part":                                       "my $x = 'abc';\nmy $r = $ARGV[0] ? \\substr($x, 0, 1) : $main::r;\n$$r = 1;\n#: $$r  Str",
		"an overload writes what it is asked about":                               "package O { use overload bool => sub { $_[0] = undef; 1 }, fallback => 1 }\nmy $o = bless [], 'O';\nif ($o) {\n#: $o  Undef | Blessed[Ref[Array]]\n1 }",
		"and not where it is asked whether it is there":                           "package O { use overload bool => sub { $_[0] = undef; 1 }, fallback => 1 }\nmy $o = $ARGV[0] ? bless [], 'O' : undef;\nif (defined $o) {\n#: $o  Blessed[Ref[Array]]\n1 }",
		"what an overload dereferences to":                                        "my @l = (1);\nmy $o;\n{ package O; use overload '@{}' => sub { \\@l } }\n$o = bless {}, 'O';\n$o->[0] = [];\n#: $l[0]  Undef | Int | ArrayRef",
	})
}

// TestGapsName: a gap finds the names in it, however they are written.
func TestGapsName(t *testing.T) {
	holds(t, map[string]string{
		"in a here-document":          "my $x = 1;\neval { print <<A };\n@{[ $x = [] ]}\nA\n#: $x  ArrayRef",
		"a sub in it called before":   "my $x = 1;\nf();\n#: $x  Int | ArrayRef\neval { sub f { $x = [] } };",
		"an input in a here-document": "eval { print <<A };\n@{[ $ENV{A} = [] ]}\nA\nmy $x = $ENV{A};\n#: $x  Undef | Str | ArrayRef",
		"an input in one in a string": "eval { my $z = \"a@{[ <<A ]}\"; 1 };\n@{[ $ENV{A} = [] ]}\nA\nmy $x = $ENV{A};\n#: $x  Undef | Str",
		"an input in one in a code":   "my $z = <<B;\n@{[ <<A ]}\n@{[ $ENV{A} = [] ]}\nA\nB\nmy $x = $ENV{A};\n#: $x  Undef | Str | ArrayRef",
		"after a comment":             "my ( $x, $y ) = ( 1, 1 );\neval { $ # c\n x = [] };\n#: $x  ArrayRef\n#: $y  Int",
		"not of ASCII":                "use utf8;\nmy ( $é, $y ) = ( 1, 1 );\neval { $é = [] };\n#: $é  ArrayRef\n#: $y  Int",
		"in a string, not of ASCII":   "use utf8;\nmy ( $é, $y ) = ( 1, 1 );\nmy $s = \"@{[ $é = [] ]}\";\n#: $é  ArrayRef\n#: $y  Int",
		"a string eval in it":         "my $x = 1;\neval { eval $ARGV[0] };\n#: $x  Scalar",
		"an s///ee in it":             "my $x = 1;\neval { s/a/$ARGV[0]/ee };\n#: $x  Scalar",
		"a here-document in a string": "my $x = 1;\neval { my $z = \"a@{[ <<A ]}\"; 1 };\n@{[ $x = [] ]}\nA\n#: $x  Scalar",
		"a here-document in an s///e": "my $x = 1;\neval { s/a/<<A/e; 1 };\n@{[ $x = [] ]}\nA\n#: $x  Scalar",
		"a word in a string":          "my $x = 1;\neval { print 'eval it' };\n#: $x  Int",
	})
}

// TestOperandsHaveBytes: each operand has the bytes that say it, one that is worked out too.
func TestOperandsHaveBytes(t *testing.T) {
	src := "my $x = 1 + 2;\nmy $y = \"a$x\" . ($x || 'b');\n"
	p, _, err := program("program.pl", []byte(src), cache, load.INC{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	said := map[string]bool{}
	for _, op := range p.ops {
		for _, a := range op.Args {
			if a.end == 0 {
				t.Errorf("an operand of %q has no bytes", src[op.Start:op.End])
			}
			said[src[a.start:a.end]] = true
		}
	}
	for _, want := range []string{"1 + 2", "$x", "\"a$x\"", "'b'"} {
		if !said[want] {
			t.Errorf("no operand is %q", want)
		}
	}
}

// TestAskAtStatement asks at the first byte of a statement, where no blank stands before it.
func TestAskAtStatement(t *testing.T) {
	const before = "my $x = 1;"
	for _, after := range []string{"print 1;", "\nprint 1;", "{ $x = [] }", ""} {
		a, err := Analyze("program.pl", []byte(before+after), cache, load.INC{}, Question{Byte: len(before), Expr: "$x"})
		if err != nil {
			t.Fatal(err)
		}
		if got := a.Type(0).String(); got != "Int" {
			t.Errorf("before %q: $x is %s, want Int", after, got)
		}
	}
}

// TestPanicIsAnError: a fault in the analysis of one file is an error of that file.
func TestPanicIsAnError(t *testing.T) {
	src := []byte("push @INC => 1;\n")
	if _, err := Analyze("program.pl", src, cache, load.INC{}); err != nil {
		t.Error(err)
	}
	was := rules[opMove]
	defer func() { rules[opMove] = was }()
	rules[opMove] = func(*run, OpID, *Op) Type { panic("a fault") }
	var refusal *source.Refusal
	if a, err := Analyze("program.pl", src, cache, load.INC{}); a != nil || err == nil || errors.As(err, &refusal) {
		t.Errorf("a rule panics, and Analyze gives %v, %v", a, err)
	}
}

// TestMuchWork has files with thousands of variables and blocks. One is worked out all the same, and the other is given
// up, and says any value and that it was.
func TestMuchWork(t *testing.T) {
	each := func(n int, format string) string {
		var b strings.Builder
		for i := range n {
			fmt.Fprintf(&b, format, i)
		}
		return b.String()
	}
	for _, c := range []struct {
		name, src, want string
		gaveUp          bool
	}{
		{"variables times blocks", each(4000, "my $v%d = 1;\n") + each(4000, "if (@ARGV) { $v%[1]d = undef }\n") + each(4000, "print $v%d;\n"), "Undef | Int", false},
		{"variables times evals", each(4000, "my $v%[1]d = 1;\nsub f%[1]d { eval \"$_[0]\"; $v%[1]d }\n"), "Scalar", true},
		{"loop variables times what they stand for", "my ($v7, @z);\n" + each(4000, "for my $x%[1]d ($v7, @z) { $x%[1]d = %[1]d }\n"), "Scalar", true},
		{"names times blocks", each(4000, "my $v%[1]d = 1; my $r%[1]d = \\$v%[1]d;\n") + each(4000, "if (@ARGV) { ${$r%[1]d} = 'a' }\n") + each(4000, "print $v%d;\n"), "Scalar", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			a, err := Analyze("program.pl", []byte(c.src), cache, load.INC{}, Question{Byte: len(c.src), Expr: "$v7"})
			if err != nil {
				t.Fatal(err)
			}
			if a.run.steps > 3*maxSteps { // those of the lowering count too
				t.Errorf("took %d steps", a.run.steps)
			}
			if got := a.Type(0).String(); got != c.want || a.GaveUp() != c.gaveUp {
				t.Errorf("$v7 is %s, gave up %v; want %s, %v", got, a.GaveUp(), c.want, c.gaveUp)
			}
		})
	}
}
