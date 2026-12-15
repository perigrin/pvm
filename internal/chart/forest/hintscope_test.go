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

// TestResolveHintEndsAtModuleFileEnd: a use at a loaded module's top level sets a hint (feature try) and a lexical
// export (trim) in the scope compiling that module's file, which ends at the file's end, so neither reaches the file
// that loads it. perl 5.42.0, HM.pm as below on -I: `use HM; trim 1;` is "Number found where operator expected" and
// `use HM; try { 1 } catch ($e) { 2 }` a syntax error, where each with its own use in the loading file is accepted.
// The hint is held at the loader's result, which brings the loading file none of HM's: the lexer marks every feature
// "maybe" after a use it cannot read, so try's verdict after `use HM;` waits on resolve settling maybes from the
// module's tags (01a27252), and the rows parse only the lexical export.
func TestResolveHintEndsAtModuleFileEnd(t *testing.T) {
	dir := t.TempDir()
	const hm = "package HM;\nuse builtin qw(trim);\nuse feature 'try';\nno warnings;\nsub import {}\n1;\n"
	if err := os.WriteFile(filepath.Join(dir, "HM.pm"), []byte(hm), 0o644); err != nil {
		t.Fatal(err)
	}
	tab := committed(t)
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
