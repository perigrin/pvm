// ABOUTME: What a match leaves in $1, $2 and so on, by its pattern and by where it stands, and what perls 5.42.0 and
// ABOUTME: 5.44.0 have there: with PVM_FLOW_PERL set, each program runs on perl too.

package flow

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/load"
)

// afterK is a program where `$1` is a Str before what, which has a match whose pattern leaves it Undef.
func afterK(what, want string) string {
	return "'k' =~ /(k)/ or die;\n" + what + "\n#: $1  " + want
}

func TestWhatAMatchLeaves(t *testing.T) {
	const kept, set, either = "Str", "Undef", "Undef | Str"
	tests := map[string]string{}
	// Where perl puts back what was there, and where it does not.
	for what, want := range map[string]string{
		"'x' =~ /x/ or die;":                 set,
		"'x' =~ /y/ and die;":                kept,
		"'x' =~ /x/;":                        either,
		"die if 'x' !~ /x/;":                 set,
		"unless ('x' =~ /x/) { die }":        set,
		"my $ok = 'x' =~ /x/ || die;":        set,
		"my $ok = 'x' !~ /x/ && die;":        set,
		"my $ok = 'x' =~ /x/ ? 1 : die;":     set,
		"{ 'x' =~ /x/ or die }":              kept,
		"{ 'x' =~ /x/ or die; last }":        kept,
		"if (1) { 'x' =~ /x/ or die }":       kept,
		"if ('x' =~ /x/) { 1 } else { die }": set,
		"if ('x' =~ /y/) { die } elsif ('x' =~ /x/) { 1 } else { die }":             set,
		"for (1) { 'x' =~ /x/ or die }":                                             kept,
		"for ('x' =~ /x/) { 1 }":                                                    either,
		"for (1) { 'x' =~ /x/ or die; next }":                                       kept,
		"for (1) { { 'x' =~ /x/ or die; next } }":                                   kept,
		"'x' =~ /x/ or die for 1;":                                                  kept,
		"1 for 'x' =~ /x/;":                                                         either,
		"my $i = 0;\nwhile ($i++ < 1) { 'x' =~ /x/ or die }":                        kept,
		"my $i = 0;\nwhile ($i++ < 1 && 'x' =~ /x/) { 1 }":                          kept,
		"my $i = 0;\nuntil ('x' =~ /x/) { 1 }":                                      kept,
		"my $i = 0;\n'x' =~ /x/ while $i++ < 1;":                                    either,
		"my $i = 0;\n$i++ until 'x' =~ /x/;":                                        set,
		"my $i = 0;\ndo { 'x' =~ /x/ or die } while $i++ < 1;":                      kept,
		"my $i = 0;\ndo { 1 } until 'x' =~ /x/;":                                    set,
		"for (my $i = 0; $i < 1 && 'x' =~ /x/; $i++) { 1 }":                         kept,
		"for (my $i = 'x' =~ /x/ || die; $i < 1; $i++) { 1 }":                       set,
		"my @l = map { 'x' =~ /x/ or die; 1 } 1;":                                   kept,
		"my @l = map 'x' =~ /x/ || die, 1;":                                         kept,
		"my @l = grep { 'x' =~ /x/ } 1;":                                            kept,
		"my @l = grep 'x' =~ /x/, 1;":                                               kept,
		"my @l = sort { 'x' =~ /x/ or die; 0 } 1, 2;":                               kept,
		"my @l = split /x/, 'axb';":                                                 kept,
		"my $s = 'x';\n$s =~ tr/x/y/;":                                              kept,
		"my $s = 'x';\n$s =~ s/x/y/ or die;":                                        set,
		"my $s = 'k';\nmy $r = $s =~ s/x/y/r;":                                      either,
		"my $s = 'k';\n$s =~ s/(k)/'x' =~ m{x} or die; 1/e or die;":                 kept,
		"do { 'x' =~ /x/ or die };":                                                 kept,
		"eval { 'x' =~ /x/ or die };":                                               kept,
		"eval { 'x' =~ /x/ or die; die };":                                          kept,
		"eval q{'x' =~ /x/ or die};":                                                kept,
		"sub { 'x' =~ /x/ or die }->();":                                            kept,
		"sub f { 'x' =~ /x/ or die }\nf();":                                         kept,
		"my $s = \"@{[ 'x' =~ /x/ ]}\";":                                            kept,
		"my @a = (1);\nmy $s = $a[ 'x' =~ /x/ ? 0 : die ];":                         set,
		"my $r = [1];\nmy $s = ${ 'x' =~ /x/ or die; $r }[0];":                      kept,
		"my @l = @{ 'x' =~ /x/ ? [] : die };":                                       kept,
		"package P { 'x' =~ /x/ or die }":                                           kept,
		"use feature 'try'; no warnings;\ntry { 'x' =~ /x/ or die } catch ($e) { }": kept,
		"my $i = 0;\n{ 'x' =~ /x/ or die; redo if $i++ < 1; }":                      kept,
		"my ($p) = 'x' =~ /x/ or die;":                                              set,
		"my %h;\n($h{$1}) = 'x' =~ /x/ or die;":                                     either,
		"use feature 'defer'; no warnings;\n{ defer { 'x' =~ /x/ or die } 1; }":     kept,
	} {
		tests[what] = afterK(what, want)
	}
	// The groups of a pattern that has matched: s of what stands between the quotes, by what perl makes of each.
	for _, p := range []struct{ text, pattern, one, two string }{
		{"a", "/(a)/", "Str", "Undef"},
		{"ab", "/(a)(b)/", "Str", "Str"},
		{"b", "/(a)|(b)/", either, either},
		{"b", "/(a)?(b)/", either, "Str"},
		{"b", "/(a)*(b)/", either, "Str"},
		{"ab", "/(a)+(b)/", "Str", "Str"},
		{"ab", "/(a){1,2}(b)/", "Str", "Str"},
		{"b", "/(a){0}(b)/", either, "Str"},
		{"b", "/(a){ 0, 2 }(b)/", either, "Str"},
		{"b", "/(a){,2}(b)/", either, "Str"},
		{"ab", "/(a)(?:(b)|c)/", "Str", either},
		{"a", "/(a|(b))/", "Str", either},
		{"a", "/((b)|a)+/", "Str", either},
		{"a", "/((b)|a)?/", either, either},
		{"ab", "/((a)b)/", "Str", "Str"},
		{"a", "/(?=(a))a/", either, "Undef"},
		{"a", "/(?!(b))(a)/", either, "Str"},
		{"ba", "/(?<=(b))(a)/", either, "Str"},
		{"a", "/(?>(a))/", "Str", "Undef"},
		{"a", "/(a)/n", "Undef", "Undef"},
		{"ab", "/(?<n>a)(b)/n", "Str", "Undef"},
		{"ab", "/(?'n'a)(?P<m>b)/", "Str", "Str"},
		{"ab", "/(?n:(a))(b)/", "Str", "Undef"},
		{"ab", "/(?n)(a)(?-n)(b)/", "Str", "Undef"},
		{"ab", "/((?n)a)(b)/", "Str", "Str"},
		{"ab", "/(?n:(a)(?-n:(b)))/", "Str", "Undef"},
		{"ab", "/(?^:(a))(b)/n", "Str", "Undef"},
		{"a", "/(a) # (b)\n/x", "Str", "Undef"},
		{"a", "/(?x)(a) # (b)\n/", "Str", "Undef"},
		{"a#b", "/(?x:(a))#(b)/", "Str", "Str"},
		{"ab", "/(a)(?#(c)(b)/", "Str", "Str"},
		{"b", "/(a) ?(b)/x", either, "Str"},
		{"b", "/(a)(?#c)?(b)/", either, "Str"},
		{"b", "/(a) # c\n * (b)/x", either, "Str"},
		{"(a", `/\((a)/`, "Str", "Undef"},
		{`\a`, `/\\(a)/`, "Str", "Undef"},
		{"ha", `/\c((a)/`, "Str", "Undef"},
		{"(a", "/[(](a)/", "Str", "Undef"},
		{"]a", "/[](](a)/", "Str", "Undef"},
		{"xa", "/[^](](a)/", "Str", "Undef"},
		{"(a", "/[[:digit:](](a)/", "Str", "Undef"},
		{"(a", `/[\](](a)/`, "Str", "Undef"},
		{"(a)", `/\Q(a)\E(b)?/`, either, either},
		{"b", "/(?|(a)|(b))/", either, either},
		{"b", "/(a)?(?(1)x|(b))/", either, either},
		{"aa", "/(a)(?1)/", either, either},
		{"ab", "/a(*ACCEPT)(b)/", either, either},
		{"ab", "/(a)(*PRUNE)(b)/", either, either},
		{"a", `m|(a)\|(b)|`, either, either},
		{"a|b", `m{(a)\|(b)}`, "Str", "Str"},
		{"a{3}", `m{(a)\{3\}}`, "Str", "Undef"},
		{"a", "m'(a)'", "Str", "Undef"},
		{"a", "/${\\ '(a)'}/", either, either},
		{"abcdefghi", "/(a)(b)(c)(d)(e)(f)(g)(h)(i)/", either, either},
	} {
		tests[p.pattern] = fmt.Sprintf("'%s' =~ %s or die;\n#: $1  %s\n#: $2  %s", strings.ReplaceAll(p.text, `\`, `\\`), p.pattern, p.one, p.two)
	}
	for name, src := range map[string]string{
		"a turn finds what the last one matched":    "for my $i (1, 2) {\n#: $1  Undef | Str\n$i =~ /(.)/ or die;\n#: $1  Str\n}",
		"but not after a next":                      "for my $i (1, 2) {\n#: $1  Undef\n$i =~ /(.)/ or die;\nnext;\n}",
		"nor after a continue":                      "for my $i (1, 2) {\n#: $1  Undef\n$i =~ /(.)/ or die;\n} continue {\n#: $1  Undef\n1;\n}",
		"nor after a step":                          "for (my $i = 0; $i < 2; $i++) {\n#: $1  Undef\n$i =~ /(.)/ or die;\n}",
		"but where there is none":                   "for (my $i = 0; $i < 2; ) {\n#: $1  Undef | Str\n$i++;\n$i =~ /(.)/ or die;\n}",
		"what a step matched stays":                 "for (my $i = 0; $i < 2; $i++, $i =~ /(.)/) {\n#: $1  Undef | Str\n1;\n}",
		"the turns of a map":                        "my @l = map { my $was = $1; $_ =~ /(.)/ or die; $was } 1, 2;\n#: $l[1]  Undef",
		"a block gives the group that it matched":   "'k' =~ /(k)/ or die;\nmy $x = do { 'x' =~ /(y)?x/ or die; $1 };\n#: $x  Undef | Str\nmy $y = do { 'y' =~ /(y)/ or die; $1 };\n#: $y  Str",
		"a pattern that is empty uses the last one": "'a' =~ /(a)|(b)/ or die;\n#: $2  Undef | Str\n'a' =~ /(a)/ or die;\n{ 'a' =~ // }\n#: $1  Undef | Str",
		"a match may not be the one that is read":   "'a' =~ /(a)/ or die;\n#: $1  Str\nmy ($x) = ($1, 'b' =~ /b/);\n#: $x  Undef | Str",
		"another name for a group":                  "'a' =~ /(a)/ or die;\nfor my $x ($1) {\n'b' =~ /b/ or die;\n#: $x  Undef | Str\n}\nmy $r = \\$1;\n'b' =~ /b/ or die;\n#: $$r  Undef | Str",
		"an argument that is a group":               "sub f { 'b' =~ /b/ or die; my ($x) = @_; $x }\n'a' =~ /(a)/ or die;\nmy $x = f($1);\n#: $x  Undef | Str",
		"a call that comes back to the same match":  "sub f { my ($s, $deep) = @_; $s =~ /(a)|b/ or return; defined $1 or return;\n#: $1  Str\nf('b') if $deep;\n#: $1  Undef | Str\n}\nf('a', 1);",
		"a call back":                               "sub f { my ($s, $c) = @_; $s =~ /(a)|b/ or return; defined $1 or return;\n$c->() if $c;\n#: $1  Undef | Str\n}\nf('a', sub { f('b') });",
		"a call that does not":                      "sub g { 'b' =~ /(b)/ }\nsub f { 'a' =~ /(a)/ or return;\ng();\n#: $1  Str\n}\nf();",
		"a sub at its start":                        "sub f {\n#: $1  Undef | Str\n1 }\nf();",
		"the code in a pattern":                     "'ab' =~ /(a)(?{ $_ = $1 })(b)/ or die;\n#: $1  Undef | Str",
		"a loop writes the name of a group":         "for $1 (1, 2) {\n#: $1  Int\n1;\n}",
		"the replacement":                           "my ($s, $x) = 'ab';\n$s =~ s/(a)(c)?/$x = $1; 'q' =~ m{(z)?q} or die; $x/ge;\n#: $x  Undef | Str\n#: $1  Undef | Str",
		"the replacement finds a text":              "my $x = [];\n$x =~ s{A}{\n#: $x  Str | ArrayRef\n1}e or die;",
		"a list without a group":                    "my ($x) = 'a' =~ /a/ or die;\n#: $x  Int\nmy ($y, $z) = 'a' =~ /a/g or die;\n#: $y  Str\n#: $z  Undef | Str",
		"a list that is not tested":                 "my ($x, $y) = 'a' =~ /(a)/;\n#: $x  Undef | Str\n#: $y  Undef",
		"a list that failed":                        "my ($x, @y);\nunless (($x, @y) = 'a' =~ /(b)(c)/) {\n#: $x  Undef\n#: $y[0]  Undef\n1;\n}",
		"a list of a match that is negated":         "if (my ($x) = 'a' !~ /(b)/) {\n#: $x  True | False\n1;\n}",
		"a test with code in a replacement":         "my $x = 'ab';\nmy $y = undef;\nif ($x =~ s/a/$y ? 1 : 2/e) {\n#: $y  Undef\n1;\n} else {\n#: $x  Str\n1;\n}",
		"an array of the groups":                    "my @l;\nif (@l = 'ab' =~ /(a)(c)?/) {\n#: $l[0]  Str\n#: $l[1]  Undef | Str\n1;\n}",
		"a while over a list":                       "my $s = 'a=1';\nwhile (my ($k, $v) = $s =~ /(\\w)=(\\d)/) {\n#: $k  Str\n#: $v  Str\n$s = '';\n}",
	} {
		tests[name] = src
	}
	holds(t, tests)
}

func TestNumericStrings(t *testing.T) {
	// $x is '007', and nobody knows: what looks_like_number or a pattern proves of it is that it converts without a warning.
	const start, some = "use Scalar::Util 'looks_like_number';\nno warnings;\nmy $x = @ARGV ? '007' : join '', '00', 7;\n", "\n#: $x  "
	tests := map[string]string{}
	for test, want := range map[string]string{
		"looks_like_number($x)":                "Str (numeric)",
		"looks_like_number $x":                 "Str (numeric)",
		"!!looks_like_number($x)":              "Str (numeric)",
		"Scalar::Util::looks_like_number($x)":  "Str (numeric)",
		"$x =~ /^[0-9]+$/":                     "Str (numeric)",
		"$x =~ /^[0-7]+$/":                     "Str (numeric)",
		"$x =~ /^\\d+$/a":                      "Str (numeric)",
		"$x =~ /^\\d+$/aa":                     "Str (numeric)",
		"$x =~ /^\\d+$/":                       "Str",
		"$x =~ /^\\d+$/am":                     "Str",
		"$x =~ /^\\d+/a":                       "Str",
		"$x =~ /\\d+$/a":                       "Str",
		"$x =~ /^\\d*$/a":                      "Str",
		"$x =~ /^\\d?$|7/a":                    "Str",
		"$x =~ /^\\d*\\d$/a":                   "Str (numeric)",
		"$x =~ /^\\d{0,3}$/a":                  "Str",
		"$x =~ /^\\d{3}$/a":                    "Str (numeric)",
		"$x =~ /\\A[+-]?\\d+(?:\\.\\d+)?\\z/a": "Str (numeric)",
		"$x =~ /\\A-?\\d+(\\.\\d+)?\\Z/a":      "Str (numeric)",
		"$x =~ /^(\\d+)$/a":                    "Str (numeric)",
		"$x =~ /^ \\d+ $/ax":                   "Str (numeric)",
		"$x =~ /^ [0-9] + $/x":                 "Str (numeric)",
		"$x =~ /^[0-9 ]+$/x":                   "Str",
		"$x =~ /^(\\d+)|a$/a":                  "Str",
		"$x =~ /^[0-9a]+$/":                    "Str",
		"$x =~ /^.+$/":                         "Str",
		"$x =~ m{^[0-9]+$}":                    "Str (numeric)",
		"!($x !~ /^[0-9]+$/)":                  "Str (numeric)",
		"defined $x && looks_like_number($x)":  "Str (numeric)",
		"$x =~ /a/ || looks_like_number($x)":   "Str",
	} {
		tests[test] = start + "if (" + test + ") {" + some + want + "\n1;\n}"
	}
	for _, g := range []struct{ pattern, want string }{
		{`/h(\d+)w/a`, "Str (numeric)"}, {`/h(\d+)w/`, "Str"}, {`/h([0-9]+)w/`, "Str (numeric)"}, {`/h(\d*)w/a`, "Str"}, {`/h(\d+)?w/a`, "Undef | Str (numeric)"}, {`/h(?<n>\d+)w/a`, "Str (numeric)"},
		{`/h(.+)w/`, "Str"}, {`/h(-?\d+(?:\.\d+)?)w/a`, "Str (numeric)"}, {`/h( \d+ )w/ax`, "Str (numeric)"}, {`/h([0-9 ]*[0-9])w/x`, "Str"}, {`/h( \d+)w|h(\d+)w/a`, "Undef | Str"}, {`/(?^:h(\d+))w/a`, "Str"}, {`/h(\d+|0)w/a`, "Str"},
	} {
		tests[g.pattern] = "'h007w' =~ " + g.pattern + " or die;\n#: $1  " + g.want
	}
	for _, c := range []struct{ strings, want string }{ // perl reads a minus with nothing but space around it as a number, and wants that space after it
		{`'- ' "-\n" "- \n" "-\t" "-\x0b" "-  " ' - ' " - \n" "\n- "`, "Str (numeric)"},
		{`'-' '+' "+\n" '+ ' ' + ' " +\n" ' -' "\n-" '--' '-- ' '- -' '-+ ' '- 1' '+ 1' '- x' '-x ' ' ' "\n"`, "Str"},
	} {
		for _, text := range regexp.MustCompile(`'[^']*'|"[^"]*"`).FindAllString(c.strings, -1) {
			tests["the string "+text] = "my $s = " + text + ";\n#: $s  " + c.want
		}
	}
	for name, src := range map[string]string{
		"what is no number":         "my $n = @ARGV;\n$x = [] if $n;\n$x = undef if $n > 1;\n$x = 5 if !$n;\nif (looks_like_number($x)) {\n#: $x  Str (numeric)\n1;\n} else {\n#: $x  Undef | Str | ArrayRef\n1;\n}",
		"a copy":                    "if (looks_like_number($x)) {\nmy $y = $x;\n#: $y  Str (numeric)\nmy @l = ($x);\n#: $l[0]  Str (numeric)\n$x .= 'a';\n#: $x  Str\n}",
		"where paths meet":          "if (@ARGV) { die if !looks_like_number($x) } else { die if $x !~ /^[0-9]+$/ }\n#: $x  Str (numeric)\nif (@ARGV) { $x = 'a' }\n#: $x  Str",
		"a sub of the program":      "sub P::looks_like_number { 1 }\npackage P;\nif (P::looks_like_number($x)) {\n#: $x  Str\n1;\n}",
		"what a number makes of it": "die if !looks_like_number($x);\nmy $y = $x * 2;\nmy $z = -$x;\nmy $s = \"$x\";\n#: $y  Num | Inf | NaN\n#: $s  Str (numeric)",
		"the groups of a list":      "for my $line ('h=2;w=3', 'h=007;w=4') {\nmy ($h, $w) = $line =~ /h=(\\d+);w=(\\d+)/a or next;\n#: $h  Str (numeric)\n#: $w  Str (numeric)\n}",
	} {
		tests[name] = start + src
	}
	holds(t, tests)
}

// TestKindsOfStrings: a string is empty, or one that perl makes a number of without a warning, or another. A type says which,
// all that it may be and no more, and with PVM_FLOW_PERL set, perl has one of those there.
func TestKindsOfStrings(t *testing.T) {
	const start = "no warnings;\nmy ($word, $zeros, $none, $no, $undef) = ('7a', '007', '', !!0);\nmy $any = join '', @ARGV;\n"
	kinds := map[string]Members{}
	for kind, exprs := range map[Members][]string{
		emptyLeaf: {"''", `""`, "$none", "''.''", `"$undef"`, `"$no"`, "$none && $word"},
		numericLeaf: {"'007'", "' 3'", "'3 '", `"3\n"`, "'+5'", "'5.'", "'.5'", "'1e5'", "'0 but true'", "'nan'", "'infinity'", "'1.50'", "'-0'", "'1e+16'", "$zeros", `"$zeros"`,
			"$none || $zeros", "$zeros && $zeros"},
		strLeaf:                           {"'7a'", "' '", "'0x10'", "'1_000'", "'-'", "'.'", "'e5'", `"\0"`, "$word", `"$word"`, "$word || $none", "$none || $word"},
		0:                                 {"'12'", "'-1.5'", "'0'", "'1e+20'", "$undef", "$no", "ref $word"},
		strLeaf | numericLeaf:             {"$any || $word", "$any ? $word : $zeros", "'nano'"},
		strLeaf | emptyLeaf:               {"$any ? $word : $none"},
		numericLeaf | emptyLeaf:           {"$any ? $zeros : $none", "$any ? \"$undef\" : $zeros"},
		strLeaf | numericLeaf | emptyLeaf: {"$any", "$zeros . $word", "$zeros . ''", "$none . $none", "$word x 0", "lc $zeros", "uc $none", "sprintf('%03d', 7)", "chr 65", "substr($zeros, 0, 2)", "join('', 0, 7)"},
	} {
		for _, e := range exprs {
			kinds[e] = kind
		}
	}
	src := start
	for _, e := range slices.Sorted(maps.Keys(kinds)) {
		src += "#? " + e + "\n1;\n"
	}
	questions := probesOf(src)
	a, err := Analyze("program.pl", []byte(src), cache, load.INC{}, questions...)
	if err != nil {
		t.Fatal(err)
	}
	for i, q := range questions {
		if got := a.Type(i).Members & (strLeaf | numericLeaf | emptyLeaf); got != kinds[q.Expr] {
			t.Errorf("%s: other %v, numeric %v, empty %v", q.Expr, got&strLeaf != 0, got&numericLeaf != 0, got&emptyLeaf != 0)
		}
	}
	for _, perl := range filepath.SplitList(os.Getenv("PVM_FLOW_PERL")) {
		for _, args := range [][]string{nil, {"b"}, {"007"}} {
			if narrow, ran := against(t, perl, src, args...); len(narrow) > 0 || ran != len(questions) {
				t.Errorf("%s %v: %d answers to %d\n%s", perl, args, ran, len(questions), strings.Join(narrow, "\n"))
			}
		}
	}
}

// TestGroupsOfModule: a file that other code loads starts with what that code has matched.
func TestGroupsOfModule(t *testing.T) {
	src := "my $x = $1;\n"
	for file, want := range map[string]string{"a.pl": "Undef", "A.pm": "Undef | Str"} {
		a, err := Analyze(file, []byte(src), cache, load.INC{}, Question{Byte: len(src), Expr: "$x"})
		if err != nil {
			t.Fatal(err)
		}
		if got := a.Type(0).String(); got != want {
			t.Errorf("%s: $1 is %s, want %s", file, got, want)
		}
	}
}

// TestAMatchRunAgain: what a test proved of $1 does not hold after a call that comes back to the same match, from
// wherever; what the match leaves does.
func TestAMatchRunAgain(t *testing.T) {
	rec := func(call, want string) string {
		return "sub rec {\nmy ($s, $d, $f) = @_;\n$s =~ /(a)|b/ or die;\nif (defined $1) {\n" + call + ";\n#: $1  " + want + "\n}\n}\n"
	}
	const either, start = "Undef | Str", "sub start {\nif (defined $1) {\nCALL;\n#: $1  WANT\n}\n}\nm1('a', 1);"
	const m1 = "sub m1 { $_[0] =~ /(a)|b/ or die; start() if $_[1] }\n"
	begins := func(call, want string) string {
		return m1 + strings.NewReplacer("CALL", call, "WANT", want).Replace(start)
	}
	holds(t, map[string]string{
		"no call":                rec("$d + 1", "Str") + "rec('a', 1);",
		"another match":          rec("other()", "Str") + "sub other { 'b' =~ /(a)|b/ }\nrec('a', 1);",
		"by name":                rec("rec('b') if $d", either) + "rec('a', 1);",
		"by another sub":         rec("other() if $d", either) + "sub other { rec('b') }\nrec('a', 1);",
		"found by can":           rec("main->can('rec')->('b') if $d", either) + "rec('a', 1);",
		"by a string":            "no strict 'refs';\n" + rec("&{'rec'}('b') if $d", either) + "rec('a', 1);",
		"by a callback":          rec("$f->() if $d", either) + "rec('a', 1, sub { rec('b') });",
		"by a module's sub":      "use Unread 'block_it';\n" + rec("$f->() if $d", either) + "block_it { rec('a', 1, main->can('rec')) } 1;",
		"by a module's hand":     "use List::Util ();\n" + rec("List::Util::first(sub { main->can('rec')->('b') }, 1) if $d", either) + "rec('a', 1);",
		"by a DESTROY":           "sub D::DESTROY { rec('b') }\n" + strings.Replace(rec("undef $o", either), "$s =~", "my $o = $d && bless [], 'D';\n$s =~", 1) + "rec('a', 1);",
		"by a tie":               "sub T::TIESCALAR { bless [] }\nsub T::STORE { rec('b') if $_[1] }\ntie my $o, 'T';\n" + rec("$o = $d", either) + "rec('a', 1);",
		"by a handler":           "local $SIG{__WARN__} = sub { rec('b') };\n" + rec("warn 'x' if $d", either) + "rec('a', 1);",
		"a write dies":           "my $x = 1;\neval { $x = []; $1 = 'a'; $x = 3 };\n#: $x  Int | ArrayRef",
		"into a block by a goto": "no warnings;\n'k' =~ /(k)/ or die;\ngoto L if $ARGV[0];\n'x' =~ /x/ or die;\n{\n'z' =~ /z/ or die;\nL: 1;\n}\n#: $1  Undef | Str",
		"to its first statement": "no warnings;\n'k' =~ /(k)/ or die;\ngoto L if $ARGV[0];\n{\nL: 'z' =~ /z/ or die;\n}\n#: $1  Undef | Str",
		"past a block by a goto": "no warnings;\n'k' =~ /(k)/ or die;\ngoto L if $ARGV[0];\n{\n'z' =~ /z/ or die;\n}\n#: $1  Str\nL: 1;\n#: $1  Str",
		"in the program itself":  "sub D::DESTROY { 'b' =~ /(a)|b/ }\nmy $o = bless [], 'D';\n'a' =~ /(a)|b/ or die;\nif (defined $1) {\nundef $o;\n#: $1  Str\n}",
		"it takes part":          "sub rec {\nmy ($s, $d) = @_;\n$s =~ /(a|1)/ or die;\nif ($1 =~ /^[0-9]+$/) { die }\nrec('1') if $d;\n#: $1  Str\n}\nrec('a', 1);",
		"a number is a text":     "sub rec {\nmy ($s, $d) = @_;\n$s =~ /(a|1)/ or die;\nif (Scalar::Util::looks_like_number($1)) {\n#: $1  Str (numeric)\nrec('a') if $d;\n#: $1  Str\n}\n}\nuse Scalar::Util;\nrec('1', 1);",
		"a caller's match":       begins("m1('b', 0)", either),
		"a caller's by another":  begins("other()", either) + "\nsub other { m1('b', 0) }",
		"a caller's by a name":   begins("main->can('m1')->('b', 0)", either),
		"a caller's by DESTROY":  "sub D::DESTROY { m1('b', 0) }\n" + strings.Replace(begins("undef $o", either), "if (defined", "my $o = bless [], 'D';\nif (defined", 1),
		"none runs":              begins("other()", "Str") + "\nsub other { 1 }",
		"a match of its own":     strings.Replace(begins("other()", "Str"), "if (defined", "'a' =~ /(a)|b/ or die;\nif (defined", 1) + "\nsub other { 'b' =~ /(a)|b/ }",
		"maybe one of its own":   strings.Replace(begins("other()", either)+"\nsub other { 'b' =~ /(a)|b/ }", "if (defined", "'a' =~ /(a)|b/ if $ARGV[0];\nif (defined", 1),
	})
}

// TestCommentsInPatterns: perl looks for neither a variable nor code in a comment of a pattern, and takes for one what it can
// tell before it reads the pattern. All else that a pattern is given runs, also beside a block of code.
func TestCommentsInPatterns(t *testing.T) {
	const makes = "@{[ $x = {} ]}"
	tests := map[string]string{
		"a statement in a comment that would die": "my ($x, $s) = (1, 'a'); while ($s =~ / (b) # ${ ... }\n | a /gx) { $x = [] }\n#: $x  Int | ArrayRef",
		"names in a comment that nobody declared": "my $x = 1; \"a\" =~ /a # $nope @nada $h{x}\n/x; \"a\" =~ /a(?# $nope @nada )/; $x = [];\n#: $x  ArrayRef",
	}
	for kind, patterns := range map[string][]string{
		"Int": { // it does not run
			"/a #X\n/x", "/a(?#X )/", "/a #X\n/xx", "qr{a #X\n}x", "m'a #X\n'x", "/a #(?{ $x = {} })\n/x", "/$y#X\n/x", "/(?-x:a #X\n)/x",
			`/a\\#X` + "\n/x", `/\[#X` + "\na?/x", "/[a b]#X\n/x",
			"/[]#X\n]/x", "/[[:alpha:]#X\n]/x", "/[$y#X\n]/x", `/[a\E#X` + "\n]/x", // what ends the class for it
		},
		"HashRef": {
			"/[#X]/x", `/[\]#X]/x`, `/a\#X/x`, "/a #X\n/", "/(?x)a #X\n/", "/(?x:a #X\n)/", "/a # b\nX?/x", "/a(?# ( ) X/", "/[a(?#X)]/", "/aX(?{ 1 })/", "/a(?{ 1 # it's )\n })X/x",
		},
	} {
		for _, p := range patterns {
			tests[p] = "my ($x, $y) = (1, 'a'); my $m = 'a' =~ " + strings.ReplaceAll(p, "X", makes) + ";\n#: $x  " + kind
		}
	}
	tests["the right side of s///x has none"] = "my ($x, $s) = (1, 'a'); $s =~ s{a #" + makes + "\n}{# @{[ $x = [] ]}}x;\n#: $x  Int | ArrayRef"
	tests["split"] = "my $x = 1; my @l = split /, #" + makes + "\n/x, 'a,b';\n#: $x  Int"
	holds(t, tests)
}
