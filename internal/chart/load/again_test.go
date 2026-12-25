// ABOUTME: Tests ask's rule for the facts of a module read once and loaded again: over random graphs of modules that load
// ABOUTME: each other in circles, evals and autouse, the loader gives what one that keeps nothing between loads gives.

package load

import (
	"fmt"
	"math/rand"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/parse"
)

// graph writes n modules of a random graph in dir and gives a file that loads some of them.
func graph(t *testing.T, r *rand.Rand, dir string) string {
	names := []string{"Ga", "Gb", "Gc", "Gd"}
	pick := func(of ...string) string { return of[r.Intn(len(of))] }
	proto := func() string { return pick("", "($)", "(&)", "()", "($$)") }
	load := func(m string) string {
		return strings.ReplaceAll(pick("use M;", "use M ();", "BEGIN { require M }", "require M;", "BEGIN { require M; M->import }",
			"BEGIN { eval { require M } }", "BEGIN { eval { require M; 1 } }", "eval { require M };", "use autouse M => 'f';",
			"use autouse M => 'f($)', 'g';", "BEGIN { require 'M.pl' }", "use parent 'M';", "use if 1, 'M';"), "M", m)
	}
	redefine := func() string { return "*" + pick(names...) + "::f = sub " + proto() + " {1}" }
	for i, m := range names {
		body := []string{"sub f " + proto() + " {1}", "sub g {1}", load(pick(names...)), load(pick(names[min(i+1, 3):]...))}
		for _, extra := range []string{"die if $ENV{NOPE};", "use Exporter 'import'; our @EXPORT = ('f');", redefine() + ";", "use strict;",
			"use warnings;", "chk();", "require feature; feature->import('say');", "sub main::h" + proto() + " {1}", "if ($x) { " + redefine() + " } else { " + redefine() + " }"} {
			if r.Intn(4) == 0 {
				body = append(body, extra)
			}
		}
		r.Shuffle(len(body), func(i, j int) { body[i], body[j] = body[j], body[i] })
		src := strings.Join(body[r.Intn(2):], "\n") + "\n1;\n"
		for file, src := range map[string]string{m + ".pm": "package " + m + ";\n" + src, m + ".pl": pick(names...) + "::f(1);\n" + load(pick(names...)) + "\n1;\n"} {
			if err := os.WriteFile(dir+"/"+file, []byte(src), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	var file []string
	for range 1 + r.Intn(4) {
		file = append(file, load(pick(names...)))
		if r.Intn(6) == 0 {
			file = append(file, "BEGIN { "+redefine()+" }")
		}
	}
	return strings.Join(file, "\n") + "\n"
}

// TestLoaderReadAgain: the result is the one a loader that reads a module again at every load gives, until it has run.
// LOAD_GRAPHS is how many graphs to try, 300 where it is not set.
func TestLoaderReadAgain(t *testing.T) {
	n, err := strconv.Atoi(os.Getenv("LOAD_GRAPHS"))
	if err != nil {
		n = 300
	}
	failed := 0
	seeds := []int{809, 1611, 2230} // each tells a rule with one of its asks left out, as no graph of the first 300 does
	for seed := range n {
		seeds = append(seeds, seed)
	}
	for _, seed := range seeds {
		dir := t.TempDir()
		src := graph(t, rand.New(rand.NewSource(int64(seed))), dir)
		load := func(afresh bool) *Result {
			s := newSession(INC{Include: []string{dir}, Cwd: dir}, parse.DeclarationFile)
			s.afresh = afresh
			return s.load([]byte(src))
		}
		kept, afresh := load(false), load(true)
		for i, part := range [][2]any{{kept.Decls, afresh.Decls}, {kept.Defined, afresh.Defined}, {kept.Hints, afresh.Hints},
			{kept.Unread, afresh.Unread}, {kept.Error, afresh.Error}} {
			if !reflect.DeepEqual(part[0], part[1]) {
				t.Errorf("graph %d, %s:\n%s\nkept    %s\nafresh  %s", seed, []string{"declarations", "definitions", "hints", "unread", "error"}[i], src,
					fmt.Sprintf("%+v", part[0]), fmt.Sprintf("%+v", part[1]))
				failed++
				break
			}
		}
		if failed == 5 {
			t.FailNow()
		}
	}
}
