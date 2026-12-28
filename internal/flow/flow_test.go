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
		"a sum":         "my $x = 1 + 2 * 3;\n#: $x  Int",
		"a quotient":    "my $x = 1 / 4;\n#: $x  Num",
		"by nought":     "my $x = 1 / 0;\n#: $x  Num | Inf",
		"a big one":     "my $x = 9 ** 9 ** 9;\n#: $x  Inf",
		"joined digits": "my $x = 1 . 2;\n#: $x  Int",
		"minus a word":  "my $x = -foo;\n#: $x  Str",
		"not":           "my $x = !1;\n#: $x  False",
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
	open := func(sure int, at ...Members) Type { return list{at: at, sure: sure}.typ() }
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
