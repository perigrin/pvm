// ABOUTME: Tests that a recognizer whose parse was stopped partway parses the next text as one never stopped does.
// ABOUTME: The stops are spread over the lexing, the recognition, the build and the resolving.

package forest_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/chart/recognize"
)

func TestStoppedRecognizerParsesOn(t *testing.T) {
	tab, err := recognize.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	src := []byte(strings.Repeat("sub f { my %h = (a => 1, b => $_[0] / 2); return $h{a} ? foo {$_} @_ : ($x) = split /,/, $y }\n", 8))
	stopped := errors.New("stopped")
	asked, at := 0, 0
	stop := lex.NewStop(func() error {
		if asked++; asked == at {
			return stopped
		}
		return nil
	})
	r := recognize.New(tab, recognize.Options{Stop: stop})
	parse := func(r *recognize.Recognizer) (f *forest.Forest, ref forest.Refusal, err error) {
		defer r.Stop().Caught(&err)
		f, ref = forest.ParseWith(tab, r, src, forest.Scope{})
		return f, ref, nil
	}
	want, ref, err := parse(recognize.New(tab, recognize.Options{}))
	if want == nil || err != nil {
		t.Fatal(ref, err)
	}
	if _, _, err := parse(r); err != nil {
		t.Fatal(err)
	}
	all := asked
	r = recognize.New(tab, recognize.Options{Stop: stop}) // whose intern table and cache the stopped parses fill
	for at = 1; at <= all; at += max(1, all/40) {
		asked = 0
		if _, _, err := parse(r); asked >= at && !errors.Is(err, stopped) {
			t.Fatalf("stopped at %d of %d: %v", at, all, err)
		}
		asked = at // a warm cache may have had the stopped parse ask fewer times and end
		got, ref, err := parse(r)
		if err != nil || got == nil || !slices.Equal(got.Nodes, want.Nodes) || !slices.Equal(got.Alts, want.Alts) {
			t.Fatalf("after a stop at %d of %d the forest is another: %v %v", at, all, ref, err)
		}
	}
	if all < 40 {
		t.Errorf("asked %d times, want more to stop at", all)
	}
}
