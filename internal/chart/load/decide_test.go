// ABOUTME: Tests the loader's compile order over the census corpora: its decided path is the fix-up's under its scope.
// ABOUTME: Every branched file of T1, perl.git t/ and chalk is loaded, and its path re-decided under the final scope.

package load

import (
	"bufio"
	"cmp"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/chart/recognize"
)

// censusCorpora are the census corpora's roots and the files points/<corpus>.txt lists a branch point in; the test
// skips without T1_CORPUS, or where a corpus is missing.
func censusCorpora(t *testing.T) map[string][]string {
	t.Helper()
	t1 := os.Getenv("T1_CORPUS")
	if t1 == "" {
		t.Skip("T1_CORPUS is not set; the check reads the census's branched files of T1, perl.git t/ and chalk")
	}
	roots := map[string]string{"t1": t1, "perlgit": filepath.Join(cmp.Or(os.Getenv("PERL5_CORPUS"), "/opt/corpora/perl5"), "t"),
		"chalk": cmp.Or(os.Getenv("CHALK_DIR"), "/home/user/perigrin/chalk")}
	out := map[string][]string{}
	censusRoot = roots
	for corpus, root := range roots {
		if _, err := os.Stat(root); err != nil {
			t.Skipf("census corpus %s: %v", corpus, err)
		}
		f, err := os.Open(filepath.Join("..", "testdata", "branching", "points", corpus+".txt"))
		if err != nil {
			t.Fatal(err)
		}
		sc := bufio.NewScanner(f)
		sc.Buffer(nil, 1<<20)
		for sc.Scan() {
			name, _, _ := strings.Cut(sc.Text(), "\t")
			if path := filepath.Join(root, name); !strings.HasPrefix(name, "#") && !slices.Contains(out[corpus], path) {
				out[corpus] = append(out[corpus], path)
			}
		}
		f.Close()
		if err := sc.Err(); err != nil {
			t.Fatal(err)
		}
	}
	return out
}

// censusRoot is each census corpus's root, the working directory its files are loaded from.
var censusRoot map[string]string

// pathTokens are s's significant tokens: each one's bytes and kind.
func pathTokens(s *lex.Stream) [][3]int {
	var out [][3]int
	for _, tk := range s.Tokens {
		x := s.Raw[tk.Index]
		out = append(out, [3]int{x.Start, x.End, int(x.Kind)})
	}
	return out
}

// TestLoaderDecidedPathEqualsParse: on every branched corpus file, the path the loader decided point by point in
// compile order is the fix-up's under the loader's final scope given at every point, as forest.ParseWithOptions with
// Decide on parses it, with the same decisions; and where that parse is accepted, its tokens are the loader's. A file
// the loader stops at a compile error, or a UTF-16 one, is counted apart. No decision the loader takes there is made
// without a forest, the fix-up's known gap (issue 01a2997b-ae4c).
func TestLoaderDecidedPathEqualsParse(t *testing.T) {
	tab, err := recognize.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	r := recognize.New(tab, recognize.Options{})
	files, decided, changed, apart, noForest := 0, 0, 0, 0, 0
	for corpus, paths := range censusCorpora(t) {
		for _, path := range paths {
			src, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			name := corpus + "/" + filepath.Base(path)
			res := Build(src).LoadINC(INC{Include: []string{filepath.Dir(path)}, Cwd: censusRoot[corpus]})
			if res.Error != nil || res.File.Pos != nil || res.File.Stream == nil {
				t.Logf("%s: apart: %+v", name, res.Error)
				apart++
				continue
			}
			files++
			scope := res.Scope()
			want, ds := forest.Decide(tab, src, false, func(int, lex.Path, *forest.Forest) forest.Scope { return scope })
			got := pathTokens(res.File.Stream)
			if !slices.Equal(got, pathTokens(want.Stream)) {
				t.Errorf("%s: the loader's decided path differs from the fix-up's under its scope", name)
			}
			if !slices.Equal(res.decisions, ds) {
				t.Errorf("%s: the loader decided %+v, the fix-up under its scope %+v", name, res.decisions, ds)
			}
			for _, d := range res.decisions {
				decided++
				if !d.Forest {
					noForest++
					t.Errorf("%s: byte %d decided without a forest", name, d.Byte)
				}
			}
			if !slices.Equal(got, pathTokens(Build(src).Stream)) {
				changed++
			}
			if f, _ := forest.ParseWithOptions(tab, r, src, scope, forest.Options{Decide: true}); f != nil {
				var spans, toks [][2]int
				for k, sp := range f.Spans {
					spans, toks = append(spans, [2]int{int(sp.Start), int(sp.End)}), append(toks, [2]int{got[min(k, len(got)-1)][0], got[min(k, len(got)-1)][1]})
				}
				if len(spans) != len(got) || !slices.Equal(spans, toks) {
					t.Errorf("%s: the decided parse's tokens differ from the loader's path", name)
				}
			}
		}
	}
	t.Logf("%d branched files (%d apart): %d decisions, %d without a forest; %d files read off the plain lex", files, apart, decided, noForest, changed)
	if files == 0 || decided == 0 {
		t.Fatalf("compared %d files and %d decisions: the check checked nothing", files, decided)
	}
}
