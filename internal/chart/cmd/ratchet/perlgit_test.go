// ABOUTME: Tests the perl.git t/ corpus input: read from PERL5_CORPUS, refused when missing, not clean or not pinned.
// ABOUTME: Also that its superset population is exactly the files perlgit.txt and recursive descent accept, less the lexer lists.

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart"
	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/load"
)

// gitTree is a git tree at dir holding t/a.t, committed with plumbing so no
// hook or user config is involved; its HEAD is not perlGitPin.
func gitTree(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "t"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "t", "a.t"), []byte("print 1;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git := func(args ...string) string {
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
		return strings.TrimSpace(string(out))
	}
	git("init", "-q")
	git("add", "t/a.t")
	git("update-ref", "HEAD", git("commit-tree", git("write-tree"), "-m", "a"))
	return dir
}

// TestPerlGitCorpus: the pinned tree reads as perlgit/<path under t/>, every
// .t file once; a missing, unclean or unpinned tree is refused naming the
// tree and the reason on one line.
func TestPerlGitCorpus(t *testing.T) {
	refused := func(t *testing.T, root, why string) {
		t.Helper()
		srcs := map[string][]byte{}
		files, err := perlGit(root, srcs)
		want := "perl.git corpus " + root + ": " + why
		if err == nil || err.Error() != want {
			t.Errorf("perlGit(%s) = %d files, %v; want the error %q", root, len(files), err, want)
		}
		if len(files) > 0 || len(srcs) > 0 {
			t.Errorf("a refused tree still read %d files", len(srcs))
		}
	}
	t.Run("absent", func(t *testing.T) { refused(t, filepath.Join(t.TempDir(), "perl5"), "no such directory") })
	t.Run("wrong commit", func(t *testing.T) { refused(t, gitTree(t), "not at 94e50866") })
	t.Run("dirty", func(t *testing.T) {
		dir := gitTree(t)
		if err := os.WriteFile(filepath.Join(dir, "t", "a.t"), []byte("print 2;\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		refused(t, dir, "not clean")
	})
	t.Run("untracked", func(t *testing.T) {
		dir := gitTree(t)
		if err := os.WriteFile(filepath.Join(dir, "t", "b.t"), nil, 0o644); err != nil {
			t.Fatal(err)
		}
		refused(t, dir, "not clean")
	})
	t.Run("present", func(t *testing.T) {
		root := perl5Root()
		if fi, err := os.Stat(root); err != nil || !fi.IsDir() {
			t.Skipf("no perl5 tree at %s; set PERL5_CORPUS to the perl5 tree at 94e50866 (%v)", root, err)
		}
		srcs := map[string][]byte{}
		files, err := perlGit(root, srcs)
		if err != nil {
			t.Fatal(err)
		}
		var want []string
		err = filepath.WalkDir(filepath.Join(root, "t"), func(p string, d os.DirEntry, err error) error {
			if err == nil && strings.HasSuffix(p, ".t") && !d.IsDir() {
				rel, _ := filepath.Rel(filepath.Join(root, "t"), p)
				want = append(want, "perlgit/"+filepath.ToSlash(rel))
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		if got := paths(files); !slices.Equal(got, want) || len(srcs) != len(want) {
			t.Errorf("read %d files (%d sources), want the %d .t files under %s/t", len(got), len(srcs), len(want), root)
		}
		for _, f := range files {
			if f.Corpus != "perlgit" {
				t.Fatalf("%s is in corpus %q, want perlgit", f.Path, f.Corpus)
			}
		}
	})
}

// TestPerlGitPopulationFromLabels: the perl.git files in the superset
// population are exactly those perlgit.txt labels accept and recursive descent
// accepts, less the lexer lists, so a reader that drops files cannot pass.
func TestPerlGitPopulationFromLabels(t *testing.T) {
	t.Chdir("../../../..")
	root := perl5Root()
	if fi, err := os.Stat(root); err != nil || !fi.IsDir() {
		t.Skipf("no perl5 tree at %s; set PERL5_CORPUS to the perl5 tree at 94e50866 (%v)", root, err)
	}
	srcs := map[string][]byte{}
	files, err := perlGit(root, srcs)
	if err != nil {
		t.Fatal(err)
	}
	in, err := realInputs(nil, srcs)
	if err != nil {
		t.Fatal(err)
	}
	rdOf := map[string]bool{}
	rd := in.RD
	in.RD = func(p string) (bool, error) { // each file parsed once, for both sides
		if a, ok := rdOf[p]; ok {
			return a, nil
		}
		a, err := rd(p)
		rdOf[p] = a
		return a, err
	}
	pop, err := supersetPopulation(files, in)
	if err != nil {
		t.Fatal(err)
	}
	lf, err := chart.ReadLabels(filepath.Join(testdata, "labels", "perlgit.txt"))
	if err != nil {
		t.Fatal(err)
	}
	var want []string
	for _, l := range lf.Labels {
		p := "perlgit/" + l.Path
		if _, ok := srcs[p]; !ok {
			t.Errorf("%s is labelled but not read", p)
			continue
		}
		if a, err := in.RD(p); err != nil {
			t.Fatal(err)
		} else if !l.Refused() && a && !in.Excluded[p] {
			want = append(want, p)
		}
	}
	got := paths(pop)
	slices.Sort(got)
	slices.Sort(want)
	if len(want) == 0 || !slices.Equal(got, want) {
		t.Errorf("perl.git population has %d files, want the labels' %d", len(got), len(want))
	}
}

// TestTDTLeavesOutPerlGit: perl.git t/ is never in the tdt keys, so a
// perl.git file needs no fixture; any other corpus file still does.
func TestTDTLeavesOutPerlGit(t *testing.T) {
	t.Chdir("../../../..")
	g := &grammar.Grammar{Classes: toyDecls}
	tab := &grammar.Tables{}
	for _, n := range toyNames {
		tab.Symbols = append(tab.Symbols, grammar.TableSymbol{Name: n})
	}
	old := reviewedFile // the real list names the real table's keys
	reviewedFile = filepath.Join(t.TempDir(), "reviewed")
	defer func() { reviewedFile = old }()
	if err := os.WriteFile(reviewedFile, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.pl.tdt"), []byte("# capture: whole\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		file File
		ok   bool
	}{{File{"perlgit/op/x.t", "perlgit"}, true}, {File{"b.pl", "in-tree"}, false}} {
		files := []File{{"a.pl", "in-tree"}, c.file}
		srcs := map[string][]byte{"a.pl": []byte("1;"), c.file.Path: []byte("1;")}
		err := measureTDT(dir, g, tab, files, srcs, map[string]string{})
		if c.ok && err != nil || !c.ok && (err == nil || !strings.Contains(err.Error(), c.file.Path)) {
			t.Errorf("%s without a fixture: %v", c.file.Path, err)
		}
	}
}

// TestRealDirsPerlGit: recursive descent resolves a perl.git file's imports
// as the oracle's RD subject does from t/: the file's real directory, then
// t/, the tree and its lib/, never the corpus name.
func TestRealDirsPerlGit(t *testing.T) {
	t.Setenv("PERL5_CORPUS", "/p5")
	want := []string{filepath.Join("/p5", "t", "op"), filepath.Join("/p5", "t"), filepath.Clean("/p5"), filepath.Join("/p5", "lib")} // OS separators, as recursive descent opens them
	if got, _ := realDirs("perlgit/op/x.t"); !slices.Equal(got, want) {
		t.Errorf("realDirs(perlgit/op/x.t) = %v, want %v", got, want)
	}
}

// TestPerlGitOutOfWidthKeys: perl.git t/ joins the verdict keys but not the
// width and cost keys, which are not result keys (perigrin, 2026-11-15).
func TestPerlGitOutOfWidthKeys(t *testing.T) {
	m := map[string]vfile{
		"a.pl":           {rd: true, chart: true, perl: accept(), res: chartResult{Tokens: 2, Terminals: 2, Positions: 2, Items: 4, Hits: 1}},
		"perlgit/op/x.t": {rd: true, chart: true, perl: accept(), res: chartResult{Tokens: 2, Terminals: 8, Positions: 2, Items: 40, Hits: 0}},
	}
	measured := map[string]string{}
	if _, err := measureVerdicts([]File{{"a.pl", "in-tree"}, {"perlgit/op/x.t", "perlgit"}}, vinputs(m), measured); err != nil {
		t.Fatal(err)
	}
	for k, want := range map[string]string{"terminals-per-token": "1.000", "items-per-token": "2.000", "set-reuse": "0.500", "superset-population": "2"} {
		if measured[k] != want {
			t.Errorf("%s = %q, want %q", k, measured[k], want)
		}
	}
}

// TestRealDirsAreCleaned: realDirs spells every directory as filepath does, as the oracle's (filepath.Dir and Join of
// the same corpus path) come out, so the two compare equal on any OS: on Windows an uncleaned T1_CORPUS or default
// ("testdata/perlonjava/unit") is not the oracle's backslashed one.
func TestRealDirsAreCleaned(t *testing.T) {
	t.Setenv("T1_CORPUS", "a/./b//")
	t.Setenv("PERL5_CORPUS", "/p5/./")
	for _, key := range []string{"T1/x.t", "perlgit/op/x.t", "in/tree.pl"} {
		rd, _ := realDirs(key)
		for _, d := range rd {
			if d != filepath.Clean(d) {
				t.Errorf("realDirs(%s) has %q, want its filepath.Clean %q", key, d, filepath.Clean(d))
			}
		}
	}
	if got, want := firstOf(realDirs("T1/x.t")), []string{filepath.Join("a", "b")}; !slices.Equal(got, want) {
		t.Errorf("realDirs(T1/x.t) = %v, want %v, as the oracle's filepath.Dir gives", got, want)
	}
}

// firstOf is realDirs' recursive descent directories alone.
func firstOf(rd []string, _ load.INC) []string { return rd }
