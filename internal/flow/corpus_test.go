// ABOUTME: Lowers and runs every Perl file of the repository, and of an installed perl's library where there is one:
// ABOUTME: none may panic or run without end. The times are logged, to be held beside internal/infer's.

package flow

import (
	"fmt"
	"io/fs"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/source"
)

// perlLib is the library that the times of internal/infer were taken over.
const perlLib = "/opt/perl-5.42.0/lib/5.42.0"

func TestCorpus(t *testing.T) {
	for _, c := range []struct {
		name  string
		roots []string
		inc   load.INC
		least int // files that parse; fewer, and the test looks in the wrong place
	}{
		{"repository", []string{"../../testdata", "../infer/testdata", "../chart/testdata", "../lexer/testdata", "../psc/testdata", "testdata"}, load.INC{}, 1500},
		{"library", []string{perlLib}, load.INC{Default: []string{perlLib}}, 1000},
	} {
		t.Run(c.name, func(t *testing.T) {
			if _, err := os.Stat(c.roots[0]); err != nil && c.name == "library" {
				t.Skipf("no %s", c.roots[0])
			}
			var took []time.Duration
			var slowest string
			var total time.Duration
			cut, cutIn := 0, 0
			for _, root := range c.roots {
				err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
					if err != nil || d.IsDir() || !slices.Contains([]string{".pl", ".pm", ".t"}, filepath.Ext(path)) {
						return err
					}
					one, many, ok, err := runFile(path, c.inc)
					if err != nil {
						t.Errorf("%s: %v", path, err)
					}
					if !ok {
						return nil
					}
					if len(took) == 0 || one > slices.Max(took) {
						slowest = path
					}
					took = append(took, one)
					if cut += many; many > 0 {
						cutIn++
						t.Logf("%s: %d values reach maxPlaces", path, many)
					}
					total += one
					return nil
				})
				if err != nil {
					t.Fatal(err)
				}
			}
			if len(took) < c.least {
				t.Fatalf("only %d files parsed, want at least %d", len(took), c.least)
			}
			slices.Sort(took)
			t.Logf("%d values in %d files reach maxPlaces", cut, cutIn)
			t.Logf("%d files in %v, median %v, slowest %v (%s)", len(took), total, took[len(took)/2], took[len(took)-1], slowest)
		})
	}
}

// runFile lowers and solves the file at path, twice in different orders where it is short, and says how long the first
// took, and how many operations give a value that reached maxPlaces. ok is false where it does not parse.
func runFile(path string, inc load.INC) (took time.Duration, cut int, ok bool, err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("panic: %v", p)
		}
	}()
	src, err := os.ReadFile(path)
	if err != nil {
		return 0, 0, false, err
	}
	loaded := cache.LoadINC(src, inc)
	s, perr := source.Parse(path, src, loaded, nil)
	if perr != nil {
		return 0, 0, false, nil
	}
	root := s.Root()
	start := time.Now()
	p, _ := lower(path, root, src, nil, loaded, func(string) *load.Facts { return &load.Facts{} }, nil, &compiler{brought: broughtBy(cache, inc, nil), isModule: isModule(cache, inc)}, nil)
	a := solve(p, nil)
	took = time.Since(start)
	for _, f := range a.facts[:len(p.ops)] {
		if to := f.typ.values().all().to; to.len() > 1 && to.at(1) == manyPlaces {
			cut++
		}
	}
	if a.gaveUp() {
		return took, cut, true, fmt.Errorf("gave up after %d steps", a.steps)
	}
	if len(p.ops) > 2000 {
		return took, cut, true, nil
	}
	err = sameInAnyOrder(p, a)
	if err != nil { // which may be where maxPlaces cuts
		p.most = math.MaxInt
		err = sameInAnyOrder(p, solve(p, nil))
	}
	return took, cut, true, err
}

// sameInAnyOrder is an error where another order of the work than that of a gives p other types.
func sameInAnyOrder(p *Program, a *run) error {
	b := solve(p, rand.New(rand.NewSource(1)))
	for op := range p.ops {
		if x, y := a.facts[op].typ, b.facts[op].typ; !same(a.said(x), b.said(y)) {
			return fmt.Errorf("operation %d at byte %d is %s of %x, and in another order %s of %x", op, p.ops[op].Start, x, string(x.values().all().to), y, string(y.values().all().to))
		}
	}
	return nil
}
