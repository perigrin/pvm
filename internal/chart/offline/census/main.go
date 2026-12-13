// ABOUTME: The branch-point census: counts the branch points over T1, perl.git t/ and chalk, asks perl 5.42.0 the
// ABOUTME: declaration in force at each, times recognition linear against branched, and writes testdata/branching/.

package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"tamarou.com/pvm/internal/chart"
	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/chart/recognize"
	"tamarou.com/pvm/internal/lexer"
	"tamarou.com/pvm/internal/parseoracle"
)

func main() {
	perl := flag.String("perl", "/opt/perl-5.42.0/bin/perl", "perl 5.42.0, asked the declaration in force at each point")
	out := flag.String("out", "internal/chart/testdata/branching", "where census.txt and points/ are written")
	runs := flag.Int("runs", 7, "timed runs of each lattice set, interleaved; the median is kept")
	flag.Parse()
	if err := run(*perl, *out, *runs); err != nil {
		fmt.Fprintln(os.Stderr, "census:", err)
		os.Exit(1)
	}
}

func run(perl, out string, runs int) error {
	if v, err := exec.Command(perl, "-e", "print $^V").Output(); err != nil || string(v) != "v5.42.0" {
		return fmt.Errorf("%s is not perl 5.42.0 (%q, %v)", perl, v, err)
	}
	corpora, err := chart.BranchCorpora()
	if err != nil {
		return err
	}
	if err := chalkAtRecord(corpora[2].Root); err != nil {
		return err
	}
	tab, err := recognize.Embedded()
	if err != nil {
		return err
	}
	census := []string{
		"# The branch-point census over T1, perl.git t/ and chalk; go run ./internal/chart/offline/census writes it.",
		"# Lines from corpus to rejoin-verified are the lexer's and TestBranchCensusRecord recomputes them; perl, linear,",
		"# cost and load lines are the tool's: perl 5.42.0's declaration at each point, and recognition timed linear against branched.",
	}
	var all []chart.BranchFile
	if err := os.MkdirAll(filepath.Join(out, "points"), 0o755); err != nil {
		return err
	}
	type job struct {
		corpus, name string
		points       int
		lin, br      *lex.Lattice[lex.None]
	}
	var jobs []job
	for _, c := range corpora {
		var files []chart.BranchFile
		for _, name := range c.Files {
			src, err := os.ReadFile(filepath.Join(c.Root, name))
			if err != nil {
				return err
			}
			f := chart.CensusFile(name, src)
			files = append(files, f)
			narrow := func(s *lex.Stream) *lex.Lattice[lex.None] { return forest.Narrow(tab, s, src, forest.Scope{}) }
			lin, br := chart.BranchLattice(tab, narrow, src, f)
			jobs = append(jobs, job{c.Name, name, len(f.Points), lin, br})
		}
		all = append(all, files...)
		census = append(census, chart.CensusLines(c.Name, files)...)
		readings, err := askPerl(perl, c, files)
		if err != nil {
			return err
		}
		lines := []string{"# " + c.Name + ": " + strings.Join(chart.PointHeader, "\t") + "\tperl-decl\tperl\tlinear-as-perl"}
		count := map[string]int{}
		for _, f := range files {
			for _, p := range f.Points {
				a := readings[key{f.Name, p.Byte}]
				decl, r, asPerl := "-", "not-reached", "unknown"
				if a.reached {
					decl, r, asPerl = a.decl, chart.ReadingName(a.reading), chart.LinearAs(f, p, a.reading)
				}
				count["perl "+r]++
				count["linear "+asPerl]++
				lines = append(lines, strings.Join(append(chart.PointColumns(f, p), decl, r, asPerl), "\t"))
			}
		}
		if err := os.WriteFile(filepath.Join(out, "points", c.Name+".txt"), []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
			return err
		}
		census = append(census,
			fmt.Sprintf("perl %s operator %d term %d block %d not-reached %d", c.Name,
				count["perl operator"], count["perl term"], count["perl block"], count["perl not-reached"]),
			fmt.Sprintf("linear %s as-perl %d otherwise %d unknown %d", c.Name,
				count["linear yes"], count["linear no"], count["linear unknown"]))
	}
	census = append(census, chart.AggregateRate(all))

	// Cost: recognition of each set's linear lattices against its branched ones, interleaved, median of runs.
	r := recognize.New(tab, recognize.Options{})
	load := func() string {
		b, _ := exec.Command("uptime").Output()
		return strings.TrimSpace(string(b))
	}
	census = append(census, "load before-cost "+load())
	timeSet := func(ks []int) (time.Duration, time.Duration) {
		var tl, tb []time.Duration
		for range runs + 1 { // the first run of each warms the recognizer and is dropped
			for _, br := range []bool{false, true} {
				st := time.Now()
				for _, k := range ks {
					l := jobs[k].lin
					if br {
						l = jobs[k].br
					}
					if _, err := recognize.Recognize(r, l); err != nil {
						panic(fmt.Sprintf("%s: %v", jobs[k].name, err))
					}
				}
				d := time.Since(st)
				if br {
					tb = append(tb, d)
				} else {
					tl = append(tl, d)
				}
			}
		}
		tl, tb = tl[1:], tb[1:]
		slices.Sort(tl)
		slices.Sort(tb)
		return tl[len(tl)/2], tb[len(tb)/2]
	}
	costLine := func(label string, ks []int) string {
		points := 0
		for _, k := range ks {
			points += jobs[k].points
		}
		l, b := timeSet(ks)
		return fmt.Sprintf("%s files %d points %d linear %s branched %s ratio %.3f", label, len(ks), points, l, b,
			float64(b)/float64(l))
	}
	for _, c := range corpora {
		var ks, forked []int
		for k, j := range jobs {
			if j.corpus == c.Name {
				ks = append(ks, k)
				if j.points > 0 {
					forked = append(forked, k)
				}
			}
		}
		census = append(census, costLine("cost "+c.Name+" aggregate", ks))
		if len(forked) > 0 {
			census = append(census, costLine("cost "+c.Name+" forked-files", forked))
		}
		for _, k := range forked {
			census = append(census, costLine("cost-file "+c.Name+" "+jobs[k].name, []int{k}))
		}
	}
	census = append(census, "load after-cost "+load())
	return os.WriteFile(filepath.Join(out, "census.txt"), []byte(strings.Join(census, "\n")+"\n"), 0o644)
}

// chalkAtRecord refuses a chalk checkout not at the commit testdata/m1a/g7-module.txt records.
func chalkAtRecord(dir string) error {
	rec, err := os.ReadFile("internal/chart/testdata/m1a/g7-module.txt")
	if err != nil {
		return err
	}
	var want string
	for _, l := range strings.Split(string(rec), "\n") {
		if s, ok := strings.CutPrefix(l, "chalk-commit: "); ok {
			want = strings.Fields(s)[0]
		}
	}
	head, err := exec.Command("git", "-C", dir, "rev-parse", "HEAD").Output()
	if err != nil || want == "" || !strings.HasPrefix(string(head), want) {
		return fmt.Errorf("chalk at %s is at %q, the record says %q (%v)", dir, strings.TrimSpace(string(head)), want, err)
	}
	return nil
}

type key struct {
	file string
	at   int
}

type answer struct {
	decl    string
	reading lexer.Reading
	reached bool
}

// askPerl runs perl 5.42.0 over each file with points, a BEGIN block inserted at the start of each point's
// statement that reports whether a sub is declared under the word there, its prototype, and whether the
// indirect feature is on; it returns perl's reading at each point. A point whose BEGIN perl never reached
// (the file dies before it, or the insertion broke it) reads not-reached.
func askPerl(perl string, c chart.BranchCorpus, files []chart.BranchFile) (map[key]answer, error) {
	tmp, err := os.MkdirTemp("", "census")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)
	// perl.git's t/test.pl clears @INC for ../lib, so its files compile in
	// the shim label.sh uses: a copy of t/ beside perl 5.42.0's library.
	// T1's files compile from the PerlOnJava root, as label.sh runs them.
	dir, at := c.Root, func(name string) string { return filepath.Join(tmp, filepath.Base(name)) }
	switch c.Name {
	case "perlgit":
		tree := filepath.Dir(c.Root)
		rev, err := exec.Command("git", "-C", tree, "rev-parse", "HEAD").Output()
		if err != nil {
			return nil, fmt.Errorf("perl.git tree %s: %w", tree, err)
		}
		shim := filepath.Join(tmp, "shim")
		if err := parseoracle.BuildShim(perl, tree, shim, strings.TrimSpace(string(rev))); err != nil {
			return nil, err
		}
		dir = filepath.Join(shim, "t")
		at = func(name string) string { return filepath.Join(dir, name) }
	case "t1":
		dir = filepath.Clean(filepath.Join(c.Root, "../../../.."))
	}
	out := map[key]answer{}
	for _, f := range files {
		if len(f.Points) == 0 {
			continue
		}
		src, err := os.ReadFile(filepath.Join(c.Root, f.Name))
		if err != nil {
			return nil, err
		}
		file := at(f.Name)
		if err := os.WriteFile(file, probed(src, f.Points), 0o644); err != nil {
			return nil, err
		}
		log := filepath.Join(tmp, "probe")
		os.Remove(log)
		lib := ""
		if c.Name == "chalk" {
			lib = filepath.Join(c.Root, "lib")
		}
		cmd := exec.Command("timeout", "60", perl, "-c", file)
		cmd.Dir = dir
		cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "PERL5LIB=" + lib, "PVM_CENSUS_PROBE=" + log}
		cmd.Run() // a file perl refuses still reports the probes it reached
		got, _ := os.ReadFile(log)
		for _, l := range strings.Split(string(got), "\n") {
			fs := strings.Fields(l)
			if len(fs) != 4 {
				continue
			}
			at, _ := strconv.Atoi(fs[0])
			for _, p := range f.Points {
				if p.Byte == at {
					out[key{f.Name, at}] = answer{"exists=" + fs[1] + ",proto=" + fs[2] + ",indirect=" + fs[3],
						chart.PerlReading(p, fs[1] == "1", fs[2], fs[3] == "1"), true}
				}
			}
		}
	}
	return out, nil
}

// probe is the one-line BEGIN block asking perl about each point's word: its byte, whether a sub of that name
// exists in the package compiling there, its prototype ("P" and the prototype, "-" for none) and the indirect
// feature. It reads every name as a string, so it declares nothing perl did not.
// probed is src with a probe at the start of each statement holding a point.
func probed(src []byte, points []chart.BranchPoint) []byte {
	byStmt := map[int][]chart.BranchPoint{}
	var stmts []int
	for _, p := range points {
		if byStmt[p.Stmt] == nil {
			stmts = append(stmts, p.Stmt)
		}
		byStmt[p.Stmt] = append(byStmt[p.Stmt], p)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(stmts)))
	out := slices.Clone(src)
	for _, s := range stmts {
		out = slices.Insert(out, s, []byte(probe(byStmt[s]))...)
	}
	return out
}

func probe(ps []chart.BranchPoint) string {
	var ws []string
	for _, p := range ps {
		w := strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(p.Word)
		ws = append(ws, fmt.Sprintf("[%d,'%s']", p.Byte, w))
	}
	return `BEGIN{no strict;no warnings;my$P=__PACKAGE__;my$I=eval{require feature;feature::feature_enabled("indirect",0)}?1:0;` +
		`open(my$F,">>",$ENV{PVM_CENSUS_PROBE})or die;for([` + strings.Join(ws, ",") + `]){for(@$_){my($b,$w)=@$_;` +
		`my$n=$w=~/::|'/?$w:"${P}::$w";$n=~s/^::/main::/;my$p=prototype($n);` +
		`print$F "$b ",(exists&{$n}?1:0)," ",(defined$p?"P$p":"-")," $I\n"}}close$F}`
}
