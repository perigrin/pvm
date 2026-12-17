// ABOUTME: Tests that Parse reads a source perl takes as UTF-16 as perl 5.42.0 does, its spans offsets into the file as given.
// ABOUTME: Each case is a file perl was run on; a file perl would not decode, or refuses, is held to what perl does with it.

package forest

import (
	"bytes"
	"os"
	"reflect"
	"strings"
	"testing"
	"unicode/utf16"

	"tamarou.com/pvm/internal/chart/lex"
)

// enc is text as UTF-16 code units, little-endian or big, with the byte order mark where bom.
func enc(text string, big, bom bool) []byte {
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

// unenc is the text of UTF-16 code units, the inverse of enc without a mark.
func unenc(b []byte, big bool) string {
	var us []uint16
	for i := 0; i+1 < len(b); i += 2 {
		if big {
			us = append(us, uint16(b[i])<<8|uint16(b[i+1]))
		} else {
			us = append(us, uint16(b[i+1])<<8|uint16(b[i]))
		}
	}
	return string(utf16.Decode(us))
}

// TestParseUTF16BOM: a file perl 5.42.0 decodes from UTF-16 (a byte order mark, FF FE or FE FF, or none and a first
// line of four bytes or more opening xx 00 yy 00 or 00 xx 00 yy; each case below ran `print 42`-shaped on perl
// 5.42.0) parses as its decoded text does, with every span an offset into the file's bytes: the bytes it covers decode
// to the token's text. The characters in the comment and the string are two code units (U+1F600) and one (U+00E9).
func TestParseUTF16BOM(t *testing.T) {
	const text = "# \U0001F600 head\nmy $x = \"é\";\r\nprint $x . 42;\n"
	for _, c := range []struct {
		name      string
		src       string
		big, bom  bool
		wantBytes int // the first span's start, past the mark
	}{
		{"LE with a mark", text, false, true, 2},
		{"BE with a mark", text, true, true, 2},
		{"LE with no mark", text, false, false, 0},
		{"BE with no mark", text, true, false, 0},
		{"LE with no mark, a first line of four bytes", "1;\nmy $x = 1;\n", false, false, 0},
		{"BE with no mark, a first line of four bytes", " ;\nmy $x = 1;\n", true, false, 0},
		{"LE with a mark, a first line of one character", "\nmy $x = 1;\n", false, true, 0},
		{"BE with a mark, a first line of one character", "\nmy $x = 1;\n", true, true, 0},
	} {
		file := enc(c.src, c.big, c.bom)
		plain, _ := Parse(committedTables(t), []byte(c.src), Scope{})
		f, ref := Parse(committedTables(t), file, Scope{})
		if plain == nil || f == nil {
			t.Errorf("%s: refused %+v, its decoded text refused %v", c.name, ref, plain == nil)
			continue
		}
		if got, want := dump(f), dump(plain); got != want {
			t.Errorf("%s: forest\n%s\nwant the decoded text's\n%s", c.name, got, want)
		}
		if len(f.Spans) != len(plain.Spans) {
			t.Fatalf("%s: %d spans, want %d", c.name, len(f.Spans), len(plain.Spans))
		}
		for k, sp := range plain.Spans {
			got := f.Spans[k]
			if got.Start < 0 || got.End > int32(len(file)) || got.Start > got.End {
				t.Fatalf("%s: edge %d spans %v, outside the %d-byte file", c.name, k, got, len(file))
			}
			if want := c.src[sp.Start:sp.End]; unenc(file[got.Start:got.End], c.big) != want {
				t.Errorf("%s: edge %d spans bytes %d..%d, which read %q, want %q", c.name, k, got.Start, got.End, unenc(file[got.Start:got.End], c.big), want)
			}
		}
	}
}

// TestParseUTF16Edges: perl 5.42.0 drops an odd final byte (`print 4` from "print 42" less its last byte, prints 4),
// reads a file of FE FF alone as an empty program, and reads a surrogate pair as one character.
func TestParseUTF16Edges(t *testing.T) {
	tab := committedTables(t)
	odd := append(enc("my $x = 1;", false, true), 0x32)
	if f, ref := Parse(tab, odd, Scope{}); f == nil || len(f.Spans) != 5 || f.Spans[4] != (Span{20, 22}) {
		t.Errorf("an odd final byte: refusal %+v, forest %v", ref, f)
	}
	if f, ref := Parse(tab, []byte("\xfe\xff"), Scope{}); f == nil || len(f.Spans) != 0 {
		t.Errorf("FE FF alone: refusal %+v, want an empty program", ref)
	}
}

// TestParseUTF16Refused: what perl 5.42.0 refuses of a UTF-16-looking file the chart refuses, lex-unmapped, at the
// byte it names. perl dies "Unsupported script encoding UTF-32LE" on FF FE and a NUL pair or the end of the first
// line, and UTF-32BE on 00 00 FE FF; "Malformed UTF-16 surrogate" on a surrogate without its partner (a high one
// last, a low one first, a high one before a non-surrogate); "Unrecognized character \x{feff}" on U+FEFF opening the
// decoded text, which it does not take as a second mark.
func TestParseUTF16Refused(t *testing.T) {
	tab := committedTables(t)
	ok := enc("my $x = 1;", false, true)
	for _, c := range []struct {
		name string
		src  []byte
		at   int
	}{
		{"UTF-32LE mark, the end of the file", []byte("\xff\xfe"), 0},
		{"UTF-32LE mark, one NUL", []byte("\xff\xfe\x00"), 0},
		{"UTF-32LE mark, two NULs", []byte("\xff\xfe\x00\x00p\x00\x00\x00"), 0},
		{"UTF-32BE mark", []byte("\x00\x00\xfe\xffp\x00\x00\x00"), 0},
		{"a high surrogate last", append(append([]byte{}, ok...), 0x00, 0xD8), len(ok)},
		{"a low surrogate", append(append([]byte{}, ok[:4]...), 0x00, 0xDC), 4},
		{"a high surrogate before a letter", append(append([]byte{}, ok[:4]...), 0x00, 0xD8, 'a', 0), 4},
		{"a second mark", enc("\ufeffmy $x = 1;", false, true), 2},
	} {
		if f, ref := Parse(tab, c.src, Scope{}); f != nil || !reflect.DeepEqual(ref, Refusal{Byte: c.at, Reason: "lex-unmapped"}) {
			t.Errorf("%s: refusal %+v, want lex-unmapped at byte %d", c.name, ref, c.at)
		}
	}
}

// TestParseNotUTF16NotDecoded: perl 5.42.0 reads these as the bytes they are, and so does Parse, each span an offset
// into the file with nothing mapped: an ASCII source, a UTF-8 one, a NUL byte in a string or after __END__, and
// text whose first line is under four bytes, which perl does not detect as UTF-16 whatever follows (it dies of a
// syntax error on the NUL bytes; so does the chart, as it refuses them).
func TestParseNotUTF16NotDecoded(t *testing.T) {
	tab := committedTables(t)
	for _, src := range []string{
		"my $x = 1;\n",
		"my $s = \"é\";\n",
		"my $x = \"a\x00b\";\n",
		"my $x = 1;\n__END__\n\x00\x00\x00\x00\n",
		"a\x00\nmy $x = 1;\n",
		"\x00a\nmy $x = 1;\n",
		"\x00A\x00\x00my $x = 1;\n", // BE, but the fourth byte is NUL: perl reads bytes (a syntax error)
		"\x00\x00my $x = 1;\n",      // no FE FF after 00 00, so no UTF-32 and no UTF-16
		"A\x00\x00\x00my $x = 1;\n", // LE, but the third byte is NUL
	} {
		if dec, pos, bad := lex.Decode([]byte(src)); !bytes.Equal(dec, []byte(src)) || pos != nil || bad != -1 {
			t.Errorf("%q: decoded to %q, pos %v, bad %d", src, dec, pos, bad)
		}
	}
	for _, src := range []string{"my $x = 1;\n", "my $s = \"é\";\n", "my $x = \"a\x00b\";\n", "my $x = 1;\n__END__\n\x00\x00\x00\x00\n"} {
		f, ref := Parse(tab, []byte(src), Scope{})
		if f == nil {
			t.Errorf("%q: refused %+v", src, ref)
			continue
		}
		for k, sp := range f.Spans {
			if k == 0 && src[sp.Start:sp.End] != "my" {
				t.Errorf("%q: first span is %q, want my", src, src[sp.Start:sp.End])
			}
		}
	}
	if f, ref := Parse(tab, enc("1\nmy $x = 1;\n", false, false), Scope{}); f != nil {
		t.Errorf("a UTF-16LE file with a first line of three bytes parsed, its refusal %+v; perl reads it as bytes and dies", ref)
	}
}

// TestSubjectFactsUTF16: SubjectFacts reports what Parse accepts and reads the lines perl numbers, so a UTF-16 file
// is OK, with the plain text's prototypes and call sites, as Parse accepts it.
func TestSubjectFactsUTF16(t *testing.T) {
	tab := committedTables(t)
	const plain = "sub f($) { $_[0] }\nmy @x = (f 1, 2);\nprint f 3;\n"
	want := SubjectFacts(tab, []byte(plain), "x.pl", Scope{})
	if !want.OK || len(want.CallSites) == 0 {
		t.Fatalf("the plain text's facts: %+v", want)
	}
	for _, c := range []struct {
		name     string
		big, bom bool
	}{{"LE with a mark", false, true}, {"BE with a mark", true, true}, {"LE with no mark", false, false}, {"BE with no mark", true, false}} {
		file := enc(plain, c.big, c.bom)
		if f, ref := Parse(tab, file, Scope{}); f == nil {
			t.Fatalf("%s: Parse refuses %+v", c.name, ref)
		}
		if got := SubjectFacts(tab, file, "x.pl", Scope{}); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: facts %+v, want the plain text's %+v", c.name, got, want)
		}
	}
	if got := SubjectFacts(tab, []byte("\xff\xfe"), "x.pl", Scope{}); got.OK {
		t.Errorf("a UTF-32LE mark, which Parse refuses, is OK: %+v", got)
	}
}

// TestParseUTF16ScopeIsFileBytes: a Scope's positions are offsets into the file as given. `f 2;` is a syntax error
// until an import of f applies: from the byte where the word starts it is accepted, from a byte past it refused, in a
// UTF-16 file at its own bytes as in the plain text at its.
func TestParseUTF16ScopeIsFileBytes(t *testing.T) {
	tab := committedTables(t)
	const plain = "my $x = 1;\nf 2;\n"
	at := strings.Index(plain, "f 2")
	file := enc(plain, false, true)
	imp := func(pos int) Scope { return Scope{Imports: []Import{{Name: "f", Pos: pos, Package: "main"}}} }
	for _, c := range []struct {
		name   string
		pos    int
		accept bool
	}{{"from the word", 2 + 2*at, true}, {"from a character past it", 2 + 2*(at+1), false}} {
		if f, ref := Parse(tab, file, imp(c.pos)); (f != nil) != c.accept {
			t.Errorf("an import applying %s (byte %d of the file): refusal %+v, accepted %v, want %v", c.name, c.pos, ref, f != nil, c.accept)
		}
	}
}

// TestRefusalMapped: a refusal that names a byte is mapped through a decoded source's offsets; one that names none (a
// recognizer that could not be built) stays at byte 0, as it is for a source that is no UTF-16. Its loader gaps are
// mapped as its byte is.
func TestRefusalMapped(t *testing.T) {
	pos := []int32{2, 4, 6, 8}
	for _, c := range []struct{ in, want Refusal }{
		{Refusal{Byte: 1, Reason: "lex-unmapped"}, Refusal{Byte: 4, Reason: "lex-unmapped"}},
		{Refusal{Byte: 2, Reason: "grammar"}, Refusal{Byte: 6, Reason: "grammar"}},
		{Refusal{Byte: 3, Reason: "scope"}, Refusal{Byte: 8, Reason: "scope"}},
		{Refusal{Byte: 3, Reason: "scope", Gaps: []Gap{{Pos: 1, Name: "Foo::foo"}}}, Refusal{Byte: 8, Reason: "scope", Gaps: []Gap{{Pos: 4, Name: "Foo::foo"}}}},
		{Refusal{Byte: 0, Reason: "precedence"}, Refusal{Byte: 2, Reason: "precedence"}},
		{Refusal{Reason: "the judged constructor failed"}, Refusal{Reason: "the judged constructor failed"}},
	} {
		if got := c.in.Mapped(pos); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%+v mapped: %+v, want %+v", c.in, got, c.want)
		}
		if got := c.in.Mapped(nil); !reflect.DeepEqual(got, c.in) {
			t.Errorf("%+v mapped through no offsets: %+v, want it unchanged", c.in, got)
		}
	}
}

// corpusUTF16 are the two UTF-16 Perl files among the corpora's 7,962: Module-Metadata's BOMTest files, which carry
// `package Cœur;` and which perl 5.42.0 accepts (`perl -c`: syntax OK).
var corpusUTF16 = []string{
	"/opt/corpora/perl5/cpan/Module-Metadata/corpus/BOMTest/UTF16LE.pm",
	"/opt/corpora/perl5/cpan/Module-Metadata/corpus/BOMTest/UTF16BE.pm",
}

// TestParseUTF16Identifiers: perl 5.42.0 reads a source it decoded from UTF-16 as characters, as under use utf8, so
// `my $é` and `package Cœur` name an identifier with no `use utf8`; the chart parses them, in a file with a mark and
// in one with none, and both corpus files. The same text as UTF-8, with or without a mark, is refused at the é
// (perl: Unrecognized character \xA9, the second byte), since use utf8 is off for it.
func TestParseUTF16Identifiers(t *testing.T) {
	tab := committedTables(t)
	const text = "my $\u00e9 = 1; package Cœur; sub café { $\u00e9 }\n"
	for _, big := range []bool{false, true} {
		for _, bom := range []bool{false, true} {
			if f, ref := Parse(tab, enc(text, big, bom), Scope{}); f == nil {
				t.Errorf("UTF-16 (big %v, mark %v): refused %+v", big, bom, ref)
			}
		}
	}
	// perl 5.42.0 keeps a decoded source UTF-8 through `no utf8` (it prints 42), and refuses it as UTF-8
	const noUTF8 = "no utf8; my $é = 42; print $é;"
	for _, big := range []bool{false, true} {
		if f, ref := Parse(tab, enc(noUTF8, big, !big), Scope{}); f == nil {
			t.Errorf("UTF-16 (big %v) %q: refused %+v", big, noUTF8, ref)
		}
	}
	if f, ref := Parse(tab, []byte(noUTF8), Scope{}); f != nil || ref.Reason != "lex-unmapped" {
		t.Errorf("%q as UTF-8: refusal %+v, want lex-unmapped", noUTF8, ref)
	}
	at := strings.Index(text, "é")
	for _, src := range []string{text, "\xef\xbb\xbf" + text} {
		want := Refusal{Byte: at + 1 + len(src) - len(text), Reason: "lex-unmapped"}
		if f, ref := Parse(tab, []byte(src), Scope{}); f != nil || !reflect.DeepEqual(ref, want) {
			t.Errorf("%q as UTF-8: refusal %+v, want %+v", src[:8], ref, want)
		}
	}
	for _, path := range corpusUTF16 {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Skipf("%v", err)
		}
		if f, ref := Parse(tab, b, Scope{}); f == nil {
			t.Errorf("%s: refused %+v", path, ref)
		}
	}
}

// TestParseUTF16UseBytes: in a source perl 5.42.0 decodes from UTF-16, `use bytes` makes it read the source as bytes
// again, so `my $é` dies ("Can't use global $\xc3 in "my"") unless `use utf8` is in force too; both scope to the
// enclosing block, and a string is no identifier. Each case ran on perl 5.42.0 in LE with a mark and BE without.
func TestParseUTF16UseBytes(t *testing.T) {
	tab := committedTables(t)
	for _, c := range []struct {
		src  string
		dies bool
	}{
		{`use bytes; my $é = 42;`, true},
		{`use bytes; use utf8; my $é = 42;`, false},
		{`use utf8; use bytes; my $é = 42;`, false},
		{`{ use bytes; } my $é = 42;`, false},
		{`use bytes; no bytes; my $é = 42;`, false},
		{`use bytes; use utf8; no utf8; my $é = 42;`, true},
		{`use bytes; { no bytes; my $é = 42; }`, false},
		{`{ use bytes; { my $é = 1; } }`, true},
		{`use bytes; { use utf8; } my $é = 1;`, true},
		{`use bytes; print "é";`, false},
		{`use bytes (); my $é = 42;`, false},
		{`use bytes; require bytes; my $é = 42;`, true},
		{`use bytes; my $t = -bytes; my $é = 42;`, true},
		{`use utf8; use bytes; require utf8; my $é = 42;`, false},
		{`use bytes qw(); my $é = 42;`, false},
		{`use bytes; no bytes (); my $é = 42;`, true},
		{`use bytes (1); my $é = 42;`, true},
		{`use bytes; use utf8 (); my $é = 42;`, true},
		{`use bytes; use utf8 qw( ); my $é = 42;`, true},
		{`use utf8; use bytes; no utf8 (); my $é = 42;`, false},
		{`use bytes; use utf8 (1); my $é = 42;`, false},
	} {
		for _, big := range []bool{false, true} {
			f, ref := Parse(tab, enc(c.src, big, !big), Scope{})
			if c.dies && (f != nil || ref.Reason != "lex-unmapped") || !c.dies && f == nil {
				t.Errorf("UTF-16 (big %v) %q: forest %v, refusal %+v, perl dies = %v", big, c.src, f != nil, ref, c.dies)
			}
		}
	}
}
