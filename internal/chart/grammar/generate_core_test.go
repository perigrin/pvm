// ABOUTME: Tests the derivation of the operator classes and levels from CORE.tpm against the committed tables and perl.
// ABOUTME: The tables generated from CORE.tpm equal the committed ones; terminals come from class, never spelling.

package grammar_test

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"

	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/tpm"
	"tamarou.com/pvm/internal/lexer"
)

const corePath = "../../parse/declarations/CORE.tpm"

// coreSource is CORE.tpm as shipped.
func coreSource(t *testing.T) string {
	t.Helper()
	src, err := os.ReadFile(corePath)
	if err != nil {
		t.Fatal(err)
	}
	return string(src)
}

// levelsOf is the CORE.tpm text src's levels as the generator takes them.
func levelsOf(t *testing.T, src string) []grammar.CORELevel {
	t.Helper()
	facts, err := tpm.ReadFacts([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if len(facts.Errors) > 0 {
		t.Fatalf("CORE.tpm reads with errors: %v", facts.Errors)
	}
	levels, err := tpm.GrammarLevels(facts.Packages["CORE"])
	if err != nil {
		t.Fatal(err)
	}
	return levels
}

// builtinsOf are a CORE.tpm source's subs as GenerateCORE takes them.
func builtinsOf(t *testing.T, src string) []grammar.COREBuiltin {
	t.Helper()
	facts, err := tpm.ReadFacts([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	return tpm.GrammarBuiltins(facts.Packages["CORE"])
}

// generateFrom is the grammar GenerateCORE builds from a CORE.tpm source.
func generateFrom(t *testing.T, src string) *grammar.Grammar {
	t.Helper()
	g, _, err := grammar.GenerateCORE(levelsOf(t, src), builtinsOf(t, src))
	if err != nil {
		t.Fatal(err)
	}
	return g
}

// builtinClassTerminals are the terminals a builtin's word is classed under, and NOTOP, not's.
var builtinClassTerminals = []string{"FUNC0", "FUNC0OP", "UNIOP", "FUNC1", "LSTOP", "FUNC", "BLKLSTOP", "NOTOP"}

// wordTerminals are the builtin terminals of g's classes for the plain word name that no neighbour before it limits.
func wordTerminals(g *grammar.Grammar, name string) []string {
	var ts []string
	for _, d := range g.Classes {
		if k := d.Key; k.Kind != nil && *k.Kind == lexer.Word && k.Text != nil && *k.Text == name && k.Prefix == nil && k.Prev1 == nil &&
			k.Prev2 == nil && slices.Contains(builtinClassTerminals, d.Terminal) && !slices.Contains(ts, d.Terminal) {
			ts = append(ts, d.Terminal)
		}
	}
	slices.Sort(ts)
	return ts
}

var generated struct {
	once   sync.Once
	levels []grammar.CORELevel
	g      *grammar.Grammar
	tab    *grammar.Tables
	err    error
}

// generatedCORE is the shipped CORE.tpm's levels, the grammar GenerateCORE derives from them and its tables.
func generatedCORE(t *testing.T) ([]grammar.CORELevel, *grammar.Grammar, *grammar.Tables) {
	t.Helper()
	generated.once.Do(func() {
		generated.levels = levelsOf(t, coreSource(t))
		var ref []grammar.Entry
		if generated.g, ref, generated.err = grammar.GenerateCORE(generated.levels, builtinsOf(t, coreSource(t))); generated.err == nil {
			generated.tab, generated.err = grammar.Generate(generated.g, ref)
		}
	})
	if generated.err != nil {
		t.Fatal(generated.err)
	}
	return generated.levels, generated.g, generated.tab
}

// listed is a reviewed list's entries, each line less its `\t# reason`, blank lines and # comments skipped. Every entry
// must carry a reason.
func listed(t *testing.T, path string) []string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, l := range strings.Split(string(data), "\n") {
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		entry, reason, ok := strings.Cut(l, "\t# ")
		if !ok || strings.TrimSpace(reason) == "" {
			t.Errorf("%s: %q carries no `\\t# reason`", path, l)
		}
		out = append(out, entry)
	}
	return out
}

// sameList reports the entries in only one of got and want.
func sameList(got, want []string) string {
	var b strings.Builder
	for _, g := range got {
		if !slices.Contains(want, g) {
			fmt.Fprintf(&b, "\nunlisted: %s", g)
		}
	}
	for _, w := range want {
		if !slices.Contains(got, w) {
			fmt.Fprintf(&b, "\nlisted, not reported: %s", w)
		}
	}
	return b.String()
}

// TestGeneratedTablesMatchCommitted: the tables generated from CORE.tpm equal the committed ones byte for byte, apart
// from the lines generated-differences.txt lists (D7), each `file<TAB>-|+<TAB>line`.
func TestGeneratedTablesMatchCommitted(t *testing.T) {
	_, _, tab := generatedCORE(t)
	list := listed(t, "testdata/generated-differences.txt")
	var diffs []string
	for _, f := range tab.Files() {
		committed, err := os.ReadFile("testdata/tables/" + f.Name)
		if err != nil {
			t.Fatal(err)
		}
		was, now := strings.Split(string(committed), "\n"), strings.Split(string(f.Data), "\n")
		rest := slices.Clone(now)
		for _, l := range was {
			if i := slices.Index(rest, l); i >= 0 {
				rest = slices.Delete(rest, i, i+1)
			} else {
				diffs = append(diffs, f.Name+"\t-\t"+l)
			}
		}
		for _, l := range rest {
			diffs = append(diffs, f.Name+"\t+\t"+l)
		}
		// Less the listed lines, the two are the same lines in the same order: a reordering is a difference too.
		was = slices.DeleteFunc(was, func(l string) bool { return slices.Contains(list, f.Name+"\t-\t"+l) })
		now = slices.DeleteFunc(now, func(l string) bool { return slices.Contains(list, f.Name+"\t+\t"+l) })
		if !slices.Equal(was, now) {
			j := 0
			for j < min(len(was), len(now)) && was[j] == now[j] {
				j++
			}
			t.Errorf("%s: the listed lines aside, committed and generated part at line %d", f.Name, j+1)
		}
	}
	if d := sameList(diffs, list); d != "" {
		t.Errorf("the generated tables differ from the committed ones:%s", d)
	}
}

// classOf is the terminal and the level, counted from the loosest, the derivation gives the operator of fixity and
// spelling name.
func classOf(t *testing.T, levels []grammar.CORELevel, fixity, name string) (string, int) {
	t.Helper()
	ops, err := grammar.DeriveOperators(levels)
	if err != nil {
		t.Fatal(err)
	}
	_, prec, err := grammar.DeriveCORE(levels)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range ops {
		if d.Op.Fixity != fixity || d.Op.Name != name {
			continue
		}
		for _, l := range prec {
			if slices.Contains(l.Tokens, d.Terminal) {
				return d.Terminal, l.N
			}
		}
		t.Fatalf("%s %s derives %s, which no level holds", fixity, name, d.Terminal)
	}
	t.Fatalf("%s %s derives no class", fixity, name)
	return "", 0
}

// TestGeneratorIgnoresSpelling: respelling an operator in a copy of CORE.tpm, its class, associativity and chaining
// kept, derives the same terminal and level, so nothing in the derivation is keyed on a spelling. The operators a class
// stands for in tpm's reader (`:infix(POW)` reads as `:equiv(**)`) are not respelled: that anchor is the reader's.
func TestGeneratorIgnoresSpelling(t *testing.T) {
	src := coreSource(t)
	for _, c := range []struct{ fixity, from, to string }{
		{"infix", "cmp", "compare"},
		{"infix", "ge", "atleast"},
		{"infix", "xor", "eitheror"},
		{"infix", "!~", "nomatch"},
		{"infix", "/", "div"},
	} {
		respelled := strings.ReplaceAll(src, "sub "+c.from+" ", "sub "+c.to+" ")
		respelled = strings.ReplaceAll(respelled, "("+c.from+")", "("+c.to+")")
		if respelled == src {
			t.Fatalf("respelling %s changed nothing", c.from)
		}
		wantT, wantN := classOf(t, levelsOf(t, src), c.fixity, c.from)
		gotT, gotN := classOf(t, levelsOf(t, respelled), c.fixity, c.to)
		if gotT != wantT || gotN != wantN {
			t.Errorf("%s respelled %s derives %s at level %d, want %s at %d", c.from, c.to, gotT, gotN, wantT, wantN)
		}
	}
}

// TestGeneratorRefusesUnclassedOperator: an infix operator stating no class, and a prefix one whose fixity and level
// derive no terminal, are refused by name; neither is given a default.
func TestGeneratorRefusesUnclassedOperator(t *testing.T) {
	levels, _, _ := generatedCORE(t)
	for _, c := range []struct {
		op   grammar.COREOp
		want string
	}{
		{grammar.COREOp{Name: "%%", Fixity: "infix"}, "%% states no class"},
		{grammar.COREOp{Name: "^", Fixity: "prefix"}, "prefix ^ states no class"},
	} {
		ls := slices.Clone(levels)
		for i, l := range ls {
			if slices.ContainsFunc(l.Ops, func(op grammar.COREOp) bool { return op.Name == "+" && op.Fixity == "infix" }) {
				ls[i].Ops = append(slices.Clone(l.Ops), c.op)
			}
		}
		_, _, err := grammar.DeriveCORE(ls)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s %s beside +: error %v, want one naming it (%q)", c.op.Fixity, c.op.Name, err, c.want)
		}
	}
}

// TestBoundTerminalsNameCOREOperators: every terminal perly.go binds by name names an operator, of that fixity, that
// CORE.tpm declares, and the derivation gives it that terminal.
func TestBoundTerminalsNameCOREOperators(t *testing.T) {
	levels, _, _ := generatedCORE(t)
	if _, _, err := grammar.DeriveCORE(levels); err != nil {
		t.Fatal(err)
	}
	var bound []grammar.Binding // the operators' bindings; a sub's is TestBoundSubsNameCORESubs'
	for _, b := range grammar.BoundTerminals() {
		if b.Fixity != "sub" {
			bound = append(bound, b)
		}
	}
	for _, b := range bound {
		if got, _ := classOf(t, levels, b.Fixity, b.Name); got != b.Terminal {
			t.Errorf("%s %s derives %s, bound to %s", b.Fixity, b.Name, got, b.Terminal)
		}
	}
	// Without its operator a binding refuses the derivation by name.
	for _, b := range bound {
		ls := slices.Clone(levels)
		for i := range ls {
			ls[i].Ops = slices.DeleteFunc(slices.Clone(ls[i].Ops), func(op grammar.COREOp) bool { return op.Fixity == b.Fixity && op.Name == b.Name })
		}
		want := fmt.Sprintf("%s is bound to %s %s, which CORE.tpm does not declare", b.Terminal, b.Fixity, b.Name)
		if _, _, err := grammar.DeriveCORE(ls); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("without %s %s: error %v, want %q", b.Fixity, b.Name, err, want)
		}
	}
}

// anchorLevels are, for each anchor, the level numbers of its operator and of each of its tokens.
func anchorLevels(t *testing.T, levels []grammar.CORELevel) map[string][2]int {
	t.Helper()
	_, prec, err := grammar.DeriveCORE(levels)
	if err != nil {
		t.Fatal(err)
	}
	ops, _ := grammar.DeriveOperators(levels)
	levelOf := func(token string) int {
		for _, l := range prec {
			if slices.Contains(l.Tokens, token) {
				return l.N
			}
		}
		return 0
	}
	// opLevel is the level of the operator an anchor names: its terminal's, or for a shape level the level of its tokens'
	// first CORE.tpm-derived mate, else the anchored tokens' own.
	opLevel := func(a grammar.Anchor) int {
		for _, d := range ops {
			if d.Op.Fixity == a.Fixity && d.Op.Name == a.Name {
				return levelOf(d.Terminal)
			}
		}
		return levelOf(a.Levels[0].Tokens[0])
	}
	out := map[string][2]int{}
	for _, a := range grammar.UndeclaredPrecedence() {
		at := opLevel(a)
		for _, l := range a.Levels {
			for _, tok := range l.Tokens {
				out[tok] = [2]int{at, levelOf(tok)}
			}
		}
	}
	return out
}

// TestUndeclaredTokensAnchoredByName: every precedence token the derivation gives that no CORE.tpm operator derives is
// placed by an anchor naming a CORE.tpm operator, beside that operator's level, and a level added elsewhere moves none
// relative to its anchor.
func TestUndeclaredTokensAnchoredByName(t *testing.T) {
	levels, g, _ := generatedCORE(t)
	classes, _, _ := grammar.DeriveCORE(levels)
	derived := map[string]bool{}
	for _, d := range classes {
		derived[d.Terminal] = true
	}
	anchored := map[string]bool{}
	for _, a := range grammar.UndeclaredPrecedence() {
		for _, l := range a.Levels {
			for _, tok := range l.Tokens {
				anchored[tok] = true
			}
		}
	}
	for _, l := range g.Levels {
		for _, tok := range l.Tokens {
			if !derived[tok] && !anchored[tok] && !strings.HasPrefix(tok, "PLUGIN_") {
				t.Errorf("%s has a level but neither CORE.tpm derives it nor an anchor places it", tok)
			}
		}
	}
	before := anchorLevels(t, levels)
	for tok, at := range before {
		if at[1] == 0 {
			t.Errorf("%s is anchored and has no level", tok)
		}
	}
	// A level tighter than any anchored operator but ++'s: every level number below it is unchanged and above it one more.
	more := slices.Clone(levels)
	extra := grammar.CORELevel{Assoc: "left", Ops: []grammar.COREOp{{Name: "plusish", Fixity: "infix", Class: "ADD", Assoc: "left"}}}
	for i, l := range more {
		if slices.ContainsFunc(l.Ops, func(op grammar.COREOp) bool { return op.Name == "**" }) {
			more = slices.Insert(more, i+1, extra) // looser than **, tighter than !
			break
		}
	}
	after := anchorLevels(t, more)
	for tok, b := range before {
		a := after[tok]
		if a[1]-a[0] != b[1]-b[0] {
			t.Errorf("%s sits %d levels from its anchor, and %d with a level added elsewhere", tok, b[1]-b[0], a[1]-a[0])
		}
	}
}

// TestUndeclaredTokenAnchorMissingRefused: a token anchored to an operator CORE.tpm does not declare is refused by
// name, not placed at a guessed level.
func TestUndeclaredTokenAnchorMissingRefused(t *testing.T) {
	levels, _, _ := generatedCORE(t)
	ls := slices.Clone(levels)
	for i := range ls {
		ls[i].Ops = slices.DeleteFunc(slices.Clone(ls[i].Ops), func(op grammar.COREOp) bool { return op.Name == "<<" })
	}
	_, _, err := grammar.DeriveCORE(ls)
	if want := "KW_REQUIRE is anchored looser infix <<, which CORE.tpm does not declare"; err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("without <<: error %v, want %q", err, want)
	}
}

// TestGeneratorDerivesNonassocFromCORE: <=>, cmp, ~~ and isa state nonassoc in a level that chains, and derive its
// non-chaining terminal from that (R7), so the generated grammar refuses and accepts each source as perl 5.42.0 does
// with `use v5.36` (M1a isa amendment §1, R8).
func TestGeneratorDerivesNonassocFromCORE(t *testing.T) {
	levels, _, tab := generatedCORE(t)
	for _, c := range []struct{ name, want string }{
		{"<=>", "NCEQOP"}, {"cmp", "NCEQOP"}, {"~~", "NCEQOP"}, {"==", "CHEQOP"}, {"isa", "NCRELOP"}, {"<", "CHRELOP"},
	} {
		if got, _ := classOf(t, levels, "infix", c.name); got != c.want {
			t.Errorf("%s derives %s, want %s", c.name, got, c.want)
		}
	}
	// accepts is whether src survives the whole pipeline over the generated tables under `use v5.36`: recognition, the
	// forest's precedence constraint and resolve, which reads the isa feature. The tables carry the derived terminals;
	// forest.Parse judges with perly.y's levels, which the generated ones equal at these operators until the swap.
	accepts := func(src string) bool {
		f, _ := forest.Parse(tab, []byte("use v5.36; "+src), forest.Scope{})
		return f != nil
	}
	for _, c := range []struct {
		src  string
		want bool
	}{
		{"$a <=> $b <=> $c;", false},
		{"$x isa A isa B;", false},
		{"$a < $b isa C;", false},
		{"$a isa A < $b;", false},
		{"$x isa A lt $y;", false},
		{"$x lt $y isa A;", false},
		{"$a < $b < $c;", true},
		{"$x isa A == 1;", true},
		{"$a <=> $b isa A;", true},
	} {
		if got := accepts(c.src); got != c.want {
			t.Errorf("%s: accepted %v, want %v (perl 5.42.0)", c.src, got, c.want)
		}
	}
}

// xTerminals are the terminals of the generated classes for the word x, CORE.tpm's repetition operator.
func xTerminals(t *testing.T, src string) []string {
	t.Helper()
	g := generateFrom(t, src)
	var ts []string
	for _, d := range g.Classes {
		if k := d.Key; k.Kind != nil && *k.Kind == lexer.Word && k.Text != nil && *k.Text == "x" && (k.Prev1 != nil || k.Prev2 != nil) && !slices.Contains(ts, d.Terminal) {
			ts = append(ts, d.Terminal)
		}
	}
	slices.Sort(ts)
	return ts
}

// TestGeneratorXTerminalFromCOREClass: x's terminal, on each neighbour where toke.c reads x as the operator, is the
// one CORE.tpm's `x :infix(MUL)` derives, so declaring x in another class moves it.
func TestGeneratorXTerminalFromCOREClass(t *testing.T) {
	src := coreSource(t)
	if got := xTerminals(t, src); !slices.Contains(got, "MULOP") || slices.Contains(got, "ADDOP") {
		t.Fatalf("x as CORE.tpm declares it derives %v, want MULOP among them", got)
	}
	moved := strings.ReplaceAll(src, "multi sub x :infix(MUL)", "multi sub x :infix(ADD)")
	if moved == src {
		t.Fatal("moving x to ADD changed nothing")
	}
	if got := xTerminals(t, moved); !slices.Contains(got, "ADDOP") || slices.Contains(got, "MULOP") {
		t.Errorf("x declared :infix(ADD) derives %v, want ADDOP and no MULOP", got)
	}
}

// TestGeneratorBuiltinsFromCORE: a builtin's classes come from the sub CORE.tpm declares, its shape and whether it takes
// a block first, never from a list of spellings: a sub added to a copy of CORE.tpm is classed by its shape, and `any`
// without its `Code \&block` is a list operator like any other.
func TestGeneratorBuiltinsFromCORE(t *testing.T) {
	src := coreSource(t)
	added := src + "\nsub frobnicate (Scalar $x) Str;\nsub frobnicated () Str;\nsub frobnicating (Scalar $x, List @rest) Str;\n"
	unblocked := strings.Replace(src, "sub any (Code \\&block, List @list)", "sub any (List @list)", 1)
	if unblocked == src {
		t.Fatal("dropping any's block changed nothing")
	}
	for _, c := range []struct {
		src, name string
		want      []string
	}{
		{src, "any", []string{"BLKLSTOP", "FUNC"}},
		{src, "lc", []string{"FUNC1", "UNIOP"}},
		{src, "join", []string{"FUNC", "LSTOP"}},
		{src, "sort", []string{"FUNC", "LSTOP"}},
		{src, "not", []string{"FUNC1", "NOTOP"}},
		{src, "return", []string{"LSTOP"}},
		{src, "__FILE__", []string{"FUNC0OP"}},
		{src, "__CLASS__", []string{"FUNC0"}},
		{added, "frobnicate", []string{"FUNC1", "UNIOP"}},
		{added, "frobnicated", []string{"FUNC0"}},
		{added, "frobnicating", []string{"FUNC", "LSTOP"}},
		{unblocked, "any", []string{"FUNC", "LSTOP"}},
	} {
		if got := wordTerminals(generateFrom(t, c.src), c.name); !slices.Equal(got, c.want) {
			t.Errorf("%s derives %v, want %v", c.name, got, c.want)
		}
	}
}

// TestBoundSubsNameCORESubs: each builtin binding derives its terminal, and one naming a sub CORE.tpm does not declare
// refuses the derivation by name.
func TestBoundSubsNameCORESubs(t *testing.T) {
	src := coreSource(t)
	levels, builtins := levelsOf(t, src), builtinsOf(t, src)
	n := 0
	for _, b := range grammar.BoundTerminals() {
		if b.Fixity != "sub" {
			continue
		}
		n++
		if got := wordTerminals(generateFrom(t, src), b.Name); !slices.Equal(got, []string{b.Terminal}) {
			t.Errorf("sub %s derives %v, bound to %s alone", b.Name, got, b.Terminal)
		}
		without := slices.DeleteFunc(slices.Clone(builtins), func(s grammar.COREBuiltin) bool { return s.Name == b.Name })
		want := fmt.Sprintf("%s is bound to sub %s, which CORE.tpm does not declare", b.Terminal, b.Name)
		if _, _, err := grammar.GenerateCORE(levels, without); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("without sub %s: error %v, want %q", b.Name, err, want)
		}
	}
	if n != 5 {
		t.Errorf("%d subs are bound, want the 5 perigrin ruled", n)
	}
}
