// ABOUTME: The loader's differential: internal/chart/load's facts against RD's moduleFacts over every module RD loads.
// ABOUTME: The modules are those RD reads for the three oracle corpora; differences are listed, with a cause, in the loader's testdata.

package parse_test

import (
	"bufio"
	"cmp"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"

	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/parse"
)

// rdDifferencesFile lists each difference between the loader's facts and RD's, one per line: the module, the fact,
// `rd: ` and RD's value, `chart: ` and the loader's, and `cause: ` with why, tab-separated.
const rdDifferencesFile = "../chart/load/testdata/rd-differences.txt"

// loadedModule is a module RD loads for a corpus file, with the directories that file's parse searched.
type loadedModule struct {
	name string
	dirs []string
}

// loaderRun is one run of the differential: the modules compared, each side's facts by module, and the differences.
type loaderRun struct {
	modules     []loadedModule
	rd, chart   map[string]facts
	read        map[string][2]bool // whether RD and the loader each read the module
	differences []string
	skip        string
}

var (
	loaderOnce   sync.Once
	loaderResult loaderRun
)

// rdLoadedModules are the modules RD loads over the three oracle corpora (internal/chart/testdata/oracle), each file
// parsed as the ratchet's oracle parses it: in-tree from its own directory with Guacamole's stubs, T1 from its own,
// perl.git t/ from its own, t/, the tree and lib/. Each module is kept with the directories of the first file that
// loaded it, in that order.
func rdLoadedModules() ([]loadedModule, string) {
	t1 := os.Getenv("T1_CORPUS")
	perl5 := cmp.Or(os.Getenv("PERL5_CORPUS"), "/opt/corpora/perl5")
	if t1 == "" {
		return nil, "T1_CORPUS is unset"
	}
	if _, err := os.Stat(filepath.Join(perl5, "t", "test.pl")); err != nil {
		return nil, "no perl.git corpus at " + perl5
	}
	root := filepath.Join("..", "..")
	corpora := []struct {
		file, prefix, base string
		roots              []string
	}{
		{"in-tree.txt", "", root, []string{filepath.Join(root, "internal", "chart", "testdata", "guacamole", "stubs")}},
		{"t1.txt", "T1/", t1, nil},
		{"perlgit.txt", "perlgit/", filepath.Join(perl5, "t"), []string{filepath.Join(perl5, "t"), perl5, filepath.Join(perl5, "lib")}},
	}
	var out []loadedModule
	seen := map[string]bool{}
	session := parse.NewSession()
	for _, c := range corpora {
		f, err := os.Open(filepath.Join(root, "internal", "chart", "testdata", "oracle", c.file))
		if err != nil {
			return nil, err.Error()
		}
		sc := bufio.NewScanner(f)
		sc.Buffer(nil, 1<<24)
		for sc.Scan() {
			line := sc.Text()
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			key, _, _ := strings.Cut(line, "\t")
			path := filepath.Join(c.base, strings.TrimPrefix(key, c.prefix))
			src, err := os.ReadFile(path)
			if err != nil {
				continue // a record whose file is gone, as the oracle counts it unreadable
			}
			dirs := []string{filepath.Dir(path)}
			for _, r := range c.roots {
				dirs = append(dirs, r)
			}
			for _, m := range parse.LoadedModules(session.ParseSourceFrom(path, src, c.roots...)) {
				if !seen[m] {
					seen[m] = true
					out = append(out, loadedModule{m, dirs})
				}
			}
		}
		f.Close()
	}
	return out, ""
}

func runLoaderDifferential() loaderRun {
	loaderOnce.Do(func() {
		run := loaderRun{rd: map[string]facts{}, chart: map[string]facts{}, read: map[string][2]bool{}}
		run.modules, run.skip = rdLoadedModules()
		for _, m := range run.modules {
			rd, rdOK := parse.ModuleFactsOf(m.name, m.dirs)
			want := facts{}
			if rdOK {
				want = moduleFacts(rd)
			}
			got := facts{}
			cwd := ""
			if strings.HasPrefix(m.name, "./") || strings.HasPrefix(m.name, "../") {
				// the differential compares what each reads of one file: a ./ file is read from the directory RD found
				// it in, since RD resolves it through dirs where perl, and the loader, resolve it against the working
				// directory (TestLoaderDotPathsFromWorkingDirectory)
				for _, d := range m.dirs {
					if _, err := os.Stat(filepath.Join(d, m.name)); err == nil {
						cwd = d
						break
					}
				}
			}
			c, reason, ok := load.ModuleFacts(m.name, load.INC{Include: m.dirs, Cwd: cwd})
			if ok {
				got = loaderFacts(c)
			} else {
				got["unread"] = reason
			}
			run.read[m.name] = [2]bool{rdOK, ok}
			run.rd[m.name], run.chart[m.name] = want, got
			for _, key := range slices.Sorted(maps.Keys(union(want, got))) {
				w, inRD := want[key]
				g, inChart := got[key]
				if inRD != inChart || w != g {
					run.differences = append(run.differences, fmt.Sprintf("%s\t%s\trd: %s\tchart: %s", m.name, key, present(w, inRD), present(g, inChart)))
				}
			}
		}
		loaderResult = run
	})
	return loaderResult
}

// flags records each of a module's flags that is set.
func (f facts) flags(opaque, dynamic, builder, loadsXS bool) {
	for name, on := range map[string]bool{"opaque": opaque, "dynamic": dynamic, "builder": builder, "loadsXS": loadsXS} {
		if on {
			f[name] = "true"
		}
	}
}

// moduleFacts are RD's facts for one module, by key.
func moduleFacts(rd parse.DeclarationFacts) facts {
	f := rdFacts(rd)
	delete(f, "loadsXS")
	f.flags(rd.Opaque, rd.Dynamic, rd.Builder, rd.LoadsXS)
	f.names("package", rd.Packages)
	f.names("glob", rd.Globs)
	return f
}

// loaderFacts are the loader's facts for one module, by the same keys.
func loaderFacts(c *load.Facts) facts {
	f := facts{}
	f.signatures(c.Signatures)
	f.rest(c.Protos, c.Variables, c.Exports, c.Defaults, c.Tags, c.Errors, c.Warnings)
	for _, op := range c.Operators {
		f.op("operator", op.Name, op.Fixity, operator(op.Class, op.Multi, op.Tighter, op.Looser, op.Equiv, op.Assoc, op.Sig))
	}
	for _, op := range c.Relations {
		f.op("relation", op.Name, op.Fixity, operator(op.Class, op.Multi, op.Tighter, op.Looser, op.Equiv, op.Assoc, op.Sig))
	}
	for name, s := range c.Syntax {
		f["syntax "+name] = fmt.Sprintf("%+v", s)
	}
	f["declared"] = fmt.Sprint(c.Declared)
	f.flags(c.Opaque, c.Dynamic, c.Builder, c.LoadsXS)
	f.names("package", c.Packages)
	f.names("glob", c.Globs)
	return f
}

// rdDifferences are the differences file's entries: each line's difference, and its cause.
func rdDifferences(t *testing.T) map[string]string {
	t.Helper()
	text, err := os.ReadFile(rdDifferencesFile)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for line := range strings.SplitSeq(string(text), "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		i := strings.LastIndex(line, "\t")
		if i < 0 || !strings.HasPrefix(line[i+1:], "cause: ") || len(line[i+1:]) == len("cause: ") {
			t.Fatalf("%s: %q gives no cause", rdDifferencesFile, line)
		}
		out[line[:i]] = line[i+1:]
	}
	return out
}

// TestLoaderMatchesRDModuleFacts: over every module RD loads for the three oracle corpora, the loader's facts
// (internal/chart/load) equal RD's moduleFacts in every field, and each difference is listed with its cause in
// internal/chart/load/testdata/rd-differences.txt; a listed difference the run does not produce is stale.
func TestLoaderMatchesRDModuleFacts(t *testing.T) {
	run := runLoaderDifferential()
	if run.skip != "" {
		t.Skip(run.skip)
	}
	list := rdDifferences(t)
	for _, d := range run.differences {
		if _, ok := list[d]; !ok {
			t.Errorf("unlisted difference: %s", d)
		}
	}
	for d := range list {
		if !slices.Contains(run.differences, d) {
			t.Errorf("listed difference the run does not produce: %s", d)
		}
	}
}

// TestLoaderMatchesRDModuleFactsNonEmpty: the comparison cannot pass on empty sides. Every module RD loads is
// compared, at least the 69 assessment round 1 counted, each is read on both sides, and each side holds a fact of it
// beyond whether it is declared, which every module read has.
func TestLoaderMatchesRDModuleFactsNonEmpty(t *testing.T) {
	run := runLoaderDifferential()
	if run.skip != "" {
		t.Skip(run.skip)
	}
	if len(run.modules) < 69 || len(run.rd) != len(run.modules) || len(run.chart) != len(run.modules) {
		t.Errorf("%d modules loaded, %d compared on RD's side and %d on the loader's; want every one, at least 69",
			len(run.modules), len(run.rd), len(run.chart))
	}
	for _, m := range run.modules {
		if read := run.read[m.name]; !read[0] || !read[1] {
			t.Errorf("%s: read by RD %v, by the loader %v; want both", m.name, read[0], read[1])
		}
		for side, f := range map[string]facts{"rd": run.rd[m.name], "chart": run.chart[m.name]} {
			rest := maps.Clone(f)
			delete(rest, "declared")
			if len(rest) == 0 {
				t.Errorf("%s: no fact on %s's side beyond whether it is declared", m.name, side)
			}
		}
	}
}

// TestLoaderBuiltinsMatchRD: the loader's copy of the builtin:: table and the version bundle equal RD's, until RD goes
// (perigrin: "Chart copy until RD goes (Recommended)").
func TestLoaderBuiltinsMatchRD(t *testing.T) {
	rd := map[string]string{}
	for name, proto := range parse.InterpreterSubs {
		if strings.HasPrefix(name, "builtin::") {
			rd[name] = proto
		}
	}
	if got := load.Builtins(); !reflect.DeepEqual(got, rd) {
		t.Errorf("the loader's builtin:: table is %v, RD's %v", got, rd)
	}
	if got := load.BuiltinBundle(); !reflect.DeepEqual(got, parse.BuiltinBundle) {
		t.Errorf("the loader's bundle is %v, RD's %v", got, parse.BuiltinBundle)
	}
}
