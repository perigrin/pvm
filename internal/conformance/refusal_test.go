// ABOUTME: Holds every refusal the corpus, its baseline and the probe record to a code of the chart's or of infer's.
// ABOUTME: Also holds chartReasons to the chart's source, and what perl refuses or compiles to what our parser says.

package conformance

import (
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/cst"
	"tamarou.com/pvm/internal/chart/load"
)

// refusedWith is the codes our parser refuses src with; a source it cannot judge fails the test.
func refusedWith(t *testing.T, src string) []RefusalCode {
	t.Helper()
	codes, err := refusalCodes(src)
	if err != nil {
		t.Fatalf("%q: %v", src, err)
	}
	return codes
}

// countRule is how many nodes of the chart's parse of src are by rule, "LHS ::= RHS ..." of the committed grammar.
func countRule(t *testing.T, src, rule string) int {
	t.Helper()
	s, ref, err := cst.Parse([]byte(src), load.Load([]byte(src)).Scope())
	if err != nil || s == nil {
		t.Fatalf("%q: refused %q, error %v", src, ref.Reason, err)
	}
	var count func(n cst.SPPFNode) int
	count = func(n cst.SPPFNode) int {
		total := 0
		for r := range n.Readings() {
			if by, _, _ := strings.Cut(n.Rule(r), " #"); by == rule {
				total++
			}
			for i := range n.Children(r) {
				total += count(n.Child(r, i))
			}
		}
		return total
	}
	return count(s.Root())
}

// recorded is the code a probe line's disposition records for its input: the chart's reason it is re-keyed to, or the
// line's own code where it moved to infer. ok is false where the code was dropped.
func (l probeLine) recorded() (code RefusalCode, ok bool) {
	if reason, rekeyed := strings.CutPrefix(l.Disposition, "re-keyed "); rekeyed {
		return RefusalCode(reason), true
	}
	return l.Code, l.Disposition == "moved"
}

// TestConformanceKeyedToChart: every refusal code a corpus case, the ratchet's baseline or a line of the probe records
// is a reason of the chart's or an infer refusal code.
func TestConformanceKeyedToChart(t *testing.T) {
	cases, err := AllCases(corpusDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		if c.RefusalCode != "" && !knownCode(c.RefusalCode) {
			t.Errorf("%s records refusal %s, no code of the chart or infer", c.Key, c.RefusalCode)
		}
	}
	base, err := parseRatchetFile(ratchetPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range sortedKeys(base) {
		for code := range strings.SplitSeq(base[key], ",") {
			if code != ratchetClean && code != ratchetTokens && !knownCode(RefusalCode(code)) {
				t.Errorf("the baseline records %s for %s, no code of the chart or infer", code, key)
			}
		}
	}
	keyed := map[RefusalCode]bool{}
	for _, l := range readProbe(t) {
		code, ok := l.recorded()
		if !ok {
			continue
		}
		keyed[code] = true
		if !knownCode(code) {
			t.Errorf("the probe keys %s %q to %s, no code of the chart or infer", l.Code, l.Input, code)
		}
	}
	if len(keyed) < 2 {
		t.Errorf("the probe keys its inputs to %d codes, so this held nothing", len(keyed))
	}
}

// TestRefusalCodesHoldEveryChartReason: chartReasons are the reasons the chart's source gives a forest.Refusal, no more
// and no fewer. A Refusal's Reason that is no literal and no error's text cannot be read here, and fails. Not seen are a
// Reason assigned to a field in load, whose other types have one too, and a Refusal elided in a map or a slice of
// pointers: refusalCodes gives an error for a reason that comes so.
func TestRefusalCodesHoldEveryChartReason(t *testing.T) {
	found := map[RefusalCode]bool{}
	for dir, typ := range map[string]string{"forest": "Refusal", "load": "forest.Refusal"} {
		files, err := filepath.Glob(filepath.Join("..", "chart", dir, "*.go"))
		if err != nil || len(files) == 0 {
			t.Fatalf("no source in internal/chart/%s: %v", dir, err)
		}
		for _, path := range files {
			if strings.HasSuffix(path, "_test.go") {
				continue
			}
			set := token.NewFileSet()
			file, err := parser.ParseFile(set, path, nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			reasons, unread := refusalReasons(file, typ)
			for _, r := range reasons {
				found[r] = true
			}
			for _, at := range unread {
				t.Errorf("%s: a Refusal's Reason this test cannot read", set.Position(at))
			}
		}
	}
	if got, want := slices.Sorted(maps.Keys(found)), slices.Sorted(maps.Keys(chartReasons)); !slices.Equal(got, want) {
		t.Errorf("the chart's source refuses with %v, chartReasons holds %v", got, want)
	}

	// A new reason, and one the test cannot read, are both seen.
	const src = `package forest
func f(why string, err error) []Refusal {
	r := Refusal{Reason: why}
	r.Reason = "assigned"
	return []Refusal{{Reason: "elided"}, {Reason: err.Error()}, Refusal{1, "unkeyed", nil, nil}, r}
}`
	file, err := parser.ParseFile(token.NewFileSet(), "x.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	reasons, unread := refusalReasons(file, "Refusal")
	if !slices.Equal(reasons, []RefusalCode{"assigned", "elided"}) || len(unread) != 2 {
		t.Errorf("read %v and %d it cannot read, want assigned and elided and 2", reasons, len(unread))
	}
}

// refusalReasons is each literal reason file gives a value of the type written typ, and where one is given in a way
// that cannot be read. An error's text is neither: the chart gives it where its tables do not build, which refuses no
// source.
func refusalReasons(file *ast.File, typ string) (reasons []RefusalCode, unread []token.Pos) {
	read := func(e ast.Expr) {
		if lit, ok := e.(*ast.BasicLit); ok && lit.Kind == token.STRING {
			if s, err := strconv.Unquote(lit.Value); err == nil {
				reasons = append(reasons, RefusalCode(s))
				return
			}
		}
		if call, ok := e.(*ast.CallExpr); ok && exprText(call.Fun) == "err.Error" {
			return
		}
		unread = append(unread, e.Pos())
	}
	literal := func(lit *ast.CompositeLit) {
		for _, e := range lit.Elts {
			kv, ok := e.(*ast.KeyValueExpr)
			if !ok {
				unread = append(unread, e.Pos())
				return
			}
			if exprText(kv.Key) == "Reason" {
				read(kv.Value)
			}
		}
	}
	ast.Inspect(file, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.CompositeLit:
			if arr, ok := n.Type.(*ast.ArrayType); ok && exprText(arr.Elt) == typ {
				for _, e := range n.Elts {
					if lit, ok := e.(*ast.CompositeLit); ok && lit.Type == nil {
						literal(lit)
					}
				}
			} else if n.Type != nil && exprText(n.Type) == typ {
				literal(n)
			}
		case *ast.AssignStmt:
			for i, l := range n.Lhs {
				if sel, ok := l.(*ast.SelectorExpr); ok && sel.Sel.Name == "Reason" && typ == "Refusal" && i < len(n.Rhs) {
					read(n.Rhs[i])
				}
			}
		}
		return true
	})
	return reasons, unread
}

// exprText is a name or a dotted name as written, "" for any other expression.
func exprText(e ast.Expr) string {
	switch e := e.(type) {
	case *ast.Ident:
		return e.Name
	case *ast.SelectorExpr:
		return exprText(e.X) + "." + e.Sel.Name
	}
	return ""
}

// TestConformanceDroppedSkipPerlAccepts: a code the probe drops is dropped on an input perl compiles, asked of perl
// here and not only read from the record, and our parser accepts the input too, so nothing is left to record.
func TestConformanceDroppedSkipPerlAccepts(t *testing.T) {
	n := 0
	for _, l := range readProbe(t) {
		if _, keyed := l.recorded(); keyed || l.Input == "" {
			continue
		}
		n++
		if compiles, _ := askPerl(t, l.Input); !compiles {
			t.Errorf("%s %q: dropped, and perl refuses it", l.Code, l.Input)
		}
		if codes := refusedWith(t, l.Input); len(codes) > 0 {
			t.Errorf("%s %q: dropped, and our parser refuses it with %s", l.Code, l.Input, joinCodes(codes))
		}
	}
	if n == 0 {
		t.Error("the probe drops no code on an input, so this held nothing")
	}
}

// TestConformancePerlRefusedCasesStillRefused: each corpus case that says `parses: no`, and each probe input perl
// refuses, is refused by our parser, the probe's with the code its line records.
func TestConformancePerlRefusedCasesStillRefused(t *testing.T) {
	cases, err := AllCases(corpusDir)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, c := range cases {
		if !c.ExpectParsent {
			continue
		}
		n++
		if len(refusedWith(t, c.Source)) == 0 {
			t.Errorf("%s: perl refuses it and our parser accepts it", c.Key)
		}
	}
	if n == 0 {
		t.Error("no corpus case says perl refuses it, so this held nothing")
	}
	n = 0
	for _, l := range readProbe(t) {
		if !perlRefuses(l) {
			continue
		}
		n++
		want, ok := l.recorded()
		if codes := refusedWith(t, l.Input); !ok || !slices.Contains(codes, want) {
			t.Errorf("%s %q: our parser gives %s, the probe records %s", l.Code, l.Input, joinCodes(codes), l.Disposition)
		}
	}
	if n == 0 {
		t.Error("perl refuses no probe input, so this held nothing")
	}
}

// TestConformanceSkipsCarryCodeAndReason: every refusal a corpus case records carries its reason and a code our parser
// gives (citationErrors), and so does every probe line that keeps a code. The corpus records no refusal, so made-up
// records show what is caught.
func TestConformanceSkipsCarryCodeAndReason(t *testing.T) {
	cases, err := AllCases(corpusDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		var codes []RefusalCode
		if c.ExpectParses { // refusing what perl refuses is no refusal to record
			codes = refusedWith(t, c.Source)
		}
		for _, e := range citationErrors(c.File, codes) {
			t.Errorf("%s: %s", c.Key, e)
		}
	}
	for _, l := range readProbe(t) {
		if code, ok := l.recorded(); ok {
			for _, e := range citationErrors(&File{Refuses: l.Reported, RefusalCode: code}, refusedWith(t, l.Input)) {
				t.Errorf("the probe's %s %q: %s", l.Code, l.Input, e)
			}
		}
	}

	codes := refusedWith(t, chartRefusedSource)
	fact := []string{`one word whose text is "die"`}
	for name, c := range map[string]struct {
		f     File
		codes []RefusalCode
		good  bool
	}{
		"code and reason":                       {File{Refuses: unfiledRefusal, RefusalCode: codes[0]}, codes, true},
		"token facts and no code":               {File{Refuses: unfiledRefusal, TokenFacts: fact}, nil, true},
		"no refusal":                            {File{}, nil, true},
		"a code and no reason":                  {File{RefusalCode: codes[0]}, codes, false},
		"a reason and no code":                  {File{Refuses: unfiledRefusal}, codes, false},
		"a code of neither the chart nor infer": {File{Refuses: unfiledRefusal, RefusalCode: "missing_operand"}, []RefusalCode{"missing_operand"}, false},
		"another code than our parser gives":    {File{Refuses: unfiledRefusal, RefusalCode: "precedence"}, codes, false},
		"a code where only the tokens fail":     {File{Refuses: unfiledRefusal, RefusalCode: "grammar", TokenFacts: fact}, nil, false},
		"nothing refuses":                       {File{Refuses: unfiledRefusal}, nil, false},
	} {
		if errs := citationErrors(&c.f, c.codes); (len(errs) == 0) != c.good {
			t.Errorf("%s: citationErrors gives %q", name, errs)
		}
	}
}

// chartRefusedSource is a program perl 5.42.0 compiles (`perl -c`: syntax OK) and the chart refuses: a package block
// named by a builtin. A test that needs a refusal of valid perl uses it, and TestChartRefusedSourceStillRefused says
// when the chart reads it.
const chartRefusedSource = "package die { sub foo { 1 } }\n"

func TestChartRefusedSourceStillRefused(t *testing.T) {
	if compiles, _ := askPerl(t, chartRefusedSource); !compiles {
		t.Errorf("perl refuses %q; it must compile it", chartRefusedSource)
	}
	if len(refusedWith(t, chartRefusedSource)) == 0 {
		t.Errorf("our parser reads %q; replace it with another program perl compiles and the chart refuses", chartRefusedSource)
	}
}
