// ABOUTME: Holds the .tpm grammar to the amendment: perly's rules all present, perly's precedence judged and feasible.
// ABOUTME: Also defaults read as perl 5.42.0 reads them in code, and a statement that is no declaration refused whole.

package tpm

import (
	"errors"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/prectab"
	"tamarou.com/pvm/internal/chart/recognize"
)

// ruleText is a rule as its left-hand side and right-hand side's names, with its %prec.
func ruleText(r grammar.Rule) string {
	var b strings.Builder
	b.WriteString(r.LHS + ":")
	for _, s := range r.RHS {
		b.WriteString(" " + s.Text)
	}
	if r.Prec != "" {
		b.WriteString(" %prec " + r.Prec)
	}
	return b.String()
}

// TestTPMGrammarExtendsPerly (amendment §2.1): the .tpm grammar's rules begin with every rule of perly's committed
// grammar, in order and unedited, and the rules after them are the declarations' own; its classes and levels are
// perly's committed ones with the declarations' classes after them.
func TestTPMGrammarExtendsPerly(t *testing.T) {
	g, err := built()
	if err != nil {
		t.Fatal(err)
	}
	perly, _, err := grammar.Committed()
	if err != nil {
		t.Fatal(err)
	}
	if len(perly.G1) < 300 || g.perly != len(perly.G1) || len(g.g.G1) <= len(perly.G1) {
		t.Fatalf("%d perly rules, %d counted as perly's, %d in all", len(perly.G1), g.perly, len(g.g.G1))
	}
	for i, r := range perly.G1 {
		if got := ruleText(g.g.G1[i]); got != ruleText(r) {
			t.Errorf("rule %d is %q, perly's is %q", i, got, ruleText(r))
		}
	}
	for _, r := range g.g.G1[g.perly:] {
		if r.Prec != "" || r.Cite != "" {
			t.Errorf("added rule %q carries a %%prec or a citation", ruleText(r))
		}
	}
	if len(g.g.Levels) != len(perly.Levels) || len(g.g.Refused) != len(perly.Refused) {
		t.Errorf("%d levels and %d refused rules, perly has %d and %d", len(g.g.Levels), len(g.g.Refused), len(perly.Levels), len(perly.Refused))
	}
	if n := len(perly.Classes); len(g.g.Classes) != n+len(declarationClasses) {
		t.Errorf("%d classes, want perly's %d and the declarations' %d", len(g.g.Classes), n, len(declarationClasses))
	}
}

// TestTPMRecognizerJudgesPrecedence (amendment §2.1, R15): the .tpm recognizer judges perly's precedence, so a
// default `1 + 2 * 3` has one reading, `1 + (2 * 3)`, as in code; read with no precedence it has two.
func TestTPMRecognizerJudgesPrecedence(t *testing.T) {
	g, err := built()
	if err != nil {
		t.Fatal(err)
	}
	if !g.rec.Judges() {
		t.Fatal("the .tpm recognizer judges no precedence")
	}
	f, err := Read([]byte("sub f (Int $x = 1 + 2 * 3) Int;\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Statements) != 1 || f.Statements[0].Readings != 1 {
		t.Fatalf("statements %+v, want one with one reading", f.Statements)
	}
	r := &reader{f: f, g: g, src: []byte("sub f (Int $x = 1 + 2 * 3) Int;\n")}
	params := r.all(f.Statements[0].tree, "param")
	if len(params) != 1 || len(params[0].Kids) != 5 {
		t.Fatalf("%d parameters, want one with a default", len(params))
	}
	n := r.dnode(params[0].Kids[4])
	if n.kind != dBinary || n.text != "+" || n.kids[1].kind != dBinary || n.kids[1].text != "*" {
		t.Errorf("the default reads %+v, want 1 + (2 * 3)", n)
	}
}

// TestTPMOperatorArgumentsReadOneWay: an attribute's operator argument reads as each terminal its spelling may
// (`+` ADDOP or PERLY_PLUS, `*` MULOP or PERLY_STAR), which key reads as one, so two such attributes are one reading
// however many derivations they multiply to; the libops fixture's `⊕` line was read 8 ways. The control: with no
// precedence judged, the same statement's default `1 + 2 * 3` still reads its two groupings.
func TestTPMOperatorArgumentsReadOneWay(t *testing.T) {
	for _, src := range []string{
		"sub foo :tighter(+) :looser(*);",
		"sub foo :tighter(+) :tighter(-) :looser(*) :looser(*);",
		"sub ⊕ :infix :tighter(+) :looser(*) (Num $x, Num $y) Num;",
	} {
		f, err := Read([]byte(src))
		if err != nil {
			t.Fatalf("%s: %v", src, err)
		}
		if len(f.Statements) != 1 || f.Statements[0].Readings != 1 {
			t.Errorf("%s: statements %+v, want one with one reading", src, f.Statements)
		}
	}
	g, err := built()
	if err != nil {
		t.Fatal(err)
	}
	unjudged := &tpmGrammar{g: g.g, tab: g.tab, prec: g.prec, rec: recognize.NewNoPrecedence(g.tab, recognize.Options{}), perly: g.perly}
	src := "sub foo :tighter(+) :looser(*) (Int $x = 1 + 2 * 3) Int;"
	f, err := unjudged.read([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Statements) != 1 || f.Statements[0].Readings != 2 {
		t.Errorf("%s with no precedence: statements %+v, want one with two readings", src, f.Statements)
	}
}

// TestTPMPrecedenceFeasible (amendment §2.1, R26, R33): prectab.Feasible passes on the extended automaton, and the
// added union rule, `type: type BITOROP typeatom`, which carries no %prec, takes bison's default, BITOROP's level.
func TestTPMPrecedenceFeasible(t *testing.T) {
	g, err := built()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := prectab.Feasible(g.prec); err != nil {
		t.Fatalf("Feasible refuses the extended automaton: %v", err)
	}
	union := -1
	for r, rule := range g.tab.Rules {
		if g.sym(rule.LHS) == "type" && len(rule.RHS) == 3 && g.sym(rule.RHS[1]) == "BITOROP" {
			union = r
		}
	}
	if union < 0 {
		t.Fatal("no rule type: type BITOROP typeatom")
	}
	bitor := g.tab.Rules[union].RHS[1]
	if lv := g.prec.RuleLevel[union]; lv == 0 || lv != g.prec.TermLevel[bitor] {
		t.Errorf("the union rule's level is %d, BITOROP's is %d", lv, g.prec.TermLevel[bitor])
	}
}

// TestTPMDefaultsReadAsPerl: the nine default classes A3's fifth gate found read as perl 5.42.0 reads each in a
// signature default in code (`use feature 'signatures'; sub f ($x = DEFAULT) {}`, measured): eight read, each the
// default's whole text, and isa, whose feature a .tpm does not turn on, is a syntax error there and refuses the file.
func TestTPMDefaultsReadAsPerl(t *testing.T) {
	for _, c := range []struct {
		def   string
		reads bool
	}{
		{"-e $p", true},
		{"$a ? $b ? 1 : 2 : 3", true},
		{"&$c(1)", true},
		{"$v->$m", true},
		{"$v isa Foo", false}, // perl 5.42.0: syntax error at -e line 1, near "$v isa Foo"
		{"sort { $a <=> $b } @l", true},
		{"print STDERR 1", true},
		{`sprintf "%d", 1`, true},
		{"<FH>", true},
	} {
		src := "sub f (Any $x = " + c.def + ") Int;\n"
		f, err := ReadFacts([]byte(src))
		var r *Refusal
		switch {
		case !c.reads:
			if !errors.As(err, &r) {
				t.Errorf("%q: read %v, %v; want refused as perl refuses it", src, f, err)
			}
		case err != nil:
			t.Errorf("%q: refused: %v", src, err)
		case len(f.Errors) > 0:
			t.Errorf("%q: errors %v", src, f.Errors)
		default:
			sigs := f.Packages["main"].Signatures["f"]
			if len(sigs) != 1 || len(sigs[0].Params) != 1 || sigs[0].Params[0].Default != c.def {
				t.Errorf("%q: signatures %+v, want one parameter defaulting to %q", src, sigs, c.def)
			}
		}
	}
}

// TestTPMFactReaderRefusesNonDeclaration (amendment §2.1, R45): the grammar recognizes any Perl statement, and the
// fact reader refuses a file holding one that is no sub, multi sub, package or our whole, with its reason, while the
// four forms read.
func TestTPMFactReaderRefusesNonDeclaration(t *testing.T) {
	for _, src := range []string{
		"package Foo;\nmy $x = 1;\n",
		"sub f :export (Int $x) Int;\nprint 1;\n",
		"package Foo;\nsub f { 1 }\n",
		"my Int $x;\n",
		"our $x;\n",
		"package Foo;\nL: 1;\n",
	} {
		if _, err := Read([]byte(src)); err != nil {
			t.Errorf("%q: recognition refused it: %v; the grammar is perl's", src, err)
		}
		_, err := ReadFacts([]byte(src))
		var r *Refusal
		if !errors.As(err, &r) || r.Line != strings.Count(strings.TrimSuffix(src, "\n"), "\n")+1 || !strings.Contains(r.Reason, "no declaration") {
			t.Errorf("%q: %v; want refused at its last line as no declaration", src, err)
		}
	}
	if f, err := ReadFacts([]byte("package Foo;\nsub f :export (Int $x) Int;\nmulti sub g (Int $x) Int;\nour Int $v;\n")); err != nil || len(f.Errors) > 0 {
		t.Errorf("the four forms: %v, %v", f, err)
	}
}
