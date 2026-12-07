// ABOUTME: The §5.2 differential: the chart's .tpm fact reader against readDeclaration over all 55 shipped files.
// ABOUTME: Every field of moduleFacts a declaration fills; every difference listed in testdata/tpm-differences.txt and ruled.

package parse_test

import (
	"bufio"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/tpm"
	"tamarou.com/pvm/internal/parse"
	"tamarou.com/pvm/internal/types"
)

// differencesFile lists every difference the differential finds, one per line: the file, the fact, readDeclaration's
// value, the chart's, and perigrin's ruling, tab-separated. A fixed difference leaves the file.
const differencesFile = "testdata/tpm-differences.txt"

// xsLoaderFiles are the shipped files readDeclaration marks loadsXS, for a sub they declare named as a call that
// loads C.
var xsLoaderFiles = map[string]bool{"DynaLoader.tpm": true, "XSLoader.tpm": true}

// factFields are the fields compared, each a key prefix of factsOf's keys.
var factFields = []string{"signature", "proto", "variable", "export", "default", "tag", "operator", "relation", "syntax", "declared", "error", "warning"}

// differentialRun is one run of the differential: its differences, without dispositions, how many files it compared,
// and how many facts of each field each side holds across them.
type differentialRun struct {
	differences []string
	files       int
	rd, chart   map[string]int
}

func runDifferential(t *testing.T) differentialRun {
	t.Helper()
	run := differentialRun{rd: map[string]int{}, chart: map[string]int{}}
	err := filepath.WalkDir("declarations", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(p) != ".tpm" {
			return err
		}
		src, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		file := filepath.ToSlash(strings.TrimPrefix(p, "declarations"+string(filepath.Separator)))
		rd := parse.ReadDeclarationFacts(src)
		// The fields outside K7's list, which a .tpm does not state: checked here rather than assumed. loadsXS is set
		// on the two files that declare a sub named bootstrap or bootstrap_inherit, which readModule's readDynamic
		// reads as a call that loads C. No import reads it there: importsFrom consults it only for an exported name
		// with no prototype, and every name those files export is a sub with one. The chart states no such fact.
		if len(rd.Packages)+len(rd.Globs) > 0 || rd.Opaque || rd.Dynamic || rd.Builder || rd.LoadsXS != xsLoaderFiles[file] {
			t.Errorf("%s: readDeclaration fills a field outside K7's: packages %v, globs %v, opaque %v, dynamic %v, builder %v, loadsXS %v",
				file, rd.Packages, rd.Globs, rd.Opaque, rd.Dynamic, rd.Builder, rd.LoadsXS)
		}
		chart, err := tpm.ReadFacts(src)
		if err != nil {
			run.differences = append(run.differences, fmt.Sprintf("%s\tfile\trd: read\tchart: refused: %v", file, err))
			return nil
		}
		run.files++
		want := rdFacts(rd)
		got := chartFacts(chart)
		for _, key := range slices.Sorted(maps.Keys(want)) {
			run.rd[field(key)]++
		}
		for _, key := range slices.Sorted(maps.Keys(got)) {
			run.chart[field(key)]++
		}
		for _, key := range slices.Sorted(maps.Keys(union(want, got))) {
			w, inRD := want[key]
			g, inChart := got[key]
			if inRD != inChart || w != g {
				run.differences = append(run.differences, fmt.Sprintf("%s\t%s\trd: %s\tchart: %s", file, key, present(w, inRD), present(g, inChart)))
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return run
}

func field(key string) string { f, _, _ := strings.Cut(key, " "); return f }

func present(v string, ok bool) string {
	if !ok {
		return "(none)"
	}
	return v
}

func union(a, b map[string]string) map[string]string {
	out := maps.Clone(a)
	maps.Copy(out, b)
	return out
}

func sig(s types.Signature) string {
	var params []string
	for _, p := range s.Params {
		params = append(params, fmt.Sprintf("%+v", p))
	}
	invocant := ""
	if s.Invocant != nil {
		invocant = fmt.Sprintf("%+v: ", *s.Invocant)
	}
	return fmt.Sprintf("(%s%s) %v[%v] unary=%v listop=%v", invocant, strings.Join(params, ", "), s.Returns, s.ReturnElement, s.Unary, s.ListOp)
}

func operator(class string, multi bool, tighter, looser, equiv []string, assoc string, s types.Signature) string {
	return fmt.Sprintf("class=%s multi=%v tighter=%v looser=%v equiv=%v assoc=%s %s", class, multi, tighter, looser, equiv, assoc, sig(s))
}

// facts is one side's facts by key, `signature NAME`, `operator SPELLING FIXITY #N`, `tag TAG NAME`, …, each to its
// value. Lists compare as sets of keys, signatures and operators keep their candidates' order.
type facts map[string]string

func (f facts) signatures(sigs map[string][]types.Signature) {
	for name, cands := range sigs {
		var out []string
		for _, s := range cands {
			out = append(out, sig(s))
		}
		f["signature "+name] = strings.Join(out, " | ")
	}
}

func (f facts) names(kind string, names []string) {
	for _, n := range names {
		f[kind+" "+n] = kind
	}
}

func (f facts) rest(protos map[string]string, variables map[string]types.Param, exports, defaults []string, tags map[string][]string, errs, warns []string) {
	for name, p := range protos {
		f["proto "+name] = p
	}
	for name, v := range variables {
		f["variable "+name] = fmt.Sprintf("%+v", v)
	}
	f.names("export", exports)
	f.names("default", defaults)
	for tag, names := range tags {
		for _, n := range names {
			f["tag "+tag+" "+n] = "tag"
		}
	}
	f.names("error", errs)
	f.names("warning", warns)
}

// op records an operator or relation under its spelling and fixity, numbered among that pair's candidates.
func (f facts) op(kind, name, fixity, value string) {
	for n := 0; ; n++ {
		key := fmt.Sprintf("%s %s %s #%d", kind, name, fixity, n)
		if _, taken := f[key]; !taken {
			f[key] = value
			return
		}
	}
}

func rdFacts(rd parse.DeclarationFacts) facts {
	f := facts{}
	f.signatures(rd.Signatures)
	f.rest(rd.Protos, rd.Variables, rd.Exports, rd.Defaults, rd.Tags, rd.Errors, rd.Warnings)
	for _, op := range rd.Operators {
		f.op("operator", op.Name, op.Fixity, operator(op.Class, op.Multi, op.Tighter, op.Looser, op.Equiv, op.Assoc, op.Sig))
	}
	for _, op := range rd.Relations {
		f.op("relation", op.Name, op.Fixity, operator(op.Class, op.Multi, op.Tighter, op.Looser, op.Equiv, op.Assoc, op.Sig))
	}
	for name, s := range rd.Syntax {
		f["syntax "+name] = fmt.Sprintf("%+v", tpm.Syntax{Prefix: s.Prefix, Statement: s.Statement, Pieces: s.Pieces})
	}
	f["declared"] = fmt.Sprint(rd.Declared)
	return f
}

// chartFacts are the chart's facts for a file, its packages' together: readDeclaration keys nothing by package, and
// every shipped file declares one. A file declaring more is a difference, at the package key.
func chartFacts(c *tpm.Facts) facts {
	f := facts{}
	text := func(errs []error) []string {
		var out []string
		for _, err := range errs {
			out = append(out, err.Error())
		}
		return out
	}
	f.rest(nil, nil, nil, nil, nil, text(c.Errors), text(c.Warnings))
	if len(c.Packages) > 1 {
		f["package"] = strings.Join(slices.Sorted(maps.Keys(c.Packages)), ", ")
	}
	for _, p := range c.Packages {
		f.signatures(p.Signatures)
		f.rest(p.Protos, p.Variables, p.Exports, p.Defaults, p.Tags, nil, nil)
		for _, op := range p.Operators {
			f.op("operator", op.Name, op.Fixity, operator(op.Class, op.Multi, op.Tighter, op.Looser, op.Equiv, op.Assoc, op.Sig))
		}
		for _, op := range p.Relations {
			f.op("relation", op.Name, op.Fixity, operator(op.Class, op.Multi, op.Tighter, op.Looser, op.Equiv, op.Assoc, op.Sig))
		}
		for name, s := range p.Syntax {
			f["syntax "+name] = fmt.Sprintf("%+v", s)
		}
	}
	// A tpm.Facts is a declaration file's by construction: readDeclaration's declared.
	f["declared"] = "true"
	return f
}

// listed is the differences file's entries: each line's difference, and its disposition.
func listed(t *testing.T) map[string]string {
	t.Helper()
	file, err := os.Open(differencesFile)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	out := map[string]string{}
	sc := bufio.NewScanner(file)
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		line := sc.Text()
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		i := strings.LastIndex(line, "\t")
		if i < 0 {
			t.Fatalf("%s: %q has no disposition", differencesFile, line)
		}
		out[line[:i]] = line[i+1:]
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// TestTPMDifferentialAgainstReadDeclaration: decision §5.2 and K7. Over all 55 shipped .tpm files the chart's fact
// reader (internal/chart/tpm) yields readDeclaration's facts in every field a declaration fills, every difference is
// listed in testdata/tpm-differences.txt, and each listed one carries perigrin's ruling, quoted.
func TestTPMDifferentialAgainstReadDeclaration(t *testing.T) {
	run := runDifferential(t)
	list := listed(t)
	for _, d := range run.differences {
		switch disposition, ok := list[d]; {
		case !ok:
			t.Errorf("unlisted difference: %s", d)
		case !strings.HasPrefix(disposition, `ruled: "`):
			t.Errorf("difference %s is %q; a listed difference is ruled, quoting perigrin, and a fixed one leaves the list", d, disposition)
		}
	}
}

// TestTPMDifferencesListHasNoStaleEntries: a difference the list holds that the run no longer produces fails, so the
// list cannot go stale.
func TestTPMDifferencesListHasNoStaleEntries(t *testing.T) {
	run := runDifferential(t)
	for d := range listed(t) {
		if !slices.Contains(run.differences, d) {
			t.Errorf("stale: %s is listed, and the run no longer produces it", d)
		}
	}
}

// TestTPMDifferentialBothSidesNonEmpty: the differential cannot pass on two empty sides. Over the shipped files each
// fact field holds facts on readDeclaration's side and on the chart's, and at least 55 files were compared. Errors and
// warnings are compared, but every shipped file reads cleanly, so they are empty on both sides by RD's own contract.
func TestTPMDifferentialBothSidesNonEmpty(t *testing.T) {
	run := runDifferential(t)
	if run.files < 55 {
		t.Errorf("%d files compared, want all 55 shipped", run.files)
	}
	for _, f := range factFields {
		if f == "error" || f == "warning" {
			continue
		}
		if run.rd[f] == 0 || run.chart[f] == 0 {
			t.Errorf("field %s: %d facts on readDeclaration's side, %d on the chart's; want both non-empty", f, run.rd[f], run.chart[f])
		}
	}
}
