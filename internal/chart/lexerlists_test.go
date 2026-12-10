// ABOUTME: Holds the lexer lists (lex-unmapped-known.txt, lexer-defects.txt, tdt/lexer-rooted.txt) to their entry form, `<path> <byte> <issue ref>`.
// ABOUTME: And holds m1a/lexer-hand-kept-tables.txt, the lexer's builtin tables compared with CORE.tpm, to a run of that comparison.

package chart

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/tpm"
	"tamarou.com/pvm/internal/types"
)

// repoRoot is the repository root seen from this package's directory.
var repoRoot = filepath.Join("..", "..")

// inTreeCorpus is the in-tree corpus files as repository-relative globs.
var inTreeCorpus = []string{
	"internal/chart/testdata/std5k.pl",
	"internal/psc/testdata/latency/edit5k.pl",
	"internal/chart/testdata/guacamole/parses/*.pl",
	"internal/chart/testdata/guacamole/parsent/*.pl",
}

// issueRef is a git-zhi uuid prefix of whole segments, at least two. The
// first two are the creation time to the millisecond and issues from one run
// share them, so a ref is extended segment by segment until unique; that it
// resolves to one issue is checked by git zhi, never here.
var issueRef = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}(-[0-9a-f]{4}(-[0-9a-f]{4}(-[0-9a-f]{12})?)?)?$`)

// lexerListErrors returns one message per malformed entry of the lexer list
// called name: an entry is `<path> <byte> <issue ref>`, the path a corpus
// file under root (or `T1/<name>.t` under t1, the T1_CORPUS value, or
// `perlgit/<path>.t` under perlgit, perl.git's t/), the byte inside it. With
// no directory at perlgit its entries are not checked: the perl5 tree is
// outside the repository, and CI's ratchets job supplies it.
func lexerListErrors(name, list, root, t1, perlgit string) (out []string) {
	for i, line := range strings.Split(list, "\n") {
		f := strings.Fields(line)
		if len(f) == 0 || strings.HasPrefix(f[0], "#") { // as the ratchet's textLines skips them
			continue
		}
		bad := func(why string) { out = append(out, fmt.Sprintf("%s:%d: %s: %q", name, i+1, why, line)) }
		if len(f) != 3 {
			bad("want <path> <byte> <issue ref>")
			continue
		}
		if !issueRef.MatchString(f[2]) {
			bad("the issue ref is not a uuid prefix of two or more whole segments, like 01a1882d-d8a4")
		}
		var file string
		if t1name, ok := strings.CutPrefix(f[0], "T1/"); ok {
			if fi, err := os.Stat(t1); err != nil || !fi.IsDir() {
				bad(t1Desc(t1) + " names no directory")
				continue
			}
			if strings.Contains(t1name, "/") || !strings.HasSuffix(t1name, ".t") {
				bad("a T1 path is T1/<name>.t, a top-level .t file")
				continue
			}
			file = filepath.Join(t1, t1name)
		} else if pgname, ok := strings.CutPrefix(f[0], "perlgit/"); ok {
			if fi, err := os.Stat(perlgit); err != nil || !fi.IsDir() {
				continue
			}
			if !filepath.IsLocal(pgname) || !strings.HasSuffix(pgname, ".t") {
				bad("a perl.git path is perlgit/<path under t/>, a .t file")
				continue
			}
			file = filepath.Join(perlgit, pgname)
		} else {
			if !slices.ContainsFunc(inTreeCorpus, func(g string) bool { m, _ := filepath.Match(g, f[0]); return m }) {
				bad("the path is not a corpus file")
				continue
			}
			file = filepath.Join(root, f[0])
		}
		fi, err := os.Stat(file)
		if err != nil {
			bad(err.Error())
			continue
		}
		// The ratchet matches "<path> <byte>" as text, so only the plain decimal form can match.
		if b, err := strconv.ParseUint(f[1], 10, 63); err != nil || strconv.FormatUint(b, 10) != f[1] || int64(b) >= fi.Size() {
			bad(fmt.Sprintf("the byte is not a plain decimal offset below the file's size, %d", fi.Size()))
		}
	}
	return out
}

// t1Root is T1_CORPUS when set, else the in-tree copy.
func t1Root() string {
	if t1 := os.Getenv("T1_CORPUS"); t1 != "" {
		return t1
	}
	return t1Default()
}

func t1Default() string { return filepath.Join(repoRoot, "testdata", "perlonjava", "unit") }

// t1Desc says where a T1 root came from, for the message about it: the
// in-tree default, or T1_CORPUS.
func t1Desc(root string) string {
	if root == t1Default() {
		return "the in-tree T1 " + root
	}
	return "T1_CORPUS=" + root
}

// TestLexerLists checks every entry, T1's against t1Root.
func TestLexerLists(t *testing.T) {
	t1 := t1Root()
	for _, name := range []string{"lex-unmapped-known.txt", "lexer-defects.txt", filepath.Join("tdt", "lexer-rooted.txt")} {
		list, err := os.ReadFile(filepath.Join("testdata", name))
		if err != nil {
			t.Fatal(err)
		}
		errs := lexerListErrors(name, string(list), repoRoot, t1, filepath.Join(perl5Root(), "t"))
		for _, e := range errs {
			t.Error(e)
		}
	}
}

func TestLexerListsRefusesMalformedEntries(t *testing.T) {
	const std5k = "internal/chart/testdata/std5k.pl"
	info, err := os.Stat(filepath.Join(repoRoot, std5k))
	if err != nil {
		t.Fatal(err)
	}
	size := info.Size()
	itoa := func(n int64) string { return strconv.FormatInt(n, 10) }
	for _, tc := range []struct {
		name, line string
		ok         bool
	}{
		{"well-formed", std5k + " 0 01a1882d-d8a4", true},
		{"comment", "# the entries below are reviewed", true},
		{"last byte", std5k + " " + itoa(size-1) + " 01a1882d-d8a4", true},
		{"guacamole snippet", "internal/chart/testdata/guacamole/parses/Statements-Block-001.pl 0 01a1882d-d8a4", true},
		{"byte at the end", std5k + " " + itoa(size) + " 01a1882d-d8a4", false},
		{"byte past the end", std5k + " " + itoa(size+10) + " 01a1882d-d8a4", false},
		{"negative byte", std5k + " -1 01a1882d-d8a4", false},
		{"leading zero", std5k + " 07 01a1882d-d8a4", false},
		{"plus sign", std5k + " +7 01a1882d-d8a4", false},
		{"byte not a number", std5k + " x 01a1882d-d8a4", false},
		{"not a corpus file", "internal/chart/README.md 0 01a1882d-d8a4", false},
		{"no such file", "internal/chart/testdata/guacamole/parses/no-such.pl 0 01a1882d-d8a4", false},
		{"missing ref", std5k + " 0", false},
		{"missing byte", std5k + " 01a1882d-d8a4", false},
		{"extra field", std5k + " 0 01a1882d-d8a4 x", false},
		{"ref through the third segment", std5k + " 0 01a18fdc-bf40-7928", true},
		{"ref through the fourth segment", std5k + " 0 01a18fdc-bf40-7928-8d9a", true},
		{"ref as the full uuid", std5k + " 0 01a18fdc-bf40-7928-8d9a-618bb50324da", true},
		{"ref cut inside a segment", std5k + " 0 01a18fdc-bf40-79", false},
		{"ref as the second segment", std5k + " 0 d8a4", false},
		{"ref as the short id", std5k + " 0 01a1882d", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			errs := lexerListErrors("synthetic", tc.line+"\n", repoRoot, t1Default(), "")
			if tc.ok && len(errs) > 0 {
				t.Errorf("refused a well-formed entry: %v", errs)
			}
			if !tc.ok && len(errs) == 0 {
				t.Errorf("accepted %q", tc.line)
			}
		})
	}
}

func TestLexerListsT1Unresolvable(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.t"), []byte("print 1;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	const list = "T1/a.t 0 01a1882d-d8a4\n"
	if errs := lexerListErrors("synthetic", list, repoRoot, filepath.Join(dir, "missing"), ""); !strings.Contains(strings.Join(errs, "\n"), "T1_CORPUS") {
		t.Errorf("T1_CORPUS naming no directory: want a failure naming T1_CORPUS, got %v", errs)
	}
	if errs := lexerListErrors("synthetic", list, repoRoot, dir, ""); len(errs) > 0 {
		t.Errorf("T1_CORPUS naming a directory holding the file: %v", errs)
	}
}

// TestLexerListsPerlGit: a perlgit/<path> entry names a .t file under perl.git's
// t/ and a byte inside it; with no perl5 tree the entry is left to a machine
// that has one, as the corpus-backed tests skip.
func TestLexerListsPerlGit(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "t")
	if err := os.MkdirAll(filepath.Join(dir, "op"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(dir, "op", "a.t"), "print 1;\n")
	writeFile(t, filepath.Join(dir, "..", "a.t"), "print 1;\n") // a file, but outside t/
	for _, tc := range []struct {
		name, line, dir string
		ok              bool
	}{
		{"well-formed", "perlgit/op/a.t 0 01a1882d-d8a4", dir, true},
		{"byte past the end", "perlgit/op/a.t 9 01a1882d-d8a4", dir, false},
		{"no such file", "perlgit/op/b.t 0 01a1882d-d8a4", dir, false},
		{"not a .t", "perlgit/op 0 01a1882d-d8a4", dir, false},
		{"outside t/", "perlgit/../a.t 0 01a1882d-d8a4", dir, false},
		{"no perl5 tree", "perlgit/op/b.t 0 01a1882d-d8a4", filepath.Join(dir, "missing"), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			errs := lexerListErrors("synthetic", tc.line+"\n", repoRoot, t1Default(), tc.dir)
			if tc.ok != (len(errs) == 0) {
				t.Errorf("%q: errors %v, want ok=%v", tc.line, errs, tc.ok)
			}
		})
	}
}

// handKeptTables are the lexer's tables that state a fact CORE.tpm states too, each with the file declaring it.
var handKeptTables = []struct{ name, file string }{
	{"niladic", "keyword.go"},
	{"unidor", "keyword.go"},
	{"xterm", "keyword.go"},
	{"blockTaking", "keyword.go"},
	{"handleTakers", "lexer.go"},
}

// lexerTable reads the string keys of the `var name = map[string]bool{...}` literal in internal/lexer's file. The
// tables are unexported, and reading their source keeps internal/lexer free of an export only this test would use.
func lexerTable(t *testing.T, file, name string) []string {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), filepath.Join(repoRoot, "internal", "lexer", file), nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range f.Decls {
		g, ok := d.(*ast.GenDecl)
		if !ok || g.Tok != token.VAR {
			continue
		}
		for _, s := range g.Specs {
			v := s.(*ast.ValueSpec)
			if len(v.Names) != 1 || v.Names[0].Name != name || len(v.Values) != 1 {
				continue
			}
			lit, ok := v.Values[0].(*ast.CompositeLit)
			if !ok {
				t.Fatalf("%s: %s is not a map literal", file, name)
			}
			var keys []string
			for _, e := range lit.Elts {
				k, err := strconv.Unquote(e.(*ast.KeyValueExpr).Key.(*ast.BasicLit).Value)
				if err != nil {
					t.Fatal(err)
				}
				keys = append(keys, k)
			}
			return keys
		}
	}
	t.Fatalf("%s declares no var %s", file, name)
	return nil
}

// coreMirrors is, for each table, the CORE.tpm fact it mirrors and the builtins CORE.tpm states it of. A shape is
// tpm's reading of CORE.tpm, the one RD's deriveShapes makes: a prototype's, else `:unary`'s, else a list operator.
func coreMirrors(core *tpm.Package) map[string][]string {
	invocant := func(n string) bool {
		return slices.ContainsFunc(core.Signatures[n], func(s types.Signature) bool { return s.Invocant != nil })
	}
	blockFirst := func(n string) bool {
		return strings.HasPrefix(core.Protos[n], "(&") || slices.ContainsFunc(core.Signatures[n], func(s types.Signature) bool {
			return len(s.Params) > 0 && s.Params[0].Sigil == '&'
		})
	}
	out := map[string][]string{}
	for _, b := range tpm.GrammarBuiltins(core) {
		n := b.Name
		if b.Shape == "niladic" {
			out["niladic"] = append(out["niladic"], n)
		}
		if b.Shape == "unary" {
			out["unidor"] = append(out["unidor"], n)
		}
		if (b.Shape == "unary" || b.Shape == "list") && !invocant(n) && !blockFirst(n) {
			out["xterm"] = append(out["xterm"], n)
		}
		if invocant(n) || blockFirst(n) {
			out["blockTaking"] = append(out["blockTaking"], n)
		}
		if invocant(n) {
			out["handleTakers"] = append(out["handleTakers"], n)
		}
	}
	return out
}

// handKeptDifferences is one line per entry that differs, `<table> + <word>` for a word the table holds and CORE.tpm
// does not state the fact of, `<table> - <word>` for one CORE.tpm states it of and the table lacks, sorted.
func handKeptDifferences(tables, core map[string][]string) []string {
	var out []string
	for name, words := range tables {
		for _, w := range words {
			if !slices.Contains(core[name], w) {
				out = append(out, fmt.Sprintf("%s + %s", name, w))
			}
		}
		for _, w := range core[name] {
			if !slices.Contains(words, w) {
				out = append(out, fmt.Sprintf("%s - %s", name, w))
			}
		}
	}
	slices.Sort(out)
	return out
}

// TestLexerHandKeptTablesAgainstCORE: lexer-hand-kept-tables.txt names, for each of the five tables, the CORE.tpm fact
// it mirrors, and its difference lines are those the run finds, no more and no fewer.
func TestLexerHandKeptTablesAgainstCORE(t *testing.T) {
	src, err := os.ReadFile(filepath.Join(repoRoot, "internal", "parse", "declarations", "CORE.tpm"))
	if err != nil {
		t.Fatal(err)
	}
	facts, err := tpm.ReadFacts(src)
	if err != nil {
		t.Fatal(err)
	}
	core := coreMirrors(facts.Packages["CORE"])
	tables := map[string][]string{}
	for _, tb := range handKeptTables {
		tables[tb.name] = lexerTable(t, tb.file, tb.name)
	}
	// Green beside the red: both sides read something, and time is niladic on each.
	if !slices.Contains(tables["niladic"], "time") || !slices.Contains(core["niladic"], "time") || !slices.Contains(core["handleTakers"], "print") {
		t.Fatalf("a side read nothing: the lexer's niladic %v, CORE.tpm's %v", tables["niladic"], core["niladic"])
	}
	got := handKeptDifferences(tables, core)
	// The comparison is not tautological: a word added to a table is a difference.
	mutated := maps.Clone(tables)
	mutated["niladic"] = append(slices.Clone(tables["niladic"]), "zzz")
	if !slices.Contains(handKeptDifferences(mutated, core), "niladic + zzz") {
		t.Fatal("a word added to niladic is no difference; the comparison shows nothing")
	}

	path := filepath.Join("testdata", "m1a", "lexer-hand-kept-tables.txt")
	list, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%v; the run finds:\n%s", err, strings.Join(got, "\n"))
	}
	var want []string
	mirrors := map[string]bool{}
	for i, line := range strings.Split(string(list), "\n") {
		f := strings.Fields(line)
		if len(f) == 0 || strings.HasPrefix(f[0], "#") {
			continue
		}
		if len(f) >= 3 && f[1] == "mirrors" {
			mirrors[f[0]] = true
			continue
		}
		if len(f) != 3 || (f[1] != "+" && f[1] != "-") {
			t.Errorf("%s:%d: want `<table> mirrors <fact>` or `<table> +|- <word>`: %q", path, i+1, line)
			continue
		}
		want = append(want, strings.Join(f, " "))
	}
	for _, tb := range handKeptTables {
		if !mirrors[tb.name] {
			t.Errorf("%s: no `%s mirrors ...` line naming the CORE.tpm fact it mirrors", path, tb.name)
		}
	}
	slices.Sort(want)
	for _, l := range got {
		if !slices.Contains(want, l) {
			t.Errorf("%s: the run finds %q, which the list does not hold", path, l)
		}
	}
	for _, l := range want {
		if !slices.Contains(got, l) {
			t.Errorf("%s: the list holds %q, which the run does not find", path, l)
		}
	}
}
