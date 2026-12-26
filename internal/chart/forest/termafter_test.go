// ABOUTME: Tests the reading of the token after a named operator or a comma, and how x reads: a row of testdata/termafter.txt or wordx.txt each.
// ABOUTME: An external test package, so the loader gives each row's scope; the rows record perl 5.42.0's own reading.

package forest_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/chart/recognize"
)

// TestTermAfterNamedOperator: the token at each row's ~ keeps the terminals the row lists, over every derivation the
// forest holds. Perl reads one of them; a row that lists two is one resolve is not sure of (resolver.override).
func TestTermAfterNamedOperator(t *testing.T) { checkReadings(t, "termafter.txt") }

// TestConstantSubByPackage: what follows a constant is an operator where the word names it, by its package or its block.
func TestConstantSubByPackage(t *testing.T) { checkReadings(t, "constantsub.txt") }

// TestBraceAfterPrototypedSub: the { after a sub the file declares opens a block where the prototype opens with &, and an
// anonymous hash after any other that takes an argument.
func TestBraceAfterPrototypedSub(t *testing.T) { checkReadings(t, "protobrace.txt") }

// TestOperatorAfterOverride: what follows a builtin a sub takes the place of is read by the sub's prototype, as is what
// follows a sub of the file's own that another replaces.
func TestOperatorAfterOverride(t *testing.T) { checkReadings(t, "override.txt") }

// TestTokenInForm: a call through a reference, a chain of comparisons and ++ and -- read as such, and => quotes the word
// before it in the list of a map, a grep or a sort, also where a sub has its name.
func TestTokenInForm(t *testing.T) { checkReadings(t, "forms.txt") }

// TestWordXAsTerm: x is a word wherever perl expects a term and the repetition operator elsewhere (toke.c's KEY_x). A row
// whose terminals are not perl's reading is one the chart gets wrong for any word in x's place.
func TestWordXAsTerm(t *testing.T) { checkReadings(t, "wordx.txt") }

// TestWordXAfterUnreadSub: x after a sub whose prototype no one could read may start its argument or repeat its value.
func TestWordXAfterUnreadSub(t *testing.T) {
	tab, err := recognize.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		src    string
		unread bool
		want   bool
	}{{"foo x;", true, true}, {"foo x 3;", true, true}, {"foo x;", false, false}, {"foo x 3;", false, true}} {
		var scope forest.Scope
		if c.unread {
			scope.Imports = []forest.Import{{Name: "foo", Package: "main"}}
		}
		if f, r := forest.Parse(tab, []byte(c.src), scope); (f != nil) != c.want {
			t.Errorf("%q, foo imported %v: accepted %v, want %v (%v)", c.src, c.unread, f != nil, c.want, r)
		}
	}
}

// checkReadings holds the token at the ~ of each row of testdata/name to the terminals the row lists.
func checkReadings(t *testing.T, name string) {
	t.Helper()
	tab, err := recognize.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	rows := 0
	for line := range strings.Lines(string(b)) {
		if strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Split(line, "\t")
		at := strings.IndexByte(f[0], '~')
		src := strings.Replace(f[0], "~", "", 1)
		if got := terminalsAt(tab, src, at); got != f[1] {
			t.Errorf("%s: %s, want %s; perl reads %s", f[0], got, f[1], strings.TrimSpace(f[2]))
		}
		rows++
	}
	if rows == 0 {
		t.Fatal("no rows: the check checked nothing")
	}
}

// terminalsAt is what the token of src at byte at reads as in the forest under the loader's scope: its terminals, sorted
// and joined by |, REFUSED where the file is, or NOTOK where no token starts there.
func terminalsAt(tab *grammar.Tables, src string, at int) string {
	res := load.Load([]byte(src))
	f, _ := res.Parse(tab, []byte(src))
	if f == nil {
		return "REFUSED"
	}
	s := res.File.Stream
	k := slices.IndexFunc(s.Tokens, func(tk lex.Token) bool { return s.Raw[tk.Index].Start == at })
	if k < 0 {
		return "NOTOK"
	}
	var names []string
	seen := make([]bool, len(f.Nodes))
	var walk func(n int32)
	walk = func(n int32) {
		if n == 0 || seen[n] {
			return
		}
		seen[n] = true
		nd := f.Nodes[n]
		if nd.Alt == 0 && int(nd.From) == k && int(nd.To) == k+1 && nd.Sym >= 0 {
			names = append(names, tab.Symbols[nd.Sym].Name)
		}
		for x := nd.Alt; x != 0; x = f.Alts[x].Next {
			walk(f.Alts[x].Left)
			walk(f.Alts[x].Right)
		}
	}
	walk(f.Root)
	slices.Sort(names)
	return strings.Join(slices.Compact(names), "|")
}
