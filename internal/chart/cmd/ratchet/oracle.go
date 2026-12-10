// ABOUTME: The oracle grading measure (spec §9.4): the chart and recursive descent graded per site against perl's committed facts.
// ABOUTME: In-process, one recursive descent parse per file feeding both sides; summed into the oracle-* keys.

package main

import (
	"cmp"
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
	"tamarou.com/pvm/internal/chart/recognize"
	"tamarou.com/pvm/internal/parse"
	"tamarou.com/pvm/internal/parseoracle"
)

// oracleCorpus is one committed facts file: its name in the split, the file, where each key's source sits, and the
// directories recursive descent searches after the file's own.
type oracleCorpus struct {
	name  string
	facts string
	path  func(key string) string
	roots []string
}

// oracleSubject answers parseoracle's subject contract for one file, given recursive descent's resolved tree of it.
type oracleSubject struct {
	name  string
	facts func(path string, src []byte, rd *parse.Node, dirs []string) parseoracle.SubjectFacts
	// refused is, for a subject that loads modules, each "module\treason" its loads refused, filled as it grades.
	refused map[string]bool
}

// oracleGrading is each subject's sites per corpus, by bucket, the same split by marker, each subject's sites not
// graded EXACT with their buckets, every module a loading subject refused, and the records whose file could not be
// read.
type oracleGrading struct {
	Sites      map[string]map[string]parseoracle.Totals
	Markers    map[string]map[string]map[parseoracle.Marker]parseoracle.Totals
	Short      map[string]map[oracleSite][]parseoracle.Bucket
	Refused    map[string]bool
	Unreadable int
}

// oracleSite is one of perl's sites: its record's key, perl's line and the marker, with the corpus and file it is
// in. Sites sharing all of them are counted together, as nothing tells them apart.
type oracleSite struct {
	Key    string
	Line   int
	Marker parseoracle.Marker
	Corpus string
	Path   string
}

// String is the site as the bar's lists name it, <key>:<line>:<marker>.
func (s oracleSite) String() string { return fmt.Sprintf("%s:%d:%s", s.Key, s.Line, s.Marker) }

// barLists are the bar's committed lists (testdata/m1a): the re-based sites and the refused modules, each as
// "module\treason".
type barLists struct {
	Rebased []rebasedEntry
	Refused map[string]bool
}

// rebasedEntry is one line of rebased-sites.txt: the site, its bucket under RD's scope and its cause (D18).
type rebasedEntry struct{ Site, Bucket, Cause string }

// readBarLists reads dir's refused-modules.txt (`<module>\t<reason>`) and rebased-sites.txt (`<site> <rd-bucket>
// <cause>`), `#` lines comments in each. A list missing, or a line malformed, is an error, never an empty list.
func readBarLists(dir string) (barLists, error) {
	lists := barLists{Refused: map[string]bool{}}
	lines := func(name string) ([]string, error) {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return nil, err
		}
		var out []string
		for _, l := range strings.Split(string(b), "\n") {
			if l != "" && !strings.HasPrefix(l, "#") {
				out = append(out, l)
			}
		}
		return out, nil
	}
	refused, err := lines("refused-modules.txt")
	if err != nil {
		return barLists{}, err
	}
	for _, l := range refused {
		if m, r, ok := strings.Cut(l, "\t"); !ok || m == "" || r == "" {
			return barLists{}, fmt.Errorf("refused-modules.txt: %q is not <module>\\t<reason>", l)
		}
		lists.Refused[l] = true
	}
	rebased, err := lines("rebased-sites.txt")
	if err != nil {
		return barLists{}, err
	}
	for _, l := range rebased {
		f := strings.Fields(l)
		if len(f) < 3 || !slices.Contains([]string{"exact", "wider", "wrong", "no-answer"}, f[1]) {
			return barLists{}, fmt.Errorf("rebased-sites.txt: %q is not <site> <rd-bucket> <cause>", l)
		}
		lists.Rebased = append(lists.Rebased, rebasedEntry{f[0], f[1], strings.Join(f[2:], " ")})
	}
	return lists, nil
}

// checkRebased holds a re-based site to §3's one cause, from the tree: "run-time require at line N", where src's
// forest holds a run-time require at line N (runtimeRequireLines) at or before the site's line.
func checkRebased(e rebasedEntry, src []byte) error {
	i := strings.LastIndexByte(e.Site, ':')
	j := strings.LastIndexByte(e.Site[:max(i, 0)], ':')
	site, err := strconv.Atoi(e.Site[j+1 : max(i, j+1)])
	if i < 0 || j < 0 || err != nil {
		return fmt.Errorf("%s: not <key>:<line>:<marker>", e.Site)
	}
	var n int
	if _, err := fmt.Sscanf(e.Cause, "run-time require at line %d", &n); err != nil || e.Cause != fmt.Sprintf("run-time require at line %d", n) {
		return fmt.Errorf("%s: cause %q is not a run-time require (§3)", e.Site, e.Cause)
	}
	if n > site || !slices.Contains(runtimeRequireLines(src), n) {
		return fmt.Errorf("%s: the file holds no run-time require at line %d, at or before the site", e.Site, n)
	}
	return nil
}

// oracleCorpora are the committed facts (testdata/oracle) over the files they were taken from, each searched as
// oracle-facts.sh ran perl: in-tree with Guacamole's stubs, T1 from its own directory, perl.git t/ as
// internal/parse/cmd/subject resolves it, from t/, its parent and lib/.
func oracleCorpora() []oracleCorpus {
	dir := filepath.Join(testdata, "oracle")
	perl5 := cmp.Or(os.Getenv("PERL5_CORPUS"), "/opt/corpora/perl5")
	under := func(root, prefix string) func(string) string {
		return func(k string) string { return filepath.Join(root, strings.TrimPrefix(k, prefix)) }
	}
	return []oracleCorpus{
		{"in-tree", filepath.Join(dir, "in-tree.txt"), under("", ""), []string{filepath.Join(testdata, "guacamole", "stubs")}},
		{"T1", filepath.Join(dir, "t1.txt"), under(t1Dir(), "T1/"), nil},
		{"perl.git", filepath.Join(dir, "perlgit.txt"), under(filepath.Join(perl5, "t"), "perlgit/"),
			[]string{filepath.Join(perl5, "t"), perl5, filepath.Join(perl5, "lib")}},
	}
}

// defaultSubjects are the chart under the scope recursive descent's tree resolves, the chart under its own scope
// (the loader's over the file, searching dirs; M1a D4, D6), and recursive descent itself, answering as
// internal/parse/cmd/subject does.
func defaultSubjects(tab *grammar.Tables) []oracleSubject {
	refused := map[string]bool{}
	return []oracleSubject{
		{name: "chart", facts: func(path string, src []byte, rd *parse.Node, _ []string) parseoracle.SubjectFacts {
			return forest.SubjectFacts(tab, src, path, rdScope(tab, src, rd))
		}},
		{name: "chart-ownscope", refused: refused, facts: func(path string, src []byte, _ *parse.Node, dirs []string) parseoracle.SubjectFacts {
			res := load.Load(src, dirs...)
			for _, r := range res.Refused {
				refused[r.Module+"\t"+r.Reason] = true
			}
			return forest.SubjectFacts(tab, src, path, ownScope(res))
		}},
		{name: "rd", facts: func(path string, src []byte, rd *parse.Node, _ []string) parseoracle.SubjectFacts {
			return rdFacts(path, src, rd)
		}},
	}
}

// ownScope is the chart's own scope from the loader's result: each declaration and library operator from its
// position, in its package, as load gives them.
func ownScope(res *load.Result) forest.Scope {
	var sc forest.Scope
	for _, d := range res.Decls {
		sc.Imports = append(sc.Imports, forest.Import{Name: d.Name, Prototype: d.Prototype, PrototypeKnown: d.PrototypeKnown,
			Lexical: d.Lexical, Pos: d.Pos, Package: d.Package})
	}
	for _, op := range res.Operators {
		sc.LibraryOperators = append(sc.LibraryOperators, forest.LibraryOperator{Name: op.Name, Level: op.Level, Pos: op.Pos})
	}
	return sc
}

// rdScope is recursive descent's scope facts over root, src's tree, in forest.Scope's types, as RD's scope is: its
// imports file-wide (rdImports) and its library operators from the end of the statement bringing each in
// (rdOperators).
func rdScope(tab *grammar.Tables, src []byte, root *parse.Node) forest.Scope {
	return forest.Scope{Imports: rdImports(parse.Imports(root)), LibraryOperators: rdOperators(tab, src, root)}
}

// rdImports are parse.Imports' entries in forest.Import, file-wide: each at position 0, keyed by name as RD keys it
// (package ""), in name order.
func rdImports(imports map[string]parse.Import) []forest.Import {
	var out []forest.Import
	for _, name := range slices.Sorted(maps.Keys(imports)) {
		im := imports[name]
		out = append(out, forest.Import{Name: name, Prototype: im.Prototype, PrototypeKnown: im.PrototypeKnown, Local: im.Local})
	}
	return out
}

// rdOperators are parse.LibraryOperators' entries in forest.LibraryOperator: each from the end of the statement that
// starts at its From (forest.StatementEnd: BEGIN imports it at the use's ;, or a BEGIN block's }), placed by RD's
// binding powers against those of grammar.PlugopAnchors. RD's tree is not read for the end: where RD recovers from an
// error its statement node ends early (`use My::Ops (1 plus 2);`).
func rdOperators(tab *grammar.Tables, src []byte, root *parse.Node) []forest.LibraryOperator {
	ops := parse.LibraryOperators(root)
	if len(ops) == 0 {
		return nil
	}
	anchors := map[string]int{}
	for _, a := range grammar.PlugopAnchors() {
		if info, ok := parse.InfixInfo(a); ok {
			anchors[a] = info.BP
		}
	}
	var out []forest.LibraryOperator
	for _, op := range ops {
		out = append(out, forest.LibraryOperator{Name: op.Name, Pos: forest.StatementEnd(tab, src, op.From),
			Level: grammar.LibraryLevel{Class: op.Class, Level: op.Info.BP, Anchors: anchors}})
	}
	return out
}

// rdFacts is internal/parse/cmd/subject's answer, in-process: OK, every import's known prototype, and parse.Sites
// renumbered by parse.PerlLines, dropping a site a #line directive moved into another file.
func rdFacts(path string, src []byte, rd *parse.Node) parseoracle.SubjectFacts {
	facts := parseoracle.SubjectFacts{OK: true, Prototypes: map[string]string{}, CallSites: []parseoracle.SubjectCallSite{}}
	for name, imp := range parse.Imports(rd) {
		if imp.PrototypeKnown && imp.Prototype != "" {
			facts.Prototypes[name] = strings.TrimSuffix(strings.TrimPrefix(imp.Prototype, "("), ")")
		}
	}
	line, own := parse.PerlLines(src, path)
	for _, s := range parse.Sites(rd, src) {
		end := max(s.EndLine, s.Line)
		if own[s.Line] && own[end] {
			s.Line, s.EndLine = line[s.Line], line[end]
			facts.CallSites = append(facts.CallSites, s)
		}
	}
	return facts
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
		Short: map[string]map[oracleSite][]parseoracle.Bucket{}, Refused: map[string]bool{}}
	for _, s := range subjects {
		clear(s.refused)
		g.Short[s.name] = map[oracleSite][]parseoracle.Bucket{}
		g.Sites[s.name], g.Markers[s.name] = map[string]parseoracle.Totals{}, map[string]map[parseoracle.Marker]parseoracle.Totals{}
		for _, c := range corpora {
			g.Markers[s.name][c.name] = map[parseoracle.Marker]parseoracle.Totals{}
		}
	}
	session := parse.NewSession()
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
			dirs := append([]string{filepath.Dir(path)}, c.roots...)
			src, err := os.ReadFile(path)
			var rd *parse.Node
			if err != nil {
				g.Unreadable++
				fmt.Fprintf(stderr, "oracle-grade: unreadable %s: %v\n", rec.Key, err)
			} else {
				rd = session.ParseSourceFrom(path, src, c.roots...)
			}
			for _, s := range subjects {
				v := parseoracle.Verdict{Bucket: parseoracle.BucketNoAnswer, Marker: parseoracle.MarkerNone}
				if rd != nil {
					sf := s.facts(path, src, rd, dirs)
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
				if v.Bucket == parseoracle.BucketNoAnswer && v.Marker == parseoracle.MarkerNone {
					for m, lines := range rec.Facts.Sites {
						for _, l := range lines {
							site := oracleSite{rec.Key, l, m, c.name, path}
							g.Short[s.name][site] = append(g.Short[s.name][site], parseoracle.BucketNoAnswer)
						}
					}
				} else {
					for _, f := range v.Findings {
						site := oracleSite{rec.Key, f.Line, f.Marker, c.name, path}
						g.Short[s.name][site] = append(g.Short[s.name][site], f.Bucket)
					}
				}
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

// barLost are the sites the chart grades EXACT under RD's scope and not under its own, each once per site it lost,
// less one for each listed re-based site: per site, so a site gained elsewhere never offsets one lost (M1a D4).
func barLost(g oracleGrading, rebased []rebasedEntry) []oracleSite {
	rd, own := g.Short["chart"], g.Short["chart-ownscope"]
	left := map[string]int{}
	for _, e := range rebased {
		left[e.Site]++
	}
	var lost []oracleSite
	for _, s := range slices.SortedFunc(maps.Keys(own), compareSites) {
		for range len(own[s]) - len(rd[s]) {
			if left[s.String()] > 0 {
				left[s.String()]--
				continue
			}
			lost = append(lost, s)
		}
	}
	return lost
}

func compareSites(a, b oracleSite) int {
	return cmp.Or(strings.Compare(a.Key, b.Key), cmp.Compare(a.Line, b.Line), strings.Compare(string(a.Marker), string(b.Marker)))
}

// reportBar names on stderr each lost site, with the bucket its own scope gives it and its cause, and each refused
// module lists does not hold, and returns how many of each: bar-lost and refused-unlisted.
func reportBar(g oracleGrading, corpora []oracleCorpus, lists barLists, stderr io.Writer) (lost, unlisted int) {
	roots := map[string][]string{}
	for _, c := range corpora {
		roots[c.name] = c.roots
	}
	sites := barLost(g, lists.Rebased)
	for _, s := range sites {
		short := g.Short["chart-ownscope"][s]
		fmt.Fprintf(stderr, "oracle-grade: bar-lost %s rd exact ownscope %s cause %s\n", s, bucketName(short[len(short)-1]),
			lostCause(s, roots[s.Corpus]))
	}
	for _, r := range slices.Sorted(maps.Keys(g.Refused)) {
		if !lists.Refused[r] {
			unlisted++
			module, reason, _ := strings.Cut(r, "\t")
			fmt.Fprintf(stderr, "oracle-grade: refused-unlisted %s %s\n", module, reason)
		}
	}
	return len(sites), unlisted
}

// bucketName is a bucket as the oracle-grade lines name it.
func bucketName(b parseoracle.Bucket) string {
	return [...]string{parseoracle.BucketExact: "exact", parseoracle.BucketWider: "wider", parseoracle.BucketWrong: "wrong",
		parseoracle.BucketNoAnswer: "no-answer"}[b]
}

// lostCause is why the loader's scope may not give what RD's gave at site, read from the loader's result for its
// file, searching its directory and then roots: each module refused, and each import left unread, BEGIN block
// skipped or run-time require (runtimeRequireLines) at or before the site's line; "no loader gap" where there is none.
func lostCause(site oracleSite, roots []string) string {
	src, err := os.ReadFile(site.Path)
	if err != nil {
		return err.Error()
	}
	line := func(pos int) int { return 1 + strings.Count(string(src[:min(pos, len(src))]), "\n") }
	res := load.Load(src, append([]string{filepath.Dir(site.Path)}, roots...)...)
	var causes []string
	for _, r := range res.Refused {
		causes = append(causes, fmt.Sprintf("refused %s: %s", r.Module, r.Reason))
	}
	for _, u := range res.Unread {
		if l := line(u.Pos); l <= site.Line {
			causes = append(causes, strings.Join(strings.Fields(fmt.Sprintf("unread %s %s at line %d:", u.Module, u.Name, l)), " ")+" "+u.Reason)
		}
	}
	for _, sk := range res.Skipped {
		if sk.Line <= site.Line {
			causes = append(causes, fmt.Sprintf("skipped BEGIN at line %d: %s", sk.Line, sk.Reason))
		}
	}
	for _, l := range runtimeRequireLines(src) {
		if l <= site.Line {
			causes = append(causes, fmt.Sprintf("run-time require at line %d", l))
		}
	}
	if len(causes) == 0 {
		return "no loader gap"
	}
	return strings.Join(slices.Compact(causes), "; ")
}

// runtimeRequireLines are the lines where a run-time `require` starts in src, read from the chart's forest of it
// (load.Build), never a pattern (F6): a term `KW_REQUIRE ...` outside every BEGIN block, one in a sub body included,
// as perl's compiler sees nothing of either.
func runtimeRequireLines(src []byte) []int {
	b := load.Build(src)
	tab, err := recognize.Embedded()
	if b.Forest == nil || err != nil {
		return nil
	}
	fo, s := b.Forest, b.Stream
	id := func(name string) int32 {
		return int32(slices.IndexFunc(tab.Symbols, func(x grammar.TableSymbol) bool { return x.Name == name }))
	}
	term, kw, trad, sig := id("term"), int(id("KW_REQUIRE")), id("bare_statement_sub_traditional"), id("bare_statement_sub_signature")
	text := func(k int32) string {
		if int(k) >= len(s.Tokens) {
			return ""
		}
		t := s.Raw[s.Tokens[k].Index]
		return string(src[t.Start:t.End])
	}
	var begins [][2]int32
	var requires []int32
	for _, nd := range fo.Nodes {
		switch nd.Sym {
		case trad, sig:
			k := nd.From
			if text(k) == "sub" {
				k++
			}
			if text(k) == "BEGIN" {
				begins = append(begins, [2]int32{nd.From, nd.To})
			}
		case term:
			for x := nd.Alt; x != 0; x = fo.Alts[x].Next {
				if rhs := tab.Rules[fo.Alts[x].Rule].RHS; len(rhs) > 0 && rhs[0] == kw {
					requires = append(requires, nd.From)
					break
				}
			}
		}
	}
	var lines []int
	for _, k := range requires {
		if !slices.ContainsFunc(begins, func(b [2]int32) bool { return b[0] <= k && k < b[1] }) {
			lines = append(lines, 1+strings.Count(string(src[:s.Raw[s.Tokens[k].Index].Start]), "\n"))
		}
	}
	slices.Sort(lines)
	return slices.Compact(lines)
}

// measureOracle adds the oracle keys: the chart's WRONG and EXACT sites and recursive descent's EXACT ones, summed
// over every corpus, and the scope figures (M1a D4, D6): the chart-ownscope subject's EXACT sites, the bar's lost
// sites less lists' re-based ones, and the refusals lists does not hold, each named on stderr. A facts file it cannot
// read is an error, never a 0.
func measureOracle(corpora []oracleCorpus, subjects []oracleSubject, lists barLists, measured map[string]string, stderr io.Writer) error {
	g, err := gradeOracle(corpora, subjects, stderr)
	if err != nil {
		return err
	}
	var wrong, chartExact, rdExact, ownExact int
	for _, c := range corpora {
		wrong += g.Sites["chart"][c.name][parseoracle.BucketWrong]
		chartExact += g.Sites["chart"][c.name][parseoracle.BucketExact]
		rdExact += g.Sites["rd"][c.name][parseoracle.BucketExact]
		ownExact += g.Sites["chart-ownscope"][c.name][parseoracle.BucketExact]
	}
	lost, unlisted := reportBar(g, corpora, lists, stderr)
	measured["oracle-wrong"], measured["oracle-exact-chart"], measured["oracle-exact-rd"] =
		strconv.Itoa(wrong), strconv.Itoa(chartExact), strconv.Itoa(rdExact)
	measured["oracle-exact-chart-ownscope"], measured["oracle-bar-lost"], measured["loader-refused-unlisted"] =
		strconv.Itoa(ownExact), strconv.Itoa(lost), strconv.Itoa(unlisted)
	return nil
}

// barRDScope is the §3 bar bar-rdscope.txt records: the sum of its chart lines' exact counts.
func barRDScope(path string) (int, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	sum, n := 0, 0
	for _, l := range strings.Split(string(b), "\n") {
		if f := strings.Fields(l); len(f) == 11 && f[0] == "oracle-grade:" && f[1] == "chart" && f[3] == "exact" {
			v, err := strconv.Atoi(f[4])
			if err != nil {
				return 0, fmt.Errorf("%s: %q: %w", path, l, err)
			}
			sum, n = sum+v, n+1
		}
	}
	if n == 0 {
		return 0, fmt.Errorf("%s holds no chart line", path)
	}
	return sum, nil
}

// printOracle runs gradeOracle over oracleCorpora and prints, per subject and corpus, "oracle-grade: <subject>
// <corpus> exact <n> wider <n> wrong <n> no-answer <n>", the same per marker as "oracle-grade: <subject> <corpus>
// <marker> exact ...", then the unreadable records and the run time; 2 on an error.
func printOracle(g *grammar.Grammar, ref []grammar.Entry) int {
	start, corpora := time.Now(), oracleCorpora()
	lists, err := readBarLists(filepath.Join(testdata, "m1a"))
	var bar int
	if err == nil {
		bar, err = barRDScope(filepath.Join(testdata, "m1a", "bar-rdscope.txt"))
	}
	var tab *grammar.Tables
	if err == nil {
		tab, err = grammar.Generate(g, ref)
	}
	var got oracleGrading
	if err == nil {
		got, err = gradeOracle(corpora, defaultSubjects(tab), os.Stderr)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "oracle-grade: %v\n", err)
		return 2
	}
	for _, s := range []string{"chart", "chart-ownscope", "rd"} {
		for _, c := range corpora {
			t := got.Sites[s][c.name]
			fmt.Printf("oracle-grade: %s %s exact %d wider %d wrong %d no-answer %d\n", s, c.name, t[parseoracle.BucketExact],
				t[parseoracle.BucketWider], t[parseoracle.BucketWrong], t[parseoracle.BucketNoAnswer])
			for _, m := range parseoracle.Markers {
				t := got.Markers[s][c.name][m]
				fmt.Printf("oracle-grade: %s %s %s exact %d wider %d wrong %d no-answer %d\n", s, c.name, m, t[parseoracle.BucketExact],
					t[parseoracle.BucketWider], t[parseoracle.BucketWrong], t[parseoracle.BucketNoAnswer])
			}
		}
	}
	lost, unlisted := reportBar(got, corpora, lists, os.Stderr)
	fmt.Printf("oracle-grade: bar-lost %d\noracle-grade: bar-rdscope %d\noracle-grade: refused-unlisted %d\n", lost, bar, unlisted)
	fmt.Printf("oracle-grade: unreadable %d\noracle-grade: seconds %.1f\n", got.Unreadable, time.Since(start).Seconds())
	return 0
}
