// ABOUTME: Tests what New derives, embedded at build: it equals a fresh build's derivation, byte for byte, in make test.
// ABOUTME: And the recognizer loaded from it recognizes as the fresh one does.

package recognize

import (
	"bytes"
	"testing"

	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/lex"
)

// embeddedFile is the embedded file name, or the test fails.
func embeddedFile(t testing.TB, name string) []byte {
	t.Helper()
	data, err := grammar.Embedded(name)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// TestEmbeddedDerivationMatchBuild: the embedded derivation loads as what New derives over a fresh Generate of the
// committed grammar: the grammar-only tables, perly.y's precedence and the judgement read from it. A recognizer over
// the embedded tables with it loaded writes the fresh one's bytes, as this process writes both (gob numbers a type in
// the order a process first writes it), and recognizes as the fresh one does. It is not skipped under -short, so make
// test holds it to the build (M1a §4.3, A7).
func TestEmbeddedDerivationMatchBuild(t *testing.T) {
	fresh := committedTables(t)
	r := New(fresh, Options{})
	want, err := EncodeJudged(r)
	if err != nil {
		t.Fatal(err)
	}
	got := embeddedFile(t, grammar.EmbeddedJudgedFile)
	tab, err := loadPerly(embeddedFile(t, grammar.EmbeddedTablesFile), got)
	if err != nil {
		t.Fatal(err)
	}
	p, err := DecodeJudged(tab, grammar.EmbeddedJudgedFile, got)
	if err == nil {
		t.Fatalf("a second load beside the same tables is not refused, precedence %p", p)
	}
	loaded, err := NewJudged(tab, grammar.Derived(tab, noExplicit).j.p, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if again, err := EncodeJudged(loaded); err != nil || !bytes.Equal(again, want) {
		t.Fatalf("the embedded %s differs from a fresh build's (%v): run make chart-tables and commit what it writes", grammar.EmbeddedJudgedFile, err)
	}
	for _, src := range []string{"my $x = 1 + 2 * 3 ** -4;", "$a <=> $b <=> $c;", "print 1 .. 2 .. 3;", "-(1 + 2);",
		"foo $x, sub { $_[0] } or die;", "if (1) { $x = $y ? 1 : 2 } else { @a = map { $_ } @b }"} {
		sf, _ := lex.Lex([]byte(src), fresh.Tokens)
		sl, _ := lex.Lex([]byte(src), tab.Tokens)
		if a, b := outcome(t, r, lex.Linear(sf)), outcome(t, loaded, lex.Linear(sl)); a != b {
			t.Errorf("%q: the loaded recognizer's chart differs from the fresh one's:\n%s\n%s", src, b, a)
		}
	}
}
