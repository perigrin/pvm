// ABOUTME: Tests the thin chart/lex: trivia to the next significant token, heredoc bodies to their openers, one lookup per token.
// ABOUTME: Every token is mapped (an unmatched key to the empty set), the first unmapped byte is kept, and the lookup allocates nothing.

package lex

import (
	"slices"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/lexer"
)

func ptr[T any](v T) *T { return &v }

// toyTable maps a `$` variable to terminal 1, a semicolon to 2, `=` to 3 and
// a number to 4; anything else (a word, a string) matches no class.
func toyTable(t testing.TB) *grammar.TokenTable {
	t.Helper()
	tt, err := grammar.CompileTokens([]grammar.TokenClass{
		{Terminals: []int{1}, Kind: ptr(lexer.Variable), Prefix: ptr(byte('$'))},
		{Terminals: []int{2}, Kind: ptr(lexer.Semicolon)},
		{Terminals: []int{3}, Kind: ptr(lexer.Operator), Text: ptr("=")},
		{Terminals: []int{4}, Kind: ptr(lexer.Number)},
	})
	if err != nil {
		t.Fatal(err)
	}
	return tt
}

// texts is each token's text, and its lead's, as "lead|token".
func texts(src string, s *Stream) []string {
	var out []string
	for i, tok := range s.Tokens {
		r := s.Raw[tok.Index]
		out = append(out, span(src, s.Lead(i))+"|"+src[r.Start:r.End])
	}
	return out
}

func span(src string, ts []lexer.Token) string {
	var b strings.Builder
	for _, t := range ts {
		b.WriteString(src[t.Start:t.End])
	}
	return b.String()
}

func TestLexTriviaToNextToken(t *testing.T) {
	src := "  # c\n$x =\n=pod\n\n=cut\n 1;"
	s, _ := Lex([]byte(src), toyTable(t))
	want := []string{"  # c\n|$x", " |=", "\n=pod\n\n=cut\n |1", "|;"}
	if got := texts(src, s); !slices.Equal(got, want) {
		t.Errorf("tokens %q, want %q", got, want)
	}
	if got := string(s.Text([]byte(src))); got != src {
		t.Errorf("Text = %q, want the source", got)
	}
}

func TestLexHeredocBodyToOpener(t *testing.T) {
	src := "$x = <<A;\nbody\nA\n$y;"
	s, _ := Lex([]byte(src), toyTable(t))
	opener := -1
	for i := range s.Tokens {
		if s.Raw[s.Tokens[i].Index].Kind == lexer.HeredocOpen {
			opener = i
		}
		if s.Raw[s.Tokens[i].Index].Kind == lexer.HeredocBody {
			t.Fatalf("the body is a token of the stream: %q", texts(src, s))
		}
	}
	if opener < 0 {
		t.Fatalf("no heredoc opener in %q", texts(src, s))
	}
	if got := span(src, s.Body(opener)); !strings.HasSuffix(got, "body\nA\n") {
		t.Errorf("the opener's body is %q, want it to end with the heredoc's body", got)
	}
	if got := string(s.Text([]byte(src))); got != src {
		t.Errorf("Text = %q, want the source", got)
	}
}

func TestLexMapsEveryToken(t *testing.T) {
	src := "$x = foo; $y = 1;"
	s, first := Lex([]byte(src), toyTable(t))
	want := []int{1, 3, 0, 2, 1, 3, 4, 2} // foo matches no class: the empty set, and the stream goes on
	var got []int
	for _, tok := range s.Tokens {
		got = append(got, tok.TerminalSet)
	}
	sets := toyTable(t).Sets
	for i, id := range got {
		if id == 0 {
			continue
		}
		if !slices.Equal(sets[id], []int{want[i]}) {
			t.Errorf("token %d (%q) has set %v, want [%d]", i, span(src, s.Raw[s.Tokens[i].Index:s.Tokens[i].Index+1]), sets[id], want[i])
		}
	}
	if len(got) != len(want) || got[2] != 0 {
		t.Fatalf("sets %v: want %d tokens, the third (foo) the empty set 0", got, len(want))
	}
	if first != strings.Index(src, "foo") {
		t.Errorf("first unmapped byte %d, want %d", first, strings.Index(src, "foo"))
	}
}

// The per-token work, interning a token's key and looking it up, allocates nothing.
func TestLexLookupAllocationFree(t *testing.T) {
	src := "$x = 1; $y = foo; # c\n$z = 2;"
	tt := toyTable(t)
	text, raw := src, lexer.Tokenize([]byte(src))
	if a := testing.AllocsPerRun(100, func() {
		var slots [2]grammar.Token
		pred, p2, p1 := &grammar.Boundary, tt.Edge, tt.Edge
		for i, r := range raw {
			if lexer.IsTrivia(r.Kind) {
				continue
			}
			it := &slots[i&1]
			intern(tt, text, r, false, false, false, pred, new(grammar.TokenView), it)
			tt.Lookup(it, p2, p1, tt.Edge)
			pred, p2, p1 = &it.N, p1, it.Class
		}
	}); a != 0 {
		t.Errorf("the per-token lookup allocates %v times per run, want 0", a)
	}
}

func TestLexFirstUnmappedByteKept(t *testing.T) {
	tt := toyTable(t)
	for _, c := range []struct {
		src  string
		want int
	}{
		{"$x = foo; $y = bar;", 5}, // two unmapped: the first's byte, not the second's
		{"foo; $x = 1;", 0},        // unmapped at byte 0 is not "nothing unmapped"
		{"$x = 1;", -1},            // fully mapped: none
		{"", -1},
	} {
		if _, got := Lex([]byte(c.src), tt); got != c.want {
			t.Errorf("%q: first unmapped byte %d, want %d", c.src, got, c.want)
		}
	}
}

func TestLexTrailingTrivia(t *testing.T) {
	tt := toyTable(t)
	for _, src := range []string{"", "  \n\t", "$x = 1; # trailing\n\n"} {
		s, _ := Lex([]byte(src), tt)
		if got := string(s.Text([]byte(src))); got != src {
			t.Errorf("%q: Text = %q, trivia lost", src, got)
		}
	}
	src := "$x = 1; # trailing\n"
	s, _ := Lex([]byte(src), tt)
	if got := span(src, s.Tail()); got != " # trailing\n" {
		t.Errorf("tail %q, want the trivia after the last token", got)
	}
	src = "# lead\n$x;"
	s, _ = Lex([]byte(src), tt)
	if got := texts(src, s); !slices.Equal(got, []string{"# lead\n|$x", "|;"}) {
		t.Errorf("tokens %q: trivia before a token must attach to it", got)
	}
}

func TestLexTwoHeredocsOneLine(t *testing.T) {
	src := "$x = <<A, <<B; # c\nfirst\nA\nsecond\nB\n$y;"
	s, _ := Lex([]byte(src), toyTable(t))
	var bodies []string
	for i, st := range s.Tokens {
		tok := s.Raw[st.Index]
		if tok.Kind == lexer.HeredocOpen {
			bodies = append(bodies, span(src, s.Body(i)))
		}
		if tok.Kind == lexer.Variable && src[tok.Start:tok.End] == "$y" {
			if lead := span(src, s.Lead(i)); strings.Contains(lead, "first") || strings.Contains(lead, "second") {
				t.Errorf("a heredoc body is attached to the token after the opener's line: lead %q", lead)
			}
			if lead := span(src, s.Lead(i)); lead != " # c\n" {
				t.Errorf("$y's lead is %q, want the trivia before it, %q", lead, " # c\n")
			}
		}
	}
	if len(bodies) != 2 || bodies[0] != "first\nA\n" || bodies[1] != "second\nB\n" {
		t.Errorf("bodies %q, want each opener its own, in order", bodies)
	}
	if got := string(s.Text([]byte(src))); got != src {
		t.Errorf("Text = %q, want the source", got)
	}
}

// The stream's tokens are lexer.Tokenize's slice itself, not a copy of it:
// Raw shares its backing array, and each token is an index into it.
func TestLexStreamSharesLexerTokens(t *testing.T) {
	src := []byte("# c\n$x = <<A;\nbody\nA\n$y = foo;\n")
	raw := lexer.Tokenize(src)
	s, _ := Map(src, raw, toyTable(t))
	if len(s.Raw) != len(raw) || &s.Raw[0] != &raw[0] {
		t.Fatalf("Raw is not the lexer's slice")
	}
	for i, tok := range s.Tokens {
		if &s.Raw[tok.Index] != &raw[tok.Index] || lexer.IsTrivia(raw[tok.Index].Kind) {
			t.Errorf("token %d is not a significant token of the lexer's slice", i)
		}
	}
}

// Map allocates a fixed number of times, however many tokens a file has.
func TestLexStreamAllocations(t *testing.T) {
	tt := toyTable(t)
	allocs := func(src []byte) float64 {
		raw := lexer.Tokenize(src)
		return testing.AllocsPerRun(20, func() { Map(src, raw, tt) })
	}
	line := "$x = 1; # c\n$y = foo;\n"
	short, long := allocs([]byte(strings.Repeat(line, 10))), allocs([]byte(strings.Repeat(line, 1000)))
	if short != long || long > 4 {
		t.Errorf("Map allocates %v times on a short file and %v on a long one, want the same small number", short, long)
	}
	// Copying the raw tokens costs 32 bytes each (one lexer.Token); the index
	// Map builds costs about 16. The bound sits between, with slack for the fixed part.
	for _, n := range []int{10, 1000} {
		src := []byte(strings.Repeat(line, n))
		raw := lexer.Tokenize(src)
		bytes := testing.Benchmark(func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				Map(src, raw, tt)
			}
		}).AllocedBytesPerOp()
		if limit := int64(24*len(raw) + 1024); bytes > limit {
			t.Errorf("Map allocates %d bytes for %d raw tokens, want at most %d: is it copying them?", bytes, len(raw), limit)
		}
	}
}

// Lead is a view into the shared token slice; appending to it must copy
// rather than write over the token that follows.
func TestLexLeadIsCapped(t *testing.T) {
	src := []byte("# c\n$x;")
	s, _ := Map(src, lexer.Tokenize(src), toyTable(t))
	want := s.Raw[s.Tokens[0].Index]
	_ = append(s.Lead(0), lexer.Token{Kind: lexer.Semicolon})
	if got := s.Raw[s.Tokens[0].Index]; got != want {
		t.Errorf("appending to Lead(0) changed the next token from %+v to %+v", want, got)
	}
}

// Tail is a view into the shared token slice too; its capacity must end
// where it does, so an append copies instead of writing into raw's spare room.
func TestLexTailIsCapped(t *testing.T) {
	src := []byte("$x; # c\n")
	s, _ := Map(src, lexer.Tokenize(src), toyTable(t))
	if tail := s.Tail(); cap(tail) != len(tail) {
		t.Errorf("Tail() has len %d, cap %d: appending to it would write into the lexer's slice", len(tail), cap(tail))
	}
}

// feature.pm's :5.10 bundle applies from 5.9.5 (`$feature_bundle{"5.9.5"}`), and use VERSION reads it from there, in
// every version shape; perl -c refuses `use v5.9.5; my $x = state;` and accepts it at 5.9.4.
func TestFeatureBundleFrom595(t *testing.T) {
	tt := toyTable(t)
	for _, c := range []struct {
		use  string
		want bool
	}{
		{"use v5.9.5;", true}, {"use 5.009005;", true}, {"use 5.009_005;", true}, {"use 5.9.5;", true},
		{"use feature ':5.9.5';", true}, {"use v5.10;", true}, {"use 5.010;", true},
		{"use v5.9.4;", false}, {"use 5.009004;", false}, {"use 5.009;", false}, {"use v5.8.9;", false},
	} {
		src := c.use + " $x;"
		s, _ := Lex([]byte(src), tt)
		f := s.FeaturesAt(len(s.Tokens) - 1).On
		if got := f&FeatureState != 0 && f&FeatureSwitch != 0; got != c.want {
			t.Errorf("%s: state and switch on %v, want %v", c.use, got, c.want)
		}
	}
}

// TestTraceSet: a trace under a table that marks nothing Completes looks every token up as Map does under another
// such table, and Holds says so; under a table whose word completes a term, the `*` after foo is no glob's, so Holds
// fails, as it must, since bar after it then names nothing and baz's Prev2 class changes with it.
func TestTraceSet(t *testing.T) {
	src := []byte("foo * bar; baz; <<EOF;\n")
	raw := lexer.Tokenize(src)
	base, err := grammar.CompileTokens(nil)
	if err != nil {
		t.Fatal(err)
	}
	_, tr := NewTrace(src, raw, base)
	other := grammar.Neighbour{Kind: lexer.Word, Text: grammar.OtherWord}
	for _, c := range []grammar.TokenClass{
		{Terminals: []int{1}, Kind: ptr(lexer.Word), Prev2: &other},
		{Terminals: []int{1}, Kind: ptr(lexer.HeredocOpen)}, // its body never comes
	} {
		tt, err := grammar.CompileTokens([]grammar.TokenClass{c})
		if err != nil {
			t.Fatal(err)
		}
		s, _ := Map(src, raw, tt)
		if !tr.Holds(tt) {
			t.Errorf("%+v: Holds is false for a table that marks nothing Completes", c)
		}
		for k, tk := range s.Tokens {
			if got := tr.Set(tt, k); got != tk.TerminalSet {
				t.Errorf("%+v: token %d: Set gives %d, Map %d", c, k, got, tk.TerminalSet)
			}
		}
	}
	tt, err := grammar.CompileTokens([]grammar.TokenClass{{Terminals: []int{1}, Kind: ptr(lexer.Word), Completes: true, Prev2: &other}})
	if err != nil {
		t.Fatal(err)
	}
	if tr.Holds(tt) {
		t.Error("Holds is true for a table under which foo completes a term")
	}
}

// TestMapTypedOptIn (M1a amendment §2.1): MapTyped keeps the word after our, a .tpm's type, where Map drops it as a
// typed my's class name, as toke.c does; and turns the signatures feature on from the first token, where Map leaves
// it off. Map's output is otherwise pinned over the corpus by TestMapCorpusUnchanged.
func TestMapTypedOptIn(t *testing.T) {
	tt, err := grammar.CompileTokens([]grammar.TokenClass{
		{Terminals: []int{1}, Kind: ptr(lexer.Variable), Prefix: ptr(byte('$'))},
		{Terminals: []int{2}, Kind: ptr(lexer.Semicolon)},
		{Terminals: []int{5}, Kind: ptr(lexer.Word)},
	})
	if err != nil {
		t.Fatal(err)
	}
	src := "our main $x;"
	plain, at := Map([]byte(src), lexer.Tokenize([]byte(src)), tt)
	typed, tat := MapTyped([]byte(src), lexer.TokenizeTyped([]byte(src)), tt)
	if at >= 0 || tat >= 0 {
		t.Fatalf("unmapped at %d and %d", at, tat)
	}
	if got, want := strings.Join(texts(src, plain), " "), "|our  main |$x |;"; got != want {
		t.Errorf("Map: %q, want %q", got, want)
	}
	if got, want := strings.Join(texts(src, typed), " "), "|our  |main  |$x |;"; got != want {
		t.Errorf("MapTyped: %q, want %q", got, want)
	}
	if plain.FeaturesAt(0).On&FeatureSignatures != 0 || typed.FeaturesAt(0).On&FeatureSignatures == 0 {
		t.Errorf("signatures at the first token: Map %v, MapTyped %v; want off, on", plain.FeaturesAt(0), typed.FeaturesAt(0))
	}
}
