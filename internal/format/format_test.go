// ABOUTME: Tests of Source: the style by its pairs in testdata/style.md, the corpora, and the check of each result.
// ABOUTME: PVM_FORMAT_ALL=1 runs TestCorpus over every file, where it otherwise takes a sample.

package format

import (
	"errors"
	"hash/fnv"
	"io/fs"
	"math/rand"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/infer"
)

// perlLib is perl 5.42.0's library, where it is installed.
const perlLib = "/opt/perl-5.42.0/lib/5.42.0"

var cache = load.NewModuleCache()

func format(src string) (string, error) {
	out, err := Source("test.pl", []byte(src), load.INC{Default: []string{perlLib}}, cache)
	return string(out), err
}

// must is format where src has to have a result, and one that formats to itself.
func must(t *testing.T, src string) string {
	t.Helper()
	out, err := format(src)
	if err != nil {
		t.Errorf("%v\nof\n%s", err, src)
		return ""
	}
	if again, err := format(out); err != nil || again != out {
		t.Errorf("formatted again it is another (%v)\nwas\n%s\nis\n%s", err, out, again)
	}
	return out
}

func TestStyle(t *testing.T) {
	doc, err := os.ReadFile("testdata/style.md")
	if err != nil {
		t.Fatal(err)
	}
	pair := regexp.MustCompile("(?s)^(.*?)\n.*?```perl before\n(.*?)```\n\n```perl after\n(.*?)```\n")
	seen := strings.NewReplacer("→", "\t", "·", " ")
	sections := strings.Split(string(doc), "\n## ")[1:]
	for _, s := range sections {
		m := pair.FindStringSubmatch(s)
		if m == nil {
			t.Errorf("no pair in %q", s)
			continue
		}
		t.Run(m[1], func(t *testing.T) {
			if got, want := must(t, seen.Replace(m[2])), seen.Replace(m[3]); got != want {
				t.Errorf("got\n%s\nwant\n%s", got, want)
			}
		})
	}
	if len(sections) < 30 {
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
	if _, err := format("\xff\xfeg\x00o\x00;\x00"); err == nil || !strings.Contains(err.Error(), "UTF-16") {
		t.Errorf("UTF-16 gave %v", err)
	}
}

// TestCheckRefuses tampers with a result in each way that is not one of blanks.
func TestCheckRefuses(t *testing.T) {
	const src = "sub f { 1 }\n# why\nmy $x = f(1, 'a b');  # end\nprint <<A;\nbody\nA\n\n=pod\n\ntext\n\n=cut\n\nprint $x -1;\n"
	of := func(src string) *program {
		p, err := read("test.pl", []byte(src), load.INC{}, cache)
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
		{"$x -1", "$x - 1", false}, // a filehandle no more
	} {
		out := strings.Replace(src, c.was, c.is, 1)
		if out == src {
			t.Fatalf("%q is not in the source", c.was)
		}
		after, err := read("test.pl", []byte(out), load.INC{}, cache)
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
			sum := fnv.New32()
			sum.Write([]byte(filepath.ToSlash(path)))
			if ext := filepath.Ext(path); d.IsDir() || ext != ".pl" && ext != ".pm" && ext != ".t" || !all && sum.Sum32()%c.share != 0 {
				return nil
			}
			src, err := load.ReadSource(path)
			if err != nil {
				return err
			}
			if corpusFile(t, path, string(src), rand.New(rand.NewSource(int64(sum.Sum32()))), &shook) {
				formatted++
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

// corpusFile formats src, the file at path, and src with other blanks, which it counts in shook, and is whether psc can
// read it.
func corpusFile(t *testing.T, path, src string, r *rand.Rand, shook *int) bool {
	out, err := format(src)
	if err != nil {
		if strings.Contains(err.Error(), "fault") || strings.Contains(err.Error(), "two ways") {
			t.Errorf("%s: %v", path, err)
		}
		return false
	}
	if again, err := format(out); err != nil || again != out {
		t.Errorf("%s: formatted again it is another (%v)", path, err)
	}
	inc := load.INC{Default: []string{perlLib}}
	p, err := read(path, []byte(src), inc, cache)
	if err != nil {
		t.Errorf("%s: %v", path, err)
		return true
	}
	other := shaken(p, r)
	if q, err := read(path, []byte(other), inc, cache); err != nil || same(p, q) != nil {
		return true // the blanks meant something
	}
	*shook++
	out, err = format(other)
	if err != nil {
		t.Errorf("%s: with other blanks: %v", path, err)
		return true
	}
	if again, err := format(out); err != nil || again != out {
		t.Errorf("%s: with other blanks, formatted again it is another (%v)", path, err)
	}
	return true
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
