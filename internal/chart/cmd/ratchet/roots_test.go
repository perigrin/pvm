// ABOUTME: Tests the ratchet's corpus roots: each corpus's @INC as the perl invocation that recorded its oracle facts had it.
// ABOUTME: Read from the committed facts and labels headers; an unknown corpus fails naming it; no implicit directory is a root.

package main

import (
	"bytes"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart"
	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/parse"
	"tamarou.com/pvm/internal/parseoracle"
)

// recordingPERL5LIB is PERL5LIB as a committed header names it, split in perl's order and in this OS's separators, as
// filepath spells the roots: "(empty)" is none.
func recordingPERL5LIB(t *testing.T, provenance map[string]string, file string) []string {
	t.Helper()
	lib, ok := provenance["PERL5LIB"]
	if !ok {
		t.Fatalf("%s: no PERL5LIB in its header, so its invocation is not known", file)
	}
	if lib == "(empty)" {
		return nil
	}
	var dirs []string
	for _, d := range strings.Split(lib, ":") {
		dirs = append(dirs, filepath.FromSlash(d))
	}
	return dirs
}

// TestCorpusRootsMatchOracleInvocation: each corpus's roots are the @INC of the perl invocation that recorded its oracle
// facts and labels, in perl's order, read from their headers: no -I, PERL5LIB as recorded, and the recording perl's
// default unknown to the loader. A header naming another perl, or a PERL5LIB the roots do not hold, fails.
func TestCorpusRootsMatchOracleInvocation(t *testing.T) {
	t.Chdir("../../../..")
	labels := map[string]string{"in-tree": "in-tree.txt", "T1": "t1.txt", "perl.git": "perlgit.txt"}
	for _, c := range mustCorpora(t) {
		of, err := chart.ReadOracleFacts(c.facts)
		if err != nil {
			t.Fatal(err)
		}
		lf, err := chart.ReadLabels(filepath.Join(testdata, "labels", labels[c.name]))
		if err != nil {
			t.Fatal(err)
		}
		for file, p := range map[string]map[string]string{c.facts: of.Provenance, labels[c.name]: lf.Provenance} {
			if p["perl"] != "/opt/perl-94e50866-debug/bin/perl" || p["version"] != "5.45.0" {
				t.Errorf("%s: recorded by %s %s, not the perl corpusRoots names", file, p["perl"], p["version"])
			}
			want := load.INC{PERL5LIB: recordingPERL5LIB(t, p, file)}
			got, err := corpusRoots(c.name)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("%s: corpusRoots %+v, the recording invocation's @INC %+v", c.name, got, want)
			}
		}
		if !reflect.DeepEqual(c.inc, mustRoots(t, c.name)) {
			t.Errorf("%s: the oracle searches %+v, not corpusRoots'", c.name, c.inc)
		}
	}
}

func mustRoots(t *testing.T, corpus string) load.INC {
	t.Helper()
	inc, err := corpusRoots(corpus)
	if err != nil {
		t.Fatal(err)
	}
	return inc
}

// TestCorpusRootsUnknownInvocationFails: a corpus whose recording invocation is not known fails the ratchet's oracle
// corpora with a message naming it, rather than searching guessed roots; the three known ones do not.
func TestCorpusRootsUnknownInvocationFails(t *testing.T) {
	if _, err := corpusRoots("CPAN"); err == nil || !strings.Contains(err.Error(), "CPAN") {
		t.Errorf("corpusRoots(CPAN) = %v, want an error naming CPAN", err)
	}
	if _, err := withRoots([]oracleCorpus{{name: "in-tree"}, {name: "CPAN"}}); err == nil || !strings.Contains(err.Error(), "corpus CPAN") {
		t.Errorf("withRoots with CPAN = %v, want an error naming corpus CPAN", err)
	}
	if _, err := withRoots([]oracleCorpus{{name: "in-tree"}, {name: "T1"}, {name: "perl.git"}}); err != nil {
		t.Errorf("withRoots over the three oracle corpora: %v", err)
	}
}

// TestCorpusRootsNoImplicitDirectories: for every record of every oracle corpus, the @INC the chart is graded under,
// in the oracle and in the verdicts alike, holds only what the recording invocation passed (its PERL5LIB): never the
// file's own directory, nor a project lib.
func TestCorpusRootsNoImplicitDirectories(t *testing.T) {
	t.Chdir("../../../..")
	seen := map[string]load.INC{}
	subject := oracleSubject{name: "inc", facts: func(path string, _ []byte, _ *parse.Node, inc load.INC) parseoracle.SubjectFacts {
		seen[path] = inc
		return parseoracle.SubjectFacts{OK: true}
	}}
	corpora := mustCorpora(t)
	if _, err := gradeOracle(corpora, []oracleSubject{subject}, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	for _, c := range corpora {
		of, err := chart.ReadOracleFacts(c.facts)
		if err != nil {
			t.Fatal(err)
		}
		passed := recordingPERL5LIB(t, of.Provenance, c.facts)
		checked := 0
		for _, rec := range of.Records {
			path := c.path(rec.Key)
			oracle, ok := seen[path]
			if !ok {
				continue // an unreadable file is never handed to a subject
			}
			checked++
			_, verdicts := realDirs(rec.Key)
			for _, inc := range []load.INC{oracle, verdicts} {
				for _, d := range slices.Concat(inc.Include, inc.PERL5LIB, inc.Default) {
					if d == filepath.Dir(path) || filepath.Base(d) == "lib" || !slices.Contains(passed, d) {
						t.Errorf("%s: %q is a root, which the recording invocation (PERL5LIB %v) did not pass", rec.Key, d, passed)
					}
				}
			}
		}
		if checked == 0 && c.name != "perl.git" {
			t.Errorf("%s: no record checked", c.name)
		}
	}
}
