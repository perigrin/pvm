// ABOUTME: The short ways to an answer against the long ones they stand for: bodiesIn and lastItem.
// ABOUTME: Each on texts of the shapes both have to see, and bodiesIn on the files of a corpus where one is set.

package flow

import (
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"tamarou.com/pvm/internal/chart/load"
)

func TestBodiesIn(t *testing.T) {
	all := regexp.MustCompile(`\bsub\s+(?:\w+::)*(\w+)|\*(?:\w+::)*(\w+)\s*=[^=~]`)
	check := func(name string, src []byte) {
		want := map[string]int{}
		for _, m := range all.FindAllSubmatch(src, -1) {
			want[string(m[1])+string(m[2])]++
		}
		if got := bodiesIn(src); !maps.Equal(got, want) {
			t.Errorf("%.60s: %v, want %v", name, got, want)
		}
	}
	for _, src := range []string{"", "s", "su", "sub", "sub ", "sub f", "sub f {} sub  A::B::f {}", "a_sub f; 9sub f; $sub f; ésub f", "sub sub f",
		"*f = sub {}", "*A::f=1; *f == 1; *f =~ 1; *f =", "*f =*g = 1", "*f =sub g", "**f = 1", "sub\n f*g = 1", "*{f} = 1; sub{}"} {
		check(src, []byte(src))
	}
	if dir := os.Getenv("T1_CORPUS"); dir != "" {
		if err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			src, err := os.ReadFile(path)
			check(path, src)
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}
}

func TestLastItem(t *testing.T) {
	for _, src := range []string{"f(1, 2, 3);", "f(1, 2,);", "f(1);", "f();", "f((1, 2), (3, 4));", "f(a => 1, b => 2,);", "f((1, 2),);", "f(,);"} {
		a, err := Analyze("t.pl", []byte(src), nil, load.INC{})
		if err != nil {
			continue
		}
		seen := map[node]bool{}
		var visit func(n node)
		visit = func(n node) {
			if seen[n] {
				return
			}
			seen[n] = true
			if s := n.Symbol(); s == "listexpr" || s == "optlistexpr" || s == "expr" || s == "optexpr" {
				all := items(n)
				if last, ok := lastItem(n); ok != (len(all) > 0) || ok && last != all[len(all)-1] {
					t.Errorf("%s: the last of %q is not the last of its %d items", src, a.names.text(n), len(all))
				}
			}
			for r := range n.Readings() {
				for _, k := range kids(n, r) {
					visit(k)
				}
			}
		}
		visit(a.SPPF.Root())
	}
}
