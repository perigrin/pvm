// ABOUTME: Tests that the loader decodes a UTF-16 file or module as perl 5.42.0 does, every position still the file's bytes.
// ABOUTME: Each case is read as the same text saved as UTF-8 is, its positions mapped onto the UTF-16 bytes.

package load

import (
	"fmt"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"unicode/utf16"

	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/chart/recognize"
	"tamarou.com/pvm/internal/lexer"
)

// utf16Bytes is text as UTF-16, little-endian or big, opening with a byte order mark where bom.
func utf16Bytes(text string, big, bom bool) []byte {
	var b []byte
	put := func(u uint16) {
		if big {
			b = append(b, byte(u>>8), byte(u))
		} else {
			b = append(b, byte(u), byte(u>>8))
		}
	}
	if bom {
		put(0xFEFF)
	}
	for _, u := range utf16.Encode([]rune(text)) {
		put(u)
	}
	return b
}

// forms are the UTF-16 files of one text: the offset in the file of each of the text's bytes is at(i) = skip + 2*i.
var forms = []struct {
	name     string
	big, bom bool
	skip     int
}{{"LE with a mark", false, true, 2}, {"BE with a mark", true, true, 2}, {"LE with no mark", false, false, 0}, {"BE with no mark", true, false, 0}}

// onto is ds, read from plain text, with each position at its place in the UTF-16 file the text is.
func onto(ds []Decl, skip int) []Decl {
	out := slices.Clone(ds)
	for i := range out {
		out[i].Pos = skip + 2*out[i].Pos
	}
	return out
}

// TestLoadUTF16File: `use constant PI => 3; print PI + 1;` and an import whose prototype decides a parse, saved as
// UTF-16, declare what they declare as plain text, at the bytes of the UTF-16 file (perl 5.42.0 decodes the file and
// prints 4), and the file parses under that scope as the plain one does.
func TestLoadUTF16File(t *testing.T) {
	tab, err := recognize.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	for _, plain := range []string{
		"use constant PI => 3; print PI + 1;\n",
		"package Foo; use List::Util qw(max); my @x = (max 1, 2), 3;\n",
	} {
		psc, pres := scopeOf([]byte(plain))
		if len(pres.Decls) == 0 {
			t.Fatalf("%q declares nothing as plain text: %+v", plain, pres)
		}
		pf, _ := forest.Parse(tab, []byte(plain), psc)
		for _, c := range forms {
			file := utf16Bytes(plain, c.big, c.bom)
			sc, res := scopeOf(file)
			if want := onto(pres.Decls, c.skip); !reflect.DeepEqual(res.Decls, want) || !reflect.DeepEqual(res.Loaded, pres.Loaded) {
				t.Errorf("%q, %s: declarations\n%+v\nloaded %v, want\n%+v\nloaded %v", plain, c.name, res.Decls, res.Loaded, want, pres.Loaded)
			}
			f, ref := forest.Parse(tab, file, sc)
			if f == nil || pf == nil || f.Readings != pf.Readings || len(f.Nodes) != len(pf.Nodes) {
				t.Errorf("%q, %s: parses %v (%+v), want the plain text's forest", plain, c.name, f != nil, ref)
			}
		}
	}
}

// TestLoadUTF16Unread: an import of a module nothing finds is a compile error in perl, which decodes the file and says
// so; a UTF-16 file gets the plain text's Result, its position the file's, and no empty one.
func TestLoadUTF16Unread(t *testing.T) {
	const plain = "use No::Such::Module::Here;\nprint 1;\n"
	want := Load([]byte(plain))
	if want.Error == nil && len(want.Unread) == 0 {
		t.Fatalf("plain text records neither an error nor an unread import: %+v", want)
	}
	for _, c := range forms {
		got := Load(utf16Bytes(plain, c.big, c.bom))
		wantUnread := slices.Clone(want.Unread)
		for i := range wantUnread {
			wantUnread[i].Pos = c.skip + 2*wantUnread[i].Pos
		}
		if !reflect.DeepEqual(got.Unread, wantUnread) {
			t.Errorf("%s: unread %+v, want %+v", c.name, got.Unread, wantUnread)
		}
		if (got.Error == nil) != (want.Error == nil) {
			t.Fatalf("%s: error %+v, want %+v", c.name, got.Error, want.Error)
		}
		if want.Error != nil {
			if g := *got.Error; g.Module != want.Error.Module || g.Line != want.Error.Line || g.Pos != c.skip+2*want.Error.Pos || g.Message != want.Error.Message {
				t.Errorf("%s: error %+v, want %+v at byte %d", c.name, g, *want.Error, c.skip+2*want.Error.Pos)
			}
		}
	}
}

// TestLoadUTF16Module: a module saved as UTF-16, with a mark or without, is read as perl 5.42.0 reads it (`use lib
// "lib"; use Heart;` prints what the plain module does), so the file using it gets what it gets from the plain one.
func TestLoadUTF16Module(t *testing.T) {
	const mod = "package Heart;\nuse Exporter qw(import);\nour @EXPORT = qw(beat);\nsub beat ($) { $_[0] }\n1;\n"
	src := []byte("use Heart; my @x = (beat 1, 2);\n")
	plain := Load(src, modules(t, map[string]string{"Heart.pm": mod}))
	if i := slices.IndexFunc(plain.Decls, func(d Decl) bool { return d.Name == "beat" }); i < 0 || plain.Decls[i].Prototype != "($)" {
		t.Fatalf("plain module: beat is not imported with prototype ($): %+v", plain)
	}
	for _, c := range forms {
		got := Load(src, modules(t, map[string]string{"Heart.pm": string(utf16Bytes(mod, c.big, c.bom))}))
		if !reflect.DeepEqual(got.Decls, plain.Decls) || !reflect.DeepEqual(got.Loaded, plain.Loaded) || len(got.Refused) != 0 {
			t.Errorf("%s: module gives %+v (refused %+v), want %+v", c.name, got, got.Refused, plain.Decls)
		}
	}
}

// TestLoadUTF16ModuleMalformed: a UTF-16 module with a lone surrogate is one perl dies on ("Malformed UTF-16
// surrogate"), so the loader refuses it and says so, rather than reading it as bytes.
func TestLoadUTF16ModuleMalformed(t *testing.T) {
	mod := string(utf16Bytes("package Heart;\n1;\n", false, true)) + "\x00\xdc"
	res := Load([]byte("use Heart;\n"), modules(t, map[string]string{"Heart.pm": mod}))
	if len(res.Refused) != 1 || res.Refused[0].Module != "Heart" || !strings.Contains(res.Refused[0].Reason, "lex-unmapped") {
		t.Errorf("a malformed UTF-16 module: refused %+v, want Heart refused lex-unmapped", res.Refused)
	}
}

// TestLoadUTF16Identifiers: the package a UTF-16 file opens, `package Cœur;`, is the package its use statements import
// into (perl 5.42.0 reads the decoded file as characters, with no use utf8), and both corpus files, which hold that
// line, build a forest and load.
func TestLoadUTF16Identifiers(t *testing.T) {
	const text = "package Cœur;\nuse List::Util qw(max);\nmy $\u00e9 = max 1, 2;\n"
	for _, c := range forms {
		res := Load(utf16Bytes(text, c.big, c.bom))
		if i := slices.IndexFunc(res.Decls, func(d Decl) bool { return d.Name == "max" }); i < 0 || res.Decls[i].Package != "Cœur" {
			t.Errorf("%s: max is not imported into Cœur: %+v (unread %+v)", c.name, res.Decls, res.Unread)
		}
		if b := Build(utf16Bytes(text, c.big, c.bom)); b.Forest == nil {
			t.Errorf("%s: refused %+v", c.name, b.Refusal)
		}
	}
	// the same text as UTF-8 is refused at the é, as perl refuses it with use utf8 off
	if b := Build([]byte(text)); b.Forest != nil || b.Refusal.Reason != "lex-unmapped" {
		t.Errorf("the text as UTF-8: forest %v, refusal %+v, want lex-unmapped", b.Forest != nil, b.Refusal)
	}
	for _, path := range []string{
		"/opt/corpora/perl5/cpan/Module-Metadata/corpus/BOMTest/UTF16LE.pm",
		"/opt/corpora/perl5/cpan/Module-Metadata/corpus/BOMTest/UTF16BE.pm",
	} {
		src, err := os.ReadFile(path)
		if err != nil {
			t.Skipf("%v", err)
		}
		b := Build(src)
		if b.Forest == nil {
			t.Errorf("%s: refused %+v", path, b.Refusal)
			continue
		}
		if res := b.Load(); res.Error != nil || len(res.Unread) != 0 {
			t.Errorf("%s: load gives error %+v, unread %+v", path, res.Error, res.Unread)
		}
		dec, _, _ := lex.Decode(src)
		f := scanAs(dec, &lex.Stream{Raw: lexer.TokenizeUTF8(dec)}, true)
		if pk := f.packages(); len(pk) == 0 || pk[len(pk)-1] != "Cœur" {
			t.Errorf("%s: the package in force at the end is %q, want Cœur", path, pk[len(pk)-1])
		}
	}
}

// TestLoadUTF16ModuleRefusedByte: a UTF-16 module the chart refuses (here, a syntax error) gives its byte in the file
// and its line, as the plain module's message gives them in its own.
func TestLoadUTF16ModuleRefusedByte(t *testing.T) {
	const mod = "package Heart;\nmy $x = 1 +;\n1;\n"
	src := []byte("use Heart;\n")
	refusal := func(m string) Refusal {
		res := Load(src, modules(t, map[string]string{"Heart.pm": m}))
		if len(res.Refused) != 1 {
			t.Fatalf("refused %+v, want the module refused once", res.Refused)
		}
		return res.Refused[0]
	}
	plain := refusal(mod)
	var line, at int
	if _, err := fmt.Sscanf(plain.Reason, "the chart refuses Heart: grammar at line %d (byte %d)", &line, &at); err != nil {
		t.Fatalf("the plain module's refusal %q: %v", plain.Reason, err)
	}
	for _, c := range forms {
		want := fmt.Sprintf("the chart refuses Heart: grammar at line %d (byte %d)", line, c.skip+2*at)
		if got := refusal(string(utf16Bytes(mod, c.big, c.bom))); got.Reason != want {
			t.Errorf("%s: %q, want %q", c.name, got.Reason, want)
		}
	}
}

// TestLoadUTF16RefusedFile: a file the chart refuses has its use statements before the refused byte read and those after
// it as gaps (Result.Unread), and for a UTF-16 file each is decoded and its position the file's bytes, as the plain
// text's is in its own.
func TestLoadUTF16RefusedFile(t *testing.T) {
	const plain = "use Decls;\nmy $x = 1 +;\nuse List::Util qw(max);\n"
	dir := modules(t, map[string]string{"Decls.pm": "package Decls;\nuse Exporter 'import';\nour @EXPORT = qw(one);\nsub one ($$) { 1 }\n1;\n"})
	want := Load([]byte(plain), dir)
	if len(want.Unread) != 1 || want.Unread[0].Module != "List::Util" || len(want.Decls) != 1 || want.Decls[0].Name != "one" {
		t.Fatalf("the plain text's imports: %+v, unread %+v", want.Decls, want.Unread)
	}
	for _, c := range forms {
		got := Load(utf16Bytes(plain, c.big, c.bom), dir)
		if len(got.Unread) != 1 || got.Unread[0].Module != "List::Util" || got.Unread[0].Pos != c.skip+2*want.Unread[0].Pos {
			t.Errorf("%s: unread %+v, want List::Util at byte %d", c.name, got.Unread, c.skip+2*want.Unread[0].Pos)
		}
		if len(got.Decls) != 1 || got.Decls[0].Name != "one" || got.Decls[0].Pos != c.skip+2*want.Decls[0].Pos {
			t.Errorf("%s: declared %+v, want one at byte %d", c.name, got.Decls, c.skip+2*want.Decls[0].Pos)
		}
	}
}
