// ABOUTME: Tests that Parse's forest carries each token edge's byte span in the source, Forest.Spans.
// ABOUTME: Across heredocs, trivia, POD, __END__, multibyte UTF-8, CRLF and an empty source.

package forest

import (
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
