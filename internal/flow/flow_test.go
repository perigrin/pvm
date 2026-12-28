// ABOUTME: Small programs for what the frame does by itself: strings with code, ways and jumps, tests, constants,
// ABOUTME: readings, and what is not lowered yet. Each asks for types as the programs of testdata do.

package flow

import (
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/load"
)

// holds analyses each program and compares its types with its comments.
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
			a, err := Analyze("program.pl", []byte(src), cache, load.INC{}, questions...)
			if err != nil {
				t.Fatal(err)
			}
			for i, w := range want {
				if got := a.Type(i).String(); got != w {
					t.Errorf("%d: %s is %s, want %s", i, questions[i].Expr, got, w)
				}
			}
		})
	}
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
		"one variable is its text":        "my $x = 1;\nmy $s = \"$x\";\n#: $s  Str",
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
	src := "my ( $x, $y ) = ( 1, 1 );\nuse feature 'indirect';\nmy $o = new Foo::Bar( [ $x = 'a' ] );\n#: $x  Str\n#: $y  Int"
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
			l.at = append(l.at, value{m})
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
		"an eval block":    "my ( $x, $y ) = ( 1, 1 );\nmy $got = eval { $x = [] };\n#: $x  Scalar\n#: $y  Int\n#: $got  Scalar",
		"an eval string":   "my ( $x, $y ) = ( 1, 1 );\neval $ARGV[0];\n#: $x  Scalar\n#: $y  Scalar",
		"a defer":          "use feature 'defer';\nmy $x = 1;\n{ defer { $x = [] } $x = 2 }\n#: $x  Scalar",
		"a question in it": "eval {\n    my $x = 1;\n#: $x  Scalar\n};",
		"a jump out of it": "my $x = 1;\nfor (1) { eval { last }; $x = [] }\n#: $x  Int | ArrayRef",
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
		"a goto back":                 "my ( $x, $n ) = ( 1, 0 );\nmy $r = \\my $y;\nL: if ($n) { $x = 2; $$r = [];\n#: $x  Scalar\n}\n$r = \\$x;\n$n++;\ngoto L if $n < 2;",
		"a goto to a label":           "my $x = 1;\nif ( $ARGV[0] ) { $x = []; goto L }\n$x = {};\nL: my $y = $x;\n#: $y  Undef | Int | ArrayRef | HashRef",
	})
}

// TestOtherNames: a write by another name for a variable, and by code that a call or a pattern runs.
func TestOtherNames(t *testing.T) {
	holds(t, map[string]string{
		"->$*":                             "my $x = 1;\nmy $r = \\$x;\n$r->$* = [];\n#: $x  Scalar",
		"foreach over ->$*":                "my $x = 1;\nmy $r = \\$x;\n$_ = [] for $r->$*;\n#: $x  Scalar",
		"foreach over reverse":             "my ( $x, $y ) = ( 1, 1 );\nfor ( reverse $x, $y ) { $_ = [] }\n#: $x  Int | ArrayRef",
		"foreach over x":                   "my ( $x, $y, $n ) = ( 1, 1, 2 );\nfor ( ( $x, $y ) x $n ) { $_ = [] }\n#: $x  Int | ArrayRef",
		"a loop variable of a loop":        "my $x = 1;\nmy $r = \\$x;\nfor my $e ($$r) { $e = [] }\n#: $x  Scalar",
		"lent by another sub":              "my $x = 1;\nour $r;\nsub f { $r = \\$x }\nf();\n$$r = [];\n#: $x  Scalar",
		"lent later in a loop":             "my $x;\nour $r;\nfor (1, 2) { $x = 1; $$r = [];\n#: $x  Scalar\n$r = \\$x }",
		"lent before a redo":               "my $x;\nour $r;\n{ $x = 1; $$r = [];\n#: $x  Scalar\n$r = \\$x; redo if $ARGV[0] }",
		"a my in parentheses":              "my $r = \\my ( $x, $y );\n$x = 1;\n$$r = [];\n#: $x  Scalar",
		"what an array holds":              "my $x = 1;\nsub f { $x = 1; $_ = [] for splice @_, 0;\n#: $x  Scalar\n}\nf($x);",
		"split":                            "my $x = 1;\nmy $re = qr/(?{ $x = [] })/;\nmy @l = split $re, 'ab';\n#: $x  Int | ArrayRef",
		"split by a pattern in a variable": "my $x = 1;\nmy $p = '(?{ $x = [] })';\nuse re 'eval';\nmy @l = split $p, 'ab';\n#: $x  Scalar",
		"a pattern in a variable":          "my $x = 1;\nmy $p = '(?{ $x = [] })';\nuse re 'eval';\n'a' =~ $p;\n#: $x  Scalar",
		"a sub that writes calls itself":   "my $x = 1;\nsub f { $x = 1; f() if $ARGV[0];\n#: $x  Int | ArrayRef\n$x = [] }",
		"vec":                              "my $x = 1;\nvec( $x, 0, 8 ) = 65;\n#: $x  Str",
		"a sort block writes":              "my ( $x, $y ) = ( 1, 1 );\nmy @l = sort { $a = []; 0 } $x, $y;\n#: $x  Scalar",
		"a list assignment reads late":     "my ( $x, %h ) = 1;\n( $h{ do { $x = []; 1 } }, my $y ) = ( 0, $x );\n#: $y  ArrayRef",
		"a pattern kept":                   "my $x = 1;\nmy $re = qr/(?{ $x = [] })/;\nmy $y = $x;\n'a' =~ $re;\n#: $y  Int\n#: $x  Int | ArrayRef",
		"a pattern made at run time":       "my $x = 1;\nmy $p = '(?{ $x = [] })';\nuse re 'eval';\n'a' =~ /$p/;\n#: $x  Scalar",
		"an s/// writes":                   "my $x = [];\n$x =~ s/a/b/;\n#: $x  Str | ArrayRef",
		"an s///ee writes":                 "my ( $x, $s ) = ( 1, 'a' );\n$s =~ s/a/'$x = []'/ee;\n#: $x  Scalar",
		"a sub called early":               "f();\nmy $x = 1;\nsub f {\n#: $x  Undef | Int\n}",
		"a sub that calls itself":          "sub f {\n    my $x = 1;\n    my $g = sub { $x = [] };\n    f();\n    $g->();\n#: $x  Int | ArrayRef\n}",
		"a format writes where it runs":    "my $x = 1;\nformat STDOUT =\n@<<\n$x = [], $x\n.\nmy $y = $x;\nwrite;\n#: $y  Int\n#: $x  Scalar",
		"a turn that ends early":           "my ( $s, $n ) = 1;\nfor my ( $x, $y ) ( 1, 2, 3 ) { ( $s, $y ) = ( 'a', 'b' );\n#: $y  Undef | Str\n}",
		"a glob itself":                    "for my $x (*STDOUT) { $x = [];\n#: $x  Scalar\n}",
		"a module's time":                  "use Unread qw(time);\nmy $x = time;\n#: $x  Scalar",
		"a builtin after a module":         "use Unread;\nmy $x = time;\n#: $x  Int",
	})
}

// TestTwice: a statement that changes a variable more than once.
func TestTwice(t *testing.T) {
	holds(t, map[string]string{
		"a read after it":         "my $x = 1.5;\nmy $y = $x++ + $x++;\n#: $x  Num | Inf",
		"a read before both":      "my ( $x, $y, $z ) = 1;\nmy @l = ( $z = 2, $y = $x, $x++, $x = [] );\n#: $y  Int | Inf | ArrayRef",
		"a read between":          "my ( $x, $y ) = 1;\nmy @l = ( $x++, $y = $x, $x = [] );\n#: $y  Int | Inf | ArrayRef",
		"with a call that writes": "my $x = 1;\nmy $c = sub { $x = [] };\nmy $y = $x++ + ( $x = 2 ) + ( $c->(), 1 )[1];\n#: $x  Int | Inf | ArrayRef",
		"on one way only":         "my $x = [];\nmy $y = 1;\n$ARGV[0] && ( $x++ + ( $x = 2 ) ), ( $ARGV[1] ? $x : $y ) = 'a';\n#: $x  Str | ArrayRef",
		"a do-while is several":   "my $x = 1;\ndo { $x++; $x = [];\n#: $x  ArrayRef\n} while $ARGV[0];",
	})
}

func TestValues(t *testing.T) {
	holds(t, map[string]string{
		"the old of a string":       "my $s = 'abc';\nmy $id = $s++;\n#: $id  Str",
		"the old of a reference":    "my $s = [];\nmy $o = $s++;\n#: $o  ArrayRef",
		"the old of undef":          "my $s;\nmy $o = $s++;\n#: $o  Int\n$s = undef;\n$o = $s--;\n#: $o  Undef",
		"a do that ends in a sub":   "my $x = do { 5; sub f {} };\n#: $x  Scalar",
		"a do that ends in a loop":  "my $x = do { 5; for (()) {} };\n#: $x  Scalar",
		"references to a list":      "my @q;\nmy @r = \\( @q, 1 );\nmy ( $a1, $b1 ) = \\( @q, 1 );\n#: $a1  ArrayRef\n#: $b1  ScalarRef",
		"references to an array's":  "my @q;\nmy ($a1) = \\(@q);\n#: $a1  Undef | ScalarRef",
		"a big modulus":             "my ( $x, $y ) = ( 1.5, $ARGV[0] );\nmy $z = $x % 3;\n#: $z  Int\n$z = $x % $y;\n#: $z  Num | Inf | NaN",
		"exp":                       "my $x = exp $ARGV[0];\n#: $x  Num | Inf | NaN",
		"exec":                      "my $x = exec 'none';\n#: $x  Int",
		"bless of a pattern":        "my $x = bless qr/x/, 'C';\n#: $x  Blessed[Ref]",
		"chop of False":             "my $x = !1;\nchop $x;\n#: $x  Str | False",
		"a handle with an overload": "package I { use overload '<>' => sub { [] } }\nmy $o = bless [], 'I';\nmy $x = <$o>;\n#: $x  Scalar",
		"another handle":            "my $x = <$ARGV[0]>;\nmy $h = $ARGV[0];\n$x = <$h>;\n#: $x  Undef | Str",
	})
}

// TestGapsName: a gap finds the names in it, however they are written.
func TestGapsName(t *testing.T) {
	holds(t, map[string]string{
		"in a here-document":          "my $x = 1;\neval { print <<A };\n@{[ $x = [] ]}\nA\n#: $x  Scalar",
		"a sub in it called before":   "my $x = 1;\nf();\n#: $x  Scalar\neval { sub f { $x = [] } };",
		"an input in a here-document": "eval { print <<A };\n@{[ $ENV{A} = [] ]}\nA\nmy $x = $ENV{A};\n#: $x  Scalar",
		"after a comment":             "my ( $x, $y ) = ( 1, 1 );\neval { $ # c\n x = [] };\n#: $x  Scalar\n#: $y  Int",
		"not of ASCII":                "use utf8;\nmy ( $é, $y ) = ( 1, 1 );\neval { $é = [] };\n#: $é  Scalar\n#: $y  Int",
		"in a string, not of ASCII":   "use utf8;\nmy ( $é, $y ) = ( 1, 1 );\nmy $s = \"@{[ $é = [] ]}\";\n#: $é  ArrayRef\n#: $y  Int",
		"a string eval in it":         "my $x = 1;\neval { eval $ARGV[0] };\n#: $x  Scalar",
		"an s///ee in it":             "my $x = 1;\neval { s/a/$ARGV[0]/ee };\n#: $x  Scalar",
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
