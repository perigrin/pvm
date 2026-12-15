// ABOUTME: resolve under the loader's own facts for use subs: a predeclared name is a list operator from the use's end.
// ABOUTME: An external test package, so that it reads the loader's facts as the ratchet's chartScope converts them.

package forest_test

import (
	"sync"
	"testing"

	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/load"
)

var tables struct {
	once sync.Once
	tab  *grammar.Tables
	err  error
}

// committed is the committed perly.y's tables, built once.
func committed(t *testing.T) *grammar.Tables {
	t.Helper()
	tables.once.Do(func() {
		g, ref, err := grammar.Committed()
		if err == nil {
			tables.tab, err = grammar.Generate(g, ref)
		}
		tables.err = err
	})
	if tables.err != nil {
		t.Fatal(tables.err)
	}
	return tables.tab
}

// loaderVerdicts holds each row, parsed under the loader's facts over it (each declaration from its position, in its
// package), to perl 5.42.0's perl -c verdict.
func loaderVerdicts(t *testing.T, rows map[string]bool) {
	t.Helper()
	tab := committed(t)
	for src, accepted := range rows {
		var scope forest.Scope
		for _, d := range load.Load([]byte(src)).Decls {
			scope.Imports = append(scope.Imports, forest.Import{Name: d.Name, Prototype: d.Prototype,
				PrototypeKnown: d.PrototypeKnown, Lexical: d.Lexical, Pos: d.Pos, Package: d.Package})
		}
		if f, ref := forest.Parse(tab, []byte(src), scope); (f != nil) != accepted {
			t.Errorf("%q: accepted %v (%+v) under %+v, perl 5.42.0 -c accepts %v", src, f != nil, ref, scope, accepted)
		}
	}
}

// TestResolveUseSubsFromLoader: resolve reads a name use subs predeclares as a list operator from the loader's fact
// alone, from the end of the use. perl 5.42.0: `perl -MO=Deparse -e 'use subs qw(foo); foo 1, 2;'` prints
// `foo(1, 2);`, and `foo 1, 2; use subs qw(foo);` is "Number found where operator expected".
func TestResolveUseSubsFromLoader(t *testing.T) {
	loaderVerdicts(t, map[string]bool{
		"use subs qw(foo); foo 1, 2;":            true,
		"use subs qw(foo bar); my @x = (bar 1);": true,
		"foo 1, 2; use subs qw(foo);":            false,
		"use subs qw(foo); bar 1, 2;":            false,
	})
}

// TestResolveUseSubsPackageScopedNotBlockScoped: use subs assigns a package's glob, so the name stays declared after
// the block it is in ends and is not declared in another package; a qualified name is prefixed by the package in force,
// as subs.pm 1.04's `*{"${callpack}::$sym"}` is. Each verdict is perl 5.42.0's perl -c.
func TestResolveUseSubsPackageScopedNotBlockScoped(t *testing.T) {
	loaderVerdicts(t, map[string]bool{
		"{ use subs qw(foo); } foo 1, 2;":                             true,
		"use subs qw(foo); package Q; foo 1, 2;":                      false,
		"use subs qw(foo); package Q; main::foo 1, 2;":                true,
		"package P; use subs qw(Foo::bar); package P::Foo; bar 1, 2;": true,
		"package P; use subs qw(Foo::bar); package Foo; bar 1, 2;":    false,
		`use subs "Foo'bar"; package Foo; bar 1, 2;`:                  true,
		`use subs "Foo'bar"; bar 1, 2;`:                               false,
		"package P; { use subs qw(foo); } foo 1, 2;":                  true,
	})
}
