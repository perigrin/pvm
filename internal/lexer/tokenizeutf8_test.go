// ABOUTME: Tests TokenizeUTF8, Tokenize with the utf8 pragma on from byte 0, as perl lexes a source it decoded from UTF-16.
// ABOUTME: Without the pragma `my $é` stops at the first non-ASCII byte; with it the name is one token.

package lexer

import "testing"

// TestTokenizeUTF8 pins TokenizeUTF8 against Tokenize: `$é` is one variable token with the pragma on from the first
// byte and not without it, and a source that names no non-ASCII identifier lexes the same either way.
func TestTokenizeUTF8(t *testing.T) {
	names := func(toks []Token, src string) (out []string) {
		for _, tok := range toks {
			if tok.Kind != Whitespace {
				out = append(out, src[tok.Start:tok.End])
			}
		}
		return out
	}
	const src = "my $\u00e9 = 1; package Cœur;"
	has := func(toks []Token, want string) bool {
		for _, n := range names(toks, src) {
			if n == want {
				return true
			}
		}
		return false
	}
	if !has(TokenizeUTF8([]byte(src)), "$\u00e9") || !has(TokenizeUTF8([]byte(src)), "Cœur") {
		t.Errorf("TokenizeUTF8 does not lex $é and Cœur as single names: %q", names(TokenizeUTF8([]byte(src)), src))
	}
	if has(Tokenize([]byte(src)), "$\u00e9") {
		t.Errorf("Tokenize lexes $é as one name without use utf8")
	}
	const ascii = "my $x = 1; print \"a\" . $x;\n"
	a, b := Tokenize([]byte(ascii)), TokenizeUTF8([]byte(ascii))
	if len(a) != len(b) {
		t.Fatalf("an ASCII source lexes to %d tokens, and %d under the pragma", len(a), len(b))
	}
	for i := range a {
		if a[i] != b[i] {
			t.Errorf("token %d is %+v, and %+v under the pragma", i, a[i], b[i])
		}
	}
}

// TestTokenizeUTF8NoUTF8: a `no utf8` turns the pragma off for Tokenize and not for TokenizeUTF8, as perl 5.42.0 keeps
// a source decoded from UTF-16 UTF-8 whatever the pragma says (`no utf8; my $é = 42; print $é;` prints 42).
func TestTokenizeUTF8NoUTF8(t *testing.T) {
	one := func(src string, lex func([]byte) []Token) bool {
		for _, tok := range lex([]byte(src)) {
			if src[tok.Start:tok.End] == "$\u00e9" {
				return true
			}
		}
		return false
	}
	if !one("no utf8; my $\u00e9 = 42;", TokenizeUTF8) {
		t.Errorf("TokenizeUTF8 turns the pragma off at no utf8")
	}
	if one("no utf8; my $\u00e9 = 42;", Tokenize) {
		t.Errorf("Tokenize has the pragma on at no utf8")
	}
	if !one("use utf8; my $\u00e9 = 42;", Tokenize) || one("use utf8; no utf8; my $\u00e9 = 42;", Tokenize) {
		t.Errorf("Tokenize no longer turns use utf8 off at no utf8")
	}
}
