// ABOUTME: Holds the chart to perl 5.42.0 on testdata's perl-verdicts.txt and module-verdicts.txt: accepted or refused, op sites, grouping.
// ABOUTME: Its known disagreements are rows with how they differ and why, and one that agrees or differs another way fails. Nothing here runs perl.

package chart

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/cst"
	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/chart/recognize"
	"tamarou.com/pvm/internal/infer"
	"tamarou.com/pvm/internal/parseoracle"
)

// TestPerlVerdicts: each row's source is read as the row says perl reads it, or differs the way its reason is given for.
func TestPerlVerdicts(t *testing.T) { holdVerdicts(t, "perl-verdicts.txt", false) }

// TestPerlVerdictsWithModules: as TestPerlVerdicts, of sources that load the files their row gives, and each brings main
// the subs perl has there.
func TestPerlVerdictsWithModules(t *testing.T) { holdVerdicts(t, "module-verdicts.txt", true) }

// holdVerdicts holds each row of testdata's file name to perl. withFiles is whether two columns come first: the files
// beside the source, a JSON object of text by path, and the subs the source gets in main from them, - for none and * for not asked.
func holdVerdicts(t *testing.T, name string, withFiles bool) {
	text, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	tab, err := recognize.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	agree, known := 0, 0
	for i, line := range strings.Split(strings.TrimSuffix(string(text), "\n"), "\n") {
		if strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Split(line, "\t")
		inc, files, subs := load.INC{}, "", ""
		if withFiles && len(f) > 2 {
			files, subs, f = f[0], f[1], f[2:]
			inc = filesINC(t, files)
		}
		if len(f) != 4 && (len(f) != 6 || f[5] == "") {
			t.Fatalf("line %d: %d fields, want 4, or 6 with how it differs and why", i+1, len(f))
		}
		src, err := strconv.Unquote(f[0])
		if err != nil || seen[files+src] {
			t.Fatalf("line %d: source %s: %v, or listed twice", i+1, f[0], err)
		}
		seen[files+src] = true
		how, differs, err := perlDiffers(tab, inc, src, f[1], f[2], f[3])
		if got := mainSubs([]byte(src), inc); withFiles && subs != "*" && err == nil && differs == "" && got != subs {
			how, differs = "other subs", fmt.Sprintf("main gets the subs %s; perl gives it %s", got, subs)
		}
		switch {
		case err != nil:
			t.Fatalf("line %d: %v", i+1, err)
		case len(f) == 4 && differs != "":
			t.Errorf("line %d: %q: %s", i+1, src, differs)
		case len(f) == 6 && differs == "":
			t.Errorf("line %d: %q now agrees with perl: drop its reason, %q", i+1, src, f[5])
		case len(f) == 6 && how != f[4]:
			t.Errorf("line %d: %q is listed as %s, and is %s: %s", i+1, src, f[4], how, differs)
		case len(f) == 6:
			known++
		default:
			agree++
		}
	}
	if agree == 0 || known == 0 {
		t.Errorf("%d rows agree and %d are known not to: the file was not read", agree, known)
	}
}

// filesINC is an @INC of one directory, the working directory too, that holds files, a row's first column.
func filesINC(t *testing.T, files string) load.INC {
	t.Helper()
	var texts map[string]string
	if err := json.Unmarshal([]byte(files), &texts); err != nil {
		t.Fatalf("files %s: %v", files, err)
	}
	dir := t.TempDir()
	for path, text := range texts {
		path = filepath.Join(dir, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return load.INC{Include: []string{dir}, Cwd: dir}
}

// mainSubs is the subs src gets in main from what it loads, sorted, each with its prototype, or ? where that is not
// known; "-" for none.
func mainSubs(src []byte, inc load.INC) string {
	subs := map[string]string{}
	res := load.LoadINC(src, inc)
	for _, d := range slices.Concat(res.Defined, res.Decls) {
		name, main := strings.CutPrefix(d.Name, "main::")
		if !main && (d.Package != "main" || d.Lexical || strings.Contains(name, "::")) {
			continue
		}
		subs[name] = d.Prototype
		if !d.PrototypeKnown {
			subs[name] = "?"
		}
	}
	if len(subs) == 0 {
		return "-"
	}
	var out []string
	for _, name := range slices.Sorted(maps.Keys(subs)) {
		out = append(out, name+subs[name])
	}
	return strings.Join(out, " ")
}

// perlDiffers is how the chart's reading of src differs from perl's, as a row's columns give that, or "": in a word a
// row with a reason gives, and in full. left open is a reading the chart does not decide, read otherwise another one.
func perlDiffers(tab *grammar.Tables, inc load.INC, src, verdict, sites, groups string) (how, differs string, err error) {
	perl, ok := strings.CutPrefix(verdict, "refuses: ")
	if !ok && verdict != "accepts" {
		return "", "", fmt.Errorf("verdict %q", verdict)
	}
	a, why, err := verdictOf(src, inc)
	switch {
	case err != nil:
		return "", "", err
	case ok && why == "":
		return "accepted", "accepted; perl refuses it: " + perl, nil
	case ok:
		return "", "", nil
	case why != "":
		return "refused", "refused (" + why + "); perl accepts it", nil
	}
	if groups != "-" {
		want, err := strconv.Unquote(groups)
		if err != nil {
			return "", "", fmt.Errorf("grouping %s: %w", groups, err)
		}
		if got := groupingOf(a, src); got != want {
			how = "read otherwise"
			if strings.Contains(got, "?") && !strings.Contains(want, "?") {
				how = "left open"
			}
			return how, fmt.Sprintf("grouped as\n %s, perl groups it as\n %s", got, want), nil
		}
	}
	if sites != "-" {
		facts := parseoracle.Facts{OK: true, Walked: true, OpCount: 1}
		if err := json.Unmarshal([]byte(sites), &facts.Sites); err != nil {
			return "", "", fmt.Errorf("sites %s: %w", sites, err)
		}
		subject := forest.SubjectFacts(tab, []byte(src), "t.pl", a.Loaded.Scope())
		subject.KnowsCallSites, subject.KnowsPrototypes = true, true
		if v := parseoracle.CompareFacts(facts, subject); v.Bucket != parseoracle.BucketExact {
			how = "read otherwise"
			if v.Bucket == parseoracle.BucketWider {
				how = "left open"
			}
			return how, fmt.Sprintf("%s: %s; perl builds %s", v.Marker, v.Detail, sites), nil
		}
	}
	return "", "", nil
}

// verdictOf is src's analysis and why psc takes perl to refuse src, "" where it does not: the chart's refusal, a call of
// the wrong arity, a \$ slot given no scalar, a module not found, or an error of the strict pragma, which psc holds back
// from its reports.
func verdictOf(src string, inc load.INC) (*infer.NodeFileAnalysis, string, error) {
	a, err := infer.NewNodeProjectIndex(inc).AnalyzeSource(filepath.Join(inc.Cwd, "t.pl"), []byte(src))
	var refused *infer.NodeRefusal
	if errors.As(err, &refused) {
		return nil, refused.Error(), nil
	}
	if err != nil {
		return nil, "", err
	}
	if a.Loaded.Error != nil {
		return a, a.Loaded.Error.Message, nil
	}
	for _, d := range slices.Concat(a.Diagnostics, a.Strict) {
		switch d.Code {
		case infer.CodeCallArity, infer.CodeRefScalarSlot, infer.CodeStrictSubs, infer.CodeStrictVars:
			return a, d.Message, nil
		}
	}
	return a, "", nil
}

// groupingOf is src with each infix operator's operands in parentheses, as grouping renders a derivation, over the
// readings a settled on; "?" stands for a node with readings left.
func groupingOf(a *infer.NodeFileAnalysis, src string) string {
	var render func(n cst.SPPFNode) string
	render = func(n cst.SPPFNode) string {
		if n.Readings() == 0 {
			return src[n.Span().Start:n.Span().End]
		}
		r := 0
		if n.Readings() > 1 {
			var ok bool
			if r, ok = a.Settled[n.ID()]; !ok {
				return "?"
			}
		}
		var parts []string
		for i := range n.Children(r) {
			if p := render(n.Child(r, i)); p != "" {
				parts = append(parts, p)
			}
		}
		out := strings.Join(parts, " ")
		if len(parts) == 3 && n.Children(r) == 3 && n.Child(r, 0).Readings() > 0 && n.Child(r, 1).Readings() == 0 && n.Child(r, 2).Readings() > 0 {
			return "(" + out + ")"
		}
		return out
	}
	return render(a.SPPF.Root())
}
