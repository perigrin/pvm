// ABOUTME: Tests where a token stands in the tree: the rows of testdata/parens.txt, a paren that makes a list, of paren-ops.txt and of places.txt.
// ABOUTME: The rows record perl 5.42.0's own reading of each source.

package cst

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/load"
)

// TestParenThatMakesAList: perl builds other ops for `my ($x) = @_`, `($x) x 3` and `\(@a)` than for the same without the
// paren. The token at each row's ~ stands in the tree where the row says, another place in each of the two forms.
func TestParenThatMakesAList(t *testing.T) { checkPlaces(t, "parens.txt") }

// TestParenIsATermOrSyntax: a paren around a term is a term's, whose op perl marks parenthesized, and one that belongs to a
// call, a slice, a condition or a loop is that form's own, also with a term's paren inside it.
func TestParenIsATermOrSyntax(t *testing.T) { checkPlaces(t, "paren-ops.txt") }

// TestPlaceInForm: the token at each row's ~ stands in the tree where perl's reading of the source puts it.
func TestPlaceInForm(t *testing.T) { checkPlaces(t, "places.txt") }

func checkPlaces(t *testing.T, name string) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	rows := 0
	for line := range strings.Lines(string(b)) {
		if strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Split(strings.TrimSuffix(line, "\n"), "\t")
		at := strings.IndexByte(f[0], '~')
		if got := places(t, strings.Replace(f[0], "~", "", 1), at); got != f[1] {
			t.Errorf("%s:\n %s, want\n %s", f[0], got, strings.Join(f[1:], "; perl reads "))
		}
		rows++
	}
	if rows == 0 {
		t.Fatal("no rows: the check checked nothing")
	}
}

// places is where the token of src at byte at stands in the tree, over each reading: the three innermost rules around it,
// past those of one symbol, the outermost first, each with the place in it, from 1, of what holds the token.
func places(t *testing.T, src string, at int) string {
	t.Helper()
	s, ref, err := Parse([]byte(src), load.Load([]byte(src)).Scope())
	if err != nil {
		t.Fatal(err)
	}
	if s == nil {
		return "REFUSED: " + ref.Reason
	}
	var out []string
	var walk func(n SPPFNode, above []string)
	walk = func(n SPPFNode, above []string) {
		if sp := n.Span(); at < sp.Start || at >= sp.End {
			return
		}
		if n.Readings() == 0 && n.Span().Start == at {
			out = append(out, strings.Join(above[max(0, len(above)-3):], " IN "))
		}
		for r := range n.Readings() {
			for i := range n.Children(r) {
				in := above
				if n.Children(r) > 1 {
					rule, _, _ := strings.Cut(n.Rule(r), " #") // less the line of perly.y it is from
					in = append(slices.Clone(above), fmt.Sprintf("%s [%d]", rule, i+1))
				}
				walk(n.Child(r, i), in)
			}
		}
	}
	walk(s.Root(), nil)
	slices.Sort(out)
	return strings.Join(slices.Compact(out), " | ")
}
