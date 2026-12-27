// ABOUTME: The oracle grading measure (spec §9.4): the chart graded per site against perl's committed facts.
// ABOUTME: In-process, over the three corpora whose facts are committed; summed into the oracle-* keys.

package main

import (
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"tamarou.com/pvm/internal/chart"
	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/parseoracle"
)

// oracleCorpus is one committed facts file: its name in the split, the file, where each key's source sits, and the
// @INC the chart's loader searches, the invocation's that recorded the facts (corpusRoots), each file's working
// directory aside.
type oracleCorpus struct {
	name  string
	facts string
	path  func(key string) string
	inc   load.INC
}

// oracleSubject answers parseoracle's subject contract for one file.
type oracleSubject struct {
	name  string
	facts func(path string, src []byte, inc load.INC) parseoracle.SubjectFacts
	// refused is, for a subject that loads modules, each "module\treason" its loads refused, filled as it grades.
	refused map[string]bool
}

// oracleGrading is each subject's sites per corpus, by bucket, the same split by marker, every module a loading subject refused, and the records whose file could not be
// read.
type oracleGrading struct {
	Sites      map[string]map[string]parseoracle.Totals
	Markers    map[string]map[string]map[parseoracle.Marker]parseoracle.Totals
	Refused    map[string]bool
	Unreadable int
}

// readRefusedModules reads refused-modules.txt (`<module>\t<reason>`) at path, `#` lines comments. A list missing, or a
// line malformed, is an error, never an empty list.
func readRefusedModules(path string) (map[string]bool, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	listed := map[string]bool{}
	for _, l := range textLines(string(b)) {
		if m, r, ok := strings.Cut(l, "\t"); !ok || m == "" || r == "" {
			return nil, fmt.Errorf("%s: %q is not <module>\\t<reason>", path, l)
		}
		listed[l] = true
	}
	return listed, nil
}

// oracleCorpora are the committed facts (testdata/oracle) over the files they were taken from, each with its
// invocation @INC (withRoots).
func oracleCorpora() ([]oracleCorpus, error) {
	dir := filepath.Join(testdata, "oracle")
	under := func(root, prefix string) func(string) string {
		return func(k string) string { return filepath.Join(root, strings.TrimPrefix(k, prefix)) }
	}
	return withRoots([]oracleCorpus{
		{name: "in-tree", facts: filepath.Join(dir, "in-tree.txt"), path: under("", "")},
		{name: "T1", facts: filepath.Join(dir, "t1.txt"), path: under(t1Dir(), "T1/")},
		{name: "perl.git", facts: filepath.Join(dir, "perlgit.txt"), path: under(filepath.Join(perl5Root(), "t"), "perlgit/")},
	})
}

// withRoots gives each corpus its invocation @INC, corpusRoots' by its name; a corpus whose invocation is not known
// is an error naming it.
func withRoots(corpora []oracleCorpus) ([]oracleCorpus, error) {
	for i := range corpora {
		inc, err := corpusRoots(corpora[i].name)
		if err != nil {
			return nil, fmt.Errorf("oracle grading: %w", err)
		}
		corpora[i].inc = inc
	}
	return corpora, nil
}

// chartSubject is the chart under its own scope, chartScope's: the loader's over the file, on its corpus's @INC.
func chartSubject(tab *grammar.Tables) oracleSubject {
	refused := map[string]bool{}
	return oracleSubject{name: "chart", refused: refused, facts: func(path string, src []byte, inc load.INC) parseoracle.SubjectFacts {
		sc, ref := chartScope(src, inc)
		for _, r := range ref {
			refused[r] = true
		}
		return forest.SubjectFacts(tab, src, path, sc)
	}}
}

// gradeOracle grades each subject on every record of every corpus with parseoracle.CompareFacts, counting perl's
// sites per bucket, and names each WRONG site on stderr as "oracle-grade: <subject> WRONG <file>:<line> <marker>".
// A corpus with no record is an error, never WRONG 0. A record whose file cannot be read is named on stderr and
// counted, each subject's verdict on it a whole-file no-answer.
func gradeOracle(corpora []oracleCorpus, subjects []oracleSubject, stderr io.Writer) (oracleGrading, error) {
	if len(corpora) == 0 {
		return oracleGrading{}, errors.New("oracle grading: no corpus")
	}
	g := oracleGrading{Sites: map[string]map[string]parseoracle.Totals{}, Markers: map[string]map[string]map[parseoracle.Marker]parseoracle.Totals{},
		Refused: map[string]bool{}}
	for _, s := range subjects {
		clear(s.refused)
		g.Sites[s.name], g.Markers[s.name] = map[string]parseoracle.Totals{}, map[string]map[parseoracle.Marker]parseoracle.Totals{}
		for _, c := range corpora {
			g.Markers[s.name][c.name] = map[parseoracle.Marker]parseoracle.Totals{}
		}
	}
	for _, c := range corpora {
		of, err := chart.ReadOracleFacts(c.facts)
		if err != nil {
			return oracleGrading{}, err
		}
		if len(of.Records) == 0 {
			return oracleGrading{}, fmt.Errorf("oracle grading: %s holds no committed facts", c.facts)
		}
		for _, rec := range of.Records {
			path := c.path(rec.Key)
			inc := c.inc
			inc.Cwd = workingDir(path)
			src, readErr := os.ReadFile(path)
			if readErr != nil {
				g.Unreadable++
				fmt.Fprintf(stderr, "oracle-grade: unreadable %s: %v\n", rec.Key, readErr)
			}
			for _, s := range subjects {
				v := parseoracle.Verdict{Bucket: parseoracle.BucketNoAnswer, Marker: parseoracle.MarkerNone}
				if readErr == nil {
					sf := s.facts(path, src, inc)
					// what parseoracle's decoder marks: a nil list is a question not answered
					sf.KnowsCallSites, sf.KnowsPrototypes = sf.CallSites != nil, sf.Prototypes != nil
					v = parseoracle.CompareFacts(rec.Facts, sf)
				}
				buckets, err := parseoracle.Result{Path: path, Facts: rec.Facts, Verdict: v}.SiteBuckets()
				if err != nil {
					return oracleGrading{}, err
				}
				t := g.Sites[s.name][c.name]
				for m, b := range buckets {
					mt := g.Markers[s.name][c.name][m]
					for i, n := range b {
						t[i] += n
						mt[i] += n
					}
					g.Markers[s.name][c.name][m] = mt
				}
				g.Sites[s.name][c.name] = t
				for _, f := range v.Findings {
					if f.Bucket == parseoracle.BucketWrong {
						fmt.Fprintf(stderr, "oracle-grade: %s WRONG %s:%d %s\n", s.name, path, f.Line, f.Marker)
					}
				}
			}
		}
	}
	for _, s := range subjects {
		maps.Copy(g.Refused, s.refused)
	}
	return g, nil
}

// refusedUnlisted names on stderr each refused module listed does not hold, and returns how many.
func refusedUnlisted(g oracleGrading, listed map[string]bool, stderr io.Writer) int {
	n := 0
	for _, r := range slices.Sorted(maps.Keys(g.Refused)) {
		if !listed[r] {
			n++
			module, reason, _ := strings.Cut(r, "\t")
			fmt.Fprintf(stderr, "oracle-grade: refused-unlisted %s %s\n", module, reason)
		}
	}
	return n
}

// measureOracle adds the oracle keys: the chart's WRONG and EXACT sites under its own scope, summed over every corpus,
// and the refusals listed does not hold, each named on stderr. A facts file it cannot read is an error, never a 0.
func measureOracle(corpora []oracleCorpus, subjects []oracleSubject, listed map[string]bool, measured map[string]string, stderr io.Writer) error {
	g, err := gradeOracle(corpora, subjects, stderr)
	if err != nil {
		return err
	}
	var wrong, exact int
	for _, c := range corpora {
		wrong += g.Sites["chart"][c.name][parseoracle.BucketWrong]
		exact += g.Sites["chart"][c.name][parseoracle.BucketExact]
	}
	measured["oracle-wrong"], measured["oracle-exact-chart"] = strconv.Itoa(wrong), strconv.Itoa(exact)
	measured["loader-refused-unlisted"] = strconv.Itoa(refusedUnlisted(g, listed, stderr))
	return nil
}

// printOracle runs gradeOracle over oracleCorpora and prints, per corpus, "oracle-grade: chart
// <corpus> exact <n> wider <n> wrong <n> no-answer <n>", the same per marker as "oracle-grade: chart <corpus>
// <marker> exact ...", then the unreadable records and the run time; 2 on an error.
func printOracle(g *grammar.Grammar, ref []grammar.Entry) int {
	start := time.Now()
	corpora, err := oracleCorpora()
	var listed map[string]bool
	if err == nil {
		listed, err = readRefusedModules(filepath.Join(testdata, "m1a", "refused-modules.txt"))
	}
	var tab *grammar.Tables
	if err == nil {
		tab, err = grammar.Generate(g, ref)
	}
	var got oracleGrading
	if err == nil {
		got, err = gradeOracle(corpora, []oracleSubject{chartSubject(tab)}, os.Stderr)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "oracle-grade: %v\n", err)
		return 2
	}
	line := func(name string, t parseoracle.Totals) {
		fmt.Printf("oracle-grade: chart %s exact %d wider %d wrong %d no-answer %d\n", name, t[parseoracle.BucketExact],
			t[parseoracle.BucketWider], t[parseoracle.BucketWrong], t[parseoracle.BucketNoAnswer])
	}
	for _, c := range corpora {
		line(c.name, got.Sites["chart"][c.name])
		for _, m := range parseoracle.Markers {
			line(c.name+" "+string(m), got.Markers["chart"][c.name][m])
		}
	}
	fmt.Printf("oracle-grade: refused-unlisted %d\n", refusedUnlisted(got, listed, os.Stderr))
	fmt.Printf("oracle-grade: unreadable %d\noracle-grade: seconds %.1f\n", got.Unreadable, time.Since(start).Seconds())
	return 0
}
