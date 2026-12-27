// ABOUTME: The ratchet's verdict keys: what the chart and perl say about each corpus file (spec §9.2).
// ABOUTME: A file with no perl label is an error; Q11 leaves lexer-list files out of refusal counts.

package main

import (
	"fmt"
	"io"
	"maps"
	"math"
	"math/bits"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"tamarou.com/pvm/internal/chart"
	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/chart/recognize"
)

// perlVerdict is perl's verdict on one file: whether it refuses, and in which
// category (spec §9.1).
type perlVerdict struct {
	Refused  bool
	Category string
}

// chartResult is one file's chart verdict and recognition: whether the
// whole pipeline (forest.Parse) accepts it, whether recognition alone does,
// its mapped tokens (those whose terminal set is not empty) and the
// terminals those sets hold, and over the nodes after the first that have an
// Earley set (Positions): their items and how many sets were already interned.
// An accepted file's forest has Statements, Collapsed of them, and Total readings (forest.Readings).
type chartResult struct {
	Accepted, Recognized   bool
	Tokens, Terminals      int
	Positions, Items, Hits int
	Statements, Collapsed  int
	Total                  uint64
}

// verdictInputs are the sides of a verdict, by corpus path. Perl returns nil
// for a file with no label.
// Excluded is Q11's set: the files on either lexer list. Scope is a file's
// scope facts, chartScope's.
type verdictInputs struct {
	Chart    func(path string) (chartResult, error)
	Perl     func(path string) *perlVerdict
	Scope    func(path string) forest.Scope
	Excluded map[string]bool
}

// gatedCategory is perl's refusal categories chart-accepted-syntax-refused
// counts: what perly.y refuses, and, since the verdict is the whole
// pipeline, what the precedence constraint and resolve refuse (spec §9.2).
var gatedCategory = map[string]bool{"grammar": true, "precedence": true, "scope": true}

// measureVerdicts adds the verdict keys over files to measured. It returns
// the files behind each gated count, for listRises. A recognizer error is an
// error naming the file, never a refusal, and so is a file with no perl
// label (perlPopulation refuses one first in a real run).
func measureVerdicts(files []File, in verdictInputs, measured map[string]string) (map[string][]string, error) {
	var tokens, terminals, positions, items, hits int
	var verdicts []*perlVerdict
	var res []chartResult
	for _, f := range files {
		r, err := in.Chart(f.Path)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", f.Path, err)
		}
		v := in.Perl(f.Path)
		if v == nil {
			return nil, fmt.Errorf("%s has no perl label", f.Path)
		}
		res, verdicts = append(res, r), append(verdicts, v)
		if f.Corpus == "perlgit" { // the width and cost keys are not result keys (perigrin, 2026-11-15, results first)
			continue
		}
		tokens, terminals = tokens+r.Tokens, terminals+r.Terminals
		if r.Recognized { // §7's cost is the cost on recognized input, whatever the pipeline does after
			positions, items, hits = positions+r.Positions, items+r.Items, hits+r.Hits
		}
	}
	ratio := func(key string, n, d int) {
		if d > 0 {
			measured[key] = fmt.Sprintf("%.3f", float64(n)/float64(d))
		}
	}
	ratio("terminals-per-token", terminals, tokens)
	ratio("items-per-token", items, positions)
	ratio("set-reuse", hits, positions)

	var pop, popPerlGit, recognized, perlRefused, collapsed, over int
	var total uint64
	statements, collapses := map[string]int{}, map[string]int{} // by corpus
	refused := map[string][]string{"perl-accepted-chart-refused": nil, "chart-accepted-syntax-refused": nil}
	for i, f := range files {
		v, accepted := verdicts[i], res[i].Accepted
		statements[f.Corpus] += res[i].Statements
		collapses[f.Corpus] += res[i].Collapsed
		collapsed += res[i].Collapsed
		var carry uint64
		if total, carry = bits.Add64(total, res[i].Total, 0); carry != 0 { // saturate, as Readings.Total does
			total = math.MaxUint64
		}
		if v.Refused && accepted {
			perlRefused++
			if gatedCategory[v.Category] && !in.Excluded[f.Path] {
				refused["chart-accepted-syntax-refused"] = append(refused["chart-accepted-syntax-refused"], f.Path)
			}
		}
		if inPopulation(v, in.Excluded[f.Path]) { // §9.1: less both lexer lists
			pop++
			if f.Corpus == "perlgit" {
				popPerlGit++
			}
			if accepted {
				recognized++
			} else {
				refused["perl-accepted-chart-refused"] = append(refused["perl-accepted-chart-refused"], f.Path)
			}
		}
	}
	for k, fs := range refused {
		measured[k] = strconv.Itoa(len(fs))
	}
	measured["chart-accepted-perl-refused"] = strconv.Itoa(perlRefused)
	measured["perl-accepted-population"] = strconv.Itoa(pop)
	measured["perl-accepted-population-perlgit"] = strconv.Itoa(popPerlGit)
	for c, n := range collapses { // spec §10's stop: more than 1%, and at least 5, of a corpus's statements
		if n >= 5 && n*100 > statements[c] {
			over++
		}
	}
	measured["readings-collapsed"] = strconv.Itoa(collapsed)
	measured["readings-total"] = strconv.FormatUint(total, 10)
	measured["collapse-over-limit"] = strconv.Itoa(over)
	ratio("perl-accepted-recognized", recognized, pop)
	return refused, nil
}

// listRises names on w each file behind a gated count that rose against the
// baseline text, so a regression says which files to look at.
func listRises(w io.Writer, baselineText string, ms []Measure, lists map[string][]string) {
	baseline, err := Parse(baselineText)
	if err != nil {
		return // check reports a malformed baseline
	}
	for _, b := range baseline {
		for _, m := range ms {
			if m.Key == b.Key && m.Value != na && b.Value != na && number(m.Value) > number(b.Value) {
				for _, f := range lists[m.Key] {
					fmt.Fprintf(w, "%s%s: %s\n", linePrefix, m.Key, f)
				}
			}
		}
	}
}

// listedPaths is the set of paths on a lexer list, whose lines are
// `<path> <byte> <issue ref>`.
func listedPaths(text string) map[string]bool {
	out := map[string]bool{}
	for _, line := range textLines(text) {
		out[strings.Fields(line)[0]] = true
	}
	return out
}

// lexerListed is Q11's exclusion: the paths on lex-unmapped-known.txt and
// lexer-defects.txt, and no others.
func lexerListed() (map[string]bool, error) {
	out := map[string]bool{}
	for _, f := range []string{knownFile, defectsFile} {
		text, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		maps.Copy(out, listedPaths(string(text)))
	}
	return out, nil
}

// labelVerdicts reads perl's verdicts from the committed label files in dir
// (offline/label.sh's in-tree.txt, t1.txt and perlgit.txt), by corpus path.
func labelVerdicts(dir string) (func(path string) *perlVerdict, error) {
	out := map[string]*perlVerdict{}
	for name, prefix := range map[string]string{"in-tree.txt": "", "t1.txt": "T1/", "perlgit.txt": "perlgit/"} {
		lf, err := chart.ReadLabels(filepath.Join(dir, name))
		if err != nil {
			return nil, err
		}
		for _, l := range lf.Labels {
			out[prefix+l.Path] = &perlVerdict{Refused: l.Refused(), Category: l.Category}
		}
	}
	return func(path string) *perlVerdict { return out[path] }, nil
}

// realInputs are chartInputs with the committed lexer lists and perl labels.
func realInputs(tab *grammar.Tables, srcs map[string][]byte) (verdictInputs, error) {
	excluded, err := lexerListed()
	if err != nil {
		return verdictInputs{}, err
	}
	perl, err := labelVerdicts(filepath.Join(testdata, "labels"))
	if err != nil {
		return verdictInputs{}, err
	}
	return chartInputs(tab, srcs, excluded, perl, realDirs), nil
}

// realDirs is where a corpus key's imports are searched: its corpus's invocation @INC (corpusRoots) from the file's
// working directory (workingDir). T1 files are named T1/<name> and live in the T1 directory; perl.git's are named
// perlgit/<path under t/>; every other path is in-tree and real. The oracle's corpora search the same, and
// TestVerdictsSearchOraclesDirs holds the two to it.
func realDirs(path string) load.INC {
	corpus := "in-tree"
	if strings.HasPrefix(path, "T1/") {
		corpus = "T1"
	} else if strings.HasPrefix(path, "perlgit/") {
		corpus = "perl.git"
	}
	inc, _ := corpusRoots(corpus) // every key names one of the three corpora corpusRoots knows
	inc.Cwd = workingDir(path)
	return inc
}

// workingDir is the directory perl compiled a corpus file from when its facts were taken (oracle-facts.sh), which a
// ./ or ../ path and a relative @INC entry resolve against: perl.git's t/, the T1 checkout's top, and the repository
// root, this process's, for in-tree files. path is a corpus key or a real path.
func workingDir(path string) string {
	within := func(dir string) bool {
		rel, err := filepath.Rel(dir, path)
		return err == nil && filepath.IsAbs(path) == filepath.IsAbs(dir) && filepath.IsLocal(rel)
	}
	switch t := filepath.Join(perl5Root(), "t"); {
	case strings.HasPrefix(path, "perlgit/") || within(t):
		return t
	case strings.HasPrefix(path, "T1/") || within(t1Dir()):
		// the checkout's top, where .git is
		for d := filepath.Clean(t1Dir()); ; d = filepath.Dir(d) {
			if _, err := os.Stat(filepath.Join(d, ".git")); err == nil {
				return d
			}
			if filepath.Dir(d) == d {
				return t1Dir()
			}
		}
	}
	return ""
}

// corpusRoots is the @INC the perl invocation that recorded corpus's labels and oracle facts (offline/label.sh,
// offline/oracle-facts.sh) gave perl before the file added to it, in perl's order, as load.INC holds it; its working
// directory is workingDir's. That perl is the pinned perl 5.45.0 at 94e50866, a -DDEBUGGING build
// (/opt/perl-94e50866-debug/bin/perl), run under an environment of PATH, TMPDIR and PERL5LIB only for the facts and
// of PATH and PERL5LIB only (env -i) for the labels, and passed no -I of the corpus's (the oracle's own -I of a scratch
// directory holding only ParseOracleQuietBackend is the harness's, and no corpus file names that module). In-tree
// files ran with PERL5LIB=internal/chart/testdata/guacamole/stubs, against the repository root they ran from; T1 and
// perl.git t/ with PERL5LIB empty. No corpus file carries a -T shebang, which would drop PERL5LIB. Last comes that
// perl's default, its built-in directories (on the same commit's build installed at /opt/perl-debug-94e50866, perl -e
// 'print "@INC"' prints its lib/site_perl/5.45.0/x86_64-linux, lib/site_perl/5.45.0, lib/5.45.0/x86_64-linux and
// lib/5.45.0), which the loader does not know: no perl is resolved
// (perigrin: "We shouldn't depend on Perl being installed … but should replicate it's behavior"), so Default is empty
// and Known false. Neither a file's own directory nor a project lib is a root, since the invocation passed neither. A
// corpus whose invocation is not known here is an error naming it, never a guess.
func corpusRoots(corpus string) (load.INC, error) {
	switch corpus {
	case "in-tree":
		return load.INC{PERL5LIB: []string{filepath.Join(testdata, "guacamole", "stubs")}}, nil
	case "T1", "perl.git":
		return load.INC{}, nil
	}
	return load.INC{}, fmt.Errorf("corpus %s: the perl invocation that recorded its oracle facts is not known, so neither is its @INC", corpus)
}

// ownDir is realDirs for a path that is real: its own directory alone, as -I.
func ownDir(path string) load.INC { return load.INC{Include: []string{filepath.Dir(path)}} }

// chartInputs are the real sides over srcs. The chart's verdict is the whole
// pipeline, forest.Parse under the file's own scope (chartScope, on the @INC
// dirs(path) gives), built once per file; its counts are recognition's, chart/lex,
// forest.Narrow under that scope, then a fresh recognizer. perl is the committed labels.
func chartInputs(tab *grammar.Tables, srcs map[string][]byte, excluded map[string]bool, perl func(string) *perlVerdict, dirs func(string) load.INC) verdictInputs {
	scopes := make(map[string]forest.Scope)
	scope := func(path string) forest.Scope {
		sc, ok := scopes[path]
		if !ok {
			sc, _ = chartScope(srcs[path], dirs(path))
			scopes[path] = sc
		}
		return sc
	}
	return verdictInputs{
		Chart: func(path string) (chartResult, error) {
			s, _ := lex.Lex(srcs[path], tab.Tokens, scope(path).Hints...) // an unmapped token has the empty set, which refuses
			var r chartResult
			for _, t := range s.Tokens {
				if t.TerminalSet != 0 { // the empty set is a token the table cannot map
					r.Tokens++
					r.Terminals += len(tab.TerminalSets[t.TerminalSet])
				}
			}
			// Terminals above stays the un-narrowed tokens' committed sets; recognition is production's, on the lattice
			// narrowed under the file's scope, whose narrowed ids never index tab.TerminalSets.
			c, err := recognize.Recognize(recognize.New(tab, recognize.Options{}), forest.Narrow(tab, s, srcs[path], scope(path)))
			if err != nil {
				return r, err
			}
			r.Recognized = c.Accepted()
			for _, set := range c.Sets[1:] {
				r.Items += len(set.Items())
			}
			// Node 0 is a set of its own in a fresh recognizer, never a hit.
			r.Hits, r.Positions = c.Reuse()
			r.Positions--
			if r.Recognized {
				f, ref := forest.Parse(tab, srcs[path], scope(path))
				if !pipelineReason[ref.Reason] {
					return r, fmt.Errorf("the pipeline: %s", ref.Reason)
				}
				r.Accepted = ref.Reason == ""
				if r.Accepted {
					r.Statements, r.Collapsed, r.Total = f.Readings.Statements, f.Readings.Collapsed, f.Readings.Total
				}
			}
			return r, nil
		},
		Perl:     perl,
		Scope:    scope,
		Excluded: excluded,
	}
}

// pipelineReason is forest.Parse's verdicts: accepted (""), or refused for
// one of its reasons. Any other reason is an error inside it.
var pipelineReason = map[string]bool{"": true, "lex-unmapped": true, "grammar": true, "precedence": true, "scope": true}
