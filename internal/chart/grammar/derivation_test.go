// ABOUTME: Tests the committed derivation's loader and its keying: a bad file fails loudly by name, and ids never key it.
// ABOUTME: The fixed-point and CORE.tpm tests, which read CORE.tpm through tpm, are in derivation_core_test.go.

package grammar

import (
	"bytes"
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
