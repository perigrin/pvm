// ABOUTME: Holds the chart to perl 5.42.0 on the sources in testdata/perl-verdicts.txt: accepted or refused, op sites, grouping.
// ABOUTME: Its known disagreements are rows with a reason, and one that starts to agree fails. Nothing here runs perl.

package chart

import (
	"encoding/json"
	"errors"
	"fmt"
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

// TestPerlVerdicts: each row's source is read as the row says perl reads it, or not where the row has a reason.
func TestPerlVerdicts(t *testing.T) {
	text, err := os.ReadFile(filepath.Join("testdata", "perl-verdicts.txt"))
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
		if len(f) != 4 && (len(f) != 5 || f[4] == "") {
			t.Fatalf("line %d: %d fields, want 4, or 5 with a reason", i+1, len(f))
		}
		src, err := strconv.Unquote(f[0])
		if err != nil || seen[src] {
			t.Fatalf("line %d: source %s: %v, or listed twice", i+1, f[0], err)
		}
		seen[src] = true
		differs, err := perlDiffers(tab, src, f[1], f[2], f[3])
		switch {
		case err != nil:
			t.Fatalf("line %d: %v", i+1, err)
		case len(f) == 4 && differs != "":
			t.Errorf("line %d: %q: %s", i+1, src, differs)
		case len(f) == 5 && differs == "":
			t.Errorf("line %d: %q now agrees with perl: drop its reason, %q", i+1, src, f[4])
		case len(f) == 5:
			known++
		default:
			agree++
		}
	}
	if agree == 0 || known == 0 {
		t.Errorf("%d rows agree and %d are known not to: the file was not read", agree, known)
	}
}

// perlDiffers is how the chart's reading of src differs from perl's, as a row's columns give that, or "".
func perlDiffers(tab *grammar.Tables, src, verdict, sites, groups string) (string, error) {
	perl, ok := strings.CutPrefix(verdict, "refuses: ")
	if !ok && verdict != "accepts" {
		return "", fmt.Errorf("verdict %q", verdict)
	}
	a, why, err := verdictOf(src)
	switch {
	case err != nil:
		return "", err
	case ok && why == "":
		return "accepted; perl refuses it: " + perl, nil
	case ok:
		return "", nil
	case why != "":
		return "refused (" + why + "); perl accepts it", nil
	}
	if groups != "-" {
		want, err := strconv.Unquote(groups)
		if err != nil {
			return "", fmt.Errorf("grouping %s: %w", groups, err)
		}
		if got := groupingOf(a, src); got != want {
			return fmt.Sprintf("grouped as\n %s, perl groups it as\n %s", got, want), nil
		}
	}
	if sites != "-" {
		facts := parseoracle.Facts{OK: true, Walked: true, OpCount: 1}
		if err := json.Unmarshal([]byte(sites), &facts.Sites); err != nil {
			return "", fmt.Errorf("sites %s: %w", sites, err)
		}
		subject := forest.SubjectFacts(tab, []byte(src), "t.pl", a.Loaded.Scope())
		subject.KnowsCallSites, subject.KnowsPrototypes = true, true
		if v := parseoracle.CompareFacts(facts, subject); v.Bucket != parseoracle.BucketExact {
			return fmt.Sprintf("%s: %s; perl builds %s", v.Marker, v.Detail, sites), nil
		}
	}
	return "", nil
}

// verdictOf is src's analysis and why psc takes perl to refuse src, "" where it does not: the chart's refusal, a call of
// the wrong arity, a \$ slot given no scalar, or an error of the strict pragma, which psc holds back from its reports.
func verdictOf(src string) (*infer.NodeFileAnalysis, string, error) {
	a, err := infer.NewNodeProjectIndex(load.INC{}).AnalyzeSource("t.pl", []byte(src))
	var refused *infer.NodeRefusal
	if errors.As(err, &refused) {
		return nil, refused.Error(), nil
	}
	if err != nil {
		return nil, "", err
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
