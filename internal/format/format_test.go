// ABOUTME: Tests of Source: the style by its pairs in testdata/style.md, the corpora, and the check of each result.
// ABOUTME: PVM_FORMAT_ALL=1 runs TestCorpus over every file, where it otherwise takes a sample.

package format

import (
	"errors"
	"fmt"
	"hash/fnv"
	"io/fs"
	"math/rand"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/cst"
	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/infer"
)

// perlLib is perl 5.42.0's library, where it is installed.
const perlLib = "/opt/perl-5.42.0/lib/5.42.0"

var cache = load.NewModuleCache()

// lengths are the line lengths the corpora are formatted with; 0 breaks no line, and 10 whatever can be broken.
var lengths = []int{0, 78, 40, 10}

func format(src string) (string, error) { return formatAt(src, 0) }

func formatAt(src string, long int) (string, error) {
	out, err := Source("test.pl", []byte(src), long, load.INC{Default: []string{perlLib}}, cache, nil)
	return string(out), err
}

// must is format where src has to have a result, and one that formats to itself.
func must(t *testing.T, src string) string {
	t.Helper()
	return mustAt(t, src, 0)
}

func mustAt(t *testing.T, src string, long int) string {
	t.Helper()
	out, err := formatAt(src, long)
	if err != nil {
		t.Errorf("%v\nof\n%s", err, src)
		return ""
	}
	if again, err := formatAt(out, long); err != nil || again != out {
		t.Errorf("formatted again it is another (%v)\nwas\n%s\nis\n%s", err, out, again)
	}
	return out
}

// TestStyle and TestLongLines hold psc to the pairs of testdata/style.md.
func TestStyle(t *testing.T) { pairs(t, 0, 30, 0) }

func TestLongLines(t *testing.T) {
	pairs(t, 1, 10, 78)
	// Each was once another program, or another text on a second run, at 40 characters or 10.
	for _, src := range []string{
		"use Object::Pad 0.66;\nclass ObjectPadNativeBase { }\nclass ObjectPadNativeChild :isa(ObjectPadNativeBase) { }\n",
		"ok(scalar(grep({ $_ eq \"out-msg\" } @lines, @others)), 'the message');\n",
		"print defined $n ? $n  : \"none\",\n    \"\\n\";\nmy $x = $y  ? $step . $clean . $more :\n 1;\n",
		"if ($x) { go($first, $second); stop(); } else { do { go($first) } while $x && $second; }\n",
		"do { go($first, $second, $third); stop($first) }",
		"my %h = (one => [1, 2, 3], two => { three => 4, four => sub { return $_[0] || 5 } });\n",
	} {
		steady(t, src)
	}
}

// steady formats src at each length, where mustAt has it stay the same on a second run.
func steady(t *testing.T, src string) {
	t.Helper()
	for _, long := range lengths {
		mustAt(t, src, long)
	}
}

// pairs formats the pairs of a half of testdata/style.md, at least so many, with lines of long characters.
func pairs(t *testing.T, half, least, long int) {
	doc, err := os.ReadFile("testdata/style.md")
	if err != nil {
		t.Fatal(err)
	}
	pair := regexp.MustCompile("(?s)^(.*?)\n.*?```perl before\n(.*?)```\n\n```perl after\n(.*?)```\n")
	seen := strings.NewReplacer("→", "\t", "·", " ")
	sections := strings.Split(strings.Split(string(doc), "\n# Long lines")[half], "\n## ")[1:]
	for _, s := range sections {
		m := pair.FindStringSubmatch(s)
		if m == nil {
			t.Errorf("no pair in %q", s)
			continue
		}
		t.Run(m[1], func(t *testing.T) {
			if got, want := mustAt(t, seen.Replace(m[2]), long), seen.Replace(m[3]); got != want {
				t.Errorf("got\n%s\nwant\n%s", got, want)
			}
			steady(t, seen.Replace(m[2]))
		})
	}
	if len(sections) < least {
		t.Errorf("%d sections, so some were not read", len(sections))
	}
}

// TestLineEnds has what the pairs cannot show: line ends, a byte order mark, and the end of the file.
func TestLineEnds(t *testing.T) {
	for _, c := range [][2]string{
		{"", ""},
		{"\n\n", ""},
		{"go( );", "go();\n"},
		{"go( );\n\n\n", "go();\n"},
		{"if ($x) { go( )\r\n} else { }\r\n", "if ($x) {\r\n    go()\r\n}\r\nelse {}\r\n"},
		{"\xef\xbb\xbf\ngo( );\n", "\xef\xbb\xbfgo();\n"},
		{"go( );\n\n=pod\n\ntext", "go();\n\n=pod\n\ntext"},
		{"$x->& *;\n", "$x->& *;\n"}, // together psc reads them as something else
		{"print( <<A );\nx\nA", "print(<<A);\nx\nA"},
		{"format =\nx\n.", "format =\nx\n."},
		{"\n \n#!perl -T\ngo( );\n", "\n \n#!perl -T\ngo();\n"},
		{"\n\n# no first line\n", "# no first line\n"},
		{"if ($x) {\r\n#<<<\r\n go( );\r\n#>>>\r\n}\r\n", "if ($x) {\r\n    #<<<\r\n go( );\r\n#>>>\r\n}\r\n"},
		{"s/a/<<A/e; { go( );\nbody\nA\n}\n", "s/a/<<A/e; { go();\nbody\nA\n}\n"},
		// What has several readings moves, but not a comment that sets the line number.
		{"sub go {\n  return quote( $x,\n# line 7\n    1 );\n}\n", "sub go {\n    return quote( $x,\n# line 7\n      1 );\n}\n"},
	} {
		if got := must(t, c[0]); got != c[1] {
			t.Errorf("%q gave %q, want %q", c[0], got, c[1])
		}
	}
}

func TestLeftAlone(t *testing.T) {
	var refused *infer.NodeRefusal
	if _, err := format("if ($x {\n"); !errors.As(err, &refused) {
		t.Errorf("a syntax error gave %v", err)
	}
	if _, err := format("use Filter::Simple sub { s/a/b/ };\ngo( );\n"); err == nil || !strings.Contains(err.Error(), "Filter::Simple") {
		t.Errorf("a source filter gave %v", err)
	}
	for src, want := range map[string]string{
		"use Unk;\nunk <<A;\nhello\nA\n":             "line 2: psc cannot tell whether a here-document starts after `unk`, which may come from Unk, which is not found; pass its directory with -I, or write unk(<<A)",
		"use Unk; unk <<\"A\";\nhello\nA\n":          "a here-document",
		"use Unk;\nour $x = 2;\nunk / $x+1 /x, 3;\n": "line 3: psc cannot tell whether a pattern starts after `unk`",
		"use Unk; my $y = (unk < $x > +1);\n":        "a glob",
		"use Unk;\nunk <<~A;\n  hello\n  A\n":        "a here-document",
		// Any part of a program may bring a sub of any package, and it is not looked for in those psc has read.
		"use Unk;\nOther::f <<A;\nx\nA\n":              "a here-document starts after `Other::f`",
		"BEGIN { require Unk }\nOther::f <<A;\nx\nA\n": "write Other::f(<<A)",
		"use strict; Other::f << 'A b';\nx\nA b\n":     "write Other::f(<< 'A b')",
		"Other'f <<A;\nx\nA\n":                         "after `Other'f`",
		// A name with the package of main left out, or with an old separator, or one at its end.
		"::f1 /- $x  // 1;\n":         "a pattern starts after `::f1`",
		"::f1 <$x+1>2;\n":             "a glob starts after `::f1`",
		"Foo:: <$x+1>2;\n":            "a glob starts after `Foo::`",
		"Foo'bar /- $x  // 1;\n":      "a pattern starts after `Foo'bar`",
		"main::f1 <=\\ $x >> 1;\n":    "a glob starts after `main::f1`",
		"print $x <=\\ $y >> 1;\n":    "a glob starts after `$x`",
		"Unk::f / 2 / 3;\nuse Unk;\n": "a pattern starts after `Unk::f`, which psc does not find",
		"use Unk; Unk::f / 2 / 3;\n":  "which may come from Unk, which is not found; pass its directory with -I, or write Unk::f() or Unk::f(…)",
		"BEGIN { *{\"Other::$_\"} = sub { 1 } for 'f' } Other::f <<A;\nx\nA\n": "after `Other::f`",
		// A sub counts where it is one of the package, and not before it or in it.
		"use Unk; { package A; sub k() { 1 } } k / 2 / 3;\n":          "after `k`",
		"use Unk; package A { sub k() { 1 } } A->x; k / 2 / 3;\n":     "after `k`",
		"use Unk; sub k() { k / 2 / 3 }\n":                            "after `k`",
		"package A; use POSIX; package B; use Unk; BUFSIZ / 2 / 3;\n": "after `BUFSIZ`",
		"use Unk; { my sub k() { 1 } } k / 2 / 3;\n":                  "after `k`",
		"use Unk; { use builtin 'true'; } true / 2 / 3;\n":            "after `true`",
		"use Unk; BUFSIZ / 2 / 3; use POSIX;\n":                       "after `BUFSIZ`",
		"BEGIN { require './t.pl' } unk <<A;\nx\nA\n":                 "not found; write unk(<<A)",
		"other $x #c\n<STDIN>>= $y;\n":                                "line 2: psc cannot tell whether a glob starts after `$x`; write brackets or a comma after it",
		"BEGIN { *f = $g } f <<A;\nx\nA\n":                            "after `f`",
		"BEGIN { filter_add(sub { 1 }) }\ngo( );\n":                   "line 1: filter_add may rewrite",
		"package F;\nuse Filter::Util::Call;\nsub go { 1 }\n":         "line 2: Filter::Util::Call may rewrite",
		"require Filter::Simple;\n":                                   "Filter::Simple may rewrite",
	} {
		if out, err := format(src); err == nil || out != "" || !strings.Contains(err.Error(), want) {
			t.Errorf("%q gave %q and %v, not %q", src, out, err, want)
		}
	}
	// No here-document or pattern can start in these.
	for src, want := range map[string]string{
		"use Unk; $x=unk<<3;\n": "use Unk; $x = unk<<3;\n",
		"use Unk; $x=unk /3;\n": "use Unk; $x = unk /3;\n",
		// Nor a ?pattern?, which perl has not read without an m since 5.22.
		"use Unk; $x=unk ? 1:2; $y=unk ? 3:4;\n": "use Unk; $x = unk ? 1 : 2; $y = unk ? 3 : 4;\n",
		"use Unk; $x=unk ?1:2;\n":                "use Unk; $x = unk ?1 : 2;\n",
		"use Unk; $x=unk <3;\n":                  "use Unk; $x = unk <3;\n",
		"use Unk; print STDERR <<A;\nA\n":        "use Unk; print STDERR <<A;\nA\n",
		"use Unk; unk %x; unk &x; unk * x; unk{a=>1}; unk [1]; unk (1); unk(1);\n": "use Unk; unk %x; unk &x; unk * x; unk{ a => 1 }; unk [1]; unk (1); unk(1);\n",
		"use Unk; $x=unk <<3 / 2;\n": "use Unk; $x = unk <<3 / 2;\n",
		// What is known: a sub of the file, a module's, and a word that stands before the import.
		"sub compare { 1 }\nuse Unk;\ncompare( compare <<A );\nx\nA\n":   "sub compare { 1 }\nuse Unk;\ncompare(compare <<A);\nx\nA\n",
		"sub k1();\nuse Unk;\n$x=k1 / 2/3;\n":                            "sub k1 ();\nuse Unk;\n$x = k1 / 2 / 3;\n",
		"package A { sub k() { 1 } } use Unk; $x=A::k / 2/3;\n":          "package A { sub k () { 1 } } use Unk; $x = A::k / 2 / 3;\n",
		"use Unk; package A; sub k() { 1 } $x=k / 2/3;\n":                "use Unk; package A; sub k () { 1 } $x = k / 2 / 3;\n",
		"use POSIX; use Unk; $x=BUFSIZ / 2/3; $x=POSIX::BUFSIZ / 2/3;\n": "use POSIX; use Unk; $x = BUFSIZ / 2 / 3; $x = POSIX::BUFSIZ / 2 / 3;\n",
		"BEGIN { *f = $g } $x=h / 2/3;\n":                                "BEGIN { *f = $g } $x = h / 2 / 3;\n",
		"$x=unk / 2/3; use Unk;\n":                                       "$x = unk / 2 / 3; use Unk;\n",
		"use Unk; $x=-s _ / 2/3;\n":                                      "use Unk; $x = -s _ / 2 / 3;\n",
		// In these brackets a lone word is a variable's name or a call, and the blanks around it may say which.
		"@{foo };\n@{ foo};\n@{ foo#c\n };\n@{ $x };\n": "@{foo };\n@{ foo};\n@{ foo#c\n };\n@{$x};\n",
		"@{#c\nshift(1) };\n":                           "@{#c\nshift(1) };\n",
		// After a scalar that may be print's filehandle, the blanks say what & is.
		"print $x #c\n&join( 1 );\n":                         "print $x    #c\n    &join(1);\n",
		"print $n# count\n    %h;\n":                         "print $n# count\n    %h;\n",
		"print $n# count\n    &f;\n":                         "print $n# count\n    &f;\n",
		"print( $n# count\n    .1);\n":                       "print($n# count\n    .1);\n",
		"print $n# count\n  /(1);\n":                         "print $n# count\n    /(1);\n",
		"print $x -#c\n1;\n":                                 "print $x -#c\n    1;\n",
		"system $x -#c\n1;\n":                                "system $x -#c\n    1;\n",
		"print( $x %2 );\n":                                  "print($x %2);\n",
		"go( 1 );# why\n":                                    "go(1);    # why\n",
		"print ${x} %2; print ${x} % 2;\n":                   "print ${x} %2; print ${x} % 2;\n",
		"print ${x}# count\n    %h;\n":                       "print ${x}# count\n    %h;\n",
		"sub foo { 1 } --Other::foo $x  *lc = lc;\n":         "sub foo { 1 } --Other::foo $x *lc = lc;\n",
		"use Unk; CORE::warn <<A; $x=time / 2/3;\nx\nA\n":    "use Unk; CORE::warn <<A; $x = time / 2 / 3;\nx\nA\n",
		"print $x {a=>1};\n":                                 "print $x{ a => 1 };\n",
		"print $x [1,2]; print $x [1];\n":                    "print $x[ 1, 2 ]; print $x[1];\n",
		"sort { $a } go (1); print {$x} (1); sort go (1);\n": "sort { $a } go(1); print {$x} (1); sort go (1);\n",
		"print $x &go( 1 );\n":                               "print $x &go(1);\n",
		"print $x & go( 1 );\n":                              "print $x & go(1);\n",
		"sub f1() { 1 } $x=::f1 / 2/3;\n":                    "sub f1 () { 1 } $x = ::f1 / 2 / 3;\n",
		// Perl may read these otherwise than psc: the glob ** and =~, and ~. and 0x1f where the bitwise operators are on.
		"print x eqv1.2; print x eqv1 .2;\n":   "print x eqv1.2; print x eqv1 .2;\n", // .2 is what x is called with
		"sub f { 1 } f **=~'a';\n":             "sub f { 1 } f **=~'a';\n",
		"use v5.36; $x=~ $y; $x= ~$y;\n":       "use v5.36; $x =~ $y; $x = ~$y;\n",
		"use v5.36; ~.0x1for 1.5; $x= ~ .5;\n": "use v5.36; ~.0x1for 1.5; $x = ~ .5;\n",
		"sub go(); $x=go / 2; / /;\n":          "sub go (); $x = go / 2; / /;\n",
	} {
		if got := must(t, src); got != want {
			t.Errorf("%q gave %q, want %q", src, got, want)
		} else if again := must(t, got); again != got {
			t.Errorf("%q gave %q the second time", got, again)
		}
	}
	// Here psc reads the variable $$ or @$, and a word after it, where perl reads the element of what $x points to.
	for _, sigil := range []string{"@", "%", "$", "\\@"} {
		for _, subscript := range []string{"{qw(ab c)}", "{a}", "[1, 2]"} {
			src := "f1(" + sigil + "\n$x" + subscript + ");\n"
			if out, err := format(src); err == nil {
				t.Errorf("%q gave %q", src, out)
			}
		}
	}
	if _, err := format("\xff\xfeg\x00o\x00;\x00"); err == nil || !strings.Contains(err.Error(), "UTF-16") {
		t.Errorf("UTF-16 gave %v", err)
	}
}

// TestCheckRefuses tampers with a result in each way that is not one of blanks.
func TestCheckRefuses(t *testing.T) {
	const src = "sub f { 1 }\n# why\nmy $x = f(1, 'a b');  # end\nprint <<A;\nbody\nA\n\n=pod\n\ntext\n\n=cut\n\nprint $x -1;\n$$ x 2;\n$y **= ~2;\n$x = ~.0x1;\n"
	of := func(src string) *program {
		p, err := read("test.pl", []byte(src), load.INC{}, cache, nil)
		if err != nil {
			t.Fatalf("%v of\n%s", err, src)
		}
		return p
	}
	for _, c := range []struct {
		was, is string
		blanks  bool // whether only blanks change
	}{
		{"f(1, 'a b')", "f( 1,\n  'a b' )", true},
		{"# why\n", "  # why  \n", true},
		{"1, 'a b'", "1 'a b'", false}, // refused by the parser
		{"$x = f", "$y = f", false},
		{"'a b'", "'a  b'", false},
		{"# why\n", "", false},
		{"# why", "# line 5", false},
		{"# why\nmy $x", "my # why\n$x", false},
		{"body", " body", false},
		{"body\nA\n", "body\nA\n# more\n", false},
		{"text", "texts", false},
		{"$x -1", "$x - 1", false},              // a filehandle no more
		{"$x -1;\n", "$x -1;\n# more\n", false}, // the rest is the same
		{"$$ x 2", "$$x 2", false},
		{"$$ x 2", "$$  x 2", true},
		{"$y **= ~2", "$y **=~2", false},
		{"~.0x1", "~ .0x1", false},
		{"~.0x1", "~.0 x1", false},
	} {
		out := strings.Replace(src, c.was, c.is, 1)
		if out == src {
			t.Fatalf("%q is not in the source", c.was)
		}
		after, err := read("test.pl", []byte(out), load.INC{}, cache, nil)
		if err == nil {
			err = same(of(src), after)
		}
		if (err == nil) != c.blanks {
			t.Errorf("%q for %q gave %v", c.is, c.was, err)
		}
	}
	// A comment that takes effect only in the first column.
	if same(of("go();\n  # line 5\n"), of("go();\n# line 5\n")) == nil {
		t.Error("a comment that has become a directive passes")
	}
}

// TestSourceChecks has Source given a wrong layout, which it must not give out.
func TestSourceChecks(t *testing.T) {
	defer func(was func(*program) []byte) { layout = was }(layout)
	for _, wrong := range []string{"go(2);\n", "go(1", "go(1); # more\n"} {
		layout = func(*program) []byte { return []byte(wrong) }
		if out, err := format("go( 1 );\n"); err == nil || out != "" {
			t.Errorf("%q was given out as %q, with %v", wrong, out, err)
		}
	}
	layout = func(*program) []byte { return []byte("go(1);\n") }
	if out, err := format("go( 1 );\n"); err != nil || out != "go(1);\n" {
		t.Errorf("a right one gave %q and %v", out, err)
	}
}

// TestSameTree has each thing that may differ between two trees by itself.
func TestSameTree(t *testing.T) {
	listop := func(src string) (found cst.SPPFNode) {
		p, err := read("test.pl", []byte(src), load.INC{}, cache, nil)
		if err != nil {
			t.Fatal(err)
		}
		var walk func(n cst.SPPFNode)
		walk = func(n cst.SPPFNode) {
			if n.Symbol() == "listop" {
				found = n
			}
			for r := range n.Readings() {
				for i := range n.Children(r) {
					walk(n.Child(r, i))
				}
			}
		}
		walk(p.tree.Root())
		return found
	}
	two := listop("return quote(1, 2);")
	for _, c := range []struct {
		other, want string
	}{
		{"return quote (1, 2);", ""},
		{"return length(1);", "had 2 readings and has 1"},
		{"return quote(1, 2, 3);", "was read by the rule"},
	} {
		if err := sameTree(two, listop(c.other), map[cst.ID]bool{}); (err == nil) != (c.want == "") || err != nil && !strings.Contains(err.Error(), c.want) {
			t.Errorf("%q gave %v, want %q", c.other, err, c.want)
		}
	}
}

// corpora are the directories TestCorpus reads, and the share of their files it reads without PVM_FORMAT_ALL: one in so
// many.
var corpora = []struct {
	dir   string
	share uint32
}{{"../..", 40}, {perlLib, 60}, {os.Getenv("T1_CORPUS"), 40}}

func TestCorpus(t *testing.T) {
	all := os.Getenv("PVM_FORMAT_ALL") != ""
	formatted, shook := 0, 0
	for _, c := range corpora {
		if _, err := os.Stat(c.dir); err != nil {
			t.Logf("no corpus at %q", c.dir)
			continue
		}
		err := filepath.WalkDir(c.dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() && strings.HasPrefix(d.Name(), ".") && d.Name() != ".." && d.Name() != "." && path != c.dir {
				return filepath.SkipDir
			}
			if d.IsDir() || !perlFile(path) || !all && sumOf(path)%c.share != 0 {
				return nil
			}
			src, err := load.ReadSource(path)
			if err != nil {
				return err
			}
			sum := sumOf(path)
			for k, long := range lengths {
				if (all || int(sum/c.share)%len(lengths) == k) &&
					corpusFile(t, path, string(src), long, rand.New(rand.NewSource(int64(sum))), &shook) {
					formatted++
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if formatted < 40 {
		t.Errorf("only %d files were formatted", formatted)
	}
	if shook < formatted*3/4 {
		t.Errorf("only %d of %d files could have other blanks", shook, formatted)
	}
	t.Logf("%d files formatted, %d of them with other blanks too", formatted, shook)
}

func perlFile(path string) bool {
	ext := filepath.Ext(path)
	return ext == ".pl" || ext == ".pm" || ext == ".t"
}

func sumOf(path string) uint32 {
	sum := fnv.New32()
	sum.Write([]byte(filepath.ToSlash(path)))
	return sum.Sum32()
}

// corpusFile formats src, the file at path, and src with other blanks, which it counts in shook, with lines of long
// characters, and is whether psc can read it.
func corpusFile(t *testing.T, path, src string, long int, r *rand.Rand, shook *int) bool {
	format := func(src string) (string, error) { return formatAt(src, long) }
	path = fmt.Sprintf("%s at %d", path, long)
	out, err := format(src)
	if err != nil {
		if strings.Contains(err.Error(), "fault") || strings.Contains(err.Error(), "two ways") {
			t.Errorf("%s: %v", path, err)
		}
		return false
	}
	if again, err := format(out); err != nil || again != out {
		t.Errorf("%s: formatted again it is another (%v)\n%s", path, err, firstDiff(out, again))
	}
	inc := load.INC{Default: []string{perlLib}}
	p, err := read(path, []byte(src), inc, cache, nil)
	if err != nil {
		t.Errorf("%s: %v", path, err)
		return true
	}
	other := shaken(p, r)
	if q, err := read(path, []byte(other), inc, cache, nil); err != nil || same(p, q) != nil {
		return true // the blanks meant something
	}
	*shook++
	out, err = format(other)
	if err != nil {
		t.Errorf("%s: with other blanks: %v", path, err)
		return true
	}
	if again, err := format(out); err != nil || again != out {
		t.Errorf("%s: with other blanks, formatted again it is another (%v)\n%s", path, err, firstDiff(out, again))
	}
	return true
}

// firstDiff is the first lines a and b differ in, with the one above.
func firstDiff(a, b string) string {
	x, y := strings.Split(a, "\n"), strings.Split(b, "\n")
	for i := range min(len(x), len(y)) {
		if x[i] != y[i] {
			return strings.Join(x[max(0, i-1):min(i+3, len(x))], "\n") + "\nis now\n" + strings.Join(y[max(0, i-1):min(i+3, len(y))], "\n")
		}
	}
	return ""
}

// shaken is p's source with other blanks between the tokens of a line, or a line end, at random. A here-document's
// opener, and what stays as it is, keep theirs.
func shaken(p *program, r *rand.Rand) string {
	if len(p.toks) == 0 {
		return string(p.src)
	}
	l := p.plan()
	var b strings.Builder
	b.Write(p.src[:p.raw[0].Start])
	for i, t := range p.toks {
		from := p.raw[0].Start
		if i > 0 {
			from = p.raw[p.toks[i-1].raw].End
		}
		gap := string(p.src[from:p.raw[t.raw].Start])
		glued := gap == "" && i > 0 && !t.closes && t.text != "," && t.text != ";" && p.toks[i-1].kind == noBracket && p.toks[i-1].text != ","
		if i > 0 && !l.fixed[i] && !glued && strings.Trim(gap, " \t") == "" {
			gap = []string{" ", "  ", "\t", " \t ", "\n"}[r.Intn(5)]
			if gap == "\n" && (l.body[i] || t.text[0] == '=') { // a here-document's body, or POD
				gap = " "
			}
		}
		b.WriteString(gap + t.text)
	}
	b.Write(p.src[p.raw[p.toks[len(p.toks)-1].raw].End:])
	return b.String()
}
