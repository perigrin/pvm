// ABOUTME: Tests that a load with a ModuleCache gives what one without it gives, whatever changes between loads.
// ABOUTME: Each case changes one thing a module's reading rests on: a module it uses, the perl, its name, its own source.
package load

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"unicode/utf16"
	"weak"

	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/chart/recognize"
	"tamarou.com/pvm/internal/declarations"
)

// sameResult reports the first field of got, a cached load's, that is not want's, an uncached one's.
func sameResult(t *testing.T, what string, got, want *Result) {
	t.Helper()
	if !reflect.DeepEqual(got.decisions, want.decisions) || !reflect.DeepEqual(got.words, want.words) {
		t.Errorf("%s: the decisions or the words differ", what)
	}
	g, w := reflect.ValueOf(*got), reflect.ValueOf(*want)
	for i := range g.NumField() {
		name := g.Type().Field(i).Name
		if !g.Type().Field(i).IsExported() {
			continue
		}
		a, b := g.Field(i).Interface(), w.Field(i).Interface()
		if !reflect.DeepEqual(a, b) {
			if name == "File" {
				t.Errorf("%s: the file read differs", what)
				return
			}
			t.Errorf("%s: %s is\n%+v\nand uncached\n%+v", what, name, a, b)
			return
		}
	}
}

// exports is module name's source: it exports sub, with prototype proto.
func exports(name, sub, proto string) string {
	return "package " + name + ";\nuse Exporter 'import';\nour @EXPORT = qw(" + sub + ");\nsub " + sub + " " + proto + " { 1 }\n1;\n"
}

// cacheCase is a file loaded over and over, before each load of which the files of a step are written, "-" removing
// one, and "version" and "-I" set the perl's and whether the directory is -I's rather than perl's default.
type cacheCase struct {
	name, src string
	steps     []map[string]string
}

// cacheCases are named for what a reading has to be compared by.
var cacheCases = []cacheCase{
	{"an import's prototype decides the path", "use Tw;\ninner 1;\n", []map[string]string{
		{"Tw.pm": "package Tw;\nuse Exporter 'import';\nour @EXPORT = qw(inner);\nuse Pa;\nmy $x = p / 2; sub inner ($) { 1 } # / ;\nuse Pb;\n1;\n",
			"Pa.pm": exports("Pa", "p", "()"), "Pb.pm": exports("Pb", "p", "($)")},
		{"Pa.pm": exports("Pa", "p", "($)")},
		{"Pa.pm": exports("Pa", "p", "()")}}},
	{"a statement of a path left behind", "use H;\nz 1;\nsay 1;\n", []map[string]string{
		{"H.pm": "package H;\nuse Exporter 'import';\nour @EXPORT = qw(z);\nuse Pa;\nmy $x = p / 2; use Q1; # / ;\nuse Pb;\nmy $y = p / 2; use Q2; # / ;\nsub z ($) {1}\n1;\n",
			"Pa.pm": exports("Pa", "p", "()"), "Pb.pm": exports("Pb", "p", "($)"),
			"Q1.pm": "package Q1;\nfeature->import('say');\nsub Q1::a {1}\n1;\n", "Q2.pm": "package Q2;\nsub Q2::b {1}\n1;\n"},
		{"Q1.pm": "package Q1;\nsub Q1::c ($) {1}\n1;\n"},
		{"Q1.pm": "-"},
		{"Pa.pm": exports("Pa", "p", "($)")},
		{"Pa.pm": exports("Pa", "p", "()")}}},
	{"a sub in CORE::GLOBAL after a constant lock", "use M;\n", []map[string]string{
		{"M.pm": "package M;\nuse constant lock => 5;\nuse P;\nuse Q;\nmy $x = p / 2;\nmy $y = lock 3;\n1;\n",
			"P.pm": "package P;\nBEGIN { *CORE::GLOBAL::lock = sub ($) {5} }\n1;\n", "Q.pm": exports("Q", "p", "()")},
		{"Q.pm": exports("Q", "p", "($)")},
		{"P.pm": "package P;\n1;\n"},
		{"Q.pm": exports("Q", "p", "()"), "P.pm": "package P;\nBEGIN { *CORE::GLOBAL::lock = \\&foo }\n1;\n"}}},
	{"a package of a path left behind", "use W;\nt 1;\n", []map[string]string{
		{"W.pm": "package W;\nuse Pa;\nBEGIN { $INC{'Own.pm'} = 1 }\nmy $x = p / 2; package Own; sub import { feature->import('isa') } package W; # / ;\nuse Pb;\nuse Own;\nour @EXPORT=qw(t);\nsub t { isa(1) }\n1;\n",
			"Pa.pm": exports("Pa", "p", "()"), "Pb.pm": exports("Pb", "p", "($)")},
		{"Pa.pm": exports("Pa", "p", "($)")},
		{"Pa.pm": exports("Pa", "p", "()")},
		{}}},
	{"a package of the module's own", "use W;\nsay 1;\n", []map[string]string{
		{"W.pm": "package Own;\nsub import { feature->import('isa') }\npackage W;\nBEGIN { $INC{'Own.pm'} = 1 }\nuse Own;\nBEGIN { Own->import }\nuse P;\nmy $x = $y isa Foo;\nsub w ($) { 1 }\n1;\n", "P.pm": exports("P", "p", "()")},
		{},
		{"P.pm": exports("P", "p", "($)")}}},
	{"a package of the module's own used by another module", "use W;\nuse V;\nsay 1;\n", []map[string]string{
		{"W.pm": "package Own;\nsub import { feature->import('say') }\npackage W;\nBEGIN { $INC{'Own.pm'} = 1 }\nuse P;\nprint p (1);\n1;\n", "P.pm": exports("P", "p", "($)"),
			"V.pm": "package V;\nuse Own;\nsub import { Own->import }\n1;\n"},
		{},
		{"P.pm": exports("P", "p", "(@)")}}},
	{"what the hints added are", "use H;\nG::g 1;\n", []map[string]string{
		{"F.pm": "package F;\nsub import { feature->import('say') }\n1;\n", "G.pm": "package G;\nsub g ($) { 1 }\n1;\n",
			"H.pm": "package H;\nuse F;\nmy $x = $y isa Foo;\nuse G;\n1;\n"},
		{"F.pm": "package F;\nsub import { feature->import('isa') }\n1;\n"},
		{"F.pm": "package F;\nsub import { 1 }\n1;\n"},
		{"F.pm": "package F;\nsub import { feature->import('isa') }\n1;\n"}}},
	{"several statements adding hints before one that changes", "use H;\nG::g 1;\n", []map[string]string{
		{"E.pm": "package E;\nsub import { feature->import('say') }\n1;\n", "F.pm": "package F;\nsub import { feature->import('isa') }\n1;\n",
			"G.pm": "package G;\nsub g ($) { 1 }\n1;\n", "H.pm": "package H;\nuse E;\nuse F;\nmy $x = $y isa Foo;\nuse G;\nuse G2;\n1;\n", "G2.pm": "package G2;\nsub import { 1 }\n1;\n"},
		{"G2.pm": "package G2;\nsub import { feature->import('class') }\n1;\n"},
		{"G.pm": "package G;\nsub import { feature->unimport('isa') }\nsub g { 1 }\n1;\n"}}},
	{"the scope of the whole file", "use M;\nm 1;\n", []map[string]string{
		{"M.pm": "package M;\nuse Exporter 'import';\nour @EXPORT = qw(m);\nuse P;\np 1;\nsub m ($) { 1 }\n1;\n", "P.pm": exports("P", "p", "($)")},
		{"P.pm": exports("P", "p", "()")},
		{"P.pm": "-"},
		{"P.pm": exports("P", "p", "($)")}}},
	{"the subs declared before a use subs", "use M;\nfoo 1;\n", []map[string]string{
		{"M.pm": "package M;\nuse Exporter 'import';\nour @EXPORT = qw(foo);\nsub foo ($);\nuse subs 'foo';\nBEGIN { *bar = \\&foo }\nuse P;\n1;\n", "P.pm": exports("P", "p", "()")},
		{},
		{"P.pm": exports("P", "p", "($)")}}},
	{"the perl version", "use V;\nsay 1;\n", []map[string]string{
		{"version": "5.042000", "V.pm": "package V;\nsub import { feature->import('say') if $] >= 5.036 }\n1;\n"},
		{"version": "5.010000"},
		{"version": "5.042000"}}},
	{"whether Exporter is perl's own", "use M;\nm 1;\n", []map[string]string{
		{"Exporter.pm": "package Exporter;\nsub import { my $f = shift; feature->import($f) }\n1;\n", "M.pm": exports("M", "m", "($)")},
		{"-I": "1"},
		{"-I": ""}}},
	{"the module's name", "use SA;\nsay 1;\nuse SB;\nsay 2;\n", []map[string]string{
		{"SA.pm": "package SA;\nsub import { feature->import('say') }\npackage SB;\nsub import { feature->unimport('say') }\n1;\n",
			"SB.pm": "package SA;\nsub import { feature->import('say') }\npackage SB;\nsub import { feature->unimport('say') }\n1;\n"},
		{}}},
	{"the module an import comes from", "use M;\n", []map[string]string{
		{"M.pm": "package M;\nuse P;\nuse Q;\n1;\n", "P.pm": "package P;\nuse Exporter;\nour @ISA = 'Exporter';\nour @EXPORT = qw(import);\nsub import { feature->import('say') }\n1;\n", "Q.pm": exports("Q", "q", "()")},
		{"P.pm": exports("P", "q", "()"), "Q.pm": "package Q;\nuse Exporter;\nour @ISA = 'Exporter';\nour @EXPORT = qw(import);\nsub import { feature->import('isa') }\n1;\n"}}},
	{"a cycle through a module that has run code", "use C1;\nc2 1;\n", []map[string]string{
		{"C1.pm": "package C1;\nsub import { 1 }\nuse C2;\n1;\n", "C2.pm": "package C2;\nuse C1;\nuse Exporter 'import';\nour @EXPORT = qw(c2);\nsub c2 ($) { 1 }\n1;\n"},
		{},
		{"C2.pm": "package C2;\nuse C1;\nsub c2 { 1 }\n1;\n"}}},
	{"what a module's top level requires", "use M;\nM->import;\n", []map[string]string{
		{"M.pm": "package M;\nuse Exporter 'import';\nour @EXPORT = qw(m n);\nrequire './h.pl';\nsub m { 1 }\n1;\n", "h.pl": "sub n ($) { 1 }\n1;\n"},
		{"h.pl": "sub o ($$) { 1 }\n1;\n"},
		{"h.pl": "-"}}},
	{"what a module's top level requires into its own package", "use M;\nn 1;\n", []map[string]string{
		{"M.pm": "package M;\nuse Exporter 'import';\nour @EXPORT = qw(n);\nrequire './h.pl';\n1;\n", "h.pl": "package M;\nsub n ($) { 1 }\n1;\n"},
		{"h.pl": "package M;\nsub o ($$) { 1 }\n1;\n"},
		{"h.pl": "-"},
		{"h.pl": "package M;\nsub n ($) { 1 }\n1;\n"}}},
	{"the module's source", "use M;\nm 1;\n", []map[string]string{
		{"M.pm": exports("M", "m", "($)")}, {"M.pm": exports("M", "m", "()")}, {"M.pm": "package M;\nsub {;\n"}, {"M.pm": exports("M", "m", "($)")}}},
	{"the packages a typed my may name", "use M;\nmy Extra $x;\nM::m 1;\n", []map[string]string{
		{"M.pm": "package M;\nuse P;\nmy P::In $x;\nsub m ($) { 1 }\n1;\n", "P.pm": "package P;\n1;\npackage P::In;\npackage Extra;\n1;\n"},
		{},
		{"P.pm": "package P;\n1;\npackage P::In;\n1;\n"},
		{"P.pm": "package P;\n1;\n"}}},
	{"any package a statement not read may make", "use M;\nM::m 1;\nuse N;\nN::n 1;\n", []map[string]string{
		{"M.pm": "package M;\nuse P @l;\nmy Any $x;\nsub m ($) { 1 }\n1;\n", "P.pm": exports("P", "p", "($)"),
			"N.pm": "package N;\nBEGIN { chk() }\nmy Any $x;\nsub n ($) { 1 }\n1;\n"},
		{}}},
	{"any package a use not read may make", "use M;\nM::m 1;\n", []map[string]string{
		{"M.pm": "package M;\nuse P;\nmy Any $x;\nsub m ($) { 1 }\n1;\n", "P.pm": "package P;\nsub import { eval $x }\n1;\n"},
		{}}},
	{"a BEGIN block's alias of a sub whose prototype may be a signature", "use M;\nt 1;\n", []map[string]string{
		{"M.pm": "package M;\nuse P @l;\nuse Exporter 'import';\nour @EXPORT = qw(t);\nsub m ($) { 1 }\nBEGIN { *t = \\&m }\n1;\n", "P.pm": exports("P", "p", "()")},
		{},
		{"P.pm": exports("P", "p", "($)")}}},
	{"an import in a builtin's place", "use M;\nt 1;\n", []map[string]string{
		{"M.pm": "package M;\nuse P;\nmy $x = hex / 2; sub t ($) { 1 } # / ;\n1;\n", "P.pm": exports("P", "hex", "()")},
		{},
		{"P.pm": exports("P", "hex", "($)")},
		{"P.pm": "package P;\n1;\n"},
		{"P.pm": exports("P", "hex", "()")}}},
	{"an import in the place of a sub that another import's path declares", "use M;\nt 1;\n", []map[string]string{
		{"M.pm": "package M;\nuse P;\nuse Q;\nmy $x = r / 2; sub p ($) { 1 } # / ;\nmy $y = p / 2; sub t ($) { 1 } # / ;\n1;\n",
			"P.pm": exports("P", "p", "()"), "Q.pm": exports("Q", "r", "()")},
		{},
		{"Q.pm": exports("Q", "r", "($)")},
		{"P.pm": exports("P", "p", "($)"), "Q.pm": exports("Q", "r", "()")},
		{"P.pm": exports("P", "p", "()")}}},
	{"a sub of CORE::GLOBAL", "use M;\nt 1;\n", []map[string]string{
		{"M.pm": "package M;\nuse P;\nmy $x = hex / 2; sub t ($) { 1 } # / ;\n1;\n", "P.pm": "package P;\nBEGIN { *CORE::GLOBAL::hex = sub () { 5 } }\n1;\n"},
		{},
		{"P.pm": "package P;\n1;\n"}}},
	{"a source behind a .tpm with no :hint", "use Moose;\nsay 1;\n", []map[string]string{
		{"Moose.pm": "package Moose;\nuse Helper;\nsub import { 1 }\n1;\n", "Helper.pm": "package Helper;\n1;\n"},
		{},
		{"Moose.pm": "package Moose;\nuse Helper;\nsub import { feature->import('say') }\n1;\n"},
		{},
		{"Moose.pm": "package Moose;\nuse Helper;\nsub import { 1 }\n1;\n"}}},
	{"a module that such a source loads", "use Moose;\nsay 1;\n", []map[string]string{
		{"Moose.pm": "package Moose;\nuse Helper;\nHelper->import;\nsub import { 1 }\n1;\n", "Helper.pm": "package Helper;\nsub import { 1 }\n1;\n"},
		{},
		{"Helper.pm": "package Helper;\nsub import { feature->import('say') }\n1;\n"},
		{"Helper.pm": "-"},
		{"Helper.pm": "package Helper;\nsub import { 1 }\n1;\n"}}},
	{"two such sources, the second after what the first loads", "use Moose;\nuse Mojolicious::Lite;\nsay 1;\n", []map[string]string{
		{"Moose.pm": "package Moose;\nuse Top;\nsub import { 1 }\n1;\n", "Top.pm": "package Top;\nfeature->import('isa');\n1;\n",
			"Mojolicious/Lite.pm": "package Mojolicious::Lite;\nuse Top;\nmy $x = $y isa Foo;\nsub import { feature->import('say') }\n1;\n"},
		{"Mojolicious/Lite.pm": "package Mojolicious::Lite;\nuse Top;\nmy $x = $y isa Foo;\nsub import { feature->import('say') }\n2;\n"},
		{"Top.pm": "package Top;\n1;\n"}}},
	{"such a source that tests for a file", "use Moose;\n", []map[string]string{
		{"Moose.pm": "package Moose;\nBEGIN { if (-e 'flag') { unshift @INC, 'alt' } }\nuse Helper;\nmy $x = $y isa Foo;\nsub import { 1 }\n1;\n",
			"Helper.pm": "package Helper;\nsub import { feature->import('isa') }\n1;\n", "alt/Helper.pm": "package Helper;\nsub import { 1 }\n1;\n"},
		{"flag": ""},
		{"flag": "-"}}},
	{"such a source that changes the working directory", "use Moose;\n", []map[string]string{
		{"Moose.pm": "package Moose;\nBEGIN { chdir 't'; unshift @INC, 'alt' }\nuse Helper;\nmy $x = $y isa Foo;\nsub import { 1 }\n1;\n",
			"Helper.pm": "package Helper;\nsub import { feature->import('isa') }\n1;\n", "alt/Helper.pm": "package Helper;\nsub import { 1 }\n1;\n"},
		{"t/x": ""}}},
	{"a use perl dies at", "use M;\nuse N;\n", []map[string]string{
		{"M.pm": "package M;\nuse P;\n1;\n", "P.pm": exports("P", "p", "()")},
		{"N.pm": exports("N", "n", "()")},
		{"P.pm": "-"}}},
}

// applyStep writes what a step of a cacheCase changes: a module's source, "-" for a module that goes, the perl's version or -I.
func applyStep(t *testing.T, dir string, files map[string]string, inc INC) INC {
	t.Helper()
	for name, src := range files {
		var err error
		switch {
		case name == "version":
			inc.Version = src
		case name == "-I":
			inc.Include, inc.Default = nil, []string{dir, perlLib}
			if src != "" {
				inc.Include, inc.Default = []string{dir}, []string{perlLib}
			}
		case src == "-":
			err = os.Remove(filepath.Join(dir, name))
		default:
			if err = os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err == nil {
				err = os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644)
			}
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	return inc
}

// TestModuleCacheMatchesUncached: a load with a cache gives what one without it gives, whatever has changed of the
// modules since the readings held were made, and of the files of the corpora, one cache through them all.
func TestModuleCacheMatchesUncached(t *testing.T) {
	for _, c := range cacheCases {
		t.Run(c.name, func(t *testing.T) {
			dir, cache := t.TempDir(), NewModuleCache()
			inc := known(dir, perlLib)
			inc.Cwd, inc.Version = dir, "5.042000"
			for i, files := range c.steps {
				inc = applyStep(t, dir, files, inc)
				sameResult(t, fmt.Sprintf("load %d", i+1), cache.LoadINC([]byte(c.src), inc), LoadINC([]byte(c.src), inc))
				for module := range files {
					module = strings.ReplaceAll(strings.TrimSuffix(module, ".pm"), "/", "::")
					got, reason, ok := cache.ModuleFacts(module, inc)
					want, wantReason, wantOK := ModuleFacts(module, inc)
					if !reflect.DeepEqual(got, want) || reason != wantReason || ok != wantOK {
						t.Errorf("load %d: the facts of %s are\n%+v %q %v\nand uncached\n%+v %q %v", i+1, module, got, reason, ok, want, wantReason, wantOK)
					}
				}
			}
		})
	}
	t.Run("corpora", func(t *testing.T) {
		root := os.Getenv("T1_CORPUS")
		if root == "" {
			t.Skip("T1_CORPUS is not set")
		}
		var files []string
		if err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() && slices.Contains([]string{".t", ".pl", ".pm"}, filepath.Ext(path)) {
				files = append(files, path)
			}
			return err
		}); err != nil {
			t.Fatal(err)
		}
		every := 8 // MODULECACHE_ALL=1 loads them all
		if os.Getenv("MODULECACHE_ALL") != "" {
			every = 1
		}
		cache, inc := NewModuleCache(), known(filepath.Join(root, "lib"), perlLib)
		inc.Version = "5.042000"
		for i, path := range files {
			if i%every != 0 {
				continue
			}
			src, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			sameResult(t, path, cache.LoadINC(src, inc), LoadINC(src, inc))
		}
	})
}

// TestModuleCacheParsesOnce: a load after another parses no path of a module where nothing its reading rests on has
// changed, and one of a module whose import now decides another path parses that alone.
func TestModuleCacheParsesOnce(t *testing.T) {
	c := cacheCases[0]
	dir, cache := modules(t, c.steps[0]), NewModuleCache()
	reads := func() int {
		was := cache.reads
		cache.LoadINC([]byte(c.src), known(dir, perlLib))
		return cache.reads - was
	}
	first := reads()
	if again := reads(); first == 0 || again != 0 {
		t.Errorf("the first load parses %d paths and the second %d, want some and none", first, again)
	}
	if err := os.WriteFile(filepath.Join(dir, "Pb.pm"), []byte(exports("Pb", "pb", "()")), 0o644); err != nil {
		t.Fatal(err)
	}
	if changed := reads(); changed != 1 {
		t.Errorf("a load after Pb.pm changes parses %d paths, want Pb's alone", changed)
	}
	// perl's error at a use before them ends no module's reading
	cache = NewModuleCache()
	missing := []byte("use Nope;\n" + c.src)
	sameResult(t, "after an error", cache.LoadINC(missing, known(dir, perlLib)), LoadINC(missing, known(dir, perlLib)))
	if after := reads(); after != 0 {
		t.Errorf("a load after one with an error parses %d paths, want none", after)
	}
}

// TestModuleCacheLetsGoOfReplaced: a reading that another takes the place of is let go, and the size the cache counts is
// that of the readings it holds.
func TestModuleCacheLetsGoOfReplaced(t *testing.T) {
	dir, cache := modules(t, map[string]string{"M.pm": "package M;\nuse P;\np 1;\nsub m ($) { 1 }\n1;\n", "P.pm": exports("P", "p", "($)")}), NewModuleCache()
	key := readingKey{src: "package M;\nuse P;\np 1;\nsub m ($) { 1 }\n1;\n"}
	held := func() weak.Pointer[reading] {
		cache.LoadINC([]byte("use M;\n"), known(dir, perlLib))
		return weak.Make(cache.readings[key].reading)
	}
	first := held()
	if err := os.WriteFile(filepath.Join(dir, "P.pm"), []byte(exports("P", "p", "()")), 0o644); err != nil {
		t.Fatal(err)
	}
	second := held()
	runtime.GC()
	if first.Value() != nil {
		t.Error("the reading replaced is still held")
	}
	if second.Value() == nil || second == first {
		t.Error("the reading that takes its place is not held")
	}
	size := 0
	for key, e := range cache.readings {
		size += sizeOf(e) + len(key.src)
	}
	if size != cache.size {
		t.Errorf("the cache counts %d bytes, and holds %d", cache.size, size)
	}
}

// TestSourceHintsAskedOnce: one cache's loads ask a module's source for its hints once, and again under another @INC,
// from another working directory and where a file it rests on has changed.
func TestSourceHintsAskedOnce(t *testing.T) {
	dir := modules(t, map[string]string{"Moose.pm": "package Moose;\nuse Helper;\nsub import { 1 }\n1;\n", "Helper.pm": "package Helper;\n1;\n"})
	other, cache, inc := t.TempDir(), NewModuleCache(), known(dir, perlLib)
	inc.Cwd = dir
	asked := func(what string, want int) {
		t.Helper()
		was := cache.sourced
		sameResult(t, what, cache.LoadINC([]byte("use Moose;\n"), inc), LoadINC([]byte("use Moose;\n"), inc))
		if got := cache.sourced - was; got != want {
			t.Errorf("%s: %d sources are read for their hints, want %d", what, got, want)
		}
	}
	asked("the first load", 1)
	asked("the second", 0)
	inc.Include = []string{other}
	asked("another @INC", 1)
	asked("the same again", 0)
	inc.Cwd = other
	asked("another working directory", 1)
	asked("the same again", 0)
	if err := os.WriteFile(filepath.Join(dir, "Helper.pm"), []byte("package Helper;\n2;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	asked("a file it rests on changed", 1)
	if err := os.WriteFile(filepath.Join(dir, "Moose.pm"), []byte("package Moose;\nsub import { feature->import('say') }\n1;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	asked("a hint", 1)
	asked("a hint is not held", 1)
}

// TestSourceHintsAfterNames: what a source shows after one whose import reads another by the names it is given is not
// taken for a file that gives other names.
func TestSourceHintsAfterNames(t *testing.T) {
	dir := modules(t, map[string]string{
		"Moose.pm":                  "package Moose;\nsub import { for my $f (@_) { if ($f eq '-s') { Mojolicious::Lite->import } } }\n1;\n",
		"Mojolicious/Lite.pm":       "package Mojolicious::Lite;\nsub import { feature->import('isa') }\n1;\n",
		"other/Mojolicious/Lite.pm": "package Mojolicious::Lite;\nsub import { 1 }\n1;\n",
		"Moose/Role.pm":             "package Moose::Role;\nuse Mojolicious::Lite;\nour $y;\nmy $x = $y isa Foo;\nsub import { 1 }\n1;\n"})
	file := func(name string) []byte {
		return []byte("use Moose '" + name + "';\nuse lib '" + filepath.Join(dir, "other") + "';\nuse Moose::Role;\n")
	}
	gap := func(name string) bool {
		return slices.ContainsFunc(LoadINC(file(name), known(dir, perlLib)).Unread, func(u Unread) bool { return u.Module == "Moose::Role" })
	}
	if gap("-s") || !gap("y") {
		t.Fatal("the names do not decide what Moose::Role leaves unread")
	}
	for _, names := range [][]string{{"-s", "y"}, {"y", "-s"}} {
		cache := NewModuleCache()
		for _, name := range names {
			sameResult(t, fmt.Sprintf("%s of %v", name, names), cache.LoadINC(file(name), known(dir, perlLib)), LoadINC(file(name), known(dir, perlLib)))
		}
	}
}

// TestSourceHintsOfOwnPackage: what a source shows with a module read from disk is not taken for a file whose BEGIN
// block has put a package of its own in %INC in that module's place, nor the other way round.
func TestSourceHintsOfOwnPackage(t *testing.T) {
	dir := modules(t, map[string]string{"Moose.pm": "package Moose;\nuse Helper;\nmy $x = $y isa Foo;\nsub import { 1 }\n1;\n",
		"Helper.pm": "package Helper;\nsub import { feature->import('isa') }\n1;\n"})
	cache := NewModuleCache()
	disk, own := "use Moose;\n", "package Helper;\nsub import { 1 }\npackage main;\nBEGIN { $INC{'Helper.pm'} = 1 }\nuse Moose;\n"
	if reflect.DeepEqual(LoadINC([]byte(disk), known(dir, perlLib)).Unread, LoadINC([]byte(own), known(dir, perlLib)).Unread) {
		t.Fatal("the two files leave the same unread")
	}
	for i, src := range []string{disk, own, disk} {
		sameResult(t, fmt.Sprintf("load %d", i+1), cache.LoadINC([]byte(src), known(dir, perlLib)), LoadINC([]byte(src), known(dir, perlLib)))
	}
}

// TestModuleCacheReplacedHints: a load of modules held gives them the hints a load that reads them does, of a sub that
// takes the place of a builtin or of one the module declares, so it parses no path and keeps the reading held.
func TestModuleCacheReplacedHints(t *testing.T) {
	want := map[string]string{
		"an import in a builtin's place":                                      "M::hex",
		"an import in the place of a sub that another import's path declares": "M::p",
	}
	for _, c := range cacheCases {
		name, ok := want[c.name]
		if !ok {
			continue
		}
		delete(want, c.name)
		inc, cache := known(modules(t, c.steps[0]), perlLib), NewModuleCache()
		held := func() *reading {
			cache.LoadINC([]byte(c.src), inc)
			return cache.readings[readingKey{src: c.steps[0]["M.pm"]}].reading
		}
		first := held()
		var got []string
		for _, h := range first.settled.scope.Hints {
			got = append(got, h.Replaced...)
		}
		if !slices.Equal(got, []string{name}) {
			t.Errorf("%s: a load that reads M has %v take another's place, want %s", c.name, got, name)
		}
		reads := cache.reads
		if again := held(); again != first || cache.reads != reads {
			t.Errorf("%s: a load of M as held parses %d paths, want none, and the reading held kept", c.name, cache.reads-reads)
		}
	}
	if len(want) > 0 {
		t.Errorf("no case is named %v", want)
	}
}

// TestModuleCacheHoldsForestAsBuilt: the forest held is the one built, not resolved, so that a load under another scope
// resolves it as an uncached one does.
func TestModuleCacheHoldsForestAsBuilt(t *testing.T) {
	dir, cache := modules(t, map[string]string{"M.pm": "package M;\nuse P;\nprint p (1);\nfoo { 1 } 2;\n1;\n", "P.pm": exports("P", "p", "($)")}), NewModuleCache()
	cache.LoadINC([]byte("use M;\n"), known(dir, perlLib))
	found := false
	for key, e := range cache.readings {
		if !strings.HasPrefix(key.src, "package M;") {
			continue
		}
		found = true
		held := e.reading
		if held.settled == nil || held.last.b.Forest == held.settled.forest {
			t.Fatal("M's reading holds one forest, want the one built and the one resolved")
		}
		tab, err := recognize.Embedded()
		if err != nil {
			t.Fatal(err)
		}
		built := buildAs(tab, []byte(key.src), lex.Path{Stream: held.last.b.Stream}, true, nil).Forest
		if !slices.Equal(built.Nodes, held.last.b.Forest.Nodes) || !slices.Equal(built.Alts, held.last.b.Forest.Alts) || held.last.b.Forest.Gaps != nil {
			t.Error("the forest held is not the one built")
		}
	}
	if !found {
		t.Fatal("M's reading is not held")
	}
}

// TestModuleCacheVersionInCycle: a pragma that uses a module that uses it, with a version, is asked for the $VERSION of
// the path read by then, in a load after the first as in the first.
func TestModuleCacheVersionInCycle(t *testing.T) {
	dir := modules(t, map[string]string{"feature.pm": "package feature;\nour $VERSION = '1.13';\nuse M;\n1;\n",
		"M.pm": "package M;\nuse feature 1.10 'say';\nsay 1;\n1;\n"})
	cache := NewModuleCache()
	for i := range 2 {
		want := LoadINC([]byte("use feature 'say';\n"), known(dir))
		sameResult(t, fmt.Sprintf("load %d", i+1), cache.LoadINC([]byte("use feature 'say';\n"), known(dir)), want)
	}
}

// TestModuleCacheVersionOfItsModule: one source that is two modules, each with its own $VERSION, is read again for the
// second, whose version a module in a cycle with it asks for.
func TestModuleCacheVersionOfItsModule(t *testing.T) {
	src := "package SA;\n$SA::VERSION = '1.00';\npackage feature;\n$feature::VERSION = '1.13';\nuse X;\n1;\n"
	dir, cache := modules(t, map[string]string{"SA.pm": src, "X.pm": "package X;\nuse feature 1.10 'say';\nsay 1;\n1;\n"}), NewModuleCache()
	cache.LoadINC([]byte("use SA;\n"), known(dir))
	if err := os.WriteFile(filepath.Join(dir, "feature.pm"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	file := []byte("use feature 'say';\n")
	sameResult(t, "the second", cache.LoadINC(file, known(dir)), LoadINC(file, known(dir)))
}

// TestModuleCacheKeepsNoPathLeft: a reading one of whose statements read more of a path left behind than its subs is
// not held, since only the last path is.
func TestModuleCacheKeepsNoPathLeft(t *testing.T) {
	c := cacheCases[2]
	dir, cache := modules(t, c.steps[0]), NewModuleCache()
	cache.LoadINC([]byte(c.src), known(dir, perlLib))
	for key, e := range cache.readings {
		if e.reading == nil {
			continue
		}
		for _, q := range e.reading.asked {
			for _, x := range q.steps {
				if x.whole != nil && x.whole != e.reading.last.f {
					t.Errorf("the reading of %.12q holds a statement of a path left behind", key.src)
				}
			}
		}
	}
}

// TestModuleCacheTagsACopy: a load under another perl reads a module's facts again and leaves the reading held, which
// another load may be reading, as it was.
func TestModuleCacheTagsACopy(t *testing.T) {
	src := "package V;\nsub import { feature->import('say') if $] >= 5.036 }\n1;\n"
	dir, cache := modules(t, map[string]string{"V.pm": src}), NewModuleCache()
	inc := known(dir)
	inc.Version = "5.042000"
	cache.LoadINC([]byte("use V;\n"), inc)
	held := cache.readings[readingKey{src: src}].reading
	settled, facts, version := held.settled, held.settled.facts, held.settled.tag.version
	inc.Version = "5.010000"
	cache.LoadINC([]byte("use V;\n"), inc)
	if held.settled != settled || settled.facts != facts || settled.tag.version != version {
		t.Error("the reading held was changed")
	}
	if now := cache.readings[readingKey{src: src}].reading; now.settled.tag.version != "5.010000" {
		t.Errorf("the reading held is of perl %s, want the last load's", now.settled.tag.version)
	}
}

// TestModuleCacheHeldFactsStay: a load adds to its own copy of a module's facts, not to the ones held.
func TestModuleCacheHeldFactsStay(t *testing.T) {
	src := "package M;\nuse Exporter 'import';\nour @EXPORT = qw(m);\nsub m ($) { 1 }\nuse P;\n1;\n"
	dir, cache := modules(t, map[string]string{"M.pm": src, "P.pm": "package P;\n*M::q = sub ($$) { 1 };\npackage P::In;\nsub i { 1 }\n1;\n"}), NewModuleCache()
	load := func() { cache.LoadINC([]byte("use M;\nm 1;\n"), known(dir, perlLib)) }
	load()
	held := map[readingKey]Facts{}
	for key, e := range cache.readings {
		if e.reading != nil && e.reading.settled != nil && e.reading.settled.facts != nil {
			held[key] = *e.reading.settled.facts.copied()
		}
	}
	if _, ok := held[readingKey{src: src}]; !ok {
		t.Fatal("M's facts are not held")
	}
	load()
	for key, was := range held {
		if now := *cache.readings[key].reading.settled.facts; !reflect.DeepEqual(now, was) {
			t.Errorf("the facts held of %.12q are\n%+v\nafter a load, and before it\n%+v", key.src, now, was)
		}
	}
}

// TestModuleCacheDeclaredKey: a source read as a .tpm's declarations and as a module's is two readings.
func TestModuleCacheDeclaredKey(t *testing.T) {
	src := "package T;\nsub t($x) Str;\n1;\n"
	dir := modules(t, map[string]string{"U.pm": src})
	decl := func(name string) ([]byte, bool) {
		if name == "T" {
			return []byte(src), true
		}
		return declarations.DeclarationFile(name)
	}
	for _, file := range []string{"use T;\nuse U;\n", "use U;\nuse T;\n"} {
		cached, plain := newSession(known(dir), decl), newSession(known(dir), decl)
		cached.cache = NewModuleCache()
		sameResult(t, file, cached.load([]byte(file)), plain.load([]byte(file)))
	}
}

// TestModuleCacheUTF16: a UTF-16 module and the same text in UTF-8 are two readings: perl reads the first under use
// utf8, and a refusal's byte is the file's.
func TestModuleCacheUTF16(t *testing.T) {
	bad := "package B1;\nuse strict;\nsub {;\n"
	wide := []byte{0xFE, 0xFF}
	for _, u := range utf16.Encode([]rune(bad)) {
		wide = append(wide, byte(u>>8), byte(u))
	}
	dir, cache := t.TempDir(), NewModuleCache()
	for i, src := range [][]byte{[]byte(bad), wide, []byte(bad), wide} {
		if err := os.WriteFile(filepath.Join(dir, "B1.pm"), src, 0o644); err != nil {
			t.Fatal(err)
		}
		want := LoadINC([]byte("use B1;\n"), known(dir, perlLib))
		if len(want.Refused) != 1 {
			t.Fatalf("refused %v, want B1", want.Refused)
		}
		sameResult(t, fmt.Sprintf("load %d", i+1), cache.LoadINC([]byte("use B1;\n"), known(dir, perlLib)), want)
	}
}

// constantUses are a module P that exports PI, with an empty prototype, and Big, of lines copies of line, each with its
// number, in which PI decides how a / reads.
func constantUses(lines int, line string) map[string]string {
	var b strings.Builder
	b.WriteString("package Big;\nuse P;\n")
	for i := range lines {
		fmt.Fprintf(&b, line, i)
	}
	b.WriteString("1;\n")
	return map[string]string{"P.pm": exports("P", "PI", "()"), "Big.pm": b.String()}
}

// liveHeap is the heap in use once what is not referred to is freed.
func liveHeap() int {
	runtime.GC()
	runtime.GC() // a sync.Pool keeps what it held through one
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return int(m.HeapAlloc)
}

// TestModuleCacheHoldsOnePath: neither what a cache holds of a module nor what a plain load holds at a time grows with
// the paths the module takes: four times the lines, and so the paths, hold about four times the heap and not sixteen.
func TestModuleCacheHoldsOnePath(t *testing.T) {
	for _, line := range []string{"my $x%d = PI / 2;\n", "sub area%d { my $r = shift; return $r * PI / 180; }\n"} {
		holdsOnePath(t, line)
	}
}

func holdsOnePath(t *testing.T, line string) {
	t.Helper()
	const n = 50
	var held, live [2]int
	for i, lines := range []int{n, 4 * n} {
		files := constantUses(lines, line)
		inc := INC{Include: []string{modules(t, files)}}
		cache := NewModuleCache()
		cache.LoadINC([]byte("use Big;\n"), inc)
		for _, e := range cache.readings {
			if e.reading != nil && len(e.reading.asked) >= lines {
				held[i] = e.size
			}
		}
		tab, err := recognize.Embedded()
		if err != nil {
			t.Fatal(err)
		}
		src := []byte(files["Big.pm"])
		c := &compiler{s: newSession(inc, declarations.DeclarationFile), tab: tab, src: src, sc: &fileScope{}}
		base, asked := liveHeap(), 0
		forest.Decide(tab, src, false, func(at int, p lex.Path, f func() *forest.Forest) forest.Scope {
			scope := c.at(at, p, f)
			if asked++; asked%(lines/5) == 0 {
				live[i] = max(live[i], liveHeap()-base)
			}
			return scope
		}, nil)
		if held[i] == 0 || asked < lines {
			t.Fatalf("%d lines: a reading of %d bytes held and %d questions asked, want one for each line", lines, held[i], asked)
		}
	}
	if held[1] > 7*held[0] || live[1] > 7*live[0] {
		t.Errorf("%q: %d lines hold %d bytes in a cache and %d in a load, and %d lines %d and %d", line, n, held[0], live[0], 4*n, held[1], live[1])
	}
}

// TestSizeOfPartsOfAnArray: parts of one array are counted by what each holds, not by the array's rest each could grow into.
func TestSizeOfPartsOfAnArray(t *testing.T) {
	array := make([]int64, 1000)
	var parts [][]int64
	for i := range array {
		parts = append(parts, array[i:i+1])
	}
	if got, header := sizeOf(parts), 24*len(parts); got != header+8*len(array) {
		t.Errorf("1,000 parts of an array of 8,000 bytes are counted %d bytes, want %d", got, header+8*len(array))
	}
}

// TestModuleCacheLimit: past its limit a cache drops the readings least recently used, holds none larger than a
// quarter of it, and still gives what an uncached load gives.
func TestModuleCacheLimit(t *testing.T) {
	mod := func(name string, pad int) string {
		return fmt.Sprintf("package %s;\nour @EXPORT = qw(%s);\nsub %s ($) { 1 }\n#%s\n1;\n", name, strings.ToLower(name), strings.ToLower(name), strings.Repeat("x", pad))
	}
	dir := modules(t, map[string]string{"M1.pm": mod("M1", 400), "M2.pm": mod("M2", 400), "M3.pm": mod("M3", 400), "M4.pm": mod("M4", 400), "M5.pm": mod("M5", 400), "Big.pm": mod("Big", 90000)})
	cache := NewModuleCache()
	cache.LoadINC([]byte("use M1;\n"), INC{Include: []string{dir}})
	one := cache.size
	cache = NewModuleCache()
	cache.limit = 4*one + one/2 // four of them, of a size but for a few bytes
	load := func(name string) int {
		before, src := cache.reads, []byte("use "+name+";\n")
		sameResult(t, name, cache.LoadINC(src, INC{Include: []string{dir}}), LoadINC(src, INC{Include: []string{dir}}))
		total := 0
		for _, e := range cache.readings {
			total += e.size
		}
		if total != cache.size || total > cache.limit {
			t.Fatalf("after %s: the readings are %d bytes, counted %d, of a limit of %d", name, total, cache.size, cache.limit)
		}
		return cache.reads - before
	}
	for _, c := range []struct {
		name  string
		reads int
	}{{"M1", 1}, {"M2", 1}, {"M3", 1}, {"M4", 1}, {"M1", 0}, {"M5", 1}, {"M1", 0}, {"M2", 1}, {"Big", 1}, {"Big", 1}, {"M2", 0}} {
		if got := load(c.name); got != c.reads {
			t.Errorf("%s: %d paths parsed, want %d", c.name, got, c.reads)
		}
	}
}

// TestModuleCacheConcurrent: loads at the same time, of files that share modules and under two perls, each give what an
// uncached load gives.
func TestModuleCacheConcurrent(t *testing.T) {
	files := map[string]string{"V.pm": "package V;\nuse Tw;\nsub import { feature->import('say') if $] >= 5.036 }\n1;\n"}
	for name, src := range cacheCases[0].steps[0] {
		files[name] = src
	}
	dir, cache := modules(t, files), NewModuleCache()
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			inc := known(dir, perlLib)
			for k := range 6 {
				inc.Version = []string{"5.042000", "5.010000"}[(i+k)%2]
				src := []byte([]string{"use V;\nsay 1;\n", "use Tw;\nuse V;\ninner 1;\n"}[k%2])
				sameResult(t, fmt.Sprintf("goroutine %d load %d", i, k), cache.LoadINC(src, inc), LoadINC(src, inc))
			}
		}()
	}
	wg.Wait()
}

// TestModuleCacheImporters: files that use one module and one required file from different packages share their readings,
// and each has the subs in its own package, while one that a BEGIN block of theirs puts in a package it names stays
// there. perl 5.42.0 accepts and refuses the same.
func TestModuleCacheImporters(t *testing.T) {
	inc := inDir(modules(t, map[string]string{
		"Im.pm": "package Im;\nuse Exporter 'import';\nour @EXPORT = 'f';\nBEGIN { package Q; *u = sub ($$) { 1 } }\nsub f ($$) { 1 }\n1;\n",
		"h.pl":  "sub h ($$) { 1 }\nBEGIN { *g = sub ($$) { 1 } }\n1;\n",
	}))
	tab, err := recognize.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	cache := NewModuleCache()
	inP, inR := "BEGIN { package P; require Im; Im->import; require './h.pl' } ", "package R; use Im; BEGIN { require './h.pl' } "
	cache.LoadINC([]byte(inP), inc)
	first := cache.reads
	for _, importer := range []struct{ src, pkg string }{{inR, "R"}, {inP, "P"}, {inR, "R"}} {
		for word, in := range map[string]string{"f": importer.pkg, "g": importer.pkg, "h": importer.pkg, "u": "Q"} {
			for _, pkg := range []string{"P", "Q", "R"} {
				src := []byte(importer.src + "package " + pkg + "; " + word + " 1, 2;\n")
				res := cache.LoadINC(src, inc)
				sameResult(t, string(src), res, LoadINC(src, inc))
				if f, _ := res.Parse(tab, src); (f != nil) != (pkg == in) {
					t.Errorf("%s: a tree %v, want %v; unread %+v", src, f != nil, pkg == in, res.Unread)
				}
			}
		}
	}
	if first == 0 || cache.reads != first {
		t.Errorf("the first load parses %d paths and those after it %d, want some and none", first, cache.reads-first)
	}
}
