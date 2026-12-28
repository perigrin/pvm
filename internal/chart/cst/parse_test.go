// ABOUTME: Tests Parse, the consumer's entry: it is the SPPF NewSPPF gives over forest.Parse's forest, a refusal is
// ABOUTME: nil and the chart's reason, and the scope the caller passes, the loader's, reaches the parse.

package cst

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/load"
)

// shape is every node reachable from s's root, root first, as its symbol, span and readings' rules.
func shape(s *SPPF) []string {
	var out []string
	for _, n := range nodes(s) {
		line := n.Symbol() + " " + fmt.Sprint(n.Span())
		for r := range n.Readings() {
			line += " | " + n.Rule(r)
		}
		out = append(out, line)
	}
	return out
}

// TestParseIsTheConsumerEntry: Parse is the view NewSPPF gives over forest.Parse's forest of the same source and
// scope, node for node; a refused source is a nil SPPF and the chart's refusal; and the loader's scope, passed by the
// caller, reaches the parse, so a source an import changes reads differently under it than under a zero scope.
func TestParseIsTheConsumerEntry(t *testing.T) {
	for _, src := range sources {
		s, ref, err := Parse([]byte(src), forest.Scope{})
		if err != nil || s == nil {
			t.Fatalf("Parse(%q) = %v, %+v, %v; want an SPPF", src, s, ref, err)
		}
		if got, want := shape(s), shape(view(t, src)); !slices.Equal(got, want) {
			t.Errorf("Parse(%q) is not NewSPPF's view over forest.Parse's forest:\n got %q\nwant %q", src, got, want)
		}
	}
	s, ref, err := Parse([]byte("my $x = ;;) ("), forest.Scope{})
	if err != nil || s != nil || ref.Reason == "" {
		t.Errorf("a refused source gave %v, %+v, %v; want nil, the chart's refusal and no error", s, ref, err)
	}
	src := []byte(scoped)
	plain, _, err := Parse(src, forest.Scope{})
	if err != nil || plain == nil {
		t.Fatalf("Parse(%q) under a zero scope: %v, %v", scoped, plain, err)
	}
	loaded, _, err := Parse(src, load.Load(src).Scope())
	if err != nil || loaded == nil {
		t.Fatalf("Parse(%q) under the loader's scope: %v, %v", scoped, loaded, err)
	}
	if slices.Equal(shape(plain), shape(loaded)) {
		t.Errorf("Parse(%q) reads the same under the loader's scope as under a zero scope; the scope did not reach it", scoped)
	}
}

// scoped is a source whose readings an import the loader reads changes.
const scoped = "use Scalar::Util qw(blessed); blessed $x, 1;"

// TestParseFromAsks: ParseFrom ends with the error stop gives.
func TestParseFromAsks(t *testing.T) {
	over := errors.New("over")
	s, _, err := ParseFrom(nil, []byte(strings.Repeat("$x = $x + 1;\n", 100)), forest.Scope{}, func() error { return over })
	if s != nil || err != over {
		t.Errorf("%v, %v; want the error alone", s, err)
	}
}
