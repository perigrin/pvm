// ABOUTME: Tests the committed derivation's loader and its keying: a bad file fails loudly by name, and ids never key it.
// ABOUTME: The fixed-point and CORE.tpm tests, which read CORE.tpm through tpm, are in derivation_core_test.go.

package grammar

import (
	"bytes"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

// TestCommittedDerivationRejectsMissingOrCorrupt: a missing, empty, truncated or corrupt derivation is an error naming
// the file, and nothing is returned in its place, the generator's output least of all (M1a amendment §2.2, "Recovery").
func TestCommittedDerivationRejectsMissingOrCorrupt(t *testing.T) {
	good, err := CommittedDerivation()
	if err != nil {
		t.Fatalf("the committed derivation does not load: %v", err)
	}
	text := good.Text()
	if d, err := LoadDerivation(fstest.MapFS{"d.json": {Data: text}}, "d.json"); err != nil || !bytes.Equal(d.Text(), text) {
		t.Fatalf("the committed derivation does not read back as itself: %v", err)
	}
	unknown := bytes.Replace(text, []byte(`"Terminal":`), []byte(`"Terminl":`), 1)
	ids := bytes.Replace(text, []byte(`"Key":{`), []byte(`"Key":{"Terminals":[3],`), 1)
	for _, c := range []struct {
		name string
		fsys fstest.MapFS
	}{
		{"missing", fstest.MapFS{}},
		{"empty", fstest.MapFS{"d.json": {Data: nil}}},
		{"truncated", fstest.MapFS{"d.json": {Data: text[:len(text)/2]}}},
		{"truncated at a line", fstest.MapFS{"d.json": {Data: text[:bytes.LastIndex(text[:len(text)-2], []byte("\n"))+1]}}},
		{"not JSON", fstest.MapFS{"d.json": {Data: []byte("%left OROP # perly.y:154\n")}}},
		{"an unknown field", fstest.MapFS{"d.json": {Data: unknown}}},
		{"terminal ids", fstest.MapFS{"d.json": {Data: ids}}},
		{"no levels", fstest.MapFS{"d.json": {Data: []byte(`{"classes":[{"Terminal":"X"}],"levels":[],"rulePrec":[],"refused":[]}`)}}},
	} {
		d, err := LoadDerivation(c.fsys, "d.json")
		if err == nil || d != nil || !strings.Contains(err.Error(), "d.json") {
			t.Errorf("%s: LoadDerivation = %v, %v; want no derivation and an error naming d.json", c.name, d != nil, err)
		}
	}
}

// TestCommittedDerivationKeyedByName: the derivation names terminals and rules, never a symbol id, so a rule added to
// the grammar, ahead of every other and so moving every id, leaves it unchanged, and its precedences land on the same
// rules of the extended grammar (R16).
func TestCommittedDerivationKeyedByName(t *testing.T) {
	d, err := CommittedDerivation()
	if err != nil {
		t.Fatal(err)
	}
	g, _, err := d.Grammar()
	if err != nil {
		t.Fatal(err)
	}
	// A rule ahead of every other moves every rule's id by one.
	added := Rule{LHS: g.G1[0].LHS, RHS: []Symbol{{Kind: Name, Text: "KW_PACKAGE"}, {Kind: Name, Text: "PERLY_SEMICOLON"}}}
	extended := append([]Rule{added}, g.G1...)
	re, err := derivationOf(extended, d.Classes, d.Levels, d.Refused)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(re.Text(), d.Text()) {
		t.Error("adding a rule to the grammar changed the derivation")
	}
	for _, c := range d.Classes {
		if c.Key.Terminals != nil {
			t.Fatalf("class of %s keys terminal ids %v", c.Terminal, c.Key.Terminals)
		}
	}
	// Precedences land by name: every rule of the extended grammar carries what the same rule carries in g.
	byText := map[string]string{}
	for _, r := range g.G1 {
		byText[ruleKey(r)] = r.Prec
	}
	n := 0
	for _, r := range extended[1:] {
		if byText[ruleKey(r)] != r.Prec {
			t.Errorf("%s carries %q, the derivation %q", ruleKey(r), r.Prec, byText[ruleKey(r)])
		}
		if r.Prec != "" {
			n++
		}
	}
	if n != len(d.RulePrec) || n == 0 {
		t.Errorf("%d rules carry a %%prec, the derivation names %d", n, len(d.RulePrec))
	}
}

// TestRuleKeysNameEachTableRule: RuleKeys's key r names table rule r, by its text, and apart from every other, the
// committed grammar's two rules of one text included, and a sequence rule's two expansions as the rules they are.
func TestRuleKeysNameEachTableRule(t *testing.T) {
	g, _, err := Committed()
	if err != nil {
		t.Fatal(err)
	}
	tab, err := BuildTables(g)
	if err != nil {
		t.Fatal(err)
	}
	keys := RuleKeys(g)
	if len(keys) != len(tab.Rules) {
		t.Fatalf("%d keys for %d rules", len(keys), len(tab.Rules))
	}
	seen := map[string]bool{}
	for r, k := range keys {
		var rhs []string
		for _, x := range tab.Rules[r].RHS {
			rhs = append(rhs, tab.Symbols[x].Name)
		}
		if text, _, _ := strings.Cut(k, " # "); text != tab.Symbols[tab.Rules[r].LHS].Name+" ::= "+strings.Join(rhs, " ") {
			t.Errorf("key %d is %q, which names no text of table rule %d", r, k, r)
		}
		if seen[k] {
			t.Errorf("rule %d's key %q names another rule too", r, k)
		}
		seen[k] = true
	}
	for _, k := range []string{"term ::= term ARROW CAST_STAR # perly.y:1650", "term ::= term ARROW CAST_STAR # perly.y:1659"} {
		if !seen[k] {
			t.Errorf("no rule is %q", k)
		}
	}
	toy := &Grammar{G1: []Rule{
		{LHS: "S", RHS: []Symbol{{Kind: Name, Text: "a"}}, Seq: Star, Cite: "perly.y:1"},
		{LHS: "T", RHS: []Symbol{{Kind: Name, Text: "a"}}, Seq: Plus, Cite: "perly.y:2, fitted: x"},
	}}
	want := []string{"S ::=  # perly.y:1", "S ::= S a # perly.y:1", "T ::= a # perly.y:2", "T ::= T a # perly.y:2"}
	if got := RuleKeys(toy); !slices.Equal(got, want) {
		t.Errorf("the toy's keys are %q, want %q", got, want)
	}
}
