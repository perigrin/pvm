// ABOUTME: resolve under the loader's facts where a loaded module's own use sets a hint or a lexical export.
// ABOUTME: Such a hint is the module file's, ending at that file's end, so it never reaches the file that loads it.

package forest_test

import (
	"os"
	"path/filepath"
	"testing"

	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/load"
)

// TestResolveHintEndsAtModuleFileEnd: a use at a loaded module's top level sets a hint and a lexical export in the
// scope compiling that module's file, which ends at the file's end, so neither reaches the file that loads it. HM
// uses X, whose import turns feature try on in the compiling scope (a hint the loader tags), and builtin's trim.
// perl 5.42.0, both on -I: `use X; try { 1 } catch ($e) { 2 }` is accepted and `use HM; try { 1 } catch ($e) { 2 }`
// is a syntax error; `use HM; trim 1;` is "Number found where operator expected" and `use HM; use builtin qw(trim);
// trim 1;` is accepted. The hint is held at the loader's result, with `use X;` the control that it records X's hint:
// the lexer marks every feature "maybe" after a use it cannot read, so try's verdict after `use HM;` waits on resolve
// settling maybes from the module's tags (01a27252).
func TestResolveHintEndsAtModuleFileEnd(t *testing.T) {
	dir := t.TempDir()
	for name, src := range map[string]string{
		"X.pm":  "package X;\nsub import { require feature; feature->import('try') }\n1;\n",
		"HM.pm": "package HM;\nuse X;\nuse builtin qw(trim);\nsub import {}\n1;\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	tab := committed(t)
	if res := load.Load([]byte("use X;"), dir); len(res.Hints) == 0 {
		t.Fatalf("use X;: no hint recorded, so the check below could not fail; unread %+v", res.Unread)
	}
	if res := load.Load([]byte("use HM;"), dir); len(res.Hints) > 0 || len(res.Decls) > 0 {
		t.Errorf("use HM;: HM's own hints or lexical exports reach the loading file: hints %+v, decls %+v", res.Hints, res.Decls)
	}
	for src, accepted := range map[string]bool{
		"use HM; trim 1;":                       false,
		"use HM; use builtin qw(trim); trim 1;": true,
	} {
		res := load.Load([]byte(src), dir)
		var scope forest.Scope
		for _, d := range res.Decls {
			scope.Imports = append(scope.Imports, forest.Import{Name: d.Name, Prototype: d.Prototype,
				PrototypeKnown: d.PrototypeKnown, Lexical: d.Lexical, Pos: d.Pos, Package: d.Package})
		}
		if f, ref := forest.Parse(tab, []byte(src), scope); (f != nil) != accepted {
			t.Errorf("%q: accepted %v (%+v) under %+v, perl 5.42.0 -c accepts %v", src, f != nil, ref, scope, accepted)
		}
	}
}
