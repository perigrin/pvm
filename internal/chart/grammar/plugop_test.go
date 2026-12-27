// ABOUTME: Tests LibraryTerminal on the chart's level order: a library operator's class or level to its PLUGIN_* terminal.
// ABOUTME: The order is the loader's (tpm.LibraryLevels), read through a library declared in memory; perl's <= sets each threshold.

package grammar_test

import (
	"testing"
	"testing/fstest"

	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/declarations"
)

// buckets are perl.h's buckets in order, each with its class and the anchor grammar.PlugopAnchors names for it.
var buckets = []struct{ class, anchor, terminal string }{
	{"LOW", "", "PLUGIN_LOW_OP"},
	{"LOGICAL_OR_LOW", "or", "PLUGIN_LOGICAL_OR_LOW_OP"},
	{"LOGICAL_AND_LOW", "and", "PLUGIN_LOGICAL_AND_LOW_OP"},
	{"ASSIGN", "=", "PLUGIN_ASSIGN_OP"},
	{"LOGICAL_OR", "||", "PLUGIN_LOGICAL_OR_OP"},
	{"LOGICAL_AND", "&&", "PLUGIN_LOGICAL_AND_OP"},
	{"REL", "==", "PLUGIN_REL_OP"},
	{"ADD", "+", "PLUGIN_ADD_OP"},
	{"MUL", "*", "PLUGIN_MUL_OP"},
	{"POW", "**", "PLUGIN_POW_OP"},
	{"HIGH", "", "PLUGIN_HIGH_OP"},
}

// plugOps declares an operator at each of perl's buckets, by class or by relation, as testdata/libops's My::Ops does,
// and two at classes XS::Parse::Infix names and perl.h does not, which the chart's order places between two anchors:
// RELATION at <'s level, between =='s and +'s, and MATCHRE at =~'s, between *'s and **'s. Not My::Ops itself, which
// declares neither of those two (the loader's reading of My::Ops is TestLoaderReadsLibopsFixture's).
const plugOps = `package Plug::Ops;

sub lowop :infix(LOW) :looser(or) (Num $x, Num $y) Num;
sub orlow :infix(LOGICAL_OR_LOW) (Num $x, Num $y) Num;
sub andlow :infix(LOGICAL_AND_LOW) (Num $x, Num $y) Num;
sub assign :infix(ASSIGN) (Num $x, Num $y) Num;
sub oror :infix(LOGICAL_OR) (Num $x, Num $y) Num;
sub andand :infix(LOGICAL_AND) (Num $x, Num $y) Num;
sub same :infix(EQUALITY) (Num $x, Num $y) Num;
sub plus :infix(ADD) (Num $x, Num $y) Num;
sub mul :infix(MUL) (Num $x, Num $y) Num;
sub pow :infix(POW) (Num $x, Num $y) Num;
sub high :infix(HIGH) :tighter(**) :looser(++) (Num $x, Num $y) Num;
sub rel :infix(RELATION) (Num $x, Num $y) Num;
sub match :infix(MATCHRE) (Num $x, Num $y) Num;
`

// libops are Plug::Ops's operators as the chart's loader places them in the chart's order (tpm.LibraryLevels), by name.
func libops(t *testing.T) map[string]grammar.LibraryLevel {
	t.Helper()
	t.Cleanup(declarations.OverlayDeclarations(fstest.MapFS{"declarations/Plug/Ops.tpm": {Data: []byte(plugOps)}}))
	res := load.Load([]byte("use Plug::Ops;\n"))
	if len(res.Refused) > 0 {
		t.Fatalf("the loader refuses Plug::Ops: %v", res.Refused)
	}
	out := map[string]grammar.LibraryLevel{}
	for _, op := range res.Operators {
		out[op.Name] = op.Level
	}
	if len(out) == 0 {
		t.Fatal("the loader places none of Plug::Ops's operators")
	}
	return out
}

// TestPlugopLevelBoundaries, on the chart's level order: a level exactly on a threshold (its anchor's level) maps to
// that threshold's bucket, the level just looser, where it is no other anchor's, to the same bucket, and the level just
// tighter to the next; past the last anchor is HIGH. A class perl names maps to its bucket whatever the level. Each of
// Plug::Ops's operators, placed by the loader, takes the bucket of the class or the level it declares.
func TestPlugopLevelBoundaries(t *testing.T) {
	ops := libops(t)
	anchors := ops["plus"].Anchors
	if got, want := len(anchors), len(grammar.PlugopAnchors()); got != want {
		t.Fatalf("the chart's order places %d of the %d anchors: %v", got, want, anchors)
	}
	var anchored []int
	for i, b := range buckets {
		if b.anchor != "" {
			anchored = append(anchored, i)
		}
	}
	for j, i := range anchored {
		b := buckets[i]
		a := anchors[b.anchor]
		next := "PLUGIN_HIGH_OP"
		if j+1 < len(anchored) {
			next = buckets[anchored[j+1]].terminal
		}
		cases := map[int]string{a: b.terminal, a + 1: next}
		if j == 0 || anchors[buckets[anchored[j-1]].anchor] < a-1 { // the order is dense: a level looser may be an anchor's
			cases[a-1] = b.terminal
		}
		for level, want := range cases {
			if got := grammar.LibraryTerminal(grammar.LibraryLevel{Level: level, Anchors: anchors}); got != want {
				t.Errorf("level %d (%s's is %d): got %s, want %s", level, b.anchor, a, got, want)
			}
		}
	}
	for _, b := range buckets {
		if got := grammar.LibraryTerminal(grammar.LibraryLevel{Class: b.class, Level: 1 << 20, Anchors: anchors}); got != b.terminal {
			t.Errorf(":infix(%s): got %s, want %s", b.class, got, b.terminal)
		}
	}
	if got := grammar.LibraryTerminal(grammar.LibraryLevel{Level: anchors["or"] - 1, Anchors: anchors}); got != "PLUGIN_LOGICAL_OR_LOW_OP" {
		t.Errorf("a level below or's, placed by relation: got %s, want PLUGIN_LOGICAL_OR_LOW_OP", got)
	}
	for name, want := range map[string]string{
		"lowop": "PLUGIN_LOW_OP", "orlow": "PLUGIN_LOGICAL_OR_LOW_OP", "andlow": "PLUGIN_LOGICAL_AND_LOW_OP",
		"assign": "PLUGIN_ASSIGN_OP", "oror": "PLUGIN_LOGICAL_OR_OP", "andand": "PLUGIN_LOGICAL_AND_OP",
		"same": "PLUGIN_REL_OP", "plus": "PLUGIN_ADD_OP", "mul": "PLUGIN_MUL_OP", "pow": "PLUGIN_POW_OP",
		"high": "PLUGIN_HIGH_OP",
		// The parity limit and LibraryTerminal's shortcut: a level strictly between two anchors takes the upper one's
		// bucket, so RELATION's < is read above REL.
		"rel": "PLUGIN_ADD_OP", "match": "PLUGIN_POW_OP",
	} {
		if l, ok := ops[name]; !ok {
			t.Errorf("the loader places no %s", name)
		} else if got := grammar.LibraryTerminal(l); got != want {
			t.Errorf("%s at level %d: got %s, want %s", name, l.Level, got, want)
		}
	}
}
