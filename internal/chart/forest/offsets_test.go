// ABOUTME: Tests that Parse's forest carries each token edge's byte span in the source, Forest.Spans.
// ABOUTME: Across heredocs, trivia, POD, __END__, multibyte UTF-8, CRLF, byte order marks and an empty source.

package forest

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// spanTexts parses src and is the source text of each token edge's span, in edge order. It fails the test where
// src is refused, a span leaves the source or runs backwards, two spans overlap, or a leaf's span is not its edge's.
func spanTexts(t *testing.T, src string) []string {
	t.Helper()
	f, ref := Parse(committedTables(t), []byte(src), Scope{})
	if f == nil {
		t.Fatalf("%q refused: %+v", src, ref)
	}
	out := make([]string, len(f.Spans))
	end := int32(0)
	for k, sp := range f.Spans {
		if sp.Start < end || sp.End < sp.Start || int(sp.End) > len(src) {
			t.Fatalf("%q: edge %d spans %d..%d after a span ending at %d, in %d bytes", src, k, sp.Start, sp.End, end, len(src))
		}
		end = sp.End
		out[k] = src[sp.Start:sp.End]
	}
	for i, n := range f.Nodes[1:] {
		if n.Rule == -1 && n.Alt == 0 && n.To == n.From+1 && int(n.From) >= len(f.Spans) {
			t.Fatalf("%q: leaf %d from lattice node %d has no span among %d", src, i+1, n.From, len(f.Spans))
		}
	}
	return out
}

// wantSpans checks that src's spans cover exactly want's texts, in order, and that each of at's texts, a token
// appearing once in src, is spanned at the byte where it stands.
func wantSpans(t *testing.T, src string, want []string, at ...string) {
	t.Helper()
	got := spanTexts(t, src)
	if strings.Join(got, "\x00") != strings.Join(want, "\x00") {
		t.Fatalf("%q: spans cover\n%q\nwant\n%q", src, got, want)
	}
	f, _ := Parse(committedTables(t), []byte(src), Scope{})
	for _, tok := range at {
		b := strings.Index(src, tok)
		found := false
		for _, sp := range f.Spans {
			if int(sp.Start) == b && int(sp.End) == b+len(tok) {
				found = true
			}
		}
		if !found {
			t.Errorf("%q: no span is %q at bytes %d..%d", src, tok, b, b+len(tok))
		}
	}
}

// TestParseReturnsByteOffsets: every token edge maps to its byte start and end in the source, with comments,
// whitespace and heredoc bodies outside every span, and the tokens after a heredoc's body at their own bytes.
func TestParseReturnsByteOffsets(t *testing.T) {
	src := "# lead\nmy $before = <<\"EOT\" . <<'TWO';\nbody one $x\nEOT\nbody two\nTWO\n  my $after = 2; # tail\n"
	wantSpans(t, src,
		[]string{"my", "$before", "=", `<<"EOT"`, ".", "<<'TWO'", ";", "my", "$after", "=", "2", ";"},
		"$before", "$after", "2")
}

// TestParseByteOffsetsMultibyte: under use utf8, a multibyte identifier and string are spanned in bytes, so every
// token after them stands at its byte, not its rune, offset.
func TestParseByteOffsetsMultibyte(t *testing.T) {
	src := "use utf8;\nmy $café = \"naïve ☃\"; my $z = 1;\n"
	wantSpans(t, src,
		[]string{"use", "utf8", ";", "my", "$café", "=", `"naïve ☃"`, ";", "my", "$z", "=", "1", ";"},
		"$café", `"naïve ☃"`, "$z")
}

// TestParseByteOffsetsCRLF: a CRLF line ending is two bytes, both outside every span.
func TestParseByteOffsetsCRLF(t *testing.T) {
	src := "my $a = 1;\r\nmy $b = <<EOT;\r\nline\r\nEOT\r\nmy $c = 3;\r\n"
	wantSpans(t, src,
		[]string{"my", "$a", "=", "1", ";", "my", "$b", "=", "<<EOT", ";", "my", "$c", "=", "3", ";"},
		"$b", "$c", "3")
}

// TestParseByteOffsetsAfterPODAndEnd: tokens after a POD block stand at their bytes, and nothing from __END__ on
// is spanned: perl 5.42.0 reads no token past it.
func TestParseByteOffsetsAfterPODAndEnd(t *testing.T) {
	src := "my $a = 1;\n\n=pod\n\nmy $not = 0;\n\n=cut\n\nmy $b = 2;\n__END__\nmy $data = 3;\n"
	wantSpans(t, src,
		[]string{"my", "$a", "=", "1", ";", "my", "$b", "=", "2", ";"},
		"$b", "2")
}

// TestParseByteOffsetsEmptySource: an empty source has a forest with no token edges, so no spans, and no panic.
func TestParseByteOffsetsEmptySource(t *testing.T) {
	if got := spanTexts(t, ""); len(got) != 0 {
		t.Errorf("the empty source spans %q", got)
	}
}

// TestParseByteOffsetsInsertedSemicolon: a ; the slipper inserts, before a } or at the end of the file (each source
// ends with one), is a zero-width leaf with no entry in Spans: the one-token rule never covers it, and the one at the
// end stands past the last span. Every one-token leaf beside it keeps its own span. perl 5.42.0 accepts both
// sources (perl -c).
func TestParseByteOffsetsInsertedSemicolon(t *testing.T) {
	for _, c := range []struct {
		src  string
		at   []int32 // the lattice nodes holding an inserted ;
		want []string
	}{
		{"sub f { 1 } { my $x = 2 }\n", []int32{4, 10, 11}, []string{"sub", "f", "{", "1", "}", "{", "my", "$x", "=", "2", "}"}},
		{"my $a = 1", []int32{4}, []string{"my", "$a", "=", "1"}},
	} {
		if got := spanTexts(t, c.src); strings.Join(got, "\x00") != strings.Join(c.want, "\x00") {
			t.Fatalf("%q: spans cover %q, want %q", c.src, got, c.want)
		}
		f, _ := Parse(committedTables(t), []byte(c.src), Scope{})
		var at []int32
		for _, n := range f.Nodes[1:] {
			if n.Sym >= 0 && n.Rule == -1 && n.Alt == 0 && n.From == n.To {
				at = append(at, n.From)
			}
		}
		slices.Sort(at)
		if fmt.Sprint(at) != fmt.Sprint(c.at) {
			t.Errorf("%q: zero-width leaves at %v, want %v", c.src, at, c.at)
		}
		if last := c.at[len(c.at)-1]; int(last) != len(f.Spans) {
			t.Errorf("%q: the inserted ; at node %d is not past the last of %d spans", c.src, last, len(f.Spans))
		}
	}
}

// TestParseByteOffsetsBOM: a leading UTF-8 byte order mark, which perl 5.42.0 skips, is counted in every offset, and
// what follows it stands at the start of the file's first line, as =pod must.
func TestParseByteOffsetsBOM(t *testing.T) {
	wantSpans(t, "\xef\xbb\xbfmy $x = 1;\n", []string{"my", "$x", "=", "1", ";"}, "my", "$x")
	wantSpans(t, "\xef\xbb\xbf=pod\n\nx\n\n=cut\nmy $x = 1;\n", []string{"my", "$x", "=", "1", ";"}, "my", "$x")
}

// TestParseBOMHasNoOtherEffect: dropping a leading UTF-8 byte order mark is all it does, as perl 5.42.0's toke.c
// swallow_bom does; it turns no use utf8 on. With the mark a source has the forest it has without it, every span three
// bytes on, and refuses where it refuses without it, three bytes on: perl 5.42.0 reads `"é"` as two characters and
// refuses `my $é` ("Unrecognized character \xA9") with the mark as without it.
func TestParseBOMHasNoOtherEffect(t *testing.T) {
	tab := committedTables(t)
	for _, src := range []string{"my $s = \"\xc3\xa9\"; print length($s);\n", "use utf8;\nmy $\xc3\xa9 = 1;\n", ""} {
		plain, _ := Parse(tab, []byte(src), Scope{})
		marked, ref := Parse(tab, []byte("\xef\xbb\xbf"+src), Scope{})
		if plain == nil || marked == nil {
			t.Fatalf("%q: refused with the mark %v (%+v) or without it %v", src, marked == nil, ref, plain == nil)
		}
		if got, want := dump(marked), dump(plain); got != want {
			t.Errorf("%q: the forest with the mark\n%s\ndiffers from the forest without it\n%s", src, got, want)
		}
		if len(marked.Spans) != len(plain.Spans) {
			t.Fatalf("%q: %d spans with the mark, %d without", src, len(marked.Spans), len(plain.Spans))
		}
		for k, sp := range plain.Spans {
			if want := (Span{sp.Start + 3, sp.End + 3}); marked.Spans[k] != want {
				t.Errorf("%q: edge %d spans %v with the mark, want %v", src, k, marked.Spans[k], want)
			}
		}
	}
	src := "my $\xc3\xa9 = 1;\n"
	_, plain := Parse(tab, []byte(src), Scope{})
	f, marked := Parse(tab, []byte("\xef\xbb\xbf"+src), Scope{})
	if f != nil || plain.Reason != "lex-unmapped" || marked != (Refusal{Byte: plain.Byte + 3, Reason: plain.Reason}) {
		t.Errorf("%q: refused %+v with the mark, %+v without it; want lex-unmapped, three bytes on", src, marked, plain)
	}
}

// TestParseBOMElsewhereNotSkipped: a UTF-8 byte order mark anywhere but byte 0 is lexed like any other byte, so it
// refuses there, as perl 5.42.0 refuses it ("Unrecognized character \xEF").
func TestParseBOMElsewhereNotSkipped(t *testing.T) {
	for _, src := range []string{"my $x = 1;\xef\xbb\xbfmy $y = 2;\n", "my $x = 1;\n\xef\xbb\xbfmy $y = 2;\n"} {
		at := strings.Index(src, "\xef")
		if f, ref := Parse(committedTables(t), []byte(src), Scope{}); f != nil || ref != (Refusal{Byte: at, Reason: "lex-unmapped"}) {
			t.Errorf("%q: refusal %+v, want lex-unmapped at byte %d", src, ref, at)
		}
	}
}

// TestParseUTF16BOMRefused: perl 5.42.0 decodes a source opening with a UTF-16 byte order mark from UTF-16; the chart
// reads no UTF-16, so it refuses such a source at byte 0 rather than misread it.
func TestParseUTF16BOMRefused(t *testing.T) {
	for _, src := range []string{"\xff\xfem\x00y\x00 \x00$\x00x\x00;\x00\n\x00", "\xfe\xff\x00m\x00y\x00 \x00$\x00x\x00;\x00\n"} {
		if f, ref := Parse(committedTables(t), []byte(src), Scope{}); f != nil || ref != (Refusal{Byte: 0, Reason: "lex-unmapped"}) {
			t.Errorf("%q: refusal %+v, want lex-unmapped at byte 0", src, ref)
		}
	}
}
