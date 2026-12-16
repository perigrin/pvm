//go:build precedencereference

// ABOUTME: The perl.git precedence differential (decision §3.4) and set-1626 observer over every t/ file the ratchet loads.
// ABOUTME: make chart-precedence-reference runs it, out of go test ./... because CI's other jobs have no perl.git.

package main

import (
	"os"
	"path/filepath"
	"testing"

	"tamarou.com/pvm/internal/chart/prectab"
	"tamarou.com/pvm/internal/chart/recognize"
)

// TestPrecedencePerlGitMatchesReference: every perl.git t/ file, loaded as the ratchet loads it (perlGit refuses a
// tree that is missing, unclean or not at perlGitPin), is compared as compareProduction compares the in-tree corpora,
// production's forest against the reference's, by verdict alone where the judged chart refuses it, as a superset
// check (compareProduction's superset mode): extras are logged, never failed on. A missing perl.git fails, and so
// does one that contributes no compared file.
func TestPrecedencePerlGitMatchesReference(t *testing.T) {
	t.Chdir("../../../..")
	srcs := map[string][]byte{}
	files, err := perlGit(perl5Root(), srcs)
	if err != nil {
		t.Fatal(err)
	}
	tab := committedTables(t)
	prec, err := prectab.ParsePrecedence(tab)
	if err != nil {
		t.Fatal(err)
	}
	perl, err := labelVerdicts(filepath.Join(testdata, "labels"))
	if err != nil {
		t.Fatal(err)
	}
	scope := chartInputs(tab, srcs, nil, perl, realDirs).Scope
	r := recognize.NewNoPrecedence(tab, recognize.Options{})
	var compared, prelib, precedence, pruned, verdictOnly, extraFiles, extras int
	for _, file := range files {
		o, err := compareProduction(tab, r, prec, srcs[file.Path], scope(file.Path), supersetMode)
		if err != nil {
			t.Fatalf("%s: %v", file.Path, err)
		}
		if o.diff != "" {
			t.Errorf("%s: %s", file.Path, o.diff)
		}
		if o.extra > 0 {
			extraFiles++
			extras += o.extra
		}
		if o.verdictOnly {
			verdictOnly++
		}
		switch {
		case !o.recognized:
			continue
		case o.prelibRefused:
			prelib++
			continue
		}
		compared++
		if !o.accepted {
			precedence++
		}
		if o.pruned {
			pruned++
		}
	}
	t.Logf("perlgit files=%d compared=%d prelib-refused=%d precedence-refused=%d pruned=%d extra-files=%d extras=%d",
		len(files), compared, prelib, precedence, pruned, extraFiles, extras)
	t.Logf("%s verdict only: %d", t.Name(), verdictOnly)
	if compared == 0 {
		t.Error("perl.git contributed no compared file")
	}
}

// TestSet1626NeverReachedPerlGit: TestSet1626NeverReachedCorpus's observation over every perl.git t/ file, loaded as
// the ratchet loads it, and TestSet1626UnreachedOnBranchingLattices's over every one with a branch point. A missing
// perl.git fails, and so does one that observes no completion of the rule.
func TestSet1626NeverReachedPerlGit(t *testing.T) {
	t.Chdir("../../../..")
	srcs := map[string][]byte{}
	files, err := perlGit(perl5Root(), srcs)
	if err != nil {
		t.Fatal(err)
	}
	o := newPairObserver(t, committedTables(t), "indirob ::= scalar", "HASHBRACK", "PERLY_BRACE_OPEN")
	for _, f := range files {
		if _, err := o.observe(srcs[f.Path]); err != nil {
			t.Fatalf("%s: %v", f.Path, err)
		}
	}
	t.Logf("perlgit files: %d tokens carrying set 1626: %d indirob ::= scalar completions: %d reaching set 1626: %d",
		o.inputs, o.carrying, o.completions, o.reaching)
	if o.inputs == 0 || o.completions == 0 {
		t.Errorf("observed nothing: %d files, %d completions", o.inputs, o.completions)
	}
	if o.reaching != 0 {
		t.Errorf("set 1626 reached %d times after indirob ::= scalar: a design §7 stop", o.reaching)
	}
	// On branching lattices too (TestSet1626UnreachedOnBranchingLattices): every perl.git file with a branch point.
	var b branchCount
	names := pointFiles(t, "perlgit")
	for _, name := range names {
		src, err := os.ReadFile(filepath.Join(perl5Root(), "t", name))
		if err != nil {
			t.Fatal(err)
		}
		n, points, err := o.observeBranched(name, src)
		if err != nil || points == 0 {
			t.Fatalf("perlgit/%s: %d points, %v", name, points, err)
		}
		b.forks, b.union, b.completions, b.reaching = b.forks+n.forks, b.union+n.union, b.completions+n.completions, b.reaching+n.reaching
	}
	t.Logf("perlgit point files: %d forks: %d whose union holds set 1626: %d completions: %d reaching set 1626: %d",
		len(names), b.forks, b.union, b.completions, b.reaching)
	if len(names) == 0 || b.forks == 0 || b.completions == 0 {
		t.Errorf("observed no branching lattice: %d files, %d forks, %d completions", len(names), b.forks, b.completions)
	}
	if b.reaching != 0 {
		t.Errorf("set 1626 reached %d times after indirob ::= scalar on a branching lattice: a design §7 stop", b.reaching)
	}
}

// TestForestEqualityPerlGit: TestForestEqualityCorpus's differential, in superset mode, over every perl.git t/ file,
// loaded as the ratchet loads it. A missing perl.git fails, and so does one that compares no file.
func TestForestEqualityPerlGit(t *testing.T) {
	t.Chdir("../../../..")
	srcs := map[string][]byte{}
	files, err := perlGit(perl5Root(), srcs)
	if err != nil {
		t.Fatal(err)
	}
	tab := committedTables(t)
	compared, diffs, extras := compareForests(tab, files, srcs, fileScope(t, tab, srcs), supersetMode)
	reportForests(t, "perl.git", len(files), compared, diffs, extras)
}
