// ABOUTME: Tests that the loader takes a shipped .tpm's facts from what is embedded only where the text is the shipped one's.
// ABOUTME: What one load does with the facts is not seen by the next.

package load

import (
	"maps"
	"reflect"
	"testing"

	"tamarou.com/pvm/internal/chart/tpm"
	"tamarou.com/pvm/internal/declarations"
)

// TestOwnTpmIsReadFromItsText: a .tpm in place of a shipped one, by another text, gives what that text declares, of a
// module and of CORE.
func TestOwnTpmIsReadFromItsText(t *testing.T) {
	own := map[string]string{
		"Carp": "package Carp;\nsub mine :export :prototype($) (Str $x) Int;\n",
		"CORE": "package CORE;\nsub push :prototype($) (Str $x) Int;\n",
	}
	s := newSession(INC{}, func(name string) ([]byte, bool) { return []byte(own[name]), own[name] != "" })
	res := s.load([]byte("use Carp;\n"))
	if got := decls(res, "mine"); len(got) != 1 || got[0].Prototype != "($)" {
		t.Errorf("use Carp brings %+v, want mine of the Carp.tpm given", res.Decls)
	}
	if got := decls(res, "croak"); len(got) != 0 {
		t.Errorf("use Carp brings the shipped Carp.tpm's %+v", got)
	}
	if got := s.coreProtos(); !maps.Equal(got, map[string]string{"push": "($)"}) {
		t.Errorf("CORE's prototypes are %v, want those of the CORE.tpm given", got)
	}
}

// TestShippedFactsAreEachLoadsOwn: what a load, or a caller, changes in a shipped .tpm's facts is not in the next one's.
func TestShippedFactsAreEachLoadsOwn(t *testing.T) {
	src, ok := declarations.DeclarationFile("Carp")
	if !ok {
		t.Fatal("Carp.tpm is not shipped")
	}
	const use = "use Carp; BEGIN { *Carp::croak = sub ($$) { 1 } }\ncroak 1, 2;\n"
	first := newSession(INC{}, declarations.DeclarationFile).load([]byte(use))
	if second := newSession(INC{}, declarations.DeclarationFile).load([]byte(use)); !reflect.DeepEqual(first.Decls, second.Decls) || !reflect.DeepEqual(first.Defined, second.Defined) {
		t.Errorf("a second load gives %+v, %+v, and the first gave %+v, %+v", second.Decls, second.Defined, first.Decls, first.Defined)
	}
	want, err := tpm.ReadFacts(src)
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		got, err := tpm.DeclaredFacts(src)
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("Carp.tpm's facts are not its own any more (%v)", err)
		}
		p := got.Packages["Carp"]
		p.Protos["croak"], p.Exports[0] = "()", "changed"
		p.Signatures["croak"][0].Returns++
		clear(p.Tags)
	}
}
