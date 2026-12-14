// ABOUTME: Tests that a leading UTF-8 byte order mark is dropped before the loader scans a file or a module, as perl does.
// ABOUTME: A BOM file's package and use statements read as they do without the mark, every position three bytes on.

package load

import (
	"reflect"
	"slices"
	"testing"

	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/recognize"
)

// scopeOf is Load's scope for src, as the ratchet's chartScope builds one: each declaration and library operator from
// its position, in its package.
func scopeOf(src []byte, dirs ...string) (forest.Scope, *Result) {
	res := Load(src, dirs...)
	var sc forest.Scope
	for _, d := range res.Decls {
		sc.Imports = append(sc.Imports, forest.Import{Name: d.Name, Prototype: d.Prototype, PrototypeKnown: d.PrototypeKnown,
			Lexical: d.Lexical, Pos: d.Pos, Package: d.Package})
	}
	for _, op := range res.Operators {
		sc.LibraryOperators = append(sc.LibraryOperators, forest.LibraryOperator{Name: op.Name, Level: op.Level, Pos: op.Pos})
	}
	return sc, res
}

// shifted is ds with every position three bytes on, the width of a byte order mark.
func shifted(ds []Decl) []Decl {
	out := slices.Clone(ds)
	for i := range out {
		out[i].Pos += 3
	}
	return out
}

// TestLoadBOMPackageAndUse: under a leading byte order mark, `package Foo` on the first line is still a package
// statement, so the use after it imports into Foo, and the file parses under the loader's scope as it does without the
// mark. perl 5.42.0 drops the mark (toke.c swallow_bom), accepts the file and defines &Foo::max.
func TestLoadBOMPackageAndUse(t *testing.T) {
	tab, err := recognize.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	plain := "package Foo; use List::Util qw(max); my @x = (max 1, 2), 3;\n"
	marked := "\xef\xbb\xbf" + plain
	psc, pres := scopeOf([]byte(plain))
	msc, mres := scopeOf([]byte(marked))
	i := slices.IndexFunc(mres.Decls, func(d Decl) bool { return d.Name == "max" })
	if i < 0 || mres.Decls[i].Package != "Foo" {
		t.Fatalf("with the mark, max is not imported into Foo: %+v", mres.Decls)
	}
	if got, want := mres.Decls, shifted(pres.Decls); !reflect.DeepEqual(got, want) {
		t.Errorf("the declarations with the mark\n%+v\nare not those without it, three bytes on\n%+v", got, want)
	}
	pf, pref := forest.Parse(tab, []byte(plain), psc)
	mf, mref := forest.Parse(tab, []byte(marked), msc)
	if pf == nil || mf == nil {
		t.Fatalf("refused without the mark %v (%+v), with it %v (%+v)", pf == nil, pref, mf == nil, mref)
	}
	if pf.Readings != mf.Readings || len(pf.Nodes) != len(mf.Nodes) {
		t.Errorf("readings %+v and %d nodes with the mark, %+v and %d without", mf.Readings, len(mf.Nodes), pf.Readings, len(pf.Nodes))
	}
}

// TestLoadBOMModule: a module whose source opens with a byte order mark is read as perl 5.42.0 reads it: `package
// Heart` on its first line is its package, so the max its use imports is Heart's, and Heart exports it beside beat,
// the file that uses it getting both as it does without the mark (perl -MO=Deparse gives `my(@x) = (&beat(1), 2);`
// and `my(@y) = &max(1, 2), '???';`).
func TestLoadBOMModule(t *testing.T) {
	const mod = "package Heart;\nuse List::Util qw(max);\nuse Exporter qw(import);\nour @EXPORT = qw(beat max);\nsub beat ($) { $_[0] }\n1;\n"
	src := []byte("use Heart; my @x = (beat 1, 2); my @y = (max 1, 2), 3;\n")
	plain := Load(src, modules(t, map[string]string{"Heart.pm": mod}))
	marked := Load(src, modules(t, map[string]string{"Heart.pm": "\xef\xbb\xbf" + mod}))
	i := slices.IndexFunc(plain.Decls, func(d Decl) bool { return d.Name == "beat" })
	if i < 0 || plain.Decls[i].Prototype != "($)" {
		t.Fatalf("without the mark, beat is not imported with prototype ($): %+v", plain.Decls)
	}
	if !reflect.DeepEqual(marked.Decls, plain.Decls) || len(marked.Unread) != len(plain.Unread) {
		t.Errorf("with the mark the module gives\n%+v (unread %+v)\nwithout it\n%+v (unread %+v)", marked.Decls, marked.Unread, plain.Decls, plain.Unread)
	}
}
