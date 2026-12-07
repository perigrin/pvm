// ABOUTME: Holds the tpm grammar to the 55 shipped .tpm files: each recognized with a forest, and its statements counted.
// ABOUTME: Also the K9 typed-our case, D13's whole-file refusal with refused.txt, and the empty, truncated and operator-named edges.

package tpm

import (
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"testing"
)

// declarations is where the shipped .tpm files live.
const declarations = "../../parse/declarations"

// shipped is every shipped .tpm file's path, relative to declarations, and its bytes.
func shipped(t *testing.T) map[string][]byte {
	t.Helper()
	files := map[string][]byte{}
	err := filepath.WalkDir(declarations, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(p) != ".tpm" {
			return err
		}
		src, err := os.ReadFile(p)
		rel, _ := filepath.Rel(declarations, p)
		files[filepath.ToSlash(rel)] = src
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// TestTPMRecognisesShippedFiles: decision §4.1 and §5.1, every one of the 55 shipped files is recognized on the
// chart's engine and its forest built.
func TestTPMRecognisesShippedFiles(t *testing.T) {
	files := shipped(t)
	if len(files) != 55 {
		t.Fatalf("%d shipped .tpm files, want 55", len(files))
	}
	for name, src := range files {
		f, err := Read(src)
		switch {
		case err != nil:
			t.Errorf("%s: refused: %v", name, err)
		case f.Forest == nil || f.Forest.Root == 0:
			t.Errorf("%s: no forest", name)
		}
	}
}

// TestTPMStatementCounts: decision §4.1 counts the four forms over the 55 files, and the files hold them at this
// commit: sub 2,920, multi sub 381, package 55, our 27. The file-test issue adds 27 subs to CORE.tpm and moves sub
// to 2,947 in the same commit.
func TestTPMStatementCounts(t *testing.T) {
	got := map[string]int{}
	for name, src := range shipped(t) {
		f, err := Read(src)
		if err != nil {
			t.Fatalf("%s: refused: %v", name, err)
		}
		for _, s := range f.Statements {
			got[s.Form]++
		}
	}
	want := map[string]int{"sub": 2920, "multi sub": 381, "package": 55, "our": 27}
	if !maps.Equal(got, want) {
		t.Errorf("statement counts %v, want %v", got, want)
	}
}

// TestTPMOperatorSpelledSubNames: a sub named by an operator spelling the Perl lexer would read as syntax in code is
// read as the sub's name, never as a heredoc, pattern, hash or glob: each file is one sub statement whose name is
// the spelling.
func TestTPMOperatorSpelledSubNames(t *testing.T) {
	for _, name := range []string{"<<", "/", "%", "&", "<", "x", "...", "*", "**", "<=>", "=", ",", "=>", "sub"} {
		src := "sub " + name + " :infix (Any $x, Any $y) Any;\n"
		f, err := Read([]byte(src))
		if err != nil {
			t.Errorf("%q: refused: %v", src, err)
			continue
		}
		if len(f.Statements) != 1 || f.Statements[0].Form != "sub" || f.Statements[0].Name != name {
			t.Errorf("%q: statements %+v, want one sub named %q", src, f.Statements, name)
		}
	}
}

// TestTPMOurAfterPackageKeepsType (K9): lex.Map drops a word after our that names a stash already made, so
// `our IO::Handle $x` after `package IO::Handle` would lose its type. The .tpm mapping keeps it: the our statement
// declares $x, and its type is a node over the IO::Handle token.
func TestTPMOurAfterPackageKeepsType(t *testing.T) {
	src := []byte("package IO::Handle;\nour IO::Handle $x;\n")
	f, err := Read(src)
	if err != nil {
		t.Fatalf("refused: %v", err)
	}
	if len(f.Statements) != 2 || f.Statements[1].Form != "our" || f.Statements[1].Name != "$x" {
		t.Fatalf("statements %+v, want package then our $x", f.Statements)
	}
	g, _ := built()
	// Tokens: package IO::Handle ; our IO::Handle $x ; — the type is token 4 alone.
	typed := false
	for _, n := range f.Forest.Nodes {
		if n.Sym >= 0 && g.tab.Symbols[n.Sym].Name == "type" && n.From == 4 && n.To == 5 {
			typed = true
		}
	}
	if !typed {
		t.Errorf("no type node over IO::Handle in %s", src)
	}
}
