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
		"an eval block":                        "my ( $x, $y ) = ( 1, 1 );\nmy $got = eval { $x = [] };\n#: $x  Int | ArrayRef\n#: $y  Int\n#: $got  Undef | Int | ArrayRef",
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
		"a goto to a label":           "my $x = 1;\nif ( $ARGV[0] ) { $x = []; goto L }\n$x = {};\nL: my $y = $x;\n#: $y  Undef | Int | ArrayRef | HashRef",
	})
}

// TestOtherNames: a write by another name for a variable, and by code that a call or a pattern runs.
func TestOtherNames(t *testing.T) {
	holds(t, map[string]string{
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
		"a name written before it is read": "my ( $x, $y ) = ( undef, [] );\nmy ($z) = ( ( $x, 1 )[0], $x = [] );\n#: $z  Undef | Int | ArrayRef\n( ( $x = {} ) ? $y : $y ) = ( $ARGV[0] ? $x : 1 );\n#: $y  Int | ArrayRef | HashRef",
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
		"several words":       "use Unread qw(time length);\n" + all,
		"a list":              "use Unread ( 'time', 'length' );\n" + all,
		"words in a list":     "use Unread ( qw(time), 'length' );\n" + all,
		"after a version":     "use Unread 1.0 qw(time length);\n" + all,
		"other names":         "use Unread qw(oct other $scalar);\nmy $x = time;\n#: $x  Int",
		"nothing":             "use Unread ();\nmy $x = time;\n#: $x  Int",
		"one no sub replaces": "use re 'eval';\nmy $m;\neval q{$m = 'a' =~ /$ARGV[0]/ ? 1 : 0};\n#: $m  Scalar",
		"a tag":               "use Unread ':all';\n" + all,
		"a tag among words":   "use Unread qw(abs :all);\n" + all,
		"an option":           "use Unread 'abs', -foo => [1];\n" + all,
		"names worked out":    "use Unread map { $_ } 'abs';\n" + all,
		"one worked out":      "use Unread 'abs', lc 'TIME';\n" + all,
		"in a sub":            "sub f { use Unread qw(time length) }\n" + all,
		"in a gap":            "eval { use Unread qw(time length); 1 };\n" + all,
		"in a phaser":         "BEGIN { eval { use Unread qw(time length); 1 } }\n" + all,
		"no word of its own":  "use Unread ':all';\nmy $x = defined $ARGV[0];\n#: $x  True | False",
		"what it takes over":  "use Unread ':all';\nmy ( $r, $g, $p, $f, $n ) = ( scalar <STDIN>, scalar <*.c>, scalar `ls`, __FILE__, not 1 );\n#: $r  Scalar\n#: $g  Scalar\n#: $p  Scalar\n#: $f  Scalar\n#: $n  Scalar",
		"CORE:: keeps it":     "use Unread ':all';\nmy $x = CORE::time;\n#: $x  Int",
		"not as a test":       "use Unread ':all';\nmy $x = 1;\nif ( not $x ) {\n#: $x  Scalar\n}",
		"reftype by a tag":    "use Unread ':all';\nuse Scalar::Util;\nmy $x = $ARGV[0] ? 1 : [];\nif ( reftype($x) eq 'ARRAY' ) {\n#: $x  Scalar\n}",
		"one put together":    "use Unread 'ti' . 'me', 'length';\n" + all,
		"ref as a test":       "use Unread ':all';\nmy $x = $ARGV[0] ? 1 : [];\nif ( ref $x ) {\n#: $x  Scalar\n}",
		"blessed as a test":   "use Unread qw(reftype);\nuse Scalar::Util;\nmy $x = $ARGV[0] ? 1 : [];\nif ( reftype($x) eq 'ARRAY' ) {\n#: $x  Scalar\n}",
	})
}

// TestReferences: how many references a `\\` gives, and to what.
func TestReferences(t *testing.T) {
	many := "\n#: $h  Undef | ScalarRef | ArrayRef | HashRef | CodeRef\n#: $k  Undef | ScalarRef | ArrayRef | HashRef | CodeRef"
	unseen := "\n#: $h  Undef | ScalarRef | ArrayRef | HashRef | CodeRef | Blessed[Ref[Scalar]] | Blessed[Ref[Array]] | Blessed[Ref[Hash]] | Blessed[Ref[Code]] | Blessed[Ref[Glob]]\n#: $k  Undef | ScalarRef | ArrayRef | HashRef | CodeRef | Blessed[Ref[Scalar]] | Blessed[Ref[Array]] | Blessed[Ref[Hash]] | Blessed[Ref[Code]] | Blessed[Ref[Glob]]" // outside code may have blessed what it gives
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
		"a slice takes what it has keys for":   "my ( %h, $x );\n( @h{'k', 'l'}, $x ) = ( [], 1, {} );\n#: $x  Undef | Int | ArrayRef | HashRef\n#: $h{k}  Undef | Int | ArrayRef | HashRef",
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
		"a do that ends in a sub":              "my $x = do { 5; sub f {} };\n#: $x  Scalar",
		"a do that ends in a loop":             "my $x = do { 5; for (()) {} };\n#: $x  Scalar",
		"a do that ends in a for":              "my ( $x, $y ) = 1;\n$y = do { 5; $x++ for 1 };\n#: $y  Scalar",
		"a do that ends in a while":            "my ( $x, $y ) = 1;\n$y = do { 5; $x++ while $x < 3 };\n#: $y  Scalar",
		"references to a list":                 "my @q;\nmy @r = \\( @q, 1 );\nmy ( $a1, $b1 ) = \\( @q, 1 );\n#: $a1  ArrayRef\n#: $b1  ScalarRef",
		"references to an array's":             "my @q;\nmy ($a1) = \\(@q);\n#: $a1  Undef | ScalarRef",
		"a big modulus":                        "my ( $x, $y ) = ( 1.5, $ARGV[0] );\nmy $z = $x % 3;\n#: $z  Int\n$z = $x % $y;\n#: $z  Num | Inf | NaN",
		"a modulus past 64 bits":               "my ( $x, $y ) = ( 1.5, 1e20 );\nmy $z = $x % $y;\n#: $z  Num\n$z = $x % 1e20;\n#: $z  Num",
		"overloads of functions":               "package I { use overload '-X' => sub { [] } }\nmy $o = $ARGV[0] ? bless [], 'I' : 1;\nmy ( $e, $q, $s, $c, $x, $l, $a, $b ) = ( -e $o, sqrt $o, sin $o, cos $o, exp $o, log $o, atan2( $o, 1 ), atan2( 1, $o ) );\n#: $e  Scalar\n#: $q  Scalar\n#: $s  Scalar\n#: $c  Scalar\n#: $x  Scalar\n#: $l  Scalar\n#: $a  Scalar\n#: $b  Scalar",
		"exp":                                  "my $x = exp $ARGV[0];\n#: $x  Num | Inf | NaN",
		"a pattern of file names":              "my $x = <*.c>;\n#: $x  Undef | Str",
		"exec":                                 "my $x = exec 'none';\n#: $x  Int",
		"bless of a pattern":                   "my $x = bless qr/x/, 'C';\n#: $x  Blessed[Ref]",
		"chop of False":                        "my $x = !1;\nchop $x;\n#: $x  Str | False",
		"a handle with an overload":            "package I { use overload '<>' => sub { [] } }\nmy $o = bless [], 'I';\nmy $x = <$o>;\n#: $x  Scalar",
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
		"a defer after a die":                  "use feature qw(defer try);\nno warnings;\nmy ( $x, $y ) = 1;\neval { defer { $y = $x } $x = []; die if $ARGV[0]; $x = {} };\n#: $y  Undef | Int | ArrayRef | HashRef",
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
		"the variable of a catch":                                 "my ($x, $y);\ntry { die [] } catch ($e) {\n#: $e  Scalar\n$x = $e;\n}\n#: $x  Scalar\nsub f { try { die 'x' } catch ($e) { return $e } }\n$y = f();\n#: $y  Scalar",
		"a sub writes $_ for a loop":                              "my @l = ('a');\nsub norm { $_ = {} unless ref }\nnorm() for @l;\n#: $l[0]  Scalar\nmy ($x, $y) = ('a', 'b');\nfor ($x) {\nnorm();\n#: $_  Scalar\n}\n#: $x  Scalar\n#: $y  Str",
		"a sub writes the package variable of a loop":             "our $i;\nmy $x = 1;\nsub w { $i = [] }\nfor $i ($x) { w() }\n#: $x  Scalar",
		"goto of a value is a call":                               "my $code = sub { [] };\nsub f { goto $code }\nmy $x = f();\n#: $x  ArrayRef\nsub g { goto \\&f }\n$x = 1;\n$x = g();\n#: $x  ArrayRef",
		"a glob is another name for a variable":                   "our ($g, @g, %g);\nmy ($x, @x, %x) = 1;\n*g = \\$x;\n$g = [];\n#: $x  Scalar\n*g = \\@x;\npush @g, {};\n#: $x[0]  Scalar\n*g = \\%x;\n$g{k} = 1;\n#: $x{k}  Scalar",
		"a string names an array of the package":                  "no strict 'refs';\nour (@arr, %arr);\nmy $m = 'arr';\npush @$m, [];\n#: $arr[0]  Scalar\n@{\"main::arr\"} = (1);\n#: $arr[0]  Scalar\n${\"${m}\"}{k} = {};\n#: $arr{k}  Scalar",
		"a glob gives its array":                                  "our @arr = (1);\n*arr{ARRAY}->[0] = [];\n#: $arr[0]  Scalar",
		"a call without a list has the same @_":                   "sub more { push @_, [] }\nsub f { &more; $_[-1] }\nmy $x = f(1);\n#: $x  Undef | Int | ArrayRef\nsub all { @_ = ({}) }\nsub g { &all; my ($y) = @_; $y }\n$x = g(1);\n#: $x  Undef | Int | HashRef",
		"a prototype may read $_":                                 "sub same :prototype(_) { $_[0] }\n$_ = [];\nmy $x = same;\n#: $x  Scalar",
		"a tie by another name":                                   "package T { sub TIESCALAR { bless [] } sub FETCH { [] } sub STORE { } }\nmy ($x, $y, $z, $w) = (1, 1, 1, 1);\nmy $r = \\$x;\ntie $$r, 'T';\n$x = 1;\n#: $x  Scalar\nsub t { tie $_[0], 'T' }\nt($y);\n$y = 1;\n#: $y  Scalar\ntie $_, 'T' for $z;\n$z = 1;\n#: $z  Scalar",
		"references to what a my in parentheses has":              "my ($r) = \\(my @x);\n#: $r  Undef | ScalarRef",
		"qq with a quote interpolates":                            "no strict 'refs';\nmy $x;\nmy $s = qq'$x->[0][1]';\n#: $x  ArrayRef",
		"a sub that was undefined may be found by AUTOLOAD":       "our $AUTOLOAD;\nsub z { 1 }\nsub AUTOLOAD { [] }\nundef &z;\nmy $x = z();\n#: $x  Scalar",
		"the last index by another name":                          "my @a = (1, 2, []);\n$_ = 0 for $#a;\n#: $a[2]  Scalar\nmy @b = (1, []);\nmy $r = \\$#b;\n$$r = 0;\n#: $b[1]  Scalar",
		"a glob for $_":                                           "my $x = 1;\n{\nlocal *_ = \\$x;\n$_ = [];\n}\n#: $x  Scalar",
		"a missing element as an argument":                        "sub f { 1 }\nmy @a = (7, 8, 9);\n$a[4] = 5;\nf($a[-2]);\n#: $a[2]  Undef | Int",
		"sort without a block":                                    "my @l = ([], 1);\nmy @s = sort @l;\n#: $s[0]  Undef | Int | ArrayRef\n$_ = {} for sort @l;\n#: $l[0]  ArrayRef | HashRef",
		"a sort sub writes $a":                                    "sub by { $a = []; 0 }\nmy @l = (1, 2);\nmy @s = sort by @l;\n#: $l[0]  Scalar",
		"chop of every element":                                   "my @l = (1, 'ab');\nchop(@l);\n#: $l[1]  Str\nmy %h = (a => 1);\nchop(%h);\n#: $h{a}  Undef | Str",
		"a reference to a part of a string":                       "my $x = 1;\nmy $r = \\vec($x, 0, 8);\n$$r = 65;\n#: $x  Str",
		"a glob as a value":                                       "our ($x, $y, @z) = (1, 1);\n${*x} = [];\n#: $x  Scalar\nmy $g = *z;\npush @$g, [];\n#: $z[0]  Scalar\n#: $y  Int",
		"the names of a package":                                  "our $x = 1;\n$main::{x} = \\[];\n#: $x  Scalar",
		"%ENV holds strings":                                      "$ENV{A} = [];\nmy $x = $ENV{A};\n#: $x  Undef | Str | ArrayRef",
		"words before a fat comma":                                "my @a;\nmy $x = 5;\npush @a => [];\n#: $a[0]  ArrayRef\nmy @b = ($x => [], foo::bar => 1);\n#: $b[0]  Int\n#: $b[2]  Str\nmy $r = [];\nbless $r => 'K';\n#: $r  Blessed[Ref[Array]]\nmy %h = (-k => {});\n#: $h{-k}  Undef | HashRef",
		"grep writes what its list made":                          "my @m = grep { $_ = [$_]; 1 } split /,/, 'a,b';\n#: $m[0]  Undef | Str | ArrayRef\nmy @n = sort { $a = {}; 0 } split /,/, 'a,b';\n#: $n[0]  Undef | Str | HashRef\nmy @o = grep { ref } map { $_ } 1, [];\n#: $o[0]  Undef | Int | ArrayRef",
		"code in a scalar as a method":                            "package O { sub new { return bless {}, shift } sub m { return 7 } }\nmy (%s, $y);\nmy $m = sub { my ($o, $k, $v) = @_; $s{$k} = $v };\nmy $o = O->new;\n$o->$m('a', []);\n#: $s{a}  Undef | ArrayRef\n$o->${\\sub { $y = $_[1] }}({});\n#: $y  Undef | HashRef\nmy $name = 'm';\nmy $x = $o->$name;\n#: $x  Scalar",
		"a constant holds code":                                   "my ($x, $y);\nuse constant CB => sub { $x = $_[0] };\nCB->([]);\n#: $x  Scalar\nuse constant { CD => sub { $y = shift; 1 }, N => 2 };\nCD->({});\n#: $y  Scalar\nuse constant L => [1];\npush @{+L}, {};\nmy $z = L->[1];\n#: $z  Scalar",
		"a block for a sub that is not read":                      "use Unread qw(block_it);\nmy $x = 1;\nmy $e = block_it { $x = []; die 'x' };\n#: $e  Scalar\n#: $x  Int | ArrayRef\nsub f { block_it { return 5 }; return {} }\nmy $z = f();\n#: $z  HashRef | Blessed[Ref[Hash]]\nmy @l = block_it { return [] if $_[0] > 1; 7 } 1;\n#: $l[0]  Scalar",
		"a block that gives the object of a method":               "package O { sub new { return bless {}, shift } sub mm { return [] } }\nmy $x = 1;\nmy $y = mm { $x = {}; O->new };\n#: $x  Int | HashRef\n#: $y  Scalar",
		"a BEGIN writes elements":                                 "my %l;\nmy (@m, @n, $s);\nBEGIN { $l{a} = []; $m[0] = {}; my $r = \\@n; $r->[1] = []; my $t = \\$s; $$t = [] }\n#: $l{a}  Undef | ArrayRef\n#: $m[0]  Undef | HashRef\n#: $n[1]  Undef | ArrayRef\n#: $s  Undef | ArrayRef\nmy %own = (a => 1);\nBEGIN { $own{a} = [] }\n#: $own{a}  Undef | Int | ArrayRef",
		"a sub that writes before the my":                         "f();\nmy %l;\nmy (@m, $s);\nsub f { $l{a} = []; $m[0] = {}; my $r = \\$s; $$r = [] }\n#: $l{a}  Undef | ArrayRef\n#: $m[0]  Undef | HashRef\n#: $s  Undef | ArrayRef",
		"what a handle is made in":                                "pipe(my ($r, $w));\n#: $r  GlobRef\n#: $w  GlobRef\nmy ($p, $q);\npipe(($p, $q));\n#: $q  GlobRef\nopen(my ($f), '<', '/etc/hostname');\n#: $f  GlobRef | Blessed[Ref[Glob]]\nopendir my ($d), '/';\n#: $d  GlobRef\nmy %h;\npipe($h{r}, $h{w});\n#: $h{w}  GlobRef\nuse Socket;\nsocketpair(my $s, my $t, AF_UNIX, SOCK_STREAM, 0);\n#: $t  GlobRef\nsocket(my ($u), AF_UNIX, SOCK_STREAM, 0);\n#: $u  GlobRef\nmy $e = [1];\npipe($u, $e->[3]);\nmy $hole;\nfor my $x (@$e) { $hole = $x if !$x }\n#: $hole  Undef | Int",
		"qw is repeated as a list":                                "my @w = qw(a b) x 2;\n#: $w[3]  Str\n#: $w[4]  Undef\nmy $s = qw(a b) x 2;\n#: $s  Str",
		"a pattern is a reference to its text":                    "my $r = qr/a/;\nmy $x = ${$r};\n#: $x  Scalar\nno strict 'refs';\n'o' =~ /(o)/;\nmy $n = 1;\nmy $y = ${$n};\n#: $y  Scalar",
		"a goto back over a my":                                   "my $n = 0;\nAGAIN:\nmy $x;\nmy (@a, %h);\n#: $x  Undef | ArrayRef\n#: $a[0]  Undef | HashRef\n#: $h{a}  Undef | ArrayRef\nif (!$n++) { $x = []; @a = ({}); $h{a} = []; goto AGAIN }",
		"a container is made in one of two":                       "my $h = 5;\nmy $n = keys %{($h = undef) || {}};\n#: $h  Undef | HashRef\nmy $e;\npush @{$e || []}, 1;\n#: $e  Undef | ArrayRef\nmy $d;\npush @{$d ||= []}, 1;\n#: $d  ArrayRef",
		"a backslash between the parts of an s":                   "my $x = 'a_b';\nmy $s = $x =~ s\\_\\-\\r;\n#: $s  Str\nmy $m = $x =~ m\\a\\;\n#: $m  True | False",
		"what is written to pos":                                  "my $x = 'abc';\nmy $z;\nfor my $o (pos $x) { $o = '1x'; $z = $o }\n#: $z  Undef | Str\nmy @a = (1, 2);\nfor ($#a) { $_ = '1x'; $z = $_ }\n#: $z  Str",
		"another name for a my":                                   "use feature 'refaliasing';\nno warnings;\n\\my $x = \\my $y;\n$x = [];\n#: $y  Scalar\nmy @a = (1, 2);\n\\my @b = \\@a;\n$b[0] = {};\n#: $a[0]  Scalar",
		"keys that are not strings":                               "package T { sub TIEHASH { return bless [], shift } sub FIRSTKEY { return [] } sub NEXTKEY { return } sub FETCH { return 1 } }\ntie my %h, 'T';\nmy ($k) = keys %h;\n#: $k  Scalar\nmy $r = \\%h;\nmy ($l, $v) = each %$r;\n#: $l  Scalar\nmy %p = (a => 1);\nmy ($m) = %p{[]};\n#: $m  Undef | Str | ArrayRef\nmy ($o) = keys %p;\n#: $o  Undef | Str",
		"a tied variable gets a reference":                        "my ($x, $y, $z, $w) = (1, 1, 1, 1);\npackage T { sub TIESCALAR { return bless [], shift } sub TIEHASH { return bless [], shift } sub STORE { ${$_[-1]} = [] } sub FETCH { ${$_[1]} = [] if @_ > 1; return 1 } }\ntie my $t, 'T';\n$t = \\$x;\n#: $x  Scalar\ntie my %h, 'T';\n$h{a} = \\$y;\n#: $y  Scalar\nmy $got = $h{\\$z};\n#: $z  Scalar\nmy @got = @h{\\$w};\n#: $w  Scalar",
		"a builtin that gives the variable itself":                "my ($x, $y, $z) = ([], [], []);\n$_ = 5 for bless($x, 'K');\n#: $x  Int | Blessed[Ref[Array]]\nsub f { $_[0] = 5 }\nf(undef $y);\n#: $y  Undef | Int\nmy %h = (a => []);\n$_ = 5 for delete local $h{a};\n#: $h{a}  Undef | Int | ArrayRef\n${\\bless $z} = 7;\n#: $z  Int | Blessed[Ref[Array]]",
		"a sort in a sort writes its list":                        "my $q = 1;\nmy @x = sort { $q = (sort { $a = *STDOUT; 0 } split /,/, 'a,b')[0]; 0 } 1, 2;\n#: $q  Scalar\nsub by { $a = []; 0 }\nmy @y = sort by split /,/, 'a,b';\n#: $y[0]  Scalar",
		"an attribute's class":                                    "package L;\nsub MODIFY_SCALAR_ATTRIBUTES { ${$_[1]} = 5; return }\nsub MODIFY_ARRAY_ATTRIBUTES { $_[1][0] = []; return }\nmy $x :Foo;\n#: $x  Scalar\nmy @l :Foo;\n#: $l[0]  Scalar\nmy $y = 1;\n#: $y  Int",
		"another name for a my in a list":                         "use feature 'refaliasing';\nno warnings;\nmy @c = (1);\n(\\my $x) = \\my $y;\n$x = 3;\n#: $y  Scalar\n(\\my @b, \\my %h) = (\\@c, {});\n$b[0] = [];\n#: $c[0]  Scalar",
		"a key that is a constant":                                "my %h = (a => 1);\nmy ($k) = %h{!!0};\n#: $k  Undef | Str | False",
		"a loop variable whose place is tied later":               "package T { sub TIESCALAR { return bless [] } sub FETCH { return [] } sub STORE { return } }\nmy ($s, @a) = (1, 1, 2);\nfor my $p ($s) {\n\t$p = {};\n\t#: $p  Scalar\n\tfor my $q ($p) {\n\t\t$q = 1;\n\t\t#: $q  Scalar\n\t}\n\ttie $s, 'T';\n}\nfor my $p (@a) {\n\t$p = 1;\n\t#: $p  Scalar\n\ttie $a[1], 'T';\n}\nsub f {\n\tfor my $p ($_[0]) {\n\t\t$p = 1;\n\t\t#: $p  Scalar\n\t}\n}\nf($s);",
		"a tie by a loop variable":                                "package T { sub TIESCALAR { return bless [] } sub FETCH { return [] } sub STORE { return } }\nmy ($s, @a) = (1, 1);\ntie $_, 'T' for $s, @a;\nfor my $p ($s) {\n\t$p = 1;\n\t#: $p  Scalar\n}\nfor my $p (@a) {\n\t$p = 1;\n\t#: $p  Scalar\n}\n$s = 1;\n#: $s  Scalar",
		"a list assignment of what a part of it has just written": "my ($p, $q) = (5, 1);\n($q, $p) = ([], (undef $q));\n#: $p  Undef | ArrayRef\n($q, $p) = ({}, ($q = 1));\n#: $p  Int | HashRef\nmy @l;\n($q, @l) = ({}, 1, (undef $q));\n#: $l[1]  Undef | HashRef\n($q, my %h) = ([], 'a', (undef $q));\n#: $h{a}  Undef | ArrayRef",
		"a test before a STORE":                                   "package S { sub TIESCALAR { return bless [] } sub FETCH { return 1 } sub STORE { ${$_[1]} = [] if ref $_[1]; return } }\nmy $s = 0;\nif (!ref $s) {\n\ttie my $t, 'S';\n\t$t = \\$s;\n\t#: $s  Scalar\n}",
		"a loop variable over what no tie reaches":                "my $s = 1;\nfor my $p ($s) {\n\t$p = {};\n\t#: $p  HashRef\n}",
		"a reference that may be to a part":                       "my $x = 'abc';\nmy $r = $ARGV[0] ? \\substr($x, 0, 1) : $main::r;\n$$r = 1;\n#: $$r  Str",
		"what an overload dereferences to":                        "my @l = (1);\nmy $o;\n{ package O; use overload '@{}' => sub { \\@l } }\n$o = bless {}, 'O';\n$o->[0] = [];\n#: $l[0]  Scalar",
	})
}

// TestGapsName: a gap finds the names in it, however they are written.
func TestGapsName(t *testing.T) {
	holds(t, map[string]string{
		"in a here-document":          "my $x = 1;\neval { print <<A };\n@{[ $x = [] ]}\nA\n#: $x  Int | ArrayRef",
		"a sub in it called before":   "my $x = 1;\nf();\n#: $x  Int | ArrayRef\neval { sub f { $x = [] } };",
		"an input in a here-document": "eval { print <<A };\n@{[ $ENV{A} = [] ]}\nA\nmy $x = $ENV{A};\n#: $x  Undef | Str | ArrayRef",
		"an input in one in a string": "eval { my $z = \"a@{[ <<A ]}\"; 1 };\n@{[ $ENV{A} = [] ]}\nA\nmy $x = $ENV{A};\n#: $x  Undef | Str",
		"an input in one in a code":   "my $z = <<B;\n@{[ <<A ]}\n@{[ $ENV{A} = [] ]}\nA\nB\nmy $x = $ENV{A};\n#: $x  Undef | Str | ArrayRef",
		"after a comment":             "my ( $x, $y ) = ( 1, 1 );\neval { $ # c\n x = [] };\n#: $x  Int | ArrayRef\n#: $y  Int",
		"not of ASCII":                "use utf8;\nmy ( $é, $y ) = ( 1, 1 );\neval { $é = [] };\n#: $é  Int | ArrayRef\n#: $y  Int",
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
