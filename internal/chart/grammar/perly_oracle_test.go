// ABOUTME: Tests that the sync test's perly.y oracle, recorded by offline/perly-oracle.sh, says what perly.go's lists say.
// ABOUTME: Its subject is the hand-kept lists, so it goes when they do and the oracle becomes their record.

package grammar

import (
	"maps"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/lexer"
)

// TestPerlyOracleMatchesHandKeptLists: testdata/perly/precedence.txt is perlyPrecedence's levels, and
// operator-terminals.txt gives each spelling the terminals perly.go's declared classes keyed on that text give it, and no
// other spelling: nothing is lost when the lists are deleted.
func TestPerlyOracleMatchesHandKeptLists(t *testing.T) {
	prec, err := os.ReadFile("testdata/perly/precedence.txt")
	if err != nil {
		t.Fatal(err)
	}
	got, err := ParseLevels(string(prec))
	if err != nil {
		t.Fatal(err)
	}
	want, err := ParseLevels(perlyPrecedence)
	if err != nil {
		t.Fatal(err)
	}
	if len(want) != 32 || !reflect.DeepEqual(got, want) {
		t.Errorf("testdata/perly/precedence.txt's %d levels are not perlyPrecedence's %d", len(got), len(want))
	}
	data, err := os.ReadFile("testdata/perly/operator-terminals.txt")
	if err != nil {
		t.Fatal(err)
	}
	oracle := map[string]string{}
	for _, l := range strings.Split(strings.TrimSuffix(string(data), "\n"), "\n") {
		text, ts, _ := strings.Cut(l, "\t")
		oracle[text] = ts
	}
	declared := map[string][]string{}
	for _, d := range slices.Concat(perlyBaseClasses, perlyOperatorClasses) {
		k := d.Key
		if k.Text != nil && k.Kind != nil && (*k.Kind == lexer.Operator || *k.Kind == lexer.Word) && !slices.Contains(declared[*k.Text], d.Terminal) {
			declared[*k.Text] = append(declared[*k.Text], d.Terminal)
		}
	}
	if len(declared) < 300 {
		t.Fatalf("perly.go's lists key %d spellings; they read nothing", len(declared))
	}
	for _, text := range slices.Sorted(maps.Keys(declared)) {
		if w := strings.Join(slices.Sorted(slices.Values(declared[text])), " "); oracle[text] != w {
			t.Errorf("%q: the oracle gives %q, perly.go's lists %q", text, oracle[text], w)
		}
	}
	for text := range oracle {
		if declared[text] == nil {
			t.Errorf("%q: the oracle gives %q, which perly.go's lists do not key", text, oracle[text])
		}
	}
}
