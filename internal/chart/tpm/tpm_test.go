// ABOUTME: Holds the tpm grammar to the 55 shipped .tpm files: each recognized with a forest, and its statements counted.
// ABOUTME: Also the K9 typed-our case, D13's whole-file refusal with refused.txt, and the empty, truncated and operator-named edges.

package tpm

import (
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// shippedDir is where the shipped .tpm files live.
const shippedDir = "../../declarations"

// shipped is every shipped .tpm file's path, relative to shippedDir, and its bytes.
func shipped(t *testing.T) map[string][]byte {
	t.Helper()
	files := map[string][]byte{}
	err := filepath.WalkDir(shippedDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(p) != ".tpm" {
			return err
		}
		src, err := os.ReadFile(p)
		rel, _ := filepath.Rel(shippedDir, p)
		files[filepath.ToSlash(rel)] = src
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// TestTPMRecognisesShippedFiles: decision §4.1 and §5.1, every one of the 58 shipped files is recognized on the
// chart's engine and its forest built.
func TestTPMRecognisesShippedFiles(t *testing.T) {
	files := shipped(t)
	if len(files) != 58 {
		t.Fatalf("%d shipped .tpm files, want 58", len(files))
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

// TestTPMStatementCounts: decision §4.1 counts the four forms over the 55 files: sub 2,920, multi sub 381, package
// 55, our 27. CORE.tpm's 27 file tests, `sub -e :prefix ...`, take sub to 2,947, its `->` line to 2,948, and
// Moose/Role.tpm's `sub import;` (Moose::Exporter's import, a hint gap) to 2,949. The six-argument
// sockaddr_in of Socket.tpm and IO/Socket.tpm takes multi sub to 383. builtin.tpm, with
// blessed, reftype of two forms and is_bool, takes sub to 2951, multi sub to 385 and package to 56.
// The seven bit operators, `&`, `|`, `^`, `~` and three assignments, are two multi subs each, of numbers and of strings,
// which takes sub to 2944 and multi sub to 399. `++` and `--` say what each operand gives, which takes sub to 2941 and
// multi sub to 414. readline forks on context, which takes sub to 2940 and multi sub to 416. builtin.tpm's
// refaddr has two forms, which takes multi sub to 418.
// File::Find forks on context and qualify of Symbol.tpm gives a glob back, which takes sub to 2925 and multi sub to 454.
// utf8.tpm has is_utf8 alone, which takes sub to 2926 and package to 57, and Pod/Usage.tpm pod2usage alone: 2927 and 58.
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
	want := map[string]int{"sub": 2927, "multi sub": 454, "package": 58, "our": 27}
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

// TestTPMRefusesOutsideSubset (D13, M1a amendment §2.1): a file holding a statement outside the four forms is refused
// whole by the fact reader, with its reason, and refused.txt lists every shipped file the grammar refuses, with its
// reason, as the run refuses them.
func TestTPMRefusesOutsideSubset(t *testing.T) {
	f, err := ReadFacts([]byte("package Foo;\nmy $x = 1;\n"))
	var r *Refusal
	if f != nil || !errors.As(err, &r) || r.Line != 2 || !strings.Contains(r.Reason, "`my $x = 1;` is no declaration") {
		t.Errorf("read %+v, %v; want refused at line 2's `my`", f, err)
	}
	var got []string
	for name, src := range shipped(t) {
		if _, err := Read(src); err != nil {
			got = append(got, name+": "+err.Error())
		}
	}
	slices.Sort(got)
	listed, err := os.ReadFile(filepath.Join("testdata", "refused.txt"))
	if err != nil {
		t.Fatal(err)
	}
	var want []string
	for _, l := range strings.Split(string(listed), "\n") {
		if l != "" && !strings.HasPrefix(l, "#") {
			want = append(want, l)
		}
	}
	if !slices.Equal(got, want) {
		t.Errorf("refused shipped files %q, refused.txt lists %q", got, want)
	}
}

// TestTPMEmptyFileHasNoStatements: an empty or comment-only file is recognized with no statements, neither
// refused nor a panic.
func TestTPMEmptyFileHasNoStatements(t *testing.T) {
	for _, src := range []string{"", "\n", "# only a comment\n", "# one\n\n# two"} {
		f, err := Read([]byte(src))
		if err != nil || len(f.Statements) != 0 {
			t.Errorf("%q: read %+v, %v; want no statements and no refusal", src, f, err)
		}
	}
}

// TestTPMTruncatedStatementRefused: a statement cut off at end of file is refused with a reason, and does not panic.
func TestTPMTruncatedStatementRefused(t *testing.T) {
	// `package Foo` with no semicolon is not cut off: perl takes the end of file for the last statement's semicolon
	// (perl 5.42.0 -c: "syntax OK"), so it reads as package Foo.
	if f, err := Read([]byte("package Foo")); err != nil || len(f.Statements) != 1 || f.Statements[0].Form != "package" || f.Statements[0].Name != "Foo" {
		t.Errorf("package Foo at end of file: read %+v, %v; want package Foo", f, err)
	}
	for _, src := range []string{"sub f :infix(ADD", "sub f :export (Int $x", "package", "our Int", "multi sub"} {
		f, err := Read([]byte(src))
		var r *Refusal
		if f != nil || !errors.As(err, &r) || !strings.Contains(r.Reason, "cut off at end of file") {
			t.Errorf("%q: read %+v, %v; want refused as cut off", src, f, err)
		}
	}
}

// TestTPMRefusalMidFileReadsNothing (D13): a refused statement between valid ones refuses the file whole, so the
// subs before and after it are not returned.
func TestTPMRefusalMidFileReadsNothing(t *testing.T) {
	f, err := ReadFacts([]byte("sub before :export (Int $x) Int;\nmy $x = 1;\nsub after :export (Int $y) Int;\n"))
	var r *Refusal
	if !errors.As(err, &r) || r.Line != 2 {
		t.Errorf("err %v, want a refusal at line 2", err)
	}
	if f != nil {
		t.Errorf("read %d packages from a refused file, want none", len(f.Packages))
	}
}
